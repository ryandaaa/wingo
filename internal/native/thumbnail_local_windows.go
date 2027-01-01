//go:build windows

package native

import (
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Pin ordinary local parents and the file against rename/delete/reparse while
// querying the cached thumbnail. This rejects UNC, network-mapped volumes,
// junctions, symlinks, other reparse points, device paths, and metadata changes.
// Rejected paths stay generic; browsing their metadata remains available.
func localThumbnail(req model.ThumbRequest) (windows.Handle, func(), error) {
	bad := windows.InvalidHandle
	nop := func() {}
	vol := filepath.VolumeName(req.Key.Path)
	if len(vol) != 2 || vol[1] != ':' || !strings.EqualFold(vol, filepath.VolumeName(req.Root)) || !model.Inside(req.Root, req.Key.Path) {
		return bad, nop, errors.New("thumbnail requires an ordinary local path")
	}
	drive := vol + `\`
	path, e := model.ValidRestoreDestination(req.Key.Path, drive)
	if e != nil || !recycleDriveOK(drive) {
		return bad, nop, errors.New("thumbnail unavailable for this drive or path")
	}
	parts := strings.Split(path[3:], `\`)
	if len(parts) > 128 {
		return bad, nop, errors.New("thumbnail path exceeds nesting limit")
	}
	var handles []windows.Handle
	closeAll := func() {
		for i := len(handles) - 1; i >= 0; i-- {
			windows.CloseHandle(handles[i])
		}
	}
	parent := drive
	for i := 0; i < len(parts); i++ {
		h, e := recycleOpenDir(parent)
		if e != nil {
			closeAll()
			return bad, nop, e
		}
		handles = append(handles, h)
		if i < len(parts)-1 {
			parent = filepath.Join(parent, parts[i])
		}
	}
	file, info, e := recycleOpen(path, windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ, false)
	if e != nil {
		closeAll()
		return bad, nop, e
	}
	handles = append(handles, file)
	if !thumbMetadata(req, info) {
		closeAll()
		return bad, nop, errors.New("thumbnail metadata changed")
	}
	return file, closeAll, nil
}
func thumbMetadata(req model.ThumbRequest, info windows.ByHandleFileInformation) bool {
	size := uint64(info.FileSizeHigh)<<32 | uint64(info.FileSizeLow)
	return req.Key.Size > 0 && size == uint64(req.Key.Size) && time.Unix(0, info.LastWriteTime.Nanoseconds()).Equal(req.Key.Modified) && info.FileAttributes&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_OFFLINE|0x40000|0x400000) == 0
}

func readLocalThumbnail(req model.ThumbRequest) model.ThumbResult {
	defer recycleQuietThread()()
	r := model.ThumbResult{ThumbRequest: req}
	h, done, e := localThumbnail(req)
	if e != nil {
		r.Err = e
		return r
	}
	defer done()
	var before, after windows.ByHandleFileInformation
	if e = windows.GetFileInformationByHandle(h, &before); e != nil {
		r.Err = e
		return r
	}
	if req.DecodePhoto || !req.ShellCache {
		r = model.ReadThumbnail(req)
	}
	if r.Image == nil && req.ShellCache {
		r = readCachedShellThumbnail(req)
	}
	if e = windows.GetFileInformationByHandle(h, &after); e != nil || !thumbMetadata(req, after) || recycleIdentityOf(before) != recycleIdentityOf(after) {
		r.Image = nil
		r.Width = 0
		r.Height = 0
		r.Err = errors.New("thumbnail identity changed")
	}
	return r
}
