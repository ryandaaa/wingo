package model

// FilesTabRailWidth retains readable tabs at normal sizes, supports an
// explicit expanded or numbered rail, and protects cramped windows.
func (s *State) FilesTabRailWidth(width float64) float64 {
	if width < 640 || s.FilesTabRailMode == "compact" || (width < 920 && s.FilesTabRailMode != "expanded") {
		return 58
	}
	if width < 1050 {
		return 116
	}
	return 144
}

func CleanFilesTabRailMode(mode string) string {
	if mode == "expanded" || mode == "compact" {
		return mode
	}
	return ""
}

const FilesTabRowPitch = 36.

func (e *Explorer) VisibleTabStart(capacity int) int {
	limit := max(0, len(e.Tabs)-capacity)
	if e.tabRailOffset > 0 {
		return min(limit, e.tabRailOffset-1)
	}
	return max(0, min(limit, e.Active-capacity/2))
}

func (e *Explorer) ScrollTabRail(capacity, delta int) {
	limit := max(0, len(e.Tabs)-capacity)
	e.tabRailOffset = 1 + max(0, min(limit, e.VisibleTabStart(capacity)+delta))
}

func (e *Explorer) revealTab() { e.tabRailOffset = 0 }
