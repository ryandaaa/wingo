//go:build windows

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const recentRefreshMessage = 0x8040

type recentResult struct {
	allowed, imported bool
	rows              []model.RecentFile
}

func recentRegistryDWORD(hive registry.Key, key, value string) (*uint64, bool) {
	k, err := registry.OpenKey(hive, key, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND) {
			return nil, true
		}
		return nil, false
	}
	defer k.Close()
	v, kind, err := k.GetIntegerValue(value)
	if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		return nil, true
	}
	if err != nil || kind != registry.DWORD {
		return nil, false
	}
	return &v, true
}
func nativeRecentAllowed() bool {
	const explorer = `Software\Microsoft\Windows\CurrentVersion\Explorer`
	const policy = `Software\Microsoft\Windows\CurrentVersion\Policies\Explorer`
	track, a := recentRegistryDWORD(registry.CURRENT_USER, explorer+`\Advanced`, "Start_TrackDocs")
	show, b := recentRegistryDWORD(registry.CURRENT_USER, explorer, "ShowRecent")
	user, c := recentRegistryDWORD(registry.CURRENT_USER, policy, "NoRecentDocsHistory")
	machine, d := recentRegistryDWORD(registry.LOCAL_MACHINE, policy, "NoRecentDocsHistory")
	// Don't bypass an unreadable or malformed privacy setting.
	return a && b && c && d && model.WindowsRecentAllowed(track, show, user, machine)
}
func readWindowsRecent(root string) []model.RecentFile {
	if !nativeRecentAllowed() {
		return nil
	}
	recent, err := windows.KnownFolderPath(windows.FOLDERID_Recent, windows.KF_FLAG_DONT_VERIFY)
	if err != nil {
		return nil
	}
	defer recycleQuietThread()()
	fs, _, err := openLocalIndexRoot(recent)
	if err != nil {
		return nil
	}
	defer fs.Close()
	dir, err := fs.Open(".")
	if err != nil {
		return nil
	}
	defer dir.Close()
	// The Windows Recent folder is normally small. Cap both enumeration and
	// link resolution, not just the final eight rendered rows.
	items, _ := dir.ReadDir(2048)
	type link struct {
		path   string
		opened time.Time
	}
	links := make([]link, 0, min(len(items), 256))
	for _, v := range items {
		if !strings.EqualFold(filepath.Ext(v.Name()), ".lnk") {
			continue
		}
		info, err := fs.Lstat(v.Name())
		if err != nil || !info.Mode().IsRegular() || !model.IndexItemAllowed(info) || info.Size() < 76 || info.Size() > 64<<10 {
			continue
		}
		links = append(links, link{v.Name(), info.ModTime()})
	}
	sort.SliceStable(links, func(i, j int) bool { return links[i].opened.After(links[j].opened) })
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		return nil
	}
	defer pCoUninitialize.Call()
	var rows []model.RecentFile
	seen := map[string]bool{}
	for _, v := range links[:min(128, len(links))] {
		if len(rows) >= 8 {
			break
		}
		linkFile, err := fs.Open(v.path)
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(linkFile, (64<<10)+1))
		linkFile.Close()
		if err != nil || len(data) > 64<<10 {
			continue
		}
		path := rawRecentLinkTarget(data)
		clear(data)
		if path == "" || !filepath.IsAbs(path) || !model.Inside(root, path) {
			continue
		}
		path = filepath.Clean(path)
		volume := filepath.VolumeName(path)
		drive, err := windows.UTF16PtrFromString(volume + `\`)
		if len(volume) != 2 || err != nil || windows.GetDriveType(drive) != windows.DRIVE_FIXED {
			continue
		}
		key := strings.ToLower(path)
		if seen[key] {
			continue
		}
		// No UNC, mapped drives, offline cloud placeholders, junctions or
		// symlink traversal. Reuse the indexed-file safety check.
		f, _, err := openLocalIndexRoot(filepath.Dir(path))
		if err != nil {
			continue
		}
		info, err := f.Lstat(filepath.Base(path))
		f.Close()
		if err != nil || !info.Mode().IsRegular() || !model.IndexItemAllowed(info) {
			continue
		}
		seen[key] = true
		rows = append(rows, model.RecentFile{Path: path, Opened: v.opened, Size: info.Size(), InfoKnown: true})
	}
	return model.RecentRows(root, rows, 8)
}
func (h *host) recentTick() {
	s := h.state
	if h.smoke != nil || !s.NativeMode || !s.Explorer.ReadOnly || h.hwnd == 0 {
		return
	}
	s.RecentManaged = true
	visible := s.Panel == "Start" || s.Panel == "Recent" || (s.Window == "Files" && s.Explorer.Tab().Current.Path == "")
	if h.recentBusy {
		return
	}
	newlyVisible := visible && !h.recentWasVisible
	h.recentWasVisible = visible
	if !newlyVisible && time.Since(h.recentLast) < 8*time.Second {
		return
	}
	h.recentLast = time.Now()
	h.recentBusy = true
	s.RecentLoading = visible && len(s.Recent) == 0
	if h.recentResults == nil {
		h.recentResults = make(chan recentResult, 1)
	}
	ch, hwnd, root := h.recentResults, h.hwnd, s.Explorer.Root
	go func() {
		allowed := nativeRecentAllowed()
		result := recentResult{allowed: allowed}
		if allowed && visible {
			if home, err := os.UserHomeDir(); err == nil && strings.EqualFold(filepath.Clean(home), filepath.Clean(root)) {
				result.imported = true
				result.rows = readWindowsRecent(root)
			}
		}
		ch <- result
		pPostMessage.Call(hwnd, recentRefreshMessage, 0, 0)
	}()
}
func (h *host) applyRecent() {
	select {
	case r := <-h.recentResults:
		h.recentBusy = false
		// Recheck policy when a worker returns: old in-flight results must
		// not repopulate the UI after history access was disabled.
		allowed := r.allowed && nativeRecentAllowed()
		h.state.ApplyWindowsRecent(allowed, r.rows, r.imported)
		h.redraw(h.hwnd)
	default:
	}
}

// Only previously observed recent items can open; re-evaluate both privacy
// switches and local path safety in case the target changed after listing.
func (h *host) openRecentPath(path string) {
	if !h.state.CanOpenRecent(path) {
		return
	}
	if !nativeRecentAllowed() {
		h.state.ApplyWindowsRecent(false, nil, true)
		h.state.Status = "Recent history is turned off"
		return
	}
	defer recycleQuietThread()()
	f, _, err := openLocalIndexRoot(filepath.Dir(path))
	if err != nil {
		h.state.Status = "Recent file is unavailable"
		return
	}
	defer f.Close()
	info, err := f.Lstat(filepath.Base(path))
	if err != nil || !info.Mode().IsRegular() || !model.IndexItemAllowed(info) {
		h.state.Status = "Recent file is unavailable"
		return
	}
	h.openPath(path)
}
