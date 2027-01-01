//go:build windows && !amd64

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
)

func listPackagedApps() []model.App                   { return nil }
func processPackageAUMID(model.WindowIdentity) string { return "" }
func activateInstalledPackage(string) error {
	return fmt.Errorf("Packaged app activation unavailable on this architecture")
}
