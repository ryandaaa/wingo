package model

import (
	"path/filepath"
	"testing"
)

func TestShellCacheCandidateScope(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"report.pdf", "photo.heic", "movie.mkv", "slides.pptx"} {
		v := Entry{Path: filepath.Join(root, name), Name: name, InfoKnown: true, Size: 100}
		if !ShellCacheCandidate(root, v) {
			t.Fatal("expected safe thumbnail type", name)
		}
		v.Link = true
		if ShellCacheCandidate(root, v) {
			t.Fatal("link accepted", name)
		}
	}
	for _, name := range []string{"run.exe", "shortcut.lnk", "external.url", "script.js", "archive.zip", ""} {
		if ShellCacheCandidate(root, Entry{Path: filepath.Join(root, name), Name: name, InfoKnown: true, Size: 100}) {
			t.Fatal("unexpected handler", name)
		}
	}
	if ShellCacheCandidate(root, Entry{Path: filepath.Join(root, "..", "outside.pdf"), Name: "outside.pdf", InfoKnown: true, Size: 100}) {
		t.Fatal("outside root")
	}
}
