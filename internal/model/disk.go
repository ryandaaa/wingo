package model

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type DiskItem struct {
	Name, Path                     string
	Bytes, LogicalBytes            uint64
	Files, Dirs                    int
	UnknownAllocation, SharedLinks int
	Directory                      bool
}
type DiskReport struct {
	Root                           string
	Items, Nodes                   []DiskItem
	Capacity, Available            uint64
	IndexLimited, Allocated        bool
	Bytes, LogicalBytes            uint64
	Files, Dirs, Skipped           int
	UnknownAllocation, SharedLinks int
	Partial                        bool
	Err                            string
	Finished                       time.Time
}

// AllocationIdentity is an opaque volume serial and file identifier. Only
// multiply-linked files need an identity; absence means unknown allocation.
type AllocationIdentity struct {
	Volume uint64
	FileID [16]byte
}
type AllocationMeasurement struct {
	Bytes    uint64
	Links    uint32
	Identity AllocationIdentity
}
type DiskMeasurer func(root *os.Root, rel string, observed os.FileInfo) (AllocationMeasurement, error)

func DiskUsage(ctx context.Context, root string, limit int) DiskReport {
	return DiskUsageObserved(ctx, root, limit, nil)
}
func DiskUsageObserved(ctx context.Context, root string, limit int, emit func(DiskReport)) DiskReport {
	return DiskUsageMeasured(ctx, root, limit, nil, emit)
}

// Bounded directory enumeration for WalkDir. Unlike fs.ReadDir's all-at-once
// default this limits even a single directory with millions of names; it
// verifies the directory handle before enumeration and never reads contents.
type diskWalkFS struct {
	fs.FS
	anchor    *os.Root
	context   context.Context
	remaining int
	partial   *bool
}

func (w *diskWalkFS) Stat(name string) (fs.FileInfo, error) {
	return w.anchor.Lstat(filepath.FromSlash(name))
}
func (w *diskWalkFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if w.context.Err() != nil || w.remaining <= 0 {
		*w.partial = true
		return nil, nil
	}
	rel := filepath.FromSlash(name)
	observed, e := w.anchor.Lstat(rel)
	if e != nil {
		return nil, e
	}
	if !observed.IsDir() || !IndexItemAllowed(observed) {
		return nil, errors.New("Directory changed or is not local")
	}
	f, e := w.anchor.Open(rel)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	current, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !current.IsDir() || !IndexItemAllowed(current) || !os.SameFile(observed, current) {
		return nil, errors.New("Directory changed during scan")
	}
	var entries []fs.DirEntry
	for {
		if w.context.Err() != nil {
			*w.partial = true
			break
		}
		batch, e := f.ReadDir(min(512, w.remaining+1))
		take := min(len(batch), w.remaining)
		entries = append(entries, batch[:take]...)
		w.remaining -= take
		if take < len(batch) {
			*w.partial = true
			break
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return entries, e
		}
		if len(batch) == 0 {
			break
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	return entries, nil
}

// DiskUsageMeasured traverses regular local files, anchored to the chosen
// root. A nil measurement function selects logical sizes. The physical mode
// counts identical hardlink allocation once and keeps logical size separate.
func DiskUsageMeasured(ctx context.Context, root string, limit int, measure DiskMeasurer, emit func(DiskReport)) DiskReport {
	r := DiskReport{Root: root, Allocated: measure != nil}
	finish := func(err error) DiskReport {
		if err != nil {
			r.Err = err.Error()
		}
		r.Finished = time.Now()
		return r
	}
	if limit <= 0 {
		limit = 500000
	}
	limit = min(limit, 500000)
	if emit != nil {
		emit(r)
	}
	if ctx.Err() != nil {
		r.Partial = true
		return finish(nil)
	}
	before, err := os.Lstat(root)
	if err != nil {
		return finish(err)
	}
	if !before.IsDir() || !IndexItemAllowed(before) {
		return finish(errors.New("Choose an ordinary local directory, not a link or offline placeholder."))
	}
	// Prime path-derived identity before opening the root (Windows may use
	// a metadata handle with an exclusive share mode to resolve the ID).
	if !os.SameFile(before, before) {
		return finish(errors.New("The selected folder identity could not be verified."))
	}
	anchor, err := os.OpenRoot(root)
	if err != nil {
		return finish(err)
	}
	defer anchor.Close()
	after, err := anchor.Stat(".")
	if err != nil || !IndexItemAllowed(after) || !os.SameFile(before, after) {
		return finish(errors.New("The selected folder changed before the scan started."))
	}
	items := map[string]*DiskItem{}
	nodes := map[string]*DiskItem{}
	seen := map[AllocationIdentity]bool{}
	const indexLimit = 100000
	last := time.Now()
	inspected := 0
	walker := &diskWalkFS{FS: anchor.FS(), anchor: anchor, context: ctx, remaining: limit, partial: &r.Partial}
	err = fs.WalkDir(walker, ".", func(rel string, d fs.DirEntry, walkErr error) error {
		if emit != nil && time.Since(last) >= 125*time.Millisecond {
			emit(r)
			last = time.Now()
		}
		if ctx.Err() != nil || inspected >= limit {
			r.Partial = true
			return fs.SkipAll
		}
		if walkErr != nil {
			if rel == "." {
				return walkErr
			}
			r.Skipped++
			r.Partial = true
			return nil
		}
		if rel == "." {
			return nil
		}
		inspected++
		info, e := d.Info()
		if e != nil || !IndexItemAllowed(info) {
			r.Skipped++
			r.Partial = true
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		// Guard traversal before descending and keep paths rooted.
		if strings.Count(rel, "/") >= 64 {
			r.Skipped++
			r.Partial = true
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		local := filepath.FromSlash(rel)
		p := filepath.Join(root, local)
		name := strings.Split(rel, "/")[0]
		item := items[name]
		if item == nil {
			item = &DiskItem{Name: name, Path: filepath.Join(root, name), Directory: d.IsDir() || local != name}
			items[name] = item
		}
		if len(nodes) < indexLimit {
			nodes[p] = &DiskItem{Name: d.Name(), Path: p, Directory: d.IsDir()}
		} else {
			r.IndexLimited = true
		}
		if d.IsDir() {
			r.Dirs++
			item.Dirs++
			for k := p; k != root; k = filepath.Dir(k) {
				if v := nodes[k]; v != nil {
					v.Dirs++
				}
				if filepath.Dir(k) == k {
					break
				}
			}
			return nil
		}
		logical := uint64(max(0, info.Size()))
		size := logical
		unknown, shared := 0, 0
		if measure != nil {
			m, e := measure(anchor, local, info)
			switch {
			case e != nil || m.Links == 0 || (m.Links > 1 && m.Identity.FileID == [16]byte{}):
				size = 0
				unknown = 1
				r.Partial = true
			case m.Links > 1 && seen[m.Identity]:
				size = 0
				shared = 1
			default:
				size = m.Bytes
				if m.Links > 1 {
					seen[m.Identity] = true
				}
			}
		}
		r.Bytes += size
		r.LogicalBytes += logical
		r.Files++
		r.UnknownAllocation += unknown
		r.SharedLinks += shared
		update := func(v *DiskItem) {
			v.Bytes += size
			v.LogicalBytes += logical
			v.Files++
			v.UnknownAllocation += unknown
			v.SharedLinks += shared
		}
		update(item)
		for k := p; k != root; k = filepath.Dir(k) {
			if v := nodes[k]; v != nil {
				update(v)
			}
			if filepath.Dir(k) == k {
				break
			}
		}
		return nil
	})
	for _, v := range items {
		r.Items = append(r.Items, *v)
	}
	sort.Slice(r.Items, func(i, j int) bool {
		if r.Items[i].Bytes != r.Items[j].Bytes {
			return r.Items[i].Bytes > r.Items[j].Bytes
		}
		return r.Items[i].Name < r.Items[j].Name
	})
	for _, v := range nodes {
		r.Nodes = append(r.Nodes, *v)
	}
	return finish(err)
}

// DiskTile contains the precise binary subdivision used in the design. It
// assigns actual measured logical bytes, and never adds fictitious space.
type DiskTile struct {
	Item  DiskItem
	Rect  Rect
	Color int
}

func DiskTiles(items []DiskItem, r Rect) []DiskTile {
	var xs []DiskTile
	for i, v := range items {
		if v.Bytes > 0 {
			xs = append(xs, DiskTile{Item: v, Color: i})
		}
	}
	var out []DiskTile
	var split func([]DiskTile, Rect)
	split = func(ls []DiskTile, q Rect) {
		if len(ls) == 0 || q.W <= 0 || q.H <= 0 {
			return
		}
		if len(ls) == 1 {
			ls[0].Rect = q
			out = append(out, ls[0])
			return
		}
		total := float64(0)
		for _, v := range ls {
			total += float64(v.Item.Bytes)
		}
		k, sum := 1, float64(ls[0].Item.Bytes)
		abs := func(v float64) float64 {
			if v < 0 {
				return -v
			}
			return v
		}
		for k < len(ls)-1 && abs(sum+float64(ls[k].Item.Bytes)-total/2) < abs(sum-total/2) {
			sum += float64(ls[k].Item.Bytes)
			k++
		}
		f := sum / total
		a, b := q, q
		if q.W >= q.H {
			a.W = q.W * f
			b.X = q.X + a.W
			b.W = q.W - a.W
		} else {
			a.H = q.H * f
			b.Y = q.Y + a.H
			b.H = q.H - a.H
		}
		split(ls[:k], a)
		split(ls[k:], b)
	}
	split(xs, r)
	return out
}
func (r DiskReport) Visible(query string, byName, reverse bool) []DiskItem {
	src := r.Items
	if strings.TrimSpace(query) != "" && len(r.Nodes) > 0 {
		src = r.Nodes
	}
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]DiskItem, 0, len(src))
	for _, v := range src {
		if q == "" || strings.Contains(strings.ToLower(v.Name), q) {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if byName && a.Name != b.Name {
			if reverse {
				return a.Name > b.Name
			}
			return a.Name < b.Name
		}
		if !byName && a.Bytes != b.Bytes {
			if reverse {
				return a.Bytes < b.Bytes
			}
			return a.Bytes > b.Bytes
		}
		return a.Path < b.Path
	})
	return out
}
