//go:build windows

package native

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Experimental Windows legacy transport: same-session medium owner checking
// does NOT authenticate WM_COPYDATA's sender. The actual click pipe below is
// separately kernel-authenticated to the currently supervised dock process.
const trayHostClass = "Shell_TrayWnd"
const trayHostClickMessage = 0x8098
const trayHostTimer = 191
const trayViewMaxBytes = 4 << 20

type trayHostRef struct {
	Ref        model.SurfaceProcessRef `json:"ref"`
	Generation uint32                  `json:"generation"`
	SHA256     string                  `json:"sha256,omitempty"`
}
type legacyTrayWireItem struct {
	Key           uint64 `json:"key"`
	Name, Tooltip string
	PNG           []byte
	Interactive   bool
}
type legacyTraySnapshot struct {
	HostPID     uint32
	HostStarted uint64
	Sequence    uint64
	Rows        []legacyTrayWireItem
}
type legacyTrayClickRequest struct {
	Snapshot                 bool
	Key                      uint64
	Button                   trayClick
	X, Y                     int
	Left, Top, Right, Bottom int
}
type trayAnchor struct {
	owner                    model.VerifiedTrayOwner
	id                       uint32
	guid                     [16]byte
	left, top, right, bottom int
	until                    time.Time
}

type legacyTrayHost struct {
	session    stagingSession
	hwnd       uintptr
	adapter    legacyTrayAdapter
	clicks     chan legacyTrayClickRequest
	dirty      bool
	lastPrune  time.Time
	anchor     trayAnchor
	viewMu     sync.RWMutex
	view       []byte
	sequence   uint64
	dockRef    trayHostRef
	dockPath   string
	dockHandle windows.Handle
	done       chan struct{}
}

var runningLegacyTrayHost *legacyTrayHost

func trayPipeName(s stagingSession) string {
	return `\\.\pipe\WinGoBloomTray-` + strings.TrimPrefix(s.Stop, overlayEventPrefix)
}
func stageTrayHostFile(s stagingSession) string     { return filepath.Join(s.Dir, "tray-host.json") }
func stageTrayDockFile(s stagingSession) string     { return filepath.Join(s.Dir, "tray-dock.json") }
func stageTraySnapshotFile(s stagingSession) string { return filepath.Join(s.Dir, "tray-view.json") }

func (h *legacyTrayHost) authenticatedDock(pid uint32) bool {
	var ref trayHostRef
	if stageRead(stageTrayDockFile(h.session), &ref) != nil || ref.Ref.Role != "dock" || ref.Ref.PID != pid || ref.Generation == 0 {
		return false
	}
	if h.dockHandle != 0 && h.dockRef == ref && shellSurfaceAlive(h.dockHandle) {
		live := processWindowIdentity(pid)
		return live.Started == ref.Ref.Started && stageSamePath(live.Path, h.dockPath)
	}
	if h.dockHandle != 0 {
		windows.CloseHandle(h.dockHandle)
		h.dockHandle = 0
	}
	exe := h.session.BaseExe
	if ref.Generation > 1 {
		p, e := h.session.candidate(ref.SHA256)
		if e != nil {
			return false
		}
		exe = p
	}
	handle, e := openShellSurfacePath(ref.Ref, h.session.Parent, h.session.Started, exe)
	if e != nil {
		return false
	}
	var token windows.Token
	if e = windows.OpenProcessToken(handle, windows.TOKEN_QUERY, &token); e != nil {
		windows.CloseHandle(handle)
		return false
	}
	ordinary := ordinaryTrayToken(token)
	token.Close()
	if !ordinary {
		windows.CloseHandle(handle)
		return false
	}
	h.dockRef, h.dockPath, h.dockHandle = ref, exe, handle
	return true
}
func (h *legacyTrayHost) publish() {
	snapshot := legacyTraySnapshot{}
	snapshot.HostPID = windows.GetCurrentProcessId()
	snapshot.HostStarted = processWindowIdentity(snapshot.HostPID).Started
	h.sequence++
	snapshot.Sequence = h.sequence
	for _, row := range h.adapter.snapshot() {
		if row.Hidden {
			continue
		}
		wire := legacyTrayWireItem{Key: row.Key, Name: row.Name, Tooltip: row.Tooltip, Interactive: row.Interactive}
		if row.Bitmap != nil {
			var b bytes.Buffer
			if png.Encode(&b, row.Bitmap) == nil && b.Len() <= 16<<10 {
				wire.PNG = b.Bytes()
			}
		}
		snapshot.Rows = append(snapshot.Rows, wire)
	}
	if b, e := json.Marshal(snapshot); e == nil && len(b) <= trayViewMaxBytes {
		h.viewMu.Lock()
		h.view = b
		h.viewMu.Unlock()
		h.dirty = false
	}
}

type legacyCopyData struct {
	Kind uintptr
	Size uint32
	Data uintptr
}

// Read-only Shell_NotifyIconGetRect for the exact recently clicked, drawn
// icon. Never manufacture coordinates for absent/hidden registrations.
func (h *legacyTrayHost) iconRectQuery(b []byte) uintptr {
	a := h.anchor
	if len(b) != 40 || time.Now().After(a.until) || a.owner.Window == 0 {
		return 0
	}
	u := func(i int) uint32 { return binary.LittleEndian.Uint32(b[i : i+4]) }
	var guid [16]byte
	copy(guid[:], b[24:40])
	if guid != ([16]byte{}) {
		if guid != a.guid {
			return 0
		}
	} else if u(16) != a.owner.Window || u(20) != a.id {
		return 0
	}
	live, _, ok := probeWindowsTrayOwner(a.owner.Window)
	if !ok || live != a.owner {
		return 0
	}
	x, y := a.left, a.top
	switch u(4) {
	case 1:
	case 2:
		x, y = a.right-a.left, a.bottom-a.top
	default:
		return 0
	}
	if x < -32768 || x > 32767 || y < -32768 || y > 32767 {
		return 0
	}
	return uintptr(int64(int32(uint32(uint16(x)) | uint32(uint16(y))<<16)))
}
func (h *legacyTrayHost) rememberAnchor(request legacyTrayClickRequest) {
	if request.Right-request.Left < 1 || request.Right-request.Left > 256 || request.Bottom-request.Top < 1 || request.Bottom-request.Top > 256 ||
		request.X < request.Left || request.X >= request.Right || request.Y < request.Top || request.Y >= request.Bottom {
		return
	}
	for _, row := range h.adapter.rows {
		if row.key == request.Key {
			h.anchor = trayAnchor{owner: row.target, id: row.id, guid: row.guid, left: request.Left, top: request.Top, right: request.Right, bottom: request.Bottom, until: time.Now().Add(5 * time.Second)}
			return
		}
	}
}
func legacyTrayHostWndProc(hwnd uintptr, msg uint32, wp, lp uintptr) (ret uintptr) {
	h := runningLegacyTrayHost
	if h == nil {
		r, _, _ := pDef.Call(hwnd, uintptr(msg), wp, lp)
		return r
	}
	defer func() {
		if recover() != nil {
			ret = 0
		}
	}()
	switch msg {
	case 0x004a: // WM_COPYDATA: no other message types, no untrusted pointers retained.
		if lp == 0 {
			return 0
		}
		v := (*legacyCopyData)(unsafe.Pointer(lp))
		if v.Kind == 3 && v.Size == 40 && v.Data != 0 {
			return h.iconRectQuery(append([]byte(nil), unsafe.Slice((*byte)(unsafe.Pointer(v.Data)), 40)...))
		}
		if uint64(v.Kind) != model.TrayCopyDataKind || v.Size != model.TrayWireSize || v.Data == 0 {
			return 0
		}
		wire := append([]byte(nil), unsafe.Slice((*byte)(unsafe.Pointer(v.Data)), model.TrayWireSize)...)
		changed, e := h.adapter.apply(uint64(v.Kind), wp, wire)
		if e != nil {
			return 0
		}
		h.dirty = h.dirty || changed
		return 1
	case trayHostClickMessage:
		for {
			select {
			case request := <-h.clicks:
				dispatch, ok := h.adapter.planClick(request.Key, request.Button, request.X, request.Y)
				if !ok || !dispatch.UnverifiedSender {
					continue
				}
				h.rememberAnchor(request)
				for _, event := range dispatch.Events {
					live, _, ok := probeWindowsTrayOwner(dispatch.Owner.Window)
					if !ok || live != dispatch.Owner {
						break
					}
					pPostMessage.Call(trayWireHandle(dispatch.Owner.Window), uintptr(dispatch.Message), event.WParam, event.LParam)
				}
			default:
				return 0
			}
		}
	case 0x0113:
		if wp == trayHostTimer {
			if time.Since(h.lastPrune) > time.Second {
				h.lastPrune = time.Now()
				h.dirty = h.adapter.prune() > 0 || h.dirty
			}
			if h.dirty {
				h.publish()
			}
			return 0
		}
	case 0x0010: // only the host itself is destroyed; never external processes.
		pDestroyWindow.Call(hwnd)
		return 0
	case 0x0002:
		pKillTimer.Call(hwnd, trayHostTimer)
		pQuit.Call(0)
		return 0
	}
	r, _, _ := pDef.Call(hwnd, uintptr(msg), wp, lp)
	return r
}
func (h *legacyTrayHost) clickPipe() error {
	name, e := windows.UTF16PtrFromString(trayPipeName(h.session))
	if e != nil {
		return e
	}
	owner, e := windows.GetCurrentProcessToken().GetTokenUser()
	if e != nil {
		return e
	}
	sd, e := windows.SecurityDescriptorFromString("D:P(A;;GA;;;SY)(A;;GA;;;" + owner.User.Sid.String() + ")")
	if e != nil {
		return e
	}
	sa := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	pipe, e := windows.CreateNamedPipe(name, windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_FIRST_PIPE_INSTANCE, windows.PIPE_TYPE_MESSAGE|windows.PIPE_READMODE_MESSAGE|windows.PIPE_NOWAIT|windows.PIPE_REJECT_REMOTE_CLIENTS, 1, trayViewMaxBytes, 1024, 100, &sa)
	if e != nil {
		return e
	}
	go func() {
		defer windows.CloseHandle(pipe)
		defer func() {
			if h.dockHandle != 0 {
				windows.CloseHandle(h.dockHandle)
			}
		}()
		for {
			select {
			case <-h.done:
				return
			default:
			}
			e := windows.ConnectNamedPipe(pipe, nil)
			if e != nil && e != windows.ERROR_PIPE_CONNECTED {
				if e == windows.ERROR_NO_DATA {
					_ = windows.DisconnectNamedPipe(pipe)
				}
				if e == windows.ERROR_PIPE_LISTENING || e == windows.ERROR_NO_DATA {
					time.Sleep(50 * time.Millisecond)
					continue
				}
				return
			}
			var pid uint32
			if windows.GetNamedPipeClientProcessId(pipe, &pid) == nil && h.authenticatedDock(pid) {
				var buf [1024]byte
				until := time.Now().Add(250 * time.Millisecond)
				for time.Now().Before(until) {
					var n uint32
					e = windows.ReadFile(pipe, buf[:], &n, nil)
					if e == windows.ERROR_NO_DATA {
						time.Sleep(10 * time.Millisecond)
						continue
					}
					if e == nil && n > 0 {
						var request legacyTrayClickRequest
						dec := json.NewDecoder(bytes.NewReader(buf[:n]))
						dec.DisallowUnknownFields()
						if dec.Decode(&request) == nil && dec.Decode(new(any)) == io.EOF {
							if request.Snapshot && request.Key == 0 && request.Button == 0 {
								h.viewMu.RLock()
								snapshot := h.view
								h.viewMu.RUnlock()
								if len(snapshot) > 0 {
									var written uint32
									_ = windows.WriteFile(pipe, snapshot, &written, nil)
								}
							} else if !request.Snapshot && request.Key != 0 && (request.Button == trayPrimary || request.Button == traySecondary) {
								select {
								case h.clicks <- request:
									pPostMessage.Call(h.hwnd, trayHostClickMessage, 0, 0)
								default:
								}
							}
						}
					}
					break
				}
			}
			_ = windows.DisconnectNamedPipe(pipe)
			time.Sleep(12 * time.Millisecond)
		}
	}()
	return nil
}
func requestLegacyTray(s stagingSession, req legacyTrayClickRequest) ([]byte, error) {
	expected := expectedStageTrayHost()
	if expected == nil {
		return nil, errors.New("Experimental tray host not ready")
	}
	name, e := windows.UTF16PtrFromString(trayPipeName(s))
	if e != nil {
		return nil, e
	}
	b, e := json.Marshal(req)
	if e != nil || len(b) > 1024 {
		return nil, errors.New("invalid tray request")
	}
	until := time.Now().Add(700 * time.Millisecond)
	for time.Now().Before(until) {
		h, e := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
		if e != nil {
			if e == windows.ERROR_PIPE_BUSY {
				time.Sleep(15 * time.Millisecond)
				continue
			}
			return nil, e
		}
		defer windows.CloseHandle(h)
		var pid uint32
		if e = windows.GetNamedPipeServerProcessId(h, &pid); e != nil || pid != expected.PID {
			return nil, errors.New("tray host pipe identity changed")
		}
		live := processWindowIdentity(pid)
		if live.Started != expected.Identity.Started || !stageSamePath(live.Path, expected.Identity.Path) {
			return nil, errors.New("tray host process identity changed")
		}
		mode := uint32(windows.PIPE_READMODE_MESSAGE | windows.PIPE_NOWAIT)
		if e = windows.SetNamedPipeHandleState(h, &mode, nil, nil); e != nil {
			return nil, e
		}
		var n uint32
		e = windows.WriteFile(h, b, &n, nil)
		if e != nil || int(n) != len(b) {
			return nil, errors.New("tray request not delivered")
		}
		if !req.Snapshot {
			return nil, nil
		}
		var out []byte
		var chunk [16384]byte
		for time.Now().Before(until) {
			n = 0
			e = windows.ReadFile(h, chunk[:], &n, nil)
			if len(out)+int(n) > trayViewMaxBytes {
				return nil, errors.New("tray snapshot exceeds budget")
			}
			out = append(out, chunk[:n]...)
			if e == nil && len(out) > 0 {
				return out, nil
			}
			if e == windows.ERROR_MORE_DATA {
				continue
			}
			if e != nil && e != windows.ERROR_NO_DATA {
				return nil, e
			}
			time.Sleep(10 * time.Millisecond)
		}
		return nil, errors.New("tray snapshot timed out")
	}
	return nil, errors.New("tray host busy")
}
func sendLegacyTrayClick(s stagingSession, r legacyTrayClickRequest) error {
	_, e := requestLegacyTray(s, r)
	return e
}

// No shell process is terminated here. The stable supervisor launches this
// ordinary user child before taking over; only its authenticated arm event
// and verified Explorer absence permit creation of Shell_TrayWnd.
func RunLegacyTrayHost(dir, ready, arm, activated string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !ordinaryTrayToken(windows.GetCurrentProcessToken()) {
		return errors.New("tray compatibility host requires normal medium-integrity user")
	}
	s, e := readStagingSession(dir)
	if e != nil || !s.TrayCompat {
		return errors.New("No authorized experimental tray staging session")
	}
	if !validOverlayEvent(ready) || !validOverlayEvent(arm) || !validOverlayEvent(activated) || ready == arm || arm == s.Stop || ready == s.Stop || activated == arm || activated == ready || activated == s.Stop {
		return errors.New("Invalid tray host control events")
	}
	g, e := openOverlayChildGuard(&model.State{OverlayParent: s.Parent, OverlayStarted: s.Started, OverlayStop: s.Stop, OverlayReady: ready})
	if e != nil {
		return e
	}
	armHandle, e := openBrutalEvent(arm, windows.SYNCHRONIZE)
	if e != nil {
		return e
	}
	defer windows.CloseHandle(armHandle)
	activeEvent, e := openBrutalEvent(activated, windows.EVENT_MODIFY_STATE)
	if e != nil {
		return e
	}
	defer windows.CloseHandle(activeEvent)
	// The supervisor publishes the exact child identity before arming.
	until := time.Now().Add(3 * time.Second)
	var ref trayHostRef
	for time.Now().Before(until) {
		if stageRead(stageTrayHostFile(s), &ref) == nil && ref.Ref.Role == "tray" && ref.Ref.PID == windows.GetCurrentProcessId() && ref.Ref.Started == processWindowIdentity(ref.Ref.PID).Started {
			break
		}
		if eventIsSet(g.parent) || eventIsSet(g.stop) {
			return errors.New("tray startup canceled")
		}
		time.Sleep(30 * time.Millisecond)
	}
	if ref.Ref.PID != windows.GetCurrentProcessId() || ref.Ref.Started != processWindowIdentity(ref.Ref.PID).Started {
		return errors.New("tray child identity not registered")
	}
	setStageTraySession(s)
	if e = g.markReady(); e != nil {
		return e
	}
	status, e := windows.WaitForMultipleObjects([]windows.Handle{g.parent, g.stop, armHandle}, false, windows.INFINITE)
	if e != nil || status != windows.WAIT_OBJECT_0+2 {
		return nil
	}
	until = time.Now().Add(8 * time.Second)
	for !stockShellAbsent() && time.Now().Before(until) {
		if eventIsSet(g.parent) || eventIsSet(g.stop) {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !stockShellAbsent() || eventIsSet(g.parent) || eventIsSet(g.stop) {
		return errors.New("Explorer absence not verified for tray host")
	}
	cls, _ := windows.UTF16PtrFromString(trayHostClass)
	instance, _, _ := pModule.Call(0)
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), Proc: syscall.NewCallback(legacyTrayHostWndProc), Instance: instance, Class: cls}
	if atom, _, err := pRegister.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 {
		return fmt.Errorf("tray host class registration: %w", err)
	}
	h := &legacyTrayHost{session: s, adapter: legacyTrayAdapter{probe: probeWindowsTrayOwner, copyIcon: copyWindowsTrayBitmap}, clicks: make(chan legacyTrayClickRequest, 16), done: make(chan struct{}), dirty: true}
	runningLegacyTrayHost = h
	defer func() { runningLegacyTrayHost = nil; close(h.done) }()
	hwnd, _, e := pCreate.Call(0x80|0x08000000, uintptr(unsafe.Pointer(cls)), 0, 0x80000000, 0, 0, 0, 0, 0, 0, instance, 0)
	if hwnd == 0 {
		return fmt.Errorf("tray host window: %w", e)
	}
	h.hwnd = hwnd
	defer pDestroyWindow.Call(hwnd)
	g.arm(hwnd) // independent parent/stop exit deadline
	if e = h.clickPipe(); e != nil {
		return e
	}
	pSetTimer.Call(hwnd, trayHostTimer, 150, 0)
	h.publish()
	// Notify existing ordinary apps of the real tray host activation only
	// after Explorer is gone; does not guarantee they all re-register.
	if !stockShellAbsent() {
		return errors.New("Windows shell changed during tray startup")
	}
	taskbarCreated, _ := windows.UTF16PtrFromString("TaskbarCreated")
	msgID, _, _ := pRegisterWindowMessage.Call(uintptr(unsafe.Pointer(taskbarCreated)))
	if msgID != 0 {
		pPostMessage.Call(0xffff, msgID, 0, 0)
	}
	if e = windows.SetEvent(activeEvent); e != nil {
		return e
	}
	var m msg
	for {
		n, _, err := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(n) == -1 {
			return fmt.Errorf("tray message loop: %w", err)
		}
		if n == 0 {
			break
		}
		pTranslate.Call(uintptr(unsafe.Pointer(&m)))
		pDispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}
