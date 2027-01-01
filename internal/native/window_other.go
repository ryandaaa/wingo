//go:build !windows

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
)

func Run(*model.State) error {
	return errors.New("WinGo GUI runs on Windows; use cmd/render for off-screen visual tests")
}

func ReportStartupError(error)   {}
func RunOverlay(int, bool) error { return errors.New("WinGo Overlay runs on Windows only") }

func RunOverlayAll(bool) error { return errors.New("WinGo Overlay runs on Windows only") }

func RunBrutal(int, bool) error { return errors.New("WinGo temporary shell runs on Windows only") }
func RunBrutalWatch(uint32, uint64, string, string, string, string, string, uint32, uint64, string, string, string, string, string, ...string) error {
	return errors.New("WinGo recovery runs on Windows only")
}

func ValidateEditableRoot(string) error {
	return errors.New("WinGo native editing runs on Windows only")
}

func RunBrutalGuarded(int, bool) error {
	return errors.New("WinGo temporary shell runs on Windows only")
}
func RunBrutalRegistryGuard(uint32, uint64, string, string) error {
	return errors.New("WinGo recovery runs on Windows only")
}
func RestoreBrutalRegistrySettings() error { return errors.New("WinGo recovery runs on Windows only") }

func CheckBrutalRegistrySettings() error { return errors.New("WinGo recovery runs on Windows only") }

func RunBrutalWithGestures(int, bool, bool) error {
	return errors.New("WinGo temporary gesture shell runs on Windows only")
}

func CheckBrutalDisplayTopology() error {
	return errors.New("WinGo display check runs on Windows only")
}

func RunBrutalGuardedAll(bool) error { return errors.New("WinGo temporary shell runs on Windows only") }

func RunStaging(bool, bool) error      { return errors.New("WinGo staging runs on Windows only") }
func ApplyStagingUpdate(...bool) error { return errors.New("WinGo staging runs on Windows only") }

func RunStagingTray(bool, bool) error { return errors.New("WinGo tray staging runs on Windows only") }
func RunLegacyTrayHost(string, string, string, string) error {
	return errors.New("WinGo tray host runs on Windows only")
}
