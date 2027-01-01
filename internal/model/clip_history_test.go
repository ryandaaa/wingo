package model

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"
)

func TestClipSessionPrivacyAndBounds(t *testing.T) {
	var c ClipHistory
	now := time.Now()
	if c.Add("x", now) {
		t.Fatal("recorded while off")
	}
	c.Start()
	if !c.Add("first\nline", now) {
		t.Fatal("add")
	}
	id := c.Entries[0].ID
	c.Pin(id)
	for i := 0; i < 40; i++ {
		c.Add(fmt.Sprint(i), now)
	}
	if len(c.Entries) != ClipMaxItems {
		t.Fatal(len(c.Entries))
	}
	if v, ok := c.Find(id); !ok || v.Text != "first\nline" || !v.Pinned {
		t.Fatal(v)
	}
	c.Add("first\nline", now)
	if c.Entries[0].ID != id || len(c.Entries) != ClipMaxItems {
		t.Fatal("duplicate")
	}
	c.Query = "FIRST"
	if len(c.Visible()) != 1 {
		t.Fatal("search")
	}
	if c.Add(strings.Repeat("a", ClipMaxBytes+1), now) {
		t.Fatal("oversize")
	}
	c.Remove(id)
	if _, ok := c.Find(id); ok {
		t.Fatal("remove")
	}
	c.Stop()
	if c.Active || len(c.Entries) > 0 || c.Query != "" || c.Add("no", now) {
		t.Fatal("session not cleared")
	}
}

func TestClipboardImageDecodeAndSession(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 3, 2))
	im.SetRGBA(1, 1, color.RGBA{R: 25, G: 70, B: 99, A: 255})
	raw, err := CaptureDIB(im)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeClipboardDIB(raw)
	if err != nil || decoded.RGBAAt(1, 1) != (color.RGBA{R: 25, G: 70, B: 99, A: 255}) {
		t.Fatal(decoded, err)
	}
	if _, err := DecodeClipboardDIB(raw[:41]); err == nil {
		t.Fatal("truncated image accepted")
	}
	c := ClipHistory{}
	if c.AddImage(decoded, time.Now()) {
		t.Fatal("opt-in missing")
	}
	c.Start()
	if !c.AddImage(decoded, time.Now()) {
		t.Fatal("image rejected")
	}
	c.AddImage(decoded, time.Now())
	if len(c.Entries) != 1 {
		t.Fatal("image dedup")
	}
	c.Pin(c.Entries[0].ID)
	c.Add("example", time.Now())
	c.ClearRecent()
	if len(c.Entries) != 1 || c.Entries[0].Image == nil {
		t.Fatal("pinned image lost")
	}
	c.Stop()
	if len(c.Entries) != 0 || c.Active {
		t.Fatal("stop retained entries")
	}
}
