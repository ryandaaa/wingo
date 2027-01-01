//go:build windows

package native

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var pAccessibilitySPI = user32.NewProc("SystemParametersInfoW")

const (
	spiGetFilter             = 0x32
	spiSetFilter             = 0x33
	spiGetSticky             = 0x3a
	spiSetSticky             = 0x3b
	accessibilityOn          = 1
	accessibilityUpdateFlags = 3 // SPIF_UPDATEINIFILE|SPIF_SENDCHANGE
)

type stickyKeys struct{ Size, Flags uint32 }
type filterKeys struct{ Size, Flags, Wait, Delay, Repeat, Bounce uint32 }

func readKeys(filter bool) (model.AccessibilityFeature, stickyKeys, filterKeys) {
	sk := stickyKeys{Size: uint32(unsafe.Sizeof(stickyKeys{}))}
	fk := filterKeys{Size: uint32(unsafe.Sizeof(filterKeys{}))}
	if filter {
		r, _, _ := pAccessibilitySPI.Call(spiGetFilter, uintptr(fk.Size), uintptr(unsafe.Pointer(&fk)), 0)
		return model.AccessibilityFeature{Known: r != 0 && fk.Flags&2 != 0, On: r != 0 && fk.Flags&accessibilityOn != 0}, sk, fk
	}
	r, _, _ := pAccessibilitySPI.Call(spiGetSticky, uintptr(sk.Size), uintptr(unsafe.Pointer(&sk)), 0)
	return model.AccessibilityFeature{Known: r != 0 && sk.Flags&2 != 0, On: r != 0 && sk.Flags&accessibilityOn != 0}, sk, fk
}
func toggleKeys(filter bool, expected model.AccessibilityFeature) error {
	state, sk, fk := readKeys(filter)
	if !expected.Known || !state.Known || state.On != expected.On {
		return fmt.Errorf("Windows keyboard setting changed; refresh and try again")
	}
	// Preserve every unrelated flag and FilterKeys timing. User expressly
	// chooses the permanent setting; do not change it during enumeration.
	var r uintptr
	if filter {
		fk.Flags ^= accessibilityOn
		r, _, _ = pAccessibilitySPI.Call(spiSetFilter, uintptr(fk.Size), uintptr(unsafe.Pointer(&fk)), accessibilityUpdateFlags)
	} else {
		sk.Flags ^= accessibilityOn
		r, _, _ = pAccessibilitySPI.Call(spiSetSticky, uintptr(sk.Size), uintptr(unsafe.Pointer(&sk)), accessibilityUpdateFlags)
	}
	if r == 0 {
		return fmt.Errorf("Windows did not accept the keyboard setting")
	}
	after, _, _ := readKeys(filter)
	if !after.Known || after.On == expected.On {
		return fmt.Errorf("Windows did not confirm the keyboard setting")
	}
	return nil
}

// Observe only the two assistive programs and current session; never use
// the names to kill arbitrary processes. An inaccessible matching process
// is unknown rather than falsely asserted off.
func assistivePrograms() (narrator, magnifier model.AccessibilityFeature) {
	var session uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session) != nil {
		return
	}
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return
	}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return
	}
	defer windows.CloseHandle(snap)
	ent := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	if windows.Process32First(snap, &ent) != nil {
		return
	}
	narrator.Known = true
	magnifier.Known = true
	for i := 0; i < 8192; i++ {
		name := windows.UTF16ToString(ent.ExeFile[:])
		var feature *model.AccessibilityFeature
		switch {
		case strings.EqualFold(name, "Narrator.exe"):
			feature = &narrator
		case strings.EqualFold(name, "Magnify.exe"):
			feature = &magnifier
		}
		if feature != nil && !feature.On {
			var candidateSession uint32
			if windows.ProcessIdToSessionId(ent.ProcessID, &candidateSession) != nil {
				feature.Known = false
			} else if candidateSession == session {
				proc, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, ent.ProcessID)
				if e != nil {
					feature.Known = false
				} else {
					buf := make([]uint16, 32768)
					count := uint32(len(buf))
					e = windows.QueryFullProcessImageName(proc, 0, &buf[0], &count)
					windows.CloseHandle(proc)
					if e != nil {
						feature.Known = false
					} else if strings.EqualFold(filepath.Clean(windows.UTF16ToString(buf[:count])), filepath.Join(sys, name)) {
						feature.Known = true
						feature.On = true
					}
				}
			}
		}
		if narrator.On && magnifier.On {
			break
		}
		if e := windows.Process32Next(snap, &ent); e != nil {
			if e != windows.ERROR_NO_MORE_FILES {
				if !narrator.On {
					narrator.Known = false
				}
				if !magnifier.On {
					magnifier.Known = false
				}
			}
			break
		}
		if i == 8191 {
			if !narrator.On {
				narrator.Known = false
			}
			if !magnifier.On {
				magnifier.Known = false
			}
		}
	}
	return
}
func accessibilitySnapshot() model.AccessibilityState {
	var out model.AccessibilityState
	out.Sticky, _, _ = readKeys(false)
	out.Filter, _, _ = readKeys(true)
	out.Narrator, out.Magnifier = assistivePrograms()
	return out
}
func (h *host) requestAccessibility(action string) {
	d := &h.state.Devices.Accessibility
	if h.smoke != nil || !h.state.NativeMode || d.Busy || h.hwnd == 0 {
		return
	}
	expected := d.Feature(action)
	if action != "" && !expected.Known {
		return
	}
	d.Busy = true
	h.accessLast = time.Now()
	if h.accessResult == nil {
		h.accessResult = make(chan model.AccessibilityState, 1)
	}
	ch, hwnd := h.accessResult, h.hwnd
	go func() {
		status := ""
		switch action {
		case "sticky", "filter":
			if err := toggleKeys(action == "filter", expected); err != nil {
				status = err.Error()
			}
		case "narrator", "magnifier":
			current := accessibilitySnapshot().Feature(action)
			if !current.Known || current.On != expected.On {
				status = "Windows accessibility state changed"
			} else if err := assistiveShortcut(action, expected.On); err != nil {
				status = err.Error()
			} else {
				// Switch only after actual observed state changes, not when
				// SendInput accepts the Windows shortcut.
				for _, delay := range []time.Duration{150 * time.Millisecond, 300 * time.Millisecond, 600 * time.Millisecond} {
					time.Sleep(delay)
					after := accessibilitySnapshot().Feature(action)
					if after.Known && after.On != expected.On {
						break
					}
				}
			}
		}
		s := accessibilitySnapshot()
		if action != "" && status == "" {
			observed := s.Feature(action)
			if !observed.Known || observed.On == expected.On {
				status = "Windows has not confirmed the change; use Accessibility settings"
			}
		}
		s.Status = status
		ch <- s
		pPostMessage.Call(hwnd, 0x8034, 0, 0)
	}()
}
func (h *host) finishAccessibility() {
	select {
	case d := <-h.accessResult:
		h.state.Devices.Accessibility = d
	default:
	}
}
