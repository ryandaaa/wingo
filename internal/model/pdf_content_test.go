package model

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

func textPDFFixture() []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	stream := "BT /F1 12 Tf 50 700 Td (Annual report) Tj ET"
	objs := []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>", fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream)}
	offsets := []int{0}
	for i, o := range objs {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	start := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, o := range offsets[1:] {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), start)
	return b.Bytes()
}
func TestPDFContentAndWorkerProtocol(t *testing.T) {
	raw := textPDFFixture()
	if ok, e := PDFContentMatch(raw, "annual report"); e != nil || !ok {
		t.Fatalf("PDF text match %v %v", ok, e)
	}
	if ok, e := PDFContentMatch(raw, "unmatched"); e != nil || ok {
		t.Fatalf("PDF false match %v %v", ok, e)
	}
	if _, e := PDFContentMatch([]byte("%PDF-1.4 malformed"), "annual"); e == nil {
		t.Fatal("bad PDF accepted")
	}
	phrase := "annual report"
	var header [8]byte
	binary.LittleEndian.PutUint32(header[:4], uint32(len(phrase)))
	binary.LittleEndian.PutUint32(header[4:], uint32(len(raw)))
	var in, out bytes.Buffer
	in.Write(header[:])
	in.WriteString(phrase)
	in.Write(raw)
	if e := RunPDFContentWorker(&in, &out); e != nil || out.String() != "1" {
		t.Fatalf("worker returned %s %v", out.String(), e)
	}
	binary.LittleEndian.PutUint32(header[4:], ContentFileLimit+1)
	if e := RunPDFContentWorker(bytes.NewReader(header[:]), &out); e == nil {
		t.Fatal("oversized payload accepted")
	}
}
