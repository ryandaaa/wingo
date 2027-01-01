//go:build windows && amd64

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"testing"
)

func TestPortableManagerOnHostedCI(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("CI manager capability probe only")
	}
	list, routes := enumeratePortableNamespace(model.PortableNamespace, portableRoute{})
	if list.Error != "" {
		t.Logf("WPD capability unavailable: %s", list.Error)
		return
	}
	for _, row := range list.Rows {
		if row.Path != "" || !row.Dir || !model.PortableNamespaceKey(model.PortableFolderPrefix+row.ID) {
			t.Fatalf("invalid portable discovery row: %+v", row)
		}
		if route, ok := routes[model.PortableFolderPrefix+row.ID]; !ok || route.Device == "" || route.Object != "DEVICE" {
			t.Fatal("unresolved device row")
		}
	}
	t.Logf("WPD manager returned %d connected devices; no content opened", len(list.Rows))
}
