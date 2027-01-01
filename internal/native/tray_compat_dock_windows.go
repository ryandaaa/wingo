//go:build windows

package native

import (
	"bytes"
	"encoding/json"
	"errors"
	"image/png"
	"io"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
)

type legacyTrayDockResult struct {
	items    []model.LegacyTrayItem
	sequence uint64
	err      error
}
type legacyTrayDock struct {
	session     *stagingSession
	sequence    uint64
	lastPoll    time.Time
	busy        bool
	results     chan legacyTrayDockResult
	clickErrors chan error
}

func decodeLegacyTrayView(raw []byte, expected *stockTrayHostIdentity, prior uint64) ([]model.LegacyTrayItem, uint64, error) {
	if expected == nil || len(raw) == 0 || len(raw) > trayViewMaxBytes {
		return nil, 0, errors.New("Experimental tray host/snapshot unavailable")
	}
	var snap legacyTraySnapshot
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if e := dec.Decode(&snap); e != nil || dec.Decode(new(any)) != io.EOF || snap.HostPID != expected.PID || snap.HostStarted != expected.Identity.Started || snap.Sequence == 0 || len(snap.Rows) > model.TrayMaxEntries {
		return nil, 0, errors.New("Tray snapshot identity invalid")
	}
	if snap.Sequence == prior {
		return nil, prior, nil
	}
	seen := map[uint64]bool{}
	out := make([]model.LegacyTrayItem, 0, len(snap.Rows))
	for _, r := range snap.Rows {
		if r.Key == 0 || seen[r.Key] || len(r.Name) > 512 || len(r.Tooltip) > 512 || len(r.PNG) > 16<<10 {
			return nil, 0, errors.New("Tray snapshot entry invalid")
		}
		seen[r.Key] = true
		if len(r.PNG) == 0 {
			continue
		}
		cfg, e := png.DecodeConfig(bytes.NewReader(r.PNG))
		if e != nil || cfg.Width != 48 || cfg.Height != 48 {
			return nil, 0, errors.New("Tray bitmap size invalid")
		}
		im, e := png.Decode(bytes.NewReader(r.PNG))
		if e != nil {
			return nil, 0, e
		}
		tip := ""
		if strings.TrimSpace(r.Tooltip) != "" {
			tip = traySafeName(r.Tooltip)
		}
		out = append(out, model.LegacyTrayItem{Key: r.Key, Name: traySafeName(r.Name), Tooltip: tip, Bitmap: im, Interactive: r.Interactive})
	}
	return out, snap.Sequence, nil
}
func (h *host) watchLegacyTray() {
	d := &h.legacyTrayDock
	if !h.state.LegacyTrayEnabled || h.state.Panel != "Tray" || d.session == nil || d.busy {
		return
	}
	if time.Since(d.lastPoll) < 450*time.Millisecond {
		return
	}
	d.lastPoll = time.Now()
	if d.results == nil {
		d.results = make(chan legacyTrayDockResult, 1)
	}
	d.busy = true
	s, ch, hwnd, prior := *d.session, d.results, h.hwnd, d.sequence
	go func() {
		raw, e := requestLegacyTray(s, legacyTrayClickRequest{Snapshot: true})
		var items []model.LegacyTrayItem
		var sequence uint64
		if e == nil {
			items, sequence, e = decodeLegacyTrayView(raw, expectedStageTrayHost(), prior)
		}
		ch <- legacyTrayDockResult{items: items, sequence: sequence, err: e}
		pPostMessage.Call(hwnd, 0x8099, 0, 0)
	}()
}
func (h *host) finishLegacyTray() {
	d := &h.legacyTrayDock
	select {
	case r := <-d.results:
		d.busy = false
		if r.err == nil && r.sequence != d.sequence {
			d.sequence = r.sequence
			h.state.LegacyTrayItems = r.items
		}
	default:
	}
	select {
	case e := <-d.clickErrors:
		if e != nil {
			h.state.Status = e.Error()
		}
	default:
	}
}
func (h *host) legacyTrayClick(action string, button trayClick, x, y float64) bool {
	if strings.HasPrefix(action, "legacy-tray-info:") {
		return true
	}
	raw, ok := strings.CutPrefix(action, "legacy-tray:")
	if !ok {
		return false
	}
	if !h.state.LegacyTrayEnabled || h.state.Panel != "Tray" || h.legacyTrayDock.session == nil {
		return true
	}
	key, e := strconv.ParseUint(raw, 10, 64)
	if e != nil || key == 0 {
		return true
	}
	found := false
	for _, item := range h.state.LegacyTrayItems {
		if item.Key == key && item.Interactive {
			found = true
			break
		}
	}
	if !found {
		return true
	}
	q := point{int32(x), int32(y)}
	if n, _, _ := pTopBarClientToScreen.Call(h.hwnd, uintptr(unsafe.Pointer(&q))); n == 0 {
		return true
	}
	// Close the overflow only for a real mouse action on the current icon.
	h.state.Panel = ""
	h.state.Focus = ""
	d := &h.legacyTrayDock
	if d.clickErrors == nil {
		d.clickErrors = make(chan error, 2)
	}
	s, ch, hwnd := *d.session, d.clickErrors, h.hwnd
	req := legacyTrayClickRequest{Key: key, Button: button, X: int(q.X), Y: int(q.Y)}
	for _, hit := range h.frame.Hits {
		if hit.Action != action {
			continue
		}
		r := hit.Rect
		a, b := point{int32(r.X * h.frame.Scale), int32(r.Y * h.frame.Scale)}, point{int32(r.Right() * h.frame.Scale), int32(r.Bottom() * h.frame.Scale)}
		if n, _, _ := pTopBarClientToScreen.Call(h.hwnd, uintptr(unsafe.Pointer(&a))); n == 0 {
			break
		}
		if n, _, _ := pTopBarClientToScreen.Call(h.hwnd, uintptr(unsafe.Pointer(&b))); n == 0 {
			break
		}
		req.Left, req.Top, req.Right, req.Bottom = int(a.X), int(a.Y), int(b.X), int(b.Y)
		break
	}
	go func() {
		err := sendLegacyTrayClick(s, req)
		select {
		case ch <- err:
			pPostMessage.Call(hwnd, 0x8099, 0, 0)
		default:
		}
	}()
	return true
}
