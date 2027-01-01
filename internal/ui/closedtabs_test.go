package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
	"testing"
)

func TestReopenClosedTabContextTarget(t *testing.T) {
	s := model.New(t.TempDir())
	s.Window = "Files"
	s.Explorer.Jump(filepath.Join(s.Explorer.Root, "a"))
	s.Explorer.NewTab()
	s.Explorer.Jump(filepath.Join(s.Explorer.Root, "b"))
	s.Explorer.CloseTab(1)
	s.Context("newtab", 300, 85)
	if len(s.Menu.Items) != 1 || s.Menu.Items[0].Action != "reopentab" {
		t.Fatal(s.Menu)
	}
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1000, 700, 1)
	for _, hit := range f.Hits {
		if hit.Action == "menu:reopentab" {
			return
		}
	}
	t.Fatal("no reopen menu hit")
}
