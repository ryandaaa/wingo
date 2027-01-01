package model

// NoteListPlan uses RichEdit UTF-16 document positions, not visual wrapping.
// Explicit soft breaks inside a selected range must become paragraph breaks
// when the user asks for a list, so each selected logical line gets a marker.
type NoteListPlan struct {
	Start, End     int32
	SoftBreaks     []int32
	ParagraphMarks []int32
}

func noteSoftBreak(v uint16) bool { return v == 0x0b || v == 0x2028 || v == '\n' }
func noteLineBreak(v uint16) bool { return v == '\r' || noteSoftBreak(v) }
func PlanNoteList(units []uint16, a, b int32) NoteListPlan {
	n := int32(len(units))
	a = max(0, min(a, n))
	b = max(a, min(b, n))
	if a == b {
		// A caret-only action formats the containing paragraph; do not alter
		// intentionally inserted soft breaks without a selected line range.
		lo, hi := a, b
		for lo > 0 && units[lo-1] != '\r' {
			lo--
		}
		for hi < n && units[hi] != '\r' {
			hi++
		}
		p := NoteListPlan{Start: lo, End: hi}
		if hi < n {
			p.ParagraphMarks = []int32{hi}
		}
		return p
	}
	lo := a
	for lo > 0 && !noteLineBreak(units[lo-1]) {
		lo--
	}
	hi := b - 1
	// Selection ending exactly after a separator excludes the next line.
	for hi < n && !noteLineBreak(units[hi]) {
		hi++
	}
	p := NoteListPlan{Start: lo, End: hi}
	// Split selected logical lines from surrounding unselected text when
	// the boundary itself was an explicit soft line break.
	if lo > 0 && noteSoftBreak(units[lo-1]) && (lo < 2 || units[lo-2] != '\r') {
		p.SoftBreaks = append(p.SoftBreaks, lo-1)
	}
	for i := lo; i < hi; i++ {
		if noteSoftBreak(units[i]) && (i == 0 || units[i-1] != '\r') {
			p.SoftBreaks = append(p.SoftBreaks, i)
			p.ParagraphMarks = append(p.ParagraphMarks, i)
		}
		if units[i] == '\r' {
			p.ParagraphMarks = append(p.ParagraphMarks, i)
		}
	}
	if hi < n {
		if noteSoftBreak(units[hi]) && (hi == 0 || units[hi-1] != '\r') {
			p.SoftBreaks = append(p.SoftBreaks, hi)
		}
		p.ParagraphMarks = append(p.ParagraphMarks, hi)
	}
	return p
}
