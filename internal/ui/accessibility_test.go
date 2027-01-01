package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestAccessibilityNativeCompact(t *testing.T) {
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Surface = model.SurfaceDock
	s.Panel = "Accessibility"
	s.Devices.Accessibility = model.AccessibilityState{Narrator: model.AccessibilityFeature{Known: true}, Magnifier: model.AccessibilityFeature{Known: true}, Sticky: model.AccessibilityFeature{Known: true, On: true}, Filter: model.AccessibilityFeature{Known: true}}
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, d := range [][3]float64{{1366, 768, 1}, {1280, 720, 1.5}, {800, 600, 1}} {
		f := e.Render(s, int(d[0]), int(d[1]), d[2])
		seen := map[string]bool{}
		for _, h := range f.Hits {
			seen[h.Action] = true
		}
		for _, action := range []string{"access:narrator", "access:magnifier", "access:sticky", "access:filter", "motion", "system-settings:easeofaccess"} {
			if !seen[action] {
				t.Fatalf("%s missing at %v", action, d)
			}
		}
	}
}
