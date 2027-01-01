//go:build windows

package native

import (
	"encoding/json"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

var pDestroyWindow = user32.NewProc("DestroyWindow")

type smokeResult struct {
	Screen, Backend        string
	Width, Height, Targets int
	TransparentHitsOK      bool
}
type smokeRun struct {
	interaction *interactionSmoke
	screens     []string
	dir         string
	index       int
	results     []smokeResult
	err         error
}

func smokeScenes(s *model.State) []string {
	if s.IndependentDock() {
		return []string{"desktop", "start", "quick", "inbox", "tray"}
	}
	if s.IndependentWindow() {
		switch s.Window {
		case "Files":
			return []string{"explorer", "empty", "dark"}
		case "Studio":
			return []string{"studio"}
		case "Tasks":
			return []string{"tasks"}
		case "Disk":
			return []string{"disk"}
		case "Calc":
			return []string{"calc"}
		case "Photo":
			return []string{"photo"}
		case "Player":
			return []string{"player"}
		case "Notes":
			return []string{"notes"}
		case "Clipboard":
			return []string{"clipboard"}
		case "Capture":
			return []string{"capture"}
		case "Archive":
			return []string{"archive"}
		}
	}
	return []string{"desktop", "start", "quick", "inbox", "studio", "explorer", "empty", "dark"}
}

func (h *host) smokeTick() {
	s := h.smoke
	if s.interaction != nil {
		h.interactionTick()
		return
	}
	if s.index > 0 {
		index := s.index - 1
		if h.frame.Image == nil || h.dirty {
			s.err = os.ErrInvalid
			pDestroyWindow.Call(h.hwnd)
			return
		}
		f, err := os.Create(filepath.Join(s.dir, s.screens[index]+".png"))
		if err == nil {
			err = png.Encode(f, h.frame.Image)
			f.Close()
		}
		if err != nil {
			s.err = err
			pDestroyWindow.Call(h.hwnd)
			return
		}
		b := h.frame.Image.Bounds()
		ok := false
		if h.state.IndependentDock() {
			if !h.testLayerHits() {
				s.err = fmt.Errorf("layered Win32 hit test failed")
				pDestroyWindow.Call(h.hwnd)
				return
			}
			ok = true
		}
		s.results = append(s.results, smokeResult{Screen: s.screens[index], Backend: h.backend, Width: b.Dx(), Height: b.Dy(), Targets: len(h.frame.Hits), TransparentHitsOK: ok})
	}
	if s.index == len(s.screens) {
		b, _ := json.MarshalIndent(s.results, "", "  ")
		s.err = os.WriteFile(filepath.Join(s.dir, "smoke.json"), b, 0600)
		pDestroyWindow.Call(h.hwnd)
		return
	}
	h.state.Now = time.Date(2026, 12, 31, 16, 42, 0, 0, time.Local)
	h.state.Panel = ""
	h.state.Window = ""
	h.state.Dark = false
	switch s.screens[s.index] {
	case "start":
		h.state.Act("panel:Start")
	case "quick":
		h.state.Act("panel:Quick")
	case "inbox":
		h.state.Act("panel:Inbox")
	case "tray":
		h.state.Act("panel:Tray")
	case "tasks":
		h.state.Window = "Tasks"
		h.state.Tasks = model.ProcessSnapshot{Time: h.state.Now}
	case "calc":
		h.state.Window = "Calc"
		h.state.CalcInput = "200+10%"
		h.state.EvaluateCalc()
	case "photo":
		h.state.Window = "Photo"
	case "player":
		h.state.Window = "Player"
	case "notes":
		h.state.Window = "Notes"
		h.state.Note = model.EmptyNote()
		h.state.Note.Text = "WinGo Notes\nNative smoke fixture."
		if h.state.NoteSpace.Active {
			h.state.NoteSpace = ui.NotesFixture(h.state.Now)
		}
	case "clipboard":
		h.state.Window = "Clipboard"
	case "capture":
		h.state.Window = "Capture"
	case "archive":
		h.state.Window = "Archive"
		h.state.Archive = model.Archive{Path: "sample.zip", Entries: []model.ArchiveEntry{{Name: "notes/README.txt", Size: 1024}}}
	case "disk":
		h.state.Window = "Disk"
	case "studio":
		h.state.Act("app:Studio")
	case "explorer":
		h.state.Act("go:" + filepath.Join(h.state.Explorer.Root, "Documents", "WinGo", "Design"))
	case "empty":
		h.state.Act("go:" + filepath.Join(h.state.Explorer.Root, "Documents", "Archive"))
	case "dark":
		h.state.Dark = true
		h.state.Act("go:" + filepath.Join(h.state.Explorer.Root, "Documents", "WinGo", "Design"))
	}
	s.index++
	h.redraw(h.hwnd)
	pUpdate.Call(h.hwnd)
}

var pSendMessage = user32.NewProc("SendMessageW")

func (x *host) testLayerHits() bool {
	i, err := x.dockArea()
	area := i.Work
	if err != nil {
		return false
	}
	f := x.frame
	hit := func(px, py int) uintptr {
		xx, yy := int32(px)+area.L, int32(py)+area.T
		lp := uintptr(uint16(xx)) | uintptr(uint16(yy))<<16
		r, _, _ := pSendMessage.Call(x.hwnd, 0x0084, 0, lp)
		return r
	}
	if f.Image.RGBAAt(0, 0).A != 0 || hit(0, 0) != ^uintptr(0) {
		return false
	}
	if len(f.Hits) == 0 {
		// Idle native overlay is genuinely empty: transparent hit test
		// above, and no hidden dock pixels anywhere in the work area.
		for i := 3; i < len(f.Image.Pix); i += 4 {
			if f.Image.Pix[i] != 0 {
				return false
			}
		}
		return true
	}
	for _, h := range f.Hits {
		px := int((h.Rect.X + h.Rect.W/2) * f.Scale)
		py := int((h.Rect.Y + h.Rect.H/2) * f.Scale)
		if f.Image.RGBAAt(px, py).A > 0 && f.HitAt(float64(px), float64(py)) != "" {
			return hit(px, py) == 1
		}
	}
	return false
}
