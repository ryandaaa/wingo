package model

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// SurfaceProcessRef is the identity of one supervisor-created surface, not
// a process name or a PID-only capability. Only the current two required
// surfaces are admitted; application processes are never part of the lease.
type SurfaceProcessRef struct {
	Role    string
	PID     uint32
	Started uint64
}

func EncodeShellSurfaces(refs []SurfaceProcessRef) (string, error) {
	if len(refs) != 2 || refs[0].Role != "dock" || refs[1].Role != "desktop" || refs[0].PID == refs[1].PID {
		return "", errors.New("expected distinct dock and desktop surface identities")
	}
	for _, r := range refs {
		if r.PID == 0 || r.Started == 0 {
			return "", errors.New("invalid surface process identity")
		}
	}
	return fmt.Sprintf("dock:%d:%d,desktop:%d:%d", refs[0].PID, refs[0].Started, refs[1].PID, refs[1].Started), nil
}
func ParseShellSurfaces(raw string) ([]SurfaceProcessRef, error) {
	if len(raw) > 90 {
		return nil, errors.New("surface identity list too long")
	}
	parts := strings.Split(raw, ",")
	if len(parts) != 2 {
		return nil, errors.New("expected exactly two shell surfaces")
	}
	refs := make([]SurfaceProcessRef, 2)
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
