// Package logos turns an upload into a workspace's logo.
package logos

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"app/models"
)

const (
	maxSide = 512
	// maxPixels bounds the memory of a decoded upload: a small file can
	// declare a huge canvas.
	maxPixels = 25_000_000
)

// ErrUnusable reports an upload that is not a PNG, JPG or WebP we can read.
var ErrUnusable = errors.New("logos: unusable image")

// Prepare reads an image and returns it as a PNG that fits in 512 × 512.
// Encoding it again drops metadata and anything else hidden in the file.
func Prepare(file io.ReadSeeker) ([]byte, error) {
	header, _, err := image.DecodeConfig(file)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	if header.Width < 1 || header.Height < 1 || header.Width > maxPixels/header.Height {
		return nil, fmt.Errorf("%w: %d × %d", ErrUnusable, header.Width, header.Height)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnusable, err)
	}

	var out bytes.Buffer
	if err := png.Encode(&out, shrink(img)); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func shrink(img image.Image) image.Image {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	longest := max(w, h)
	if longest <= maxSide {
		return img
	}
	small := image.NewNRGBA(image.Rect(0, 0, max(1, w*maxSide/longest), max(1, h*maxSide/longest)))
	draw.CatmullRom.Scale(small, small.Rect, img, img.Bounds(), draw.Src, nil)
	return small
}

// Store writes a prepared logo and returns its path. Each one gets a new path
// and old ones are never deleted, because shared proposals keep theirs.
func Store(ctx context.Context, workspaceID int64, data []byte) (string, error) {
	path := fmt.Sprintf("logos/%d/%s.png", workspaceID, rand.Text())
	return path, storage.Use("public").Put(ctx, path, data)
}

// Remove leaves the workspace without a logo.
func Remove(ctx context.Context, w models.Workspace) error {
	return model.Update(ctx, &w, db.Values{"logo_path": nil})
}

// Bytes reads a stored logo back, or nil when the snapshot has
// none. Callers that only decorate (the PDF) may ignore an error and
// draw the initial tile instead.
func Bytes(ctx context.Context, path *string) ([]byte, error) {
	if path == nil || *path == "" {
		return nil, nil
	}
	return storage.Use("public").Get(ctx, *path)
}

// URL returns where the workspace's logo is served, or nil without one.
func URL(ctx context.Context, w models.Workspace) (*string, error) {
	if w.LogoPath == nil {
		return nil, nil
	}
	url, err := storage.Use("public").URL(ctx, *w.LogoPath)
	if err != nil {
		return nil, err
	}
	return &url, nil
}
