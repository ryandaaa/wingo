package model

// ColumnDepth refers to the active, unfiltered file-navigation trail rather
// than absolute path depth: jumping directly to a folder starts a new trail.
func (e *Explorer) ColumnDepth() int {
	t := e.Tab()
	if t.View != Columns || t.Special != "" || t.Query != "" || t.Current.Path == "" || e.FindLocked {
		return 0
	}
	return max(1, len(t.Trail))
}

// Once three columns are available, keep the entire file workspace for them.
// Details can still be opened explicitly as a temporary inspection page.
func (e *Explorer) ColumnDetailPage() bool {
	return e.ColumnDepth() >= 3 && e.columnInspectorPath != "" &&
		e.columnInspectorPath == e.Tab().Current.Path && e.columnInspectorTab == e.Active
}
func (e *Explorer) DetailsVisible() bool {
	if e.ColumnDepth() >= 3 {
		return e.ColumnDetailPage()
	}
	return e.Detail
}
func (e *Explorer) OpenDetails() {
	if e.ColumnDepth() >= 3 {
		e.columnInspectorPath, e.columnInspectorTab = e.Tab().Current.Path, e.Active
		return
	}
	e.columnInspectorPath = ""
	e.Detail = true
}
func (e *Explorer) CloseDetails() {
	if e.ColumnDepth() >= 3 {
		e.columnInspectorPath = ""
		return
	}
	e.columnInspectorPath = ""
	e.Detail = false
}
func (e *Explorer) ToggleDetails() {
	if e.DetailsVisible() {
		e.CloseDetails()
	} else {
		e.OpenDetails()
	}
}
