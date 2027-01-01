//go:build windows

package native

import (
	"context"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (h *host) beginDiskScan() {
	root := h.state.Disk.Root
	if root == "" {
		root = h.state.Explorer.Root
		if p := h.state.Explorer.Tab().Current.Path; p != "" {
			root = p
		}
	}
	h.scanDiskRoot(root)
}
func (h *host) scanDiskRoot(root string) {
	if h.state.DiskLoading || root == "" {
		return
	}
	v := filepath.VolumeName(root)
	h.state.DiskPathMode = !(len(v) == 2 && v[1] == ':' && strings.EqualFold(filepath.Clean(root), v+"\\"))
	h.state.DiskLoading = true
	h.state.DiskCancelRequested = false
	h.state.DiskScroll = 0
	h.state.DiskQuery = ""
	h.state.DiskSelected = ""
	allocated := h.state.DiskAllocated
	h.state.Disk = model.DiskReport{Root: root, Allocated: allocated}
	if h.state.DiskOrigin == "" {
		h.state.DiskOrigin = root
	}
	if h.diskResult == nil {
		h.diskResult = make(chan model.DiskReport, 1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.diskCancel = cancel
	ch, hwnd := h.diskResult, h.hwnd
	go func() {
		if allocated {
			volume := filepath.VolumeName(root)
			drive, e := windows.UTF16PtrFromString(volume + "\\")
			local := e == nil && len(volume) == 2 && volume[1] == ':' && filepath.IsAbs(root)
			if local {
				kind := windows.GetDriveType(drive)
				local = kind == windows.DRIVE_FIXED || kind == windows.DRIVE_REMOVABLE
			}
			if !local {
				ch <- model.DiskReport{Root: root, Allocated: true, Err: "Allocated measurement requires a local fixed or removable drive.", Finished: time.Now()}
				pPostMessage.Call(hwnd, 0x8019, 0, 0)
				return
			}
		}
		var cap, free, all uint64
		if p, e := windows.UTF16PtrFromString(root); e == nil {
			if e = windows.GetDiskFreeSpaceEx(p, &free, &cap, &all); e != nil || free > cap {
				cap, free = 0, 0
			}
		}
		publish := func(r model.DiskReport) {
			r.Capacity = cap
			r.Available = free
			ch <- r
			pPostMessage.Call(hwnd, 0x8019, 0, 0)
		}
		var measure model.DiskMeasurer
		if allocated {
			measure = measureDiskAllocation
		}
		publish(model.DiskUsageMeasured(ctx, root, 500000, measure, publish))
	}()
}
func (h *host) finishDiskScan() {
	select {
	case report := <-h.diskResult:
		h.state.Disk = report
		if report.Finished.IsZero() {
			return
		}
		h.state.DiskLoading = false
		h.state.DiskCancelRequested = false
		if h.diskCancel != nil {
			h.diskCancel()
			h.diskCancel = nil
		}
	default:
	}
}
func (h *host) diskAction(a string) bool {
	s := h.state
	switch a {
	case "disk:scan":
		h.beginDiskScan()
	case "disk:cancel":
		if h.diskCancel != nil {
			s.DiskCancelRequested = true
			h.diskCancel()
		}
	case "disk:theme":
		s.Dark = !s.Dark
		h.savePreferences("theme")
	case "disk:allocated", "disk:logical":
		if !s.DiskLoading && s.DiskAllocated != (a == "disk:allocated") {
			s.DiskAllocated = a == "disk:allocated"
			h.beginDiskScan()
		}
	case "disk:path":
		s.DiskPathMode = true
	case "disk:drive":
		s.DiskPathMode = false
	case "disk:choose":
		if s.DiskLoading {
			return true
		}
		if p, e := chooseFolder(h.hwnd, s.Disk.Root, "Choose a drive or folder to scan"); e == nil && p != "" {
			s.DiskOrigin = p
			h.scanDiskRoot(p)
		}
	case "disk:root":
		if s.DiskOrigin != "" {
			h.scanDiskRoot(s.DiskOrigin)
		}
	case "disk:up":
		if parent := filepath.Dir(s.Disk.Root); parent != s.Disk.Root && s.Disk.Root != "" {
			h.scanDiskRoot(parent)
		}
	case "disk:clear-detail":
		s.DiskSelected = ""
	case "disk:clear":
		s.DiskQuery = ""
		s.DiskScroll = 0
	case "disk:name":
		if s.DiskByName {
			s.DiskReverse = !s.DiskReverse
		} else {
			s.DiskByName = true
			s.DiskReverse = false
		}
		s.DiskScroll = 0
	case "disk:size":
		if !s.DiskByName {
			s.DiskReverse = !s.DiskReverse
		} else {
			s.DiskByName = false
			s.DiskReverse = false
		}
		s.DiskScroll = 0
	default:
		if p, ok := strings.CutPrefix(a, "disk:go:"); ok {
			if s.DiskLoading {
				return true
			}
			for _, v := range s.Disk.Visible(s.DiskQuery, false, false) {
				if v.Path == p {
					if v.Directory {
						s.DiskPathMode = true
						h.scanDiskRoot(p)
					} else if info, e := os.Stat(p); e == nil && info.Mode().IsRegular() {
						s.DiskSelected = p
					}
					return true
				}
			}
			return true
		}
		return false
	}
	return true
}
