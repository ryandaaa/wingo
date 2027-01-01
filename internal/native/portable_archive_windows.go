//go:build windows

package native

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ryandaaa/wingo/internal/model"
)

func bundledSevenZipLauncher() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	path := filepath.Join(filepath.Dir(exe), "7-ZipPortable", "7-ZipPortable.exe")
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || !model.IndexItemAllowed(st) {
		return "", errors.New("7-Zip Portable is missing; extract the complete WinGo package")
	}
	return path, nil
}

// Launch the unmodified PortableApps launcher, never the underlying 7zFM
// directly and never a PATH lookup. The launcher keeps its own settings in
// its portable Data folder; WinGo does not install associations or services.
func (h *host) launchBundledSevenZip(path string) bool {
	exe, err := bundledSevenZipLauncher()
	if err != nil {
		h.state.Status = err.Error()
		return true
	}
	var args []string
	if path != "" {
		path, err = filepath.Abs(path)
		if err != nil || !model.IsPortableArchive(path) {
			h.state.Status = "Select a supported archive"
			return true
		}
		st, err := os.Stat(path)
		if err != nil || !st.Mode().IsRegular() {
			h.state.Status = "Archive is unavailable"
			return true
		}
		args = append(args, path)
	}
	// Sandbox smoke tests must never launch the external utility.
	if h.smoke != nil {
		h.state.Status = "7-Zip launch suppressed in smoke test"
		return true
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		h.state.Status = err.Error()
		return true
	}
	_ = cmd.Process.Release()
	h.state.Panel = ""
	h.state.Focus = ""
	h.state.Menu.Items = nil
	h.state.Status = ""
	return true
}
