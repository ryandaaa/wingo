package model

import (
	"reflect"
	"testing"
)

func TestQuickTiles(t *testing.T) {
	s := New(t.TempDir())
	s.ToggleQuickTile("Wi-Fi")
	if len(s.QuickTiles) != 5 {
		t.Fatal(s.QuickTiles)
	}
	s.ToggleQuickTile("VPN")
	s.MoveQuickTile("up:VPN")
	if s.QuickTiles[4] != "VPN" {
		t.Fatal(s.QuickTiles)
	}
	p := s.Preferences()
	q := New(t.TempDir())
	q.ApplyPreferences(p)
	if !reflect.DeepEqual(p.QuickTiles, q.QuickTiles) {
		t.Fatal(q.QuickTiles)
	}
}
