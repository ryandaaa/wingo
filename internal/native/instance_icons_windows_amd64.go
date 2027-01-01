//go:build windows && amd64

package native

import (
	"encoding/binary"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"image"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf16"
	"unsafe"
)

var extractHighResIcon = shell32.NewProc("SHDefExtractIconW")
var extractLocalIcon = shell32.NewProc("ExtractIconExW")

// Only ordinary, fixed-drive paths with no reparse/offline components.
// Never ask the Shell to resolve a network shortcut, URL, arbitrary
// handler or server-side file. Do not access UNC or device paths.
func localIconPath(raw string) (string, bool) {
	raw = strings.TrimSpace(strings.Trim(raw, "\""))
	if raw == "" || strings.ContainsRune(raw, 0) {
		return "", false
	}
	if strings.Contains(raw, "%") {
		src, e := windows.UTF16PtrFromString(raw)
		if e != nil {
			return "", false
		}
		buf := make([]uint16, 32768)
		n, e := windows.ExpandEnvironmentStrings(src, &buf[0], uint32(len(buf)))
		if e != nil || n == 0 || n > uint32(len(buf)) {
			return "", false
		}
		raw = windows.UTF16ToString(buf)
	}
	raw = filepath.Clean(raw)
	vol := filepath.VolumeName(raw)
	if len(vol) != 2 || vol[1] != ':' || !filepath.IsAbs(raw) || strings.Contains(raw[2:], ":") {
		return "", false
	}
	root := vol + "\\"
	drive, e := windows.UTF16PtrFromString(root)
	if e != nil || windows.GetDriveType(drive) != windows.DRIVE_FIXED {
		return "", false
	}
	cur := root
	parts := strings.Split(strings.TrimPrefix(raw, root), "\\")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", false
		}
		cur = filepath.Join(cur, part)
		w, e := windows.UTF16PtrFromString(cur)
		if e != nil {
			return "", false
		}
		a, e := windows.GetFileAttributes(w)
		if e != nil || a&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_OFFLINE|0x40000|0x400000) != 0 {
			return "", false
		}
	}
	st, e := os.Lstat(raw)
	if e != nil || !st.Mode().IsRegular() {
		return "", false
	}
	return raw, true
}
func localIconBytes(path string) []byte {
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, (64<<10)+1))
	if e != nil || len(b) > 64<<10 {
		return nil
	}
	return b
}

type localIconSpec struct {
	path  string
	index int32
}

func shortcutIconSpec(data []byte) (icon, target localIconSpec) {
	if len(data) < 76 || len(data) > 64<<10 || data[0] != 0x4c || data[1] != 0 || data[2] != 0 || data[3] != 0 || pRecentMemoryStream.Find() != nil {
		return
	}
	stream, _, _ := pRecentMemoryStream.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	runtime.KeepAlive(data)
	if stream == 0 {
		return
	}
	defer com(stream, 2)
	var link uintptr
	hr, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, uintptr(unsafe.Pointer(&iidShellLinkW)), uintptr(unsafe.Pointer(&link)))
	if failed(hr) || link == 0 {
		return
	}
	defer com(link, 2)
	var persist uintptr
	if failed(com(link, 0, uintptr(unsafe.Pointer(&iidRecentPersistStream)), uintptr(unsafe.Pointer(&persist)))) || persist == 0 {
		return
	}
	defer com(persist, 2)
	if failed(com(persist, 5, stream)) {
		return
	}
	buf := make([]uint16, 32768)
	var index int32
	// IShellLinkW::GetIconLocation; no Resolve or execution.
	if !failed(com(link, 16, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&index)))) {
		icon = localIconSpec{windows.UTF16ToString(buf), index}
	}
	clear(buf)
	// SLGP_RAWPATH only, retaining any environment variable for local validation.
	if !failed(com(link, 3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 4)) {
		target = localIconSpec{windows.UTF16ToString(buf), 0}
	}
	return
}
func urlIconSpec(b []byte) localIconSpec {
	var s localIconSpec
	// Internet shortcuts can be UTF-16LE. Only read local icon metadata,
	// never the URL, shell command or remote icon location.
	text := string(b)
	if len(b) >= 2 && b[0] == 0xff && b[1] == 0xfe {
		w := make([]uint16, (len(b)-2)/2)
		for i := range w {
			w[i] = binary.LittleEndian.Uint16(b[2+2*i:])
		}
		text = string(utf16.Decode(w))
	}
	for _, line := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "iconfile":
			s.path = strings.TrimSpace(v)
		case "iconindex":
			if i, e := strconv.ParseInt(strings.TrimSpace(v), 10, 32); e == nil {
				s.index = int32(i)
			}
		}
	}
	return s
}
func imageFromLocalResource(s localIconSpec) image.Image {
	p, ok := localIconPath(s.path)
	if !ok || !model.IconResourceExt(p) {
		return nil
	}
	u, e := windows.UTF16PtrFromString(p)
	if e != nil {
		return nil
	}
	var icon uintptr
	if extractHighResIcon.Find() == nil {
		hr, _, _ := extractHighResIcon.Call(uintptr(unsafe.Pointer(u)), uintptr(int64(s.index)), 0, uintptr(unsafe.Pointer(&icon)), 0, 96)
		runtime.KeepAlive(u)
		if icon != 0 {
			var im image.Image
			if uint32(hr) == 0 {
				im = bitmapFromIconSized(icon, 96)
			}
			pDestroyIcon.Call(icon)
			if im != nil {
				return im
			}
			icon = 0
		}
	}
	n, _, _ := extractLocalIcon.Call(uintptr(unsafe.Pointer(u)), uintptr(int64(s.index)), uintptr(unsafe.Pointer(&icon)), 0, 1)
	runtime.KeepAlive(u)
	if icon == 0 {
		return nil
	}
	defer pDestroyIcon.Call(icon)
	if n == 0 || uint32(n) == 0xffffffff {
		return nil
	}
	return bitmapFromIcon(icon)
}
func resolvedLocalAppIcon(path string) image.Image {
	// Running exe or explicitly enumerated local desktop/Start shortcut.
	p, ok := localIconPath(path)
	if !ok {
		return nil
	}
	switch strings.ToLower(filepath.Ext(p)) {
	case ".lnk":
		icon, target := shortcutIconSpec(localIconBytes(p))
		if im := imageFromLocalResource(icon); im != nil {
			return im
		}
		return imageFromLocalResource(target)
	case ".url":
		return imageFromLocalResource(urlIconSpec(localIconBytes(p)))
	default:
		return imageFromLocalResource(localIconSpec{p, 0})
	}
}
