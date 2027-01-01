//go:build windows

package native

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows/registry"
)

func wslProviderPath(name string) (string, bool) {
	if len(name) == 0 || len(name) > 128 || name != strings.TrimSpace(name) {
		return "", false
	}
	for _, r := range name {
		if r != '-' && r != '_' && r != '.' && r != ' ' && !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			return "", false
		}
	}
	path := `\\wsl.localhost\` + name
	_, _, ok := model.UNCShare(path)
	return path, ok
}

func oneDriveProviderPath(value string) (string, bool) {
	if value != strings.TrimSpace(value) || !filepath.IsAbs(value) {
		return "", false
	}
	vol := filepath.VolumeName(value)
	if len(vol) != 2 || vol[1] != ':' {
		return "", false
	}
	p, err := model.ValidRestoreDestination(value, vol+`\`)
	return p, err == nil
}

// No process invocation, connection, probing a distribution's filesystem or
// cloud scan. Provider links are configuration-only and the user must click
// an entry to open an ordinary read-only Files window.
func registeredProviderPlaces(home string, distros, roots []string) []model.Place {
	sort.Strings(distros)
	sort.Strings(roots)
	seen := map[string]bool{}
	var out []model.Place
	for _, name := range distros {
		p, ok := wslProviderPath(name)
		if !ok || seen[strings.ToLower(p)] {
			continue
		}
		seen[strings.ToLower(p)] = true
		out = append(out, model.Place{Name: "Linux: " + name, Icon: "terminal", Path: p, Outside: true})
		if len(out) >= 8 {
			break
		}
	}
	count := 0
	for _, root := range roots {
		p, ok := oneDriveProviderPath(root)
		if !ok || seen[strings.ToLower(p)] {
			continue
		}
		seen[strings.ToLower(p)] = true
		count++
		label := "OneDrive"
		if count > 1 {
			label = fmt.Sprintf("OneDrive %d", count)
		}
		out = append(out, model.Place{Name: label, Icon: "folder-open", Path: p, Outside: !model.Inside(home, p)})
		if count >= 4 {
			break
		}
	}
	return out
}

func providerRegistryValues(path, value string) []string {
	key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer key.Close()
	children, _ := key.ReadSubKeyNames(32)
	var result []string
	for _, name := range children {
		if strings.ContainsAny(name, `\/`) {
			continue
		}
		k, err := registry.OpenKey(key, name, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := k.GetStringValue(value)
		k.Close()
		if err == nil && len(v) <= 32767 {
			result = append(result, v)
		}
	}
	return result
}

func discoverProviderPlaces(home string) []model.Place {
	distros := providerRegistryValues(`Software\Microsoft\Windows\CurrentVersion\Lxss`, "DistributionName")
	roots := providerRegistryValues(`Software\Microsoft\OneDrive\Accounts`, "UserFolder")
	return registeredProviderPlaces(home, distros, roots)
}
