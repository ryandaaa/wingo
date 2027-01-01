package model

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var ErrLoading = errors.New("loading directory")

type ListingRequest struct {
	Path       string
	Generation uint64
}
type ListingResult struct {
	ListingRequest
	Entries  []Entry
	Err      error
	Progress *ListingProgress
}
type ListingProgress struct {
	Stage       string
	Read, Total int
}

func (p ListingProgress) Label() string {
	if p.Stage == "metadata" {
		return fmt.Sprintf("Reading details (%d of %d items)", p.Read, p.Total)
	}
	if p.Stage == "enumerate" {
		return "Reading directory entries"
	}
	return "Waiting for a directory reader"
}

type ListingState struct {
	Progress   map[string]ListingProgress
	Generation uint64
	Cache      map[string]ListingResult
	Pending    map[string]uint64
	Queue      []ListingRequest
	Order      []string
}

func ReadListing(r ListingRequest) ListingResult { return ReadListingObserved(r, nil) }
func ReadListingObserved(r ListingRequest, emit func(ListingResult)) ListingResult {
	report := func(stage string, n, total int) {
		if emit != nil {
			emit(ListingResult{ListingRequest: r, Progress: &ListingProgress{Stage: stage, Read: n, Total: total}})
		}
	}
	report("enumerate", 0, 0)
	ds, err := os.ReadDir(r.Path)
	out := make([]Entry, 0, len(ds))
	if err != nil {
		return ListingResult{ListingRequest: r, Err: err}
	}
	report("metadata", 0, len(ds))
	last := time.Now()
	for i, d := range ds {
		v := Entry{Path: filepath.Join(r.Path, d.Name()), Name: d.Name(), Dir: d.IsDir(), Link: d.Type()&os.ModeSymlink != 0}
		if info, err := d.Info(); err == nil {
			v.InfoKnown = true
			v.Size = info.Size()
			v.Modified = info.ModTime()
		}
		out = append(out, v)
		if i == len(ds)-1 || time.Since(last) >= 100*time.Millisecond {
			report("metadata", i+1, len(ds))
			last = time.Now()
		}
	}
	return ListingResult{ListingRequest: r, Entries: out}
}
func (e *Explorer) readAsync(path string) ([]Entry, error) {
	l := &e.Listing
	if l.Cache == nil {
		l.Cache = map[string]ListingResult{}
		l.Pending = map[string]uint64{}
		l.Progress = map[string]ListingProgress{}
	}
	if v, ok := l.Cache[path]; ok {
		return v.Entries, v.Err
	}
	if _, ok := l.Pending[path]; !ok {
		r := ListingRequest{path, l.Generation}
		l.Pending[path] = r.Generation
		l.Queue = append(l.Queue, r)
	}
	return nil, ErrLoading
}
func (e *Explorer) TakeRequests() []ListingRequest {
	q := e.Listing.Queue
	e.Listing.Queue = nil
	return q
}
func (e *Explorer) ApplyListing(r ListingResult) bool {
	l := &e.Listing
	if r.Generation != l.Generation {
		return false
	}
	if _, ok := l.Pending[r.Path]; !ok {
		return false
	}
	if r.Progress != nil {
		if l.Progress == nil {
			l.Progress = map[string]ListingProgress{}
		}
		l.Progress[r.Path] = *r.Progress
		return true
	}
	delete(l.Progress, r.Path)
	delete(l.Pending, r.Path)
	l.Cache[r.Path] = r
	l.Order = append(l.Order, r.Path)
	if len(l.Order) > 24 {
		delete(l.Cache, l.Order[0])
		e.forgetSorted(l.Order[0])
		l.Order = l.Order[1:]
	}
	return true
}
func (e *Explorer) InvalidateListings() {
	e.Listing.Generation++
	e.Listing.Cache = map[string]ListingResult{}
	e.Listing.Pending = map[string]uint64{}
	e.Listing.Progress = map[string]ListingProgress{}
	e.Listing.Queue = nil
	e.Listing.Order = nil
	e.sorted = nil
	e.sortedOrder = nil
	e.Thumbnails.Invalidate()
}

type listingViewKey struct {
	Path, Query, Column string
	Gallery             bool
	Desc, Mixed         bool
}

func (e *Explorer) forgetSorted(path string) {
	for key := range e.sorted {
		if key.Path == path {
			delete(e.sorted, key)
		}
	}
	out := e.sortedOrder[:0]
	for _, key := range e.sortedOrder {
		if key.Path != path {
			out = append(out, key)
		}
	}
	e.sortedOrder = out
}
func (e *Explorer) ActiveSort() string {
	switch e.Tab().SortColumn {
	case "Date modified", "Type", "Size":
		return e.Tab().SortColumn
	default:
		return "Name"
	}
}
func (e *Explorer) SortDescending() bool { return e.Tab().Descending }
func (e *Explorer) FoldersFirst() bool   { return !e.Tab().MixedSorting }
func (e *Explorer) SortBy(column string) {
	switch column {
	case "Name", "Date modified", "Type", "Size":
		if e.ActiveSort() == column {
			e.Tab().Descending = !e.Tab().Descending
		} else {
			e.Tab().SortColumn = column
			e.Tab().Descending = column == "Date modified" || column == "Size"
		}
		e.Tab().Current.Scroll = 0
	case "Folders first":
		e.Tab().MixedSorting = !e.Tab().MixedSorting
		e.Tab().Current.Scroll = 0
	case "Ascending":
		e.Tab().Descending = false
	case "Descending":
		e.Tab().Descending = true
	}
}
func (v Entry) Kind() string {
	if v.Dir {
		return "Folder"
	}
	if v.Link {
		return "Link"
	}
	ext := strings.TrimPrefix(filepath.Ext(v.Name), ".")
	if ext == "" {
		return "File"
	}
	return strings.ToUpper(ext) + " file"
}
func (e *Explorer) EntryAt(path string) (Entry, bool) {
	if path == "" || !Inside(e.Root, path) {
		return Entry{}, false
	}
	var rows []Entry
	if e.Async {
		rows, _ = e.readAsync(filepath.Dir(path))
	} else {
		rows = ReadListing(ListingRequest{Path: filepath.Dir(path)}).Entries
	}
	for _, v := range rows {
		if v.Path == path {
			return v, true
		}
	}
	return Entry{}, false
}
func (e *Explorer) Read(path, query string) ([]Entry, error) {
	if path == "" {
		return nil, nil
	}
	key := listingViewKey{Path: path, Query: strings.ToLower(query), Column: e.ActiveSort(), Gallery: e.Tab().Special == "Gallery" && e.Tab().Current.Path == path, Desc: e.SortDescending(), Mixed: !e.FoldersFirst()}
	if e.Async {
		if v, ok := e.sorted[key]; ok {
			return v, nil
		}
	}
	var raw []Entry
	var err error
	if e.Async {
		raw, err = e.readAsync(path)
	} else {
		v := ReadListing(ListingRequest{Path: path})
		raw, err = v.Entries, v.Err
	}
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(raw))
	for _, v := range raw {
		if (!key.Gallery || (!v.Dir && !v.Link && IsPhoto(v.Name))) && strings.Contains(strings.ToLower(v.Name), key.Query) {
			out = append(out, v)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if !key.Mixed && a.Dir != b.Dir {
			return a.Dir
		}
		cmp := 0
		switch key.Column {
		case "Date modified":
			if a.Modified.Before(b.Modified) {
				cmp = -1
			} else if a.Modified.After(b.Modified) {
				cmp = 1
			}
		case "Type":
			cmp = strings.Compare(a.Kind(), b.Kind())
		case "Size":
			if a.Size < b.Size {
				cmp = -1
			} else if a.Size > b.Size {
				cmp = 1
			}
		}
		if cmp == 0 {
			cmp = naturalCompare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		}
		if cmp == 0 {
			cmp = strings.Compare(a.Name, b.Name)
		}
		if key.Desc {
			return cmp > 0
		}
		return cmp < 0
	})
	if e.Async {
		if e.sorted == nil {
			e.sorted = map[listingViewKey][]Entry{}
		}
		e.sorted[key] = out
		e.sortedOrder = append(e.sortedOrder, key)
		for len(e.sortedOrder) > 12 {
			delete(e.sorted, e.sortedOrder[0])
			e.sortedOrder = e.sortedOrder[1:]
		}
	}
	return out, nil
}

// Compare runs of decimal digits without converting to integers (a filename
// can contain an arbitrarily long number). Equal numeric values use length
// as a deterministic tie-break, so 2 precedes 02.
func naturalCompare(a, b string) int {
	digit := func(c byte) bool { return c >= '0' && c <= '9' }
	for len(a) > 0 && len(b) > 0 {
		if digit(a[0]) && digit(b[0]) {
			i, j := 1, 1
			for i < len(a) && digit(a[i]) {
				i++
			}
			for j < len(b) && digit(b[j]) {
				j++
			}
			an, bn := strings.TrimLeft(a[:i], "0"), strings.TrimLeft(b[:j], "0")
			if len(an) != len(bn) {
				if len(an) < len(bn) {
					return -1
				}
				return 1
			}
			if cmp := strings.Compare(an, bn); cmp != 0 {
				return cmp
			}
			if i != j {
				if i < j {
					return -1
				}
				return 1
			}
			a, b = a[i:], b[j:]
			continue
		}
		if a[0] != b[0] {
			if a[0] < b[0] {
				return -1
			}
			return 1
		}
		a, b = a[1:], b[1:]
	}
	return strings.Compare(a, b)
}

func (e *Explorer) ListingProgress(path string) ListingProgress {
	return e.Listing.Progress[path]
}
