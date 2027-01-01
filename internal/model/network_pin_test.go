package model

import (
	"reflect"
	"testing"
)

func TestNetworkPinOnlyObservedOrdinaryShare(t *testing.T) {
	const share = `\\server\Team Docs`
	s := New(t.TempDir())
	s.Window = "Files"
	s.NativeMode = true
	s.Explorer.ReadOnly = true
	key := NetworkServerPrefix + `\\server`
	if !s.Explorer.ShowNamespace(key) || !s.Explorer.BeginNamespace(s.Explorer.NamespaceKey(), false) {
		t.Fatal("network scope")
	}
	rows := NetworkItems([]string{share, `\\server\C$`}, `\\server`)
	s.Explorer.FinishNamespace(s.Explorer.NamespaceKey(), NamespaceListing{Rows: rows})
	var id string
	for _, r := range rows {
		if r.Path == share {
			id = r.ID
		}
	}
	if id == "" {
		t.Fatal("no discovered share")
	}
	if s.CanPinFolder(share) {
		t.Fatal("unselected share exposed")
	}
	s.Context("namespace-select:"+id, 100, 100)
	found := false
	for _, v := range s.Menu.Items {
		if v.Action == "folderpin:add:"+share {
			found = true
		}
		if v.Action == "fileop:delete" {
			t.Fatal("network mutation")
		}
	}
	if !found || !s.ChangeFolderPin(share, true) {
		t.Fatal("observed share not pinnable", s.Menu.Items)
	}
	if s.ChangeFolderPin(`\\server\other`, true) || s.ChangeFolderPin(`\\server\C$`, true) {
		t.Fatal("unobserved/admin share pinned")
	}
	if !s.HasFolderPin(`\\SERVER\team docs\`) || FolderPinLabel(share) != "Team Docs (server)" {
		t.Fatal("canonical label/dedup failed", FolderPinLabel(share))
	}
	p := s.Preferences()
	if !reflect.DeepEqual(p.FolderPins, []string{share}) {
		t.Fatal("pin not persisted", p.FolderPins)
	}
	s.Explorer.ReadOnly = false
	if len(s.VisibleFolderPins()) != 0 || s.ChangeFolderPin(share, true) {
		t.Fatal("sandbox network pin leak")
	}
}
func TestNetworkPinLexicalCleaning(t *testing.T) {
	good := `\\server\Share`
	inputs := []string{good, `\\SERVER\share\`, `\\server`, `\\server\C$`, `\\server\ADMIN$`, `\\server\IPC$`, `\\server\share\sub`, `\\?\UNC\server\share`, `\\server\..`, `\\server\bad.`, `\\server\bad `, `\\server\bad/file`, `\\server\bad:ads`}
	if got := CleanFolderPins(inputs); !reflect.DeepEqual(got, []string{good}) {
		t.Fatal("unsafe network pins not rejected", got)
	}
	p := MergePreferences(Preferences{FolderPins: []string{good}, Dark: true}, Preferences{Dark: false}, "folderpin:remove:"+good)
	if !p.Dark || len(p.FolderPins) != 0 {
		t.Fatal("unpin lost settings")
	}
}
