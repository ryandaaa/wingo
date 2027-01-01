package model

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func makeTestTar(t *testing.T, gz bool, headers []*tar.Header) string {
	t.Helper()
	var b bytes.Buffer
	var w io.Writer = &b
	var zip *gzip.Writer
	if gz {
		zip = gzip.NewWriter(w)
		w = zip
	}
	tw := tar.NewWriter(w)
	for _, h := range headers {
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg || h.Typeflag == tar.TypeRegA || h.Typeflag == 0 {
			if _, err := tw.Write(bytes.Repeat([]byte("x"), int(h.Size))); err != nil {
				t.Fatal(err)
			}
		}
	}
	if e := tw.Close(); e != nil {
		t.Fatal(e)
	}
	if zip != nil {
		if e := zip.Close(); e != nil {
			t.Fatal(e)
		}
	}
	name := "test.tar"
	if gz {
		name += ".gz"
	}
	p := filepath.Join(t.TempDir(), name)
	if e := os.WriteFile(p, b.Bytes(), 0600); e != nil {
		t.Fatal(e)
	}
	return p
}
func TestArchiveTarBrowseExtractSelection(t *testing.T) {
	for _, gz := range []bool{false, true} {
		t.Run(map[bool]string{false: "tar", true: "tar.gz"}[gz], func(t *testing.T) {
			p := makeTestTar(t, gz, []*tar.Header{{Name: "docs/a.txt", Mode: 0600, Size: 7, ModTime: time.Now()}, {Name: "docs/b.txt", Mode: 0600, Size: 3}, {Name: "empty/", Typeflag: tar.TypeDir, Mode: 0700}, {Name: "readme.txt", Mode: 0600, Size: 2}})
			a := LoadArchive(p)
			if a.Error != "" || a.Total != 12 || len(a.Visible()) != 3 || a.PackedEntriesKnown() {
				t.Fatalf("%+v", a)
			}
			if ArchiveBase(p) != "test" {
				t.Fatal(ArchiveBase(p))
			}
			st, _ := os.Stat(p)
			if a.Compressed != uint64(st.Size()) {
				t.Fatal("wrong physical archive size")
			}
			var progress []ArchiveProgress
			d, e := ExtractArchiveSelectionObserved(context.Background(), p, t.TempDir(), []string{"docs/a.txt", "empty"}, func(p ArchiveProgress) { progress = append(progress, p) })
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(filepath.Join(d, "docs", "a.txt"))
			if e != nil || string(b) != "xxxxxxx" {
				t.Fatal(string(b), e)
			}
			if _, e = os.Stat(filepath.Join(d, "docs", "b.txt")); !os.IsNotExist(e) {
				t.Fatal("unselected member written", e)
			}
			if st, e = os.Stat(filepath.Join(d, "empty")); e != nil || !st.IsDir() {
				t.Fatal("empty directory missing", e)
			}
			end := progress[len(progress)-1]
			if end.Done != 2 || end.Count != 2 || end.Bytes != 7 || end.TotalBytes != 7 {
				t.Fatal(end)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if d, e = ExtractArchiveSelectionObserved(ctx, p, t.TempDir(), nil, nil); e == nil || d != "" {
				t.Fatal("cancelled extraction", d, e)
			}
		})
	}
}
func TestArchiveTarRejectUnsafeAndCorrupt(t *testing.T) {
	tests := [][]*tar.Header{
		{{Name: "../escape", Mode: 0600, Size: 1}},
		{{Name: "a", Typeflag: tar.TypeSymlink, Linkname: "../escape", Mode: 0777}},
		{{Name: "a", Typeflag: tar.TypeLink, Linkname: "b", Mode: 0777}},
		{{Name: "a", Mode: 0600, Size: 1}, {Name: "a/b", Mode: 0600, Size: 1}},
		{{Name: "A/x", Mode: 0600, Size: 1}, {Name: "a/y", Mode: 0600, Size: 1}},
		{{Name: "a", Mode: 0600, Size: 1}, {Name: "A", Mode: 0600, Size: 1}},
	}
	for _, v := range tests {
		p := makeTestTar(t, true, v)
		if a := LoadArchive(p); a.Error == "" {
			t.Fatalf("accepted %+v", v)
		}
		parent := t.TempDir()
		if dest, e := ExtractArchiveSelectionObserved(context.Background(), p, parent, nil, nil); e == nil || dest != "" {
			t.Fatal("unsafe extract", dest, e)
		}
		if entries, _ := os.ReadDir(parent); len(entries) != 0 {
			t.Fatal("partial folders", entries)
		}
	}
	p := makeTestTar(t, true, []*tar.Header{{Name: "file", Mode: 0600, Size: 10}})
	b, _ := os.ReadFile(p)
	b[len(b)-5] ^= 0xf0
	os.WriteFile(p, b, 0600)
	if a := LoadArchive(p); a.Error == "" {
		t.Fatal("gzip checksum ignored")
	}
	if d, e := ExtractArchive(context.Background(), p); d != "" || e == nil {
		t.Fatal("corrupt archive extracted", d, e)
	}
}
func workerFixture(t *testing.T, name string, extract bool, selected []string) (Archive, *bytes.Reader, error) {
	t.Helper()
	p, e := filepath.Abs(filepath.Join("testdata", name))
	if e != nil {
		t.Fatal(e)
	}
	var request, response bytes.Buffer
	if e = WriteSevenZipRequest(&request, p, extract, selected); e != nil {
		t.Fatal(e)
	}
	e = RunSevenZipWorker(&request, &response)
	if e != nil {
		return Archive{}, nil, e
	}
	r := bytes.NewReader(response.Bytes())
	a, e := ReadSevenZipResponse(r, p)
	return a, r, e
}
func TestArchiveSevenZipWorkerListAndExtract(t *testing.T) {
	name := "sevenzip-file-and-empty.7z"
	a, _, e := workerFixture(t, name, false, nil)
	if e != nil || len(a.Entries) < 2 || a.PackedEntriesKnown() {
		t.Fatalf("%+v %v", a, e)
	}
	var picked string
	for _, v := range a.Entries {
		if !v.Directory && v.Size > 0 {
			picked = v.Name
			break
		}
	}
	if picked == "" {
		t.Fatal("fixture lacks content", a.Entries)
	}
	a, r, e := workerFixture(t, name, true, []string{picked})
	if e != nil {
		t.Fatal(e)
	}
	remaining := r.Len()
	dest, e := ExtractSevenZipResponse(context.Background(), a.Path, t.TempDir(), []string{picked}, a, r, func() error {
		if r.Len() != 0 {
			return errors.New("unexpected tail")
		}
		return nil
	}, nil)
	if e != nil {
		t.Fatal(e)
	}
	st, e := os.Stat(filepath.Join(dest, filepath.FromSlash(picked)))
	if e != nil || st.Size() != int64(remaining) {
		t.Fatal(st, e)
	}
	if _, _, e = workerFixture(t, name, true, []string{"../escape"}); e == nil {
		t.Fatal("unsafe selection")
	}
}
func TestArchiveSevenZipFailureRollsBack(t *testing.T) {
	a, r, e := workerFixture(t, "sevenzip-t0.7z", true, nil)
	if e != nil {
		t.Fatal(e)
	}
	parent := t.TempDir()
	if d, e := ExtractSevenZipResponse(context.Background(), a.Path, parent, nil, a, r, func() error { return errors.New("worker failed") }, nil); d != "" || e == nil {
		t.Fatal("failure committed", d, e)
	}
	if v, _ := os.ReadDir(parent); len(v) != 0 {
		t.Fatal("partial folder remained")
	}
	// A corrupt framed response cannot make host output outside the new root.
	var b bytes.Buffer
	archiveFrameWrite(&b, SevenZipWorkerResponse{Entries: []ArchiveEntry{{Name: "../bad", Size: 1}}, Total: 1, Packed: 1})
	if _, e = ReadSevenZipResponse(&b, "bad.7z"); e == nil {
		t.Fatal("invalid response accepted")
	}
	var tooLarge [4]byte
	for i := range tooLarge {
		tooLarge[i] = 255
	}
	if _, e = ReadSevenZipResponse(bytes.NewReader(tooLarge[:]), "bad.7z"); e == nil {
		t.Fatal("oversized response accepted")
	}
	p := filepath.Join(t.TempDir(), "bad.7z")
	os.WriteFile(p, []byte("not 7z"), 0600)
	b.Reset()
	var request bytes.Buffer
	WriteSevenZipRequest(&request, p, false, nil)
	if e = RunSevenZipWorker(&request, &b); e != nil {
		t.Fatal(e)
	}
	if _, e = ReadSevenZipResponse(&b, p); e == nil || !strings.Contains(e.Error(), "7z") {
		t.Fatal(e)
	}
}

func TestArchiveGeneratedFixtureParity(t *testing.T) {
	p, e := filepath.Abs(filepath.Join("testdata", "Bloom assets.tar.gz"))
	if e != nil {
		t.Fatal(e)
	}
	ref := LoadArchive(p)
	if ref.Error != "" || len(ref.Entries) != 7 {
		t.Fatal(ref)
	}
	a, r, e := workerFixture(t, "Bloom assets.7z", true, nil)
	if e != nil || a.Total != ref.Total || len(a.Entries) != len(ref.Entries) {
		t.Fatal(a, e)
	}
	dest, e := ExtractSevenZipResponse(context.Background(), a.Path, t.TempDir(), nil, a, r, func() error {
		if r.Len() != 0 {
			return errors.New("unexpected tail")
		}
		return nil
	}, nil)
	if e != nil {
		t.Fatal(e)
	}
	tarDest, e := ExtractArchiveSelectionObserved(context.Background(), p, t.TempDir(), nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range ref.Entries {
		one, e := os.ReadFile(filepath.Join(dest, filepath.FromSlash(v.Name)))
		if e != nil {
			t.Fatal(e)
		}
		two, e := os.ReadFile(filepath.Join(tarDest, filepath.FromSlash(v.Name)))
		if e != nil || !bytes.Equal(one, two) || uint64(len(one)) != v.Size {
			t.Fatalf("mismatched %s: %v", v.Name, e)
		}
	}
}
