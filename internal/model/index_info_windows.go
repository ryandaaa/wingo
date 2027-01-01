//go:build windows

package model

import (
	"os"
	"syscall"
)

func indexInfoAllowed(info os.FileInfo) bool {
	if info == nil || (!info.IsDir() && !info.Mode().IsRegular()) || info.Mode()&os.ModeSymlink != 0 {
		return false
	}
	if a, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return a.FileAttributes&(0x400|0x1000|0x40000|0x400000) == 0 // reparse/offline/recall
	}
	// If Windows did not provide attributes, don't traverse or index it.
	return false
}
