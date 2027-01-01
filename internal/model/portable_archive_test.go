package model

import "testing"

func TestPortableArchiveRoutingIsNotInternalSupport(t *testing.T) {
	for _, p := range []string{"demo.7z", "folder/archive.tar.gz", "photo.RAR", "disk.iso", "split.zip.001", "prefix.ZIP"} {
		if !IsPortableArchive(p) {
			t.Fatal(p)
		}
	}
	for _, p := range []string{"tool.exe", "notes.txt", "thing.zip.exe", "folder"} {
		if IsPortableArchive(p) {
			t.Fatal(p)
		}
	}
	if IsBrowseArchive("example.rar") {
		t.Fatal("internal reader must not claim RAR support")
	}
}
