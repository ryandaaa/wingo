//go:build windows && amd64

package native

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
	"golang.org/x/sys/windows"
)

const playerTickTimer = 178

type mediaPlayerHost struct {
	video                 uintptr
	object                *nativeMediaPlayer
	started               time.Time
	volume                float64
	muted                 bool
	fullStyle             uintptr
	fullRect, videoBounds rect
	timerRate             uintptr
}

var playerVideoSubclass uintptr

func init() { playerVideoSubclass = syscall.NewCallback(playerVideoProc) }

func playerVideoProc(hwnd, msg, wp, lp, id, ref uintptr) uintptr {
	h := current
	if h != nil && h.playerHost.video == hwnd {
		switch msg {
		case 0x000f:
			if obj := h.playerHost.object; obj != nil && h.state.Player.Snapshot.VideoKnown {
				var ps paint
				pBegin.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
				pEnd.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
				_ = obj.updateVideo()
				return 0
			}
		case 0x0201:
			// The video child must not steal keyboard control from the player.
			pNoteFocus.Call(h.hwnd)
			return 0
		case 0x0082:
			richRemoveSubclass.Call(hwnd, playerVideoSubclass, id)
		}
	}
	r, _, _ := richDefSubclass.Call(hwnd, msg, wp, lp)
	return r
}

func (h *host) startPlayerHost() {
	ph := &h.playerHost
	ph.volume = .7
	class, _ := windows.UTF16PtrFromString("STATIC")
	video, _, _ := pCreate.Call(0, uintptr(unsafe.Pointer(class)), 0, 0x40000000|4, 0, 0, 1, 1, h.hwnd, 321, 0, 0)
	if video == 0 {
		h.state.Player.Error = "Could not create native video surface"
		h.state.Player.Loading = false
		return
	}
	ph.video = video
	if ok, _, _ := richSetSubclass.Call(video, playerVideoSubclass, 1, 0); ok == 0 {
		h.closePlayerHost()
		h.state.Player.Error = "Could not initialize native video surface"
		h.state.Player.Loading = false
		return
	}
	if h.state.Player.Current() != "" {
		h.openPlayerIndex(h.state.Player.Index)
	}
}

func (h *host) setPlayerTimer(rate uintptr) {
	if h.playerHost.timerRate == rate {
		return
	}
	pKillTimer.Call(h.hwnd, playerTickTimer)
	h.playerHost.timerRate = 0
	if rate != 0 {
		if r, _, _ := pSetTimer.Call(h.hwnd, playerTickTimer, rate, 0); r != 0 {
			h.playerHost.timerRate = rate
		}
	}
}
func (h *host) hidePlayerVideo() {
	ph := &h.playerHost
	if ph.video != 0 {
		pShow.Call(ph.video, 0)
	}
	ph.videoBounds = rect{}
}
func (h *host) releaseMediaObject() {
	ph := &h.playerHost
	h.setPlayerTimer(0)
	if ph.object != nil {
		o := ph.object
		ph.object = nil
		o.close()
	}
	h.hidePlayerVideo()
}
func (h *host) closePlayerHost() {
	h.releaseMediaObject()
	ph := &h.playerHost
	if ph.video != 0 {
		video := ph.video
		richRemoveSubclass.Call(video, playerVideoSubclass, 1)
		ph.video = 0
		pDestroyWindow.Call(video)
	}
}
func (h *host) playerFailure(msg string) {
	p := &h.state.Player
	h.releaseMediaObject()
	p.Loading = false
	p.Error = msg
	p.QueueOpen = false
	p.Snapshot = model.PlayerSnapshot{}
	p.CancelEndLatch()
	h.redraw(h.hwnd)
}
func (h *host) openPlayerIndex(i int) {
	p, ph := &h.state.Player, &h.playerHost
	if i < 0 || i >= len(p.Queue) {
		return
	}
	h.releaseMediaObject()
	if !p.Select(i) {
		return
	}
	if h.slider.Active && strings.HasPrefix(h.slider.Prefix, "player:") {
		h.cancelSlider()
	}
	if ph.video == 0 {
		h.playerFailure("Native video surface unavailable")
		return
	}
	o, err := openNativeMediaPlayer(p.Current(), ph.video, true)
	if err != nil {
		h.playerFailure(err.Error())
		return
	}
	ph.object = o
	ph.started = time.Now()
	// Apply per-player, never system-wide volume or mute.
	_ = o.volume(ph.volume)
	_ = o.mute(ph.muted)
	h.setPlayerTimer(250)
	if ph.timerRate == 0 {
		h.playerFailure("Could not start media state timer")
		return
	}
	h.playerTick()
	h.redraw(h.hwnd)
}
func (h *host) playerTick() {
	ph, p := &h.playerHost, &h.state.Player
	if ph.object == nil {
		return
	}
	snap := ph.object.snapshot()
	if p.Loading {
		ready := snap.Known && snap.State != model.PlayerShutdown && (snap.State == model.PlayerPlaying || snap.PositionKnown || snap.DurationKnown || snap.VideoKnown)
		if !ready {
			if time.Since(ph.started) > 10*time.Second {
				h.playerFailure("Windows could not decode this media or open its device")
			}
			return
		}
	}
	if snap.Known && snap.State == model.PlayerShutdown {
		h.playerFailure("Windows media playback ended unexpectedly")
		return
	}
	if p.Loading {
		_ = ph.object.volume(ph.volume)
		_ = ph.object.mute(ph.muted)
		snap = ph.object.snapshot()
	}
	changed := p.Snapshot != snap || p.Loading
	next := p.Observe(snap)
	if next >= 0 {
		h.openPlayerIndex(next)
		return
	}
	rate := uintptr(700)
	if p.Loading || snap.State == model.PlayerPlaying {
		rate = 250
	}
	h.setPlayerTimer(rate)
	if changed {
		h.redraw(h.hwnd)
	}
}
func (h *host) playerAction(a string) bool {
	if h.state.Window != "Player" || h.smoke != nil {
		return false
	}
	p, ph := &h.state.Player, &h.playerHost
	var err error
	switch a {
	case "player:open":
		paths, e := chooseFiles(h.hwnd, "Audio and video\x00*.wav;*.mp3;*.m4a;*.aac;*.flac;*.wma;*.ogg;*.mp4;*.m4v;*.mov;*.avi;*.wmv;*.mkv;*.webm", "Open local media", "", true)
		if e != nil {
			p.Notice = e.Error()
			break
		}
		if len(paths) == 0 {
			return true
		}
		if len(paths) > model.PlayerMaxTracks {
			p.Notice = "Choose at most 256 files"
			break
		}
		for i, path := range paths {
			paths[i] = filepath.Clean(path)
			if e := validateLocalPlayerPath(paths[i]); e != nil {
				p.Notice = e.Error()
				h.redraw(h.hwnd)
				return true
			}
		}
		if p.SetQueue(paths) {
			h.openPlayerIndex(0)
		}
	case "player:queue":
		p.QueueOpen = !p.QueueOpen
	case "player:theme":
		h.state.Dark = !h.state.Dark
		h.savePreferences("theme")
		h.applyCaption()
	case "player:fullscreen":
		h.togglePlayerFullscreen()
	case "player:repeat":
		p.Repeat = (p.Repeat + 1) % 3
	case "player:previous", "player:next":
		i := p.Index + 1
		if a == "player:previous" {
			i = p.Index - 1
		}
		if p.Repeat == model.PlayerRepeatList && len(p.Queue) > 0 {
			i = (i + len(p.Queue)) % len(p.Queue)
		}
		if i >= 0 && i < len(p.Queue) {
			h.openPlayerIndex(i)
		}
	case "player:toggle":
		if p.Current() == "" {
			return h.playerAction("player:open")
		}
		if p.Error != "" {
			h.openPlayerIndex(p.Index)
			return true
		}
		if ph.object == nil || p.Loading || !p.Snapshot.Known {
			return true
		}
		p.CancelEndLatch()
		if p.Snapshot.State == model.PlayerPlaying {
			err = ph.object.pause()
		} else {
			err = ph.object.play()
		}
	case "player:mute":
		if ph.object != nil && !p.Loading && p.Snapshot.MutedKnown {
			target := !p.Snapshot.Muted
			err = ph.object.mute(target)
			if err == nil {
				ph.muted = target
			}
		}
	default:
		if val, ok := strings.CutPrefix(a, "player:select:"); ok {
			if i, e := strconv.Atoi(val); e == nil && i >= 0 && i < len(p.Queue) {
				h.openPlayerIndex(i)
			}
		} else if val, ok := strings.CutPrefix(a, "player:seek:"); ok {
			if n, e := strconv.Atoi(val); e == nil && ph.object != nil && !p.Loading {
				if pos, ok := p.SeekPosition(float64(n) / 100); ok {
					p.CancelEndLatch()
					err = ph.object.seek(pos)
				}
			}
		} else if val, ok := strings.CutPrefix(a, "player:volume:"); ok {
			if n, e := strconv.Atoi(val); e == nil && n >= 0 && n <= 100 && ph.object != nil && !p.Loading {
				v := float64(n) / 100
				err = ph.object.volume(v)
				if err == nil {
					ph.volume = v
				}
			}
		} else {
			return false
		}
	}
	if err != nil {
		p.Notice = err.Error()
	} else if a != "player:open" {
		p.Notice = ""
	}
	h.playerTick()
	h.redraw(h.hwnd)
	return true
}
func (h *host) playerKey(wp uintptr, ctrl bool) bool {
	if ctrl && wp == 'O' {
		return h.playerAction("player:open")
	}
	if ctrl {
		return false
	}
	p := &h.state.Player
	switch wp {
	case 0x20:
		return h.playerAction("player:toggle")
	case 0x7a:
		return h.playerAction("player:fullscreen")
	case 0x1b:
		if p.Fullscreen {
			return h.playerAction("player:fullscreen")
		}
	case 0x25, 0x27:
		if p.Snapshot.DurationKnown && p.Snapshot.PositionKnown && p.Snapshot.Duration > 0 && h.playerHost.object != nil && !p.Loading {
			step := 5 * model.PlayerSecond
			if wp == 0x25 {
				step = -step
			}
			pos := max(0, min(p.Snapshot.Duration, p.Snapshot.Position+step))
			p.CancelEndLatch()
			if e := h.playerHost.object.seek(pos); e != nil {
				p.Notice = e.Error()
			}
			h.playerTick()
		}
		return true
	case 0x26, 0x28:
		if p.Snapshot.VolumeKnown {
			step := 5
			if wp == 0x28 {
				step = -step
			}
			return h.playerAction(fmt.Sprintf("player:volume:%d", max(0, min(100, int(math.Round(p.Snapshot.Volume*100))+step))))
		}
		return true
	}
	return false
}
func (h *host) togglePlayerFullscreen() {
	p, ph := &h.state.Player, &h.playerHost
	if !h.state.IndependentWindow() {
		return
	}
	if p.Fullscreen {
		pSetPhotoWindowLong.Call(h.hwnd, ^uintptr(15), ph.fullStyle)
		r := ph.fullRect
		pSetWindowPos.Call(h.hwnd, 0, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x0034)
		p.Fullscreen = false
		return
	}
	info, e := monitorArea(h.hwnd)
	if e != nil {
		return
	}
	var prior rect
	if ok, _, _ := pWindowRect.Call(h.hwnd, uintptr(unsafe.Pointer(&prior))); ok == 0 {
		return
	}
	style, _, _ := pGetWindowLong.Call(h.hwnd, ^uintptr(15))
	ph.fullStyle, ph.fullRect = style, prior
	pSetPhotoWindowLong.Call(h.hwnd, ^uintptr(15), style&^uintptr(0x00CF0000))
	r := info.Monitor
	p.Fullscreen = true
	pSetWindowPos.Call(h.hwnd, 0, uintptr(r.L), uintptr(r.T), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x0034)
}
func (h *host) layoutMediaPlayer(w, ht int, dpi uintptr) {
	ph, p := &h.playerHost, &h.state.Player
	if ph.video == 0 {
		return
	}
	scale := float64(dpi) / 96
	l := ui.PlayerLayout(float64(w)/scale, float64(ht)/scale, p.QueueOpen, p.Notice != "")
	if ph.object == nil || !p.Snapshot.VideoKnown || p.Loading || p.Error != "" || l.Video.W <= 1 || l.Video.H <= 1 {
		if ph.videoBounds != (rect{}) {
			h.hidePlayerVideo()
		}
		return
	}
	// Inset to preserve the native-rendered rounded panel silhouette.
	q := l.Video
	px := func(v float64) int32 { return int32(math.Round(v * scale)) }
	bounds := rect{L: px(q.X + 8), T: px(q.Y + 8), R: px(q.Right() - 8), B: px(q.Bottom() - 8)}
	if bounds.R <= bounds.L || bounds.B <= bounds.T {
		h.hidePlayerVideo()
		return
	}
	if bounds == ph.videoBounds {
		return
	}
	ph.videoBounds = bounds
	pSetWindowPos.Call(ph.video, 0, uintptr(bounds.L), uintptr(bounds.T), uintptr(bounds.R-bounds.L), uintptr(bounds.B-bounds.T), 0x0054)
	_ = ph.object.updateVideo()
}
