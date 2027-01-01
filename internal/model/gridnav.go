package model

// Grid scrolling is row-aligned so scrolling or pressing an arrow never
// changes a file's horizontal column merely because a preceding row moved.
func GridOffset(count, columns, rows, offset int) (int, int) {
	columns = max(1, columns)
	rows = max(1, rows)
	totalRows := (max(0, count) + columns - 1) / columns
	limit := max(0, totalRows-rows) * columns
	return max(0, min(limit, max(0, offset)/columns*columns)), limit
}
func GridReveal(count, columns, rows, offset, selected int) int {
	if count <= 0 || selected < 0 || selected >= count {
		return 0
	}
	columns = max(1, columns)
	rows = max(1, rows)
	start, limit := GridOffset(count, columns, rows, offset)
	firstRow := start / columns
	selRow := selected / columns
	if selRow < firstRow {
		firstRow = selRow
	} else if selRow >= firstRow+rows {
		firstRow = selRow - rows + 1
	}
	return max(0, min(limit, firstRow*columns))
}
func (e *Explorer) AlignSelectedGrid(visible, columns int) {
	if e.FindLocked || columns < 1 {
		return
	}
	t := e.Tab()
	entries, err := e.Read(t.Current.Path, t.Query)
	if err != nil || len(entries) == 0 {
		return
	}
	rows := max(1, (visible+columns-1)/columns)
	for i, entry := range entries {
		if entry.Path == t.Current.Selected {
			t.Current.Scroll = GridReveal(len(entries), columns, rows, t.Current.Scroll, i)
			return
		}
	}
	t.Current.Scroll, _ = GridOffset(len(entries), columns, rows, t.Current.Scroll)
}
