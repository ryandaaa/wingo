package model

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestClosedTabsReopenAtOriginalPositionAndKeepView(t *testing.T) {
	e := NewExplorer(t.TempDir())
	a, b, c := filepath.Join(e.Root, "a"), filepath.Join(e.Root, "b"), filepath.Join(e.Root, "c")
	e.Jump(a)
	e.NewTab()
	e.Jump(b)
	e.Go(filepath.Join(b, "nested"))
	e.Tab().Query = "report"
	e.Tab().View = Details
	e.Tab().Current.Scroll = 9
	e.Tab().SortColumn = "Size"
	e.Tab().Descending = true
	e.Select(filepath.Join(e.Tab().Current.Path, "report.txt"))
	e.NewTab()
	e.Jump(c)
	e.CloseTab(1)
	if !e.HasClosedTabs() || len(e.Tabs) != 2 || e.Active != 1 {
		t.Fatal(e.Active, e.Tabs)
	}
	if !e.ReopenClosedTab() || e.Active != 1 || len(e.Tabs) != 3 {
		t.Fatal("reopen")
	}
	got := e.Tab()
	if got.Current.Path != filepath.Join(b, "nested") || got.Query != "report" || got.View != Details || got.Current.Scroll != 9 || got.SortColumn != "Size" || !got.Descending || got.Current.Selected != "" || len(got.Multi) > 0 {
		t.Fatal(got)
	}
	e.Back()
	if e.Tab().Current.Path != b {
		t.Fatal("lost history", e.Tab())
	}
	if e.HasClosedTabs() {
		t.Fatal("reopened tab retained")
	}
}
func TestClosedTabStackBoundAndRootGuard(t *testing.T) {
	e := NewExplorer(t.TempDir())
	for i := 0; i < 12; i++ {
		e.NewTab()
		e.Jump(filepath.Join(e.Root, fmt.Sprint(i)))
		e.CloseTab(e.Active)
	}
	if len(e.closedTabs) != 10 {
		t.Fatal(len(e.closedTabs))
	}
	for i := 11; i >= 2; i-- {
		if !e.ReopenClosedTab() || filepath.Base(e.Tab().Current.Path) != fmt.Sprint(i) {
			t.Fatal(i, e.Tab())
		}
	}
	if e.ReopenClosedTab() {
		t.Fatal("more than 10")
	}
	e.CloseTab(e.Active)
	e.Root = t.TempDir()
	if e.ReopenClosedTab() {
		t.Fatal("old root restored")
	}
}

func TestFileSelectionUsesActualViewport(t *testing.T) {
	e := NewExplorer(t.TempDir())
	e.Jump(e.Root)
	for i := 0; i < 12; i++ {
		if err := os.WriteFile(filepath.Join(e.Root, fmt.Sprintf("item-%02d.txt", i)), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if got := e.StepSelectionVisible(3, 3); filepath.Base(got) != "item-00.txt" {
		t.Fatal(got)
	}
	if got := e.StepSelectionVisible(3, 3); filepath.Base(got) != "item-03.txt" || e.Tab().Current.Scroll != 1 {
		t.Fatal(got, e.Tab().Current.Scroll)
	}
	if got := e.SelectBoundary(true, 3); filepath.Base(got) != "item-11.txt" || e.Tab().Current.Scroll != 9 {
		t.Fatal(got, e.Tab().Current.Scroll)
	}
	if got := e.SelectBoundary(false, 3); filepath.Base(got) != "item-00.txt" || e.Tab().Current.Scroll != 0 {
		t.Fatal(got, e.Tab().Current.Scroll)
	}
	e.FindLocked = true
	if got := e.StepSelectionVisible(1, 3); got != "" {
		t.Fatal("locked selection", got)
	}
}
