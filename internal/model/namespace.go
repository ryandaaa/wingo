package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	RecycleNamespace            = "RecycleBin"
	NetworkNamespace            = "Network"
	NetworkServerPrefix         = "NetworkServer:"
	PortableNamespace           = "PortableDevices"
	PortableFolderPrefix        = "PortableFolder:"
	PortableFilePrefix          = "PortableFile:"
	PortableCopyLimit    uint64 = 8 << 30
	NamespaceRowLimit           = 4096
)

// NamespaceItem identifies shell objects independently of ordinary filesystem
// paths. In particular a recycled item's private $R name is never published as
// a selectable filesystem path or written to CF_HDROP.
type NamespaceItem struct {
	ID, Name, Path, Kind string
	Dir                  bool
	Size                 uint64
	SizeKnown            bool
	PortableCopyable     bool
	Deleted              time.Time
}
type NamespaceListing struct {
	Rows                     []NamespaceItem
	Loading, Loaded, Partial bool
	Error, Title, ParentKey  string
	Revision                 uint64
}
type namespaceViewKey struct {
	key, query, sort string
	desc             bool
	revision         uint64
}

func NamespaceID(key, identity string) string {
	return fmt.Sprintf("ns-%x", sha256.Sum256([]byte(key+"\x00"+identity)))
}

// UNCServer accepts only plain computer names from Windows Network, never a
// namespace URI, device path, share, IP scan range, or command fragment.
func UNCServer(path string) (string, bool) {
	if !strings.HasPrefix(path, `\\`) {
		return "", false
	}
	s := strings.TrimSuffix(path[2:], `\`)
	if s == "" || len(s) > 253 || s == "." || s == ".." || strings.HasPrefix(s, ".") || strings.HasSuffix(s, ".") {
		return "", false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
			return "", false
		}
	}
	if strings.Contains(s, "..") {
		return "", false
	}
	return `\\` + s, true
}
func UNCShare(path string) (server, share string, ok bool) {
	if !strings.HasPrefix(path, `\\`) {
		return "", "", false
	}
	parts := strings.Split(strings.TrimSuffix(path[2:], `\`), `\`)
	if len(parts) != 2 {
		return "", "", false
	}
	server, ok = UNCServer(`\\` + parts[0])
	if !ok || !validName(parts[1]) {
		return "", "", false
	}
	return server, parts[1], true
}
func NetworkItems(paths []string, server string) []NamespaceItem {
	key := NetworkNamespace
	if server != "" {
		key = NetworkServerPrefix + strings.ToLower(server)
	}
	seen := map[string]bool{}
	rows := make([]NamespaceItem, 0, min(len(paths), NamespaceRowLimit))
	for _, raw := range paths {
		path, name, kind := "", "", ""
		if server == "" {
			p, ok := UNCServer(raw)
			if !ok {
				continue
			}
			path, name, kind = p, p[2:], "Computer"
		} else {
			s, n, ok := UNCShare(raw)
			if !ok || !strings.EqualFold(s, server) {
				continue
			}
			path, name, kind = s+`\`+n, n, "Shared folder"
		}
		k := strings.ToLower(path)
		if seen[k] {
			continue
		}
		seen[k] = true
		rows = append(rows, NamespaceItem{ID: NamespaceID(key, k), Name: name, Path: path, Kind: kind, Dir: true})
		if len(rows) >= NamespaceRowLimit {
			break
		}
	}
	return rows
}

// Opaque route keys contain no device serial number or raw object ID.
// The native host must separately resolve a discovered route before opening it.
func PortableNamespaceKey(key string) bool {
	if key == PortableNamespace {
		return true
	}
	token, ok := strings.CutPrefix(key, PortableFolderPrefix+"ns-")
	if !ok || len(token) != 64 {
		return false
	}
	_, err := hex.DecodeString(token)
	return err == nil
}

func NamespaceTitle(special string) string {
	switch special {
	case RecycleNamespace:
		return "Recycle Bin"
	case NetworkNamespace:
		return "Network"
	case PortableNamespace:
		return "Portable devices"
	default:
		if PortableNamespaceKey(special) {
			return "Portable device folder"
		}
		if s, ok := strings.CutPrefix(special, NetworkServerPrefix); ok {
			return s
		}
	}
	return ""
}
func (e *Explorer) NamespaceKey() string {
	s := e.Tab().Special
	if NamespaceTitle(s) != "" {
		return s
	}
	return ""
}
func (e *Explorer) ShowNamespace(key string) bool {
	if !e.ReadOnly {
		return false
	}
	if server, ok := strings.CutPrefix(key, NetworkServerPrefix); ok {
		p, valid := UNCServer(server)
		if !valid {
			return false
		}
		key = NetworkServerPrefix + strings.ToLower(p)
	}
	if NamespaceTitle(key) == "" {
		return false
	}
	t := e.Tab()
	if t.Special == key {
		return true
	}
	t.Back = append(t.Back, t.snapshot())
	t.Forward = nil
	t.Special = key
	t.Current = Location{}
	t.Trail = nil
	t.Query = ""
	t.Multi = nil
	t.Anchor = ""
	return true
}
func (e *Explorer) NamespaceListing() NamespaceListing { return e.namespaces[e.NamespaceKey()] }
func (e *Explorer) BeginNamespace(key string, force bool) bool {
	if !e.ReadOnly || NamespaceTitle(key) == "" {
		return false
	}
	if e.namespaces == nil {
		e.namespaces = map[string]NamespaceListing{}
	}
	old := e.namespaces[key]
	if old.Loading || old.Loaded && !force {
		return false
	}
	// Cap per-process cached locations. Never evict an in-flight request.
	if len(e.namespaces) >= 18 && !old.Loaded {
		for k, v := range e.namespaces {
			if k != key && !v.Loading {
				delete(e.namespaces, k)
				break
			}
		}
		if len(e.namespaces) >= 18 {
			return false
		}
	}
	e.namespaceRev++
	e.namespaces[key] = NamespaceListing{Loading: true, Revision: e.namespaceRev}
	e.namespaceRows = nil
	return true
}
func (e *Explorer) FinishNamespace(key string, result NamespaceListing) {
	if e.namespaces == nil {
		e.namespaces = map[string]NamespaceListing{}
	}
	old, ok := e.namespaces[key]
	if !ok || !old.Loading {
		return
	}
	result.Loading = false
	result.Loaded = true
	if len(result.Rows) > NamespaceRowLimit {
		result.Rows = result.Rows[:NamespaceRowLimit]
		result.Partial = true
	}
	e.namespaceRev++
	result.Revision = e.namespaceRev
	e.namespaces[key] = result
	e.namespaceRows = nil
	if e.NamespaceKey() == key && e.Tab().Current.Selected != "" {
		if _, ok := e.NamespaceEntry(e.Tab().Current.Selected); !ok {
			e.Select("")
		}
	}
}
func (e *Explorer) NamespaceEntry(id string) (NamespaceItem, bool) {
	for _, row := range e.NamespaceListing().Rows {
		if row.ID == id {
			return row, true
		}
	}
	return NamespaceItem{}, false
}
func (e *Explorer) NamespaceRows() []NamespaceItem {
	key := e.NamespaceKey()
	v := e.namespaces[key]
	view := namespaceViewKey{key, strings.ToLower(e.Tab().Query), e.ActiveSort(), e.SortDescending(), v.Revision}
	if e.namespaceRows != nil && view == e.namespaceView {
		return e.namespaceRows
	}
	rows := make([]NamespaceItem, 0, len(v.Rows))
	for _, r := range v.Rows {
		if strings.Contains(strings.ToLower(r.Name), view.query) || strings.Contains(strings.ToLower(r.Path), view.query) {
			rows = append(rows, r)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		cmp := 0
		if key == RecycleNamespace {
			switch view.sort {
			case "Date modified":
				if a.Deleted.Before(b.Deleted) {
					cmp = -1
				} else if a.Deleted.After(b.Deleted) {
					cmp = 1
				}
			case "Size":
				if a.Size < b.Size {
					cmp = -1
				} else if a.Size > b.Size {
					cmp = 1
				}
			case "Type":
				cmp = strings.Compare(a.Kind, b.Kind)
			}
		}
		if cmp == 0 {
			cmp = naturalCompare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		}
		if cmp == 0 {
			cmp = strings.Compare(a.ID, b.ID)
		}
		if view.desc {
			return cmp > 0
		}
		return cmp < 0
	})
	e.namespaceView = view
	e.namespaceRows = rows
	return rows
}
func (e *Explorer) StepNamespace(delta int) bool {
	if e.NamespaceKey() == "" {
		return false
	}
	rows := e.NamespaceRows()
	if len(rows) == 0 {
		return true
	}
	t := e.Tab()
	i := -1
	for j, r := range rows {
		if r.ID == t.Current.Selected {
			i = j
			break
		}
	}
	i = max(0, min(len(rows)-1, i+delta))
	e.Select(rows[i].ID)
	if i < t.Current.Scroll {
		t.Current.Scroll = i
	} else if i >= t.Current.Scroll+5 {
		t.Current.Scroll = i - 4
	}
	return true
}
