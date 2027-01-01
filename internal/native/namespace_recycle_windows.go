//go:build windows

package native

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

const recycleMetadataLimit = 28 + 32768*2
const recycleDirScanLimit = 32768

type recycleIdentity struct{ Volume, High, Low uint32 }
type recycleNativeItem struct {
	Drive, SID, MetaName, DataName string
	Info                           model.RecycleInfo
	Hash                           [32]byte
	DataIdentity                   recycleIdentity
	Directory                      bool
}

func recycleIdentityOf(info windows.ByHandleFileInformation) recycleIdentity {
	return recycleIdentity{info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow}
}
func currentRecycleSID() (string, error) {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return "", err
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil {
		return "", err
	}
	sid := user.User.Sid.String()
	if !strings.HasPrefix(sid, "S-1-") || strings.ContainsAny(sid, `\/:.`) {
		return "", errors.New("Current user SID unavailable")
	}
	return sid, nil
}
func recycleDriveOK(drive string) bool {
	p, e := windows.UTF16PtrFromString(drive)
	if e != nil {
		return false
	}
	t := windows.GetDriveType(p)
	return t == windows.DRIVE_FIXED || t == windows.DRIVE_REMOVABLE
}

var pSetThreadErrorMode = kernel32.NewProc("SetThreadErrorMode")

// Suppress no-media modal dialogs for removable drives on this worker only.
func recycleQuietThread() func() {
	runtime.LockOSThread()
	old := uint32(0)
	changed := false
	if pSetThreadErrorMode.Find() == nil {
		r, _, _ := pSetThreadErrorMode.Call(1|0x8000, uintptr(unsafe.Pointer(&old)))
		changed = r != 0
	}
	return func() {
		if changed {
			pSetThreadErrorMode.Call(uintptr(old), 0)
		}
		runtime.UnlockOSThread()
	}
}
func recycleOpen(path string, access, share uint32, wantDir bool) (windows.Handle, windows.ByHandleFileInformation, error) {
	var info windows.ByHandleFileInformation
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return windows.InvalidHandle, info, err
	}
	h, err := windows.CreateFile(p, access, share, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return windows.InvalidHandle, info, err
	}
	err = windows.GetFileInformationByHandle(h, &info)
	if err == nil && (info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || (info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0) != wantDir) {
		err = errors.New("Links or unexpected file types are not supported")
	}
	if err != nil {
		windows.CloseHandle(h)
		return windows.InvalidHandle, info, err
	}
	return h, info, nil
}
func recycleReadMetadata(h windows.Handle, info windows.ByHandleFileInformation) (model.RecycleInfo, [32]byte, error) {
	var hash [32]byte
	size := uint64(info.FileSizeHigh)<<32 | uint64(info.FileSizeLow)
	if size < 24 || size > recycleMetadataLimit {
		return model.RecycleInfo{}, hash, errors.New("Invalid Recycle Bin metadata size")
	}
	buf := make([]byte, int(size))
	var done uint32
	if err := windows.ReadFile(h, buf, &done, nil); err != nil {
		return model.RecycleInfo{}, hash, err
	}
	if int(done) != len(buf) {
		return model.RecycleInfo{}, hash, io.ErrUnexpectedEOF
	}
	meta, err := model.ParseRecycleInfo(buf)
	return meta, sha256.Sum256(buf), err
}
func recycleTokenName(name string) bool {
	return len(name) > 2 && len(name) <= 255 && !strings.ContainsAny(name, `\/:<>|?*"`) && !strings.HasSuffix(name, ".") && !strings.HasSuffix(name, " ") && strings.IndexFunc(name, unicode.IsControl) < 0
}
func recycleOpenDir(path string) (windows.Handle, error) {
	h, _, e := recycleOpen(path, windows.FILE_READ_ATTRIBUTES|windows.FILE_GENERIC_EXECUTE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, true)
	return h, e
}
func enumerateRecycleNamespace() (model.NamespaceListing, map[string]recycleNativeItem) {
	result := model.NamespaceListing{}
	nativeRows := map[string]recycleNativeItem{}
	defer recycleQuietThread()()
	sid, err := currentRecycleSID()
	if err != nil {
		result.Error = "Cannot read the current user's Recycle Bin"
		return result, nativeRows
	}
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		result.Error = "Cannot enumerate local drives"
		return result, nativeRows
	}
	bad := 0
	for i := 0; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		if len(result.Rows) >= model.NamespaceRowLimit {
			result.Partial = true
			break
		}
		drive := fmt.Sprintf("%c:\\", 'A'+i)
		if !recycleDriveOK(drive) {
			continue
		}
		root := filepath.Join(drive, "$Recycle.Bin")
		bin := filepath.Join(root, sid)
		p, err := windows.UTF16PtrFromString(root)
		if err != nil {
			continue
		}
		attrs, err := windows.GetFileAttributes(p)
		if err != nil {
			if !os.IsNotExist(err) {
				bad++
			}
			continue
		}
		if attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || attrs&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
			bad++
			continue
		}
		bh, err := recycleOpenDir(bin)
		if err != nil {
			if !os.IsNotExist(err) {
				bad++
			}
			continue
		}
		result.Partial = scanRecycleDir(bin, drive, sid, &result, nativeRows) || result.Partial
		windows.CloseHandle(bh)
	}
	if bad > 0 {
		result.Partial = true
		result.Error = "Some drive bins are unavailable"
	}
	return result, nativeRows
}

type recyclePair struct {
	name string
	dir  bool
}

func scanRecycleDir(bin, drive, sid string, result *model.NamespaceListing, nativeRows map[string]recycleNativeItem) bool {
	dir, err := os.Open(bin)
	if err != nil {
		return true
	}
	defer dir.Close()
	data := map[string]recyclePair{}
	var metadata []string
	count := 0
	partial := false
	for count < recycleDirScanLimit {
		batch, e := dir.ReadDir(min(512, recycleDirScanLimit-count))
		count += len(batch)
		for _, de := range batch {
			name := de.Name()
			if !recycleTokenName(name) {
				continue
			}
			switch strings.ToUpper(name[:2]) {
			case "$I":
				if !de.IsDir() {
					metadata = append(metadata, name)
				}
			case "$R":
				data[strings.ToLower(name[2:])] = recyclePair{name, de.IsDir()}
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			partial = true
			break
		}
		if len(batch) == 0 {
			break
		}
	}
	if count >= recycleDirScanLimit {
		partial = true
	}
	for _, metaName := range metadata {
		if len(result.Rows) >= model.NamespaceRowLimit {
			partial = true
			break
		}
		pair, ok := data[strings.ToLower(metaName[2:])]
		if !ok {
			continue
		}
		mh, mi, e := recycleOpen(filepath.Join(bin, metaName), windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, false)
		if e != nil {
			partial = true
			continue
		}
		meta, hash, e := recycleReadMetadata(mh, mi)
		windows.CloseHandle(mh)
		if e != nil {
			partial = true
			continue
		}
		// Query $R attributes/identity only; never open data for content reads.
		dh, di, e := recycleOpen(filepath.Join(bin, pair.name), windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, pair.dir)
		if e != nil {
			partial = true
			continue
		}
		windows.CloseHandle(dh)
		id := model.NamespaceID(model.RecycleNamespace, strings.ToLower(filepath.Join(bin, metaName))+fmt.Sprintf(":%x", hash))
		kind := "File"
		if pair.dir {
			kind = "Folder"
		}
		name := filepath.Base(meta.Original)
		result.Rows = append(result.Rows, model.NamespaceItem{ID: id, Name: name, Path: meta.Original, Kind: kind, Dir: pair.dir, Size: meta.Size, Deleted: meta.Deleted})
		nativeRows[id] = recycleNativeItem{drive, sid, metaName, pair.name, meta, hash, recycleIdentityOf(di), pair.dir}
	}
	return partial
}

// FileRenameInformation requests ReplaceIfExists=false and uses a pinned destination
// directory HANDLE, not a path-based move. Existing files can never be
// overwritten. Handles are re-opened and their identities/metadata rechecked.
type recycleRenameInfo struct {
	Flags  uint32
	Root   windows.Handle
	Length uint32
	Name   [1]uint16
}

func renameRecycleHandle(source, parent windows.Handle, name string) error {
	if parent == 0 || parent == windows.InvalidHandle {
		return errors.New("Missing verified target directory")
	}
	return nativeRenameHandle(source, parent, name)
}

// Same-parent renames use the native simple-name form with RootDirectory
// null, not Win32's process-CWD-relative form. The caller pins the source's
// parent; replacement remains false. See FILE_RENAME_INFORMATION.
func renameSameParentHandle(source, parent windows.Handle, name string) error {
	if parent == 0 || parent == windows.InvalidHandle {
		return errors.New("Missing verified source directory")
	}
	return nativeRenameHandle(source, 0, name)
}

func nativeRenameHandle(source, parent windows.Handle, name string) error {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `\/:`) {
		return errors.New("Invalid relative file name")
	}
	wide, e := windows.UTF16FromString(name)
	if e != nil {
		return e
	}
	buf := make([]byte, int(unsafe.Sizeof(recycleRenameInfo{}))+len(wide)*2)
	hdr := (*recycleRenameInfo)(unsafe.Pointer(&buf[0]))
	hdr.Root = parent
	hdr.Length = uint32((len(wide) - 1) * 2)
	off := unsafe.Offsetof(recycleRenameInfo{}.Name)
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(&buf[off])), len(wide)), wide)
	var status windows.IO_STATUS_BLOCK
	e = windows.NtSetInformationFile(source, &status, &buf[0], uint32(len(buf)), windows.FileRenameInformation)
	runtime.KeepAlive(buf)
	return e
}
func restoreRecycleItem(item recycleNativeItem) (string, error) {
	defer recycleQuietThread()()
	sid, err := currentRecycleSID()
	if err != nil || item.SID != sid {
		return "", errors.New("Current user no longer matches")
	}
	dest, err := model.ValidRestoreDestination(item.Info.Original, item.Drive)
	if err != nil {
		return "", err
	}
	if !recycleDriveOK(item.Drive) || !recycleTokenName(item.MetaName) || !recycleTokenName(item.DataName) ||
		!strings.EqualFold(item.MetaName[:2], "$I") || !strings.EqualFold(item.DataName[:2], "$R") || !strings.EqualFold(item.MetaName[2:], item.DataName[2:]) {
		return "", errors.New("Recycle Bin item no longer matches")
	}
	// Pin all parent directories against rename/delete while the operation is
	// active. Refuse junctions, mount points and links instead of resolving
	// an original location differently from the one shown in the confirmation.
	var pinned []windows.Handle
	defer func() {
		for i := len(pinned) - 1; i >= 0; i-- {
			windows.CloseHandle(pinned[i])
		}
	}()
	pin := func(path string) (windows.Handle, error) {
		h, e := recycleOpenDir(path)
		if e == nil {
			pinned = append(pinned, h)
		}
		return h, e
	}
	drive, err := pin(item.Drive)
	if err != nil {
		return "", err
	}
	root := filepath.Join(item.Drive, "$Recycle.Bin")
	if _, err := pin(root); err != nil {
		return "", err
	}
	bin := filepath.Join(root, sid)
	if _, err := pin(bin); err != nil {
		return "", err
	}
	// Hold metadata open against writers/deleters. After a successful move
	// mark only this verified metadata handle for deletion, never the $R file.
	mh, mi, err := recycleOpen(filepath.Join(bin, item.MetaName), windows.GENERIC_READ|windows.DELETE, windows.FILE_SHARE_READ, false)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(mh)
	meta, hash, err := recycleReadMetadata(mh, mi)
	if err != nil || hash != item.Hash || meta.Original != item.Info.Original {
		return "", errors.New("Recycle metadata changed; refresh and try again")
	}
	dh, di, err := recycleOpen(filepath.Join(bin, item.DataName), windows.DELETE|windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ, item.Directory)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(dh)
	identity := recycleIdentityOf(di)
	if identity != item.DataIdentity || identity.High == 0 && identity.Low == 0 {
		return "", errors.New("The recycled item changed; refresh and try again")
	}
	parts := strings.Split(dest[3:], `\`)
	parentPath := item.Drive
	parent := drive
	for _, part := range parts[:len(parts)-1] {
		parentPath = filepath.Join(parentPath, part)
		parent, err = pin(parentPath)
		if err != nil {
			return "", fmt.Errorf("Original parent is unavailable: %w", err)
		}
	}
	if err := renameRecycleHandle(dh, parent, parts[len(parts)-1]); err != nil {
		return "", fmt.Errorf("Windows rename failed (no overwrite): %w", err)
	}
	// Item is now restored. A metadata cleanup error does not imply a failed
	// restore; report the distinction and leave the old metadata untouched.
	deleteFlag := byte(1)
	if err := windows.SetFileInformationByHandle(mh, windows.FileDispositionInfo, &deleteFlag, 1); err != nil {
		return "Item restored; Windows could not clean up its old Recycle Bin metadata", nil
	}
	return "", nil
}
