//go:build windows

package native

import (
	"strings"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

type ejectScanResult struct {
	generation uint64
	candidates []model.EjectCandidate
}

func (h *host) clearEjectCandidates() {
	h.ejectCandidates = nil
	for i := range h.state.Drives {
		h.state.Drives[i].EjectToken = ""
	}
}
func (h *host) requestEjectInventory() {
	if h.ejectScanBusy || h.ejectRequestBusy || h.state.DrivesLoading || h.hwnd == 0 || h.smoke != nil || !h.state.NativeMode ||
		h.state.Window != "Files" || !h.state.Explorer.ReadOnly || h.state.Explorer.Tab().Special != "Drives" {
		return
	}
	h.ejectScanBusy = true
	if h.ejectScanResults == nil {
		h.ejectScanResults = make(chan ejectScanResult, 1)
	}
	gen, ch, hwnd := h.ejectGeneration, h.ejectScanResults, h.hwnd
	go func() {
		inv, e := readRemovableInventory()
		r := ejectScanResult{generation: gen}
		if e == nil {
			r.candidates, _ = model.PlanEjectCandidates(inv)
		}
		ch <- r
		pPostMessage.Call(hwnd, 0x8072, 0, 0)
	}()
}
func (h *host) finishEjectInventory() {
	select {
	case r := <-h.ejectScanResults:
		h.ejectScanBusy = false
		if r.generation != h.ejectGeneration {
			h.requestEjectInventory()
			return
		}
		if h.state.Window != "Files" || h.state.Explorer.Tab().Special != "Drives" || h.ejectRequestBusy {
			return
		}
		h.clearEjectCandidates()
		h.ejectCandidates = map[string]model.EjectCandidate{}
		for _, c := range r.candidates {
			h.ejectCandidates[c.Token] = c
			for i, d := range h.state.Drives {
				for _, drive := range c.Drives {
					if strings.EqualFold(d.Path, drive) {
						h.state.Drives[i].EjectToken = c.Token
					}
				}
			}
		}
	default:
	}
}

func (h *host) ejectDeviceAction(a string) bool {
	token, ok := strings.CutPrefix(a, "drive:eject:")
	if !ok {
		return false
	}
	s := h.state
	if h.smoke != nil || !s.NativeMode || s.Window != "Files" || !s.Explorer.ReadOnly || s.Explorer.Tab().Special != "Drives" || h.ejectRequestBusy {
		return true
	}
	c, ok := h.ejectCandidates[token]
	if !ok || token == "" {
		s.Status = "Storage device changed; refresh drives"
		return true
	}
	found := false
	for _, d := range s.Drives {
		if d.EjectToken == token {
			found = true
			break
		}
	}
	if !found {
		s.Status = "Storage device changed; refresh drives"
		return true
	}
	title, _ := windows.UTF16PtrFromString("Safely eject device")
	body, _ := windows.UTF16PtrFromString("Safely eject " + c.Name + " (" + strings.Join(c.Drives, ", ") + ")?\r\n\r\nAll mounted volumes on this device may disconnect. Close its files first. Windows can refuse the request if something still uses it.")
	v, _, _ := pNoteMessage.Call(h.hwnd, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x34|0x100)
	if v != 6 {
		return true
	}
	// An actual OS eject request is made only after this confirmation and
	// after the worker independently revalidates the whole storage map.
	h.ejectRequestBusy = true
	h.ejectGeneration++
	h.clearEjectCandidates()
	if h.ejectResults == nil {
		h.ejectResults = make(chan string, 1)
	}
	hwnd, ch := h.hwnd, h.ejectResults
	s.Status = "Requesting safe eject…"
	go func() { ch <- performVerifiedEject(c); pPostMessage.Call(hwnd, 0x8073, 0, 0) }()
	return true
}
func (h *host) finishDeviceEject() {
	select {
	case v := <-h.ejectResults:
		h.ejectRequestBusy = false
		h.state.Status = v
		if h.state.Window == "Files" && h.state.Explorer.Tab().Special == "Drives" {
			h.requestDrives()
		}
	default:
	}
}
