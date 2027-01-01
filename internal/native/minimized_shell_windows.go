//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"unsafe"
)

var pMinimizedSPI = user32.NewProc("SystemParametersInfoW")

type minimizedMetrics struct {
	Size                             uint32
	Width, HorzGap, VertGap, Arrange int32
}

func readMinimizedArrange() (int32, bool) {
	m := minimizedMetrics{Size: uint32(unsafe.Sizeof(minimizedMetrics{}))}
	ok, _, _ := pMinimizedSPI.Call(0x2b, uintptr(m.Size), uintptr(unsafe.Pointer(&m)), 0)
	return m.Arrange, ok != 0
}
func setMinimizedHidden(hide bool) {
	m := minimizedMetrics{Size: uint32(unsafe.Sizeof(minimizedMetrics{}))}
	ok, _, _ := pMinimizedSPI.Call(0x2b, uintptr(m.Size), uintptr(unsafe.Pointer(&m)), 0)
	if ok == 0 {
		return
	}
	next := model.MinimizedArrange(m.Arrange, hide)
	if next == m.Arrange {
		return
	}
	m.Arrange = next
	// Session only, no SPIF_UPDATEINIFILE and no global registry changes.
	pMinimizedSPI.Call(0x2c, uintptr(m.Size), uintptr(unsafe.Pointer(&m)), 0)
}
func (h *host) hideMinimizedCaptionStubs() {
	if !h.state.IndependentDock() || !h.state.BrutalActive || h.smoke != nil {
		return
	}
	info, e := h.dockArea()
	if e != nil {
		return
	}
	for _, w := range h.windows {
		if !w.Minimized || !w.Identity.Valid() || !sameSession(w.Identity.PID) {
			continue
		}
		if iconic, _, _ := pIsIconic.Call(w.Handle); iconic == 0 {
			continue
		}
		var r rect
		if ok, _, _ := pWindowRect.Call(w.Handle, uintptr(unsafe.Pointer(&r))); ok == 0 || !model.MinimizedCaptionStub(true, asBounds(r), asBounds(info.Monitor)) {
			continue
		}
		if !w.Identity.Equal(readWindowIdentity(w.Handle, nil)) || !tileSameUser(w.Identity.PID) {
			continue
		}
		// Recheck after identity lookup, then move only the minimized shell
		// caption offscreen, as the stock taskbar would. Windows retains
		// the separate normal/restored position.
		if iconic, _, _ := pIsIconic.Call(w.Handle); iconic == 0 {
			continue
		}
		x, y := int32(-32000), int32(-32000)
		pSetWindowPos.Call(w.Handle, 0, uintptr(int64(x)), uintptr(int64(y)), 0, 0, 0x0001|0x0004|0x0010|0x4000)
	}
}
