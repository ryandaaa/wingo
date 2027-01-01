package model

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func contentZip(t *testing.T, name, xml string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, e := z.Create(name)
	if e != nil {
		t.Fatal(e)
	}
	w.Write([]byte(xml))
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func TestContentQueryAndOffice(t *testing.T) {
	root := filepath.Join(t.TempDir(), "My docs")
	q, e := ParseContentQuery("TEXT:annual report *.DOCX \"" + root + "\"")
	if e != nil || q.Phrase != "annual report" || q.Extension != ".docx" || q.Folder != root {
		t.Fatalf("%+v %v", q, e)
	}
	for _, bad := range []string{"text:", "text:x", "text:\"open", "text:report *.md *.txt", "name:report"} {
		if _, e = ParseContentQuery(bad); e == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	for _, c := range []struct{ name, member, xml string }{
		{"x.docx", "word/document.xml", "<document><p><r><t>annual </t></r><r><t>report</t></r></p></document>"},
		{"x.pptx", "ppt/slides/slide1.xml", "<slide><t>annual report</t></slide>"},
		{"x.xlsx", "xl/sharedStrings.xml", "<sst><si><t>Annual report</t></si></sst>"},
		{"x.odt", "content.xml", "<doc><p>Annual report</p></doc>"}} {
		b := contentZip(t, c.member, c.xml)
		ok, e := ContentMatches(c.name, b, "annual report")
		if e != nil || !ok {
			t.Fatalf("%s %v %v", c.name, ok, e)
		}
	}
	b := contentZip(t, "word/document.xml", "<x>"+strings.Repeat("a", ContentFileLimit+1)+"</x>")
	if _, e = ContentMatches("x.docx", b, "annual"); e == nil {
		t.Fatal("inflated ZIP not bounded")
	}
	if ok, e := ContentMatches("x.txt", []byte{0xff, 0xfe, 'A', 0, 'B', 0}, "ab"); !ok || e != nil {
		t.Fatalf("UTF16 %v %v", ok, e)
	}
	if _, e := ContentMatches("x.txt", []byte{0, 1, 2}, "ab"); e == nil {
		t.Fatal("binary not rejected")
	}
}
func TestContentSearchScopedAndBounded(t *testing.T) {
	root := t.TempDir()
	d := filepath.Join(root, "selected")
	os.Mkdir(d, 0700)
	for _, n := range []string{"selected/one.md", "selected/two.txt", "outside.md"} {
		os.WriteFile(filepath.Join(root, n), []byte("Annual report"), 0600)
	}
	os.WriteFile(filepath.Join(d, "unsupported.pdf"), []byte("Annual report"), 0600)
	fs, e := os.OpenRoot(root)
	if e != nil {
		t.Fatal(e)
	}
	defer fs.Close()
	i := BuildIndex(context.Background(), root, 100)
	read := func(path string, b int64) ([]byte, error) {
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return nil, e
		}
		return ReadContentFile(fs, rel, b)
	}
	rows, p, e := i.SearchContent(context.Background(), "text:annual report *.md \""+d+"\"", read, nil)
	if e != nil || len(rows) != 1 || rows[0].Name != "one.md" || p.Scanned != 1 || p.Matched != 1 {
		t.Fatalf("%+v %+v %v", rows, p, e)
	}
	rows, p, e = i.SearchContent(context.Background(), "text:annual report \""+d+"\"", read, nil)
	if e != nil || len(rows) != 2 || p.Skipped != 1 || !p.Partial {
		t.Fatalf("%+v %+v %v", rows, p, e)
	}
	_, p, _ = i.SearchContent(context.Background(), "text:annual report \""+filepath.Dir(root)+"\"", read, nil)
	if p.Message == "" {
		t.Fatal("out of scope missing warning")
	}
	if _, e = ReadContentFile(fs, "../elsewhere.txt", 100); e == nil {
		t.Fatal("traversal accepted")
	}
	if e = os.Symlink(filepath.Join(d, "one.md"), filepath.Join(root, "link.md")); e == nil {
		if _, e = ReadContentFile(fs, "link.md", 100); e == nil {
			t.Fatal("symlink accepted")
		}
	}
	if _, e = ReadContentFile(fs, "selected/one.md", 5); e == nil {
		t.Fatal("read budget ignored")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, e = i.SearchContent(ctx, "text:annual", read, nil); e == nil {
		t.Fatal("cancel ignored")
	}
}
func TestContentProgressGeneration(t *testing.T) {
	s := New(t.TempDir())
	s.NativeMode = true
	s.Explorer.Async = true
	s.Query = "text:report"
	root := t.TempDir()
	s.Explorer.Root = root
	s.Index = BuildIndex(context.Background(), root, 100)
	k, ok := s.CurrentIndexQuery()
	if !ok || !s.ApplyContentProgress(k, ContentProgress{Scanned: 3}) || s.ContentProgressCurrent().Scanned != 3 {
		t.Fatal("current progress missing")
	}
	s.Query = "text:new"
	if s.ApplyContentProgress(k, ContentProgress{Scanned: 10}) || s.ContentProgressCurrent().Scanned != 0 {
		t.Fatal("stale progress exposed")
	}
}
