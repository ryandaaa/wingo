//go:build windows

package native

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

const checksumDoneMessage = 0x8061

type checksumReply struct {
	entry    model.Entry
	sequence uintptr
	hash     string
	err      error
}

func checksumMetadata(e model.Entry, info windows.ByHandleFileInformation) bool {
	size := uint64(info.FileSizeHigh)<<32 | uint64(info.FileSizeLow)
	return e.Size >= 0 && size == uint64(e.Size) &&
		e.Modified.Equal(time.Unix(0, info.LastWriteTime.Nanoseconds())) &&
		info.FileAttributes&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_OFFLINE|0x40000|0x400000) == 0
}

// Only a user-selected ordinary local file can be hashed. Pin the ordinary
// parent chain through open, then release it; share read only while hashing
// so writers/deletion cannot silently change the file. No cloud hydration.
func localFileSHA256(ctx context.Context, e model.Entry) (string, error) {
	if !e.InfoKnown || e.Dir || e.Link {
		return "", errors.New("select an ordinary file")
	}
	vol := filepath.VolumeName(e.Path)
	if !filepath.IsAbs(e.Path) || len(vol) != 2 || vol[1] != ':' || !recycleDriveOK(vol+`\`) {
		return "", errors.New("checksum supports local files only")
	}
	drive := vol + `\`
	path, err := model.ValidRestoreDestination(e.Path, drive)
	if err != nil {
		return "", errors.New("unsupported file path")
	}
	parts := strings.Split(path[3:], `\`)
	if len(parts) > 128 || len(parts) == 0 {
		return "", errors.New("unsupported path nesting")
	}
	var pins []windows.Handle
	closePins := func() {
		for i := len(pins) - 1; i >= 0; i-- {
			windows.CloseHandle(pins[i])
		}
		pins = nil
	}
	defer closePins()
	parent := drive
	for i := range parts {
		h, err := recycleOpenDir(parent)
		if err != nil {
			return "", err
		}
		pins = append(pins, h)
		if i < len(parts)-1 {
			parent = filepath.Join(parent, parts[i])
		}
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	attrs, err := windows.GetFileAttributes(name)
	if err != nil || attrs&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_OFFLINE|0x40000|0x400000) != 0 {
		return "", errors.New("checksum unavailable for links or offline files")
	}
	handle, before, err := recycleOpen(path, windows.GENERIC_READ, windows.FILE_SHARE_READ, false)
	if err != nil {
		return "", err
	}
	closePins()
	f := os.NewFile(uintptr(handle), filepath.Base(path))
	if f == nil {
		windows.CloseHandle(handle)
		return "", errors.New("unable to open file")
	}
	defer f.Close()
	if !checksumMetadata(e, before) {
		return "", errors.New("file changed; select it again")
	}
	hash, err := model.SHA256FileContent(ctx, f, e.Size)
	if err != nil {
		return "", err
	}
	var after windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(handle, &after) != nil || !checksumMetadata(e, after) || recycleIdentityOf(after) != recycleIdentityOf(before) {
		return "", errors.New("file changed while hashing")
	}
	return hash, nil
}

func (h *host) beginFileChecksum() bool {
	if h.checksumResults != nil {
		h.state.Status = "Checksum already running"
		return true
	}
	e, ok := h.state.ShellFileEntry()
	if !ok || e.Dir || e.Link {
		h.state.Status = "Select one ordinary local file"
		return true
	}
	seq, _, _ := pClipSequence.Call()
	if seq == 0 {
		h.state.Status = "Clipboard unavailable"
		return true
	}
	h.checksumResults = make(chan checksumReply, 1)
	ch, hwnd := h.checksumResults, h.hwnd
	h.state.Status = "Calculating SHA-256…"
	h.state.FileChecksumActive = true
	h.checksumDiscard = false
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	h.checksumCancel = cancel
	go func() {
		defer recycleQuietThread()()
		defer cancel()
		hash, err := localFileSHA256(ctx, e)
		ch <- checksumReply{entry: e, sequence: seq, hash: hash, err: err}
		pPostMessage.Call(hwnd, checksumDoneMessage, 0, 0)
	}()
	return true
}

func (h *host) finishFileChecksum() {
	if h.checksumResults == nil {
		return
	}
	select {
	case r := <-h.checksumResults:
		h.checksumResults = nil
		h.checksumCancel = nil
		h.state.FileChecksumActive = false
		e, ok := h.state.ShellFileEntry()
		if h.checksumDiscard {
			h.state.Status = "Checksum cancelled"
		} else if !ok || e.Path != r.entry.Path || e.Size != r.entry.Size || !e.Modified.Equal(r.entry.Modified) {
			h.state.Status = "Selection changed; checksum not copied"
		} else if r.err != nil {
			h.state.Status = "Checksum unavailable: " + r.err.Error()
		} else if err := writeClipboardWithSequence(h.hwnd, r.hash, r.sequence); err != nil {
			h.state.Status = err.Error()
		} else {
			h.state.Status = "SHA-256 copied"
		}
	default:
	}
}
