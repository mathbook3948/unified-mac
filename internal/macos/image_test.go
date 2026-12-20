package macos

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestThumbnailPNGScalesTheLongerSide(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 400, 200))
	src.Set(10, 10, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	var thumb []byte
	onMain(func() { thumb = ThumbnailPNG(buf.Bytes(), 80) })
	img, err := png.Decode(bytes.NewReader(thumb))
	if err != nil {
		t.Fatalf("thumbnail is not a PNG: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 80 || b.Dy() != 40 {
		t.Errorf("thumbnail is %dx%d, want 80x40", b.Dx(), b.Dy())
	}
}

func TestThumbnailPNGOfNonImageIsNil(t *testing.T) {
	var thumb []byte
	onMain(func() { thumb = ThumbnailPNG([]byte("not an image"), 80) })
	if thumb != nil {
		t.Errorf("ThumbnailPNG of text = %d bytes, want nil", len(thumb))
	}
}
