package model

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ImportTextNotes creates independent library copies without mutating the
// original library or source files. A bad file aborts the whole batch.
func (l NoteLibrary) ImportTextNotes(paths []string, now time.Time) (NoteLibrary, string, error) {
	if len(paths) < 1 || len(paths) > 8 {
		return l, "", errors.New("Drop up to 8 text files")
	}
	next := l
	next.Notes = append([]LibraryNote(nil), l.Notes...)
	seen := map[string]bool{}
	last := ""
	total := 0
	for _, p := range paths {
		key := strings.ToLower(filepath.Clean(p))
		if seen[key] {
			continue
		}
		seen[key] = true
		switch strings.ToLower(filepath.Ext(p)) {
		case ".txt", ".md", ".log", ".ini", ".csv", ".json", ".xml":
		default:
			return l, "", errors.New("Only text files can be imported into Notes")
		}
		info, e := os.Lstat(p)
		if e != nil || !info.Mode().IsRegular() || !IndexItemAllowed(info) {
			return l, "", errors.New("Text file is unavailable or not a regular file")
		}
		n, e := OpenNote(p)
		if e != nil {
			return l, "", e
		}
		total += len(n.Text)
		if total > 4*MaxNoteBytes {
			return l, "", errors.New("Text import is limited to 4 MiB total")
		}
		title := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
		id, e := next.NewNote(now)
		if e != nil {
			return l, "", e
		}
		if e = next.Edit(id, title, n.Text, "", now); e != nil {
			return l, "", e
		}
		last = id
	}
	if e := next.validate(); e != nil {
		return l, "", e
	}
	return next, last, nil
}
