//go:build !windows

package model

import "os"

func indexInfoAllowed(info os.FileInfo) bool {
	return info != nil && (info.IsDir() || info.Mode().IsRegular()) && info.Mode()&os.ModeSymlink == 0
}
