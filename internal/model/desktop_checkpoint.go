package model

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
)

// A separate, bounded companion survives older utility windows rewriting
// settings.json during staging. It stores only logical icon IDs/positions and the desktop size preference.
type DesktopLayoutCheckpoint struct {
	Saved, BeforeRestore *DesktopLayoutSnapshot
	IconSize             string
}
type DesktopLayoutSnapshot struct {
	Positions map[string]DesktopCell
}

func DesktopCheckpointPath(config string) string { return config + ".desktop-layout" }

func cleanDesktopSnapshot(s *DesktopLayoutSnapshot) *DesktopLayoutSnapshot {
	if s == nil {
		return nil
	}
	return &DesktopLayoutSnapshot{Positions: CleanDesktopCells(s.Positions)}
}
func cleanDesktopCheckpoint(c DesktopLayoutCheckpoint) DesktopLayoutCheckpoint {
	return DesktopLayoutCheckpoint{Saved: cleanDesktopSnapshot(c.Saved), BeforeRestore: cleanDesktopSnapshot(c.BeforeRestore), IconSize: CleanDesktopIconSize(c.IconSize)}
}
func LoadDesktopCheckpoint(config string) (DesktopLayoutCheckpoint, error) {
	var c DesktopLayoutCheckpoint
	f, e := os.Open(DesktopCheckpointPath(config))
	if os.IsNotExist(e) {
		return c, nil
	}
	if e != nil {
		return c, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 64*1024+1))
	if e != nil {
		return c, e
	}
	if len(b) > 64*1024 {
		return c, os.ErrInvalid
	}
	if e = json.Unmarshal(b, &c); e != nil {
		return c, e
	}
	return cleanDesktopCheckpoint(c), nil
}
func saveDesktopCheckpoint(config string, c DesktopLayoutCheckpoint) error {
	b, e := json.Marshal(cleanDesktopCheckpoint(c))
	if e != nil {
		return e
	}
	if len(b) > 64*1024 {
		return os.ErrInvalid
	}
	return writePrefsAtomic(DesktopCheckpointPath(config), b)
}

// Capture effective visible cells, not just manually dragged icons. Icons
// that aren't currently visible aren't created or modified by restore.
func (s *State) CaptureDesktopLayout(w, h float64) map[string]DesktopCell {
	return CleanDesktopCells(s.desktopCells(w, h))
}

// Caller holds the same preferences mutex as ordinary settings writes.
// Save does not touch active preferences. Restore first records the latest
// persisted logical positions. Applying the previous layout neither consumes
// that previous snapshot nor replaces the explicitly saved one.
func ApplyDesktopCheckpoint(config, action string, observed Preferences, visible map[string]DesktopCell) (Preferences, DesktopLayoutCheckpoint, error) {
	if config == "" {
		return observed, DesktopLayoutCheckpoint{}, errors.New("Desktop layout storage unavailable")
	}
	c, e := LoadDesktopCheckpoint(config)
	if e != nil {
		return observed, c, e
	}
	if size, ok := strings.CutPrefix(action, "desktop:icon-size:"); ok {
		if size != "small" && size != "medium" && size != "large" {
			return observed, c, errors.New("Invalid desktop icon size")
		}
		c.IconSize = size
		e = saveDesktopCheckpoint(config, c)
		return observed, c, e
	}
	switch action {
	case "desktop:save-layout":
		c.Saved = &DesktopLayoutSnapshot{Positions: CleanDesktopCells(visible)}
		e = saveDesktopCheckpoint(config, c)
		return observed, c, e
	case "desktop:restore-layout", "desktop:restore-previous-layout":
		base, e := LoadPreferences(config)
		if os.IsNotExist(e) {
			base = observed
		} else if e != nil {
			return observed, c, e
		}
		target := c.Saved
		if action == "desktop:restore-previous-layout" {
			target = c.BeforeRestore
		}
		if target == nil {
			return observed, c, errors.New("No saved icon layout")
		}
		// Repeating an already-applied restore must not replace the pre-restore
		// checkpoint with the saved layout itself.
		if reflect.DeepEqual(CleanDesktopCells(base.DesktopPositions), CleanDesktopCells(target.Positions)) {
			return base, c, nil
		}
		if action == "desktop:restore-layout" {
			c.BeforeRestore = &DesktopLayoutSnapshot{Positions: CleanDesktopCells(base.DesktopPositions)}
			// If this fails, don't change the desktop settings. If the later main
			// settings write fails, the saved layout and previous positions survive.
			if e = saveDesktopCheckpoint(config, c); e != nil {
				return observed, c, e
			}
		}
		base.DesktopPositions = CleanDesktopCells(target.Positions)
		if e = SavePreferences(config, base); e != nil {
			return observed, c, e
		}
		return base, c, nil
	default:
		return observed, c, errors.New("Unknown desktop layout action")
	}
}
