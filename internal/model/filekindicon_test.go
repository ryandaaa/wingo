package model

import "testing"

func TestFileKindIconSemantic(t *testing.T) {
	for name, want := range map[string]string{"README.md": "book-open", "book.EPUB": "book-open", "draft.txt": "notebook-pen", "main.go": "terminal", "data.json": "terminal", "slides.pptx": "layout-grid", "budget.xlsx": "sheet", "album.flac": "music", "movie.mkv": "video", "photo.png": "image", "bundle.zip": "file-archive"} {
		if got := FileKindIcon(name); got != want {
			t.Fatalf("%s: got %s want %s", name, got, want)
		}
	}
	if !PreferSemanticFileIcon("README.MD") || PreferSemanticFileIcon("budget.xlsx") {
		t.Fatal("Markdown preference")
	}
}
