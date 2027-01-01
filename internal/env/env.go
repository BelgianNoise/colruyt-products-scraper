package env

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	S3Endpoint        = "S3_ENDPOINT"          // e.g. https://s3.example.com (required)
	S3Bucket          = "S3_BUCKET"            // bucket name (required)
	S3AccessKeyID     = "S3_ACCESS_KEY_ID"     // optional; without keys requests are anonymous
	S3SecretAccessKey = "S3_SECRET_ACCESS_KEY" // optional
	S3Region          = "S3_REGION"            // optional, defaults to us-east-1
)

const (
	OrchestratorDB = "ORCHESTRATOR_DB_CONNECTION_STRING" // orchestrator database: full connection string; optional for cps scrape
)

const (
	ListenAddr            = "LISTEN_ADDR"             // HTTP address, default :8080
	MaxParallelExecutions = "MAX_PARALLEL_EXECUTIONS" // default 2
	ExecutionTimeout      = "EXECUTION_TIMEOUT"       // e.g. 1h, 30m; default 1h
)

const (
	ImageProcessingJobEnabled = "IMAGE_PROCESSING_JOB_ENABLED" // "true" turns the nightly job on
	ImageProcessingJobCron    = "IMAGE_PROCESSING_JOB_CRON"    // in Belgian time, default every night at midnight
)

const (
	ColruytProductsEndpoint   = "COLRUYT_API_ENDPOINT_PRODUCTS"   // optional override
	ColruytPromotionsEndpoint = "COLRUYT_API_ENDPOINT_PROMOTIONS" // optional override
	ColruytAPIKey             = "X_CG_APIKEY"                     // optional; fetched from colruyt.be when empty
	Headless                  = "HEADLESS"                        // "false" shows the cookie browser
	IgnoreCookies             = "IGNORE_COOKIES"                  // "true" skips loading cookies
	ConcurrencyLimit          = "CONCURRENCY_LIMIT"               // product pages fetched in parallel
	UseProxy                  = "USE_PROXY"                       // "true" sends requests through the private proxy
	PrivateProxyHost          = "PRIVATE_PROXY_HOST"
	PrivateProxyUsername      = "PRIVATE_PROXY_USERNAME"
	PrivateProxyPassword      = "PRIVATE_PROXY_PASSWORD"
)

func Get(key string) string {
	return os.Getenv(key)
}

func String(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func IsTrue(key string) bool {
	return os.Getenv(key) == "true"
}

func Int(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%s must be a positive number, got %q", key, v)
	}
	return n, nil
}

func Duration(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration like 1h or 30m, got %q", key, v)
	}
	return d, nil
}
