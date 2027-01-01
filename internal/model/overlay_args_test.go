package model

import (
	"reflect"
	"testing"
)

func TestOverlayFilesViewArguments(t *testing.T) {
	for _, tc := range []struct {
		mode    string
		sandbox bool
		want    []string
	}{
		{"files-pc", false, []string{"-files", "-files-view", "pc"}},
		{"files-recycle", true, []string{"-files", "-files-view", "recycle", "-sandbox"}},
	} {
		if got := ChildSurfaceArgs(tc.mode, "", false, tc.sandbox); !reflect.DeepEqual(got, tc.want) {
			t.Fatal(tc.mode, got)
		}
	}
}
