package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
	"time"
)

func TestNativeNamespaceLayoutAndScroll(t *testing.T) {
	for _, key := range []string{model.RecycleNamespace, model.NetworkNamespace, model.NetworkServerPrefix + `\\example`} {
		s := model.New(t.TempDir())
		s.Window = "Files"
		s.Explorer.ReadOnly = true
		s.Explorer.LiveEdit = true
		s.Explorer.ShowNamespace(key)
		s.Explorer.BeginNamespace(s.Explorer.NamespaceKey(), false)
		rows := []model.NamespaceItem{}
		for i := 0; i < 38; i++ {
			rows = append(rows, model.NamespaceItem{ID: fmt.Sprintf("ns-%d", i), Name: fmt.Sprintf("Document %d", i), Path: `C:\Users\Example\Documents`, Kind: "File", Size: 123, Deleted: time.Unix(100, 0)})
		}
		s.Explorer.FinishNamespace(s.Explorer.NamespaceKey(), model.NamespaceListing{Rows: rows})
		s.Explorer.Tab().Current.Selected = "ns-0"
		for _, dims := range [][3]float64{{1366, 768, 1}, {1280, 720, 1.5}, {800, 600, 1}} {
			e, _ := New()
			defer e.Close()
			f := e.Render(s, int(dims[0]), int(dims[1]), dims[2])
			limit := -1
			for _, v := range f.Scrolls {
				if v.Path == "@namespace" {
					limit = v.Limit
				}
			}
			if limit < 1 {
				t.Fatalf("%s list not scrollable", key)
			}
			for _, v := range f.Hits {
				if v.Action == "newfolder" || v.Action == "fileop:delete" || v.Action == "fileop:paste" {
					t.Fatalf("ordinary edit target in %s", key)
				}
			}
			s.Explorer.Tab().Current.Scroll = limit
			f = e.Render(s, int(dims[0]), int(dims[1]), dims[2])
			found := false
			for _, v := range f.Hits {
				if v.Action == "namespace-select:ns-37" {
					found = true
				}
			}
			if !found {
				t.Fatalf("last item unreachable %s %v", key, dims)
			}
			s.Explorer.Tab().Current.Scroll = 0
		}
	}
}

func TestPortableNamespaceLeafDoesNotAdvertiseOpen(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Files"
	s.NativeMode = true
	s.Explorer.ReadOnly = true
	key := model.PortableFolderPrefix + model.NamespaceID(model.PortableNamespace, "opaque-fixture")
	if !s.Explorer.ShowNamespace(key) || !s.Explorer.BeginNamespace(key, false) {
		t.Fatal("portable namespace")
	}
	row := model.NamespaceItem{ID: model.NamespaceID(key, "object"), Name: "Photo.jpg", Kind: "File metadata", SizeKnown: true, Size: 32}
	s.Explorer.FinishNamespace(key, model.NamespaceListing{Title: "Camera storage", Rows: []model.NamespaceItem{row}})
	s.Explorer.Select(row.ID)
	f := e.Render(s, 1100, 700, 1)
	for _, hit := range f.Hits {
		if hit.Action == "namespace-open" || hit.Action == "system:network" || hit.Action == "namespace-copy-out" {
			t.Fatalf("unsupported action %s", hit.Action)
		}
	}
	hitRect(t, f, "namespace-select:"+row.ID)
	s.Context("namespace-select:"+row.ID, 200, 200)
	for _, item := range s.Menu.Items {
		if item.Action == "namespace-open" {
			t.Fatal("unimplemented transfer advertised")
		}
	}
}

func TestPortableCopyActionsOnlyForVerifiedLeaf(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	s := model.New(t.TempDir())
	s.Window = "Files"
	s.Surface = model.SurfaceWindow
	s.NativeMode = true
	s.Explorer.ReadOnly = true
	key := model.PortableFolderPrefix + model.NamespaceID(model.PortableNamespace, "device")
	s.Explorer.ShowNamespace(key)
	s.Explorer.BeginNamespace(key, false)
	row := model.NamespaceItem{ID: model.NamespaceID(key, "file"), Name: "test.txt", SizeKnown: true, Size: 10, PortableCopyable: true}
	s.Explorer.FinishNamespace(key, model.NamespaceListing{Rows: []model.NamespaceItem{row}})
	s.Explorer.Select(row.ID)
	f := e.Render(s, 1100, 700, 1)
	hitRect(t, f, "namespace-copy-out")
	s.Context("namespace-select:"+row.ID, 200, 200)
	found := false
	for _, item := range s.Menu.Items {
		if item.Action == "namespace-copy-out" {
			found = true
		}
		if item.Action == "namespace-open" || item.Action == "fileop:delete" {
			t.Fatal("unexpected mutation/open")
		}
	}
	if !found {
		t.Fatal("copy action missing")
	}
}
