package model

import (
	"fmt"
	"sort"
	"strings"
)

func packagePart(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-') {
			return false
		}
	}
	return true
}

// ValidPackageAUMID is a conservative syntax check for PackageFamilyName!AppId,
// not an authorization to launch. Only actual installed AppsFolder records
// can provide launch targets. Generic desktop AUMIDs, paths and URIs are not
// package identities.
func ValidPackageAUMID(id string) bool {
	family, app, ok := strings.Cut(id, "!")
	if !ok || len(app) > 64 || !packagePart(app) {
		return false
	}
	i := strings.LastIndexByte(family, '_')
	if i < 3 || i > 50 || !packagePart(family[:i]) {
		return false
	}
	publisher := family[i+1:]
	if len(publisher) != 13 {
		return false
	}
	for _, r := range publisher {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func (a App) Packaged() bool {
	return a.Path == "" && ValidPackageAUMID(a.AUMID)
}

// MergeInstalledApps preserves WinGo's canonical names and existing shortcut
// naming. A package with the same display name receives a stable, visible
// disambiguation rather than overwriting or launching the wrong application.
func MergeInstalledApps(base, shortcuts, packaged []App) []App {
	result := append([]App(nil), base...)
	names := map[string]bool{}
	ids := map[string]bool{}
	for _, a := range result {
		names[strings.ToLower(a.Name)] = true
		if a.Packaged() {
			ids[strings.ToLower(a.AUMID)] = true
		}
	}
	for _, a := range shortcuts {
		k := strings.ToLower(a.Name)
		if a.Name == "" || a.Path == "" || a.AUMID != "" || names[k] {
			continue
		}
		names[k] = true
		result = append(result, a)
	}
	// Settings is the native Windows launcher alias; Calendar is a built-in
	// action. Neither may be shadowed by an enumerated package.
	names["settings"], names["windows settings"], names["calendar"] = true, true, true
	for name := range internalAppIDs {
		names[strings.ToLower(name)] = true
	}
	pkgs := append([]App(nil), packaged...)
	sort.Slice(pkgs, func(i, j int) bool {
		a, b := strings.ToLower(pkgs[i].Name), strings.ToLower(pkgs[j].Name)
		if a != b {
			return a < b
		}
		return strings.ToLower(pkgs[i].AUMID) < strings.ToLower(pkgs[j].AUMID)
	})
	for _, a := range pkgs {
		id := strings.ToLower(a.AUMID)
		if !a.Packaged() || a.Name == "" || ids[id] {
			continue
		}
		name := a.Name
		for n := 1; names[strings.ToLower(name)]; n++ {
			name = a.Name + " (Windows)"
			if n > 1 {
				name = fmt.Sprintf("%s (Windows %d)", a.Name, n)
			}
		}
		a.Name = name
		names[strings.ToLower(name)] = true
		ids[id] = true
		result = append(result, a)
	}
	return result
}

// IsInstalledPackageSelection requires the exact current catalog row, never
// a supplied AUMID or a running-window-derived pseudo application.
func IsInstalledPackageSelection(app App, installed []App) bool {
	if !app.Packaged() {
		return false
	}
	for _, candidate := range installed {
		if candidate == app {
			return true
		}
	}
	return false
}

// PackageShortcutIdentities supplies the AppsFolder names to the stable
// window grouping mechanism, even when no .lnk file exists.
func PackageShortcutIdentities(apps []App) []ShortcutIdentity {
	var out []ShortcutIdentity
	for _, app := range apps {
		if app.Packaged() {
			out = append(out, ShortcutIdentity{Name: app.Name, AppID: app.AUMID})
		}
	}
	return out
}
