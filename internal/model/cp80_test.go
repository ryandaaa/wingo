package model

import "testing"

func TestStartOpensReadyToType(t *testing.T) {
	s := New(t.TempDir())
	s.Act("panel:Start")
	if s.Focus != "search" || s.Panel != "Start" {
		t.Fatal("not focused", s.Focus, s.Panel)
	}
	s.Input('a')
	if s.Query != "a" {
		t.Fatal("first key lost")
	}
	s.Act("panel:All apps")
	if s.Focus != "search" || s.Query != "" {
		t.Fatal("all apps search not ready")
	}
	s.Act("panel:All apps")
	if s.Focus != "" || s.Panel != "" {
		t.Fatal("not closed")
	}
}
func TestAlphabetScrollbarReachesLastFullPage(t *testing.T) {
	apps := SortedLauncherApps([]App{{Name: "Zulu"}, {Name: "Alpha"}, {Name: "Beta"}, {Name: "Bravo"}, {Name: "Zulu2"}, {Name: "Alpine"}})
	if AppSection(apps[0].Name) != "A" || AppSection(apps[len(apps)-1].Name) != "Z" || AppSection("123") != "#" {
		t.Fatal("wrong letters")
	}
	limit := AppListLimit(apps, 144)
	if limit != 4 {
		t.Fatal("wrong tail", limit)
	}
	track := Rect{10, 20, 16, 300}
	thumb := PanelScrollbarThumb(track, limit, limit, len(apps)-limit)
	if thumb.Bottom() != track.Bottom() {
		t.Fatal("bottom not aligned")
	}
	if got := PanelScrollbarIndex(track, thumb, track.Bottom(), thumb.H/2, limit); got != limit {
		t.Fatal(got)
	}
	if got := PanelScrollbarIndex(track, thumb, track.Y, thumb.H/2, limit); got != 0 {
		t.Fatal(got)
	}
}
func TestQuickBluetoothLabelNamesOnlyConnected(t *testing.T) {
	v := []BluetoothDevice{{Name: "Paired", Paired: true}, {Name: "Headphones", Connected: true}, {Name: "Mouse", Connected: true}}
	if on, name := ConnectedBluetoothLabel(v); !on || name != "Headphones +1" {
		t.Fatal(on, name)
	}
	if on, name := ConnectedBluetoothLabel(v[:1]); on || name != "" {
		t.Fatal(on, name)
	}
}
