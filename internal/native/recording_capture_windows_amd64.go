//go:build windows && amd64

package native

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

var (
	pRecStretch     = gdi32.NewProc("StretchBlt")
	pRecStretchMode = gdi32.NewProc("SetStretchBltMode")
	pRecCursorInfo  = user32.NewProc("GetCursorInfo")
	pRecIconInfo    = user32.NewProc("GetIconInfo")
	pRecMetrics     = user32.NewProc("GetSystemMetrics")
)

type recordCursorInfo struct {
	Size, Flags uint32
	Cursor      uintptr
	Position    point
}
type recordIconInfo struct {
	IsIcon      int32
	HotX, HotY  uint32
	_           uint32
	Mask, Color uintptr
}

type recordScreen struct {
	area                        rect
	w, h                        int
	screen, dc, bmp, prev, bits uintptr
	cursor                      uintptr
	hotX, hotY                  int32
}

func openRecordScreen(area rect, w, h int) (*recordScreen, error) {
	s := &recordScreen{area: area, w: w, h: h}
	fail := func(e error) (*recordScreen, error) { s.close(); return nil, e }
	s.screen, _, _ = pGetDC.Call(0)
	if s.screen == 0 {
		return fail(errors.New("Desktop capture unavailable"))
	}
	s.dc, _, _ = pCreateDC.Call(s.screen)
	if s.dc == 0 {
		return fail(errors.New("Recording graphics context unavailable"))
	}
	info := bitmapHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, Bits: 32}
	s.bmp, _, _ = pCreateDIB.Call(s.dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&s.bits)), 0, 0)
	if s.bmp == 0 || s.bits == 0 {
		return fail(errors.New("Recording bitmap unavailable"))
	}
	s.prev, _, _ = pSelectObject.Call(s.dc, s.bmp)
	if s.prev == 0 || s.prev == ^uintptr(0) {
		s.prev = 0
		return fail(errors.New("Recording bitmap selection failed"))
	}
	if pRecStretchMode.Find() == nil {
		pRecStretchMode.Call(s.dc, 4)
	} // HALFTONE when scaled.
	return s, nil
}
func (s *recordScreen) close() {
	if s.prev != 0 && s.dc != 0 {
		pSelectObject.Call(s.dc, s.prev)
	}
	if s.bmp != 0 {
		pDeleteObject.Call(s.bmp)
	}
	if s.dc != 0 {
		pDeleteDC.Call(s.dc)
	}
	if s.screen != 0 {
		pReleaseDC.Call(0, s.screen)
	}
	s.bits = 0
}
func (s *recordScreen) drawCursor() {
	if pRecCursorInfo.Find() != nil || pRecIconInfo.Find() != nil {
		return
	}
	c := recordCursorInfo{Size: uint32(unsafe.Sizeof(recordCursorInfo{}))}
	if ok, _, _ := pRecCursorInfo.Call(uintptr(unsafe.Pointer(&c))); ok == 0 || c.Flags&1 == 0 || c.Cursor == 0 {
		return
	}
	if c.Position.X < s.area.L || c.Position.X >= s.area.R || c.Position.Y < s.area.T || c.Position.Y >= s.area.B {
		return
	}
	if s.cursor != c.Cursor {
		var i recordIconInfo
		if ok, _, _ := pRecIconInfo.Call(c.Cursor, uintptr(unsafe.Pointer(&i))); ok == 0 {
			return
		}
		if i.Mask != 0 {
			pDeleteObject.Call(i.Mask)
		}
		if i.Color != 0 {
			pDeleteObject.Call(i.Color)
		}
		s.cursor = c.Cursor
		s.hotX = int32(i.HotX)
		s.hotY = int32(i.HotY)
	}
	sx, sy := float64(s.w)/float64(s.area.R-s.area.L), float64(s.h)/float64(s.area.B-s.area.T)
	x := int64(float64(c.Position.X-s.area.L-s.hotX) * sx)
	y := int64(float64(c.Position.Y-s.area.T-s.hotY) * sy)
	cw, _, _ := pRecMetrics.Call(13)
	ch, _, _ := pRecMetrics.Call(14)
	w, h := max(1, int(float64(cw)*sx)), max(1, int(float64(ch)*sy))
	pDrawIcon.Call(s.dc, uintptr(x), uintptr(y), c.Cursor, uintptr(w), uintptr(h), 0, 0, 3)
}
func (s *recordScreen) frame() ([]byte, error) {
	sw, sh := int(s.area.R-s.area.L), int(s.area.B-s.area.T)
	var ok uintptr
	if sw == s.w && sh == s.h {
		ok, _, _ = pBitBlt.Call(s.dc, 0, 0, uintptr(s.w), uintptr(s.h), s.screen, uintptr(int64(s.area.L)), uintptr(int64(s.area.T)), 0x40CC0020)
	} else {
		ok, _, _ = pRecStretch.Call(s.dc, 0, 0, uintptr(s.w), uintptr(s.h), s.screen, uintptr(int64(s.area.L)), uintptr(int64(s.area.T)), uintptr(sw), uintptr(sh), 0x40CC0020)
	}
	if ok == 0 {
		return nil, errors.New("Windows stopped providing desktop pixels")
	}
	s.drawCursor()
	return unsafe.Slice((*byte)(unsafe.Pointer(s.bits)), s.w*s.h*4), nil
}

type screenRecordPlan struct {
	Area, Monitor, Work     rect
	MonitorHandle           uintptr
	Window                  *model.CaptureWindow
	Width, Height           int
	Destination             string
	SystemSound, Microphone bool
}
type recordControl struct {
	stop, paused, started atomic.Bool
	frames, elapsed       atomic.Int64
	done                  chan model.RecordingOutcome
	stopEvent             windows.Handle
}

func (c *recordControl) shouldStop() bool {
	if c.stop.Load() {
		return true
	}
	if c.stopEvent != 0 {
		if status, e := windows.WaitForSingleObject(c.stopEvent, 0); e == nil && status == windows.WAIT_OBJECT_0 {
			c.stop.Store(true)
			return true
		}
	}
	return false
}
func (p screenRecordPlan) validTarget() bool {
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if ok, _, _ := pMonitorInfo.Call(p.MonitorHandle, uintptr(unsafe.Pointer(&info))); ok == 0 || info.Monitor != p.Monitor {
		return false
	}
	if p.Window == nil {
		return true
	}
	target := p.Window
	h := uintptr(target.ID)
	v, _, _ := pVisible.Call(h)
	if v == 0 || windowTitle(h) != target.Title || target.Creation == 0 {
		return false
	}
	var pid uint32
	pWindowPID.Call(h, uintptr(unsafe.Pointer(&pid)))
	if pid != target.ProcessID || processWindowIdentity(pid).Started != target.Creation {
		return false
	}
	var r rect
	if ok, _, _ := pWindowRect.Call(h, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return false
	}
	q := image.Rect(int(r.L-p.Monitor.L), int(r.T-p.Monitor.T), int(r.R-p.Monitor.L), int(r.B-p.Monitor.T)).Intersect(image.Rect(0, 0, int(p.Monitor.R-p.Monitor.L), int(p.Monitor.B-p.Monitor.T)))
	return q == target.Rect
}
func removeRecordingTemp(dir string, identity os.FileInfo) {
	if st, e := os.Lstat(dir); e == nil && identity != nil && os.SameFile(st, identity) {
		_ = os.RemoveAll(dir)
	}
}
func finishRecordingPath(temp, dest string) error {
	f, e := os.Open(temp)
	if e != nil {
		return e
	}
	st, e := f.Stat()
	if e == nil {
		e = model.ValidateRecordingMP4(f, st.Size())
	}
	_ = f.Close()
	if e != nil {
		return e
	}
	from, e := windows.UTF16PtrFromString(temp)
	if e != nil {
		return e
	}
	to, e := windows.UTF16PtrFromString(dest)
	if e != nil {
		return e
	}
	// Same-volume rename WITHOUT MOVEFILE_REPLACE_EXISTING. A later conflicting
	// file remains untouched; preserve the already-finalized MP4 for recovery.
	return windows.MoveFileEx(from, to, 0)
}

// Reserve space for the final MP4 index and encoder buffers. Query the
// selected output volume; permission or disk errors are handled explicitly.
func recordingSpaceAvailable(dir string) error {
	p, e := windows.UTF16PtrFromString(dir)
	if e != nil {
		return e
	}
	var free, capacity, total uint64
	if e = windows.GetDiskFreeSpaceEx(p, &free, &capacity, &total); e != nil {
		return e
	}
	if free < 64<<20 {
		return errors.New("Less than 64 MiB is available on the recording drive")
	}
	return nil
}

func runScreenRecording(p screenRecordPlan, ctrl *recordControl, notify func()) (result model.RecordingOutcome) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := pCoInitialize.Call(0, 0)
	if failed(hr) {
		result.Error = "Windows recording COM initialization failed"
		return
	}
	defer pCoUninitialize.Call()
	// All microphone and loopback initialization follows explicit Record.
	dir, e := os.MkdirTemp(filepath.Dir(p.Destination), ".wingo-recording-")
	if e != nil {
		result.Error = e.Error()
		return
	}
	identity, _ := os.Lstat(dir)
	temp := filepath.Join(dir, "Recording.mp4")
	preserve := false
	defer func() {
		if !preserve {
			removeRecordingTemp(dir, identity)
		}
	}()
	fail := func(e error) model.RecordingOutcome { result.Error = e.Error(); return result }
	if e = recordingSpaceAvailable(dir); e != nil {
		return fail(e)
	}
	if !p.validTarget() {
		return fail(errors.New("Selected capture target changed"))
	}
	screen, e := openRecordScreen(p.Area, p.Width, p.Height)
	if e != nil {
		return fail(e)
	}
	defer screen.close()
	var tracks []*recordAudioTrack
	defer func() {
		for _, track := range tracks {
			track.close()
		}
	}()
	for _, wanted := range []struct{ enabled, mic bool }{{p.SystemSound, false}, {p.Microphone, true}} {
		if !wanted.enabled {
			continue
		}
		track, e := openRecordAudio(wanted.mic)
		if e != nil {
			return fail(e)
		}
		tracks = append(tracks, track)
	}
	writer, e := newMP4Writer(temp, p.Width, p.Height, len(tracks) > 0)
	if e != nil {
		return fail(e)
	}
	defer writer.close()
	if ctrl.shouldStop() {
		return fail(errors.New("Recording canceled before it started"))
	}
	// The overlay/save dialog is gone and the visible HUD is already shown.
	time.Sleep(250 * time.Millisecond)
	if !p.validTarget() || ctrl.shouldStop() {
		return fail(errors.New("Recording canceled or target changed"))
	}
	for _, track := range tracks {
		if e = track.start(); e != nil {
			return fail(e)
		}
	}
	ctrl.started.Store(true)
	if notify != nil {
		notify()
	}
	start := time.Now()
	var clock model.RecordingClock
	var frames int
	var lastAt int64 = -1
	const nominal = int64(10_000_000 / model.RecordFPS)
	var audioWritten int64
	wasPaused := false
	lastNotify, lastSizeCheck := time.Time{}, time.Now()
	ticker := time.NewTicker(time.Second / model.RecordFPS)
	defer ticker.Stop()
	flushAudio := func(until int64, read bool) error {
		if len(tracks) == 0 {
			return nil
		}
		desired := until * model.RecordAudioHz / 10_000_000
		if read {
			for _, track := range tracks {
				if e := track.read(); e != nil {
					return e
				}
			}
		}
		for desired > audioWritten {
			n := int(min(int64(model.RecordAudioHz), desired-audioWritten))
			var chunks [][]byte
			for _, track := range tracks {
				chunks = append(chunks, track.consume(n))
			}
			mix := model.MixRecordingPCM(chunks, n)
			if e := writer.pcm(mix, audioWritten); e != nil {
				return e
			}
			audioWritten += int64(n)
		}
		return nil
	}
	var why error
	for {
		<-ticker.C
		if ctrl.shouldStop() {
			break
		}
		now := time.Since(start)
		if ctrl.paused.Load() {
			if !wasPaused {
				for _, t := range tracks {
					if e = t.pause(); e != nil {
						why = e
						break
					}
				}
			}
			if why != nil {
				break
			}
			wasPaused = true
			clock.Advance(now, true)
			continue
		}
		if wasPaused {
			for _, t := range tracks {
				if e = t.start(); e != nil {
					why = e
					break
				}
			}
			if why != nil {
				break
			}
			wasPaused = false
			clock.Advance(now, true)
		}
		if !p.validTarget() {
			why = errors.New("Selected monitor or window changed; recording stopped")
			break
		}
		if now-clock.Last >= 3*time.Second {
			// Sleep or a long encoder stall is omitted; discard stale audio.
			for _, t := range tracks {
				if e = t.pause(); e != nil {
					why = e
					break
				}
				if e = t.start(); e != nil {
					why = e
					break
				}
			}
			if why != nil {
				break
			}
		}
		if lastAt < 0 {
			clock.Last = now
			clock.Active = 0
		}
		at := clock.Advance(now, false)
		if lastAt >= 0 {
			at = max(at, lastAt+nominal)
		} else {
			at = 0
		}
		pixels, e := screen.frame()
		if e != nil {
			why = e
			break
		}
		if e = writer.frame(pixels, at, nominal); e != nil {
			why = e
			break
		}
		lastAt = at
		frames++
		// Leave a small observed audio lag, and fill absent frames with silence.
		if e = flushAudio(max(int64(0), at-600_000), true); e != nil {
			why = e
			break
		}
		ctrl.frames.Store(int64(frames))
		ctrl.elapsed.Store((at + nominal) / 10000)
		if notify != nil && time.Since(lastNotify) >= 200*time.Millisecond {
			notify()
			lastNotify = time.Now()
		}
		if clock.Active >= model.MaxRecordTime {
			why = errors.New("Recording reached the one-hour limit")
			break
		}
		if time.Since(lastSizeCheck) > 2*time.Second {
			if st, e := os.Stat(temp); e == nil && st.Size() >= model.MaxRecordBytes-(16<<20) {
				why = errors.New("Recording approached the 2 GiB limit")
				break
			}
			if e = recordingSpaceAvailable(dir); e != nil {
				why = e
				break
			}
			lastSizeCheck = time.Now()
		}
	}
	// Stop all recording inputs before finalizing/exporting.
	for _, track := range tracks {
		if track.running {
			_ = track.read()
			com(track.client, 11)
			track.running = false
		}
	}
	result.Frames = frames
	if frames == 0 {
		return fail(errors.New("No recording frames were captured"))
	}
	result.ElapsedMS = (lastAt + nominal) / 10000
	if e = flushAudio(lastAt+nominal, false); e != nil && why == nil {
		why = e
	}
	if e = writer.finish(); e != nil {
		result.Error = e.Error()
		result.Recovery = temp
		preserve = true
		return
	}
	if e = finishRecordingPath(temp, p.Destination); e != nil {
		result.Error = "Recording retained but could not be moved to the selected destination: " + e.Error()
		result.Recovery = temp
		preserve = true
		return
	}
	result.Path = p.Destination
	if why != nil {
		result.Error = why.Error()
	}
	return
}
