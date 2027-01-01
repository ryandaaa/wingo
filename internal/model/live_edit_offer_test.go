package model

import (
	"path/filepath"
	"testing"
)

func TestLiveEditOfferOnlyOnReadOnlyRealFolder(t *testing.T) {
	root := t.TempDir()
	s := New(root)
	e := &s.Explorer
	e.Jump(root)
	if e.CanEnableLiveEdit() {
		t.Fatal("sandbox offer")
	}
	e.ReadOnly = true
	if !e.CanEnableLiveEdit() {
		t.Fatal("real read-only folder offer missing")
	}
	e.LiveEdit = true
	if e.CanEnableLiveEdit() {
		t.Fatal("already editable")
	}
	e.LiveEdit = false
	e.FindLocked = true
	if e.CanEnableLiveEdit() {
		t.Fatal("find locked")
	}
	e.FindLocked = false
	e.Tab().Current.Path = filepath.Join(root, "..", "outside")
	if e.CanEnableLiveEdit() {
		t.Fatal("outside edit scope")
	}
	e.Jump(root)
	e.ShowNamespace(RecycleNamespace)
	if e.CanEnableLiveEdit() {
		t.Fatal("namespace edit offer")
	}
}
