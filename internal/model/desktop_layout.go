package model

import (
	"math"
	"path/filepath"
	"sort"
)

type DesktopCell struct{ Col, Row int }
type DesktopPoint struct{ X, Y float64 }
type DesktopMove struct {
	ID    string
	Point DesktopPoint
}
type DesktopIconRect struct {
	ID   string
	Rect Rect
}

var desktopIDs = [3]string{"bin", "pc", "studio"}

const desktopStep = 92.
const desktopX = 16.
const desktopY = 25.
const desktopW = 86.
const desktopH = 80.

func CleanDesktopIconSize(size string) string {
	switch size {
	case "small", "large":
		return size
	default:
		return "medium"
	}
}
func (s *State) DesktopIconFactor() float64 {
	switch CleanDesktopIconSize(s.DesktopIconSize) {
	case "small":
		return .85
	case "large":
		return 1.25
	default:
		return 1
	}
}
func DesktopIconSizeLabel(size string) string {
	switch CleanDesktopIconSize(size) {
	case "small":
		return "Small"
	case "large":
		return "Large"
	default:
		return "Medium"
	}
}

func IsDesktopIcon(id string) bool {
	for _, v := range desktopIDs {
		if v == id {
			return true
		}
	}
	return validDesktopFileID(id)
}
func CleanDesktopCells(in map[string]DesktopCell) map[string]DesktopCell {
	out := map[string]DesktopCell{}
	ids := make([]string, 0, len(in))
	for id := range in {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		p := in[id]
		if IsDesktopIcon(id) && p.Col >= 0 && p.Col <= 256 && p.Row >= 0 && p.Row <= 256 {
			out[id] = p
			if len(out) >= 256 {
				break
			}
		}
	}
	return out
}
func (s *State) desktopGrid(w, h float64) (int, int) {
	f := s.DesktopIconFactor()
	return max(1, min(257, int((w-desktopX-desktopW*f-8)/(desktopStep*f))+1)), max(1, min(257, int((h-70-desktopY-desktopH*f)/(desktopStep*f))+1))
}
func (s *State) clampDesktopPoint(p DesktopPoint, w, h float64) DesktopPoint {
	f := s.DesktopIconFactor()
	return DesktopPoint{max(5., min(max(5, w-desktopW*f-5), p.X)), max(5., min(max(5, h-desktopH*f-70), p.Y))}
}
func chooseDesktopCell(p DesktopCell, cols, rows int, used map[DesktopCell]bool) DesktopCell {
	p.Col = max(0, min(cols-1, p.Col))
	p.Row = max(0, min(rows-1, p.Row))
	if !used[p] {
		return p
	}
	for d := 1; d <= 4; d++ {
		for dy := -d; dy <= d; dy++ {
			dx := d - int(math.Abs(float64(dy)))
			for _, sign := range []int{-1, 1} {
				v := DesktopCell{p.Col + sign*dx, p.Row + dy}
				if v.Col >= 0 && v.Col < cols && v.Row >= 0 && v.Row < rows && !used[v] {
					return v
				}
			}
		}
	}
	return p
}
func (s *State) desktopTopInset() float64 {
	if s.IndependentDesktop() && s.OverlayBrutal {
		return TopBarHeight
	}
	return 0
}
func (s *State) desktopGridHeight(h float64) float64 {
	if s.desktopTopInset() > 0 {
		return h - s.desktopTopInset() + 58
	}
	return h
}
func (s *State) desktopCells(w, h float64) map[string]DesktopCell {
	cols, rows := s.desktopGrid(w, s.desktopGridHeight(h))
	used := map[DesktopCell]bool{}
	out := map[string]DesktopCell{}
	for i, id := range s.desktopAllIDs() {
		if len(used) >= cols*rows {
			break
		}
		p, ok := s.DesktopPositions[id]
		if !ok {
			p = DesktopCell{Col: i / rows, Row: i % rows}
		}
		p = chooseDesktopCell(p, cols, rows, used)
		if used[p] {
			found := false
			for x := 0; x < cols && !found; x++ {
				for y := 0; y < rows; y++ {
					q := DesktopCell{x, y}
					if !used[q] {
						p = q
						found = true
						break
					}
				}
			}
			if !found {
				break
			}
		}
		used[p] = true
		out[id] = p
	}
	return out
}
func (s *State) DesktopRects(w, h float64) []DesktopIconRect {
	cells := s.desktopCells(w, h)
	f := s.DesktopIconFactor()
	out := make([]DesktopIconRect, 0, len(cells))
	for _, id := range s.desktopAllIDs() {
		cell, ok := cells[id]
		if !ok {
			continue
		}
		inset := s.desktopTopInset()
		p := s.clampDesktopPoint(DesktopPoint{desktopX + float64(cell.Col)*desktopStep*f, desktopY + float64(cell.Row)*desktopStep*f}, w, s.desktopGridHeight(h))
		p.Y += inset
		if group, ok := s.DesktopDragGroup[id]; ok {
			p = group
		} else if s.DesktopDrag.ID == id {
			p = s.DesktopDrag.Point
		}
		out = append(out, DesktopIconRect{id, Rect{p.X, p.Y, desktopW * f, desktopH * f}})
	}
	return out
}
func (s *State) DesktopIconAction(id string) string {
	if !s.DesktopLayer() || s.DesktopIconsHidden {
		return ""
	}
	switch id {
	case "bin":
		if s.Explorer.ReadOnly {
			return "namespace:" + RecycleNamespace
		}
		return "jump:" + filepath.Join(s.Explorer.Root, "Recycle Bin")
	case "pc":
		if s.Explorer.ReadOnly {
			return "thispc"
		}
		return "jump:" + s.Explorer.Root
	case "studio":
		return "app:Studio"
	}
	if _, ok := s.DesktopFileAt(id); ok {
		return "desktop-file:open:" + id
	}
	return ""
}
func (s *State) DesktopFolderAction() string {
	if s.Explorer.ReadOnly {
		for _, p := range s.Places {
			if p.Name == "Desktop" {
				if p.Outside {
					return "external-folder:" + p.Path
				}
				return "jump:" + p.Path
			}
		}
	}
	return "jump:" + filepath.Join(s.Explorer.Root, "Desktop")
}
func (s *State) MoveDesktopIcon(id string, x, y, w, h float64) bool {
	if !s.DesktopLayer() || s.Window != "" || s.DesktopIconsHidden || !s.HasDesktopIcon(id) {
		return false
	}
	if s.moveDesktopGroup(id, x, y, w, h) {
		return true
	}
	s.DesktopDragGroup = nil
	inset := s.desktopTopInset()
	p := s.clampDesktopPoint(DesktopPoint{x, y - inset}, w, s.desktopGridHeight(h))
	p.Y += inset
	s.DesktopDrag = DesktopMove{id, p}
	return true
}
func (s *State) CommitDesktopIcon(w, h float64) bool {
	if len(s.DesktopDragGroup) > 1 {
		return s.commitDesktopGroup(w, h)
	}
	d := s.DesktopDrag
	s.DesktopDrag = DesktopMove{}
	if !s.HasDesktopIcon(d.ID) || !s.DesktopLayer() {
		return false
	}
	cells := s.desktopCells(w, h)
	used := map[DesktopCell]bool{}
	for id, p := range cells {
		if id != d.ID {
			used[p] = true
		}
	}
	cols, rows := s.desktopGrid(w, s.desktopGridHeight(h))
	f := s.DesktopIconFactor()
	p := DesktopCell{int(math.Round((d.Point.X - desktopX) / (desktopStep * f))), int(math.Round((d.Point.Y - desktopY - s.desktopTopInset()) / (desktopStep * f)))}
	p = chooseDesktopCell(p, cols, rows, used)
	if used[p] {
		if old, ok := cells[d.ID]; ok {
			p = old
		} else {
			return false
		}
	}
	if s.DesktopPositions == nil {
		s.DesktopPositions = map[string]DesktopCell{}
	}
	s.DesktopPositions[d.ID] = p
	s.SetDesktopSelection([]string{d.ID})
	return true
}
func (s *State) PreviewWindowRect(w, h float64) Rect {
	if s.IndependentWindow() {
		return Rect{0, 0, w, h}
	}
	if s.PreviewMax {
		return Rect{0, 0, w, max(1, h-72)}
	}
	ww := min(w*.76, 1180.)
	hh := min(h*.80, h-85)
	if w < 900 {
		ww = w - 30
	}
	top := 32.
	if s.Window == "Files" {
		ww = min(1180., w*.96)
		hh = min(720., h-105)
		top = max(12., h*.025)
	}
	if s.Window == "Calc" {
		ww = min(690., ww)
	}
	ww = max(1, ww)
	hh = max(1, hh)
	p := DesktopPoint{(w - ww) / 2, top}
	if saved, ok := s.PreviewPositions[s.Window]; ok {
		p = saved
	}
	p = clampPreviewWindow(p, ww, w, h)
	return Rect{p.X, p.Y, ww, hh}
}
func clampPreviewWindow(p DesktopPoint, windowW, w, h float64) DesktopPoint {
	// Keep the title bar reachable even if the user drags most of the
	// simulated window against an edge. Real HWNDs are never repositioned.
	minVisible := min(120., windowW)
	return DesktopPoint{max(-windowW+minVisible, min(max(0, w-minVisible), p.X)), max(0, min(max(0, h-110), p.Y))}
}
func (s *State) MovePreviewWindow(name string, x, y, w, h float64) bool {
	if s.Surface != SurfacePreview || s.PreviewMax || s.Window == "" || name != s.Window {
		return false
	}
	r := s.PreviewWindowRect(w, h)
	if s.PreviewPositions == nil {
		s.PreviewPositions = map[string]DesktopPoint{}
	}
	s.PreviewPositions[name] = clampPreviewWindow(DesktopPoint{x, y}, r.W, w, h)
	return true
}
