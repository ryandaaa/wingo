package model

import "testing"

func TestWiFiIdentityAndActions(t *testing.T) {
	a := WiFiNetwork{Name: "Home", Adapter: "adapter A", Profile: "Home trusted", RawSSID: "Home", BSS: 1, Quality: 70, Saved: true, Connectable: true}
	a.ID = WiFiIdentity(a.Adapter, a.Profile, a.RawSSID, a.BSS, 1, 1)
	b := a
	b.Adapter = "adapter B"
	b.ID = WiFiIdentity(b.Adapter, b.Profile, b.RawSSID, b.BSS, 1, 1)
	b.Connected = true
	c := a
	c.Profile = "Home guest"
	c.ID = WiFiIdentity(c.Adapter, c.Profile, c.RawSSID, c.BSS, 1, 1)
	c.Saved = false
	rows := NormalizeWiFi([]WiFiNetwork{a, b, c, a})
	if len(rows) != 3 || rows[0].ID != b.ID {
		t.Fatal(rows)
	}
	if !a.CanConnect() || b.CanConnect() || !b.CanDisconnect() || c.CanConnect() {
		t.Fatal("invalid eligibility")
	}
	if v, ok := FindWiFi(rows, a.ID); !ok || v.Adapter != a.Adapter {
		t.Fatal(v)
	}
	if _, ok := FindWiFi(rows, "Home"); ok {
		t.Fatal("matched SSID instead of identity")
	}
}
