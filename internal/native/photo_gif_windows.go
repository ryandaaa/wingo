//go:build windows

package native

func (h *host) stopGIF() {
	h.state.Photo.GIFPlaying = false
	h.state.Photo.GIFManual = false
	pKillTimer.Call(h.hwnd, 18)
}
func (h *host) armGIF(delay uintptr) bool {
	if id, _, _ := pSetTimer.Call(h.hwnd, 18, delay, 0); id == 0 {
		h.state.Photo.GIFStatus = "Animation timer unavailable"
		h.stopGIF()
		return false
	}
	return true
}
func (h *host) startGIF(manual bool) {
	p := &h.state.Photo
	if p.GIF == nil || p.GIF.Count() < 2 || p.Gallery || p.Loading || h.state.ReducedMotion && !manual {
		return
	}
	if p.GIF.Finished {
		p.GIF.Reset()
		p.Image = p.GIF.Image()
	}
	p.GIFPlaying = true
	p.GIFManual = manual
	h.armGIF(uintptr(p.GIF.Delay().Milliseconds()))
}
func (h *host) tickGIF() {
	p := &h.state.Photo
	if h.state.Window != "Photo" || p.Gallery || p.Loading || p.GIF == nil || !p.GIFPlaying || (h.state.ReducedMotion && !p.GIFManual) {
		h.stopGIF()
		return
	}
	// No decoding or redraw work while minimized or hidden.
	if iconic, _, _ := pIsIconic.Call(h.hwnd); iconic != 0 {
		h.armGIF(500)
		return
	}
	if visible, _, _ := pVisible.Call(h.hwnd); visible == 0 {
		h.armGIF(500)
		return
	}
	if !p.GIF.Advance() {
		h.stopGIF()
		h.redraw(h.hwnd)
		return
	}
	p.Image = p.GIF.Image()
	h.armGIF(uintptr(p.GIF.Delay().Milliseconds()))
	h.redraw(h.hwnd)
}
