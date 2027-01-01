//go:build windows && amd64

package native

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestIndexExclusionsCreateOnceAndBoundedRead(t *testing.T) {
	p := filepath.Join(t.TempDir(), "WinGo", "search-exclude.txt")
	if err := createIndexExclusions(p); err != nil {
		t.Fatal(err)
	}
	if got := readIndexExclusions(p); len(got) != 0 {
		t.Fatal("comments parsed as active rules", got)
	}
	bytes := []byte("\ufeffC:\\Private\r\nnode_modules\nD:\n")
	if err := os.WriteFile(p, bytes, 0600); err != nil {
		t.Fatal(err)
	}
	if err := createIndexExclusions(p); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(p)
	if err != nil || !reflect.DeepEqual(bytes, got) {
		t.Fatal("user rules overwritten", err)
	}
	rules := readIndexExclusions(p)
	if !reflect.DeepEqual(rules, []string{"c:/private", "node_modules", "d:"}) {
		t.Fatal(rules)
	}
	if err := os.WriteFile(p, make([]byte, (64<<10)+1), 0600); err != nil {
		t.Fatal(err)
	}
	if len(readIndexExclusions(p)) != 0 {
		t.Fatal("oversized file parsed")
	}
}
