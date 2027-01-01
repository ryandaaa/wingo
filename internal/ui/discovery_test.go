package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestAppDiscoveryDoesNotOfferFalseEmptyAction(t *testing.T) {
	s := model.New(t.TempDir())
	s.Panel = "Search"
	s.NativeMode = true
	s.Query = "unknown-xyz"
	s.AppsLoading = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	for _, hit := range f.Hits {
		if hit.Action == "clear:search" {
			t.Fatal("premature empty result while apps loading")
		}
	}
	s.AppsLoading = false
	f = e.Render(s, 1366, 768, 1)
	for _, hit := range f.Hits {
		if hit.Action == "clear:search" {
			return
		}
	}
	t.Fatal("real empty state did not return after discovery")
}

func TestIndexCancelAndRebuildVisible(t *testing.T) {
	s := model.New(t.TempDir())
	s.NativeMode = true
	s.Explorer.Async = true
	s.Panel = "Search"
	s.Query = "read"
	s.IndexLoading = true
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	has := func(action string) bool {
		f := e.Render(s, 800, 600, 1)
		for _, h := range f.Hits {
			if h.Action == action {
				return true
			}
		}
		return false
	}
	if !has("index:cancel") {
		t.Fatal("cancel missing")
	}
	s.IndexCancelRequested = true
	if has("index:cancel") {
		t.Fatal("duplicate cancel")
	}
	s.IndexLoading = false
	s.IndexCancelRequested = false
	s.IndexStatus = "Index canceled"
	if !has("index:build") {
		t.Fatal("rebuild missing")
	}
}
