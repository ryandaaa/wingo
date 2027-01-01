//go:build windows

package native

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
	"golang.org/x/sys/windows"
)

// A separate host for the user-created Notes library. The existing plain
// external-file editor stays independent and never implicitly autosaves.
type noteWorkspaceHost struct {
	path                                                           string
	mutex                                                          windows.Handle
	title, titleFont, brush                                        uintptr
	titleMinHeight                                                 float64
	body                                                           richNoteBody
	updating                                                       bool
	dpi                                                            uintptr
	dark                                                           bool
	ink, paper                                                     string
	loadProgress                                                   chan model.NoteLoadProgress
	loadResult                                                     chan noteLoadResult
	findPendingQuery, findPendingNote, findLastQuery, findLastNote string
}
type noteLoadResult struct {
	library model.NoteLibrary
	err     error
}

var richComctl = windows.NewLazySystemDLL("comctl32.dll")
var richSetSubclass = richComctl.NewProc("SetWindowSubclass")
var richRemoveSubclass = richComctl.NewProc("RemoveWindowSubclass")
var richDefSubclass = richComctl.NewProc("DefSubclassProc")

var noteBodySubclass uintptr

func init() { noteBodySubclass = syscall.NewCallback(noteBodyProc) }
func noteBodyProc(hwnd, msg, wp, lp, subclass, ref uintptr) uintptr {
	h := current
	if h != nil && h.notes.body.hwnd == hwnd && h.state.NoteSpace.Active {
		switch uint32(msg) {
		case 0x020a: // Plain wheel/precision touchpad: advance one native line at a time.
			if wp&0x000c == 0 && h.queueNoteBodyWheel(-int(int16(wp>>16))) {
				return 0
			}
		case 0x020b, 0x0204, 0x0207, 0x0115:
			h.cancelNoteBodyWheel()

		case 0x0233:
			paths, err := readDrop(wp)
			pDragFinish.Call(wp)
			h.libraryImportDropped(paths, err)
			h.redraw(h.hwnd)
			return 0
		case 0x0100: // Ctrl+V and Shift+Insert use the protected paste route.
			h.cancelNoteBodyWheel()
			ctrl, _, _ := pGetKey.Call(0x11)
			shift, _, _ := pGetKey.Call(0x10)
			if wp == 'V' && int16(ctrl) < 0 || wp == 0x2d && int16(shift) < 0 {
				pSendNote.Call(hwnd, 0x0302, 0, 0)
				return 0
			}
		case 0x0102: // TranslateMessage may also emit Ctrl+V as U+0016.
			if wp == 0x16 {
				return 0
			}
		case 0x0302: // WM_PASTE: Unicode or explicit raster attachment, never external RTF/OLE.
			if !h.state.NoteSpace.CanWrite() {
				return 0
			}
			if v, err := readClipboard(h.hwnd); err == nil {
				h.notes.body.replaceSelection(v)
				h.libraryChanged()
			} else if imageErr := h.libraryPasteImage(); imageErr != nil {
				h.state.NoteSpace.Error = imageErr.Error()
				h.redraw(h.hwnd)
			}
			return 0
		case 0x0201: // clicking a checkbox toggles the actual leading character.
			h.cancelNoteBodyWheel()
			if h.state.NoteSpace.CanWrite() {
				x, y := coords(lp)
				p := point{int32(x), int32(y)}
				pos, _, _ := pSendNote.Call(hwnd, 0x00d7, 0, uintptr(unsafe.Pointer(&p)))
				if pos <= model.MaxNoteBytes && h.notes.body.toggleCheckAt(int(pos)) {
					h.libraryChanged()
					return 0
				}
			}
		case 0x0082: // WM_NCDESTROY; remove only our subclass.
			richRemoveSubclass.Call(hwnd, noteBodySubclass, subclass)
		}
	}
	ret, _, _ := richDefSubclass.Call(hwnd, msg, wp, lp)
	return ret
}

func (h *host) startNoteWorkspace() error {
	w := &h.state.NoteSpace
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	mutex, err := overlayMutex("NotesLibrary", "local")
	if err != nil {
		return errors.New("Notes is already open")
	}
	h.notes.mutex = mutex
	h.notes.path = filepath.Join(dir, "WinGo", "notes-library.json")
	w.Loading = true
	w.Ready = false
	w.LoadProgress = model.NoteLoadProgress{Stage: "Checking local library"}
	class, _ := windows.UTF16PtrFromString("EDIT")
	title, _, e := pCreate.Call(0, uintptr(unsafe.Pointer(class)), 0, 0x40000000|0x0080, 0, 0, 1, 1, h.hwnd, 102, 0, 0)
	if title == 0 {
		return fmt.Errorf("Create note title control: %w", e)
	}
	h.notes.title = title
	pSendNote.Call(title, 0x00c5, 512, 0)
	cue, _ := windows.UTF16PtrFromString("Untitled")
	pSendNote.Call(title, 0x1501, 0, uintptr(unsafe.Pointer(cue)))
	body, err := createRichNoteBody(h.hwnd, 103)
	if err != nil {
		return err
	}
	h.notes.body = body
	if ok, _, _ := richSetSubclass.Call(body.hwnd, noteBodySubclass, 1, 0); ok == 0 {
		return errors.New("Could not protect native note input")
	}
	pDragAccept.Call(body.hwnd, 1)
	h.librarySetEditor()
	h.beginNoteLoad()
	return nil
}
func (h *host) beginNoteLoad() {
	w := &h.state.NoteSpace
	if h.notes.loadResult != nil || h.notes.path == "" {
		return
	}
	w.Loading = true
	w.Ready = false
	w.Error = ""
	w.LoadProgress = model.NoteLoadProgress{Stage: "Checking local library"}
	// Worker owns only read-only data; the UI thread alone installs results.
	// If the timer cannot be allocated, fall back to a single synchronous read
	// rather than leaving an indefinite waiting state.
	if id, _, _ := pSetTimer.Call(h.hwnd, 19, 50, 0); id == 0 {
		l, e := model.LoadNoteLibrary(h.notes.path)
		h.finishNoteLoad(noteLoadResult{l, e})
		return
	}
	h.notes.loadProgress = make(chan model.NoteLoadProgress, 1)
	h.notes.loadResult = make(chan noteLoadResult, 1)
	path, progress, result := h.notes.path, h.notes.loadProgress, h.notes.loadResult
	go func() {
		l, e := model.LoadNoteLibraryObserved(path, func(p model.NoteLoadProgress) {
			select {
			case <-progress:
			default:
			}
			select {
			case progress <- p:
			default:
			}
		})
		result <- noteLoadResult{l, e}
	}()
}
func (h *host) finishNoteLoad(result noteLoadResult) {
	w := &h.state.NoteSpace
	w.Loading = false
	w.LoadProgress = model.NoteLoadProgress{}
	if result.err != nil {
		w.Error = result.err.Error()
		w.Ready = false
		// Never create an empty replacement for a damaged library.
		return
	}
	w.Library = result.library
	w.Ready = true
	w.Error = ""
	if rows := w.Rows(); len(rows) > 0 {
		w.Select(rows[0].ID)
	}
	h.librarySetEditor()
}
func (h *host) noteLoadTick() {
	select {
	case r := <-h.notes.loadResult:
		pKillTimer.Call(h.hwnd, 19)
		h.notes.loadResult = nil
		h.notes.loadProgress = nil
		h.finishNoteLoad(r)
		h.redraw(h.hwnd)
		return
	default:
	}
	select {
	case v := <-h.notes.loadProgress:
		h.state.NoteSpace.LoadProgress = v
		h.redraw(h.hwnd)
	default:
	}
}
func (h *host) closeNoteWorkspace() {
	if h.notes.titleFont != 0 {
		pNoteDelete.Call(h.notes.titleFont)
	}
	if h.notes.brush != 0 {
		pNoteDelete.Call(h.notes.brush)
	}
	h.notes.body.close()
	if h.notes.mutex != 0 {
		windows.CloseHandle(h.notes.mutex)
	}
}

func (h *host) librarySetEditor() {
	w := &h.state.NoteSpace
	n := &h.notes
	if n.title == 0 || n.body.hwnd == 0 {
		return
	}
	n.updating = true
	defer func() { n.updating = false }()
	if w.Current == "" {
		pShow.Call(n.title, 0)
		pShow.Call(n.body.hwnd, 0)
		return
	}
	title, _ := windows.UTF16PtrFromString(w.DraftTitle)
	pSetNoteText.Call(n.title, uintptr(unsafe.Pointer(title)))
	if err := n.body.load(w.DraftBody, w.DraftRich); err != nil {
		w.Error = err.Error()
		// Display the preserved plain body, but don't silently discard the rich
		// record or claim it was saved. Explicit edit/save can recover the text.
		_ = n.body.load(w.DraftBody, "")
	}
	if n.ink != "" && n.paper != "" {
		n.body.colors(n.ink, n.paper)
	}
	ro := uintptr(0)
	if !w.CanWrite() {
		ro = 1
	}
	pSendNote.Call(n.title, 0x00cf, ro, 0)
	pSendNote.Call(n.body.hwnd, 0x00cf, ro, 0)
	h.libraryFormatState()
}
func (h *host) layoutLibraryEditors(title, body model.Rect, ink, paper string) {
	n := &h.notes
	if n.title == 0 || n.body.hwnd == 0 {
		return
	}
	if h.state.NoteSpace.Current == "" || title.W < 1 || body.W < 1 {
		pShow.Call(n.title, 0)
		pShow.Call(n.body.hwnd, 0)
		return
	}
	dpi := uintptr(96)
	if pDPI.Find() == nil {
		if d, _, _ := pDPI.Call(h.hwnd); d > 0 {
			dpi = d
		}
	}
	scale := float64(dpi) / 96
	px := func(v float64) uintptr { return uintptr(math.Round(v * scale)) }
	if n.dpi != dpi || n.titleFont == 0 {
		face, _ := windows.UTF16PtrFromString("Onest")
		font, _, _ := pNoteFont.Call(uintptr(int64(-math.Round(32*scale))), 0, 0, 0, 630, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
		if font != 0 {
			pSendNote.Call(n.title, 0x0030, font, 1)
			if n.titleFont != 0 {
				pNoteDelete.Call(n.titleFont)
			}
			n.titleFont = font
			n.dpi = dpi
			n.titleMinHeight = noteTitleMetrics(n.title, font, scale)
		}
	}
	title, body = ui.AdjustNoteTitleHeight(title, body, n.titleMinHeight)
	for _, q := range []struct {
		hwnd uintptr
		r    model.Rect
	}{{n.title, title}, {n.body.hwnd, body}} {
		pSetWindowPos.Call(q.hwnd, 0, px(q.r.X), px(q.r.Y), px(q.r.W), px(q.r.H), 0x0014|0x0040)
	}
	if n.brush == 0 || n.dark != h.state.Dark {
		if n.brush != 0 {
			pNoteDelete.Call(n.brush)
		}
		n.brush, _, _ = pNoteBrush.Call(noteColor(paper))
		n.dark = h.state.Dark
		n.ink, n.paper = ink, paper
		n.updating = true
		n.body.colors(ink, paper)
		n.updating = false
		pInvalidate.Call(n.title, 0, 1)
	}
}
func (h *host) libraryTitleColor(hdc uintptr, ink, paper string) uintptr {
	n := &h.notes
	pNoteSetTextColor.Call(hdc, noteColor(ink))
	pNoteSetBkColor.Call(hdc, noteColor(paper))
	if n.brush == 0 {
		n.brush, _, _ = pNoteBrush.Call(noteColor(paper))
	}
	return n.brush
}

func nativeTitle(hwnd uintptr) string {
	n, _, _ := pGetNoteLength.Call(hwnd)
	if n > 512 {
		return ""
	}
	b := make([]uint16, int(n)+1)
	pGetNoteText.Call(hwnd, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return windows.UTF16ToString(b)
}
func (h *host) libraryChanged() {
	w := &h.state.NoteSpace
	n := &h.notes
	if n.updating || !w.CanWrite() || n.title == 0 || n.body.hwnd == 0 {
		return
	}
	w.DraftTitle = nativeTitle(n.title)
	w.DraftBody = n.body.plain()
	w.Dirty = true
	w.Status = "Saving changes"
	pSetTimer.Call(h.hwnd, 12, 450, 0)
	h.libraryFormatState()
	h.redraw(h.hwnd)
}
func (h *host) libraryFormatState() {
	w := &h.state.NoteSpace
	if h.notes.body.hwnd == 0 {
		return
	}
	cf := h.notes.body.format()
	active := func(bit uint32) bool { return cf.Mask&bit != 0 && cf.Effects&bit != 0 }
	w.Bold, w.Italic, w.Underline = active(cfmBold), active(cfmItalic), active(cfmUnderline)
	w.Style = "Text"
	if cf.Mask&cfmSize != 0 {
		if cf.Height >= 270 {
			w.Style = "Heading"
		} else if cf.Height >= 240 {
			w.Style = "Subheading"
		}
	}
	pf := h.notes.body.paragraph()
	w.Numbering = 0
	if pf.Mask&pfmNumbering != 0 {
		w.Numbering = pf.Numbering
	}
}
func (h *host) libraryPersist() bool {
	w := &h.state.NoteSpace
	if !w.Ready {
		return false
	}
	if err := model.SaveNoteLibrary(h.notes.path, w.Library); err != nil {
		w.Error = err.Error()
		w.Status = "Not saved"
		return false
	}
	w.Error = ""
	w.Status = "Saved"
	return true
}
func (h *host) librarySave() bool {
	w := &h.state.NoteSpace
	pKillTimer.Call(h.hwnd, 12)
	if !w.Dirty {
		return true
	}
	if !w.CanWrite() {
		return false
	}
	if h.notes.title != 0 {
		w.DraftTitle = nativeTitle(h.notes.title)
	}
	formattingWarning := false
	if h.notes.body.hwnd != 0 {
		w.DraftBody = h.notes.body.plain()
		rtf, err := h.notes.body.readRTF()
		if err != nil {
			// Native serialization must not prevent saving the actual writing.
			// If the body is unchanged keep last verified formatting.
			formattingWarning = true
			if old, ok := w.CurrentNote(); ok && old.Body == w.DraftBody {
				rtf = old.RichText
			} else {
				rtf = ""
			}
		}
		w.DraftRich = rtf
	}
	record, ok := w.CurrentNote()
	if !ok {
		return false
	}
	before := *record
	if err := w.Library.Edit(w.Current, w.DraftTitle, w.DraftBody, w.DraftRich, time.Now()); err != nil {
		w.Error = err.Error()
		w.Status = "Not saved"
		return false
	}
	record.Images = append([][]byte(nil), w.DraftImages...)
	record.Modified = time.Now()
	if !h.libraryPersist() {
		*record = before
		return false
	}
	if formattingWarning {
		w.Status = "Text saved; formatting unavailable"
	}
	w.Dirty = false
	k := h.notes.body.hwnd
	if k != 0 {
		pSendNote.Call(k, 0x00b9, 0, 0)
	}
	return true
}
func (h *host) libraryCloseAllowed() bool {
	if h.librarySave() {
		return true
	}
	if !h.state.NoteSpace.Dirty {
		return true
	}
	msg, _ := windows.UTF16PtrFromString("The note could not be saved. Close and discard unsaved changes?")
	title, _ := windows.UTF16PtrFromString(model.InternalAppTitle("Notes"))
	ret, _, _ := pNoteMessage.Call(h.hwnd, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x00000124)
	return ret == 6
}

func (h *host) libraryAction(action string) bool {
	w := &h.state.NoteSpace
	if !w.Active || !strings.HasPrefix(action, "notes:") {
		return false
	}
	cmd := strings.TrimPrefix(action, "notes:")
	if h.noteFindAction(cmd) {
		return true
	}
	if cmd == "format-menu" || cmd == "sidebar" {
		panel := "Notes format"
		if cmd == "sidebar" {
			panel = "Notes sidebar"
		}
		if h.state.Panel == panel {
			h.state.Panel = ""
			if h.state.Focus == "notes-search" {
				h.state.SetFocus("")
			}
		} else {
			h.state.Panel = panel
		}
		h.redraw(h.hwnd)
		return true
	}
	if cmd == "sort-next" {
		if w.Order == "Name" {
			w.Order = "Modified"
			w.Descending = true
		} else {
			w.Order = "Name"
			w.Descending = false
		}
		w.Scroll = 0
		h.redraw(h.hwnd)
		return true
	}
	if cmd == "theme" {
		h.state.Dark = !h.state.Dark
		h.savePreferences("theme")
		h.redraw(h.hwnd)
		return true
	}
	if cmd == "retry-load" && !w.Ready && !w.Loading {
		h.beginNoteLoad()
		h.redraw(h.hwnd)
		return true
	}
	if !w.Ready {
		return true
	}
	if cmd == "image-open" || cmd == "image-close" || cmd == "image-prev" || cmd == "image-next" || cmd == "image-remove" {
		switch cmd {
		case "image-open":
			w.ImageExpanded = len(w.DraftImages) > 0
		case "image-close":
			w.ImageExpanded = false
		case "image-prev":
			w.ImageIndex = max(0, w.ImageIndex-1)
		case "image-next":
			w.ImageIndex = min(max(0, len(w.DraftImages)-1), w.ImageIndex+1)
		case "image-remove":
			if w.RemoveImage() {
				w.ImageExpanded = false
				h.libraryChanged()
			}
		}
		h.redraw(h.hwnd)
		return true
	}
	if cmd == "save" {
		h.librarySave()
		h.redraw(h.hwnd)
		return true
	}
	if cmd == "new" {
		if !h.librarySave() {
			return true
		}
		id, err := w.Library.NewNote(time.Now())
		if err != nil {
			w.Error = err.Error()
			h.redraw(h.hwnd)
			return true
		}
		w.Query = ""
		w.Filter = "All notes"
		w.Scroll = 0
		w.Select(id)
		w.Status = "New note"
		w.Dirty = true
		h.librarySetEditor()
		h.librarySave()
		pNoteFocus.Call(h.notes.title)
	} else if id, ok := strings.CutPrefix(cmd, "select:"); ok {
		if h.librarySave() && w.Select(id) {
			h.librarySetEditor()
		}
	} else if filter, ok := strings.CutPrefix(cmd, "filter:"); ok {
		if h.librarySave() {
			w.SetFilter(filter)
			h.librarySetEditor()
		}
	} else if order, ok := strings.CutPrefix(cmd, "sort:"); ok {
		if order == "Name" || order == "Created" || order == "Modified" {
			if w.Order == order {
				w.Descending = !w.Descending
			} else {
				w.Order = order
				w.Descending = order != "Name"
			}
			w.Scroll = 0
		}
	} else if cmd == "clear-search" {
		w.Query = ""
		w.Scroll = 0
	} else if cmd == "pin" || cmd == "trash" || cmd == "restore" || cmd == "delete" {
		if !h.librarySave() {
			return true
		}
		record, ok := w.CurrentNote()
		if !ok {
			return true
		}
		id := record.ID
		before := w.Library
		before.Notes = append([]model.LibraryNote(nil), w.Library.Notes...)
		changed := false
		switch cmd {
		case "pin":
			changed = w.Library.Pin(id, !record.Pinned)
		case "trash":
			changed = w.Library.Trash(id, time.Now())
		case "restore":
			changed = w.Library.Restore(id)
		case "delete":
			if record.Trashed.IsZero() {
				return true
			}
			msg, _ := windows.UTF16PtrFromString("Delete this note permanently? This cannot be undone.")
			title, _ := windows.UTF16PtrFromString(model.InternalAppTitle("Notes"))
			result, _, _ := pNoteMessage.Call(h.hwnd, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x00000124)
			if result == 6 {
				changed = w.Library.DeleteTrashed(id)
			}
		}
		if changed {
			if !h.libraryPersist() {
				w.Library = before
				h.redraw(h.hwnd)
				return true
			}
			if cmd != "pin" || w.Filter == "Pinned" {
				w.SetFilter(w.Filter)
				h.librarySetEditor()
			}
		}
	} else if w.CanWrite() {
		r := h.notes.body
		changed := false
		switch cmd {
		case "bold":
			changed = r.toggleFormat(cfmBold)
		case "italic":
			changed = r.toggleFormat(cfmItalic)
		case "underline":
			changed = r.toggleFormat(cfmUnderline)
		case "bullet":
			changed = r.toggleList(1)
		case "numbered":
			changed = r.toggleList(2)
		case "checklist":
			changed = r.checklist()
		default:
			if style, ok := strings.CutPrefix(cmd, "style:"); ok {
				changed = r.style(style)
			}
		}
		if changed {
			h.libraryChanged()
			pNoteFocus.Call(r.hwnd)
		}
	}
	if h.state.Panel != "Notes sidebar" || (!strings.HasPrefix(cmd, "filter:") && !strings.HasPrefix(cmd, "sort:") && cmd != "clear-search") {
		h.state.Panel = ""
		if h.state.Focus == "notes-search" {
			h.state.SetFocus("")
		}
	}
	h.redraw(h.hwnd)
	return true
}
func (h *host) focusNotesSearch() {
	if h.frame.Image != nil && h.frame.Scale > 0 {
		b := h.frame.Image.Bounds()
		if ui.NoteWorkspaceLayout(float64(b.Dx())/h.frame.Scale, float64(b.Dy())/h.frame.Scale).Sidebar.W == 0 {
			h.state.Panel = "Notes sidebar"
		}
	}
	h.state.SetFocus("notes-search")
	h.state.SelectAll()
	pNoteFocus.Call(h.hwnd)
	h.redraw(h.hwnd)
}
func (h *host) libraryKey(m msg) bool {
	if !h.state.NoteSpace.Active || m.Message != 0x0100 {
		return false
	}
	if m.HWND != h.notes.body.hwnd && m.HWND != h.notes.title {
		return false
	}
	if m.WParam == 0x72 && h.state.NoteSpace.FindOpen {
		shift, _, _ := pGetKey.Call(0x10)
		if int16(shift) < 0 {
			return h.libraryAction("notes:find-prev")
		}
		return h.libraryAction("notes:find-next")
	}
	if m.WParam == 0x1b && h.state.NoteSpace.FindOpen {
		return h.libraryAction("notes:find-close")
	}
	ctrl, _, _ := pGetKey.Call(0x11)
	if int16(ctrl) >= 0 {
		return false
	}
	switch m.WParam {
	case 'F':
		return h.libraryAction("notes:find-open")
	case 'K':
		h.focusNotesSearch()
		return true
	case 'N':
		return h.libraryAction("notes:new")
	case 'S':
		return h.libraryAction("notes:save")
	case 'B', 'I', 'U':
		if m.HWND == h.notes.body.hwnd {
			return h.libraryAction(map[uintptr]string{'B': "notes:bold", 'I': "notes:italic", 'U': "notes:underline"}[m.WParam])
		}
	}
	return false
}

var pNoteTextMetrics = gdi32.NewProc("GetTextMetricsW")

// Win32 TEXTMETRICW: 11 LONGs, four WCHARs and five BYTEs, padded to 60.
type noteTextMetric struct {
	Height, Ascent, Descent, InternalLeading, ExternalLeading int32
	Other                                                     [6]int32
	Characters                                                [4]uint16
	Flags                                                     [5]byte
	Padding                                                   [3]byte
}

func noteTitleMetrics(hwnd, font uintptr, scale float64) float64 {
	if hwnd == 0 || font == 0 || scale <= 0 {
		return 0
	}
	dc, _, _ := pGetDC.Call(hwnd)
	if dc == 0 {
		return 0
	}
	defer pReleaseDC.Call(hwnd, dc)
	old, _, _ := pSelectObject.Call(dc, font)
	if old == 0 || old == ^uintptr(0) {
		return 0
	}
	defer pSelectObject.Call(dc, old)
	var metric noteTextMetric
	if n, _, _ := pNoteTextMetrics.Call(dc, uintptr(unsafe.Pointer(&metric))); n == 0 || metric.Height <= 0 {
		return 0
	}
	return math.Ceil(float64(metric.Height+max(0, metric.ExternalLeading))/scale) + 6
}

func (h *host) libraryPasteImage() error {
	im, err := readNoteClipboardImage(h.hwnd)
	if err != nil {
		return err
	}
	if err = h.state.NoteSpace.AddImage(im); err != nil {
		return err
	}
	h.state.NoteSpace.Error = ""
	h.libraryChanged()
	return nil
}

// Import copies into the note library, never overwrite the original file or
// the current note. The existing draft is saved before the transaction.
func (h *host) libraryImportDropped(paths []string, dropErr error) {
	w := &h.state.NoteSpace
	h.state.Status = ""
	if dropErr != nil {
		w.Error = dropErr.Error()
		h.state.Status = w.Error
		return
	}
	if !w.Ready || w.Loading {
		h.state.Status = "Wait for Notes to finish loading"
		return
	}
	if !h.librarySave() {
		return
	}
	for _, p := range paths {
		st, e := localDroppedPath(p)
		if e != nil || st.IsDir() {
			h.state.Status = "Drop regular local text files"
			return
		}
	}
	next, last, e := w.Library.ImportTextNotes(paths, time.Now())
	if e != nil {
		h.state.Status = e.Error()
		return
	}
	if e = model.SaveNoteLibrary(h.notes.path, next); e != nil {
		w.Error = e.Error()
		h.state.Status = "Import could not be saved"
		return
	}
	w.Library = next
	w.Filter = "All notes"
	w.Query = ""
	w.Scroll = 0
	w.Select(last)
	w.Error = ""
	w.Status = "Imported and saved"
	h.librarySetEditor()
	pNoteFocus.Call(h.notes.body.hwnd)
}
