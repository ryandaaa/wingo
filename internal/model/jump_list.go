package model

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

type JumpAction struct{ ID, Title, Target, Args, Document, AppID string }
type JumpGroup struct {
	Title string
	Items []JumpAction
}
type JumpSnapshot struct {
	Groups  []JumpGroup
	Partial bool
	Status  string
}

const customJumpFooter = 0xbabffbab

var shellLinkGUID = [16]byte{1, 0x14, 2, 0, 0, 0, 0, 0, 0xc0, 0, 0, 0, 0, 0, 0, 0x46}

// Custom destination container format audited against the pinned upstream.
// Only the fixed ShellLink CLSID may be passed to the supplied decoder.
// Unexpected structures, oversized counts and non-progressing reads abort.
func WalkCustomJump(data []byte, decode func(int) (int, JumpAction, bool)) ([]JumpGroup, bool) {
	if len(data) < 12 || len(data) > 1<<20 {
		return nil, false
	}
	read := func(o int) (uint32, bool) {
		if o < 0 || o+4 > len(data) {
			return 0, false
		}
		return binary.LittleEndian.Uint32(data[o : o+4]), true
	}
	v, _ := read(0)
	n, _ := read(4)
	if v != 2 || n > 32 {
		return nil, false
	}
	o := 12
	var out []JumpGroup
	for j := uint32(0); j < n; j++ {
		kind, ok := read(o)
		if !ok {
			return nil, false
		}
		o += 4
		name := "Tasks"
		switch kind {
		case 0:
			if o+2 > len(data) {
				return nil, false
			}
			l := int(binary.LittleEndian.Uint16(data[o : o+2]))
			o += 2
			if l > 512 || o+l*2 > len(data) {
				return nil, false
			}
			raw := make([]uint16, l)
			for i := range raw {
				raw[i] = binary.LittleEndian.Uint16(data[o+2*i:])
			}
			o += l * 2
			name = strings.TrimSpace(string(utf16.Decode(raw)))
			if name == "" {
				name = "App actions"
			}
		case 1:
			if o+4 > len(data) {
				return nil, false
			}
			o += 4
			if f, _ := read(o); f == customJumpFooter {
				o += 4
			}
			continue
		case 2:
		default:
			return nil, false
		}
		count, ok := read(o)
		if !ok || count > 64 {
			return nil, false
		}
		o += 4
		g := JumpGroup{Title: name}
		for k := uint32(0); k < count; k++ {
			if o+16 > len(data) || string(data[o:o+16]) != string(shellLinkGUID[:]) {
				return nil, false
			}
			start := o + 16
			next, item, ok := decode(start)
			if !ok || next <= start || next > len(data) {
				return nil, false
			}
			o = next
			if item.Title != "" && item.Target != "" {
				g.Items = append(g.Items, item)
			}
		}
		if f, _ := read(o); f == customJumpFooter {
			o += 4
		}
		if len(g.Items) > 0 {
			out = append(out, g)
		}
	}
	return out, true
}
func SafeJumpTitle(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || len(v) > 512 || strings.HasPrefix(v, "@") {
		return ""
	}
	for _, r := range v {
		if r < 32 || r == 0x7f {
			return ""
		}
	}
	return v
}
func SameJumpTarget(a, b string) bool {
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if a == "" || b == "" || strings.HasPrefix(a, "\\\\") || strings.HasPrefix(b, "\\\\") {
		return false
	}
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) && strings.EqualFold(filepath.Ext(a), ".exe")
}
func FilterJumpGroups(groups []JumpGroup, exe string) []JumpGroup {
	var out []JumpGroup
	seen := map[string]bool{}
	count := 0
	for _, g := range groups {
		title := SafeJumpTitle(g.Title)
		if title == "" {
			continue
		}
		next := JumpGroup{Title: title}
		for _, item := range g.Items {
			item.Title = SafeJumpTitle(item.Title)
			if item.Title == "" || !SameJumpTarget(item.Target, exe) || len(item.Args) > 8192 || strings.ContainsRune(item.Args, 0) || count >= 24 {
				continue
			}
			id := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(item.Target)) + "\x00" + item.Args + "\x00" + item.Title))
			item.ID = fmt.Sprintf("%x", id[:12])
			if seen[item.ID] {
				continue
			}
			seen[item.ID] = true
			next.Items = append(next.Items, item)
			count++
		}
		if len(next.Items) > 0 {
			out = append(out, next)
		}
	}
	return out
}
func (s JumpSnapshot) Resolve(id string) (JumpAction, bool) {
	for _, g := range s.Groups {
		for _, a := range g.Items {
			if a.ID == id {
				return a, true
			}
		}
	}
	return JumpAction{}, false
}

// JumpDocumentAppID accepts only a unique explicit AUMID observed for the
// selected executable. Never infer a Shell identity from a friendly label.
func JumpDocumentAppID(exe string, candidates []ShortcutIdentity) string {
	id := ""
	for _, c := range candidates {
		if !SameJumpTarget(c.Target, exe) || c.AppID == "" {
			continue
		}
		candidate := c.AppID
		if len(candidate) > 128 || strings.HasPrefix(strings.ToLower(candidate), "wingo.internal.") {
			return ""
		}
		for _, r := range candidate {
			if r <= 32 || r == 0x7f || r == '\\' || r == '/' {
				return ""
			}
		}
		if id != "" && !strings.EqualFold(id, candidate) {
			return ""
		}
		if id == "" {
			id = candidate
		}
	}
	return id
}

// Limit auto-discovered destinations to familiar local document/media types.
// Executables, scripts, links, URL handlers and unknown file types are not
// exposed via this adapter. Native code independently validates local paths.
func JumpDocumentExtension(ext string) bool {
	switch strings.ToLower(ext) {
	case ".txt", ".md", ".pdf", ".doc", ".docx", ".odt", ".rtf", ".xls", ".xlsx", ".ods", ".ppt", ".pptx", ".odp", ".csv", ".epub", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".tif", ".tiff", ".mp3", ".wav", ".flac", ".m4a", ".ogg", ".mp4", ".mkv", ".webm", ".mov", ".avi":
		return true
	}
	return false
}
func NewJumpDocument(exe, appID, document string) (JumpAction, bool) {
	if exe == "" || appID == "" || !JumpDocumentExtension(filepath.Ext(document)) {
		return JumpAction{}, false
	}
	title := SafeJumpTitle(filepath.Base(document))
	if title == "" {
		return JumpAction{}, false
	}
	id := sha256.Sum256([]byte("document\x00" + strings.ToLower(exe) + "\x00" + strings.ToLower(appID) + "\x00" + strings.ToLower(document)))
	return JumpAction{ID: fmt.Sprintf("%x", id[:12]), Title: title, Target: exe, Document: document, AppID: appID}, true
}
