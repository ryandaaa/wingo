package model

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestThumbnailBoundedGeneration(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "preview.png")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	if e = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 960, 480))); e != nil {
		t.Fatal(e)
	}
	f.Close()
	rows := ReadListing(ListingRequest{Path: root}).Entries
	if len(rows) != 1 {
		t.Fatal(rows)
	}
	var cache ThumbnailCache
	if _, ok := cache.GetOrRequest(root, rows[0], true); ok {
		t.Fatal("unexpected ready")
	}
	cache.GetOrRequest(root, rows[0], true)
	q := cache.TakeRequests()
	if len(q) != 1 {
		t.Fatal("duplicate request")
	}
	r := ReadThumbnail(q[0])
	if r.Err != nil || r.Image.Bounds().Dx() != 192 || r.Image.Bounds().Dy() != 96 || r.Width != 960 || r.Height != 480 {
		t.Fatalf("%+v", r)
	}
	if !cache.Apply(r) {
		t.Fatal("not applied")
	}
	if v, ok := cache.GetOrRequest(root, rows[0], true); !ok || v.Image == nil {
		t.Fatal("cache miss")
	}
	cache.Invalidate()
	if cache.Apply(r) {
		t.Fatal("stale result applied")
	}
	if _, ok := cache.GetOrRequest(t.TempDir(), rows[0], true); ok || len(cache.TakeRequests()) != 0 {
		t.Fatal("outside root request")
	}
	os.WriteFile(p, []byte("changed"), 0600)
	if v := ReadThumbnail(q[0]); v.Err == nil {
		t.Fatal("changed source")
	}
}
func TestThumbnailCacheCaps(t *testing.T) {
	var cache ThumbnailCache
	root := t.TempDir()
	for i := 0; i < 100; i++ {
		v := Entry{Path: filepath.Join(root, string(rune(1000+i))+".png"), Name: "photo.png", Size: 123, InfoKnown: true}
		cache.GetOrRequest(root, v, true)
	}
	q := cache.TakeRequests()
	if len(q) != thumbnailPendingLimit {
		t.Fatal(len(q))
	}
	for _, r := range q {
		cache.Apply(ThumbResult{ThumbRequest: r})
	}
	for i := 0; i < 5; i++ {
		for j := 0; j < 32; j++ {
			v := Entry{Path: filepath.Join(root, string(rune(2000+i*32+j))+".png"), Name: "photo.png", Size: 123, InfoKnown: true}
			cache.GetOrRequest(root, v, true)
		}
		for _, r := range cache.TakeRequests() {
			cache.Apply(ThumbResult{ThumbRequest: r})
		}
	}
	if len(cache.values) != thumbnailLimit {
		t.Fatal(len(cache.values))
	}
}

func TestShellCacheRequestsAndMissingDimensions(t *testing.T) {
	root := t.TempDir()
	var c ThumbnailCache
	pdf := Entry{Path: filepath.Join(root, "report.pdf"), Name: "report.pdf", InfoKnown: true, Size: 1000}
	c.GetOrRequest(root, pdf, true)
	if len(c.TakeRequests()) != 0 {
		t.Fatal("portable renderer must not request Shell cache")
	}
	c.GetOrRequest(root, pdf, true, true)
	req := c.TakeRequests()
	if len(req) != 1 || !req[0].ShellCache || req[0].DecodePhoto {
		t.Fatal(req)
	}
	r := ThumbResult{ThumbRequest: req[0], Image: image.NewRGBA(image.Rect(0, 0, 120, 150))}
	if !c.Apply(r) {
		t.Fatal("cached preview was rejected")
	}
	if got, ok := c.GetOrRequest(root, pdf, true, true); !ok || got.Image == nil || got.Width != 0 || got.Height != 0 {
		t.Fatal("cached thumbnail is not source dimensions")
	}
	c.Invalidate()
	large := Entry{Path: filepath.Join(root, "huge.png"), Name: "huge.png", InfoKnown: true, Size: 100 << 20}
	c.GetOrRequest(root, large, true, true)
	req = c.TakeRequests()
	if len(req) != 1 || req[0].DecodePhoto || !req[0].ShellCache {
		t.Fatal("large image should only probe cache", req)
	}
}

func TestInspectorPhotoVariantSeparateBoundedAndStaleSafe(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "detail.png")
	im := image.NewRGBA(image.Rect(0, 0, 1200, 600))
	for i := range im.Pix {
		im.Pix[i] = byte((i*19 + 3) % 256)
	}
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(f, im); err != nil {
		t.Fatal(err)
	}
	f.Close()
	entry := ReadListing(ListingRequest{Path: root}).Entries[0]
	var c ThumbnailCache
	c.GetOrRequest(root, entry, true)
	lowReq := c.TakeRequests()[0]
	low := ReadThumbnail(lowReq)
	if low.Err != nil || low.Image.Bounds().Dx() != 192 {
		t.Fatal(low.Err)
	}
	if !c.Apply(low) {
		t.Fatal("low not accepted")
	}
	got, ready := c.GetInspectorPhoto(root, entry, true)
	if !ready || got.Image.Bounds().Dx() != 192 {
		t.Fatal("low fallback not retained")
	}
	c.GetInspectorPhoto(root, entry, true)
	q := c.TakeRequests()
	if len(q) != 1 || q[0].Key.Edge != inspectorThumbnailEdge || q[0].ShellCache {
		t.Fatal("duplicate or wrong selected request", q)
	}
	hi := ReadThumbnail(q[0])
	if hi.Err != nil || hi.Image.Bounds().Dx() != 768 || hi.Image.Bounds().Dy() != 384 || hi.Width != 1200 || hi.Height != 600 {
		t.Fatalf("incorrect high preview %+v", hi)
	}
	if !c.Apply(hi) {
		t.Fatal("high not accepted")
	}
	got, ready = c.GetInspectorPhoto(root, entry, true)
	if !ready || got.Image.Bounds().Dx() != 768 {
		t.Fatal("high variant not used")
	}
	small, ok := c.GetOrRequest(root, entry, false)
	if !ok || small.Image.Bounds().Dx() != 192 {
		t.Fatal("ordinary list cache inflated")
	}
	c.Invalidate()
	if c.Apply(hi) {
		t.Fatal("stale high variant applied")
	}
	got, ready = c.GetInspectorPhoto(t.TempDir(), entry, true)
	if ready || got.Image != nil || len(c.TakeRequests()) != 0 {
		t.Fatal("outside-root inspector read")
	}
}
func TestInspectorThumbnailSeparatePendingAndMemoryBounds(t *testing.T) {
	root := t.TempDir()
	var c ThumbnailCache
	for i := 0; i < 40; i++ {
		entry := Entry{Name: "photo.png", Path: filepath.Join(root, string(rune(3000+i))+".png"), Size: 123, InfoKnown: true}
		c.GetOrRequest(root, entry, true)
	}
	for i := 0; i < 8; i++ {
		entry := Entry{Name: "photo.png", Path: filepath.Join(root, string(rune(4000+i))+".png"), Size: 123, InfoKnown: true}
		c.GetInspectorPhoto(root, entry, true)
	}
	q := c.TakeRequests()
	if len(q) != thumbnailPendingLimit+inspectorPendingLimit || q[0].Key.Edge != inspectorThumbnailEdge || q[1].Key.Edge != inspectorThumbnailEdge {
		t.Fatal("bad request limits or priority", len(q))
	}
	for _, r := range q {
		n := thumbnailKeyEdge(r.Key)
		c.Apply(ThumbResult{ThumbRequest: r, Image: image.NewRGBA(image.Rect(0, 0, n, n))})
	}
	for i := 0; i < 10; i++ {
		entry := Entry{Name: "photo.png", Path: filepath.Join(root, string(rune(5000+i))+".png"), Size: 123, InfoKnown: true}
		c.GetInspectorPhoto(root, entry, true)
		for _, r := range c.TakeRequests() {
			c.Apply(ThumbResult{ThumbRequest: r, Image: image.NewRGBA(image.Rect(0, 0, 768, 768))})
		}
	}
	if len(c.inspectorOrder) != inspectorThumbnailLimit || len(c.order) != thumbnailPendingLimit || len(c.values) != thumbnailPendingLimit+inspectorThumbnailLimit {
		t.Fatal("separate cache not bounded")
	}
	v := Entry{Name: "photo.png", Path: filepath.Join(root, "oversize.png"), Size: 100 << 20, InfoKnown: true}
	c.GetInspectorPhoto(root, v, true, true)
	q = c.TakeRequests()
	if len(q) != 1 || q[0].Key.Edge != 0 || q[0].DecodePhoto || !q[0].ShellCache {
		t.Fatal("large source wrongly requested high decode")
	}
}
