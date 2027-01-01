package model

// Surface declares the host presentation. Preview intentionally simulates the
// full desktop; Window and Dock are independent opt-in application surfaces.
type Surface uint8

const (
	SurfacePreview Surface = iota
	SurfaceWindow
	SurfaceDock
	SurfaceDesktop
)

func (s *State) IndependentWindow() bool  { return s.Surface == SurfaceWindow }
func (s *State) IndependentDock() bool    { return s.Surface == SurfaceDock }
func (s *State) IndependentDesktop() bool { return s.Surface == SurfaceDesktop }
func (s *State) DesktopLayer() bool       { return s.Surface == SurfacePreview || s.IndependentDesktop() }

// The old floating dock belongs solely to the simulated desktop preview.
// Native Overlay leaves the stock taskbar alone; Brutal uses its thin top bar.
func (s *State) UsesBottomDock() bool { return s.Surface == SurfacePreview }
