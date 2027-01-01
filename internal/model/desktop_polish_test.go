package model

import (
	"path/filepath"
	"testing"
	"time"
)

func TestMinimizedCaptionPolicyAndMetricRestore(t *testing.T) {
	for _, v := range []int32{0, 1, 2, 4, 8, 9, 15, 0x20} {
		on := MinimizedArrange(v, true)
		if on&MinimizedHideFlag == 0 || on&^MinimizedHideFlag != v&^MinimizedHideFlag {
			t.Fatal(v, on)
		}
		if got := MinimizedArrange(on, v&MinimizedHideFlag != 0); got != v {
			t.Fatal("restore", v, got)
		}
	}
	m := Bounds{0, 0, 1920, 1080}
	stub := Bounds{8, 1046, 191, 1080}
	if !MinimizedCaptionStub(true, stub, m) {
		t.Fatal("caption not recognized")
	}
	for _, r := range []Bounds{{-32000, -32000, -31800, -31968}, {0, 0, 1920, 1080}, {3000, 1046, 3190, 1080}} {
		if MinimizedCaptionStub(true, r, m) {
			t.Fatal("unrelated window moved", r)
		}
	}
	if MinimizedCaptionStub(false, stub, m) {
		t.Fatal("normal window moved")
	}
}
func TestCaptureToastExpiryPreservesImage(t *testing.T) {
	now := time.Now()
	deadline := now.Add(time.Second)
	for _, tc := range []struct {
		confirmed, copied, saved, held bool
		at                             time.Time
		want                           bool
	}{
		{true, true, false, false, now, false},
		{true, true, false, false, deadline, true},
		{true, false, true, false, deadline, true},
		{true, false, false, false, deadline, false},
		{true, true, false, true, deadline, false},
		{false, true, false, false, deadline, false},
	} {
		if got := CaptureToastCanDismiss(tc.confirmed, tc.copied, tc.saved, tc.held, deadline, tc.at); got != tc.want {
			t.Fatal(tc, got)
		}
	}
}
func TestDesktopIconInstanceSelectionAndStartVisibleApps(t *testing.T) {
	root := t.TempDir()
	s := New(root)
	s.Surface = SurfaceDesktop
	entry := func(n string) Entry { return Entry{Name: n, Path: filepath.Join(root, n), InfoKnown: true} }
	a, b := entry("GridCraft.lnk"), entry("MetroList.lnk")
	doc := entry("private.pdf")
	bad := entry("remote.lnk")
	bad.Link = true
	s.SetDesktopFiles([]string{root}, []Entry{a, b, doc, bad}, false)
	apps := s.DesktopIconApps()
	if len(apps) != 2 {
		t.Fatal(apps)
	}
	ids := map[string]string{}
	for _, app := range apps {
		ids[app.Name] = app.Path
	}
	if ids[DesktopFileID(a.Path)] != a.Path || ids[DesktopFileID(b.Path)] != b.Path {
		t.Fatal("shared generic key", ids)
	}
	s.Surface = SurfaceDock
	s.NativeMode = true
	s.Panel = "Start"
	s.Query = "Viewer"
	s.Apps = []App{{Name: "Viewer", Path: "viewer.lnk"}, {Name: "Other app", Path: "other.lnk"}}
	rows := s.SearchRows()
	if len(rows) == 0 {
		t.Fatal("no search")
	}
	order := s.AppIconOrder([]string{"app:Other app", rows[0].Action, "search-result:invalid"})
	_, req := PlanAppIcons(order, s.Apps, nil, 128)
	seen := map[string]bool{}
	for _, q := range req {
		seen[q.Name] = true
	}
	if !seen["Viewer"] || !seen["Other app"] {
		t.Fatal("visible unpinned app icon not scheduled", req)
	}
}
