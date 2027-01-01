//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/ui"
	"golang.org/x/sys/windows"
	"strconv"
	"strings"
	"unsafe"
)

var pDwmSetWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")

// COLORREF is 0x00BBGGRR, not the renderer's #RRGGBB.
func colorref(s string) uint32 {
	v, _ := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	return uint32(v&255)<<16 | uint32(v&0xff00) | uint32(v>>16)&255
}
func (h *host) applyCaption() {
	if h.state.IndependentDock() || h.state.IndependentDesktop() || h.hwnd == 0 || pDwmSetWindowAttribute.Find() != nil {
		return
	}
	var dark uint32
	if h.state.Dark {
		dark = 1
	}
	attr := func(i uintptr, v *uint32) uintptr {
		r, _, _ := pDwmSetWindowAttribute.Call(h.hwnd, i, uintptr(unsafe.Pointer(v)), 4)
		return r
	}
	if int32(attr(20, &dark)) < 0 {
		attr(19, &dark)
	}
	p := ui.CaptionPalette(h.state)
	chrome, ink := colorref(p.Chrome), colorref(p.Ink)
	// Windows 11 accepts caption/border/text colors. Older systems ignore them.
	attr(35, &chrome)
	attr(34, &chrome)
	attr(36, &ink)
}
