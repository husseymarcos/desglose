package logos

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.NRGBA{R: 200, A: 255})
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestPrepareFitsTheLogo(t *testing.T) {
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewGray(image.Rect(0, 0, 600, 1200)), nil); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		data []byte
		w, h int
	}{
		{"small stays", pngOf(t, 200, 100), 200, 100},
		{"wide", pngOf(t, 1600, 400), 512, 128},
		{"very thin", pngOf(t, 2000, 1), 512, 1},
		{"jpeg", jpg.Bytes(), 256, 512},
	} {
		out, err := Prepare(bytes.NewReader(tt.data))
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		got, err := png.DecodeConfig(bytes.NewReader(out))
		if err != nil || got.Width != tt.w || got.Height != tt.h {
			t.Errorf("%s: %d × %d, %v; want %d × %d", tt.name, got.Width, got.Height, err, tt.w, tt.h)
		}
	}
}

func TestPrepareRejectsWhatItCannotUse(t *testing.T) {
	// A tiny file that declares 60,000 × 60,000 pixels.
	bomb := pngOf(t, 1, 1)
	binary.BigEndian.PutUint32(bomb[16:], 60_000)
	binary.BigEndian.PutUint32(bomb[20:], 60_000)
	for name, data := range map[string][]byte{
		"svg":       []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`),
		"truncated": pngOf(t, 100, 100)[:60],
		"huge":      bomb,
		"empty":     nil,
	} {
		if _, err := Prepare(strings.NewReader(string(data))); !errors.Is(err, ErrUnusable) {
			t.Errorf("%s: err = %v, want ErrUnusable", name, err)
		}
	}
}
