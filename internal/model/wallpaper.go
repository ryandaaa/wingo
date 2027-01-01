package model

import (
	"errors"
	"image"
	"image/color"
	stdDraw "image/draw"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

// A wallpaper is a single explicitly selected local image. No directory scans,
// network requests, stock Windows wallpaper changes, or background indexing.
func CleanWallpaperPath(path string) string {
	if len(path) > 2048 || strings.ContainsRune(path, 0) || !filepath.IsAbs(path) || !IsPhoto(path) || IsWindowsCodecPhoto(path) {
		return ""
	}
	return filepath.Clean(path)
}

func LoadWallpaper(path string) (image.Image, error) {
	path = CleanWallpaperPath(path)
	if path == "" {
		return nil, errors.New("Choose a local PNG, JPEG, WebP, BMP or GIF image")
	}
	before, err := os.Lstat(path)
	if err != nil || !IndexItemAllowed(before) || !before.Mode().IsRegular() || before.Size() > 64<<20 {
		return nil, errors.New("Choose an available local image under 64 MiB")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !os.SameFile(before, info) || info.Size() != before.Size() {
		return nil, errors.New("Image changed before it could be opened")
	}
	cfg, format, err := image.DecodeConfig(f)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 12000 || cfg.Height > 12000 || int64(cfg.Width)*int64(cfg.Height) > 16_000_000 {
		return nil, errors.New("Image is invalid or exceeds 16 megapixels")
	}
	if _, err = f.Seek(0, 0); err != nil {
		return nil, err
	}
	rot, flip := 0, false
	if format == "jpeg" {
		rot, flip = jpegOrientation(f)
		if _, err = f.Seek(0, 0); err != nil {
			return nil, err
		}
	}
	im, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	if im.Bounds().Dx() != cfg.Width || im.Bounds().Dy() != cfg.Height {
		return nil, errors.New("Image dimensions changed")
	}
	after, err := f.Stat()
	if err != nil || !os.SameFile(info, after) || info.Size() != after.Size() || !info.ModTime().Equal(after.ModTime()) {
		return nil, errors.New("Image changed while reading")
	}
	// Retain at most 2560 pixels on the long edge. Flatten transparent
	// sources to a neutral backdrop before composing the desktop.
	z := min(1., 2560./float64(max(cfg.Width, cfg.Height)))
	w, h := max(1, int(float64(cfg.Width)*z)), max(1, int(float64(cfg.Height)*z))
	flat := image.NewRGBA(image.Rect(0, 0, w, h))
	stdDraw.Draw(flat, flat.Bounds(), image.NewUniform(color.RGBA{36, 37, 40, 255}), image.Point{}, stdDraw.Src)
	draw.BiLinear.Scale(flat, flat.Bounds(), im, im.Bounds(), stdDraw.Over, nil)
	if rot == 0 && !flip {
		return flat, nil
	}
	dw, dh := w, h
	if rot%2 != 0 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx := x
			if flip {
				sx = w - 1 - x
			}
			xx, yy := x, y
			switch rot {
			case 1:
				xx, yy = h-1-y, x
			case 2:
				xx, yy = w-1-x, h-1-y
			case 3:
				xx, yy = y, w-1-x
			}
			dst.SetRGBA(xx, yy, flat.RGBAAt(sx, y))
		}
	}
	return dst, nil
}
