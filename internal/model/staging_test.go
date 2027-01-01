package model

import (
	"strings"
	"testing"
	"time"
)

func TestStagingHandoffBoundedVerified(t *testing.T) {
	now := time.Unix(10, 0)
	hash := strings.Repeat("a", 64)
	m := StagingMessage{Generation: 2, Phase: "prepare", SHA256: hash}
	var h StagingHandoff
	if e := h.Prepare(now, 1, m); e != nil {
		t.Fatal(e)
	}
	if !h.Active() || h.Expired(now.Add(19*time.Second)) {
		t.Fatal(h)
	}
	if e := h.Prepare(now.Add(10*time.Second), 1, m); e == nil {
		t.Fatal("deadline extended")
	}
	refs, _ := EncodeShellSurfaces([]SurfaceProcessRef{{Role: "dock", PID: 12, Started: 3}, {Role: "desktop", PID: 13, Started: 4}})
	launch := StagingMessage{Generation: 2, Phase: "launched", SHA256: hash, Surfaces: refs}
	if e := h.Commit(now, launch, false, true); e == nil {
		t.Fatal("accepted overlapping old surfaces")
	}
	if e := h.Commit(now, launch, true, false); e == nil {
		t.Fatal("accepted dead replacement")
	}
	bad := launch
	bad.SHA256 = strings.Repeat("b", 64)
	if e := h.Commit(now, bad, true, true); e == nil {
		t.Fatal("accepted different executable")
	}
	if e := h.Commit(now.Add(20*time.Second), launch, true, true); e == nil {
		t.Fatal("accepted late commit")
	}
	if e := h.Commit(now.Add(2*time.Second), launch, true, true); e != nil || h.Active() {
		t.Fatal(e, h)
	}
	if e := h.Prepare(now, 2, m); e == nil {
		t.Fatal("stale request accepted")
	}
}
