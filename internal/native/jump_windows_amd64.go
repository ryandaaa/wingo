//go:build windows && amd64

package native

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var jumpTitleKey = propertyKey{windows.GUID{Data1: 0xf29f85e0, Data2: 0x4ff9, Data3: 0x1068, Data4: [8]byte{0xab, 0x91, 0x08, 0x00, 0x2b, 0x27, 0xb3, 0xd9}}, 2}
var jumpSeparatorKey = propertyKey{windows.GUID{Data1: 0x9f4c2855, Data2: 0x9f79, Data3: 0x4b39, Data4: [8]byte{0xa8, 0xd0, 0xe1, 0xd4, 0x2d, 0xe1, 0xd5, 0xf3}}, 6}

type jumpResult struct {
	App, Exe, AppID string
	Snapshot        model.JumpSnapshot
}

func (h *host) jumpExe(name string) string {
	for _, w := range h.state.WindowGroups[name] {
		if filepath.IsAbs(w.Path) && strings.EqualFold(filepath.Ext(w.Path), ".exe") {
			return w.Path
		}
	}
	for _, a := range h.shortcuts {
		if a.Name == name && filepath.IsAbs(a.Target) && strings.EqualFold(filepath.Ext(a.Target), ".exe") {
			return a.Target
		}
	}
	a := h.state.App(name)
	if filepath.IsAbs(a.Path) && strings.EqualFold(filepath.Ext(a.Path), ".exe") {
		return a.Path
	}
	return ""
}
func decodeJumpData(raw []byte, exe string) []model.JumpGroup {
	if len(raw) < 12 || len(raw) > 1<<20 || pRecentMemoryStream.Find() != nil {
		return nil
	}
	stream, _, _ := pRecentMemoryStream.Call(uintptr(unsafe.Pointer(&raw[0])), uintptr(len(raw)))
	runtime.KeepAlive(raw)
	if stream == 0 {
		return nil
	}
	defer com(stream, 2)
	groups, ok := model.WalkCustomJump(raw, func(start int) (int, model.JumpAction, bool) {
		if start+76 > len(raw) || raw[start] != 0x4c || raw[start+1] != 0 || raw[start+2] != 0 || raw[start+3] != 0 {
			return 0, model.JumpAction{}, false
		}
		if failed(com(stream, 5, uintptr(start), 0, 0)) {
			return 0, model.JumpAction{}, false
		}
		var link, persist uintptr
		hr, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, uintptr(unsafe.Pointer(&iidShellLinkW)), uintptr(unsafe.Pointer(&link)))
		if failed(hr) || link == 0 {
			return 0, model.JumpAction{}, false
		}
		defer com(link, 2)
		if failed(com(link, 0, uintptr(unsafe.Pointer(&iidRecentPersistStream)), uintptr(unsafe.Pointer(&persist)))) || persist == 0 {
			return 0, model.JumpAction{}, false
		}
		defer com(persist, 2)
		if failed(com(persist, 5, stream)) {
			return 0, model.JumpAction{}, false
		}
		var next uint64
		if failed(com(stream, 5, 0, 1, uintptr(unsafe.Pointer(&next)))) || next > uint64(len(raw)) || next <= uint64(start) {
			return 0, model.JumpAction{}, false
		}
		targetBuf := make([]uint16, 32768)
		if failed(com(link, 3, uintptr(unsafe.Pointer(&targetBuf[0])), uintptr(len(targetBuf)), 0, 4)) {
			return int(next), model.JumpAction{}, true
		}
		target := windows.UTF16ToString(targetBuf)
		if !model.SameJumpTarget(target, exe) {
			return int(next), model.JumpAction{}, true
		}
		var title string
		var store uintptr
		if !failed(com(link, 0, uintptr(unsafe.Pointer(&iidPropertyStore)), uintptr(unsafe.Pointer(&store)))) && store != 0 {
			defer com(store, 2)
			var sep propVariant
			if !failed(com(store, 5, uintptr(unsafe.Pointer(&jumpSeparatorKey)), uintptr(unsafe.Pointer(&sep)))) {
				separator := sep.VT == 11 && uint16(sep.Ptr) != 0
				pPropVariantClear.Call(uintptr(unsafe.Pointer(&sep)))
				if separator {
					return int(next), model.JumpAction{}, true
				}
			}
			title = readPropertyString(store, &jumpTitleKey)
		}
		if title == "" {
			var desc [1024]uint16
			if !failed(com(link, 6, uintptr(unsafe.Pointer(&desc[0])), uintptr(len(desc)))) {
				title = windows.UTF16ToString(desc[:])
			}
		}
		var args [8193]uint16
		if failed(com(link, 10, uintptr(unsafe.Pointer(&args[0])), uintptr(len(args)))) {
			return int(next), model.JumpAction{}, true
		}
		if args[len(args)-1] != 0 {
			return int(next), model.JumpAction{}, true
		}
		return int(next), model.JumpAction{Title: title, Target: target, Args: windows.UTF16ToString(args[:])}, true
	})
	if !ok {
		return nil
	}
	return model.FilterJumpGroups(groups, exe)
}
func readCustomJumpList(exe string) model.JumpSnapshot {
	r := model.JumpSnapshot{}
	if exe == "" {
		r.Status = "No verified executable for this app"
		return r
	}
	base := strings.ToLower(filepath.Base(exe))
	switch base {
	case "cmd.exe", "powershell.exe", "pwsh.exe", "wscript.exe", "cscript.exe", "mshta.exe", "rundll32.exe", "regsvr32.exe", "msiexec.exe", "python.exe", "pythonw.exe", "node.exe", "perl.exe", "ruby.exe", "java.exe", "javaw.exe", "bash.exe", "sh.exe", "wsl.exe", "wt.exe", "windowsterminal.exe":
		r.Status = "Command hosts do not expose automatic jump actions in WinGo"
		return r
	}
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		r.Status = "Windows app data is unavailable"
		return r
	}
	dir := filepath.Join(appdata, "Microsoft", "Windows", "Recent", "CustomDestinations")
	fs, _, e := openLocalIndexRoot(dir)
	if e != nil {
		r.Status = "No custom destination list available"
		return r
	}
	defer fs.Close()
	f, e := fs.Open(".")
	if e != nil {
		r.Status = "Custom destination list is inaccessible"
		return r
	}
	defer f.Close()
	names, e := f.ReadDir(4096)
	if len(names) >= 4096 {
		r.Partial = true
	}
	if e != nil && len(names) == 0 {
		return r
	}
	type candidate struct {
		name  string
		stamp int64
		size  int64
	}
	var candidates []candidate
	for _, v := range names {
		if v.IsDir() || !strings.HasSuffix(strings.ToLower(v.Name()), ".customdestinations-ms") {
			continue
		}
		info, e := fs.Lstat(v.Name())
		if e != nil || !model.IndexItemAllowed(info) || !info.Mode().IsRegular() || info.Size() < 12 || info.Size() > 1<<20 {
			continue
		}
		candidates = append(candidates, candidate{v.Name(), info.ModTime().UnixNano(), info.Size()})
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].stamp > candidates[j].stamp })
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 2)
	if failed(hr) {
		r.Status = "Windows shell link reader unavailable"
		return r
	}
	defer pCoUninitialize.Call()
	var total int64
	for i, v := range candidates {
		if i >= 400 || total+v.size > 16<<20 {
			r.Partial = true
			break
		}
		raw, e := model.ReadContentFile(fs, v.name, 1<<20)
		if e != nil {
			continue
		}
		total += int64(len(raw))
		if groups := decodeJumpData(raw, exe); len(groups) > 0 {
			r.Groups = groups
			return r
		}
	}
	if r.Partial {
		r.Status = "No matching app actions within the bounded scan"
	} else {
		r.Status = "This app has no matching custom actions"
	}
	return r
}
func readJumpList(exe, appID string) model.JumpSnapshot {
	r := readCustomJumpList(exe)
	if strings.Contains(r.Status, "Command hosts") {
		return r
	}
	if groups := readJumpDocuments(exe, appID); len(groups) > 0 {
		r.Groups = append(r.Groups, groups...)
		r.Status = ""
	}
	return r
}
func (h *host) requestJumpList(name string) {
	if h.jumpBusy || h.smoke != nil {
		return
	}
	exe := h.jumpExe(name)
	appID := h.jumpAppID(name, exe)
	h.jumpBusy = true
	h.state.JumpLoading = true
	if h.jumpResults == nil {
		h.jumpResults = make(chan jumpResult, 1)
	}
	hwnd, ch := h.hwnd, h.jumpResults
	go func() {
		ch <- jumpResult{App: name, Exe: exe, AppID: appID, Snapshot: readJumpList(exe, appID)}
		pPostMessage.Call(hwnd, 0x8052, 0, 0)
	}()
}
func (h *host) finishJumpList() {
	select {
	case r := <-h.jumpResults:
		h.jumpBusy = false
		if h.state.Panel == "App actions" && h.state.JumpApp == r.App && h.jumpExe(r.App) == r.Exe && h.jumpAppID(r.App, r.Exe) == r.AppID {
			h.state.JumpList = r.Snapshot
			h.state.JumpLoading = false
		} else if h.state.Panel == "App actions" {
			h.requestJumpList(h.state.JumpApp)
		} else {
			h.state.JumpLoading = false
		}
	default:
	}
}
func (h *host) jumpAction(a string) bool {
	if !h.state.IndependentDock() || !strings.HasPrefix(a, "jump:") {
		return false
	}
	s := h.state
	if name, ok := strings.CutPrefix(a, "jump:panel:"); ok {
		s.Panel = "App actions"
		s.Menu = model.ContextMenu{}
		s.Focus = ""
		s.JumpApp = name
		s.JumpScroll = 0
		s.JumpList = model.JumpSnapshot{}
		s.JumpLoading = true
		h.requestJumpList(name)
		return true
	}
	if s.Panel != "App actions" {
		return true
	}
	if a == "jump:refresh" {
		s.JumpList = model.JumpSnapshot{}
		h.requestJumpList(s.JumpApp)
		return true
	}
	if id, ok := strings.CutPrefix(a, "jump:run:"); ok {
		item, valid := s.JumpList.Resolve(id)
		exe := h.jumpExe(s.JumpApp)
		if !valid || !model.SameJumpTarget(item.Target, exe) {
			s.JumpList.Status = "App action changed; refresh and choose again"
			return true
		}
		fs, _, e := openLocalIndexRoot(filepath.Dir(exe))
		if e != nil {
			s.JumpList.Status = "Executable unavailable"
			return true
		}
		info, e := fs.Lstat(filepath.Base(exe))
		fs.Close()
		if e != nil || !model.IndexItemAllowed(info) || !info.Mode().IsRegular() {
			s.JumpList.Status = "Executable unavailable"
			return true
		}
		target, e := windows.UTF16PtrFromString(exe)
		if e != nil {
			return true
		}
		arguments := item.Args
		if item.Document != "" {
			if item.AppID == "" || h.jumpAppID(s.JumpApp, exe) != item.AppID || !validJumpDocument(item.Document) {
				s.JumpList.Status = "Document or app identity changed; refresh and choose again"
				return true
			}
			arguments = syscall.EscapeArg(item.Document)
		}
		args, e := windows.UTF16PtrFromString(arguments)
		if e != nil {
			return true
		}
		verb, _ := windows.UTF16PtrFromString("open")
		rv, _, _ := pShellExecute.Call(h.hwnd, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), uintptr(unsafe.Pointer(args)), 0, 1)
		if rv <= 32 {
			s.JumpList.Status = fmt.Sprintf("Windows refused this action (%d)", rv)
		} else {
			s.Panel = ""
			s.Focus = ""
			s.JumpList = model.JumpSnapshot{}
		}
		return true
	}
	return true
}
