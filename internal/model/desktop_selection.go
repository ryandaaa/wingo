package model

import (
	"math"
	"sort"
)

// Session-only desktop selection. The marquee is not saved in preferences.
type DesktopMarquee struct {
	Active   bool
	Start    DesktopPoint
	Rect     Rect
	Base     []string
	Additive bool
}

func (s *State) DesktopSelectedIDs() []string {
	seen := map[string]bool{}
	var ids []string
	for _, id := range s.DesktopSelection {
		if s.HasDesktopIcon(id) && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 && s.HasDesktopIcon(s.DesktopSelected) {
		ids = append(ids, s.DesktopSelected)
	}
	return ids
}
func (s *State) DesktopIsSelected(id string) bool {
	if len(s.DesktopSelection) == 0 {
		return s.DesktopSelected == id && id != ""
	}
	for _, v := range s.DesktopSelection {
		if v == id {
			return true
		}
	}
	return false
}
func (s *State) SetDesktopSelection(ids []string) {
	s.DesktopSelection = nil
	s.DesktopSelected = ""
	seen := map[string]bool{}
	for _, id := range ids {
		if !seen[id] && s.HasDesktopIcon(id) {
			seen[id] = true
			s.DesktopSelection = append(s.DesktopSelection, id)
		}
	}
	if len(s.DesktopSelection) > 0 {
		s.DesktopSelected = s.DesktopSelection[0]
	}
}
func (s *State) SelectDesktopIcon(id string, toggle bool) {
	if !s.HasDesktopIcon(id) {
		return
	}
	if !toggle {
		s.SetDesktopSelection([]string{id})
		return
	}
	prior := s.DesktopSelectedIDs()
	var next []string
	found := false
	for _, v := range prior {
		if v == id {
			found = true
		} else {
			next = append(next, v)
		}
	}
	if !found {
		next = append(next, id)
	}
	s.SetDesktopSelection(next)
}
func (s *State) BeginDesktopMarquee(x, y float64, additive bool) bool {
	if !s.DesktopLayer() || s.Window != "" || s.DesktopIconsHidden || y < s.desktopTopInset() {
		return false
	}
	base := s.DesktopSelectedIDs()
	s.DesktopMarquee = DesktopMarquee{Active: true, Start: DesktopPoint{x, y}, Base: base, Additive: additive}
	if !additive {
		s.SetDesktopSelection(nil)
	}
	return true
}
func intersectsDesktop(a, b Rect) bool {
	return a.W > 0 && a.H > 0 && a.X < b.Right() && a.Right() > b.X && a.Y < b.Bottom() && a.Bottom() > b.Y
}
func (s *State) UpdateDesktopMarquee(x, y, w, h float64) {
	m := &s.DesktopMarquee
	if !m.Active {
		return
	}
	x = max(0, min(w, x))
	y = max(s.desktopTopInset(), min(h, y))
	m.Rect = Rect{min(m.Start.X, x), min(m.Start.Y, y), math.Abs(x - m.Start.X), math.Abs(y - m.Start.Y)}
	var ids []string
	if m.Additive {
		ids = append(ids, m.Base...)
	}
	for _, v := range s.DesktopRects(w, h) {
		if intersectsDesktop(m.Rect, v.Rect) {
			ids = append(ids, v.ID)
		}
	}
	s.SetDesktopSelection(ids)
}
func (s *State) EndDesktopMarquee(cancel bool) {
	if cancel && s.DesktopMarquee.Active {
		s.SetDesktopSelection(s.DesktopMarquee.Base)
	}
	s.DesktopMarquee = DesktopMarquee{}
}
func (s *State) DesktopDragIDs() []string {
	var ids []string
	for id := range s.DesktopDragGroup {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
func (s *State) DesktopDragging(id string) bool {
	if s.DesktopDrag.ID == id {
		return true
	}
	_, ok := s.DesktopDragGroup[id]
	return ok
}

// Group drag preserves the layout geometry. Clamp the translation as one
// unit, not each shortcut independently (which would collapse them at edges).
func (s *State) moveDesktopGroup(id string, x, y, w, h float64) bool {
	ids := s.DesktopSelectedIDs()
	if len(ids) < 2 || !s.DesktopIsSelected(id) {
		return false
	}
	cells := s.desktopCells(w, h)
	anchor, ok := cells[id]
	if !ok {
		return false
	}
	inset := s.desktopTopInset()
	f := s.DesktopIconFactor()
	dx, dy := x-(desktopX+float64(anchor.Col)*desktopStep*f), y-(desktopY+float64(anchor.Row)*desktopStep*f+inset)
	lowX, highX, lowY, highY := -w, w, -h, h
	for _, v := range ids {
		p, ok := cells[v]
		if !ok {
			return false
		}
		ox, oy := desktopX+float64(p.Col)*desktopStep*f, desktopY+float64(p.Row)*desktopStep*f+inset
		lowX = max(lowX, 5-ox)
		highX = min(highX, w-desktopW*f-5-ox)
		lowY = max(lowY, inset+5-oy)
		highY = min(highY, s.desktopGridHeight(h)-70+inset-desktopH*f-oy)
	}
	dx = max(lowX, min(highX, dx))
	dy = max(lowY, min(highY, dy))
	s.DesktopDragGroup = map[string]DesktopPoint{}
	for _, v := range ids {
		p := cells[v]
		s.DesktopDragGroup[v] = DesktopPoint{desktopX + float64(p.Col)*desktopStep*f + dx, desktopY + float64(p.Row)*desktopStep*f + inset + dy}
	}
	s.DesktopDrag = DesktopMove{id, s.DesktopDragGroup[id]}
	return true
}
func (s *State) commitDesktopGroup(w, h float64) bool {
	drag, group := s.DesktopDrag, s.DesktopDragGroup
	defer func() { s.DesktopDrag = DesktopMove{}; s.DesktopDragGroup = nil }()
	cells := s.desktopCells(w, h)
	anchor, ok := cells[drag.ID]
	if !ok || len(group) < 2 {
		return false
	}
	f := s.DesktopIconFactor()
	dc := int(math.Round((drag.Point.X-desktopX)/(desktopStep*f))) - anchor.Col
	dr := int(math.Round((drag.Point.Y-desktopY-s.desktopTopInset())/(desktopStep*f))) - anchor.Row
	cols, rows := s.desktopGrid(w, s.desktopGridHeight(h))
	used := map[DesktopCell]bool{}
	for id, cell := range cells {
		if _, ok := group[id]; !ok {
			used[cell] = true
		}
	}
	legal := func(c, r int) bool {
		for id := range group {
			p, ok := cells[id]
			if !ok {
				return false
			}
			q := DesktopCell{p.Col + c, p.Row + r}
			if q.Col < 0 || q.Row < 0 || q.Col >= cols || q.Row >= rows || used[q] {
				return false
			}
		}
		return true
	}
	found := legal(dc, dr)
	// Try nearby translations deterministically; no overlapping icons or
	// independent moves if the chosen group cannot fit.
	if !found {
	outer:
		for radius := 1; radius <= 4; radius++ {
			for dy := -radius; dy <= radius; dy++ {
				dx := radius - int(math.Abs(float64(dy)))
				for _, sgn := range []int{-1, 1} {
					a, b := dc+sgn*dx, dr+dy
					if legal(a, b) {
						dc, dr = a, b
						found = true
						break outer
					}
				}
			}
		}
	}
	if !found {
		return false
	}
	if s.DesktopPositions == nil {
		s.DesktopPositions = map[string]DesktopCell{}
	}
	for id := range group {
		p := cells[id]
		s.DesktopPositions[id] = DesktopCell{p.Col + dc, p.Row + dr}
	}
	return true
}
