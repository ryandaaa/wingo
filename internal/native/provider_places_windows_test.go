//go:build windows && amd64

package native

import "testing"

func TestConfiguredProviderPlacesNoFabricatedLinks(t *testing.T) {
	rows := registeredProviderPlaces(`C:\Users\Fixture`,
		[]string{"Ubuntu", "Ubuntu", "../bad", `Linux\escape`, "Debian 13", "."},
		[]string{`C:\Users\Fixture\OneDrive`, `C:\Users\Fixture\OneDrive`, `D:\Work\OneDrive`, `\\nas\share`, `C:\`})
	if len(rows) != 4 {
		t.Fatalf("unexpected provider links: %+v", rows)
	}
	if rows[0].Path != `\\wsl.localhost\Debian 13` || !rows[0].Outside || rows[1].Path != `\\wsl.localhost\Ubuntu` || !rows[1].Outside {
		t.Fatal("WSL paths", rows)
	}
	if rows[2].Outside || !rows[3].Outside {
		t.Fatal("read-only launch boundaries", rows)
	}
	if rows := registeredProviderPlaces(`C:\Users\Fixture`, nil, nil); len(rows) != 0 {
		t.Fatal("fake provider links")
	}
}
