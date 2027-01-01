//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"os"
	"os/exec"
)

func (h *host) launchSurface(mode string, browse string) bool {
	exe, err := os.Executable()
	if err != nil {
		h.state.Status = err.Error()
		return true
	}
	args := model.ChildSurfaceArgs(mode, browse, h.state.Dark, !h.state.Explorer.ReadOnly)
	if (h.state.IndependentDock() || h.state.IndependentDesktop()) && h.dockMonitor.Device != "" && mode != "clipboard" && mode != "capture" && mode != "record-capture" {
		args = append(args, "-window-monitor-device", h.dockMonitor.Device)
	}
	cmd := exec.Command(exe, args...)
	if err = cmd.Start(); err != nil {
		h.state.Status = fmt.Sprintf("Could not open WinGo %s: %v", mode, err)
		return true
	}
	if mode == "capture" && h.state.IndependentDock() {
		// The Capture child freezes the desktop before it shows its HWND.
		// Preserve the actual open pane so that image includes it.
		h.captureChildPID = uint32(cmd.Process.Pid)
		h.captureChildIdentity = processWindowIdentity(h.captureChildPID)
	} else {
		h.state.Panel = ""
		h.state.Focus = ""
		h.state.Menu.Items = nil
	}
	_ = cmd.Process.Release()
	h.state.Status = ""
	return true
}
func (h *host) launchInternal(name string) bool {
	if name == "7-Zip" || name == "Archives" {
		return h.launchBundledSevenZip("")
	}
	if name == "Windows Settings" || name == "Settings" {
		return h.systemAction("system-settings:home")
	}
	if !h.state.IndependentDock() && !h.state.IndependentDesktop() && !h.state.IndependentWindow() && name != "Notes" && name != "Archives" && name != "Screenshot" && name != "Clipboard" {
		return false
	}
	mode := ""
	switch name {
	case "Clipboard":
		mode = "clipboard"
	case "Screenshot":
		mode = "capture"
	case "Notes":
		mode = "notes"
	case "Photos":
		mode = "photos"
	case "Calculator":
		mode = "calc"
	case "Files":
		mode = "files"
	case "Studio":
		mode = "studio"
	case "Registry Editor":
		mode = "registry"
	case "Event Viewer":
		mode = "events"
	case "Device Manager":
		mode = "devices"
	case "Task Manager":
		mode = "tasks"
	case "Disk usage":
		mode = "disk"
	default:
		return false
	}
	if h.state.IndependentWindow() && name == h.state.WindowApp() {
		h.state.Panel = ""
		return true
	}
	return h.launchSurface(mode, "")
}

func (h *host) openNewApp(name string) bool {
	if name == "" {
		return false
	}
	app := h.state.App(name)
	if h.launchPackagedApp(app) {
		return true
	}
	if h.launchInternal(name) {
		return true
	}
	if app.Path == "" {
		h.state.Status = "No registered application launch target"
		return true
	}
	if err := shellOpen(app.Path, h.hwnd); err != nil {
		h.state.Status = err.Error()
	} else {
		h.state.Panel = ""
		h.state.Focus = ""
	}
	return true
}
