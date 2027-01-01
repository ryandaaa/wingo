package model

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

const ContentFileLimit = 4 << 20
const ContentScanBudget = 64 << 20
const ContentCandidateLimit = 10000

type ContentQuery struct{ Phrase, Extension, Folder string }
type ContentProgress struct {
	Scanned, Matched, Skipped int
	Bytes                     int64
	Partial                   bool
	Message                   string
}

func IsContentSearch(q string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(q)), "text:")
}

// Quotes preserve a phrase or directory containing spaces; a trailing *.ext
// and an absolute local folder are filters, not part of the phrase.
func ParseContentQuery(input string) (ContentQuery, error) {
	var q ContentQuery
	input = strings.TrimSpace(input)
	if !IsContentSearch(input) || len(input) > 2048 {
		return q, errors.New("Use text:phrase [*.ext] [folder]")
	}
	input = strings.TrimSpace(input[5:])
	var tokens []string
	var b strings.Builder
	quoted := false
	for _, r := range input {
		if r == '"' {
			quoted = !quoted
			continue
		}
		if !quoted && (r == ' ' || r == '\t') {
			if b.Len() > 0 {
				tokens = append(tokens, b.String())
				b.Reset()
			}
			continue
		}
		b.WriteRune(r)
	}
	if quoted {
		return q, errors.New("Finish the closing quote")
	}
	if b.Len() > 0 {
		tokens = append(tokens, b.String())
	}
	if len(tokens) > 32 {
		return q, errors.New("Too many search filters")
	}
	var phrase []string
	for _, t := range tokens {
		if strings.HasPrefix(t, "*.") && !strings.ContainsAny(t[2:], "*?/\\") && len(t) > 2 {
			if q.Extension != "" {
				return q, errors.New("Use one file extension filter")
			}
			q.Extension = strings.ToLower(t[1:])
			continue
		}
		if filepath.IsAbs(t) {
			if q.Folder != "" {
				return q, errors.New("Use one folder filter")
			}
			q.Folder = filepath.Clean(t)
			continue
		}
		phrase = append(phrase, t)
	}
	q.Phrase = strings.ToLower(strings.Join(phrase, " "))
	if utf8.RuneCountInString(q.Phrase) < 2 {
		return q, errors.New("Enter at least two characters after text:")
	}
	return q, nil
}
func ContentSupported(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt", ".md", ".markdown", ".csv", ".tsv", ".log", ".json", ".xml", ".yaml", ".yml", ".ini", ".cfg", ".html", ".htm", ".css", ".js", ".ts", ".jsx", ".tsx", ".go", ".rs", ".py", ".java", ".kt", ".c", ".cpp", ".h", ".hpp", ".cs", ".sh", ".ps1", ".bat", ".cmd", ".sql", ".toml", ".tex", ".srt", ".vtt", ".docx", ".pptx", ".xlsx", ".odt", ".ods", ".odp", ".pdf":
		return true
	}
	return false
}

// Text is inspected transiently, never returned, cached, sent, or persisted.
// Office/ODF text is extracted from bounded ZIP members; no macro execution.
func ContentMatches(name string, data []byte, phrase string) (bool, error) {
	if len(data) > ContentFileLimit {
		return false, errors.New("File exceeds content search limit")
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".pdf":
		return PDFContentMatch(data, phrase)
	case ".docx", ".pptx", ".xlsx", ".odt", ".ods", ".odp":
		z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if e != nil {
			return false, e
		}
		if len(z.File) > 4096 {
			return false, errors.New("Too many archive entries")
		}
		budget := int64(ContentFileLimit)
		for _, f := range z.File {
			n := f.Name
			selected := ext == ".docx" && (n == "word/document.xml" || strings.HasPrefix(n, "word/header") || strings.HasPrefix(n, "word/footer")) || ext == ".pptx" && strings.HasPrefix(n, "ppt/slides/slide") || ext == ".xlsx" && (n == "xl/sharedStrings.xml" || strings.HasPrefix(n, "xl/worksheets/sheet")) || (ext == ".odt" || ext == ".ods" || ext == ".odp") && n == "content.xml"
			if !selected || !strings.HasSuffix(n, ".xml") {
				continue
			}
			if budget <= 0 || f.UncompressedSize64 > uint64(budget) {
				return false, errors.New("Document text exceeds limit")
			}
			r, e := f.Open()
			if e != nil {
				return false, e
			}
			raw, e := io.ReadAll(io.LimitReader(r, budget+1))
			r.Close()
			if e != nil {
				return false, e
			}
			budget -= int64(len(raw))
			if budget < 0 {
				return false, errors.New("Document text exceeds limit")
			}
			d := xml.NewDecoder(bytes.NewReader(raw))
			var out strings.Builder
			for {
				token, e := d.Token()
				if e == io.EOF {
					break
				}
				if e != nil {
					return false, e
				}
				switch v := token.(type) {
				case xml.CharData:
					out.Write(v)
				case xml.EndElement:
					if v.Name.Local == "p" || v.Name.Local == "row" || v.Name.Local == "si" || v.Name.Local == "c" {
						out.WriteByte(' ')
					}
				}
			}
			if strings.Contains(strings.ToLower(strings.Join(strings.Fields(out.String()), " ")), phrase) {
				return true, nil
			}
		}
		return false, nil
	default:
		var t string
		if len(data) >= 2 && (bytes.HasPrefix(data, []byte{0xff, 0xfe}) || bytes.HasPrefix(data, []byte{0xfe, 0xff})) {
			if len(data)%2 != 0 {
				return false, errors.New("Invalid UTF-16")
			}
			u := make([]uint16, (len(data)-2)/2)
			for i := range u {
				if data[0] == 0xff {
					u[i] = binary.LittleEndian.Uint16(data[2+i*2:])
				} else {
					u[i] = binary.BigEndian.Uint16(data[2+i*2:])
				}
			}
			t = string(utf16.Decode(u))
		} else {
			if !utf8.Valid(data) || bytes.ContainsRune(data, 0) {
				return false, errors.New("Not supported text encoding")
			}
			t = string(data)
		}
		return strings.Contains(strings.ToLower(t), phrase), nil
	}
}

// Open through an authorized root handle; identity and attributes must match
// before/after open. Never inspect reparse points or nonordinary files.
func ReadContentFile(fs *os.Root, rel string, budget int64) ([]byte, error) {
	if !filepath.IsLocal(rel) {
		return nil, errors.New("Invalid relative path")
	}
	before, e := fs.Lstat(rel)
	if e != nil {
		return nil, e
	}
	if !before.Mode().IsRegular() || !IndexItemAllowed(before) || before.Size() > min(int64(ContentFileLimit), budget) {
		return nil, errors.New("File unavailable or exceeds search budget")
	}
	f, e := fs.Open(rel)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	after, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !os.SameFile(before, after) || !after.Mode().IsRegular() || !IndexItemAllowed(after) {
		return nil, errors.New("File changed during open")
	}
	limit := min(int64(ContentFileLimit), budget)
	raw, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil {
		return nil, e
	}
	if int64(len(raw)) > limit {
		return nil, errors.New("File grew during read")
	}
	return raw, nil
}

func (i FileIndex) SearchContent(ctx context.Context, query string, reader func(string, int64) ([]byte, error), progress func(ContentProgress)) ([]IndexEntry, ContentProgress, error) {
	return i.SearchContentWithMatcher(ctx, query, reader, progress, ContentMatches)
}
func (i FileIndex) SearchContentWithMatcher(ctx context.Context, query string, reader func(string, int64) ([]byte, error), progress func(ContentProgress), match func(string, []byte, string) (bool, error)) ([]IndexEntry, ContentProgress, error) {
	p := ContentProgress{}
	var result []IndexEntry
	q, e := ParseContentQuery(query)
	if e != nil {
		p.Message = e.Error()
		return nil, p, nil
	}
	if q.Folder != "" && !i.ContainsPath(q.Folder) {
		p.Message = "Folder is outside the selected index"
		return nil, p, nil
	}
	p.Partial = i.Partial
	notify := func() {
		if progress != nil {
			progress(p)
		}
	}
	defer notify()
	candidates := 0
	started := time.Now()
	for n, entry := range i.Entries {
		if n&63 == 0 {
			if e = ctx.Err(); e != nil {
				return nil, p, e
			}
		}
		if entry.Directory || !i.ContainsPath(entry.Path) || q.Folder != "" && !Inside(q.Folder, entry.Path) || q.Extension != "" && !strings.EqualFold(filepath.Ext(entry.Name), q.Extension) {
			continue
		}
		if !ContentSupported(entry.Name) {
			p.Skipped++
			continue
		}
		if candidates >= ContentCandidateLimit || p.Bytes >= ContentScanBudget || len(result) >= 64 || time.Since(started) > 12*time.Second {
			p.Partial = true
			break
		}
		candidates++
		raw, e := reader(entry.Path, ContentScanBudget-p.Bytes)
		if e != nil {
			p.Skipped++
			continue
		}
		p.Bytes += int64(len(raw))
		p.Scanned++
		found, e := match(entry.Name, raw, q.Phrase)
		if e != nil {
			p.Skipped++
		} else if found {
			result = append(result, entry)
			p.Matched++
		}
		if candidates%16 == 0 || strings.EqualFold(filepath.Ext(entry.Name), ".pdf") {
			notify()
		}
	}
	if p.Skipped > 0 {
		p.Partial = true
	}
	return result, p, ctx.Err()
}
