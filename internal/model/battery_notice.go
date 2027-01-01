package model

// BatteryNotice observes a normal power status reading only. WinGo prompts
// at most once per 15% and 10% threshold in each discharge, and never while
// stock Explorer owns notifications. A blocked notice stays due until it
// can be displayed; unknown readings neither warn nor reset the latch.
type BatteryNotice struct{ lowest int }

func (n *BatteryNotice) Observe(percent int, ac int, available, shellActive, canShow bool) int {
	if !available || percent < 0 || percent > 100 || (ac != 0 && ac != 1) {
		return 0
	}
	if ac == 1 || percent > 20 {
		n.lowest = 0
		return 0
	}
	if !shellActive || !canShow {
		return 0
	}
	level := 0
	if percent <= 10 {
		level = 10
	} else if percent <= 15 {
		level = 15
	}
	if level == 0 || n.lowest != 0 && level >= n.lowest {
		return 0
	}
	n.lowest = level
	return level
}
