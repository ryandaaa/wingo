//go:build windows

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
	"unicode/utf16"
	"unsafe"
)

var pFileDragPoint = shell32.NewProc("DragQueryPoint")
var pDragQuery = shell32.NewProc("DragQueryFileW")
var pDragAccept = shell32.NewProc("DragAcceptFiles")
var pDragFinish = shell32.NewProc("DragFinish")
var pRegisterClip = user32.NewProc("RegisterClipboardFormatW")

type dropFilesHeader struct {
	Offset          uint32
	X, Y            int32
	NonClient, Wide uint32
}

func readDrop(h uintptr) ([]string, error) {
	n, _, _ := pDragQuery.Call(h, 0xffffffff, 0, 0)
	if n == 0 || n > 128 {
		return nil, errors.New("no supported file paths in clipboard/drop")
	}
	paths := make([]string, 0, n)
	for i := uintptr(0); i < n; i++ {
		l, _, _ := pDragQuery.Call(h, i, 0, 0)
		if l == 0 || l > 32767 {
			return nil, errors.New("A dropped path is invalid or too long")
		}
		buf := make([]uint16, l+1)
		r, _, _ := pDragQuery.Call(h, i, uintptr(unsafe.Pointer(&buf[0])), l+1)
		if r == 0 || r > l {
			return nil, errors.New("A dropped path could not be read")
		}
		paths = append(paths, string(utf16.Decode(buf[:r])))
	}
	if len(paths) == 0 {
		return nil, errors.New("no files to import")
	}
	return paths, nil
}
func readFileClipboard(hwnd uintptr) ([]string, error) {
	if r, _, _ := pOpenClip.Call(hwnd); r == 0 {
		return nil, errors.New("clipboard is busy")
	}
	defer pCloseClip.Call()
	h, _, _ := pGetClip.Call(15)
	if h == 0 {
		return nil, errors.New("clipboard contains no files")
	}
	return readDrop(h)
}
func globalBuffer(size uintptr, write func([]byte)) uintptr {
	h, _, _ := pGlobalAlloc.Call(2, size)
	if h == 0 {
		return 0
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		pGlobalFree.Call(h)
		return 0
	}
	write(unsafe.Slice((*byte)(unsafe.Pointer(p)), int(size)))
	pGlobalUnlock.Call(h)
	return h
}
func writeFileClipboard(hwnd uintptr, paths []string, cut bool) error {
	var units []uint16
	for _, p := range paths {
		units = append(units, utf16.Encode([]rune(p))...)
		units = append(units, 0)
	}
	units = append(units, 0)
	if len(paths) == 0 {
		return errors.New("select a file")
	}
	size := unsafe.Sizeof(dropFilesHeader{})
	n := size + uintptr(len(units)*2)
	h := globalBuffer(n, func(b []byte) {
		header := (*dropFilesHeader)(unsafe.Pointer(&b[0]))
		*header = dropFilesHeader{Offset: uint32(size), Wide: 1}
		copy(unsafe.Slice((*uint16)(unsafe.Pointer(&b[size])), len(units)), units)
	})
	if h == 0 {
		return errors.New("file clipboard allocation failed")
	}
	owned := true
	defer func() {
		if owned {
			pGlobalFree.Call(h)
		}
	}()
	if r, _, _ := pOpenClip.Call(hwnd); r == 0 {
		return errors.New("clipboard is busy")
	}
	defer pCloseClip.Call()
	if r, _, _ := pEmptyClip.Call(); r == 0 {
		return errors.New("clipboard unavailable")
	}
	if r, _, _ := pSetClip.Call(15, h); r == 0 {
		return errors.New("file clipboard copy failed")
	}
	owned = false
	// Tell Explorer whether the preview selection was copied or cut.
	formatName := append(utf16.Encode([]rune("Preferred DropEffect")), 0)
	format, _, _ := pRegisterClip.Call(uintptr(unsafe.Pointer(&formatName[0])))
	if format != 0 {
		effect := globalBuffer(4, func(b []byte) {
			*(*uint32)(unsafe.Pointer(&b[0])) = 1
			if cut {
				*(*uint32)(unsafe.Pointer(&b[0])) = 2
			}
		})
		if effect != 0 {
			if r, _, _ := pSetClip.Call(format, effect); r == 0 {
				pGlobalFree.Call(effect)
			}
		}
	}
	return nil
}
func (h *host) fileAction(cmd string) bool {
	if h.state.Explorer.FindLocked {
		return true
	}
	if h.namespaceAction("fileop:" + cmd) {
		return true
	}
	if h.liveFileAction("fileop:" + cmd) {
		return true
	}
	ex := &h.state.Explorer
	switch cmd {
	case "copy", "cut":
		paths := ex.SelectedPaths()
		if len(paths) == 0 || len(paths) > 128 {
			h.state.Status = "Select an item"
			return true
		}
		if ex.ReadOnly && cmd == "cut" {
			h.state.Status = "Read-only filesystem"
			return true
		}
		// Do not advertise MOVE to external Explorer: preview temp files must remain recoverable.
		if !ex.ReadOnly {
			if err := ex.Copy(cmd == "cut"); err != nil {
				h.state.Status = err.Error()
				return true
			}
		}
		if err := writeFileClipboard(h.hwnd, paths, false); err != nil {
			h.state.Status = err.Error()
		} else {
			h.state.Status = ""
		}
		return true
	case "paste":
		list, err := readFileClipboard(h.hwnd)
		if err != nil {
			h.state.Status = err.Error()
			return true
		}
		internal := ex.ClipboardPaths()
		same := len(list) == len(internal)
		if same {
			for i, p := range list {
				if !strings.EqualFold(p, internal[i]) || !model.Inside(ex.Root, p) {
					same = false
					break
				}
			}
		}
		if same {
			h.state.Act("fileop:paste")
			return true
		}
		h.beginImport(list)
		return true
	}
	return false
}
