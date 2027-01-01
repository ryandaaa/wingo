package model

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"strings"

	"github.com/ledongthuc/pdf"
)

const PDFContentPageLimit = 256

// Invoked inside the memory/time-limited PDF helper on Windows. No file paths,
// document output, JavaScript, rendering, network or external programs.
func PDFContentMatch(data []byte, phrase string) (found bool, err error) {
	defer func() {
		if recover() != nil {
			found = false
			err = errors.New("Invalid PDF")
		}
	}()
	if len(data) > ContentFileLimit || len(data) < 8 || !bytes.HasPrefix(data, []byte("%PDF-")) {
		return false, errors.New("Invalid or oversized PDF")
	}
	r, e := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return false, e
	}
	n := r.NumPage()
	if n <= 0 {
		return false, errors.New("No PDF pages")
	}
	phrase = strings.ToLower(strings.Join(strings.Fields(phrase), " "))
	if phrase == "" {
		return false, errors.New("Empty phrase")
	}
	for i := 1; i <= min(n, PDFContentPageLimit); i++ {
		page := r.Page(i)
		txt, e := page.GetPlainText(nil)
		if e != nil {
			return false, e
		}
		if len(txt) > ContentFileLimit {
			return false, errors.New("PDF text budget exceeded")
		}
		if strings.Contains(strings.ToLower(strings.Join(strings.Fields(txt), " ")), phrase) {
			return true, nil
		}
	}
	if n > PDFContentPageLimit {
		return false, errors.New("PDF page limit reached")
	}
	return false, nil
}

// Worker protocol: 8-byte little-endian lengths, phrase, PDF bytes. Only a
// single status byte comes back; contents and search text are never logged.
func RunPDFContentWorker(in io.Reader, out io.Writer) error {
	var header [8]byte
	if _, e := io.ReadFull(in, header[:]); e != nil {
		return e
	}
	q, n := binary.LittleEndian.Uint32(header[:4]), binary.LittleEndian.Uint32(header[4:])
	if q < 1 || q > 2048 || n < 8 || n > ContentFileLimit {
		return errors.New("Invalid PDF worker input")
	}
	phrase := make([]byte, q)
	data := make([]byte, n)
	if _, e := io.ReadFull(in, phrase); e != nil {
		return e
	}
	if _, e := io.ReadFull(in, data); e != nil {
		return e
	}
	found, e := PDFContentMatch(data, string(phrase))
	result := byte('0')
	if e != nil {
		result = '!'
	} else if found {
		result = '1'
	}
	_, e = out.Write([]byte{result})
	return e
}
