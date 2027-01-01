//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

// Only resolve actions against current query results, never a stale ordinal
// or an arbitrary client-provided path.
func (h *host) openSearchResult(action string) bool {
	if !strings.HasPrefix(action, "search-result:") {
		return false
	}
	row, ok := h.state.ResolveSearchRow(action)
	if !ok {
		return true
	}
	if row.File {
		h.openIndexedPath(row.App.Path)
		return true
	}
	name := row.App.Name
	if row.App.AUMID != "" {
		if h.state.App(name) == row.App && model.IsInstalledPackageSelection(row.App, h.baseApps) {
			return h.appAction("app:" + name)
		}
		return h.launchPackagedApp(row.App)
	}
	// App actions use their display name internally. If discovery has two
	// entries with the same name, launch the exact clicked shortcut instead.
	if h.state.App(name).Path != row.App.Path && row.App.Path != "" {
		if err := shellOpen(row.App.Path, h.hwnd); err != nil {
			h.state.Status = err.Error()
		} else {
			h.state.Panel = ""
			h.state.Focus = ""
		}
		return true
	}
	if !h.appAction("app:" + name) {
		h.state.Act("app:" + name)
		if name == "Registry Editor" {
			h.requestRegistry()
		}
		if name == "Event Viewer" {
			h.requestEvents()
		}
		if name == "Device Manager" {
			h.requestDeviceInventory()
		}
		if name == "Task Manager" {
			h.requestTasks()
			pSetTimer.Call(h.hwnd, 4, 2000, 0)
		}
	}
	if h.state.Panel == "" {
		h.state.Focus = ""
	}
	return true
}
func (h *host) stepSearchResult(delta int) {
	visible := 0
	for _, hit := range h.frame.Hits {
		if strings.HasPrefix(hit.Action, "search-result:") {
			visible++
		}
	}
	h.state.StepSearch(delta, visible)
}
func (h *host) enterSearchResult() {
	_, calc := model.SearchCalculation(h.state.Query)
	action := h.state.SearchSelection(h.state.SearchRows(), calc)
	if action == "" {
		return
	}
	// Don't activate a row that has not actually been drawn. In particular,
	// the async index worker can change the model before the next WM_PAINT.
	for _, hit := range h.frame.Hits {
		if hit.Action == action {
			if action == model.SearchCalcAction {
				h.systemAction(action)
			} else {
				h.openSearchResult(action)
			}
			return
		}
	}
}

func (h *host) openSearchNewResult(action string) bool {
	token, ok := strings.CutPrefix(action, "search-new:")
	if !ok {
		return false
	}
	row, ok := h.state.ResolveSearchRow("search-result:" + token)
	if !ok || row.File {
		return true
	}
	if row.App.AUMID != "" {
		return h.launchPackagedApp(row.App)
	}
	if h.state.App(row.App.Name).Path == row.App.Path {
		return h.openNewApp(row.App.Name)
	}
	if row.App.Path != "" {
		if err := shellOpen(row.App.Path, h.hwnd); err != nil {
			h.state.Status = err.Error()
		} else {
			h.state.Panel = ""
			h.state.Focus = ""
		}
	}
	return true
}
