package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
	"testing"
)

func TestFolderFindReadOnlyResultsAndActions(t *testing.T) {
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Explorer.Async = true
	s.Window = "Files"
	s.Explorer.Jump(s.Explorer.Root)
	s.Explorer.Tab().Query = "report"
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	has := func(action string) bool {
		f := e.Render(s, 1000, 700, 1)
		for _, h := range f.Hits {
			if h.Action == action {
				return true
			}
		}
		return false
	}
	if !has("folderfind:begin") {
		t.Fatal("search subfolders unavailable")
	}
	k, ok := s.BeginFolderFind()
	if !ok || !has("folderfind:close") || has("newfolder") || has("sort") || has("detail") || has("fileop:delete") {
		t.Fatal("unsafe loading controls")
	}
	p := filepath.Join(s.Explorer.Root, "sub", "report.pdf")
	if !s.ApplyFolderFind(k, []model.IndexEntry{{Name: "report.pdf", Path: p}}, model.IndexProgress{Indexed: 10}, false, "") {
		t.Fatal("apply")
	}
	if !has("folderfind:select:" + p) {
		t.Fatal("selection action unavailable")
	}
	s.EndFolderFind()
	if has("folderfind:select:"+p) || !has("newfolder") {
		t.Fatal("stale results or controls")
	}
}
