package model

const TopBarHeight = 32.

type TopBarLayout struct {
	Start, Active, Clock, Tray, Quick, Inbox Rect
	FullIcons                                bool
}

func (s *State) UsesTopBar() bool { return s.IndependentDock() && s.OverlayBrutal && s.BrutalActive }
func (s *State) TopBarVisible() bool {
	return s.UsesTopBar() && !s.TopBarManuallyHidden && !s.TopBarFullscreenHidden
}
func TopBar(w float64) TopBarLayout {
	h := TopBarHeight
	pad := 6.
	quickW := 100.
	full := w >= 500
	if !full {
		quickW = 32
	}
	clockW := min(210., max(60., w*.29))
	if w < 500 {
		clockW = min(96., w*.25)
	}
	right := max(pad, w-pad)
	inbox := Rect{right - 32, 2, 32, h - 4}
	right = inbox.X - 2
	quick := Rect{right - quickW, 2, quickW, h - 4}
	right = quick.X - 2
	tray := Rect{right - 28, 2, 28, h - 4}
	clock := Rect{(w - clockW) / 2, 2, clockW, h - 4}
	if clock.Right() > tray.X-4 {
		clock.W = max(0., tray.X-4-clock.X)
	}
	start := Rect{pad, 2, 34, h - 4}
	active := Rect{start.Right() + 4, 2, min(260., max(0., clock.X-start.Right()-10)), h - 4}
	return TopBarLayout{start, active, clock, tray, quick, inbox, full}
}
func ReserveTopBar(monitor, work Bounds, pixels int32) Bounds {
	if pixels < 1 || monitor.Width() < 100 || monitor.Height() < 100 {
		return work
	}
	work.Top = max(work.Top, monitor.Top+pixels)
	if work.Top >= work.Bottom-64 {
		return monitor
	}
	return work
}

// A real fullscreen window occupies the whole physical monitor. A native
// maximized window (even a chromeless one) must not auto-hide the bar.
// Tolerate two physical pixels for DWM frame rounding, not spanning monitors.
func FullscreenTopBar(window, monitor Bounds, captioned, maximized bool) bool {
	if captioned || maximized || !window.Covers(monitor, 2) {
		return false
	}
	return window.Left >= monitor.Left-2 && window.Top >= monitor.Top-2 &&
		window.Right <= monitor.Right+2 && window.Bottom <= monitor.Bottom+2
}

// Some real fullscreen apps retain native style/maximize bits even though
// their entire client area occupies the monitor. Require both actual frame
// and client coverage, plus a reserved work-area inset before accepting the
// retained-style case. No app-specific class/name exceptions.
func FullscreenTopBarClient(frame, client, monitor, work Bounds, captioned, maximized bool) bool {
	if FullscreenTopBar(frame, monitor, captioned, maximized) {
		return true
	}
	if work.Top <= monitor.Top+2 {
		return false
	}
	// Raw frame can extend a couple of resize pixels outside the screen;
	// its actual client must nevertheless match the physical monitor.
	return FullscreenTopBar(frame, monitor, false, false) && FullscreenTopBar(client, monitor, false, false)
}
