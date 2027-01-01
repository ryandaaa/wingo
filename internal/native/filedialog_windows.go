//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"runtime"
	"unicode/utf16"
	"unsafe"
)

var commonDialogs = windows.NewLazySystemDLL("comdlg32.dll")
var pOpenFileName = commonDialogs.NewProc("GetOpenFileNameW")
var pSaveFileName = commonDialogs.NewProc("GetSaveFileNameW")
var pDialogError = commonDialogs.NewProc("CommDlgExtendedError")

type openFileName struct {
	Size                         uint32
	Owner, Instance              uintptr
	Filter, CustomFilter         *uint16
	MaxCustomFilter, FilterIndex uint32
	File                         *uint16
	MaxFile                      uint32
	FileTitle                    *uint16
	MaxFileTitle                 uint32
	InitialDir, Title            *uint16
	Flags                        uint32
	FileOffset, FileExtension    uint16
	DefaultExt                   *uint16
	CustomData, Hook             uintptr
	Template                     *uint16
	Reserved                     uintptr
	Reserved32, FlagsEx          uint32
}

func chooseFile(hwnd uintptr, filter, title, ext, initial string, save bool) (string, error) {
	f := utf16.Encode([]rune(filter + "\x00\x00"))
	t, _ := windows.UTF16PtrFromString(title)
	de, _ := windows.UTF16PtrFromString(ext)
	buf := make([]uint16, 32768)
	if initial != "" {
		copy(buf, utf16.Encode([]rune(initial)))
	}
	flags := uint32(0x00080000 | 0x00000800 | 0x00000008)
	if save {
		flags |= 2
	} else {
		flags |= 0x00001000
	}
	ofn := openFileName{Size: uint32(unsafe.Sizeof(openFileName{})), Owner: hwnd, Filter: &f[0], FilterIndex: 1, File: &buf[0], MaxFile: uint32(len(buf)), Title: t, DefaultExt: de, Flags: flags}
	proc := pOpenFileName
	if save {
		proc = pSaveFileName
	}
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&ofn)))
	runtime.KeepAlive(f)
	runtime.KeepAlive(buf)
	runtime.KeepAlive(ofn)
	if r == 0 {
		if e, _, _ := pDialogError.Call(); e != 0 {
			return "", fmt.Errorf("file dialog failed (%d)", e)
		}
		return "", nil
	}
	return windows.UTF16ToString(buf), nil
}

// Explorer-compatible picker supports one or many explicit file selections.
// OFN_NOCHANGEDIR keeps the process working directory unchanged and
// OFN_DONTADDTORECENT leaves history to actual open operations.
func chooseFiles(hwnd uintptr, filter, title, initialDir string, multiple bool) ([]string, error) {
	f := utf16.Encode([]rune(filter + "\x00\x00"))
	t, _ := windows.UTF16PtrFromString(title)
	initial, _ := windows.UTF16PtrFromString(initialDir)
	buf := make([]uint16, 32768)
	flags := uint32(0x00080000 | 0x00000800 | 0x00001000 | 0x00000008 | 0x02000000)
	if multiple {
		flags |= 0x00000200
	}
	ofn := openFileName{Size: uint32(unsafe.Sizeof(openFileName{})), Owner: hwnd, Filter: &f[0], FilterIndex: 1, File: &buf[0], MaxFile: uint32(len(buf)), Title: t, InitialDir: initial, Flags: flags}
	r, _, _ := pOpenFileName.Call(uintptr(unsafe.Pointer(&ofn)))
	runtime.KeepAlive(f)
	runtime.KeepAlive(buf)
	runtime.KeepAlive(ofn)
	if r == 0 {
		if e, _, _ := pDialogError.Call(); e != 0 {
			return nil, fmt.Errorf("file dialog failed (%d)", e)
		}
		return nil, nil
	}
	var parts []string
	start := 0
	for i, v := range buf {
		if v != 0 {
			continue
		}
		if i == start {
			break
		}
		parts = append(parts, windows.UTF16ToString(buf[start:i]))
		start = i + 1
		if len(parts) > 129 {
			return nil, fmt.Errorf("select at most 128 files")
		}
	}
	return model.DialogFilePaths(parts)
}
