package model

// A session-only stack. Never persist closed folders to disk.
type ClosedTab struct {
	Index int
	Root  string
	Tab   Tab
}

const closedTabLimit = 10

func cloneSnapshot(v Snapshot) Snapshot {
	v.Trail = append([]Location(nil), v.Trail...)
	v.Multi = append([]string(nil), v.Multi...)
	return v
}
func cloneTab(t Tab) Tab {
	t.Trail = append([]Location(nil), t.Trail...)
	t.Multi = nil
	t.Anchor = ""
	t.Current.Selected = "" // a reopened view must not restore destructive selection
	clone := func(v []Snapshot) []Snapshot {
		if len(v) > 100 {
			v = v[len(v)-100:]
		}
		result := make([]Snapshot, len(v))
		for i, x := range v {
			result[i] = cloneSnapshot(x)
		}
		return result
	}
	t.Back = clone(t.Back)
	t.Forward = clone(t.Forward)
	return t
}
func (e *Explorer) rememberClosed(i int) {
	t := e.Tabs[i]
	if len(e.Tabs) == 1 && t.Current.Path == "" && t.Special == "" && len(t.Back) == 0 && len(t.Forward) == 0 {
		return
	}
	if len(e.closedTabs) >= closedTabLimit {
		copy(e.closedTabs, e.closedTabs[1:])
		e.closedTabs = e.closedTabs[:closedTabLimit-1]
	}
	e.closedTabs = append(e.closedTabs, ClosedTab{i, e.Root, cloneTab(t)})
}
func (e *Explorer) HasClosedTabs() bool { return len(e.closedTabs) > 0 }
func (e *Explorer) ReopenClosedTab() bool {
	e.ResetTypeahead()
	if len(e.Tabs) >= 128 {
		return false
	}
	for len(e.closedTabs) > 0 {
		n := len(e.closedTabs) - 1
		closed := e.closedTabs[n]
		e.closedTabs[n] = ClosedTab{}
		e.closedTabs = e.closedTabs[:n]
		if closed.Root != e.Root || (closed.Tab.Current.Path != "" && !Inside(e.Root, closed.Tab.Current.Path)) {
			continue
		}
		at := max(0, min(closed.Index, len(e.Tabs)))
		e.Tabs = append(e.Tabs, Tab{})
		copy(e.Tabs[at+1:], e.Tabs[at:])
		e.Tabs[at] = closed.Tab
		e.Active = at
		e.revealTab()
		return true
	}
	return false
}
