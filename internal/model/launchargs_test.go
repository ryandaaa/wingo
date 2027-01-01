package model

import (
	"reflect"
	"testing"
)

func TestChildSurfaceSandboxPreserved(t *testing.T) {
	cases := []struct {
		mode, browse  string
		dark, sandbox bool
		want          []string
	}{
		{"files", "", false, true, []string{"-files", "-sandbox"}},
		{"disk", "", true, true, []string{"-disk", "-sandbox", "-dark"}},
		{"files", "", false, false, []string{"-files"}},
		{"files", "C:\\chosen", false, true, []string{"-files", "-browse", "C:\\chosen"}},
		{"files-edit", "C:\\chosen", false, false, []string{"-files", "-edit-root", "C:\\chosen"}},
		{"photo", "C:\\a.png", true, true, []string{"-photo", "C:\\a.png", "-dark"}},
	}
	for _, c := range cases {
		if got := ChildSurfaceArgs(c.mode, c.browse, c.dark, c.sandbox); !reflect.DeepEqual(got, c.want) {
			t.Fatal(c.mode, got, c.want)
		}
	}
}
