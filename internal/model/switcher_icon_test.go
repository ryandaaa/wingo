package model

import "testing"

func TestSwitcherIconIdentityNotWindowName(t *testing.T) {
	a := WindowRef{ID: 1, Token: "0123456789abcdef01234567", Name: "Example", Title: "One", Path: `C:\apps\example.exe`}
	x, ok := SwitcherIconApp(a)
	if !ok || x.Path != a.Path {
		t.Fatal(x)
	}
	b := a
	b.ID = 2
	b.Title = "Another"
	b.Token = "abcdef0123456789abcdef01"
	y, ok := SwitcherIconApp(b)
	if !ok || y.Name != x.Name {
		t.Fatal("same source not reused")
	}
	b.Path = `C:\other\example.exe`
	y, ok = SwitcherIconApp(b)
	if !ok || y.Name == x.Name {
		t.Fatal("different executable conflated")
	}
	b.Token = ""
	if _, ok := SwitcherIconApp(b); ok {
		t.Fatal("unverified fixture became icon probe")
	}
}
