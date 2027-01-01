//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"os"
	"strings"
)

func (h *host) initPlaces() {
	if !h.state.Explorer.ReadOnly {
		return
	}
	home, e := os.UserHomeDir()
	if e != nil || !strings.EqualFold(home, h.state.Explorer.Root) {
		return
	}
	for _, k := range []struct {
		name, icon string
		id         *windows.KNOWNFOLDERID
	}{
		{"Desktop", "monitor", windows.FOLDERID_Desktop}, {"Downloads", "download", windows.FOLDERID_Downloads}, {"Documents", "file-text", windows.FOLDERID_Documents}, {"Pictures", "image", windows.FOLDERID_Pictures}, {"Music", "music", windows.FOLDERID_Music}, {"Videos", "video", windows.FOLDERID_Videos},
	} {
		if path, err := windows.KnownFolderPath(k.id, windows.KF_FLAG_DONT_VERIFY); err == nil && path != "" {
			h.state.Places = append(h.state.Places, model.Place{Name: k.name, Icon: k.icon, Path: path, Outside: !model.Inside(h.state.Explorer.Root, path)})
		}
	}
	// Discover registered providers only inside a home-scoped Files window;
	// do not add work or connect to a provider during shell/desktop startup.
	if h.state.Window == "Files" && h.state.IndependentWindow() {
		seen := map[string]bool{}
		for _, place := range h.state.Places {
			seen[strings.ToLower(place.Path)] = true
		}
		for _, place := range discoverProviderPlaces(home) {
			if !seen[strings.ToLower(place.Path)] {
				h.state.Places = append(h.state.Places, place)
				seen[strings.ToLower(place.Path)] = true
			}
		}
	}
}

type drivesResult struct {
	drives []model.Drive
	err    error
}

func enumerateDrives() drivesResult {
	mask, e := windows.GetLogicalDrives()
	if e != nil {
		return drivesResult{err: e}
	}
	result := drivesResult{}
	for i := 0; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		path := fmt.Sprintf("%c:\\", 'A'+i)
		p, _ := windows.UTF16PtrFromString(path)
		kind := windows.GetDriveType(p)
		d := model.Drive{Path: path, Label: path}
		switch kind {
		case 2:
			d.Kind = "Removable drive"
		case 3:
			d.Kind = "Local disk"
		case 4:
			d.Kind = "Network drive"
		case 5:
			d.Kind = "Optical drive"
		case 6:
			d.Kind = "RAM disk"
		default:
			d.Kind = "Drive"
		}
		// Avoid probing disconnected network/removable media and triggering dialogs.
		if kind == 3 || kind == 6 {
			var free, total, all uint64
			if e := windows.GetDiskFreeSpaceEx(p, &free, &total, &all); e == nil && total > 0 && free <= total {
				d.Capacity = total
				d.Available = free
				d.SpaceKnown = true
			}
		}
		result.drives = append(result.drives, d)
	}
	return result
}
func (h *host) requestDrives() {
	if h.state.DrivesLoading {
		return
	}
	h.state.DrivesLoading = true
	h.ejectGeneration++
	h.clearEjectCandidates()
	h.state.DrivesError = ""
	if h.driveResults == nil {
		h.driveResults = make(chan drivesResult, 1)
	}
	ch, hwnd := h.driveResults, h.hwnd
	go func() { ch <- enumerateDrives(); pPostMessage.Call(hwnd, 0x8021, 0, 0) }()
}
func (h *host) finishDrives() {
	select {
	case r := <-h.driveResults:
		h.state.Drives = r.drives
		h.state.DrivesLoading = false
		h.state.DrivesLoaded = true
		if r.err != nil {
			h.state.DrivesError = r.err.Error()
		} else {
			h.requestEjectInventory()
		}
	default:
	}
}
