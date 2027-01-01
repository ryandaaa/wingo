package model

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// WindowMemory is only for independent WinGo apps. The position is relative
// to the observed monitor's work area, not to the virtual desktop origin or
// WINDOWPLACEMENT's workspace coordinate system.
type WindowMemory struct {
	Version    int
	Monitor    string
	X, Y, W, H int32
	DPI        int32
	Maximized  bool
}

// Use fixed application keys, never a filename, window caption or path from
// the document being edited. Transient clipboard/capture surfaces are excluded.
func WindowMemoryKey(window string) string {
	switch window {
	case "Files", "Studio", "Notes", "Calc", "Photo", "Player", "Archive", "Tasks", "Disk", "Registry", "Events", "Devices":
		return strings.ToLower(window)
	default:
		return ""
	}
}
func (s WindowMemory) Valid() bool {
	return s.Version == 1 && len(s.Monitor) > 0 && len(s.Monitor) <= 64 &&
		s.X >= -32768 && s.X <= 32768 && s.Y >= -32768 && s.Y <= 32768 &&
		s.W >= 200 && s.W <= 32768 && s.H >= 150 && s.H <= 32768 &&
		s.DPI >= 48 && s.DPI <= 960
}
func validMemoryWork(w Bounds) bool {
	width, height := int64(w.Right)-int64(w.Left), int64(w.Bottom)-int64(w.Top)
	return width >= 200 && width <= 32768 && height >= 150 && height <= 32768 &&
		w.Left >= -1_000_000 && w.Top >= -1_000_000 && w.Right <= 1_000_000 && w.Bottom <= 1_000_000
}

// ObserveWindowMemory takes physical screen coordinates and the monitor's
// current usable area. Reject minimized sentinels and absurd geometry.
func ObserveWindowMemory(r, work Bounds, monitor string, dpi int32, maximized bool) (WindowMemory, bool) {
	if !validMemoryWork(work) {
		return WindowMemory{}, false
	}
	x, y := int64(r.Left)-int64(work.Left), int64(r.Top)-int64(work.Top)
	w, h := int64(r.Right)-int64(r.Left), int64(r.Bottom)-int64(r.Top)
	if x < -32768 || x > 32768 || y < -32768 || y > 32768 || w < 200 || w > 32768 || h < 150 || h > 32768 ||
		r.Right <= work.Left || r.Left >= work.Right || r.Bottom <= work.Top || r.Top >= work.Bottom {
		return WindowMemory{}, false
	}
	s := WindowMemory{Version: 1, Monitor: monitor, X: int32(x), Y: int32(y), W: int32(w), H: int32(h), DPI: dpi, Maximized: maximized}
	return s, s.Valid()
}

// FitWindowMemory scales physical saved dimensions for the target DPI, keeps
// the old relative position on the same screen, centers on a different screen,
// and clamps the entire window into the usable rectangle. Minimum tracking
// bounds themselves never exceed a smaller monitor.
func FitWindowMemory(s WindowMemory, work Bounds, targetMonitor string, dpi, minimumW, minimumH int32) (Bounds, bool) {
	if !s.Valid() || !validMemoryWork(work) || dpi < 48 || dpi > 960 || targetMonitor == "" || minimumW <= 0 || minimumH <= 0 {
		return Bounds{}, false
	}
	aw, ah := int64(work.Right)-int64(work.Left), int64(work.Bottom)-int64(work.Top)
	scale := func(n int32) int64 { return int64(n) * int64(dpi) / int64(s.DPI) }
	w := min(aw, max(min(int64(minimumW), aw), scale(s.W)))
	h := min(ah, max(min(int64(minimumH), ah), scale(s.H)))
	x, y := (aw-w)/2, (ah-h)/2
	if strings.EqualFold(s.Monitor, targetMonitor) {
		x, y = max(0, min(aw-w, scale(s.X))), max(0, min(ah-h, scale(s.Y)))
	}
	left, top := int64(work.Left)+x, int64(work.Top)+y
	return Bounds{int32(left), int32(top), int32(left + w), int32(top + h)}, true
}

func LoadWindowMemory(path string) (WindowMemory, error) {
	var s WindowMemory
	f, e := os.Open(path)
	if e != nil {
		return s, e
	}
	defer f.Close()
	raw, e := io.ReadAll(io.LimitReader(f, 4097))
	if e != nil {
		return s, e
	}
	if len(raw) > 4096 || json.Unmarshal(raw, &s) != nil || !s.Valid() {
		return WindowMemory{}, errors.New("invalid window memory")
	}
	return s, nil
}
func SaveWindowMemory(path string, s WindowMemory) error {
	if !s.Valid() {
		return errors.New("invalid window memory")
	}
	raw, e := json.Marshal(s)
	if e != nil {
		return e
	}
	dir := filepath.Dir(path)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".window-")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, e = f.Write(raw); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(tmp, path)
}
