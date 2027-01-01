package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
	"testing"
	"time"
)

func TestQuickMediaControlsAlignedAndSeekRangeStable(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceDock
	s.Panel = "Quick"
	s.Now = time.Now()
	const sec = model.MediaTicksPerSecond
	s.Devices.Media = model.MediaSession{Source: "player", Title: "Track", Artist: "Player", Active: true, Playing: true, CanPause: true, CanNext: true, CanPrevious: true, CanSeek: true, Timeline: model.MediaTimeline{End: 720 * sec, MaxSeek: 720 * sec, Position: 59 * sec, Updated: s.Now, Rate: 1}}
	f := e.Render(s, 1366, 768, 1)
	var prev, pause, next model.Rect
	var l, r float64
	l = 1e9
	for _, h := range f.Hits {
		switch h.Action {
		case "media:previous":
			prev = h.Rect
		case "media:pause":
			pause = h.Rect
		case "media:next":
			next = h.Rect
		}
		if strings.HasPrefix(h.Action, "media:seek:") {
			l = min(l, h.Rect.X)
			r = max(r, h.Rect.Right())
		}
	}
	if prev.W == 0 || pause.W == 0 || next.W == 0 || prev.Y+prev.H/2 != pause.Y+pause.H/2 || next.Y+next.H/2 != pause.Y+pause.H/2 || l >= r {
		t.Fatalf("media controls missing or misaligned: %v %v %v %v %v", prev, pause, next, l, r)
	}
	s.SliderPreview = model.SliderPreview{Active: true, Prefix: "media:seek:", Fraction: .95}
	g := e.Render(s, 1366, 768, 1)
	l2, r2 := 1e9, 0.
	for _, h := range g.Hits {
		if strings.HasPrefix(h.Action, "media:seek:") {
			l2 = min(l2, h.Rect.X)
			r2 = max(r2, h.Rect.Right())
		}
	}
	if l != l2 || r != r2 {
		t.Fatal("seek target moved during drag")
	}
	s.Devices.Media.CanSeek = false
	s.SliderPreview = model.SliderPreview{}
	for _, h := range e.Render(s, 1366, 768, 1).Hits {
		if strings.HasPrefix(h.Action, "media:seek:") {
			t.Fatal("unsupported seek exposed")
		}
	}
}
