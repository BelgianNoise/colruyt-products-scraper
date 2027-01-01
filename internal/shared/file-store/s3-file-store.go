package filestore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/env"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/aws/smithy-go/middleware"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

var ErrNotFound = errors.New("file not found")

var store *S3FileStore

func InitFileStore() error {
	s, err := NewS3FileStore()
	if err != nil {
		return err
	}
	store = s
	return nil
}

func GetS3FileStore() *S3FileStore {
	if store == nil {
		panic("filestore.GetS3FileStore() called before filestore.InitFileStore()")
	}
	return store
}

// S3FileStore is the single entry point for file storage. It talks to any
// S3-compatible service and is configured
// through environment variables:
//
//	S3_ENDPOINT           e.g. https://s3.example.com (required)
//	S3_BUCKET             bucket name (required)
//	S3_ACCESS_KEY_ID      optional; without keys requests are anonymous
//	S3_SECRET_ACCESS_KEY  optional
//	S3_REGION             optional, defaults to us-east-1
type S3FileStore struct {
	client *s3.Client
	bucket string
}

type FileInfo struct {
	Key          string
	LastModified time.Time
	Size         int64
}

func NewS3FileStore() (*S3FileStore, error) {
	endpoint := env.Get(env.S3Endpoint)
	bucket := env.Get(env.S3Bucket)
	if endpoint == "" || bucket == "" {
		return nil, errors.New("S3_ENDPOINT and S3_BUCKET must be set")
	}
	region := env.Get(env.S3Region)
	if region == "" {
		region = "us-east-1"
	}

	var creds aws.CredentialsProvider = aws.AnonymousCredentials{}
	if key := env.Get(env.S3AccessKeyID); key != "" {
		creds = credentials.NewStaticCredentialsProvider(key, env.Get(env.S3SecretAccessKey), "")
	}

	client := s3.New(s3.Options{
		BaseEndpoint:               aws.String(endpoint),
		Region:                     region,
		Credentials:                creds,
		UsePathStyle:               true,
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
		APIOptions:                 []func(*middleware.Stack) error{unsignedAcceptEncoding},
	})

	return &S3FileStore{client: client, bucket: bucket}, nil
}

// unsignedAcceptEncoding keeps the Accept-Encoding header out of the request
// signature. The SDK sends "Accept-Encoding: identity" and signs it, but
// Cloudflare rewrites that header before it reaches the origin, so the server
// computes a different signature and answers SignatureDoesNotMatch. The header
// is removed just before signing and put back right after.
func unsignedAcceptEncoding(stack *middleware.Stack) error {
	const header = "Accept-Encoding"
	const valueKey = "unsignedAcceptEncodingValue"

	remove := middleware.FinalizeMiddlewareFunc("RemoveAcceptEncodingBeforeSigning",
		func(ctx context.Context, in middleware.FinalizeInput, next middleware.FinalizeHandler) (middleware.FinalizeOutput, middleware.Metadata, error) {
			if req, ok := in.Request.(*smithyhttp.Request); ok {
				if v := req.Header.Get(header); v != "" {
					ctx = middleware.WithStackValue(ctx, valueKey, v)
					req.Header.Del(header)
				}
			}
			return next.HandleFinalize(ctx, in)
		})
	restore := middleware.FinalizeMiddlewareFunc("RestoreAcceptEncodingAfterSigning",
		func(ctx context.Context, in middleware.FinalizeInput, next middleware.FinalizeHandler) (middleware.FinalizeOutput, middleware.Metadata, error) {
			if req, ok := in.Request.(*smithyhttp.Request); ok {
				if v, _ := middleware.GetStackValue(ctx, valueKey).(string); v != "" {
					req.Header.Set(header, v)
				}
			}
			return next.HandleFinalize(ctx, in)
		})

	if err := stack.Finalize.Insert(remove, "Signing", middleware.Before); err != nil {
		return err
	}
	return stack.Finalize.Insert(restore, "Signing", middleware.After)
}

func (f *S3FileStore) Put(key string, data []byte, contentType string) error {
	return f.put(context.Background(), key, data, contentType, nil)
}

func (f *S3FileStore) PutImmutable(ctx context.Context, key string, data []byte, contentType string) error {
	return f.put(ctx, key, data, contentType, aws.String("public, max-age=31536000, immutable"))
}

func (f *S3FileStore) put(ctx context.Context, key string, data []byte, contentType string, cacheControl *string) error {
	_, err := f.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:       aws.String(f.bucket),
		Key:          aws.String(key),
		Body:         bytes.NewReader(data),
		ContentType:  aws.String(contentType),
		CacheControl: cacheControl,
	})
	if err != nil {
		return fmt.Errorf("put %q: %w", key, err)
	}
	return nil
}

func (f *S3FileStore) PutJSON(key string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("serialize %q: %w", key, err)
	}
	return f.Put(key, data, "application/json")
}

func GetJSON[T any](key string) (T, error) {
	var v T
	data, err := GetS3FileStore().Get(key)
	if err != nil {
		return v, err
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return v, fmt.Errorf("parse %q: %w", key, err)
	}
	return v, nil
}

func (f *S3FileStore) Get(key string) ([]byte, error) {
	out, err := f.client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(f.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isNotFound(err) {
			return nil, fmt.Errorf("get %q: %w", key, ErrNotFound)
		}
		return nil, fmt.Errorf("get %q: %w", key, err)
	}
	defer out.Body.Close()

	data, err := io.ReadAll(out.Body)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", key, err)
	}
	return data, nil
}

func (f *S3FileStore) List(prefix string) ([]FileInfo, error) {
	var files []FileInfo
	pages := s3.NewListObjectsV2Paginator(f.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(f.bucket),
		Prefix: aws.String(prefix),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(context.Background())
		if err != nil {
			return nil, fmt.Errorf("list %q: %w", prefix, err)
		}
		for _, obj := range page.Contents {
			files = append(files, FileInfo{
				Key:          aws.ToString(obj.Key),
				LastModified: aws.ToTime(obj.LastModified),
				Size:         aws.ToInt64(obj.Size),
			})
		}
	}
	return files, nil
}

func (f *S3FileStore) Copy(srcKey, dstKey string) error {
	_, err := f.client.CopyObject(context.Background(), &s3.CopyObjectInput{
		Bucket:     aws.String(f.bucket),
		Key:        aws.String(dstKey),
		CopySource: aws.String(escapePath(f.bucket + "/" + srcKey)),
	})
	if err != nil {
		return fmt.Errorf("copy %q to %q: %w", srcKey, dstKey, err)
	}
	return nil
}

func (f *S3FileStore) Delete(key string) error {
	_, err := f.client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
		Bucket: aws.String(f.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("delete %q: %w", key, err)
	}
	return nil
}

func isNotFound(err error) bool {
	var noSuchKey *types.NoSuchKey
	if errors.As(err, &noSuchKey) {
		return true
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NoSuchKey", "NotFound":
			return true
		}
	}
	return false
}

func escapePath(p string) string {
	segments := strings.Split(p, "/")
	for i, s := range segments {
		segments[i] = strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
	}
	return strings.Join(segments, "/")
}
