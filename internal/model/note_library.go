package model

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	xdraw "golang.org/x/image/draw"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	NoteLibraryVersion     = 1
	MaxLibraryNotes        = 2000
	MaxRichNoteBytes       = 2 << 20
	MaxNoteLibraryBytes    = 32 << 20
	MaxNoteImages          = 8
	MaxNoteImageBytes      = 8 << 20
	MaxNoteImageTotalBytes = 12 << 20
)

// Library notes are local user-created data, independent of the explicit
// external text-file editor. Only our own bounded RichEdit output is accepted.
type LibraryNote struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Body     string    `json:"body"`
	RichText string    `json:"rich_text,omitempty"`
	Images   [][]byte  `json:"images,omitempty"`
	Created  time.Time `json:"created"`
	Modified time.Time `json:"modified"`
	Pinned   bool      `json:"pinned,omitempty"`
	Trashed  time.Time `json:"trashed,omitempty"`
}

func (n LibraryNote) Name() string {
	if v := strings.TrimSpace(n.Title); v != "" {
		return v
	}
	return "Untitled"
}
func (n LibraryNote) Preview() string { return NotePreview(n.Body) }
func (n LibraryNote) WordCount() int  { return noteWordCount(n.Body) }

// The sidebar displays only a short snippet. Normalize Unicode whitespace
// and stop at a bounded number of runes instead of splitting an entire note
// into allocated strings on every keystroke or hover frame.
func NotePreview(body string) string {
	const limit = 240
	var out strings.Builder
	out.Grow(min(len(body), limit))
	count, space := 0, false
	for _, r := range body {
		if unicode.IsSpace(r) {
			space = count > 0
			continue
		}
		if count >= limit || (space && count+1 >= limit) {
			out.WriteRune('…')
			break
		}
		if space {
			out.WriteByte(' ')
			count++
		}
		space = false
		out.WriteRune(r)
		count++
	}
	return out.String()
}

func noteWordCount(body string) int {
	count, previousWord := 0, false
	for _, r := range body {
		word := !unicode.IsSpace(r)
		if word && !previousWord {
			count++
		}
		previousWord = word
	}
	return count
}

type NoteLibrary struct {
	Version int           `json:"version"`
	Notes   []LibraryNote `json:"notes"`
}

func EmptyNoteLibrary() NoteLibrary {
	return NoteLibrary{Version: NoteLibraryVersion, Notes: []LibraryNote{}}
}

func validNoteID(id string) bool {
	if len(id) != 32 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil && id == strings.ToLower(id)
}

// NoteRichTextSafe is deliberately conservative. It protects only our
// private note format; do not use it as a generic RTF sanitizer. Rich text
// from external files/clipboard is never passed through as structured RTF.
func NoteRichTextSafe(rtf string) bool {
	if rtf == "" {
		return true
	}
	if len(rtf) > MaxRichNoteBytes || !utf8.ValidString(rtf) || strings.ContainsRune(rtf, 0) {
		return false
	}
	v := strings.ToLower(strings.TrimSpace(rtf))
	if !strings.HasPrefix(v, "{\\rtf1") || !strings.HasSuffix(v, "}") {
		return false
	}
	// Parse actual control words, not escaped literal text or prefixes.
	depth := 0
	for i := 0; i < len(v); i++ {
		switch v[i] {
		case '{':
			depth++
			if depth > 100 {
				return false
			}
		case '}':
			depth--
			if depth < 0 || (depth == 0 && i != len(v)-1) {
				return false
			}
		case '\\':
			i++
			if i >= len(v) {
				return false
			}
			if v[i] == '\'' {
				if i+2 >= len(v) {
					return false
				}
				if _, err := hex.DecodeString(v[i+1 : i+3]); err != nil {
					return false
				}
				i += 2
				continue
			}
			start := i
			for i < len(v) && v[i] >= 'a' && v[i] <= 'z' {
				i++
			}
			if i == start {
				continue
			}
			switch v[start:i] {
			case "object", "objdata", "pict", "field", "filetbl", "datastore", "bin", "shp", "shpinst", "shppict", "nonshppict", "xmlopen", "htmltag":
				return false
			}
			i--
		}
	}
	return depth == 0
}

// RichEdit streams ANSI bytes and may include terminal NUL padding. Convert
// its own output to portable ASCII RTF before validation; external RTF
// is still never pasted or accepted as an object.
func NormalizeNativeNoteRTF(raw []byte) (string, bool) {
	raw = bytes.TrimRight(raw, "\x00\r\n \t")
	var b strings.Builder
	b.Grow(len(raw))
	const digits = "0123456789abcdef"
	for _, v := range raw {
		if v >= 128 {
			b.WriteString("\\'")
			b.WriteByte(digits[v>>4])
			b.WriteByte(digits[v&15])
		} else {
			b.WriteByte(v)
		}
		if b.Len() > MaxRichNoteBytes {
			return "", false
		}
	}
	s := b.String()
	return s, NoteRichTextSafe(s)
}

func decodeNoteImage(raw []byte) (image.Image, error) {
	if len(raw) == 0 || len(raw) > MaxNoteImageBytes {
		return nil, errors.New("Image is too large for Notes")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > ClipMaxImagePixels {
		return nil, errors.New("Unsupported clipboard image")
	}
	return png.Decode(bytes.NewReader(raw))
}
func validateNoteImages(images [][]byte) error {
	if len(images) > MaxNoteImages {
		return errors.New("Too many images in this note")
	}
	total := 0
	for _, raw := range images {
		total += len(raw)
		if total > MaxNoteImageTotalBytes {
			return errors.New("Note image limit reached")
		}
		if len(raw) == 0 || len(raw) > MaxNoteImageBytes {
			return errors.New("Image exceeds note size limit")
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(raw))
		if err != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > ClipMaxImagePixels {
			return errors.New("Invalid note image")
		}
	}
	return nil
}
func (w *NoteWorkspace) AddImage(im image.Image) error {
	if !w.CanWrite() || im == nil {
		return errors.New("Open an editable note first")
	}
	if len(w.DraftImages) >= MaxNoteImages {
		return errors.New("Too many images in this note")
	}
	if im.Bounds().Empty() || int64(im.Bounds().Dx())*int64(im.Bounds().Dy()) > ClipMaxImagePixels {
		return errors.New("Image is too large for Notes")
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, im); err != nil {
		return err
	}
	if buf.Len() > MaxNoteImageBytes {
		return errors.New("Image is too large for Notes")
	}
	total := buf.Len()
	for _, v := range w.DraftImages {
		total += len(v)
	}
	if total > MaxNoteImageTotalBytes {
		return errors.New("Note image limit reached")
	}
	w.DraftImages = append(w.DraftImages, buf.Bytes())
	w.ImagePreviews = append(w.ImagePreviews, noteImagePreview(im))
	w.ImageIndex = len(w.DraftImages) - 1
	w.Dirty = true
	return nil
}
func (w *NoteWorkspace) RemoveImage() bool {
	if !w.CanWrite() || w.ImageIndex < 0 || w.ImageIndex >= len(w.DraftImages) {
		return false
	}
	i := w.ImageIndex
	w.DraftImages = append(append([][]byte(nil), w.DraftImages[:i]...), w.DraftImages[i+1:]...)
	w.ImagePreviews = append(append([]image.Image(nil), w.ImagePreviews[:i]...), w.ImagePreviews[i+1:]...)
	w.ImageIndex = max(0, min(i, len(w.DraftImages)-1))
	w.Dirty = true
	return true
}
func noteImagePreview(im image.Image) image.Image {
	if im == nil {
		return nil
	}
	b := im.Bounds()
	if b.Empty() {
		return nil
	}
	z := min(1., 1600./float64(b.Dx()), 1200./float64(b.Dy()))
	if z >= 1 {
		return im
	}
	dst := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(b.Dx())*z)), max(1, int(float64(b.Dy())*z))))
	xdraw.BiLinear.Scale(dst, dst.Bounds(), im, b, xdraw.Src, nil)
	return dst
}
func (w *NoteWorkspace) setImages(images [][]byte) {
	w.DraftImages = append([][]byte(nil), images...)
	w.ImagePreviews = nil
	for _, raw := range images {
		im, _ := decodeNoteImage(raw)
		w.ImagePreviews = append(w.ImagePreviews, noteImagePreview(im))
	}
	w.ImageIndex = 0
	w.ImageExpanded = false
}
func validNoteText(title, body, rich string) error {
	if len(title) > 2048 || !utf8.ValidString(title) || strings.ContainsAny(title, "\x00\r\n") {
		return errors.New("Note title must be a single line")
	}
	if len(body) > MaxNoteBytes || !utf8.ValidString(body) || strings.ContainsRune(body, 0) {
		return errors.New("Note text exceeds 1 MiB or is invalid")
	}
	if !NoteRichTextSafe(rich) {
		return errors.New("Unsupported rich text content")
	}
	return nil
}
func (l *NoteLibrary) Find(id string) (*LibraryNote, bool) {
	for i := range l.Notes {
		if l.Notes[i].ID == id {
			return &l.Notes[i], true
		}
	}
	return nil, false
}
func (l *NoteLibrary) NewNote(now time.Time) (string, error) {
	if len(l.Notes) >= MaxLibraryNotes {
		return "", errors.New("Note library is full")
	}
	if now.IsZero() {
		now = time.Now()
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(random[:])
	if _, exists := l.Find(id); exists {
		return "", errors.New("Unable to allocate note identity")
	}
	l.Notes = append(l.Notes, LibraryNote{ID: id, Created: now, Modified: now})
	l.Version = NoteLibraryVersion
	return id, nil
}
func (l *NoteLibrary) Edit(id, title, body, rich string, now time.Time) error {
	if err := validNoteText(title, body, rich); err != nil {
		return err
	}
	n, ok := l.Find(id)
	if !ok || !n.Trashed.IsZero() {
		return errors.New("Note is unavailable")
	}
	if n.Title == title && n.Body == body && n.RichText == rich {
		return nil
	}
	if now.IsZero() {
		now = time.Now()
	}
	n.Title, n.Body, n.RichText, n.Modified = title, body, rich, now
	return nil
}
func (l *NoteLibrary) Pin(id string, pinned bool) bool {
	n, ok := l.Find(id)
	if !ok || !n.Trashed.IsZero() {
		return false
	}
	n.Pinned = pinned
	return true
}
func (l *NoteLibrary) Trash(id string, now time.Time) bool {
	n, ok := l.Find(id)
	if !ok || !n.Trashed.IsZero() {
		return false
	}
	if now.IsZero() {
		now = time.Now()
	}
	n.Trashed = now
	return true
}
func (l *NoteLibrary) Restore(id string) bool {
	n, ok := l.Find(id)
	if !ok || n.Trashed.IsZero() {
		return false
	}
	n.Trashed = time.Time{}
	return true
}
func (l *NoteLibrary) DeleteTrashed(id string) bool {
	for i, n := range l.Notes {
		if n.ID == id && !n.Trashed.IsZero() {
			copy(l.Notes[i:], l.Notes[i+1:])
			l.Notes[len(l.Notes)-1] = LibraryNote{}
			l.Notes = l.Notes[:len(l.Notes)-1]
			return true
		}
	}
	return false
}

// Rows returns actual filtered notes, pinned first only in the all-notes view.
// No sample notes are ever created in a real library.
func (l NoteLibrary) Rows(filter, query, order string, descending bool) []LibraryNote {
	rows := make([]LibraryNote, 0, len(l.Notes))
	query = strings.ToLower(strings.TrimSpace(query))
	for _, n := range l.Notes {
		if (filter == "Trash") != (!n.Trashed.IsZero()) {
			continue
		}
		if filter == "Pinned" && !n.Pinned {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(n.Name()), query) && !strings.Contains(strings.ToLower(n.Body), query) {
			continue
		}
		rows = append(rows, n)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if filter != "Pinned" && filter != "Trash" && a.Pinned != b.Pinned {
			return a.Pinned
		}
		cmp := 0
		switch order {
		case "Name":
			cmp = strings.Compare(strings.ToLower(a.Name()), strings.ToLower(b.Name()))
		case "Created":
			if a.Created.Before(b.Created) {
				cmp = -1
			} else if a.Created.After(b.Created) {
				cmp = 1
			}
		default:
			if a.Modified.Before(b.Modified) {
				cmp = -1
			} else if a.Modified.After(b.Modified) {
				cmp = 1
			}
		}
		if cmp == 0 {
			cmp = strings.Compare(a.ID, b.ID)
		}
		if descending {
			return cmp > 0
		}
		return cmp < 0
	})
	return rows
}

func (l NoteLibrary) validate() error {
	if l.Version != NoteLibraryVersion || len(l.Notes) > MaxLibraryNotes {
		return errors.New("Unsupported notes library")
	}
	seen := map[string]bool{}
	for _, n := range l.Notes {
		if !validNoteID(n.ID) || seen[n.ID] || n.Created.IsZero() || n.Modified.IsZero() {
			return errors.New("Invalid note record")
		}
		seen[n.ID] = true
		if err := validNoteText(n.Title, n.Body, n.RichText); err != nil {
			return err
		}
		if err := validateNoteImages(n.Images); err != nil {
			return err
		}
	}
	return nil
}

// NoteLoadProgress reports actual bytes read and the current parsing stage.
// It never invents a percentage or exposes individual note contents.
type NoteLoadProgress struct {
	Stage       string
	Read, Total int64
}
type observedNoteReader struct {
	reader      io.Reader
	read, total int64
	onProgress  func(NoteLoadProgress)
}

func (r *observedNoteReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.read += int64(n)
	if n > 0 && r.onProgress != nil {
		r.onProgress(NoteLoadProgress{"Reading local library", r.read, max(r.read, r.total)})
	}
	return n, err
}

func LoadNoteLibrary(path string) (NoteLibrary, error) {
	return LoadNoteLibraryObserved(path, nil)
}
func LoadNoteLibraryObserved(path string, progress func(NoteLoadProgress)) (NoteLibrary, error) {
	l := EmptyNoteLibrary()
	if progress != nil {
		progress(NoteLoadProgress{Stage: "Checking local library"})
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return l, nil
	}
	if err != nil {
		return l, err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxNoteLibraryBytes {
		return l, errors.New("Invalid notes library file")
	}
	f, err := os.Open(path)
	if err != nil {
		return l, err
	}
	defer f.Close()
	if progress != nil {
		progress(NoteLoadProgress{"Reading local library", 0, info.Size()})
	}
	r := &observedNoteReader{reader: io.LimitReader(f, MaxNoteLibraryBytes+1), total: info.Size(), onProgress: progress}
	b, err := io.ReadAll(r)
	if err != nil {
		return l, err
	}
	if len(b) > MaxNoteLibraryBytes {
		return l, errors.New("Notes library exceeds size limit")
	}
	if progress != nil {
		progress(NoteLoadProgress{"Checking note records", int64(len(b)), int64(len(b))})
	}
	var decoded NoteLibrary
	if err = json.Unmarshal(b, &decoded); err != nil {
		return l, fmt.Errorf("Could not read notes library: %w", err)
	}
	if err = decoded.validate(); err != nil {
		return l, err
	}
	return decoded, nil
}

// SaveNoteLibrary atomically replaces only our private library file. A bad
// existing path or malformed source is an error, not a reason to erase notes.
func SaveNoteLibrary(path string, l NoteLibrary) error {
	if err := l.validate(); err != nil {
		return err
	}
	b, err := json.Marshal(l)
	if err != nil {
		return err
	}
	if len(b) > MaxNoteLibraryBytes {
		return errors.New("Notes library exceeds size limit")
	}
	if st, e := os.Lstat(path); e == nil && !st.Mode().IsRegular() {
		return errors.New("Notes destination is not a regular file")
	} else if e != nil && !os.IsNotExist(e) {
		return e
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".wingo-library-")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.Write(b); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// NoteWorkspace is the renderer/controller view over the persisted library.
// Draft values remain visible if writing fails; they are never discarded
// when navigating between notes until the native host has saved them.
type NoteWorkspace struct {
	Active, Ready, Loading, Dirty    bool
	FindOpen                         bool
	FindQuery, FindStatus            string
	LoadProgress                     NoteLoadProgress
	Library                          NoteLibrary
	Current, Query, Filter, Order    string
	Descending                       bool
	Scroll                           int
	DraftTitle, DraftBody, DraftRich string
	DraftImages                      [][]byte
	ImagePreviews                    []image.Image
	ImageIndex                       int
	ImageExpanded                    bool
	Error, Status                    string
	Bold, Italic, Underline          bool
	Style                            string
	Numbering                        uint16
}

func NewNoteWorkspace() NoteWorkspace {
	return NoteWorkspace{Active: true, Filter: "All notes", Order: "Modified", Descending: true, Style: "Text", Library: EmptyNoteLibrary(), Loading: true}
}
func (w *NoteWorkspace) Rows() []LibraryNote {
	return w.Library.Rows(w.Filter, w.Query, w.Order, w.Descending)
}
func (w *NoteWorkspace) CurrentNote() (*LibraryNote, bool) { return w.Library.Find(w.Current) }
func (w *NoteWorkspace) Select(id string) bool {
	if w.Dirty {
		return false
	}
	if id != w.Current {
		w.FindOpen = false
		w.FindQuery = ""
		w.FindStatus = ""
	}
	if id == "" {
		w.Current = ""
		w.DraftTitle = ""
		w.DraftBody = ""
		w.DraftRich = ""
		w.setImages(nil)
		return true
	}
	n, ok := w.Library.Find(id)
	if !ok {
		return false
	}
	w.Current = id
	w.DraftTitle = n.Title
	w.DraftBody = n.Body
	w.DraftRich = n.RichText
	w.setImages(n.Images)
	w.Status = ""
	w.Error = ""
	w.Bold = false
	w.Italic = false
	w.Underline = false
	w.Style = "Text"
	w.Numbering = 0
	return true
}
func (w *NoteWorkspace) SetFilter(filter string) bool {
	if filter != "All notes" && filter != "Pinned" && filter != "Trash" {
		return false
	}
	if w.Dirty {
		return false
	}
	w.Filter = filter
	w.Scroll = 0
	rows := w.Rows()
	for _, n := range rows {
		if n.ID == w.Current {
			return true
		}
	}
	if len(rows) > 0 {
		return w.Select(rows[0].ID)
	}
	return w.Select("")
}
func (w *NoteWorkspace) CanWrite() bool {
	n, ok := w.CurrentNote()
	return w.Ready && ok && n.Trashed.IsZero()
}
func (w *NoteWorkspace) WordCount() int { return noteWordCount(w.DraftBody) }
