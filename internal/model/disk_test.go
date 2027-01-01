package model

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestDiskUsage(t *testing.T) {
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "A"), 0700)
	os.WriteFile(filepath.Join(root, "A", "one"), make([]byte, 120), 0600)
	os.WriteFile(filepath.Join(root, "two"), make([]byte, 20), 0600)
	r := DiskUsage(context.Background(), root, 100)
	if r.Bytes != 140 || r.Files != 2 || r.Dirs != 1 || len(r.Items) != 2 || r.Items[0].Name != "A" {
		t.Fatal(r)
	}
	c, cancel := context.WithCancel(context.Background())
	cancel()
	if r := DiskUsage(c, root, 100); !r.Partial {
		t.Fatal("cancel ignored")
	}
}

func TestDiskTreeAreaAndIndex(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "A", "nest"), 0700)
	os.WriteFile(filepath.Join(root, "A", "nest", "notes.bin"), make([]byte, 120), 0600)
	os.WriteFile(filepath.Join(root, "B"), make([]byte, 80), 0600)
	r := DiskUsage(context.Background(), root, 100)
	if len(r.Visible("notes", false, false)) != 1 || r.Items[0].Bytes != 120 || !r.Items[0].Directory {
		t.Fatal(r)
	}
	tiles := DiskTiles(r.Items, Rect{0, 0, 300, 200})
	var area float64
	for _, v := range tiles {
		area += v.Rect.W * v.Rect.H
		want := 60000 * float64(v.Item.Bytes) / float64(r.Bytes)
		got := v.Rect.W * v.Rect.H
		if got-want > .01 || want-got > .01 {
			t.Fatal("wrong area", v)
		}
	}
	if area < 59999.99 || area > 60000.01 {
		t.Fatal(area)
	}
}

func TestDiskAllocatedHardlinksUnknownAndLimits(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"A", "B"} {
		if e := os.Mkdir(filepath.Join(root, d), 0700); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.WriteFile(filepath.Join(root, "A", "one"), make([]byte, 120), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Link(filepath.Join(root, "A", "one"), filepath.Join(root, "B", "alias")); e != nil {
		t.Skip(e)
	}
	if e := os.WriteFile(filepath.Join(root, "B", "unknown"), make([]byte, 50), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "B", "sparse"), make([]byte, 1000), 0600); e != nil {
		t.Fatal(e)
	}
	identity := AllocationIdentity{Volume: 1, FileID: [16]byte{42}}
	measure := func(_ *os.Root, rel string, info os.FileInfo) (AllocationMeasurement, error) {
		switch filepath.Base(rel) {
		case "one", "alias":
			return AllocationMeasurement{Bytes: 4096, Links: 2, Identity: identity}, nil
		case "sparse":
			return AllocationMeasurement{Bytes: 0, Links: 1}, nil
		default:
			return AllocationMeasurement{}, os.ErrPermission
		}
	}
	var observed bool
	report := DiskUsageMeasured(context.Background(), root, 100, measure, func(v DiskReport) {
		observed = true
		if !v.Allocated {
			t.Fatal("mode lost in progress")
		}
	})
	if !observed || !report.Allocated || !report.Partial || report.Bytes != 4096 || report.LogicalBytes != 1290 || report.UnknownAllocation != 1 || report.SharedLinks != 1 || report.Files != 4 || report.Dirs != 2 {
		t.Fatal(report)
	}
	for _, item := range report.Items {
		if item.Name == "A" && (item.Bytes != 4096 || item.LogicalBytes != 120) {
			t.Fatal(item)
		}
		if item.Name == "B" && (item.Bytes != 0 || item.LogicalBytes != 1170 || item.UnknownAllocation != 1 || item.SharedLinks != 1) {
			t.Fatal(item)
		}
	}
	if a := report.Visible("alias", false, false); len(a) != 1 || a[0].SharedLinks != 1 || a[0].Bytes != 0 {
		t.Fatal(a)
	}
	limited := DiskUsageMeasured(context.Background(), root, 1, measure, nil)
	if !limited.Partial || limited.Files+limited.Dirs > 1 {
		t.Fatal(limited)
	}
	logical := DiskUsage(context.Background(), root, 100)
	if logical.Bytes != 1290 || logical.Allocated {
		t.Fatal(logical)
	}
}
func TestDiskRejectsSymlinkAndUnknownIdentity(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if e := os.WriteFile(filepath.Join(outside, "secret"), []byte("never measure"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(outside, filepath.Join(root, "link")); e != nil {
		t.Skip(e)
	}
	if e := os.WriteFile(filepath.Join(root, "local"), []byte("abc"), 0600); e != nil {
		t.Fatal(e)
	}
	calls := 0
	r := DiskUsageMeasured(context.Background(), root, 100, func(_ *os.Root, rel string, _ os.FileInfo) (AllocationMeasurement, error) {
		calls++
		if rel != "local" {
			t.Fatalf("unexpected traversal: %s", rel)
		}
		return AllocationMeasurement{Bytes: 4096, Links: 2}, nil
	}, nil)
	if calls != 1 || r.Bytes != 0 || r.UnknownAllocation != 1 || r.Skipped != 1 || !r.Partial {
		t.Fatal(calls, r)
	}
	if result := DiskUsage(context.Background(), filepath.Join(root, "link"), 100); result.Err == "" || result.Files != 0 {
		t.Fatal(result)
	}
}
