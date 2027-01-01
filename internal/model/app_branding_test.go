package model

import "testing"

func TestInternalAppBrandingKeepsIdentityAndExternalTitles(t *testing.T) {
	for name, suffix := range internalAppIDs {
		title := InternalAppTitle(name)
		if title == name || title[len(title)-1] != '.' {
			t.Fatal("incorrect caption", name, title)
		}
		for _, v := range []string{title, "WinGo " + name} {
			got, id, ok := InternalAppFromTitle(v)
			if !ok || got != name || id != "WinGo.Internal."+suffix {
				t.Fatal("identity changed", v, got, id)
			}
			w := WindowRef{Name: name, Title: v, AppID: id}
			if w.PresentationTitle() != title {
				t.Fatal("legacy display not normalized")
			}
			w.AppID = "other"
			if w.PresentationTitle() != v {
				t.Fatal("external title modified")
			}
		}
		if (App{Name: name, Path: "C:/external.lnk"}).PresentationName() != name {
			t.Fatal("installed app name modified", name)
		}
	}
	for _, name := range []string{"Windows Explorer", "Jelajah", "Terminal", "Settings", "WinGo Bloom dock", "WinGo Bloom desktop", "WinGo Bloom — standalone preview"} {
		if InternalAppTitle(name) != name {
			t.Fatal("unrelated name changed", name)
		}
		if _, _, ok := InternalAppFromTitle(name); ok {
			t.Fatal("unrelated title classified", name)
		}
	}
	s := New("")
	s.WindowGroups = map[string][]WindowRef{"Notes": {{Name: "Notes", Title: "notes.", AppID: "external"}}}
	if s.AppPresentation("Notes") != "Notes" {
		t.Fatal("third-party group renamed")
	}
	s.WindowGroups["Notes"][0].AppID = "WinGo.Internal.Notes"
	if s.AppPresentation("Notes") != "notes." || s.App("Notes").Name != "Notes" {
		t.Fatal("display mutation corrupted identity")
	}
}
