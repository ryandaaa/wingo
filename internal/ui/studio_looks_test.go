package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
	"testing"
)

func TestStudioLooksResponsiveAndTokenHits(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, d := range []struct {
		w, h  int
		scale float64
	}{{1184, 640, 1}, {863, 700, 1.25}, {1035, 660, 1.5}} {
		s := model.New(t.TempDir())
		s.Surface = model.SurfaceWindow
		s.Window = "Studio"
		s.NativeMode = true
		s.Act("studio:looks")
		dark := model.AppearanceLook{Dark: true, Accent: "#245d85", Tone: "Mist"}
		s.AppearanceLooks.Slots[0] = &dark
		s.AppearanceLooks.Previous = &dark
		f := e.Render(s, d.w, d.h, d.scale)
		count := 0
		for _, hit := range f.Hits {
			if strings.HasPrefix(hit.Action, "looks:") {
				count++
				if hit.Rect.X < 0 || hit.Rect.Y < 0 || hit.Rect.Right() > float64(d.w)/d.scale || hit.Rect.Bottom() > float64(d.h)/d.scale {
					t.Fatal("offscreen action", hit)
				}
				if f.HitAt((hit.Rect.X+hit.Rect.W/2)*d.scale, (hit.Rect.Y+hit.Rect.H/2)*d.scale) != hit.Action {
					t.Fatal("occluded look action", hit)
				}
			}
		}
		if count < 2 {
			t.Fatal("actions missing", d)
		}
		_ = hitRect(t, f, "looks:apply:1:"+model.LookToken(&dark))
		s.StudioScroll = 99
		f = e.Render(s, d.w, d.h, d.scale)
		_ = hitRect(t, f, "looks:apply:previous:"+model.LookToken(&dark))
		s.LooksUnavailable = true
		f = e.Render(s, d.w, d.h, d.scale)
		for _, hit := range f.Hits {
			if strings.HasPrefix(hit.Action, "looks:") {
				t.Fatal("corrupt companion exposed controls")
			}
		}
	}
}
