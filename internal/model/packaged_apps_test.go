package model

import (
	"strings"
	"testing"
)

const fixturePackageID = "Microsoft.WindowsCalculator_8wekyb3d8bbwe!App"
const anotherPackageID = "Microsoft.Windows.Photos_8wekyb3d8bbwe!App"

func TestValidPackagedApplicationIDs(t *testing.T) {
	for _, id := range []string{fixturePackageID, anotherPackageID, "Vendor.Product_abcdefghijkl0!App-1.0"} {
		if !ValidPackageAUMID(id) {
			t.Fatal("valid package rejected", id)
		}
	}
	for _, id := range []string{"", "C:\\Windows\\notepad.exe", "shell:AppsFolder\\" + fixturePackageID, "Vendor.Product!App", "Vendor.Product_SHORT!App", "Vendor.Product_abcdefghijklm!", "Vendor.Product_abcdefghijklm!App evil", "Vendor.Product_abcdefghijklm!App\\Other", "Vendor.Product_abcdefghijklm!App!Other", "Vendor.Product_abcdefghijklm!App\x00"} {
		if ValidPackageAUMID(id) {
			t.Fatal("invalid package accepted", id)
		}
	}
}
func TestInstalledPackageCatalogPreservesInternalAndExactIdentity(t *testing.T) {
	base := []App{{Name: "Calculator"}}
	shortcuts := []App{{Name: "Notes", Path: "C:\\notes.lnk"}, {Name: "Example", Path: "C:\\example.lnk"}}
	pkgs := []App{{Name: "Calculator", AUMID: fixturePackageID}, {Name: "Photos", AUMID: anotherPackageID}, {Name: "Calculator", AUMID: strings.ToUpper(fixturePackageID)}, {Name: "Bad", AUMID: "not-a-package"}, {Name: "Example", AUMID: "Vendor.Product_abcdefghijkl0!App"}}
	apps := MergeInstalledApps(base, shortcuts, pkgs)
	if len(apps) != 6 || apps[0] != base[0] || apps[1] != shortcuts[0] || apps[2] != shortcuts[1] {
		t.Fatal("catalog lost priority", apps)
	}
	names := map[string]App{}
	for _, app := range apps {
		names[app.Name] = app
	}
	calculator := names["Calculator (Windows)"]
	if !calculator.Packaged() || !strings.EqualFold(calculator.AUMID, fixturePackageID) || calculator.PresentationName() != calculator.Name || names["Example (Windows)"].AUMID == "" || names["Photos (Windows)"].AUMID == "" {
		t.Fatal("package collisions lost", apps)
	}
	if !IsInstalledPackageSelection(calculator, apps) {
		t.Fatal("current selection denied")
	}
	stale := calculator
	stale.AUMID = anotherPackageID
	if IsInstalledPackageSelection(stale, apps) || IsInstalledPackageSelection(App{Name: "Fake", AUMID: fixturePackageID}, apps) {
		t.Fatal("stale/arbitrary id authorized")
	}
	identities := PackageShortcutIdentities(apps)
	groups := GroupWindows([]WindowRef{{ID: 1, Name: "WinGo", AppID: "WinGo.Internal.Calculator"}, {ID: 2, Name: "Calculator", AppID: calculator.AUMID}}, identities)
	if len(groups) != 2 || groups[1].Name != calculator.Name {
		t.Fatal("package group cannot match catalog", groups)
	}
}
func TestPackageSearchTokenRejectsReplacementAndContextPreservesIdentity(t *testing.T) {
	s := New("")
	s.Panel = "Start"
	s.NativeMode = true
	s.Surface = SurfaceDock
	s.Query = "Example"
	a := App{Name: "Example", AUMID: fixturePackageID}
	s.Apps = []App{a}
	rows := s.SearchRows()
	if len(rows) != 1 || rows[0].App != a {
		t.Fatal(rows)
	}
	action := rows[0].Action
	s.Context(action, 0, 0)
	found := false
	for _, item := range s.Menu.Items {
		if strings.HasPrefix(item.Action, "search-new:") {
			found = true
		}
	}
	if !found {
		t.Fatal("context lost exact package token", s.Menu.Items)
	}
	s.Apps[0].AUMID = anotherPackageID
	if _, ok := s.ResolveSearchRow(action); ok {
		t.Fatal("stale package result resolved replacement")
	}
	if next := s.SearchRows(); len(next) != 1 || next[0].Action == action {
		t.Fatal("package identity omitted from token")
	}
}
