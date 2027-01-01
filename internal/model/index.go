package model

import (
	"container/heap"
	"context"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type IndexEntry struct {
	Path, Name           string
	Directory            bool
	lowerName, lowerPath string
}
type FileIndex struct {
	Root              string
	Volumes           []VolumeIndexStat
	NTFSRecords       map[string]map[uint64]NTFSName
	Entries           []IndexEntry
	Skipped           int
	Partial, Canceled bool
	Finished          time.Time
	Err               string
}
type IndexProgress struct{ Indexed, Inspected, Skipped int }

// IndexItemAllowed excludes links, offline placeholders and special files.
func IndexItemAllowed(info os.FileInfo) bool { return indexInfoAllowed(info) }

func BuildIndex(ctx context.Context, root string, limit int) FileIndex {
	return BuildIndexProgress(ctx, root, limit, nil)
}
func BuildIndexProgress(ctx context.Context, root string, limit int, progress func(IndexProgress)) FileIndex {
	f, err := os.OpenRoot(root)
	if err != nil {
		return FileIndex{Root: root, Err: err.Error(), Finished: time.Now()}
	}
	defer f.Close()
	return BuildIndexFromRoot(ctx, root, f, limit, progress)
}

// BuildIndexFromRoot reads names and directory metadata only, anchored to a
// previously opened root handle. Directory batches and recursion depth are
// bounded; no large ReadDir-all allocations, symlinks or content reads.
func BuildIndexFromRoot(ctx context.Context, root string, fs *os.Root, limit int, progress func(IndexProgress)) FileIndex {
	return BuildIndexFromRootFiltered(ctx, root, fs, limit, progress, nil)
}
func BuildIndexFromRootFiltered(ctx context.Context, root string, fs *os.Root, limit int, progress func(IndexProgress), exclude func(string) bool) FileIndex {
	result := FileIndex{Root: root}
	if limit <= 0 || limit > 250000 {
		limit = 250000
	}
	maxInspected := max(4096, limit*2)
	inspected := 0
	last := time.Time{}
	notify := func(force bool) {
		if progress == nil {
			return
		}
		now := time.Now()
		if force || last.IsZero() || now.Sub(last) >= 100*time.Millisecond {
			progress(IndexProgress{len(result.Entries), inspected, result.Skipped})
			last = now
		}
	}
	stop := func() bool {
		if ctx.Err() != nil {
			result.Canceled = true
			result.Partial = true
			return true
		}
		if len(result.Entries) >= limit || inspected >= maxInspected {
			result.Partial = true
			return true
		}
		return false
	}
	var walk func(string, int) bool
	walk = func(rel string, depth int) bool {
		if stop() {
			return false
		}
		if depth > 64 {
			result.Skipped++
			result.Partial = true
			return true
		}
		before, e := fs.Lstat(rel)
		if e != nil || !before.IsDir() || !indexInfoAllowed(before) {
			if rel == "." {
				if e != nil {
					result.Err = e.Error()
				} else {
					result.Err = "Index root is not an ordinary directory"
				}
				return false
			}
			result.Skipped++
			return true
		}
		f, e := fs.Open(rel)
		if e != nil {
			if rel == "." {
				result.Err = e.Error()
				return false
			}
			result.Skipped++
			return true
		}
		defer f.Close()
		after, e := f.Stat()
		if e != nil || !after.IsDir() || !os.SameFile(before, after) || !indexInfoAllowed(after) {
			if rel == "." {
				result.Err = "Index root changed during open"
				return false
			}
			result.Skipped++
			return true
		}
		for {
			if stop() {
				return false
			}
			batch, readErr := f.ReadDir(128)
			for _, d := range batch {
				if stop() {
					return false
				}
				inspected++
				name := d.Name()
				child := filepath.Join(rel, name)
				if exclude != nil && exclude(filepath.Join(root, child)) {
					result.Skipped++
					notify(false)
					continue
				}
				if !filepath.IsLocal(child) || d.Type()&os.ModeSymlink != 0 {
					result.Skipped++
					notify(false)
					continue
				}
				info, e := fs.Lstat(child)
				if e != nil || !indexInfoAllowed(info) || (!info.IsDir() && !info.Mode().IsRegular()) {
					result.Skipped++
					notify(false)
					continue
				}
				result.Entries = append(result.Entries, IndexEntry{Path: filepath.Join(root, child), Name: name, Directory: info.IsDir(), lowerName: strings.ToLower(name), lowerPath: strings.ToLower(filepath.ToSlash(child))})
				notify(false)
				if info.IsDir() && !walk(child, depth+1) {
					return false
				}
			}
			if readErr == io.EOF {
				return true
			}
			if readErr != nil {
				if rel == "." {
					result.Err = readErr.Error()
					return false
				}
				result.Skipped++
				return true
			}
			if len(batch) == 0 {
				return true
			}
		}
	}
	if fs == nil {
		result.Err = "Index root unavailable"
	} else {
		walk(".", 0)
	}
	if ctx.Err() != nil {
		result.Canceled = true
		result.Partial = true
	}
	notify(true)
	result.Finished = time.Now()
	return result
}

type indexMatch struct {
	e     IndexEntry
	score int
}

func better(a, b indexMatch) bool {
	if a.score != b.score {
		return a.score > b.score
	}
	if a.e.lowerName != b.e.lowerName {
		return a.e.lowerName < b.e.lowerName
	}
	return a.e.Path < b.e.Path
}

type matchHeap []indexMatch

func (h matchHeap) Len() int           { return len(h) }
func (h matchHeap) Less(i, j int) bool { return better(h[j], h[i]) }
func (h matchHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *matchHeap) Push(x any)        { *h = append(*h, x.(indexMatch)) }
func (h *matchHeap) Pop() any          { n := len(*h); v := (*h)[n-1]; *h = (*h)[:n-1]; return v }
func (i FileIndex) Global() bool       { return len(i.Volumes) > 0 }
func (i FileIndex) ContainsPath(path string) bool {
	if i.Global() {
		for _, v := range i.Volumes {
			if Inside(v.Root, path) {
				return true
			}
		}
		return false
	}
	return Inside(i.Root, path)
}
func (i FileIndex) Query(query string, maxItems int) []IndexEntry {
	v, _ := i.QueryContext(context.Background(), query, maxItems)
	return v
}
func (i FileIndex) QueryContext(ctx context.Context, query string, maxItems int) ([]IndexEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(query) > 2048 {
		return nil, nil
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil, nil
	}
	terms := strings.Fields(q)
	if len(terms) > 32 {
		return nil, nil
	}
	if maxItems <= 0 {
		maxItems = 64
	}
	maxItems = min(maxItems, 512)
	out := make(matchHeap, 0, maxItems)
	for n, e := range i.Entries {
		if n&255 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		name, path := e.lowerName, e.lowerPath
		if name == "" {
			name = strings.ToLower(e.Name)
			e.lowerName = name
		}
		if path == "" {
			path = e.Path
			if i.Root != "" {
				if rel, err := filepath.Rel(i.Root, path); err == nil && filepath.IsLocal(rel) {
					path = rel
				}
			}
			path = strings.ToLower(filepath.ToSlash(path))
			e.lowerPath = path
		}
		score, ok := 0, true
		for _, term := range terms {
			if strings.HasPrefix(term, "*.") {
				if !e.Directory && strings.EqualFold(filepath.Ext(e.Name), term[1:]) {
					score += 3
					continue
				}
				ok = false
				break
			}
			if strings.ContainsAny(term, "*?") {
				if ok, _ := filepath.Match(term, name); ok {
					score += 12
					continue
				}
				ok = false
				break
			}
			if name == term {
				score += 50
			} else if strings.HasPrefix(name, term) {
				score += 20
			} else if strings.Contains(name, term) {
				score += 10
			} else if strings.Contains(path, term) {
				score++
			} else {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		m := indexMatch{e, score}
		if len(out) < maxItems {
			heap.Push(&out, m)
		} else if better(m, out[0]) {
			out[0] = m
			heap.Fix(&out, 0)
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	sort.Slice(out, func(a, b int) bool { return better(out[a], out[b]) })
	result := make([]IndexEntry, 0, len(out))
	for _, m := range out {
		result = append(result, m.e)
	}
	return result, nil
}
