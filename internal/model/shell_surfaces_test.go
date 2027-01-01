package model

import "testing"

func TestShellSurfaceIdentityCanonical(t *testing.T) {
	refs := []SurfaceProcessRef{{"dock", 12, 34}, {"desktop", 56, 78}}
	raw, e := EncodeShellSurfaces(refs)
	if e != nil {
		t.Fatal(e)
	}
	got, e := ParseShellSurfaces(raw)
	if e != nil || len(got) != 2 || got[0] != refs[0] || got[1] != refs[1] {
		t.Fatalf("round trip %v %v", got, e)
	}
	for _, bad := range []string{"", "dock:12:34", "dock:12:34,desktop:12:99", "desktop:12:34,dock:56:78", "dock:0:34,desktop:56:78", "dock:012:34,desktop:56:78", "dock:12:0,desktop:56:78", "dock:4294967296:4,desktop:56:78", "dock:12:34,desktop:56:78,app:90:100"} {
		if _, e := ParseShellSurfaces(bad); e == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestMultiDisplaySurfaceIdentityPairs(t *testing.T) {
	for _, n := range []int{2, 3, 4} {
		refs := make([]SurfaceProcessRef, n*2)
		for i := range refs {
			refs[i] = SurfaceProcessRef{Role: ShellSurfaceRole(i < n, i%n, n), PID: uint32(i + 101), Started: uint64(i + 500)}
		}
		raw, e := EncodeShellSurfaces(refs)
		if e != nil {
			t.Fatal(e)
		}
		got, e := ParseShellSurfaces(raw)
		if e != nil || len(got) != len(refs) {
			t.Fatal(got, e)
		}
		for i, r := range refs {
			if got[i] != r {
				t.Fatal("wrong identity order")
			}
		}
		refs[n].PID = refs[0].PID
		if _, e := EncodeShellSurfaces(refs); e == nil {
			t.Fatal("duplicate process accepted")
		}
	}
	if _, e := ParseShellSurfaces("dock0:1:2,dock1:3:4,desktop1:5:6,desktop0:7:8"); e == nil {
		t.Fatal("wrong display role order accepted")
	}
}
