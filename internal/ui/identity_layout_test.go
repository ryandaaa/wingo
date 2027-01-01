package ui

import (
	"github.com/fogleman/gg"
	"github.com/ryandaaa/wingo/internal/model"
	"image"
	"image/color"
	"image/draw"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileJacketNameWrapKeepsExtensionAndFullCommonName(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	c := &canvas{e: e, scale: 1, dc: gg.NewContext(300, 200)}
	name := "Project_Review_Engineering_2026_Draft.docx"
	lines := c.wrapFileName(name, 250, 20, 3)
	if len(lines) > 3 || strings.Join(lines, "") != name || lines[len(lines)-1] == "docx" {
		t.Fatal(lines)
	}
}
func TestNarrowPhotoCoverDoesNotOrphanExtension(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	c := &canvas{e: e, scale: 1.5, dc: gg.NewContext(300, 200)}
	name := "Bloom wallpaper.png"
	lines := c.wrapFileName(name, 170, 20, 3)
	if strings.Join(lines, "") != name || lines[len(lines)-1] == "png" || lines[len(lines)-1] == ".png" {
		t.Fatal(lines)
	}
}
func TestFullBleedPreviewFillsSidesAndTopAndCaches(t *testing.T) {
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	c := &canvas{e: e, scale: 1}
	src := image.NewRGBA(image.Rect(0, 0, 16, 9))
	draw.Draw(src, src.Bounds(), image.NewUniform(color.RGBA{220, 30, 20, 255}), image.Point{}, draw.Src)
	a := c.artRaster(src, 100, 56, 0, 12, true)
	b := c.artRaster(src, 100, 56, 0, 12, true)
	if a == nil || a != b {
		t.Fatal("art cache not reused")
	}
	for _, p := range []image.Point{{0, 25}, {99, 25}, {50, 0}, {50, 55}} {
		if col := a.RGBAAt(p.X, p.Y); col.R != 220 || col.A != 255 {
			t.Fatal("unwanted image margin", p, col)
		}
	}
	if a.RGBAAt(0, 0).A != 0 {
		t.Fatal("top corner is not rounded")
	}
}
func TestFileTabCompactsAroundLabelAndClose(t *testing.T) {
	root, err := model.SampleRoot()
	if err != nil {
		t.Fatal(err)
	}
	s := model.New(root)
	s.Window = "Files"
	s.Explorer.Jump(filepath.Join(root, "Documents"))
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	f := e.Render(s, 1366, 768, 1)
	var plus model.Rect
	for _, h := range f.Hits {
		if h.Action == "untab:0" {
			t.Fatal("hidden close remained clickable")
		}
		if h.Action == "newtab" {
			plus = h.Rect
		}
	}
	s.Hover = "tab:0"
	f = e.Render(s, 1366, 768, 1)
	for _, h := range f.Hits {
		if h.Action == "newtab" && h.Rect != plus {
			t.Fatal("hover shifted new tab")
		}
	}
	var tab, close model.Rect
	for _, h := range f.Hits {
		if h.Action == "tab:0" {
			tab = h.Rect
		}
		if h.Action == "untab:0" {
			close = h.Rect
		}
	}
	if tab.W <= 0 || close.W <= 0 || close.Right()-tab.X > 147 {
		t.Fatal("tab excessive trailing gap", tab, close)
	}
	if f.HitAt(close.X+close.W/2, close.Y+close.H/2) != "untab:0" {
		t.Fatal("visible close not clickable")
	}
	s.Hover = "untab:0"
	f = e.Render(s, 1366, 768, 1)
	if f.HitAt(close.X+close.W/2, close.Y+close.H/2) != "untab:0" {
		t.Fatal("close disappeared over its own hit")
	}
	s.Hover = ""
	f = e.Render(s, 1366, 768, 1)
	if f.HitAt(close.X+close.W/2, close.Y+close.H/2) != "tab:0" {
		t.Fatal("invisible close intercepts pointer")
	}
}
