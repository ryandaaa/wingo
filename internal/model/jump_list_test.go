package model

import (
	"encoding/binary"
	"path/filepath"
	"testing"
)

func TestCustomJumpContainerSafety(t *testing.T) {
	var data []byte
	u32 := func(n uint32) { var a [4]byte; binary.LittleEndian.PutUint32(a[:], n); data = append(data, a[:]...) }
	u32(2)
	u32(1)
	u32(0)
	u32(2)
	u32(1)
	data = append(data, shellLinkGUID[:]...)
	data = append(data, 1, 2, 3)
	u32(customJumpFooter)
	exe := filepath.Join(t.TempDir(), "browser.exe")
	rows, ok := WalkCustomJump(data, func(start int) (int, JumpAction, bool) {
		return start + 3, JumpAction{Title: "New window", Target: exe, Args: "--new-window"}, true
	})
	if !ok || len(rows) != 1 || len(rows[0].Items) != 1 {
		t.Fatal(rows, ok)
	}
	rows[0].Items = append(rows[0].Items, JumpAction{Title: "Forged", Target: "other.exe"}, rows[0].Items[0], JumpAction{Title: "@bad.dll,-1", Target: exe})
	filtered := FilterJumpGroups(rows, exe)
	if len(filtered) != 1 || len(filtered[0].Items) != 1 || filtered[0].Items[0].ID == "" {
		t.Fatal(filtered)
	}
	if _, ok = WalkCustomJump(data, func(start int) (int, JumpAction, bool) { return start, JumpAction{}, true }); ok {
		t.Fatal("nonprogressing link accepted")
	}
	data[20] = 0xff
	called := false
	if _, ok = WalkCustomJump(data, func(start int) (int, JumpAction, bool) { called = true; return start + 3, JumpAction{}, true }); ok || called {
		t.Fatal("unknown CLSID passed to decoder")
	}
}

func TestJumpContextKeepsShellToolsOnShellMenu(t *testing.T) {
	s := New(t.TempDir())
	s.Surface = SurfaceDock
	s.NativeMode = true
	s.WindowGroups = map[string][]WindowRef{"Example": {{ID: 1, Token: "000000000000000000000001", Title: "Window"}}}
	s.Context("app:Example", 20, 20)
	app, tools, ret := false, false, false
	for _, v := range s.Menu.Items {
		app = app || v.Action == "jump:panel:Example"
		tools = tools || v.Action == "tile:panel"
		ret = ret || v.Action == "shell:return"
	}
	if !app || tools || !ret {
		t.Fatalf("unexpected context %+v", s.Menu)
	}
	s.Context("panel:Start", 20, 20)
	for _, v := range s.Menu.Items {
		if v.Action == "tile:panel" {
			return
		}
	}
	t.Fatal("shell tools missing from Start context")
}
