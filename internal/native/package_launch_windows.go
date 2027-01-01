//go:build windows

package native

import "github.com/ryandaaa/wingo/internal/model"

type packageLaunchResult struct {
	name string
	err  error
}

func (h *host) launchPackagedApp(app model.App) bool {
	if app.AUMID == "" {
		return false
	}
	if !model.IsInstalledPackageSelection(app, h.baseApps) {
		h.state.Status = "Installed app changed; select it again"
		return true
	}
	if h.packageLaunchResults != nil {
		h.state.Status = "An app is already opening"
		return true
	}
	h.packageLaunchResults = make(chan packageLaunchResult, 1)
	ch, hwnd := h.packageLaunchResults, h.hwnd
	h.state.Panel = ""
	h.state.Focus = ""
	h.state.Menu.Items = nil
	h.state.Status = ""
	go func() {
		ch <- packageLaunchResult{app.Name, activateInstalledPackage(app.AUMID)}
		pPostMessage.Call(hwnd, 0x8060, 0, 0)
	}()
	return true
}

func (h *host) finishPackageLaunch() {
	if h.packageLaunchResults == nil {
		return
	}
	select {
	case result := <-h.packageLaunchResults:
		h.packageLaunchResults = nil
		if result.err != nil {
			h.state.Status = "Could not open " + result.name + ": " + result.err.Error()
		} else {
			h.scheduleWindowRefresh(120)
		}
	default:
	}
}
