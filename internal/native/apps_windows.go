//go:build windows

package native

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

var shell32 = windows.NewLazySystemDLL("shell32.dll")
var (
	pShellExecute     = shell32.NewProc("ShellExecuteW")
	pSHGetFileInfo    = shell32.NewProc("SHGetFileInfoW")
	pDestroyIcon      = user32.NewProc("DestroyIcon")
	pDrawIcon         = user32.NewProc("DrawIconEx")
	pCreateDC         = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC         = gdi32.NewProc("DeleteDC")
	pCreateDIB        = gdi32.NewProc("CreateDIBSection")
	pSelectObject     = gdi32.NewProc("SelectObject")
	pDeleteObject     = gdi32.NewProc("DeleteObject")
	pEnumWindows      = user32.NewProc("EnumWindows")
	pVisible          = user32.NewProc("IsWindowVisible")
	pGetWindow        = user32.NewProc("GetWindow")
	pGetWindowText    = user32.NewProc("GetWindowTextW")
	pGetWindowTextLen = user32.NewProc("GetWindowTextLengthW")
	pGetWindowLong    = user32.NewProc("GetWindowLongPtrW")
	pWindowPID        = user32.NewProc("GetWindowThreadProcessId")
	pSetForeground    = user32.NewProc("SetForegroundWindow")
	pIsIconic         = user32.NewProc("IsIconic")
	pQueryProcess     = kernel32.NewProc("QueryFullProcessImageNameW")
)

type shellInfo struct {
	Icon    uintptr
	Index   int32
	Attr    uint32
	Display [260]uint16
	Type    [80]uint16
}
type windowApp struct {
	Handle                                                                 uintptr
	Name, Path, Title, Token                                               string
	Identity                                                               model.WindowIdentity
	Minimized, Maximized, CanMinimize, CanMaximize, CanResize, AlwaysOnTop bool
}

func listShortcuts() []model.App {
	var apps []model.App
	seen := map[string]bool{}
	visited := 0
	for _, base := range []string{os.Getenv("APPDATA"), os.Getenv("ProgramData")} {
		if base == "" || visited >= 16384 {
			continue
		}
		root := filepath.Join(base, "Microsoft", "Windows", "Start Menu", "Programs")
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			visited++
			if visited >= 16384 || len(apps) >= 512 {
				return filepath.SkipAll
			}
			if err != nil {
				return nil
			}
			if len(apps) >= 512 {
				return filepath.SkipAll
			}
			if d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(p))
			if ext != ".lnk" && ext != ".url" {
				return nil
			}
			name := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))
			key := strings.ToLower(name)
			if seen[key] {
				return nil
			}
			seen[key] = true
			apps = append(apps, model.App{Name: name, Icon: "monitor", Color: "#a7dcc0", Path: p})
			return nil
		})
	}
	sort.Slice(apps, func(i, j int) bool { return strings.ToLower(apps[i].Name) < strings.ToLower(apps[j].Name) })
	return apps
}
func shellOpen(path string, hwnd uintptr) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	op, _ := windows.UTF16PtrFromString("open")
	r, _, _ := pShellExecute.Call(hwnd, uintptr(unsafe.Pointer(op)), uintptr(unsafe.Pointer(p)), 0, 0, 1)
	if r <= 32 {
		return fmt.Errorf("Windows could not open item (%d)", r)
	}
	return nil
}
func fileIcon(path string) image.Image        { return resolvedLocalAppIcon(path) }
func bitmapFromIcon(icon uintptr) image.Image { return bitmapFromIconSized(icon, 32) }
func bitmapFromIconSized(icon uintptr, size int) image.Image {
	size = max(16, min(128, size))
	dc, _, _ := pCreateDC.Call(0)
	if dc == 0 {
		return nil
	}
	defer pDeleteDC.Call(dc)
	bi := bitmapHeader{Size: 40, Width: int32(size), Height: -int32(size), Planes: 1, Bits: 32}
	var bits uintptr
	bmp, _, _ := pCreateDIB.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == 0 {
		if bmp != 0 {
			pDeleteObject.Call(bmp)
		}
		return nil
	}
	defer pDeleteObject.Call(bmp)
	old, _, _ := pSelectObject.Call(dc, bmp)
	if old == 0 || old == ^uintptr(0) {
		return nil
	}
	defer pSelectObject.Call(dc, old)
	px := unsafe.Slice((*byte)(unsafe.Pointer(bits)), size*size*4)
	clear(px)
	d, _, _ := pDrawIcon.Call(dc, 0, 0, icon, uintptr(size), uintptr(size), 0, 0, 3)
	if d == 0 {
		return nil
	}
	im := image.NewRGBA(image.Rect(0, 0, size, size))
	alpha := false
	for i := 3; i < len(px); i += 4 {
		if px[i] != 0 {
			alpha = true
			break
		}
	}
	if alpha {
		result, err := model.ShellBitmap(px, size, size)
		if err == nil {
			return result
		}
	}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			i := (y*size + x) * 4
			a := px[i+3]
			if !alpha && (px[i]|px[i+1]|px[i+2]) != 0 {
				a = 255
			}
			im.SetRGBA(x, y, color.RGBA{px[i+2], px[i+1], px[i], a})
		}
	}
	return im
}

type windowEnumContext struct {
	own       uintptr
	result    []windowApp
	processes map[uint32]windowProcessIdentity
}

var enumWindowsContexts callbackRegistry[windowEnumContext]
var enumCallback = syscall.NewCallback(func(hwnd, lparam uintptr) uintptr {
	ctx, ok := enumWindowsContexts.get(lparam)
	if !ok {
		return 0
	}
	if len(ctx.result) >= 1024 {
		return 0
	}
	if hwnd == ctx.own || !windowCandidate(hwnd) {
		return 1
	}
	title := windowTitle(hwnd)
	if title == "" || title == "Program Manager" {
		return 1
	}
	id := readWindowIdentity(hwnd, ctx.processes)
	if !id.Valid() {
		return 1
	}
	name := strings.TrimSuffix(filepath.Base(id.Path), filepath.Ext(id.Path))
	if name == "" {
		name = title
	}
	iconic, _, _ := pIsIconic.Call(hwnd)
	zoomed, _, _ := pIsZoomed.Call(hwnd)
	style, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(15))
	ex, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(19))
	ctx.result = append(ctx.result, windowApp{Handle: hwnd, Name: name, Path: id.Path, Title: title, Token: id.Token(uint64(hwnd), title), Identity: id, Minimized: iconic != 0, Maximized: zoomed != 0, CanMinimize: style&0x20000 != 0, CanMaximize: style&0x10000 != 0, CanResize: style&0x40000 != 0 && style&0xc00000 != 0, AlwaysOnTop: ex&8 != 0})
	return 1
})

func windowList(own uintptr) []windowApp {
	ctx := &windowEnumContext{own: own, processes: map[uint32]windowProcessIdentity{}}
	token := enumWindowsContexts.add(ctx)
	defer enumWindowsContexts.remove(token)
	pEnumWindows.Call(enumCallback, token)
	return ctx.result
}
func (h *host) initApps() {
	h.state.NativeIcons = map[string]image.Image{}
	h.state.Running = map[string]bool{}
	// The standalone preview always owns Files/Studio; installed applications use real shortcuts.
	archiveApp := h.state.App("7-Zip")
	if launcher, e := bundledSevenZipLauncher(); e == nil {
		archiveApp.Path = launcher
	}
	apps := []model.App{h.state.App("Files"), h.state.App("Studio"), h.state.App("Windows Settings"), h.state.App("Calculator"), h.state.App("Photos"), h.state.App("Notes"), archiveApp, h.state.App("Screenshot"), h.state.App("Clipboard"), {Name: "Task Manager", Icon: "monitor", Color: "#a7dcc0"}, {Name: "Device Manager", Icon: "monitor", Color: "#d7c6ff"}, {Name: "Event Viewer", Icon: "activity", Color: "#d7c6ff"}, {Name: "Registry Editor", Icon: "layers", Color: "#d7c6ff"}, {Name: "Disk usage", Icon: "monitor", Color: "#d7c6ff"}}
	h.state.Apps = apps
	h.baseApps = append([]model.App(nil), apps...)
	h.state.Pinned = []string{"Files", "Studio"}
	h.state.DockPinned = append([]string(nil), h.state.Pinned...)
	h.state.DockApps = append([]string(nil), h.state.DockPinned...)
}

func (h *host) reconcileWindows() {
	if h.state.NativeIcons == nil {
		h.state.NativeIcons = map[string]image.Image{}
	}
	h.state.Apps = append([]model.App(nil), h.baseApps...)
	h.state.Running = map[string]bool{}
	h.state.Foreground = ""
	fg, _, _ := pForeground.Call()
	if fg == h.hwnd && h.state.IndependentDock() {
		fg = h.focusBeforeDock
	}
	groups := model.GroupWindows(h.windowRefs, h.shortcuts)
	h.state.WindowGroups = map[string][]model.WindowRef{}
	for _, g := range groups {
		h.state.Running[g.Name] = true
		h.state.WindowGroups[g.Name] = append([]model.WindowRef(nil), g.Windows...)
		for _, w := range g.Windows {
			if uintptr(w.ID) == fg {
				h.state.Foreground = g.Name
			}
		}
		found := false
		for _, a := range h.state.Apps {
			if strings.EqualFold(a.Name, g.Name) {
				found = true
				break
			}
		}
		if !found {
			h.state.Apps = append(h.state.Apps, model.App{Name: g.Name, Icon: "monitor", Color: "#a7dcc0", Path: g.Path})
		}
	}
	realForeground, _, _ := pForeground.Call()
	h.state.ReconcileWindowAttention(uint64(realForeground))
	previous := h.state.DockApps
	h.state.DockApps = append([]string(nil), h.state.DockPinned...)
	seen := map[string]bool{}
	for _, n := range h.state.DockApps {
		seen[n] = true
	}
	for _, n := range previous {
		if !seen[n] && h.state.Running[n] {
			h.state.DockApps = append(h.state.DockApps, n)
			seen[n] = true
		}
	}
	for _, g := range groups {
		if !seen[g.Name] {
			h.state.DockApps = append(h.state.DockApps, g.Name)
			seen[g.Name] = true
		}
	}

	h.reconcileDockIcons()

}
func (h *host) appAction(a string) bool {
	name, ok := strings.CutPrefix(a, "app:")
	if !ok {
		return false
	}
	app := h.state.App(name)
	if app.Packaged() {
		matched := false
		for _, w := range h.state.WindowGroups[name] {
			if strings.EqualFold(w.AppID, app.AUMID) {
				matched = true
				break
			}
		}
		if !matched {
			return h.launchPackagedApp(app)
		}
	}
	if group := h.state.WindowGroups[name]; len(group) > 0 {
		if len(group) > 1 && h.state.IndependentDock() {
			if h.state.Panel == "Windows" && h.state.GroupName == name {
				h.state.Panel = ""
				return true
			}
			h.state.GroupName = name
			h.state.Panel = "Windows"
			h.state.GroupPreview = true
			h.state.GroupPreviewUnavailable = nil
			h.state.PanelScroll = 0
			h.state.GroupSelection = group[0].ActionID()
			h.state.Focus = ""
			return true
		}
		for _, w := range group {
			if w.ID != 0 {
				fg, _, _ := pForeground.Call()
				if h.state.IndependentDock() && h.state.Panel == "" && !w.Minimized && w.CanMinimize && (fg == uintptr(w.ID) || fg == h.hwnd && h.focusBeforeDock == uintptr(w.ID)) {
					return h.requestWindowChange("minimize", w.ActionID())
				}
				return h.activateWindow(w.ActionID())
			}
		}
	}
	if h.launchInternal(name) {
		return true
	}
	if name == "Files" || name == "Studio" || name == "Settings" || name == "Calendar" || name == "Task Manager" || name == "Device Manager" || name == "Event Viewer" || name == "Registry Editor" || name == "Disk usage" || name == "Calculator" || name == "Photos" {
		return false
	}
	if h.launchPackagedApp(app) {
		return true
	}
	if app.Path != "" {
		if err := shellOpen(app.Path, h.hwnd); err != nil {
			h.state.Status = err.Error()
		}
		h.state.Panel = ""
		return true
	}
	return false
}
