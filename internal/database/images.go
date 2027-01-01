package database

import (
	"context"
	"fmt"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	"github.com/jackc/pgx/v5"
)

// ListUnprocessedImages returns the product photos that are not in products.image
// yet, products that are still in the catalogue first.
func (o *OrchestratorDB) ListUnprocessedImages(ctx context.Context) ([]string, error) {
	rows, _ := o.pool.Query(ctx, `
		SELECT square_image
		FROM products.product
		WHERE square_image NOT LIKE '%/noPicForArticle%'
		  AND square_image NOT IN (SELECT source_url FROM products.image)
		GROUP BY square_image
		ORDER BY max(last_scraped_at) DESC`)
	urls, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("list unprocessed images: %w", err)
	}
	return urls, nil
}

func (o *OrchestratorDB) InsertImage(ctx context.Context, image models.Image) error {
	return insertRows(ctx, o.pool, "products.image", []models.Image{image}, doNothing)
}
