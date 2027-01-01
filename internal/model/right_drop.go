package model

import (
	"errors"
	"path/filepath"
	"strings"
)

// Right-drag requires a separate explicit menu choice. Nothing is moved on
// button release; only an ordinary child folder of the current editable view
// may be the destination. Source entries are the captured visible selection.
type RightFileDrop struct {
	Root, Parent, Destination string
	Tab                       int
	Entries                   []Entry
}

func (d RightFileDrop) Plan(op string, rows []Entry) (LiveFilePlan, error) {
	p := LiveFilePlan{Root: d.Root, Destination: d.Destination, Op: op}
	if op != "copy" && op != "move" {
		return p, errors.New("Choose Copy or Move")
	}
	if len(d.Entries) == 0 || len(d.Entries) > 128 || d.Parent == "" || !Inside(d.Root, d.Parent) || !Inside(d.Root, d.Destination) || strings.EqualFold(d.Parent, d.Destination) {
		return p, errors.New("Choose an ordinary destination folder")
	}
	if resolved, ok := FileDropFolder(d.Parent, "go:"+d.Destination, false, rows); !ok || !strings.EqualFold(resolved, d.Destination) {
		return p, errors.New("Destination folder changed")
	}
	byPath := map[string]Entry{}
	for _, e := range rows {
		byPath[e.Path] = e
	}
	seen := map[string]bool{}
	for _, source := range d.Entries {
		now, ok := byPath[source.Path]
		if !ok || seen[source.Path] || !source.InfoKnown || now.Link || !now.InfoKnown || now.Dir != source.Dir ||
			!strings.EqualFold(filepath.Dir(now.Path), d.Parent) || Inside(now.Path, d.Destination) ||
			now.Size != source.Size || !now.Modified.Equal(source.Modified) {
			return p, errors.New("Selection changed or includes destination")
		}
		seen[source.Path] = true
		p.Sources = append(p.Sources, source.Path)
	}
	return p, nil
}
