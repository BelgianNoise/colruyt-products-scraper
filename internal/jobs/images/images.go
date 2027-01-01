// Package images saves every product photo in the bucket: the original and a
// cutout without the white background.
package images

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
)

const (
	pause               = 500 * time.Millisecond // between two images, to go easy on Colruyt's server
	timeoutPerImage     = time.Minute
	maxFailuresInARow   = 10 // then the bucket, the database or Colruyt is probably down
	logProgressInterval = 10
)

var assetNumber = regexp.MustCompile(`/asset-(\d+)\.jpg$`)

var errNotFound = errors.New("status 404")

func Run(ctx context.Context, db *database.OrchestratorDB) error {
	urls, err := db.ListUnprocessedImages(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("Processing %d new images\n", len(urls))

	failed, failedInARow := 0, 0
	for i, url := range urls {
		err := process(ctx, db, url)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			fmt.Printf("WARNING: image %s: %v\n", url, err)
			failed++
			failedInARow++
			if failedInARow == maxFailuresInARow {
				return fmt.Errorf("stopped after %d failed images in a row: %w", failedInARow, err)
			}
		} else {
			failedInARow = 0
		}
		if done := i + 1; done%logProgressInterval == 0 {
			fmt.Printf("%d of %d images done\n", done, len(urls))
		}
		time.Sleep(pause)
	}
	fmt.Printf("Processed %d images, %d failed\n", len(urls)-failed, failed)
	return nil
}

func process(ctx context.Context, db *database.OrchestratorDB, url string) error {
	ctx, cancel := context.WithTimeout(ctx, timeoutPerImage)
	defer cancel()

	match := assetNumber.FindStringSubmatch(url)
	if match == nil {
		return fmt.Errorf("no asset number in the URL")
	}
	originalKey := util.ImageOriginalsFolder + "/" + match[1] + ".jpg"
	cutoutKey := util.ImageCutoutsFolder + "/" + match[1] + ".webp"

	original, err := download(ctx, url)
	if errors.Is(err, errNotFound) {
		fmt.Printf("Image %s no longer exists\n", url)
		return db.InsertImage(ctx, models.Image{SourceURL: url}) // so it isn't tried again
	}
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	cutout, err := cutOut(ctx, original)
	if err != nil {
		return fmt.Errorf("cut out: %w", err)
	}
	store := filestore.GetS3FileStore()
	if err := store.PutImmutable(ctx, originalKey, original, "image/jpeg"); err != nil {
		return err
	}
	if err := store.PutImmutable(ctx, cutoutKey, cutout, "image/webp"); err != nil {
		return err
	}
	return db.InsertImage(ctx, models.Image{SourceURL: url, OriginalKey: &originalKey, CutoutKey: &cutoutKey})
}

func download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, errNotFound
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	return io.ReadAll(res.Body)
}
