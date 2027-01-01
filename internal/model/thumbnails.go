package model

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"time"

	xdraw "golang.org/x/image/draw"
)

const thumbnailLimit = 128
const thumbnailPendingLimit = 32
const thumbnailEdge = 192
const inspectorThumbnailEdge = 768
const inspectorThumbnailLimit = 3
const inspectorPendingLimit = 2

type ThumbKey struct {
	Path     string
	Size     int64
	Modified time.Time
	// Edge is zero for the ordinary file-list cache, or the one bounded
	// larger variant for a selected photo inspector.
	Edge int
}
type ThumbRequest struct {
	Key         ThumbKey
	Root        string
	Generation  uint64
	ShellCache  bool
	DecodePhoto bool
}
type ThumbResult struct {
	ThumbRequest
	Image         image.Image
	Width, Height int
	Err           error
}
type ThumbnailCache struct {
	Generation            uint64
	values                map[ThumbKey]ThumbResult
	pending               map[ThumbKey]bool
	queue                 []ThumbRequest
	order, inspectorOrder []ThumbKey
}

func (v Entry) ThumbKey() ThumbKey { return ThumbKey{Path: v.Path, Size: v.Size, Modified: v.Modified} }
func photoThumbnailEligible(root string, v Entry) bool {
	return !v.Dir && !v.Link && v.InfoKnown && IsPhoto(v.Name) && v.Size >= 1 && v.Size <= 32<<20 && Inside(root, v.Path)
}
func thumbnailKeyEdge(k ThumbKey) int {
	if k.Edge == 0 {
		return thumbnailEdge
	}
	if k.Edge == inspectorThumbnailEdge {
		return inspectorThumbnailEdge
	}
	return 0
}
func (t *ThumbnailCache) GetOrRequest(root string, v Entry, request bool, shellCache ...bool) (ThumbResult, bool) {
	k := v.ThumbKey()
	decode := photoThumbnailEligible(root, v)
	shell := len(shellCache) > 0 && shellCache[0] && ShellCacheCandidate(root, v)
	if !decode && !shell {
		return ThumbResult{}, false
	}
	if r, ok := t.values[k]; ok {
		return r, true
	}
	if request {
		if t.pending == nil {
			t.pending = map[ThumbKey]bool{}
		}
		if !t.pending[k] && len(t.pending) < thumbnailPendingLimit {
			t.pending[k] = true
			t.queue = append(t.queue, ThumbRequest{Key: k, Root: root, Generation: t.Generation, ShellCache: shell, DecodePhoto: decode})
		}
	}
	return ThumbResult{}, false
}

// A larger selected-photo preview prevents a 192px list thumbnail from
// being stretched across a high-DPI inspector. Keep a separate tiny cache
// and pending budget; do not inflate the gallery or list thumbnail memory.
func (t *ThumbnailCache) GetInspectorPhoto(root string, v Entry, request bool, shellCache ...bool) (ThumbResult, bool) {
	if !photoThumbnailEligible(root, v) {
		return t.GetOrRequest(root, v, request, shellCache...)
	}
	low, lowOK := t.GetOrRequest(root, v, false, shellCache...)
	if lowOK && low.Image != nil && low.Width > 0 && low.Height > 0 && max(low.Width, low.Height) <= thumbnailEdge {
		return low, true
	}
	k := v.ThumbKey()
	k.Edge = inspectorThumbnailEdge
	if result, ok := t.values[k]; ok {
		if result.Image != nil {
			return result, true
		}
		return t.GetOrRequest(root, v, request, shellCache...)
	}
	if request {
		if t.pending == nil {
			t.pending = map[ThumbKey]bool{}
		}
		count := 0
		for key := range t.pending {
			if key.Edge == inspectorThumbnailEdge {
				count++
			}
		}
		if !t.pending[k] && count < inspectorPendingLimit {
			t.pending[k] = true
			req := ThumbRequest{Key: k, Root: root, Generation: t.Generation, DecodePhoto: true}
			// Queue the selected preview ahead of ordinary unseen thumbnails.
			t.queue = append([]ThumbRequest{req}, t.queue...)
		}
	}
	return low, lowOK
}
func (t *ThumbnailCache) TakeRequests() []ThumbRequest { q := t.queue; t.queue = nil; return q }
func (t *ThumbnailCache) Apply(r ThumbResult) bool {
	if r.Generation != t.Generation || !t.pending[r.Key] {
		return false
	}
	delete(t.pending, r.Key)
	if r.Image != nil {
		b := r.Image.Bounds()
		edge := thumbnailKeyEdge(r.Key)
		if edge == 0 || b.Dx() < 1 || b.Dy() < 1 || b.Dx() > edge || b.Dy() > edge {
			r.Image = nil
			r.Width = 0
			r.Height = 0
			r.Err = fmt.Errorf("invalid thumbnail result bounds")
		}
	}
	if t.values == nil {
		t.values = map[ThumbKey]ThumbResult{}
	}
	order, limit := &t.order, thumbnailLimit
	if r.Key.Edge == inspectorThumbnailEdge {
		order, limit = &t.inspectorOrder, inspectorThumbnailLimit
	}
	if _, ok := t.values[r.Key]; !ok {
		*order = append(*order, r.Key)
	}
	t.values[r.Key] = r
	for len(*order) > limit {
		delete(t.values, (*order)[0])
		*order = (*order)[1:]
	}
	return true
}
func (t *ThumbnailCache) Invalidate() {
	t.Generation++
	t.values = nil
	t.pending = nil
	t.queue = nil
	t.order = nil
	t.inspectorOrder = nil
}

// Decode only visible regular photo files, under the selected filesystem root.
// The metadata snapshot must match both before and after decoding. Reject large
// images rather than allocating full buffers merely to render tiny thumbnails.
func ReadThumbnail(req ThumbRequest) ThumbResult {
	r := ThumbResult{ThumbRequest: req}
	fail := func(e error) ThumbResult { r.Err = e; return r }
	edge := thumbnailKeyEdge(req.Key)
	if edge == 0 {
		return fail(fmt.Errorf("unsupported thumbnail size"))
	}
	rel, e := filepath.Rel(req.Root, req.Key.Path)
	if e != nil || !filepath.IsLocal(rel) || !IsPhoto(req.Key.Path) {
		return fail(fmt.Errorf("invalid image path"))
	}
	root, e := os.OpenRoot(req.Root)
	if e != nil {
		return fail(e)
	}
	defer root.Close()
	st, e := root.Lstat(rel)
	if e != nil {
		return fail(e)
	}
	if !st.Mode().IsRegular() || st.Size() < 1 || st.Size() > 32<<20 || st.Size() != req.Key.Size || !st.ModTime().Equal(req.Key.Modified) {
		return fail(fmt.Errorf("image changed or exceeds preview limit"))
	}
	f, e := root.Open(rel)
	if e != nil {
		return fail(e)
	}
	defer f.Close()
	cur, e := f.Stat()
	if e != nil || !os.SameFile(st, cur) {
		return fail(fmt.Errorf("image identity changed"))
	}
	config, format, e := image.DecodeConfig(f)
	if e != nil {
		return fail(e)
	}
	if config.Width < 1 || config.Height < 1 || config.Width > 12000 || config.Height > 12000 || int64(config.Width)*int64(config.Height) > 8_000_000 {
		return fail(fmt.Errorf("image exceeds thumbnail decode limit"))
	}
	if _, e = f.Seek(0, 0); e != nil {
		return fail(e)
	}
	rotation, flip := 0, false
	if format == "jpeg" {
		rotation, flip = jpegOrientation(f)
		if _, e = f.Seek(0, 0); e != nil {
			return fail(e)
		}
	}
	im, _, e := image.Decode(f)
	if e != nil {
		return fail(e)
	}
	if im.Bounds().Dx() != config.Width || im.Bounds().Dy() != config.Height {
		return fail(fmt.Errorf("image dimensions changed"))
	}
	cur, e = f.Stat()
	if e != nil || cur.Size() != st.Size() || !cur.ModTime().Equal(st.ModTime()) {
		return fail(fmt.Errorf("image changed during decode"))
	}
	w, h := config.Width, config.Height
	scale := min(1., min(float64(edge)/float64(w), float64(edge)/float64(h)))
	tw, th := max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale))
	base := image.NewRGBA(image.Rect(0, 0, tw, th))
	xdraw.BiLinear.Scale(base, base.Bounds(), im, im.Bounds(), xdraw.Src, nil)
	r.Width, r.Height = w, h
	rotation = (rotation + 4) % 4
	if rotation == 0 && !flip {
		r.Image = base
		return r
	}
	ow, oh := tw, th
	if rotation%2 != 0 {
		ow, oh = th, tw
		r.Width, r.Height = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, ow, oh))
	for y := 0; y < th; y++ {
		for x := 0; x < tw; x++ {
			tx, ty := x, y
			if flip {
				tx = tw - 1 - tx
			}
			switch rotation {
			case 1:
				tx, ty = th-1-ty, tx
			case 2:
				tx, ty = tw-1-tx, th-1-ty
			case 3:
				tx, ty = ty, tw-1-tx
			}
			dst.SetRGBA(tx, ty, base.RGBAAt(x, y))
		}
	}
	r.Image = dst
	return r
}
