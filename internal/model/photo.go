package model

import (
	"errors"
	"fmt"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
	"image"
	stdDraw "image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type PhotoProgress struct {
	Stage         string
	Width, Height int
	Bytes         int64
}
type Photo struct {
	GIF                                                    *GIFPlayback
	GIFPlaying, GIFManual                                  bool
	GIFStatus                                              string
	Progress                                               PhotoProgress
	Gallery, FavoritesOnly, Details, Slideshow, Fullscreen bool
	FolderScanning, FolderPartial                          bool
	Picked, Favorites, LibraryAlbum                        []string
	Uniform                                                bool
	Bytes                                                  int64
	Modified                                               time.Time
	Colors                                                 []string
	Thumbs                                                 map[string]image.Image
	ThumbSeen                                              map[string]bool
	BrowseOffset, FilmOffset                               int
	Path                                                   string
	Image                                                  image.Image
	Format                                                 string
	Album                                                  []string
	Index                                                  int
	Loading                                                bool
	Error                                                  string
	Rotation                                               int // clockwise quarter turns
	Flip                                                   bool
	Zoom                                                   float64 // physical pixels per image pixel; zero means fitted
	PanX, PanY                                             float64 // DIP
}
type PhotoResult struct {
	GIF             *GIFPlayback
	GIFStatus       string
	Path            string
	Bytes           int64
	Modified        time.Time
	Colors          []string
	Image           image.Image
	Format          string
	Album           []string
	Index, Rotation int
	Flip            bool
	Err             error
}

func IsPhoto(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp", ".tif", ".tiff", ".ico", ".heic", ".heif", ".avif":
		return true
	}
	return false
}

// These formats use the Windows imaging component when available; no
// optional codec is installed or claimed to work before successful decode.
func IsWindowsCodecPhoto(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".tif", ".tiff", ".ico", ".heic", ".heif", ".avif":
		return true
	}
	return false
}
func LoadPhoto(path string) PhotoResult { return LoadPhotoObserved(path, nil) }
func LoadPhotoObserved(path string, emit func(PhotoProgress)) PhotoResult {
	return LoadPhotoKnownAlbum(path, emit, nil)
}
func LoadPhotoKnownAlbum(path string, emit func(PhotoProgress), known []string) PhotoResult {
	report := func(p PhotoProgress) {
		if emit != nil {
			emit(p)
		}
	}
	report(PhotoProgress{Stage: "Reading image header"})
	r := PhotoResult{Path: path}
	if !IsPhoto(path) {
		r.Err = errors.New("unsupported image type")
		return r
	}
	if IsWindowsCodecPhoto(path) {
		r.Err = errors.New("This image needs a Windows imaging codec")
		return r
	}
	f, e := os.Open(path)
	if e != nil {
		r.Err = e
		return r
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > 256<<20 {
		r.Err = errors.New("Image must be a regular file up to 256 MiB")
		return r
	}
	conf, format, e := image.DecodeConfig(f)
	if e != nil {
		r.Err = e
		return r
	}
	if conf.Width <= 0 || conf.Height <= 0 || conf.Width > 16000 || conf.Height > 16000 || int64(conf.Width)*int64(conf.Height) > 32_000_000 {
		r.Err = errors.New("image exceeds preview's 32 megapixel limit")
		return r
	}
	report(PhotoProgress{Stage: "Decoding image", Width: conf.Width, Height: conf.Height, Bytes: st.Size()})
	if _, e = f.Seek(0, 0); e != nil {
		r.Err = e
		return r
	}
	if format == "jpeg" {
		r.Rotation, r.Flip = jpegOrientation(f)
		_, _ = f.Seek(0, 0)
	}
	var decoded image.Image
	if format == "gif" {
		// Read and decode the same bounded bytes so the scanned frame
		// metadata cannot be replaced between validation and decoding.
		if st.Size() <= 64<<20 {
			data, readErr := io.ReadAll(io.LimitReader(f, (64<<20)+1))
			if readErr == nil {
				anim, animErr := DecodeBoundedGIF(data)
				if animErr == nil {
					decoded = anim.Image()
					if anim.Count() > 1 {
						r.GIF = anim
					}
				} else {
					r.GIFStatus = animErr.Error()
				}
			} else {
				r.GIFStatus = "Could not read all GIF frames"
			}
		} else {
			r.GIFStatus = "GIF exceeds the 64 MiB animation limit"
		}
		if decoded == nil {
			if _, e = f.Seek(0, 0); e != nil {
				r.Err = e
				return r
			}
			decoded, format, e = image.Decode(f)
			if e == nil && decoded.Bounds().In(image.Rect(0, 0, conf.Width, conf.Height)) && decoded.Bounds() != image.Rect(0, 0, conf.Width, conf.Height) {
				flat := image.NewRGBA(image.Rect(0, 0, conf.Width, conf.Height))
				stdDraw.Draw(flat, decoded.Bounds(), decoded, decoded.Bounds().Min, stdDraw.Src)
				decoded = flat
			}
		}
	} else {
		decoded, format, e = image.Decode(f)
	}
	if e != nil || decoded == nil {
		r.Err = e
		if r.Err == nil {
			r.Err = errors.New("Image could not be decoded")
		}
		return r
	}
	if decoded.Bounds().Dx() != conf.Width || decoded.Bounds().Dy() != conf.Height {
		r.Err = errors.New("image dimensions changed during load")
		return r
	}
	r.Image, r.Format = decoded, format
	r.Bytes = st.Size()
	r.Modified = st.ModTime()
	if len(known) > 0 {
		r = PhotoResultMetadata(r, emit)
		r.Album = append([]string(nil), known...)
		return FinalizePhotoAlbum(r)
	}
	return CompletePhotoResult(r, emit)
}

// CompletePhotoResult shares the bounded album and color metadata path
// between the portable decoder and native Windows codecs.
func PhotoResultMetadata(r PhotoResult, emit func(PhotoProgress)) PhotoResult {
	if r.Image == nil || r.Err != nil {
		return r
	}
	r.Colors = PhotoColors(r.Image)
	if emit != nil {
		emit(PhotoProgress{Stage: "Finding nearby images", Width: r.Image.Bounds().Dx(), Height: r.Image.Bounds().Dy(), Bytes: r.Bytes})
	}
	return r
}
func CompletePhotoResult(r PhotoResult, emit func(PhotoProgress)) PhotoResult {
	if r.Image == nil || r.Err != nil {
		return r
	}
	r = PhotoResultMetadata(r, emit)
	path := r.Path
	dir, e := os.Open(filepath.Dir(path))
	if e == nil {
		defer dir.Close()
		entries, _ := dir.ReadDir(10000)
		for _, v := range entries {
			if len(r.Album) >= 10000 {
				break
			}
			if !v.IsDir() && v.Type()&os.ModeSymlink == 0 && IsPhoto(v.Name()) {
				r.Album = append(r.Album, filepath.Join(filepath.Dir(path), v.Name()))
			}
		}
	}
	return FinalizePhotoAlbum(r)
}
func FinalizePhotoAlbum(r PhotoResult) PhotoResult {
	path := r.Path
	sort.Slice(r.Album, func(i, j int) bool { return strings.ToLower(r.Album[i]) < strings.ToLower(r.Album[j]) })
	found := false
	for i, p := range r.Album {
		if strings.EqualFold(p, path) {
			r.Index = i
			found = true
			break
		}
	}
	if !found {
		r.Album = []string{path}
		r.Index = 0
	}
	return r
}
func (p *Photo) Apply(r PhotoResult) {
	p.Loading = false
	p.Progress = PhotoProgress{}
	p.Path = r.Path
	p.GIF = r.GIF
	p.GIFPlaying = false
	p.GIFManual = false
	p.GIFStatus = r.GIFStatus
	if r.Err != nil {
		p.Error = r.Err.Error()
		p.Image = nil
		return
	}
	p.Image = r.Image
	p.Format = r.Format
	p.Bytes, p.Modified, p.Colors = r.Bytes, r.Modified, r.Colors
	p.Album = r.Album
	p.Index = r.Index
	if len(p.Picked) > 0 {
		for i, v := range p.Picked {
			if strings.EqualFold(v, r.Path) {
				p.Album = append([]string(nil), p.Picked...)
				p.Index = i
				break
			}
		}
	}
	if !p.FavoritesOnly {
		p.LibraryAlbum = append([]string(nil), p.Album...)
	}
	if p.FavoritesOnly {
		for i, v := range p.Favorites {
			if strings.EqualFold(v, r.Path) {
				p.Album = append([]string(nil), p.Favorites...)
				p.Index = i
				break
			}
		}
	}
	p.FilmOffset = 0
	p.Rotation = r.Rotation
	p.Flip = r.Flip
	p.Error = ""
	p.ResetView()
}
func (p *Photo) ResetView() { p.Zoom = 0; p.PanX = 0; p.PanY = 0 }
func (p *Photo) Dimensions() (float64, float64) {
	if p.Image == nil {
		return 0, 0
	}
	b := p.Image.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	if p.Rotation%2 != 0 {
		return h, w
	}
	return w, h
}
func (p *Photo) EffectiveZoom(w, h, scale float64) float64 {
	iw, ih := p.Dimensions()
	if iw <= 0 || ih <= 0 {
		return 1
	}
	if p.Zoom > 0 {
		return p.Zoom
	}
	return min(1., min(w*scale/iw, h*scale/ih))
}
func (p *Photo) clampPan(w, h, scale float64) {
	iw, ih := p.Dimensions()
	z := p.EffectiveZoom(w, h, scale) / scale
	mx, my := max(0., (iw*z-w)/2), max(0., (ih*z-h)/2)
	p.PanX = max(-mx, min(mx, p.PanX))
	p.PanY = max(-my, min(my, p.PanY))
}
func (p *Photo) ZoomAt(w, h, scale, x, y, factor float64) {
	if p.Image == nil || w <= 0 || h <= 0 || scale <= 0 {
		return
	}
	old := p.EffectiveZoom(w, h, scale)
	fit := min(1., min(w*scale/float64(max(1, p.Image.Bounds().Dx())), h*scale/float64(max(1, p.Image.Bounds().Dy()))))
	if p.Rotation%2 != 0 {
		fit = min(1., min(w*scale/float64(p.Image.Bounds().Dy()), h*scale/float64(p.Image.Bounds().Dx())))
	}
	next := max(fit, min(16., old*factor))
	if next <= fit+1e-6 {
		p.ResetView()
		return
	}
	ratio := next / old
	p.PanX = x - (x-p.PanX)*ratio
	p.PanY = y - (y-p.PanY)*ratio
	p.Zoom = next
	p.clampPan(w, h, scale)
}
func (p *Photo) Rotate(delta int)                { p.Rotation = (p.Rotation + delta + 4) % 4; p.ResetView() }
func (p *Photo) Pan(dx, dy, w, h, scale float64) { p.PanX += dx; p.PanY += dy; p.clampPan(w, h, scale) }
func (p *Photo) ToggleActual() {
	if p.Zoom == 0 {
		p.Zoom = 1
		p.PanX = 0
		p.PanY = 0
	} else {
		p.ResetView()
	}
}
func (p *Photo) Neighbor(delta int) string {
	if len(p.Album) == 0 {
		return ""
	}
	next := max(0, min(len(p.Album)-1, p.Index+delta))
	if next == p.Index {
		return ""
	}
	return p.Album[next]
}
func (p *Photo) SizeLabel() string {
	if p.Image == nil {
		return ""
	}
	w, h := p.Dimensions()
	return fmt.Sprintf("%.0f × %.0f", math.Round(w), math.Round(h))
}

func CleanPhotoPaths(paths []string, limit int) []string {
	var out []string
	seen := map[string]bool{}
	total := 0
	for _, p := range paths {
		if len(p) > 2048 || !IsPhoto(p) || seen[strings.ToLower(p)] || len(out) >= limit || total+len(p) > 24000 {
			continue
		}
		out = append(out, p)
		seen[strings.ToLower(p)] = true
		total += len(p)
	}
	return out
}
func (p *Photo) IsFavorite(path string) bool {
	for _, v := range p.Favorites {
		if strings.EqualFold(v, path) {
			return true
		}
	}
	return false
}
func (p *Photo) ToggleFavorite() {
	if p.Path == "" || p.Image == nil {
		return
	}
	if p.IsFavorite(p.Path) {
		var out []string
		for _, v := range p.Favorites {
			if !strings.EqualFold(v, p.Path) {
				out = append(out, v)
			}
		}
		p.Favorites = out
	} else {
		p.Favorites = CleanPhotoPaths(append(p.Favorites, p.Path), 128)
	}
}
func (p *Photo) GalleryPaths() []string {
	if p.FavoritesOnly {
		return p.Favorites
	}
	if len(p.LibraryAlbum) > 0 {
		return p.LibraryAlbum
	}
	return p.Album
}
func (p *Photo) ThumbnailPaths() []string {
	src := p.GalleryPaths()
	start := max(0, p.BrowseOffset-6)
	if !p.Gallery {
		src = p.Album
		start = max(0, p.Index-15+p.FilmOffset)
	}
	if start > len(src) {
		start = len(src)
	}
	end := min(len(src), start+36)
	return append([]string(nil), src[start:end]...)
}

// Decode only bounded local regular files; retain a compact thumbnail rather than a full image.
func LoadPhotoThumbnail(path string) image.Image {
	if !IsPhoto(path) {
		return nil
	}
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > 256<<20 {
		return nil
	}
	cfg, _, e := image.DecodeConfig(f)
	if e != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 16000 || cfg.Height > 16000 || int64(cfg.Width)*int64(cfg.Height) > 32_000_000 {
		return nil
	}
	if _, e = f.Seek(0, 0); e != nil {
		return nil
	}
	im, _, e := image.Decode(f)
	if e != nil || im.Bounds().Dx() != cfg.Width || im.Bounds().Dy() != cfg.Height {
		return nil
	}
	z := min(1., 320./float64(max(cfg.Width, cfg.Height)))
	dst := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(cfg.Width)*z)), max(1, int(float64(cfg.Height)*z))))
	draw.BiLinear.Scale(dst, dst.Bounds(), im, im.Bounds(), draw.Src, nil)
	return dst
}

func PhotoColors(im image.Image) []string {
	if im == nil || im.Bounds().Empty() {
		return nil
	}
	b := im.Bounds()
	type rgb struct{ r, g, b uint32 }
	cs := make([]rgb, 0, 784)
	for y := 0; y < 28; y++ {
		for x := 0; x < 28; x++ {
			r, g, b0, _ := im.At(b.Min.X+x*b.Dx()/28, b.Min.Y+y*b.Dy()/28).RGBA()
			cs = append(cs, rgb{r >> 8, g >> 8, b0 >> 8})
		}
	}
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].r+cs[i].g+cs[i].b < cs[j].r+cs[j].g+cs[j].b })
	var out []string
	for _, q := range []float64{.06, .26, .48, .68, .92} {
		v := cs[int(float64(len(cs))*q)]
		out = append(out, fmt.Sprintf("#%02x%02x%02x", v.r, v.g, v.b))
	}
	return out
}
