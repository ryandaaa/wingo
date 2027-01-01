//go:build windows && amd64

package native

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"image"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
)

// Session-local objects permit the opt-in dock shortcut to STOP an existing
// recording. They can never start a recorder or access its media contents.
const recordMutexName = "Local\\WinGoBloomRecording"
const recordStopName = "Local\\WinGoBloomRecordingStop"

func (h *host) acquireRecordingGuard() error {
	m, _ := windows.UTF16PtrFromString(recordMutexName)
	handle, e := windows.CreateMutex(nil, false, m)
	if e != nil {
		if handle != 0 {
			windows.CloseHandle(handle)
		}
		return errors.New("A recording is already active or the recorder lock is unavailable")
	}
	h.recordMutex = handle
	name, _ := windows.UTF16PtrFromString(recordStopName)
	ev, e := windows.CreateEvent(nil, 1, 0, name)
	if e != nil {
		if ev != 0 {
			windows.CloseHandle(ev)
		}
		h.releaseRecordingGuard()
		return errors.New("Recording stop event unavailable")
	}
	h.recordStopEvent = ev
	return nil
}
func (h *host) releaseRecordingGuard() {
	if h.recordStopEvent != 0 {
		windows.CloseHandle(h.recordStopEvent)
		h.recordStopEvent = 0
	}
	if h.recordMutex != 0 {
		windows.CloseHandle(h.recordMutex)
		h.recordMutex = 0
	}
}
func stopExistingRecording() bool {
	name, _ := windows.UTF16PtrFromString(recordStopName)
	ev, e := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, name)
	if e != nil {
		return false
	}
	defer windows.CloseHandle(ev)
	return windows.SetEvent(ev) == nil
}

var pRecordAffinity = user32.NewProc("SetWindowDisplayAffinity")

// Explicit file choice, before recording or opening any microphone. The
// selected monitor/region remains visible as a still image until confirmation.
func (h *host) chooseRecordingDestination() bool {
	v := &h.state.Capture
	if !h.state.IndependentWindow() {
		h.launchSurface("record-capture", "")
		return false
	}
	if v.Image == nil || !v.Overlay {
		return false
	}
	selection := v.Selection
	if v.Mode == "Screen" {
		selection = v.Image.Bounds()
	}
	w, height, ok := model.RecordingSize(selection.Dx(), selection.Dy())
	if !ok {
		v.Error = "Choose a recording region at least 160 × 160 pixels"
		return false
	}
	if v.Mode == "Window" && !h.validateCaptureWindow() {
		v.Error = "Selected window changed; select it again"
		return false
	}
	// The save picker should not be behind the topmost full-screen selection.
	h.leaveCaptureOverlay()
	defaultName := "Recording " + time.Now().Format("2006-01-02 15-04-05") + ".mp4"
	if home, e := os.UserHomeDir(); e == nil {
		dir := filepath.Join(home, "Videos")
		if st, e := os.Stat(dir); e == nil && st.IsDir() {
			defaultName = filepath.Join(dir, defaultName)
		}
	}
	target, e := chooseFile(h.hwnd, "MP4 video\x00*.mp4", "Choose a new screen recording file", "mp4", defaultName, true)
	h.enterCaptureOverlay()
	if e != nil {
		v.Error = e.Error()
		return false
	}
	if target == "" {
		return false
	}
	if !strings.EqualFold(filepath.Ext(target), ".mp4") || !filepath.IsAbs(target) {
		v.Error = "Choose a local MP4 destination"
		return false
	}
	parent := filepath.Dir(target)
	st, e := localDroppedPath(parent)
	if e != nil || !st.IsDir() {
		v.Error = "Choose an ordinary local destination folder"
		return false
	}
	if _, e = os.Lstat(target); !os.IsNotExist(e) {
		v.Error = "Choose a new file; recordings never replace existing files"
		return false
	}
	h.recordDestination = target
	v.Recording.Width = w
	v.Recording.Height = height
	v.Error = ""
	return true
}

func (h *host) startScreenRecording() {
	v := &h.state.Capture
	rec := &v.Recording
	if rec.Active || h.recordDestination == "" || v.Image == nil {
		return
	}
	target := h.recordDestination
	h.recordDestination = ""
	h.captureConfirm = false
	v.Busy = false
	selection := v.Selection
	if v.Mode == "Screen" {
		selection = v.Image.Bounds()
	}
	selection = selection.Intersect(v.Image.Bounds())
	w, height, ok := model.RecordingSize(selection.Dx(), selection.Dy())
	if !ok {
		v.Error = "Choose a valid recording region"
		h.captureConfirm = false
		v.Busy = false
		return
	}
	var chosen *monitorChoice
	for _, m := range listMonitors() {
		if m.Device == h.captureChoice && m.Info.Monitor == h.captureArea {
			c := m
			chosen = &c
			break
		}
	}
	if chosen == nil {
		v.Error = "Selected monitor changed before recording"
		h.captureConfirm = false
		v.Busy = false
		return
	}
	a := h.captureArea
	plan := screenRecordPlan{Area: rect{a.L + int32(selection.Min.X), a.T + int32(selection.Min.Y), a.L + int32(selection.Max.X), a.T + int32(selection.Max.Y)}, Monitor: a, Work: chosen.Info.Work, MonitorHandle: chosen.Handle, Width: w, Height: height, Destination: target, SystemSound: rec.SystemSound, Microphone: rec.Microphone}
	if v.Mode == "Window" {
		if v.SelectedWindow < 0 || v.SelectedWindow >= len(v.Windows) {
			v.Error = "Choose a visible window"
			return
		}
		t := v.Windows[v.SelectedWindow]
		plan.Window = &t
		if !plan.validTarget() {
			v.Error = "Window identity no longer matches; choose it again"
			return
		}
	}
	h.captureConfirm = false
	v.Busy = false
	v.Confirmed = false
	if e := h.acquireRecordingGuard(); e != nil {
		v.Error = e.Error()
		return
	}
	h.leaveCaptureOverlay()
	v.Image = nil
	v.Selection = image.Rectangle{}
	v.Windows = nil
	rec.ResetResult()
	rec.Active = true
	rec.Starting = true
	rec.Width = w
	rec.Height = height
	rec.Path = target
	rec.Paused = false
	rec.Stopping = false
	if e := h.enterRecordHUD(plan); e != nil {
		rec.Done = true
		rec.Active = false
		rec.Starting = false
		rec.Error = e.Error()
		h.releaseRecordingGuard()
		return
	}
	ctrl := &recordControl{done: make(chan model.RecordingOutcome, 1), stopEvent: h.recordStopEvent}
	h.recordCtl = ctrl
	hwnd := h.hwnd
	go func() {
		out := runScreenRecording(plan, ctrl, func() { pPostMessage.Call(hwnd, 0x805b, 0, 0) })
		ctrl.done <- out
		pPostMessage.Call(hwnd, 0x805c, 0, 0)
	}()
}
func (h *host) enterRecordHUD(plan screenRecordPlan) error {
	var old rect
	if ok, _, _ := pWindowRect.Call(h.hwnd, uintptr(unsafe.Pointer(&old))); ok == 0 {
		return errors.New("Recording controls could not be positioned")
	}
	style, _, _ := pGetWindowLong.Call(h.hwnd, ^uintptr(15))
	h.recordNormalRect = old
	h.recordNormalStyle = style
	dpi := uintptr(96)
	if pDPI.Find() == nil {
		if d, _, _ := pDPI.Call(h.hwnd); d > 0 {
			dpi = d
		}
	}
	w, ht := int(390*dpi/96), int(100*dpi/96)
	work := image.Rect(int(plan.Work.L), int(plan.Work.T), int(plan.Work.R), int(plan.Work.B))
	w = min(w, max(240, work.Dx()-24))
	ht = min(ht, max(85, work.Dy()-24))
	sel := image.Rect(int(plan.Area.L), int(plan.Area.T), int(plan.Area.R), int(plan.Area.B))
	pos := model.RecordingHUDPosition(sel, work, w, ht, int(12*dpi/96))
	pSetPhotoWindowLong.Call(h.hwnd, ^uintptr(15), style&^uintptr(0x00CF0000))
	ok, _, _ := pSetWindowPos.Call(h.hwnd, ^uintptr(0), uintptr(int64(pos.X)), uintptr(int64(pos.Y)), uintptr(w), uintptr(ht), 0x0030)
	if ok == 0 {
		h.leaveRecordHUD()
		return errors.New("Recording controls unavailable")
	}
	h.recordHUD = true
	h.roundOwnPopup(22)
	pShow.Call(h.hwnd, 5)
	if vis, _, _ := pVisible.Call(h.hwnd); vis == 0 {
		h.leaveRecordHUD()
		return errors.New("Recording controls are not visible")
	}
	h.state.Capture.Recording.HUDExcluded = false
	if pRecordAffinity.Find() == nil {
		if ok, _, _ := pRecordAffinity.Call(h.hwnd, 0x11); ok != 0 {
			h.state.Capture.Recording.HUDExcluded = true
		}
	}
	h.redraw(h.hwnd)
	return nil
}
func (h *host) leaveRecordHUD() {
	if pRecordAffinity.Find() == nil {
		pRecordAffinity.Call(h.hwnd, 0)
	}
	pSetOwnRegion.Call(h.hwnd, 0, 1)
	if h.recordNormalStyle != 0 {
		pSetPhotoWindowLong.Call(h.hwnd, ^uintptr(15), h.recordNormalStyle)
		r := h.recordNormalRect
		pSetWindowPos.Call(h.hwnd, ^uintptr(1), uintptr(int64(r.L)), uintptr(int64(r.T)), uintptr(r.R-r.L), uintptr(r.B-r.T), 0x0030)
	}
	h.recordHUD = false
	h.recordNormalStyle = 0
}
func (h *host) recordProgress() {
	ctrl := h.recordCtl
	if ctrl == nil {
		return
	}
	r := &h.state.Capture.Recording
	r.Frames = int(ctrl.frames.Load())
	r.ElapsedMS = ctrl.elapsed.Load()
	r.Starting = !ctrl.started.Load()
	h.redraw(h.hwnd)
}
func (h *host) stopRecording() {
	if h.recordCtl == nil {
		return
	}
	r := &h.state.Capture.Recording
	r.Stopping = true
	r.Paused = false
	h.recordCtl.stop.Store(true)
	if h.recordStopEvent != 0 {
		windows.SetEvent(h.recordStopEvent)
	}
	h.redraw(h.hwnd)
}
func (h *host) finishRecording() {
	ctrl := h.recordCtl
	if ctrl == nil {
		return
	}
	select {
	case out := <-ctrl.done:
		h.recordCtl = nil
		h.releaseRecordingGuard()
		r := &h.state.Capture.Recording
		r.Active = false
		r.Starting = false
		r.Stopping = false
		r.Paused = false
		r.Done = true
		r.Frames = out.Frames
		r.ElapsedMS = out.ElapsedMS
		r.Path = out.Path
		r.Recovery = out.Recovery
		r.Error = out.Error
		h.leaveRecordHUD()
		if out.Recovery != "" {
			if _, e := os.Stat(out.Recovery); e != nil {
				r.Recovery = ""
				r.Error += "; incomplete file unavailable"
			}
		}
		if r.Path != "" {
			h.state.Notify("Capture", "Recording saved", fmt.Sprintf("%d frames recorded", r.Frames), "video")
		}
		pShow.Call(h.hwnd, 5)
		h.redraw(h.hwnd)
	default:
	}
}
func (h *host) recordAction(a string) bool {
	v := &h.state.Capture
	rec := &v.Recording
	switch a {
	case "capture:record-mode":
		if rec.Active {
			return true
		}
		if !h.state.IndependentWindow() {
			h.launchSurface("record-capture", "")
			return true
		}
		rec.Mode = !rec.Mode
		rec.ResetResult()
		return true
	case "capture:record-system":
		if !rec.Active && rec.Mode {
			rec.SystemSound = !rec.SystemSound
		}
		return true
	case "capture:record-mic":
		if !rec.Active && rec.Mode {
			rec.Microphone = !rec.Microphone
		}
		return true
	case "capture:record-pause":
		if rec.Active && !rec.Starting && !rec.Stopping && h.recordCtl != nil {
			rec.Paused = !rec.Paused
			h.recordCtl.paused.Store(rec.Paused)
		}
		return true
	case "capture:record-stop":
		h.stopRecording()
		return true
	case "capture:record-open":
		if rec.Done && rec.Path != "" {
			if e := shellOpen(rec.Path, h.hwnd); e != nil {
				h.state.Status = e.Error()
			}
		}
		return true
	case "capture:record-recovery":
		if rec.Done && rec.Recovery != "" {
			h.launchSurface("files", filepath.Dir(rec.Recovery))
		}
		return true
	}
	return false
}
