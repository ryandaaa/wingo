package model

import (
	"path/filepath"
	"testing"
)

func TestCopyPathQuotesAndStaysInScope(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "one.txt"), filepath.Join(root, "two words.txt")
	got, ok := CopyPathText(root, []string{a, b})
	if !ok || got != "\""+a+"\"\r\n\""+b+"\"" {
		t.Fatal(got, ok)
	}
	if _, ok = CopyPathText(root, []string{filepath.Join(t.TempDir(), "outside.txt")}); ok {
		t.Fatal("outside")
	}
	if _, ok = CopyPathText(root, []string{filepath.Join(root, "x\ny")}); ok {
		t.Fatal("control")
	}
}
