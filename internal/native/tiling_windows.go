//go:build windows

package native

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unsafe"
)

type tileRecord struct {
	Window   uint64
	Identity model.WindowIdentity
	Before   windowPlacement
	Expected model.Bounds
}
type tileJournal struct {
	Version       int
	OwnerPID      uint32
	OwnerCreation uint64
	Records       []tileRecord
}
type tileRuntime struct {
	journal        string
	saved          map[uint64]tileRecord
	floating       map[uint64]model.WindowIdentity
	ordered        []uint64
	signature      string
	verifyAttempts int
}

var pTileTimeout = user32.NewProc("SendMessageTimeoutW")

func tileWindowBounds(hwnd uintptr) (raw, visible model.Bounds, ok bool) {
	var r, v rect
	if n, _, _ := pWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); n == 0 {
		return raw, visible, false
	}
	raw = asBounds(r)
	visible = raw
	if pDwmCloaked.Find() == nil {
		if hr, _, _ := pDwmCloaked.Call(hwnd, 9, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v)); !failed(hr) && v.R > v.L && v.B > v.T {
			visible = asBounds(v)
		}
	}
	return raw, visible, raw.Width() > 0 && raw.Height() > 0
}
func tileSameUser(pid uint32) bool {
	ph, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if e != nil {
		return false
	}
	defer windows.CloseHandle(ph)
	var token windows.Token
	if windows.OpenProcessToken(ph, windows.TOKEN_QUERY, &token) != nil {
		return false
	}
	defer token.Close()
	a, e1 := token.GetTokenUser()
	b, e2 := windows.GetCurrentProcessToken().GetTokenUser()
	return e1 == nil && e2 == nil && a.User.Sid.Equals(b.User.Sid)
}
func tileMinimum(hwnd uintptr) (int32, int32) {
	var mm minMaxInfo
	w, _, _ := pSysMetric.Call(34)
	h, _, _ := pSysMetric.Call(35)
	mm.MinTrackSize = point{int32(w), int32(h)}
	var result uintptr
	if ok, _, _ := pTileTimeout.Call(hwnd, 0x0024, 0, uintptr(unsafe.Pointer(&mm)), 2|1, 25, uintptr(unsafe.Pointer(&result))); ok == 0 {
		return max(240, int32(w)), max(140, int32(h))
	}
	return max(120, mm.MinTrackSize.X), max(90, mm.MinTrackSize.Y)
}
func (h *host) initTiling() {
	if !h.state.IndependentDock() {
		return
	}
	h.state.TilingConfig = model.TileConfigDefault()
	h.tile.saved = map[uint64]tileRecord{}
	h.tile.floating = map[uint64]model.WindowIdentity{}
	if h.configPath == "" {
		return
	}
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(h.dockMonitor.Device)))
	h.tile.journal = filepath.Join(filepath.Dir(h.configPath), "tiling-recovery-"+hash[:12]+".json")
	h.recoverTileJournal()
}
func (h *host) saveTileJournal(records map[uint64]tileRecord) error {
	p := h.tile.journal
	if p == "" {
		return fmt.Errorf("recovery journal unavailable")
	}
	if len(records) == 0 {
		if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
			return e
		}
		return nil
	}
	pid := uint32(os.Getpid())
	owner := processWindowIdentity(pid)
	if owner.Started == 0 {
		return fmt.Errorf("cannot verify layout recovery owner")
	}
	j := tileJournal{Version: 1, OwnerPID: pid, OwnerCreation: owner.Started}
	for _, r := range records {
		j.Records = append(j.Records, r)
	}
	sort.Slice(j.Records, func(i, k int) bool { return j.Records[i].Window < j.Records[k].Window })
	b, e := json.Marshal(j)
	if e != nil {
		return e
	}
	if len(b) > 128<<10 {
		return fmt.Errorf("recovery journal too large")
	}
	dir := filepath.Dir(p)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".tile-recovery-")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(tmp, p)
}
func (h *host) recoverTileJournal() {
	p := h.tile.journal
	st, e := os.Stat(p)
	if e != nil {
		return
	}
	if st.Size() < 2 || st.Size() > 128<<10 {
		h.state.TilingStatus = "Recovery journal invalid; tiling disabled"
		return
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return
	}
	var j tileJournal
	if json.Unmarshal(b, &j) != nil || j.Version != 1 || len(j.Records) > 16 {
		h.state.TilingStatus = "Recovery journal invalid"
		return
	}
	if j.OwnerPID == 0 || j.OwnerCreation == 0 {
		return
	}
	if processWindowIdentity(j.OwnerPID).Started == j.OwnerCreation {
		h.state.TilingStatus = "Previous layout owner still running"
		return
	}
	restored, changed := 0, 0
	remaining := map[uint64]tileRecord{}
	for _, v := range j.Records {
		hwnd := uintptr(v.Window)
		if hwnd == 0 || !v.Identity.Equal(readWindowIdentity(hwnd, nil)) {
			changed++
			continue
		}
		raw, _, ok := tileWindowBounds(hwnd)
		if !ok || !model.BoundsNear(raw, v.Expected, 8) {
			changed++
			continue
		}
		if restoreTileRecord(v) {
			restored++
		} else {
			remaining[v.Window] = v
		}
	}
	if e = h.saveTileJournal(remaining); e != nil {
		h.state.TilingStatus = e.Error()
		return
	}
	h.tile.saved = remaining
	h.state.TilingStatus = fmt.Sprintf("Recovered %d positions, left %d changed windows alone", restored, changed)
}
func restoreTileRecord(v tileRecord) bool {
	hwnd := uintptr(v.Window)
	if hwnd == 0 || !v.Identity.Equal(readWindowIdentity(hwnd, nil)) || !tileSameUser(v.Identity.PID) {
		return false
	}
	place := v.Before
	if place.Length != uint32(unsafe.Sizeof(windowPlacement{})) || place.Normal.R <= place.Normal.L || place.Normal.B <= place.Normal.T || place.Normal.R-place.Normal.L > 32768 || place.Normal.B-place.Normal.T > 32768 || place.Show > 11 {
		return false
	}
	place.Flags |= 4
	n, _, _ := pSetPlacement.Call(hwnd, uintptr(unsafe.Pointer(&place)))
	return n != 0
}
func (h *host) tileCandidates() ([]windowApp, model.Bounds, string) {
	info, e := h.dockArea()
	if e != nil {
		return nil, model.Bounds{}, e.Error()
	}
	work := h.topBarLayoutBounds(info)
	var windowsOn []windowApp
	for _, w := range h.windows {
		if w.Handle == h.hwnd || w.Handle == 0 || !w.Identity.Valid() || !w.CanResize || w.Minimized {
			continue
		}
		m, e := monitorArea(w.Handle)
		if e != nil || m.Monitor != info.Monitor {
			continue
		}
		if !tileSameUser(w.Identity.PID) {
			continue
		}
		windowsOn = append(windowsOn, w)
		if len(windowsOn) >= 32 {
			break
		}
	}
	// Keep acquisition order across foreground changes; append only new windows.
	by := map[uint64]windowApp{}
	for _, w := range windowsOn {
		by[uint64(w.Handle)] = w
	}
	var order []uint64
	seen := map[uint64]bool{}
	for _, id := range h.tile.ordered {
		if _, ok := by[id]; ok && !seen[id] {
			order = append(order, id)
			seen[id] = true
		}
	}
	for _, w := range windowsOn {
		id := uint64(w.Handle)
		if !seen[id] {
			order = append(order, id)
			seen[id] = true
		}
	}
	h.tile.ordered = order
	out := make([]windowApp, 0, len(order))
	for _, id := range order {
		out = append(out, by[id])
	}
	return out, work, ""
}
func (h *host) updateTiling(force bool) {
	if !h.state.IndependentDock() || (!h.state.TilingActive && h.state.Panel != "Tiling") {
		return
	}
	// Preserve the placement journal while apps present native dialogs or
	// fullscreen content. Recompute after the interruption, not during it.
	if h.state.TilingActive && (h.state.TopBarFullscreenHidden || h.layoutDialogOpen()) {
		h.tile.signature = ""
		h.state.TilingStatus = "Paused for fullscreen or application dialog"
		return
	}
	windowsOn, area, errText := h.tileCandidates()
	if errText != "" {
		h.state.TilingStatus = errText
		return
	}
	cfg := h.state.TilingConfig.Clean()
	h.state.TilingConfig = cfg
	var list []model.TileWindow
	var signature strings.Builder
	fmt.Fprintf(&signature, "%v/%d/%d/%s", area, cfg.Gap, cfg.Ratio, cfg.Mode)
	for _, w := range windowsOn {
		id := uint64(w.Handle)
		floating := false
		if ex, ok := h.tile.floating[id]; ok {
			if ex.Equal(w.Identity) {
				floating = true
			} else {
				delete(h.tile.floating, id)
			}
		}
		if old, ok := h.tile.saved[id]; ok && !old.Identity.Equal(w.Identity) {
			delete(h.tile.saved, id)
		}
		label := w.Title
		if label == "" {
			label = w.Name
		}
		list = append(list, model.TileWindow{ID: id, Name: label, Floating: floating, Action: model.WindowActionTarget(id, w.Token)})
		fmt.Fprintf(&signature, "/%d:%d:%t", id, w.Identity.ProcessStarted, floating)
	}
	h.state.TilingWindows = list
	if !h.state.TilingActive {
		return
	}
	sig := signature.String()
	if sig == h.tile.signature && !force {
		return
	}
	h.tile.signature = sig
	// Query minimums only on changed membership/configuration, not on every
	// foreground or location event. Bounded timeout for unresponsive apps.
	for i := range list {
		if !list[i].Floating && i < 16 {
			list[i].MinW, list[i].MinH = tileMinimum(uintptr(list[i].ID))
		}
	}
	placements, skipped := model.TileLayout(area, list, cfg)
	by := map[uint64]windowApp{}
	for _, v := range windowsOn {
		by[uint64(v.Handle)] = v
	}
	next := map[uint64]tileRecord{}
	for id, v := range h.tile.saved {
		next[id] = v
	}
	type tileMove struct {
		record  tileRecord
		current model.Bounds
	}
	var moves []tileMove
	for _, p := range placements {
		w := by[p.ID]
		if !w.Identity.Equal(readWindowIdentity(w.Handle, nil)) {
			continue
		}
		raw, visible, ok := tileWindowBounds(w.Handle)
		if !ok {
			continue
		}
		var before windowPlacement
		if v, found := next[p.ID]; found {
			before = v.Before
		} else {
			before.Length = uint32(unsafe.Sizeof(before))
			if ok, _, _ := pGetPlacement.Call(w.Handle, uintptr(unsafe.Pointer(&before))); ok == 0 {
				continue
			}
		}
		want := model.TileRawBounds(p.Bounds, raw, visible)
		rec := tileRecord{Window: p.ID, Identity: w.Identity, Before: before, Expected: want}
		next[p.ID] = rec
		moves = append(moves, tileMove{rec, raw})
	}
	// A window that no longer fits should recover its original placement only
	// if it still has our previous layout, not after the user moved it.
	planned := map[uint64]bool{}
	for _, m := range moves {
		planned[m.record.Window] = true
	}
	for id, rec := range next {
		if planned[id] {
			continue
		}
		if rec.Identity.Equal(readWindowIdentity(uintptr(id), nil)) {
			raw, _, ok := tileWindowBounds(uintptr(id))
			if ok && model.BoundsNear(raw, rec.Expected, 8) {
				if !restoreTileRecord(rec) {
					continue
				}
			}
		}
		delete(next, id)
	}
	if e := h.saveTileJournal(next); e != nil {
		h.state.TilingStatus = "No arrangement applied: " + e.Error()
		return
	}
	h.tile.saved = next
	requested := 0
	for _, m := range moves {
		hwnd := uintptr(m.record.Window)
		if !m.record.Identity.Equal(readWindowIdentity(hwnd, nil)) {
			continue
		}
		if model.BoundsNear(m.current, m.record.Expected, 2) {
			requested++
			continue
		}
		var current windowPlacement
		current.Length = uint32(unsafe.Sizeof(current))
		pGetPlacement.Call(hwnd, uintptr(unsafe.Pointer(&current)))
		if current.Show == 3 {
			pShowAsync.Call(hwnd, 9)
		}
		b := m.record.Expected
		if n, _, _ := pSetWindowPos.Call(hwnd, 0, uintptr(int64(b.Left)), uintptr(int64(b.Top)), uintptr(b.Width()), uintptr(b.Height()), 0x4014); n != 0 {
			requested++
		}
	}
	h.state.TilingStatus = fmt.Sprintf("%d arrangement requests, %d not fitted", requested, len(skipped))
	h.tile.verifyAttempts = 0
	pSetTimer.Call(h.hwnd, 16, 350, 0)
}
func (h *host) verifyTiling() {
	pKillTimer.Call(h.hwnd, 16)
	if !h.state.TilingActive {
		return
	}
	good, total := 0, 0
	for _, v := range h.tile.saved {
		if !v.Identity.Equal(readWindowIdentity(uintptr(v.Window), nil)) {
			continue
		}
		total++
		if raw, _, ok := tileWindowBounds(uintptr(v.Window)); ok && model.BoundsNear(raw, v.Expected, 8) {
			good++
		}
	}
	if good < total && h.tile.verifyAttempts == 0 {
		h.tile.verifyAttempts++
		pSetTimer.Call(h.hwnd, 16, 500, 0)
		return
	}
	h.state.TilingStatus = fmt.Sprintf("%d of %d placements verified", good, total)
	h.redraw(h.hwnd)
}
func (h *host) stopTiling() {
	if !h.state.IndependentDock() || !h.state.TilingActive {
		return
	}
	h.state.TilingActive = false
	pKillTimer.Call(h.hwnd, 16)
	n := 0
	remaining := map[uint64]tileRecord{}
	for id, rec := range h.tile.saved {
		if !rec.Identity.Equal(readWindowIdentity(uintptr(id), nil)) {
			continue
		}
		if restoreTileRecord(rec) {
			n++
		} else {
			remaining[id] = rec
		}
	}
	h.tile.saved = remaining
	h.tile.signature = ""
	if e := h.saveTileJournal(remaining); e != nil {
		h.state.TilingStatus = e.Error()
	} else {
		h.state.TilingStatus = fmt.Sprintf("%d restore requests, %d pending", n, len(remaining))
	}
}
func (h *host) tileAction(a string) bool {
	if !h.state.IndependentDock() || !strings.HasPrefix(a, "tile:") {
		return false
	}
	s := h.state
	switch a {
	case "tile:panel":
		s.Panel = "Tiling"
		s.Menu = model.ContextMenu{}
		s.Focus = ""
		h.updateTiling(false)
	case "tile:toggle":
		if s.TilingActive {
			h.stopTiling()
		} else {
			if h.tile.journal == "" {
				s.TilingStatus = "Recovery information unavailable"
				return true
			}
			if len(h.tile.saved) != 0 {
				s.TilingStatus = "Restore the previous layout before starting"
				return true
			}
			s.TilingActive = true
			h.tile.signature = ""
			h.updateTiling(true)
		}
	case "tile:drag-snap":
		s.DragSnapEnabled = !s.DragSnapEnabled
		if !s.DragSnapEnabled {
			h.clearTileDrag()
		}
		s.TilingStatus = map[bool]string{true: "Drag snap enabled for this session", false: "Drag snap off"}[s.DragSnapEnabled]
	case "tile:arrange":
		h.updateTiling(true)
	case "tile:restore":
		if len(h.tile.saved) > 0 && !s.TilingActive {
			left := map[uint64]tileRecord{}
			n := 0
			for id, r := range h.tile.saved {
				if !r.Identity.Equal(readWindowIdentity(uintptr(id), nil)) {
					continue
				}
				if restoreTileRecord(r) {
					n++
				} else {
					left[id] = r
				}
			}
			if e := h.saveTileJournal(left); e != nil {
				s.TilingStatus = e.Error()
			} else {
				h.tile.saved = left
				s.TilingStatus = fmt.Sprintf("%d restore requests, %d pending", n, len(left))
			}
		} else {
			h.recoverTileJournal()
		}
	case "tile:dwindle":
		s.TilingConfig.Mode = "Dwindle"
		h.updateTiling(true)
	case "tile:master":
		s.TilingConfig.Mode = "Master"
		h.updateTiling(true)
	case "tile:gap-plus":
		s.TilingConfig.Gap += 4
		s.TilingConfig = s.TilingConfig.Clean()
		h.updateTiling(true)
	case "tile:gap-minus":
		s.TilingConfig.Gap -= 4
		s.TilingConfig = s.TilingConfig.Clean()
		h.updateTiling(true)
	case "tile:ratio-plus":
		s.TilingConfig.Ratio += 5
		s.TilingConfig = s.TilingConfig.Clean()
		h.updateTiling(true)
	case "tile:ratio-minus":
		s.TilingConfig.Ratio -= 5
		s.TilingConfig = s.TilingConfig.Clean()
		h.updateTiling(true)
	default:
		if val, ok := strings.CutPrefix(a, "tile:float:"); ok {
			w, ok := h.validatedWindow(val)
			if !ok {
				s.TilingStatus = "Window changed; choose again"
				return true
			}
			id := uint64(w.Handle)
			if _, ok := h.tile.floating[id]; ok {
				delete(h.tile.floating, id)
			} else {
				h.tile.floating[id] = w.Identity
			}
			h.updateTiling(true)
			return true
		}
		if val, ok := strings.CutPrefix(a, "tile:promote:"); ok {
			w, ok := h.validatedWindow(val)
			if !ok {
				return true
			}
			id := uint64(w.Handle)
			var out []uint64
			out = append(out, id)
			for _, v := range h.tile.ordered {
				if v != id {
					out = append(out, v)
				}
			}
			h.tile.ordered = out
			h.updateTiling(true)
			return true
		}
		if val, ok := strings.CutPrefix(a, "tile:ratio:"); ok {
			n, _ := strconv.Atoi(val)
			s.TilingConfig.Ratio = int32(n)
			s.TilingConfig = s.TilingConfig.Clean()
			h.updateTiling(true)
			return true
		}
		return false
	}
	return true
}

type tileDragState struct {
	hwnd         uintptr
	identity     model.WindowIdentity
	before       windowPlacement
	startVisible model.Bounds
	managed      bool
}

func (h *host) clearTileDrag() {
	pKillTimer.Call(h.hwnd, 17)
	h.tileDrag = tileDragState{}
	h.state.DragSnapChoice = ""
	h.state.DragSnapPreview = model.Rect{}
}
func (h *host) beginTileDrag(hwnd uintptr) {
	if !h.state.IndependentDock() || !h.state.TilingActive && !h.state.DragSnapEnabled {
		return
	}
	h.clearTileDrag()
	id := readWindowIdentity(hwnd, nil)
	if !id.Valid() || !tileSameUser(id.PID) || hwnd == h.hwnd {
		return
	}
	style, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(15))
	if style&0x40000 == 0 || style&0xc00000 == 0 {
		return
	}
	info, e := h.dockArea()
	if e != nil {
		return
	}
	m, e := monitorArea(hwnd)
	if e != nil || m.Monitor != info.Monitor {
		return
	}
	managed := false
	if h.state.TilingActive {
		if r, ok := h.tile.saved[uint64(hwnd)]; ok && r.Identity.Equal(id) {
			managed = true
		} else {
			return
		}
	}
	_, visible, ok := tileWindowBounds(hwnd)
	if !ok {
		return
	}
	before := windowPlacement{Length: uint32(unsafe.Sizeof(windowPlacement{}))}
	if n, _, _ := pGetPlacement.Call(hwnd, uintptr(unsafe.Pointer(&before))); n == 0 {
		return
	}
	h.tileDrag = tileDragState{hwnd: hwnd, identity: id, before: before, startVisible: visible, managed: managed}
	if !managed {
		pSetTimer.Call(h.hwnd, 17, 40, 0)
		h.tickTileDrag()
	}
}
func (h *host) tickTileDrag() {
	d := h.tileDrag
	if d.hwnd == 0 || d.managed || !h.state.DragSnapEnabled {
		h.clearTileDrag()
		return
	}
	info, e := h.dockArea()
	if e != nil {
		h.clearTileDrag()
		return
	}
	var pt point
	if ok, _, _ := pCursorPoint.Call(uintptr(unsafe.Pointer(&pt))); ok == 0 {
		return
	}
	scale := h.frame.Scale
	if scale <= 0 {
		scale = 1
	}
	area := h.topBarLayoutBounds(info)
	choice := model.EdgeSnap(area, pt.X, pt.Y, int32(24*scale))
	if choice == h.state.DragSnapChoice {
		return
	}
	h.state.DragSnapChoice = choice
	h.state.DragSnapPreview = model.Rect{}
	if b, ok := model.SnapBounds(area, choice); ok {
		h.state.DragSnapPreview = model.Rect{X: float64(b.Left-area.Left) / scale, Y: float64(b.Top-area.Top) / scale, W: float64(b.Width()) / scale, H: float64(b.Height()) / scale}
	}
	h.redraw(h.hwnd)
}
func (h *host) finishTileDrag(hwnd uintptr) {
	d := h.tileDrag
	if d.hwnd == 0 || hwnd != d.hwnd {
		return
	}
	choice := h.state.DragSnapChoice
	h.clearTileDrag()
	defer h.redraw(h.hwnd)
	if !d.identity.Equal(readWindowIdentity(hwnd, nil)) {
		return
	}
	info, e := h.dockArea()
	if e != nil {
		return
	}
	raw, visible, ok := tileWindowBounds(hwnd)
	if !ok {
		return
	}
	if d.managed && h.state.TilingActive {
		if model.BoundsNear(visible, d.startVisible, 4) {
			return
		}
		var pt point
		pCursorPoint.Call(uintptr(unsafe.Pointer(&pt)))
		resized := !model.BoundsNear(model.Bounds{Right: visible.Width(), Bottom: visible.Height()}, model.Bounds{Right: d.startVisible.Width(), Bottom: d.startVisible.Height()}, 12)
		id := uint64(hwnd)
		if resized && len(h.tile.ordered) > 0 && h.tile.ordered[0] == id {
			area := h.topBarLayoutBounds(info)
			cfg := h.state.TilingConfig.Clean()
			total := area.Width() - 3*cfg.Gap
			val := visible.Width()
			if area.Height() > area.Width() {
				total = area.Height() - 3*cfg.Gap
				val = visible.Height()
			}
			if total > 0 {
				cfg.Ratio = val * 100 / total
				h.state.TilingConfig = cfg.Clean()
				h.updateTiling(true)
				return
			}
		}
		if !resized {
			for other, rec := range h.tile.saved {
				if other == id || !rec.Identity.Equal(readWindowIdentity(uintptr(other), nil)) {
					continue
				}
				_, b, ok := tileWindowBounds(uintptr(other))
				if !ok || pt.X < b.Left || pt.X >= b.Right || pt.Y < b.Top || pt.Y >= b.Bottom {
					continue
				}
				var a, k = -1, -1
				for i, v := range h.tile.ordered {
					if v == id {
						a = i
					}
					if v == other {
						k = i
					}
				}
				if a >= 0 && k >= 0 {
					h.tile.ordered[a], h.tile.ordered[k] = h.tile.ordered[k], h.tile.ordered[a]
					h.updateTiling(true)
					return
				}
			}
		}
		// Dragging outside a tile or manually resizing a secondary window leaves
		// the user's chosen position intact; it floats for this session.
		h.tile.floating[id] = d.identity
		delete(h.tile.saved, id)
		if err := h.saveTileJournal(h.tile.saved); err != nil {
			h.state.TilingStatus = err.Error()
		}
		h.updateTiling(true)
		return
	}
	if !h.state.DragSnapEnabled || choice == "" {
		return
	}
	area := h.topBarLayoutBounds(info)
	b, ok := model.SnapBounds(area, choice)
	if !ok {
		return
	}
	win := snapWindow{Handle: hwnd, Identity: d.identity, Placement: d.before}
	if choice == "full" {
		if n, _, _ := pShowAsync.Call(hwnd, 3); n == 0 {
			return
		}
	} else {
		b = model.TileRawBounds(b, raw, visible)
		if n, _, _ := pSetWindowPos.Call(hwnd, 0, uintptr(int64(b.Left)), uintptr(int64(b.Top)), uintptr(b.Width()), uintptr(b.Height()), 0x4014); n == 0 {
			return
		}
	}
	h.snapUndo = win
	h.state.SnapUndo = true
	h.state.Status = "Snap arrangement requested"
}
