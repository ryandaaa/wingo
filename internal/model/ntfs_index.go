package model

import (
	"context"
	"encoding/binary"
	"errors"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"
)

const NTFSRecordLimit = 750000

type NTFSName struct {
	ID, Parent uint64
	Attributes uint32
	Reason     uint32
	USN        int64
	Name       string
}
type VolumeIndexStat struct {
	Root, Backend, Message string
	Indexed, Skipped       int
	Partial                bool
	JournalID              uint64
	NextUSN                int64
}

// Parse bounded V2 USN records (NTFS). Unsupported versions are rejected;
// no raw buffers are retained after scanning. First 8 bytes are next cursor.
func ParseNTFSNames(buf []byte) (uint64, []NTFSName, error) {
	if len(buf) < 8 {
		return 0, nil, errors.New("short MFT response")
	}
	u := binary.LittleEndian
	next := u.Uint64(buf)
	out := []NTFSName{}
	for pos := 8; pos < len(buf); {
		if len(buf)-pos < 60 {
			return 0, nil, errors.New("truncated NTFS record")
		}
		r := buf[pos:]
		n := int(u.Uint32(r))
		if n < 60 || n > len(r) || n%8 != 0 {
			return 0, nil, errors.New("invalid NTFS record length")
		}
		if u.Uint16(r[4:]) != 2 {
			return 0, nil, errors.New("unsupported NTFS record version")
		}
		ln, of := int(u.Uint16(r[56:])), int(u.Uint16(r[58:]))
		if ln < 2 || ln%2 != 0 || of < 60 || of+ln > n {
			return 0, nil, errors.New("invalid NTFS record name")
		}
		units := make([]uint16, ln/2)
		for i := range units {
			units[i] = u.Uint16(r[of+i*2:])
		}
		name := string(utf16.Decode(units))
		if strings.ContainsRune(name, '\uFFFD') || strings.ContainsRune(name, 0) {
			pos += n
			continue
		}
		out = append(out, NTFSName{ID: u.Uint64(r[8:]), Parent: u.Uint64(r[16:]), Attributes: u.Uint32(r[52:]), Reason: u.Uint32(r[40:]), USN: int64(u.Uint64(r[24:])), Name: name})
		pos += n
	}
	return next, out, nil
}
func IndexEntryFor(path, name string, dir bool) IndexEntry {
	return IndexEntry{Path: path, Name: name, Directory: dir, lowerName: strings.ToLower(name), lowerPath: strings.ToLower(filepath.ToSlash(path))}
}
func IndexExcludeRules(text string) []string {
	text = strings.TrimPrefix(text, "\uFEFF")
	var out []string
	for _, line := range strings.Split(text, "\n") {
		v := strings.ToLower(strings.TrimSpace(line))
		v = strings.ReplaceAll(v, "\\", "/")
		v = strings.TrimRight(v, "/")
		if v != "" && !strings.HasPrefix(v, "#") && len(v) <= 1024 && len(out) < 512 {
			out = append(out, v)
		}
	}
	return out
}
func IndexExcluded(path string, rules []string) bool {
	p := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
	p = strings.TrimRight(p, "/")
	parts := strings.Split(p, "/")
	for _, n := range parts {
		if n == "$recycle.bin" || n == "system volume information" || strings.HasPrefix(n, "$") {
			return true
		}
	}
	for _, r := range rules {
		if strings.Contains(r, "/") || strings.HasSuffix(r, ":") {
			if p == r || strings.HasPrefix(p, r+"/") {
				return true
			}
		} else {
			for _, n := range parts {
				if n == r {
					return true
				}
			}
		}
	}
	return false
}

const ntfsRootMask uint64 = (1 << 48) - 1

func validNTFSName(n string) bool {
	return n != "" && len(n) <= 1024 && n != "." && n != ".." && !strings.ContainsAny(n, "\\/:*?\x00<>|\"")
}

// Resolve only ordinary non-reparse metadata paths, bounded ancestry and no
// orphans/cycles. Query callers must separately authorize filesystem access
// using current normal-user directory list permissions before displaying names.
func ResolveNTFSIndex(ctx context.Context, root string, records map[uint64]NTFSName, rules []string, limit int, progress func(IndexProgress)) FileIndex {
	result := FileIndex{Root: root}
	if limit <= 0 {
		limit = 250000
	}
	if limit > NTFSRecordLimit {
		limit = NTFSRecordLimit
	}
	memo := map[uint64]string{}
	visiting := map[uint64]bool{}
	const unsafeAttrs = 0x400 | 0x1000 | 0x40000 | 0x400000
	var resolve func(uint64, int) string
	resolve = func(id uint64, depth int) string {
		if depth > 64 || ctx.Err() != nil || visiting[id] {
			return ""
		}
		if id&ntfsRootMask == 5 {
			return root
		}
		if p, ok := memo[id]; ok {
			return p
		}
		v, ok := records[id]
		if !ok || !validNTFSName(v.Name) || v.Parent == id || v.Attributes&unsafeAttrs != 0 {
			memo[id] = ""
			return ""
		}
		if v.Parent&ntfsRootMask != 5 {
			if parent, ok := records[v.Parent]; !ok || parent.Attributes&16 == 0 {
				memo[id] = ""
				return ""
			}
		}
		visiting[id] = true
		parent := resolve(v.Parent, depth+1)
		delete(visiting, id)
		if parent == "" {
			memo[id] = ""
			return ""
		}
		p := filepath.Join(parent, v.Name)
		if IndexExcluded(p, rules) {
			memo[id] = ""
			return ""
		}
		memo[id] = p
		return p
	}
	inspected := 0
	last := time.Now()
	for id, v := range records {
		if ctx.Err() != nil {
			result.Canceled = true
			result.Partial = true
			break
		}
		if len(result.Entries) >= limit {
			result.Partial = true
			break
		}
		inspected++
		p := resolve(id, 0)
		if p != "" && id&ntfsRootMask != 5 {
			result.Entries = append(result.Entries, IndexEntryFor(p, v.Name, v.Attributes&16 != 0))
		} else {
			result.Skipped++
		}
		if progress != nil && time.Since(last) > 100*time.Millisecond {
			progress(IndexProgress{len(result.Entries), inspected, result.Skipped})
			last = time.Now()
		}
	}
	if progress != nil {
		progress(IndexProgress{len(result.Entries), inspected, result.Skipped})
	}
	result.Finished = time.Now()
	return result
}

// Apply journal events to a private mutable copy; deletion and old rename
// name are removed before new names are resolved. No registry/volume writes.
func ApplyNTFSChanges(records map[uint64]NTFSName, changes []NTFSName) {
	for _, v := range changes {
		if v.Reason&0x200 != 0 || v.Reason&0x1000 != 0 && v.Reason&0x2000 == 0 {
			delete(records, v.ID)
			continue
		}
		if v.ID != 0 && validNTFSName(v.Name) {
			records[v.ID] = v
		}
	}
}
