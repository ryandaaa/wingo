package model

import (
	"image"
	"path/filepath"
	"strings"
)

const typeIconLimit = 128
const typeIconPendingLimit = 24

// A file-association icon is a class lookup, never an instance lookup. Only a
// bounded ASCII extension is passed, not the real file, user directory, share,
// executable, shortcut, URL, or path. Directories keep the approved folder art.
func TypeIconKey(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	if len(ext) < 2 || len(ext) > 17 {
		return "file"
	}
	for _, c := range ext[1:] {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '+') {
			return "file"
		}
	}
	switch ext {
	case ".lnk", ".url", ".website", ".scf", ".library-ms", ".search-ms":
		return "file"
	}
	return "file" + ext
}

type TypeIconResult struct {
	Key   string
	Image image.Image
}
type TypeIconCache struct {
	values       map[string]image.Image
	pending      map[string]bool
	queue, order []string
}

func (c *TypeIconCache) GetOrRequest(name string, request bool) image.Image {
	key := TypeIconKey(name)
	if im, ok := c.values[key]; ok {
		return im
	}
	if !request {
		return nil
	}
	if c.pending == nil {
		c.pending = map[string]bool{}
	}
	if !c.pending[key] && len(c.pending) < typeIconPendingLimit {
		c.pending[key] = true
		c.queue = append(c.queue, key)
	}
	return nil
}
func (c *TypeIconCache) TakeRequests() []string { q := c.queue; c.queue = nil; return q }
func (c *TypeIconCache) Apply(r TypeIconResult) bool {
	if !c.pending[r.Key] {
		return false
	}
	delete(c.pending, r.Key)
	if r.Image != nil {
		b := r.Image.Bounds()
		if b.Dx() < 1 || b.Dy() < 1 || b.Dx() > 64 || b.Dy() > 64 {
			r.Image = nil
		}
	}
	if c.values == nil {
		c.values = map[string]image.Image{}
	}
	if _, ok := c.values[r.Key]; !ok {
		c.order = append(c.order, r.Key)
	}
	c.values[r.Key] = r.Image // cache failures too
	for len(c.order) > typeIconLimit {
		delete(c.values, c.order[0])
		c.order = c.order[1:]
	}
	return true
}

// TypeIconProbeValid guards the native worker boundary against accidental
// actual paths. It only accepts the synthetic probe produced above.
func TypeIconProbeValid(key string) bool {
	return key == "file" || strings.HasPrefix(key, "file.") && TypeIconKey(key) == key
}
