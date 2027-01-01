package model

import (
	"math"
	"testing"
	"time"
)

func TestDesktopDragNoOverlap(t *testing.T) {
	s := New(t.TempDir())
	r := s.DesktopRects(1366, 768)
	if !s.MoveDesktopIcon("pc", r[0].Rect.X, r[0].Rect.Y, 1366, 768) || !s.CommitDesktopIcon(1366, 768) {
		t.Fatal("drag failed")
	}
	for i, a := range s.DesktopRects(1366, 768) {
		for j, b := range s.DesktopRects(1366, 768) {
			if i != j && a.Rect == b.Rect {
				t.Fatal("desktop collision", a, b)
			}
		}
	}
	s.Surface = SurfaceDock
	if s.MoveDesktopIcon("pc", 200, 200, 1366, 768) {
		t.Fatal("stock dock accepted desktop drag")
	}
}

func TestPreviewWindowDragClamped(t *testing.T) {
	s := New(t.TempDir())
	s.Window = "Studio"
	if !s.MovePreviewWindow("Studio", 30000, -100, 1366, 768) {
		t.Fatal("drag refused")
	}
	r := s.PreviewWindowRect(1366, 768)
	if r.X > 1246 || r.Y != 0 {
		t.Fatal(r)
	}
	s.PreviewMax = true
	if s.MovePreviewWindow("Studio", 400, 200, 1366, 768) {
		t.Fatal("maximized title drag accepted")
	}
}

func TestDetailMotionReversesAndRespectsReducedMotion(t *testing.T) {
	var m MotionController
	n := time.Now()
	if v, active := m.SyncDetail(n, false, false); v != 0 || active {
		t.Fatal(v, active)
	}
	m.SyncDetail(n, true, false)
	mid := n.Add(60 * time.Millisecond)
	v, active := m.SyncDetail(mid, true, false)
	if !active || v <= 0 || v >= 1 {
		t.Fatal(v, active)
	}
	next, active := m.SyncDetail(mid, false, false)
	if !active || math.Abs(v-next) > 1e-6 {
		t.Fatal(v, next, active)
	}
	if v, active := m.SyncDetail(mid.Add(time.Second), false, false); v != 0 || active {
		t.Fatal(v, active)
	}
	if v, active := m.SyncDetail(mid.Add(time.Second), true, true); v != 1 || active {
		t.Fatal(v, active)
	}
}
