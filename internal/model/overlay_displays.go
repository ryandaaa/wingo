package model

import (
	"errors"
	"strings"
)

type OverlayDisplay struct {
	Device  string
	Primary bool
}
type OverlayDisplayTarget struct {
	Index   int
	Device  string
	Primary bool
}

func PlanOverlayDisplays(displays []OverlayDisplay, index int, all bool) ([]OverlayDisplayTarget, error) {
	if len(displays) == 0 {
		return nil, errors.New("No active display")
	}
	if !all {
		if index < 0 || index >= len(displays) || displays[index].Device == "" || len(displays[index].Device) > 32 || strings.ContainsRune(displays[index].Device, 0) {
			return nil, errors.New("Selected display unavailable")
		}
		return []OverlayDisplayTarget{{index, displays[index].Device, true}}, nil
	}
	if len(displays) > 4 {
		return nil, errors.New("All-display preview supports up to four active displays")
	}
	seen := map[string]bool{}
	out := make([]OverlayDisplayTarget, 0, len(displays))
	primaryCount := 0
	for i, d := range displays {
		key := strings.ToLower(d.Device)
		if key == "" || len(d.Device) > 32 || strings.ContainsRune(key, 0) || seen[key] {
			return nil, errors.New("Display identity unavailable or duplicated")
		}
		seen[key] = true
		if d.Primary {
			primaryCount++
		}
		out = append(out, OverlayDisplayTarget{i, d.Device, d.Primary})
	}
	if primaryCount != 1 {
		return nil, errors.New("Could not identify one primary display")
	}
	// Start its recovery tray before other surfaces.
	for i, d := range out {
		if d.Primary {
			out[0], out[i] = out[i], out[0]
			break
		}
	}
	return out, nil
}

// A one-monitor temporary shell must cover the whole interactive desktop.
// The independent system metric detects a missing enumeration entry and
// rejects hot-plugged displays that the shell cannot yet supervise.
func SingleBrutalDisplay(displays []OverlayDisplay, activeCount int, expected string) bool {
	if activeCount != 1 || len(displays) != 1 {
		return false
	}
	d := displays[0]
	if !d.Primary || d.Device == "" || len(d.Device) > 32 || strings.ContainsRune(d.Device, 0) {
		return false
	}
	return expected == "" || strings.EqualFold(expected, d.Device)
}
