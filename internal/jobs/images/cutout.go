package images

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// cutOut makes the white around the product transparent (not the white inside it)
// and trims what is left.
func cutOut(ctx context.Context, photo []byte) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "magick", "jpg:-",
		"-bordercolor", "white", "-border", "1", // so the white is connected all around
		"-alpha", "set", "-fuzz", "4%", "-fill", "none", "-floodfill", "+0+0", "white",
		"-trim", "+repage",
		"-channel", "A", "-blur", "0x0.7", "+channel", // soft edges
		"-quality", "88", "webp:-")
	var cutout, stderr bytes.Buffer
	cmd.Stdin = bytes.NewReader(photo)
	cmd.Stdout = &cutout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("magick: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return cutout.Bytes(), nil
}
