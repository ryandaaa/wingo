//go:build windows

package native

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/assets"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// System RichEdit supplies native Unicode/IME, selection, caret, undo and
// real character/paragraph formatting; the surrounding Bloom UI stays Go.
// ABI reference: Microsoft Richedit.h CHARFORMAT2W, PARAFORMAT2, EDITSTREAM.
var msftedit = windows.NewLazySystemDLL("msftedit.dll")
var noteAddFont = gdi32.NewProc("AddFontMemResourceEx")
var noteRemoveFont = gdi32.NewProc("RemoveFontMemResourceEx")

const (
	emExGetSel           = 0x0434
	emExLimitText        = 0x0435
	emExSetSel           = 0x0437
	emGetCharFormat      = 0x043a
	emGetParaFormat      = 0x043d
	emSetBackgroundColor = 0x0443
	emSetCharFormat      = 0x0444
	emSetEventMask       = 0x0445
	emSetParaFormat      = 0x0447
	emStreamIn           = 0x0449
	emStreamOut          = 0x044a
	emGetTextEx          = 0x045e
	emGetTextLengthEx    = 0x045f
	emAutoURLDetect      = 0x045b
	richSelectionFlag    = 1
	richAllFlag          = 4
	richRTF              = 2
	cfmBold              = 1
	cfmItalic            = 2
	cfmUnderline         = 4
	cfmStrike            = 8
	cfmColor             = 0x40000000
	cfmSize              = 0x80000000
	cfmFace              = 0x20000000
	pfmStartIndent       = 1
	pfmOffset            = 4
	pfmNumbering         = 0x20
	pfmNumberStart       = 0x8000
	pfmNumberStyle       = 0x2000
	pfmNumberTab         = 0x4000
)

type richCharFormat struct {
	Size, Mask, Effects                        uint32
	Height, Offset                             int32
	Color                                      uint32
	Charset, Pitch                             byte
	Face                                       [32]uint16
	Weight                                     uint16
	Spacing                                    int16
	BackColor, LCID, Reserved                  uint32
	Style                                      int16
	Kerning                                    uint16
	Underline, Animation, Author, ReservedByte byte
}
type richParaFormat struct {
	Size, Mask                                                                                          uint32
	Numbering, Effects                                                                                  uint16
	StartIndent, RightIndent, Offset                                                                    int32
	Alignment, TabCount                                                                                 int16
	Tabs                                                                                                [32]int32
	SpaceBefore, SpaceAfter, LineSpacing                                                                int32
	Style                                                                                               int16
	LineSpacingRule, Outline                                                                            byte
	ShadingWeight, ShadingStyle, NumberStart, NumberStyle, NumberTab, BorderSpace, BorderWidth, Borders uint16
}
type richRange struct{ A, B int32 }

// Richedit.h uses pack(4), including pointer-bearing structures. A plain
// Go uintptr would align the callback and GETTEXTEX pointers to 8 bytes,
// producing a wrong layout on x64. Store packed pointers as DWORDs instead.
type richPackedPointer [unsafe.Sizeof(uintptr(0)) / 4]uint32

func packRichPointer(v uintptr) richPackedPointer {
	var p richPackedPointer
	for i := range p {
		p[i] = uint32(v >> (32 * i))
	}
	return p
}

type richGetText struct {
	Bytes, Flags, CodePage       uint32
	DefaultChar, UsedDefaultChar richPackedPointer
}
type richGetLength struct{ Flags, CodePage uint32 }
type richEditStream struct {
	Cookie   richPackedPointer
	Error    uint32
	Callback richPackedPointer
}

type richNoteBody struct {
	hwnd  uintptr
	fonts []uintptr
}

func createRichNoteBody(parent uintptr, childID uintptr) (richNoteBody, error) {
	if err := msftedit.Load(); err != nil {
		return richNoteBody{}, fmt.Errorf("Native rich text editor unavailable: %w", err)
	}
	r := richNoteBody{}
	for _, name := range []string{"Onest-400.ttf", "Onest-630.ttf", "Onest-700.ttf"} {
		data, err := assets.FS.ReadFile(name)
		if err != nil || len(data) == 0 {
			continue
		}
		var added uint32
		h, _, _ := noteAddFont.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, uintptr(unsafe.Pointer(&added)))
		runtime.KeepAlive(data)
		if h != 0 {
			r.fonts = append(r.fonts, h)
		}
	}
	class, _ := windows.UTF16PtrFromString("RICHEDIT50W")
	// Native notes are wrapped paragraphs; no WebView/HTML renderer.
	style := uintptr(0x40000000 | 0x10000000 | 0x00200000 | 0x00000004 | 0x00000008 | 0x00000040 | 0x00000100 | 0x00001000)
	hwnd, _, err := pCreate.Call(0, uintptr(unsafe.Pointer(class)), 0, style, 0, 0, 1, 1, parent, childID, 0, 0)
	if hwnd == 0 {
		r.close()
		return richNoteBody{}, fmt.Errorf("Create native RichEdit: %w", err)
	}
	r.hwnd = hwnd
	pSendNote.Call(hwnd, emExLimitText, 0, model.MaxNoteBytes)
	pSendNote.Call(hwnd, emSetEventMask, 0, 0x00080001) // ENM_SELCHANGE | ENM_CHANGE
	pSendNote.Call(hwnd, emAutoURLDetect, 0, 0)
	r.setDefaultFont()
	return r, nil
}
func (r *richNoteBody) close() {
	for _, h := range r.fonts {
		noteRemoveFont.Call(h)
	}
	r.fonts = nil
}
func (r richNoteBody) setDefaultFont() {
	if r.hwnd == 0 {
		return
	}
	cf := richCharFormat{Size: uint32(unsafe.Sizeof(richCharFormat{})), Mask: cfmFace | cfmSize, Height: 225}
	copy(cf.Face[:], utf16.Encode([]rune("Onest")))
	pSendNote.Call(r.hwnd, emSetCharFormat, 0, uintptr(unsafe.Pointer(&cf)))
}
func (r richNoteBody) colors(ink, paper string) {
	if r.hwnd == 0 {
		return
	}
	pSendNote.Call(r.hwnd, emSetBackgroundColor, 0, noteColor(paper))
	sel := r.selection()
	cf := richCharFormat{Size: uint32(unsafe.Sizeof(richCharFormat{})), Mask: cfmColor, Color: uint32(noteColor(ink))}
	// Preserves font weight, heading size, lists and selection. The same note
	// stays readable when switching theme; color is not a document format tool.
	pSendNote.Call(r.hwnd, emSetCharFormat, richAllFlag, uintptr(unsafe.Pointer(&cf)))
	r.selectRange(sel)
	pSendNote.Call(r.hwnd, emSetCharFormat, 0, uintptr(unsafe.Pointer(&cf)))
}
func (r richNoteBody) selection() richRange {
	var q richRange
	if r.hwnd != 0 {
		pSendNote.Call(r.hwnd, emExGetSel, 0, uintptr(unsafe.Pointer(&q)))
	}
	return q
}
func (r richNoteBody) selectRange(sel richRange) {
	if r.hwnd != 0 {
		pSendNote.Call(r.hwnd, emExSetSel, 0, uintptr(unsafe.Pointer(&sel)))
	}
}
func (r richNoteBody) format() richCharFormat {
	q := richCharFormat{Size: uint32(unsafe.Sizeof(richCharFormat{}))}
	if r.hwnd != 0 {
		pSendNote.Call(r.hwnd, emGetCharFormat, richSelectionFlag, uintptr(unsafe.Pointer(&q)))
	}
	return q
}
func (r richNoteBody) paragraph() richParaFormat {
	q := richParaFormat{Size: uint32(unsafe.Sizeof(richParaFormat{}))}
	if r.hwnd != 0 {
		pSendNote.Call(r.hwnd, emGetParaFormat, 0, uintptr(unsafe.Pointer(&q)))
	}
	return q
}
func (r richNoteBody) toggleFormat(bit uint32) bool {
	if r.hwnd == 0 || (bit != cfmBold && bit != cfmItalic && bit != cfmUnderline) {
		return false
	}
	prev := r.format()
	cf := richCharFormat{Size: uint32(unsafe.Sizeof(richCharFormat{})), Mask: bit, Effects: bit}
	if prev.Mask&bit != 0 && prev.Effects&bit != 0 {
		cf.Effects = 0
	}
	n, _, _ := pSendNote.Call(r.hwnd, emSetCharFormat, richSelectionFlag, uintptr(unsafe.Pointer(&cf)))
	return n != 0
}
func (r richNoteBody) style(name string) bool {
	if r.hwnd == 0 {
		return false
	}
	cf := richCharFormat{Size: uint32(unsafe.Sizeof(richCharFormat{})), Mask: cfmSize | cfmBold | cfmItalic, Height: 225}
	switch name {
	case "Text":
	case "Quote":
		cf.Mask |= cfmItalic
		cf.Effects = cfmItalic
	case "Heading", "Heading 1":
		cf.Height = 270
		cf.Effects = cfmBold
	case "Subheading", "Heading 2":
		cf.Height = 240
		cf.Effects = cfmBold
	default:
		return false
	}
	prev := r.selection()
	if prev.A == prev.B {
		units := r.textUnits()
		a := max(0, min(int(prev.A), len(units)))
		b := a
		for a > 0 && units[a-1] != '\r' && units[a-1] != '\n' {
			a--
		}
		for b < len(units) && units[b] != '\r' && units[b] != '\n' {
			b++
		}
		if b > a {
			r.selectRange(richRange{int32(a), int32(b)})
		}
	}
	n, _, _ := pSendNote.Call(r.hwnd, emSetCharFormat, richSelectionFlag, uintptr(unsafe.Pointer(&cf)))
	if prev.A == prev.B {
		r.selectRange(prev)
	}
	return n != 0
}
func (r richNoteBody) toggleList(kind uint16) bool {
	if r.hwnd == 0 || (kind != 1 && kind != 2) {
		return false
	}
	original := r.selection()
	defer r.selectRange(original)
	units := r.readTextUnits(4) // GT_RAWTEXT retains explicit soft breaks and UTF-16 positions.
	if original.B > int32(len(units)) {
		return false
	}
	plan := model.PlanNoteList(units, original.A, original.B)
	r.selectRange(richRange{plan.Start, plan.End})
	prev := r.paragraph()
	removing := prev.Mask&pfmNumbering != 0 && prev.Numbering == kind && len(plan.SoftBreaks) == 0
	if !removing {
		// Work backwards, replacing only explicit line separators with hard
		// paragraph breaks. No content characters, formatting runs or wrapped
		// visual lines are rewritten.
		for i := len(plan.SoftBreaks) - 1; i >= 0; i-- {
			pos := plan.SoftBreaks[i]
			r.selectRange(richRange{pos, pos + 1})
			r.replaceSelection("\r")
		}
		if len(plan.SoftBreaks) > 0 {
			after := r.readTextUnits(4)
			if len(after) != len(units) {
				return false
			}
			for _, pos := range plan.SoftBreaks {
				if int(pos) >= len(after) || after[pos] != '\r' {
					return false
				}
			}
		}
		// RichEdit can inherit a bold marker from a heading's paragraph
		// terminator or a previously formatted break. Normalize only the
		// selected paragraph marks, not any visible text characters.
		cf := richCharFormat{Size: uint32(unsafe.Sizeof(richCharFormat{})), Mask: cfmBold}
		for _, pos := range plan.ParagraphMarks {
			r.selectRange(richRange{pos, pos + 1})
			pSendNote.Call(r.hwnd, emSetCharFormat, richSelectionFlag, uintptr(unsafe.Pointer(&cf)))
		}
	}
	r.selectRange(richRange{plan.Start, plan.End})
	q := richParaFormat{Size: uint32(unsafe.Sizeof(richParaFormat{})), Mask: pfmNumbering | pfmStartIndent | pfmOffset | pfmNumberStart | pfmNumberStyle | pfmNumberTab, Numbering: kind, StartIndent: 360, Offset: -240, NumberStart: 1, NumberStyle: 0x200, NumberTab: 360}
	if removing {
		q.Numbering = 0
		q.StartIndent = 0
		q.Offset = 0
	}
	n, _, _ := pSendNote.Call(r.hwnd, emSetParaFormat, 0, uintptr(unsafe.Pointer(&q)))
	return n != 0
}
func (r richNoteBody) textUnits() []uint16 { return r.readTextUnits(0) }
func (r richNoteBody) readTextUnits(flags uint32) []uint16 {
	if r.hwnd == 0 {
		return nil
	}
	lenReq := richGetLength{Flags: 2 | 8, CodePage: 1200}
	n, _, _ := pSendNote.Call(r.hwnd, emGetTextLengthEx, uintptr(unsafe.Pointer(&lenReq)), 0)
	if n > model.MaxNoteBytes {
		return nil
	}
	buf := make([]uint16, int(n)+2)
	req := richGetText{Bytes: uint32(len(buf) * 2), Flags: flags, CodePage: 1200}
	got, _, _ := pSendNote.Call(r.hwnd, emGetTextEx, uintptr(unsafe.Pointer(&req)), uintptr(unsafe.Pointer(&buf[0])))
	if got > uintptr(len(buf)-1) {
		return nil
	}
	return buf[:got]
}
func (r richNoteBody) plain() string {
	text := string(utf16.Decode(r.textUnits()))
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}
func (r richNoteBody) replaceSelection(text string) {
	p, err := windows.UTF16PtrFromString(text)
	if err == nil {
		pSendNote.Call(r.hwnd, 0x00c2, 1, uintptr(unsafe.Pointer(p)))
		runtime.KeepAlive(p)
	}
}

// The checklist is meaningful Unicode text, not native embedded objects.
// Toolbar click applies/removes check markers to selected logical paragraphs.
func (r richNoteBody) checklist() bool {
	if r.hwnd == 0 {
		return false
	}
	units := r.textUnits()
	sel := r.selection()
	a := max(0, min(int(sel.A), len(units)))
	b := max(a, min(int(sel.B), len(units)))
	for a > 0 && units[a-1] != '\r' && units[a-1] != '\n' {
		a--
	}
	starts := []int{a}
	for i := a; i < b && i < len(units); i++ {
		if (units[i] == '\r' || units[i] == '\n') && i+1 < b {
			starts = append(starts, i+1)
		}
	}
	marked := func(i int) bool {
		return i+1 < len(units) && (units[i] == 0x2610 || units[i] == 0x2611) && units[i+1] == ' '
	}
	all := true
	for _, i := range starts {
		if !marked(i) {
			all = false
			break
		}
	}
	delta := 0
	for i := len(starts) - 1; i >= 0; i-- {
		pos := starts[i]
		if all {
			r.selectRange(richRange{int32(pos), int32(pos + 2)})
			r.replaceSelection("")
			delta -= 2
		} else if !marked(pos) {
			r.selectRange(richRange{int32(pos), int32(pos)})
			r.replaceSelection("☐ ")
			delta += 2
		}
	}
	r.selectRange(richRange{int32(max(0, a)), int32(max(a, b+delta))})
	return true
}
func (r richNoteBody) toggleCheckAt(pos int) bool {
	units := r.textUnits()
	if pos < 0 || pos >= len(units) || pos+1 >= len(units) || units[pos+1] != ' ' || (pos > 0 && units[pos-1] != '\r' && units[pos-1] != '\n') {
		return false
	}
	var replacement string
	switch units[pos] {
	case 0x2610:
		replacement = "☑"
	case 0x2611:
		replacement = "☐"
	default:
		return false
	}
	old := r.selection()
	r.selectRange(richRange{int32(pos), int32(pos + 1)})
	r.replaceSelection(replacement)
	end := pos + 2
	for end < len(units) && units[end] != '\r' && units[end] != '\n' {
		end++
	}
	if end > pos+2 {
		r.selectRange(richRange{int32(pos + 2), int32(end)})
		cf := richCharFormat{Size: uint32(unsafe.Sizeof(richCharFormat{})), Mask: cfmStrike}
		if replacement == "☑" {
			cf.Effects = cfmStrike
		}
		pSendNote.Call(r.hwnd, emSetCharFormat, richSelectionFlag, uintptr(unsafe.Pointer(&cf)))
	}
	r.selectRange(old)
	return true
}

// Stream callbacks are synchronous SendMessage invocations. The cookie is
// an integer, never a retained Go pointer. The Windows callback may read
// only the bounded editor-owned byte stream.
type richStreamBuffer struct {
	reading bool
	data    []byte
	offset  int
	err     bool
}

var richStreamID atomic.Uint64
var richStreams = struct {
	sync.Mutex
	buffers map[uintptr]*richStreamBuffer
}{buffers: map[uintptr]*richStreamBuffer{}}
var richStreamProc = syscall.NewCallback(func(cookie, buf, count, written uintptr) uintptr {
	richStreams.Lock()
	defer richStreams.Unlock()
	s := richStreams.buffers[cookie]
	if s == nil || written == 0 || buf == 0 || count > 1<<20 {
		return 1
	}
	out := (*int32)(unsafe.Pointer(written))
	*out = 0
	dst := unsafe.Slice((*byte)(unsafe.Pointer(buf)), int(count))
	if s.reading {
		n := copy(dst, s.data[s.offset:])
		s.offset += n
		*out = int32(n)
		return 0
	}
	if len(s.data)+int(count) > model.MaxRichNoteBytes {
		s.err = true
		return 1
	}
	s.data = append(s.data, dst...)
	*out = int32(count)
	return 0
})

func (r richNoteBody) stream(message uintptr, s *richStreamBuffer) error {
	if r.hwnd == 0 {
		return errors.New("Rich editor unavailable")
	}
	id := uintptr(richStreamID.Add(1))
	richStreams.Lock()
	richStreams.buffers[id] = s
	richStreams.Unlock()
	defer func() { richStreams.Lock(); delete(richStreams.buffers, id); richStreams.Unlock() }()
	st := richEditStream{Cookie: packRichPointer(id), Callback: packRichPointer(richStreamProc)}
	pSendNote.Call(r.hwnd, message, richRTF, uintptr(unsafe.Pointer(&st)))
	runtime.KeepAlive(st)
	if st.Error != 0 || s.err {
		return errors.New("Could not transfer bounded rich note")
	}
	return nil
}
func (r richNoteBody) readRTF() (string, error) {
	b := &richStreamBuffer{}
	if err := r.stream(emStreamOut, b); err != nil {
		return "", err
	}
	s, ok := model.NormalizeNativeNoteRTF(b.data)
	if !ok {
		return "", errors.New("Unsupported rich document content")
	}
	return s, nil
}
func (r richNoteBody) load(text, rtf string) error {
	if r.hwnd == 0 {
		return errors.New("Rich editor unavailable")
	}
	if !model.NoteRichTextSafe(rtf) {
		return errors.New("Invalid rich note")
	}
	if rtf != "" {
		if err := r.stream(emStreamIn, &richStreamBuffer{reading: true, data: []byte(rtf)}); err != nil {
			return err
		}
	} else {
		v, err := windows.UTF16PtrFromString(strings.ReplaceAll(text, "\n", "\r\n"))
		if err != nil {
			return err
		}
		pSetNoteText.Call(r.hwnd, uintptr(unsafe.Pointer(v)))
		runtime.KeepAlive(v)
	}
	pSendNote.Call(r.hwnd, 0x00cd, 0, 0)
	pSendNote.Call(r.hwnd, 0x00b9, 0, 0)
	r.selectRange(richRange{})
	return nil
}
