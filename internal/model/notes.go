package model

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const MaxNoteBytes = 1 << 20

type Note struct {
	Path, Text, Encoding, Newline string
	Dirty                         bool
}

func EmptyNote() Note { return Note{Encoding: "UTF-8", Newline: "LF"} }

func OpenNote(path string) (Note, error) {
	n := EmptyNote()
	f, err := os.Open(path)
	if err != nil {
		return n, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return n, err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxNoteBytes {
		return n, errors.New("Only regular text files up to 1 MiB are supported")
	}
	b, err := io.ReadAll(io.LimitReader(f, MaxNoteBytes+1))
	if err != nil {
		return n, err
	}
	if len(b) > MaxNoteBytes {
		return n, errors.New("Text file exceeds 1 MiB")
	}
	n.Path = path
	switch {
	case bytes.HasPrefix(b, []byte{0xff, 0xfe}), bytes.HasPrefix(b, []byte{0xfe, 0xff}):
		var order binary.ByteOrder = binary.LittleEndian
		n.Encoding = "UTF-16 LE"
		if b[0] == 0xfe {
			order = binary.BigEndian
			n.Encoding = "UTF-16 BE"
		}
		b = b[2:]
		if len(b)%2 != 0 {
			return EmptyNote(), errors.New("Invalid UTF-16 file")
		}
		runes := make([]uint16, len(b)/2)
		for i := range runes {
			runes[i] = order.Uint16(b[i*2:])
		}
		for i := 0; i < len(runes); i++ {
			v := runes[i]
			if v >= 0xd800 && v <= 0xdbff {
				if i+1 >= len(runes) || runes[i+1] < 0xdc00 || runes[i+1] > 0xdfff {
					return EmptyNote(), errors.New("Invalid UTF-16 surrogate")
				}
				i++
			} else if v >= 0xdc00 && v <= 0xdfff {
				return EmptyNote(), errors.New("Invalid UTF-16 surrogate")
			}
		}
		n.Text = string(utf16.Decode(runes))
	default:
		if bytes.HasPrefix(b, []byte{0xef, 0xbb, 0xbf}) {
			n.Encoding = "UTF-8 BOM"
			b = b[3:]
		}
		if !utf8.Valid(b) {
			return EmptyNote(), errors.New("Unsupported text encoding")
		}
		n.Text = string(b)
	}
	if strings.ContainsRune(n.Text, 0) {
		return EmptyNote(), errors.New("Binary data cannot be opened as text")
	}
	if strings.Contains(n.Text, "\r\n") {
		n.Newline = "CRLF"
	} else if strings.Contains(n.Text, "\r") {
		n.Newline = "CR"
	}
	n.Text = strings.ReplaceAll(strings.ReplaceAll(n.Text, "\r\n", "\n"), "\r", "\n")
	return n, nil
}

func (n Note) Bytes() ([]byte, error) {
	if !utf8.ValidString(n.Text) || strings.ContainsRune(n.Text, 0) {
		return nil, errors.New("Invalid text")
	}
	s := strings.ReplaceAll(strings.ReplaceAll(n.Text, "\r\n", "\n"), "\r", "\n")
	if n.Newline == "CRLF" {
		s = strings.ReplaceAll(s, "\n", "\r\n")
	} else if n.Newline == "CR" {
		s = strings.ReplaceAll(s, "\n", "\r")
	}
	b := []byte(s)
	switch n.Encoding {
	case "UTF-8 BOM":
		b = append([]byte{0xef, 0xbb, 0xbf}, b...)
	case "UTF-16 LE", "UTF-16 BE":
		var order binary.ByteOrder = binary.LittleEndian
		if n.Encoding == "UTF-16 BE" {
			order = binary.BigEndian
		}
		r := utf16.Encode([]rune(s))
		b = make([]byte, 2+len(r)*2)
		order.PutUint16(b, 0xfeff)
		for i, v := range r {
			order.PutUint16(b[2+i*2:], v)
		}
	}
	if len(b) > MaxNoteBytes {
		return nil, errors.New("Encoded text exceeds 1 MiB")
	}
	return b, nil
}

// SaveAs only writes the explicitly selected path. The UI obtains overwrite
// consent from the native dialog; the file is replaced only after a complete
// successful write and close. No implicit autosave or recent file tracking.
func (n *Note) SaveAs(path string) error {
	b, err := n.Bytes()
	if err != nil {
		return err
	}
	if path == "" {
		return errors.New("Choose a destination")
	}
	perm := os.FileMode(0600)
	if st, e := os.Lstat(path); e == nil {
		if !st.Mode().IsRegular() {
			return errors.New("Destination is not a regular file")
		}
		perm = st.Mode().Perm()
	} else if !os.IsNotExist(e) {
		return e
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".wingo-note-")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err = f.Chmod(perm); err == nil {
		_, err = f.Write(b)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(tmp, path); err != nil {
		return err
	}
	n.Path = path
	n.Dirty = false
	return nil
}
