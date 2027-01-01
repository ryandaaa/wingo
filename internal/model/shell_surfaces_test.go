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
