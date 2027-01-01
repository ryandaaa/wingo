package model

const TopBarHeight = 32.

type TopBarLayout struct {
	Start, Active, Clock, Tray, Quick, Inbox Rect
	FullIcons                                bool
}

func (s *State) UsesTopBar() bool { return s.IndependentDock() && s.OverlayBrutal && s.BrutalActive }
func (s *State) TopBarVisible() bool {
	return s.UsesTopBar() && !s.TopBarManuallyHidden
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
