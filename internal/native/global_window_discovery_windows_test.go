//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestGlobalWindowDiscoveryKeepsLocalTilingSeparate(t *testing.T) {
	windows := []windowApp{{Handle: 10}, {Handle: 20}, {Handle: 30}}
	refs := []model.WindowRef{{ID: 10, Name: "A"}, {ID: 20, Name: "B"}, {ID: 30, Name: "C"}}
	where := func(h uintptr) string {
		if h == 10 {
			return "DISPLAY1"
		}
		if h == 20 {
			return "DISPLAY2"
		}
		return ""
	}
	local, localRefs := localDisplayWindows(windows, refs, "display1", where)
	if len(local) != 1 || local[0].Handle != 10 || len(localRefs) != 1 || localRefs[0].ID != 10 {
		t.Fatal(local, localRefs)
	}
	if len(windows) != 3 || windows[1].Handle != 20 || len(refs) != 3 {
		t.Fatal("global source mutated")
	}
	h := &host{windows: local, windowRefs: localRefs, globalWindows: windows, globalWindowRefs: refs, globalDiscovery: true}
	if len(h.actionWindows()) != 3 || len(h.switcherWindowRefs()) != 3 || len(h.windows) != 1 {
		t.Fatal("global window list leaked into local tiling")
	}
	h.globalDiscovery = false
	if len(h.actionWindows()) != 1 || len(h.switcherWindowRefs()) != 1 {
		t.Fatal("single monitor behavior changed")
	}
	refs[0].ID = 99
	local, _ = localDisplayWindows(windows, refs, "DISPLAY1", where)
	if len(local) != 0 {
		t.Fatal("unmatched token admitted to local group")
	}
}
