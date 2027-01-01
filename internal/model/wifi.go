package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
)

// Identity retains the adapter and saved profile, not merely SSID display text.
// SSID bytes may not be UTF-8, and two adapters or profiles can expose the same
// network name. The UI uses this stable token rather than making name-based writes.
func WiFiIdentity(adapter, profile, ssid string, bss, auth, cipher uint32) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s\x00%d/%d/%d", adapter, profile, ssid, bss, auth, cipher)))
	return hex.EncodeToString(h[:16])
}
func NormalizeWiFi(rows []WiFiNetwork) []WiFiNetwork {
	seen := map[string]WiFiNetwork{}
	for _, v := range rows {
		if v.ID == "" || v.Name == "" {
			continue
		}
		if old, ok := seen[v.ID]; !ok || v.Connected && !old.Connected || v.Connected == old.Connected && v.Quality > old.Quality {
			seen[v.ID] = v
		}
	}
	out := make([]WiFiNetwork, 0, len(seen))
	for _, v := range seen {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Connected != b.Connected {
			return a.Connected
		}
		if a.Quality != b.Quality {
			return a.Quality > b.Quality
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})
	return out
}
func FindWiFi(rows []WiFiNetwork, id string) (WiFiNetwork, bool) {
	for _, r := range rows {
		if r.ID == id && id != "" {
			return r, true
		}
	}
	return WiFiNetwork{}, false
}
func (v WiFiNetwork) CanConnect() bool {
	return v.ID != "" && v.Adapter != "" && v.Saved && v.Profile != "" && v.Connectable && !v.Connected && len(v.RawSSID) > 0 && len(v.RawSSID) <= 32 && (v.BSS == 1 || v.BSS == 2)
}
func (v WiFiNetwork) CanDisconnect() bool {
	return v.ID != "" && v.Adapter != "" && v.Connected && len(v.RawSSID) > 0 && len(v.RawSSID) <= 32
}
