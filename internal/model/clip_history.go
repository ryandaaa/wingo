package model

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"image"
	"strings"
	"time"
	"unicode/utf8"
)

const ClipMaxItems = 24
const ClipMaxBytes = 16 * 1024
const ClipMaxImagePixels = 12_000_000
const ClipImageBudget = 48 << 20

type ClipEntry struct {
	ID        uint64
	Text      string
	When      time.Time
	Pinned    bool
	Image     *image.RGBA
	ImageHash [32]byte
}

func (v ClipEntry) Kind() string {
	if v.Image != nil {
		return "image"
	}
	t := strings.TrimSpace(v.Text)
	if strings.Contains(t, ":\\") || strings.HasPrefix(t, "\\\\") {
		return "path"
	}
	for _, p := range []string{"go ", "git ", "npm ", "cargo ", "sudo ", "pip ", "curl ", "cd ", "docker ", "powershell ", "func ", "const "} {
		if strings.HasPrefix(t, p) {
			return "code"
		}
	}
	return "text"
}

type ClipHistory struct {
	Active                    bool
	Entries                   []ClipEntry
	Query                     string
	Scroll                    int
	Selected                  uint64
	ConfirmClear, PasteTarget bool
	next                      uint64
}

func (c *ClipHistory) Start() { c.Active = true }
func (c *ClipHistory) Stop()  { target := c.PasteTarget; *c = ClipHistory{PasteTarget: target} }
func (c *ClipHistory) add(v ClipEntry) bool {
	if !c.Active {
		return false
	}
	for i, row := range c.Entries {
		if (row.Image == nil && v.Image == nil && row.Text == v.Text) || (row.Image != nil && v.Image != nil && row.ImageHash == v.ImageHash && row.Image.Bounds() == v.Image.Bounds()) {
			row.When = v.When
			copy(c.Entries[1:i+1], c.Entries[:i])
			c.Entries[0] = row
			c.Selected = row.ID
			c.Scroll = 0
			return true
		}
	}
	need := 0
	if v.Image != nil {
		need = len(v.Image.Pix)
	}
	if need > ClipImageBudget {
		return false
	}
	bytes := 0
	pinnedCount, pinnedBytes := 0, 0
	for _, row := range c.Entries {
		n := 0
		if row.Image != nil {
			n = len(row.Image.Pix)
		}
		bytes += n
		if row.Pinned {
			pinnedCount++
			pinnedBytes += n
		}
	}
	if pinnedCount >= ClipMaxItems || pinnedBytes+need > ClipImageBudget {
		return false
	}
	for len(c.Entries) >= ClipMaxItems || bytes+need > ClipImageBudget {
		index := -1
		for i := len(c.Entries) - 1; i >= 0; i-- {
			if !c.Entries[i].Pinned {
				index = i
				break
			}
		}
		if index < 0 {
			return false
		}
		if c.Entries[index].Image != nil {
			bytes -= len(c.Entries[index].Image.Pix)
		}
		c.Remove(c.Entries[index].ID)
	}
	c.next++
	v.ID = c.next
	c.Entries = append([]ClipEntry{v}, c.Entries...)
	c.Selected = v.ID
	c.Scroll = 0
	return true
}
func (c *ClipHistory) Add(text string, when time.Time) bool {
	if !c.Active || !utf8.ValidString(text) || len(text) > ClipMaxBytes || strings.TrimSpace(text) == "" || strings.ContainsRune(text, 0) {
		return false
	}
	return c.add(ClipEntry{Text: text, When: when})
}

// Ownership transfers to the in-memory bounded clipboard entry. Caller must
// not mutate the image after handing it to the history.
func (c *ClipHistory) AddImage(im *image.RGBA, when time.Time) bool {
	if im == nil || im.Bounds().Empty() || int64(im.Bounds().Dx())*int64(im.Bounds().Dy()) > ClipMaxImagePixels || len(im.Pix) > ClipImageBudget {
		return false
	}
	return c.add(ClipEntry{Image: im, When: when, ImageHash: sha256.Sum256(im.Pix)})
}
func (c *ClipHistory) Find(id uint64) (ClipEntry, bool) {
	for _, v := range c.Entries {
		if v.ID == id {
			return v, true
		}
	}
	return ClipEntry{}, false
}
func (c *ClipHistory) Pin(id uint64) {
	for i := range c.Entries {
		if c.Entries[i].ID == id {
			c.Entries[i].Pinned = !c.Entries[i].Pinned
			return
		}
	}
}
func (c *ClipHistory) Remove(id uint64) {
	for i := range c.Entries {
		if c.Entries[i].ID == id {
			copy(c.Entries[i:], c.Entries[i+1:])
			c.Entries[len(c.Entries)-1] = ClipEntry{}
			c.Entries = c.Entries[:len(c.Entries)-1]
			if c.Selected == id {
				c.Selected = 0
			}
			return
		}
	}
}
func (c *ClipHistory) ClearRecent() {
	out := make([]ClipEntry, 0, len(c.Entries))
	for _, v := range c.Entries {
		if v.Pinned {
			out = append(out, v)
		}
	}
	c.Entries = out
	c.Scroll = 0
	c.ConfirmClear = false
	c.Selected = 0
}
func (c *ClipHistory) Visible() []ClipEntry {
	q := strings.ToLower(strings.TrimSpace(c.Query))
	out := make([]ClipEntry, 0, len(c.Entries))
	for _, pinned := range []bool{true, false} {
		for _, v := range c.Entries {
			label := v.Text
			if v.Image != nil {
				label = "image screenshot"
			}
			if v.Pinned == pinned && strings.Contains(strings.ToLower(label), q) {
				out = append(out, v)
			}
		}
	}
	return out
}
func (c *ClipHistory) SelectedEntry() (ClipEntry, bool) {
	rows := c.Visible()
	for _, v := range rows {
		if v.ID == c.Selected {
			return v, true
		}
	}
	if len(rows) > 0 {
		return rows[0], true
	}
	return ClipEntry{}, false
}
func (c *ClipHistory) Step(delta int) {
	rows := c.Visible()
	if len(rows) == 0 {
		c.Selected = 0
		return
	}
	i := -1
	for j, v := range rows {
		if v.ID == c.Selected {
			i = j
			break
		}
	}
	if i < 0 {
		i = 0
	} else {
		i = (i + delta + len(rows)) % len(rows)
	}
	c.Selected = rows[i].ID
	if i < c.Scroll {
		c.Scroll = i
	} else if i > c.Scroll+3 {
		c.Scroll = max(0, i-3)
	}
}
func (c *ClipHistory) Select(id uint64) {
	for _, v := range c.Visible() {
		if v.ID == id {
			c.Selected = id
			return
		}
	}
}

// Decode only bounded Windows 24/32-bit uncompressed BGR(A) or documented
// standard BGRA bitfield bitmap. Reject embedded profiles, exotic formats,
// malformed strides, palette images and offsets before allocation.
func DecodeClipboardDIB(raw []byte) (*image.RGBA, error) {
	bad := func() (*image.RGBA, error) { return nil, errors.New("Unsupported or malformed clipboard bitmap") }
	if len(raw) < 40 || len(raw) > ClipImageBudget+256 {
		return bad()
	}
	u := binary.LittleEndian
	header := int(u.Uint32(raw))
	if header != 40 && header != 108 && header != 124 {
		return bad()
	}
	if header > len(raw) {
		return bad()
	}
	w := int64(int32(u.Uint32(raw[4:])))
	sh := int64(int32(u.Uint32(raw[8:])))
	if w <= 0 || sh == 0 || sh == -(1<<31) {
		return bad()
	}
	h := sh
	if h < 0 {
		h = -h
	}
	if w > 20000 || h > 20000 || w*h > ClipMaxImagePixels || u.Uint16(raw[12:]) != 1 {
		return bad()
	}
	bits := int64(u.Uint16(raw[14:]))
	compression := u.Uint32(raw[16:])
	if bits != 24 && bits != 32 {
		return bad()
	}
	if compression != 0 && compression != 3 {
		return bad()
	}
	if u.Uint32(raw[32:]) != 0 {
		return bad()
	}
	off := header
	if compression == 3 {
		if bits != 32 || len(raw) < 52 {
			return bad()
		}
		if u.Uint32(raw[40:]) != 0x00ff0000 || u.Uint32(raw[44:]) != 0x0000ff00 || u.Uint32(raw[48:]) != 0x000000ff {
			return bad()
		}
		if header == 40 {
			off += 12
		}
	}
	if header == 124 && (u.Uint32(raw[112:]) != 0 || u.Uint32(raw[116:]) != 0) {
		return bad()
	}
	stride := ((w*bits + 31) / 32) * 4
	if int64(off)+stride*h > int64(len(raw)) {
		return bad()
	}
	im := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
	for y := int64(0); y < h; y++ {
		sy := y
		if sh > 0 {
			sy = h - 1 - y
		}
		row := raw[int64(off)+sy*stride:]
		dst := im.Pix[y*int64(im.Stride) : (y+1)*int64(im.Stride)]
		for x := int64(0); x < w; x++ {
			i, j := x*(bits/8), x*4
			dst[j] = row[i+2]
			dst[j+1] = row[i+1]
			dst[j+2] = row[i]
			dst[j+3] = 255
		}
	}
	return im, nil
}
