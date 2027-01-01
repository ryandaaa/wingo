//go:build windows

package native

var pSidebarCursor = user32.NewProc("SetCursor")

type sidebarDrag struct {
	Active                          bool
	X, Start, Original, WindowWidth float64
}

func (h *host) beginSidebarDrag(x, y float64) bool {
	if h.state.Window != "Files" || h.state.FilesSidebarHidden || h.state.Panel != "" || len(h.state.Menu.Items) > 0 || h.frame.HitAt(x, y) != "sidebar:resize" {
		return false
	}
	width := float64(h.frame.Image.Bounds().Dx()) / h.frame.Scale
	for _, hit := range h.frame.Hits {
		if hit.Action == "noop" && hit.Label == "Files" {
			width = hit.Rect.W
			break
		}
	}
	h.sidebarDrag = sidebarDrag{Active: true, X: x, Start: h.state.EffectiveFilesSidebar(width), Original: h.state.FilesSidebarWidth, WindowWidth: width}
	pCapture.Call(h.hwnd)
	return true
}
func (h *host) updateSidebarDrag(x float64) bool {
	d := h.sidebarDrag
	if !d.Active {
		return false
	}
	h.state.ResizeFilesSidebar(d.Start+(x-d.X)/h.frame.Scale, d.WindowWidth)
	h.redraw(h.hwnd)
	return true
}
func (h *host) endSidebarDrag(x float64) bool {
	if !h.sidebarDrag.Active {
		return false
	}
	h.updateSidebarDrag(x)
	h.sidebarDrag = sidebarDrag{}
	pReleaseCapture.Call()
	h.savePreferences("sidebar:resize")
	h.redraw(h.hwnd)
	return true
}
func (h *host) cancelSidebarDrag() {
	if !h.sidebarDrag.Active {
		return
	}
	h.state.FilesSidebarWidth = h.sidebarDrag.Original
	h.sidebarDrag = sidebarDrag{}
	h.redraw(h.hwnd)
}
