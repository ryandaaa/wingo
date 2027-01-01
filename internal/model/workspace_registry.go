package model

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unicode"
)

const MaxRegistryWorkspaces = 128

type WorkspaceRegistry struct {
	IDs     []string
	Current string
}

func registryGUID(data []byte) (string, bool) {
	if len(data) != 16 {
		return "", false
	}
	var nonzero bool
	for _, b := range data {
		nonzero = nonzero || b != 0
	}
	if !nonzero {
		return "", false
	}
	return fmt.Sprintf("{%08x-%04x-%04x-%02x%02x-%02x%02x%02x%02x%02x%02x}",
		binary.LittleEndian.Uint32(data[:4]), binary.LittleEndian.Uint16(data[4:6]), binary.LittleEndian.Uint16(data[6:8]),
		data[8], data[9], data[10], data[11], data[12], data[13], data[14], data[15]), true
}

// ParseWorkspaceRegistry expects root/session values as raw REG_BINARY. Nil
// denotes absent (not malformed). Conflicting root and session current IDs are
// never guessed; observed-only fallback is safer across login sessions.
func ParseWorkspaceRegistry(ids, rootCurrent, sessionCurrent []byte) (WorkspaceRegistry, bool) {
	if len(ids) == 0 || len(ids)%16 != 0 || len(ids) > MaxRegistryWorkspaces*16 {
		return WorkspaceRegistry{}, false
	}
	r := WorkspaceRegistry{}
	seen := map[string]bool{}
	for i := 0; i < len(ids); i += 16 {
		id, ok := registryGUID(ids[i : i+16])
		if !ok || seen[id] {
			return WorkspaceRegistry{}, false
		}
		seen[id] = true
		r.IDs = append(r.IDs, id)
	}
	for _, v := range [][]byte{rootCurrent, sessionCurrent} {
		if v == nil {
			continue
		}
		id, ok := registryGUID(v)
		if !ok || !seen[id] || (r.Current != "" && r.Current != id) {
			return WorkspaceRegistry{}, false
		}
		r.Current = id
	}
	return r, r.Current != ""
}

func cleanWorkspaceName(name string) string {
	name = strings.TrimSpace(name)
	runes := []rune(name)
	for _, ch := range runes {
		if unicode.IsControl(ch) {
			return ""
		}
	}
	if len(runes) > 100 {
		runes = runes[:100]
	}
	return string(runes)
}

// MergeWorkspaceRegistry keeps the existing observed-only result on any
// conflict. Registry-only desktops don't receive synthetic app windows.
func MergeWorkspaceRegistry(rows []WorkspaceWindow, r WorkspaceRegistry, names map[string]string) ([]WorkspaceGroup, bool) {
	fallback := GroupWorkspaces(rows)
	if r.Current == "" || len(r.IDs) == 0 || len(r.IDs) > MaxRegistryWorkspaces {
		return fallback, false
	}
	index := map[string]int{}
	groups := make([]WorkspaceGroup, 0, len(r.IDs))
	for i, id := range r.IDs {
		if _, exists := index[id]; exists || id == "" || id == CurrentWorkspace {
			return fallback, false
		}
		index[id] = i
		g := WorkspaceGroup{Key: id, DesktopID: id, Ordinal: i + 1, Name: cleanWorkspaceName(names[id]), Current: id == r.Current}
		if g.Current {
			g.Key = CurrentWorkspace
		}
		groups = append(groups, g)
	}
	if _, ok := index[r.Current]; !ok {
		return fallback, false
	}
	// Check every observation, including duplicates before GroupWorkspaces drops
	// them. A COM window that disagrees (including pinned windows) invalidates
	// the assumption rather than leaking another session's desktop into the list.
	for _, w := range rows {
		if w.Ref.ID == 0 || w.Ref.Token == "" {
			continue
		}
		id := strings.ToLower(w.Desktop)
		if _, ok := index[id]; !ok || w.Current != (id == r.Current) {
			return fallback, false
		}
	}
	for _, g := range fallback {
		id := g.Key
		if g.Current {
			id = r.Current
		}
		i, ok := index[id]
		if !ok {
			return fallback, false
		}
		groups[i].Windows = g.Windows
	}
	return groups, true
}
