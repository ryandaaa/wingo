package model

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// SurfaceProcessRef is the identity of a supervisor-created surface, not
// a process name or a PID-only capability. Each display has one dock and
// one desktop; ordinary application processes are not part of this lease.
type SurfaceProcessRef struct {
	Role    string
	PID     uint32
	Started uint64
}

func ShellSurfaceRole(dock bool, index, count int) string {
	if count < 1 || count > 4 || index < 0 || index >= count {
		return ""
	}
	kind := "desktop"
	if dock {
		kind = "dock"
	}
	if count == 1 {
		return kind
	}
	return fmt.Sprintf("%s%d", kind, index)
}
func EncodeShellSurfaces(refs []SurfaceProcessRef) (string, error) {
	if len(refs) < 2 || len(refs) > 8 || len(refs)%2 != 0 {
		return "", errors.New("expected one dock and desktop per display")
	}
	count := len(refs) / 2
	seen := map[uint32]bool{}
	parts := make([]string, len(refs))
	for i, r := range refs {
		expected := ShellSurfaceRole(i < count, i%count, count)
		if r.Role != expected || r.PID == 0 || r.Started == 0 || seen[r.PID] {
			return "", errors.New("invalid or duplicate shell surface identity")
		}
		seen[r.PID] = true
		parts[i] = fmt.Sprintf("%s:%d:%d", r.Role, r.PID, r.Started)
	}
	return strings.Join(parts, ","), nil
}
func ParseShellSurfaces(raw string) ([]SurfaceProcessRef, error) {
	if len(raw) > 400 {
		return nil, errors.New("surface identity list too long")
	}
	parts := strings.Split(raw, ",")
	if len(parts) < 2 || len(parts) > 8 || len(parts)%2 != 0 {
		return nil, errors.New("expected matching dock and desktop identities")
	}
	refs := make([]SurfaceProcessRef, len(parts))
	for i, part := range parts {
		fields := strings.Split(part, ":")
		if len(fields) != 3 {
			return nil, errors.New("invalid surface identity")
		}
		pid, e1 := strconv.ParseUint(fields[1], 10, 32)
		started, e2 := strconv.ParseUint(fields[2], 10, 64)
		if e1 != nil || e2 != nil {
			return nil, errors.New("invalid surface identity number")
		}
		refs[i] = SurfaceProcessRef{Role: fields[0], PID: uint32(pid), Started: started}
	}
	encoded, e := EncodeShellSurfaces(refs)
	if e != nil || encoded != raw {
		return nil, errors.New("surface identities not canonical")
	}
	return refs, nil
}
