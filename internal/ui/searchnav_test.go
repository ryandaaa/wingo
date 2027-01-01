package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestSearchKeyboardScrollActionVisible(t *testing.T) {
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Explorer.Async = true
	s.Explorer.ReadOnly = true
	s.Panel = "Start"
	s.Query = "app"
	s.SetFocus("search")
	s.Apps = nil
	for i := 0; i < 12; i++ {
		s.Apps = append(s.Apps, model.App{Name: fmt.Sprintf("App %02d", i)})
	}
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	frame := e.Render(s, 1366, 768, 1)
	count := 0
	for _, h := range frame.Hits {
		if _, ok := s.ResolveSearchRow(h.Action); ok {
			count++
		}
	}
	if count < 2 {
		t.Fatal("not enough rows", count)
	}
	for i := 0; i < 10; i++ {
		s.StepSearch(1, count)
	}
	action := s.SearchSelection(s.SearchRows(), false)
	frame = e.Render(s, 1366, 768, 1)
	for _, h := range frame.Hits {
		if h.Action == action {
			return
		}
	}
	t.Fatal("selected row did not scroll into viewport", s.PanelScroll)
}
