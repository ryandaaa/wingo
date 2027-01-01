package model

import "testing"

func TestWindowIdentityGrouping(t *testing.T) {
	w := []WindowRef{{ID: 1, Name: "msedge", Path: "C:/Program Files/Edge/msedge.exe"}, {ID: 2, Name: "msedge", Path: "c:\\program files\\edge\\msedge.exe"}, {ID: 3, Name: "Host", Path: "C:/Host.exe", AppID: "Package!A"}, {ID: 4, Name: "Host", Path: "C:/Host.exe", AppID: "Package!B"}}
	g := GroupWindows(w, []ShortcutIdentity{{Name: "Microsoft Edge", Target: w[0].Path}, {Name: "Application A", AppID: "package!a"}})
	if len(g) != 3 || g[0].Name != "Microsoft Edge" || len(g[0].Windows) != 2 || g[1].Name != "Application A" || g[1].Key == g[2].Key {
		t.Fatal(g)
	}
}

func TestWindowGroupsNameStableAcrossFocusOrder(t *testing.T) {
	a := WindowRef{ID: 1, Name: "Common", Path: "C:/A/common.exe"}
	b := WindowRef{ID: 2, Name: "Common", Path: "C:/B/common.exe"}
	first := GroupWindows([]WindowRef{a, b}, nil)
	second := GroupWindows([]WindowRef{b, a}, nil)
	if first[0].Name != second[1].Name || first[1].Name != second[0].Name {
		t.Fatal("display names changed with Z-order", first, second)
	}
}
