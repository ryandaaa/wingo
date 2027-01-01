package model

import "testing"

func TestNativeSettingsSeparateFromStudio(t *testing.T) {
	for p, want := range map[string]string{"home": "ms-settings:", "bluetooth": "ms-settings:bluetooth", "display": "ms-settings:display"} {
		if got, ok := NativeSettingsURI(p); !ok || got != want {
			t.Fatal(p, got, ok)
		}
	}
	for _, p := range []string{"", "bluetooth&pair=any", "https://example.com", "unknown"} {
		if _, ok := NativeSettingsURI(p); ok {
			t.Fatal("unapproved", p)
		}
	}
	s := New(t.TempDir())
	if s.App("Windows Settings").Icon != "settings" {
		t.Fatal("missing Settings catalog row")
	}
	s.Window = "Files"
	s.Act("app:Windows Settings")
	if s.Window != "Files" {
		t.Fatal("Windows settings opened Studio")
	}
	s.Act("app:Studio")
	if s.Window != "Studio" {
		t.Fatal("Studio unavailable")
	}
}
