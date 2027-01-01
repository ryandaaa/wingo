package model

import (
	"path/filepath"
	"strings"
)

// FileKindIcon is a semantic fallback from the bundled icon family, not
// the paper glyph for every file. Markdown in particular keeps its reading
// symbol even when Windows' default association is only a generic document.
func FileKindIcon(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown", ".mdown", ".pdf", ".epub", ".fb2", ".mobi", ".azw3":
		return "book-open"
	case ".doc", ".docx", ".odt", ".rtf", ".txt", ".log":
		return "notebook-pen"
	case ".go", ".rs", ".py", ".js", ".ts", ".cpp", ".c", ".h", ".html", ".css", ".sh", ".cmd", ".bat", ".ps1", ".json", ".yaml", ".yml", ".toml", ".xml", ".ini", ".sql":
		return "terminal"
	case ".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp", ".svg", ".heic", ".heif", ".tif", ".tiff":
		return "image"
	case ".zip", ".7z", ".rar", ".tar", ".gz", ".xz", ".cbz", ".cbr":
		return "file-archive"
	case ".mp3", ".wav", ".flac", ".ogg", ".m4a", ".aac", ".opus":
		return "music"
	case ".mp4", ".mkv", ".avi", ".mov", ".webm", ".m4v", ".wmv":
		return "video"
	case ".xlsx", ".xls", ".csv", ".tsv", ".ods":
		return "sheet"
	case ".ppt", ".pptx", ".odp":
		return "layout-grid"
	case ".exe", ".msi", ".apk":
		return "monitor"
	}
	return "file"
}
func PreferSemanticFileIcon(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown", ".mdown":
		return true
	}
	return false
}
