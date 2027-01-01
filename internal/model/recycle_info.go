package model

import (
	"encoding/binary"
	"errors"
	"strings"
	"time"
	"unicode/utf16"
)

type RecycleInfo struct {
	Original string
	Size     uint64
	Deleted  time.Time
}

// ParseRecycleInfo follows WinRust's current-user $I metadata format.
// It reads metadata only, never the recycled file's contents. Native enumeration
// and mutations must independently validate the current user's SID and location.
func ParseRecycleInfo(b []byte) (RecycleInfo, error) {
	bad := errors.New("invalid Recycle Bin metadata")
	if len(b) < 24 {
		return RecycleInfo{}, bad
	}
	version := binary.LittleEndian.Uint64(b[:8])
	size := binary.LittleEndian.Uint64(b[8:16])
	ticks := binary.LittleEndian.Uint64(b[16:24])
	start, n := 24, 260
	if version == 2 {
		if len(b) < 28 {
			return RecycleInfo{}, bad
		}
		start = 28
		declared := binary.LittleEndian.Uint32(b[24:28])
		if declared == 0 || declared > 32768 {
			return RecycleInfo{}, bad
		}
		n = int(declared)
	} else if version != 1 {
		return RecycleInfo{}, bad
	}
	if n > (len(b)-start)/2 {
		return RecycleInfo{}, bad
	}
	chars := make([]uint16, 0, n)
	terminated := false
	for i := 0; i < n; i++ {
		v := binary.LittleEndian.Uint16(b[start+i*2 : start+i*2+2])
		if v == 0 {
			terminated = true
			break
		}
		chars = append(chars, v)
	}
	if !terminated || len(chars) == 0 {
		return RecycleInfo{}, bad
	}
	for i := 0; i < len(chars); i++ {
		if chars[i] >= 0xd800 && chars[i] <= 0xdbff {
			if i+1 >= len(chars) || chars[i+1] < 0xdc00 || chars[i+1] > 0xdfff {
				return RecycleInfo{}, bad
			}
			i++
		} else if chars[i] >= 0xdc00 && chars[i] <= 0xdfff {
			return RecycleInfo{}, bad
		}
	}
	name := string(utf16.Decode(chars))
	if strings.TrimSpace(name) == "" {
		return RecycleInfo{}, bad
	}
	// FILETIME ticks are 100 ns since 1601. Divide first to avoid overflow.
	seconds := ticks / 10000000
	if seconds > 265046774399 {
		return RecycleInfo{}, bad
	}
	deleted := time.Unix(int64(seconds)-11644473600, int64(ticks%10000000)*100).UTC()
	return RecycleInfo{Original: name, Size: size, Deleted: deleted}, nil
}

// ValidRestoreDestination accepts ordinary same-volume DOS paths only. The
// actual Windows worker also pins and checks each parent directory, refuses
// reparse points, and renames by handle with ReplaceIfExists=false.
func ValidRestoreDestination(original, drive string) (string, error) {
	bad := errors.New("Unsafe or unsupported original location")
	if len(original) < 4 || len(original) > 32767 || len(drive) != 3 || drive[1] != ':' || drive[2] != '\\' ||
		original[1] != ':' || original[2] != '\\' || !strings.EqualFold(original[:3], drive) {
		return "", bad
	}
	letter := original[0]
	if !(letter >= 'a' && letter <= 'z' || letter >= 'A' && letter <= 'Z') {
		return "", bad
	}
	parts := strings.Split(original[3:], `\`)
	for _, p := range parts {
		if !validName(p) {
			return "", bad
		}
	}
	if strings.EqualFold(parts[0], "$Recycle.Bin") || strings.EqualFold(parts[0], "System Volume Information") {
		return "", bad
	}
	return original, nil
}
