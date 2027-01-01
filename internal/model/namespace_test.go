package model

import (
	"testing"
	"time"
)

func TestNetworkNamespaceStrictDiscovery(t *testing.T) {
	paths := []string{`\\NAS`, `\\nas\`, `\\NAS\share`, `\\PC-2`, `\\.\pipe`, `\\?\UNC\NAS`, `\\bad/name`, `::{F02C...}`}
	rows := NetworkItems(paths, "")
	if len(rows) != 2 || rows[0].Path != `\\NAS` || rows[1].Path != `\\PC-2` {
		t.Fatalf("unexpected rows %#v", rows)
	}
	shares := NetworkItems([]string{`\\NAS\Media`, `\\nas\media`, `\\NAS\other\folder`, `\\OTHER\private`, `\\NAS\..`, `\\NAS\CON`}, `\\nas`)
	if len(shares) != 1 || shares[0].Name != "Media" {
		t.Fatal(shares)
	}
}
func TestNamespaceHistoryAndReadOnlyIsolation(t *testing.T) {
	ex := NewExplorer(t.TempDir())
	if ex.ShowNamespace(RecycleNamespace) {
		t.Fatal("sandbox must not access actual shell")
	}
	ex.ReadOnly = true
	ex.LiveEdit = true
	ex.Jump(ex.Root)
	if !ex.ShowNamespace(RecycleNamespace) || ex.CanEdit() {
		t.Fatal("namespace must be read-only")
	}
	if !ex.BeginNamespace(RecycleNamespace, false) || ex.BeginNamespace(RecycleNamespace, false) {
		t.Fatal("duplicate request")
	}
	rows := []NamespaceItem{{ID: "a", Name: "note10", Path: `C:\Docs\note10`, Size: 10, Deleted: time.Unix(1, 0)}, {ID: "b", Name: "note2", Path: `C:\Docs\note2`, Size: 2, Deleted: time.Unix(3, 0)}}
	ex.FinishNamespace(RecycleNamespace, NamespaceListing{Rows: rows})
	if got := ex.NamespaceRows(); len(got) != 2 || got[0].ID != "b" {
		t.Fatal(got)
	}
	ex.Tab().Query = "note10"
	if got := ex.NamespaceRows(); len(got) != 1 || got[0].ID != "a" {
		t.Fatal(got)
	}
	if !ex.StepNamespace(1) || ex.Tab().Current.Selected != "a" {
		t.Fatal("keyboard selection")
	}
	ex.Tab().Query = ""
	ex.SortBy("Date modified")
	if got := ex.NamespaceRows(); got[0].ID != "b" {
		t.Fatal("date sort", got)
	}
	if !ex.ShowNamespace(NetworkNamespace) || !ex.ShowNamespace(NetworkServerPrefix+`\\NAS`) {
		t.Fatal("navigation")
	}
	ex.Up()
	if ex.NamespaceKey() != NetworkNamespace {
		t.Fatal("up from server")
	}
	ex.Back()
	if ex.NamespaceKey() != NetworkServerPrefix+`\\nas` {
		t.Fatal("back")
	}
	ex.Back()
	ex.Back()
	if ex.NamespaceKey() != RecycleNamespace {
		t.Fatal("back to recycle", ex.NamespaceKey())
	}
	if ex.Tab().Current.Selected != "a" {
		t.Fatal("lost selection")
	}
	if got := ex.ReadOnly; !got {
		t.Fatal("changed edit mode")
	}
}
func TestValidRecycleRestoreDestination(t *testing.T) {
	for _, p := range []string{`C:\Users\Example\report.docx`, `c:\Folder\文書.txt`} {
		if _, err := ValidRestoreDestination(p, `C:\`); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{`D:\Other\file`, `\\NAS\share\file`, `C:relative`, `C:\`, `C:\Folder\..\file`, `C:\Folder\file:stream`, `C:\CON.txt`, `C:\$Recycle.Bin\x`, `C:\System Volume Information\x`, `C:\Folder\file.`, `C:\Folder\`} {
		if _, err := ValidRestoreDestination(p, `C:\`); err == nil {
			t.Fatalf("accepted %s", p)
		}
	}
}

func TestPortableDeviceOpaqueNamespaceIsReadOnly(t *testing.T) {
	e := NewExplorer(t.TempDir())
	e.ReadOnly = true
	e.LiveEdit = true
	key := PortableFolderPrefix + NamespaceID(PortableNamespace, "fixture")
	if !PortableNamespaceKey(key) || PortableNamespaceKey(PortableFolderPrefix+"invalid") {
		t.Fatal("route validation")
	}
	if !e.ShowNamespace(PortableNamespace) || e.CanEdit() {
		t.Fatal("device namespace editable")
	}
	if !e.ShowNamespace(key) || e.CanEdit() {
		t.Fatal("device folder editable")
	}
	if !e.BeginNamespace(key, false) {
		t.Fatal("begin")
	}
	e.FinishNamespace(key, NamespaceListing{Title: "Fixture folder", ParentKey: PortableNamespace, Rows: []NamespaceItem{{ID: NamespaceID(key, "object"), Name: "Sample.jpg", Kind: "File metadata", Size: 1024, SizeKnown: true}}})
	if e.DisplayName() != "Fixture folder" || len(e.NamespaceRows()) != 1 || e.NamespaceRows()[0].Path != "" {
		t.Fatal("invalid portable model")
	}
	e.Up()
	if e.NamespaceKey() != PortableNamespace {
		t.Fatal("portable Up lost parent")
	}
}
