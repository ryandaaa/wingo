//go:build windows

package native

import (
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"runtime"
	"sort"
	"strings"
)

type iconRequest = model.AppIconRequest
type iconResult struct {
	Request iconRequest
	Icon    image.Image
}
type appIconLoader struct {
	Active  bool
	Sources map[string]string
	Desired map[string]string
	Results chan []iconResult
}

func (h *host) reconcileDockIcons() {
	if !h.state.IndependentDock() {
		return
	}
	var actions []string
	if h.state.Panel == "Start" || h.state.Panel == "Search" || h.state.Panel == "All apps" || h.state.Panel == "Overflow" {
		for _, hit := range h.frame.Hits {
			actions = append(actions, hit.Action)
		}
	}
	order := h.state.AppIconOrder(actions)
	// Exact window sources for switcher previews stay separate from the
	// launch catalogue and from local monitor groups. Keep only visible
	// cards at the head of the bounded icon load order.
	apps := h.state.Apps
	useExact := h.state.Panel == "Window switcher"
	if !useExact {
		for name := range h.iconLoader.Sources {
			if strings.HasPrefix(name, "switcher-icon:") {
				useExact = true
				break
			}
		}
	}
	if useExact {
		apps = append([]model.App(nil), apps...)
		visible := map[string]bool{}
		if h.state.Panel == "Window switcher" {
			for _, hit := range h.frame.Hits {
				if id, ok := strings.CutPrefix(hit.Action, "live-window:"); ok {
					visible[id] = true
				}
			}
		}
		var priority []string
		for _, w := range h.switcherWindowRefs() {
			if a, ok := model.SwitcherIconApp(w); ok {
				apps = append(apps, a)
				if visible[w.ActionID()] {
					priority = append(priority, a.Name)
				}
			}
		}
		order = append(priority, order...)
	}
	// Keep bounded cached entries behind the current visible priorities
	// so scrolling back through Start will not flash generic icons.
	var recent []string
	for name := range h.iconLoader.Sources {
		recent = append(recent, name)
	}
	sort.Strings(recent)
	order = append(order, recent...)
	h.reconcileIcons(order, apps)
}
func (h *host) reconcileDesktopIcons() {
	if !h.state.IndependentDesktop() {
		return
	}
	apps := h.state.DesktopIconApps()
	var names []string
	for _, a := range apps {
		names = append(names, a.Name)
	}
	h.reconcileIcons(names, apps)
}
func (h *host) reconcileIcons(ordered []string, apps []model.App) {
	l := &h.iconLoader
	if h.state.NativeIcons == nil {
		h.state.NativeIcons = map[string]image.Image{}
	}
	if l.Sources == nil {
		l.Sources = map[string]string{}
	}
	var requests []model.AppIconRequest
	l.Desired, requests = model.PlanAppIcons(ordered, apps, l.Sources, 128)
	for name, path := range l.Sources {
		if next, ok := l.Desired[name]; !ok || !strings.EqualFold(path, next) {
			delete(l.Sources, name)
			delete(h.state.NativeIcons, name)
		}
	}
	if l.Active || len(requests) == 0 {
		return
	}
	l.Active = true
	if l.Results == nil {
		l.Results = make(chan []iconResult, 1)
	}
	// One bounded batch; Shell icon providers may block, never UI thread.
	requests = requests[:min(len(requests), 24)]
	hwnd, ch := h.hwnd, l.Results
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		hr, _, _ := pCoInitialize.Call(0, 2)
		if !failed(hr) {
			defer pCoUninitialize.Call()
		}
		out := make([]iconResult, 0, len(requests))
		for _, r := range requests {
			var icon image.Image
			if r.AUMID != "" {
				if !failed(hr) {
					icon = packagedAppIcon(r.AUMID)
				}
			} else if r.Path != "" {
				icon = fileIcon(r.Path)
			}
			out = append(out, iconResult{r, icon})
		}
		ch <- out
		pPostMessage.Call(hwnd, 0x8037, 0, 0)
	}()
}
func (h *host) finishAppIcons() {
	l := &h.iconLoader
	select {
	case batch := <-l.Results:
		l.Active = false
		for _, result := range batch {
			want, ok := l.Desired[result.Request.Name]
			if !ok || !strings.EqualFold(want, result.Request.CacheKey()) {
				continue
			}
			// Cache misses also, so an unavailable icon is not polled every frame.
			l.Sources[result.Request.Name] = result.Request.CacheKey()
			h.state.NativeIcons[result.Request.Name] = result.Icon
		}
		if h.state.IndependentDesktop() {
			h.reconcileDesktopIcons()
		} else {
			h.reconcileDockIcons()
		}
	default:
	}
}
