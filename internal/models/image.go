package models

// Without keys, the photo no longer exists.
type Image struct {
	SourceURL   string  `db:"source_url"`
	OriginalKey *string `db:"original_key"`
	CutoutKey   *string `db:"cutout_key"`
}
