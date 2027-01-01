package model

import "math"

const (
	MinFilesSidebar = 132.
	MaxFilesSidebar = 330.
)

func (s *State) EffectiveFilesSidebar(windowWidth float64) float64 {
	if s.FilesSidebarHidden {
		return 0
	}
	return s.FilesSidebarOpenWidth(windowWidth)
}
func (s *State) FilesSidebarOpenWidth(windowWidth float64) float64 {
	maxWidth := max(MinFilesSidebar, min(MaxFilesSidebar, windowWidth*.40))
	width := s.FilesSidebarWidth
	if width <= 0 || math.IsNaN(width) || math.IsInf(width, 0) {
		width = min(186., windowWidth*.23)
	}
	return max(MinFilesSidebar, min(maxWidth, width))
}
func (s *State) ResizeFilesSidebar(width, windowWidth float64) {
	if math.IsNaN(width) || math.IsInf(width, 0) {
		return
	}
	s.FilesSidebarWidth = max(MinFilesSidebar, min(max(MinFilesSidebar, min(MaxFilesSidebar, windowWidth*.40)), width))
}
