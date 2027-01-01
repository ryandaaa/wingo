package ui

import (
	"fmt"
	"path/filepath"

	"github.com/ryandaaa/wingo/internal/model"
)

func filesTabName(tab model.Tab) (string, string) {
	if label := model.NamespaceTitle(tab.Special); label != "" {
		return label, "folder-open"
	}
	switch tab.Special {
	case "Drives":
		return "This PC", "monitor"
	case "Gallery":
		return "Gallery", "image"
	}
	if tab.Current.Path == "" {
		return "Home", "home"
	}
	return filepath.Base(tab.Current.Path), "folder-open"
}

// The rail has permanent geometry: close-on-hover and scrolling never
// shift the tab slots or the plus button.
func (c *canvas) filesTabRail(r model.Rect, canToggle bool) {
	ex := &c.s.Explorer
	compact := r.W < 80
	w := r.W - 12
	x := r.X + 6
	y := r.Y + 6
	c.line(r.Right()-.5, r.Y+5, r.Right()-.5, r.Bottom()-6, c.p.Soft)
	plus := model.Rect{X: x, Y: y, W: w, H: 34}
	finishPlus := c.beginPress(plus, "newtab")
	if c.s.Hover == "newtab" {
		c.rr(plus.X, plus.Y, plus.W, plus.H, 10, blendColor(c.p.Chrome, c.p.Ink, .075))
	}
	plusX := plus.X + 8
	if compact {
		plusX = plus.X + (plus.W-18)/2
	}
	c.icon("plus", plusX, plus.Y+(plus.H-18)/2, 18, c.p.Ink)
	if !compact {
		c.opticalText("New tab", plus.X+31, plus.Y+plus.H/2, 12, 400, c.p.Ink)
	}
	finishPlus()
	c.hit(plus, "newtab", "New tab")
	y += 40
	listBottom := r.Bottom() - 4
	if canToggle {
		toggle := model.Rect{X: x, Y: r.Bottom() - 39, W: w, H: 34}
		action, label, icon := "tabs:collapse", "Minimize tabs", "chevron-left"
		if compact {
			action, label, icon = "tabs:expand", "Expand tabs", "chevron-right"
		}
		c.button(toggle, action, "", icon, "")
		c.hit(toggle, action, label)
		listBottom = toggle.Y - 6
	}
	list := model.Rect{X: x, Y: y, W: w, H: max(0, listBottom-y)}
	capacity := max(1, int(list.H/model.FilesTabRowPitch))
	start := ex.VisibleTabStart(capacity)
	limit := max(0, len(ex.Tabs)-capacity)
	if limit > 0 {
		c.scrolls = append(c.scrolls, ScrollRegion{Rect: list, Path: "@files-tabs", Limit: limit})
	}
	for i := start; i < min(len(ex.Tabs), start+capacity); i++ {
		tab := ex.Tabs[i]
		name, icon := filesTabName(tab)
		a := fmt.Sprintf("tab:%d", i)
		closeAction := fmt.Sprintf("untab:%d", i)
		tr := model.Rect{X: x, Y: y + float64(i-start)*model.FilesTabRowPitch, W: w, H: 33}
		finish := c.beginPress(tr, a)
		fill, ink := "", c.p.Ink
		if i == ex.Active {
			fill = c.p.Active
		} else if c.s.Hover == a || c.s.Hover == closeAction {
			fill = blendColor(c.p.Chrome, c.p.Ink, .075)
		}
		if fill != "" {
			c.rr(tr.X, tr.Y, tr.W, tr.H, 10, fill)
		}
		cy := tr.Y + tr.H/2
		showClose := !c.s.Drag.Active && (c.s.Hover == a || c.s.Hover == closeAction)
		if compact {
			number := fmt.Sprintf("#%d", i+1)
			position := tr.X + (tr.W-c.measure(number, 12, 400))/2
			if showClose {
				position = tr.X + 3
			}
			c.opticalText(number, position, cy, 12, 400, ink)
		} else {
			c.icon(icon, tr.X+8, cy-9, 18, ink)
			c.opticalText(c.ellipsis(name, tr.W-54, 12, 400), tr.X+31, cy, 12, 400, ink)
		}
		c.hit(tr, a, fmt.Sprintf("Tab #%d: %s", i+1, name))
		if showClose {
			close := model.Rect{X: tr.Right() - 23, Y: tr.Y + 3, W: 23, H: 27}
			if compact {
				close.X, close.W = tr.Right()-16, 16
			}
			closeFinish := c.beginPress(close, closeAction)
			c.icon("x", close.X+(close.W-14)/2, cy-7, 14, ink)
			closeFinish()
			c.hit(close, closeAction, "Close tab")
		}
		finish()
		if c.s.Drag.Active && c.s.Drag.Target == a {
			lineY := tr.Y - 1
			if c.s.Drag.After {
				lineY = tr.Bottom() + 1
			}
			c.rr(tr.X+3, lineY, tr.W-6, 3, 1.5, c.p.Primary)
		}
	}
	if limit > 0 {
		track := list.H - 3
		thumb := max(16, track*float64(capacity)/float64(len(ex.Tabs)))
		c.rr(r.Right()-4, list.Y+(track-thumb)*float64(start)/float64(limit), 2, thumb, 1, c.p.Sub)
	}
}
