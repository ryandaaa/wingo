package ui

import (
	"errors"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"math"
	"path/filepath"
	"strings"
)

func (c *canvas) bloomFolderInspector(r model.Rect, target model.InspectorTarget, compactHero ...float64) float64 {
	ex := &c.s.Explorer
	rows, err := ex.InspectorChildren(target.Path)
	useful := make([]model.Entry, 0, 4)
	if err == nil {
		for _, v := range rows {
			if !v.Link {
				useful = append(useful, v)
			}
			if len(useful) == 4 {
				break
			}
		}
	}
	x := r.X + 2
	w := r.W - 4
	reserve := 218.
	if len(useful) > 0 {
		reserve += float64(min(3, len(useful))) * 34
	}
	heroH := min(218., max(114., r.H-reserve))
	if len(compactHero) > 0 {
		heroH = min(heroH, max(114., compactHero[0]))
	}
	hero := model.Rect{X: x, Y: r.Y + 40, W: w, H: heroH}
	c.bloomLivingFolder(hero, target, useful, len(rows), err)
	// Close is separate from the toolbar toggle and poster/list hit identities.
	c.inspectorHeader(r)
	y := hero.Bottom() + 8
	y = c.bloomInspectorActions(r, y, target)
	y += 15
	parent := filepath.Base(filepath.Dir(target.Path))
	if strings.EqualFold(filepath.Clean(target.Path), filepath.Clean(ex.Root)) {
		parent = "Home"
	}
	y = c.bloomMetaRow(r, y, "Location", parent)
	modified := "Unavailable"
	if target.Known && target.Entry.InfoKnown {
		modified = target.Entry.Modified.Format("2 Jan 2006, 15:04")
	}
	y = c.bloomMetaRow(r, y, "Modified", modified)
	if err != nil {
		if y+21 <= r.Bottom() {
			label := "Folder contents unavailable"
			if errors.Is(err, model.ErrLoading) {
				label = "Reading folder…"
			}
			c.txt(c.ellipsis(label, r.W-6, 12, 400), r.X+2, y+18, 12, 400, c.p.Sub)
		}
		return y + 22
	}
	if len(useful) == 0 || y+54 > r.Bottom() {
		return y
	}
	y += 12
	c.txt("Inside", r.X+2, y+13, 14, 750, c.p.Ink)
	y += 24
	for _, v := range useful {
		if y+32 > r.Bottom() {
			break
		}
		act := "inspector:child:" + v.Path
		if h := c.hoverLevel(act); h > 0 {
			c.rr(r.X, y, r.W, 32, 11, blendColor(c.p.Chrome, c.p.Soft, h))
		}
		c.entryIcon(v, r.X+4, y+7, 22)
		c.txt(c.ellipsis(v.Name, r.W-62, 13, 400), r.X+34, y+21, 13, 400, c.p.Ink)
		c.icon("chevron-right", r.Right()-22, y+8, 15, c.p.Sub)
		c.hit(model.Rect{X: r.X, Y: y, W: r.W, H: 32}, act, v.Name)
		y += 34
	}
	return y
}
func (c *canvas) bloomLivingFolder(r model.Rect, target model.InspectorTarget, rows []model.Entry, count int, err error) {
	x, y, w, h := r.X, r.Y, r.W, r.H
	// Scale the paper metaphor for compact inspector widths/heights without
	// altering the folder's identity or its actual item count.
	s := min(1., min(w/270., h/218.))
	backY := y + 35*s
	backH := h - 48*s
	c.rr(x+3*s, backY, w-6*s, backH, 14*s, "#bc9748")
	tabW := min(102*s, w*.43)
	c.dc.SetHexColor("#bc9748")
	c.dc.MoveTo(x+3*s, backY+2)
	c.dc.LineTo(x+3*s, backY-5*s)
	c.dc.QuadraticTo(x+3*s, backY-18*s, x+17*s, backY-18*s)
	c.dc.LineTo(x+tabW*.78, backY-18*s)
	c.dc.LineTo(x+tabW, backY+2)
	c.dc.ClosePath()
	c.dc.Fill()
	c.txt("Folder", x+19*s, backY+1, max(10., 13*s), 620, "#33270d")
	pocketH := max(53., 107*s)
	pocketY := r.Bottom() - 7*s - pocketH
	for i, v := range rows[:min(3, len(rows))] {
		cardW := min(82*s, w*.32)
		cardH := 98 * s
		left := x + 20*s + float64(i)*w*.29
		left = min(left, r.Right()-cardW-9*s)
		act := "inspector:poster:" + v.Path
		lift := 9 * s * c.hoverLevel(act)
		card := model.Rect{X: left, Y: y + 46*s - lift, W: cardW, H: cardH}
		angle := (float64(i)*7 - 7) * math.Pi / 180
		art := "poster-document"
		if v.Dir {
			art = "poster-folder"
		} else if model.IsPhoto(v.Name) {
			art = "poster-image"
		}
		if !v.Dir {
			if thumb, ok := c.s.Explorer.Thumbnails.GetOrRequest(c.s.Explorer.Root, v, c.s.Explorer.Async, c.s.NativeMode); ok && thumb.Image != nil {
				// Preserve aspect ratio within the real image's insert.
				c.dc.Push()
				c.dc.Translate(card.X+card.W/2, card.Y+card.H/2)
				c.dc.Rotate(angle)
				c.rr(-card.W/2, -card.H/2, card.W, card.H, 10*s, "#fff7df")
				c.dc.Pop()
				b := thumb.Image.Bounds()
				z := min((card.W-8*s)/float64(b.Dx()), (card.H-8*s)/float64(b.Dy()))
				c.artRotated(thumb.Image, model.Rect{X: card.X + (card.W-float64(b.Dx())*z)/2, Y: card.Y + (card.H-float64(b.Dy())*z)/2, W: float64(b.Dx()) * z, H: float64(b.Dy()) * z}, angle)
			} else {
				c.artRotated(c.e.bloomArt[art], card, angle)
			}
		} else {
			c.artRotated(c.e.bloomArt[art], card, angle)
		}
		// Do not leave a hit target underneath the opaque front pocket.
		visible := min(card.H, pocketY+14*s-card.Y)
		if visible > 9 {
			c.hit(model.Rect{X: card.X, Y: card.Y, W: card.W, H: visible}, act, "Open "+v.Name)
		}
	}
	// Front pocket: the rising asymmetric edge is the actual folder shape,
	// with name and count embedded in it (not labels over generic icon boxes).
	c.dc.SetHexColor("#ffd477")
	leftTop := pocketY + pocketH*.17
	c.dc.MoveTo(x, leftTop+12*s)
	c.dc.QuadraticTo(x, leftTop, x+12*s, leftTop)
	c.dc.LineTo(x+w*.48, leftTop)
	c.dc.LineTo(x+w*.56, pocketY)
	c.dc.LineTo(x+w-16*s, pocketY)
	c.dc.QuadraticTo(x+w, pocketY, x+w, pocketY+16*s)
	c.dc.LineTo(x+w, pocketY+pocketH-22*s)
	c.dc.QuadraticTo(x+w, pocketY+pocketH, x+w-22*s, pocketY+pocketH)
	c.dc.LineTo(x+22*s, pocketY+pocketH)
	c.dc.QuadraticTo(x, pocketY+pocketH, x, pocketY+pocketH-22*s)
	c.dc.ClosePath()
	c.dc.Fill()
	countLabel := fmt.Sprintf("%d items", count)
	if count == 1 {
		countLabel = "1 item"
	}
	if err != nil {
		countLabel = "Unavailable"
		if errors.Is(err, model.ErrLoading) {
			countLabel = "Reading…"
		}
	}
	c.rightText(countLabel, x+w-16*s, pocketY+22*s, max(10., 13*s), 620, "#37260d")
	name := filepath.Base(target.Path)
	size := 32 * s
	if c.measure(name, size, 750) > w-32*s {
		size = 21 * s
	}
	size = max(13., size)
	c.txt(c.ellipsis(name, w-32*s, size, 750), x+16*s, pocketY+pocketH-25*s, size, 750, "#37260d")
}

func (c *canvas) bloomInspectorActions(r model.Rect, y float64, t model.InspectorTarget) float64 {
	if y+38 > r.Bottom() {
		return y
	}
	w := max(1., (r.W-5)/2)
	action, label, icon := "inspector:open:"+t.Path, "Open", "folder-open"
	if !t.Selected {
		action = "inspector:parent"
		label = "Parent"
		icon = "arrow-up"
	}
	c.bloomAction(model.Rect{X: r.X, Y: y, W: w, H: 38}, action, label, icon, c.p.Active, c.p.Ink)
	c.bloomAction(model.Rect{X: r.X + w + 5, Y: y, W: w, H: 38}, "inspector:copy:"+t.Path, "Copy path", "copy", c.p.Paper, c.p.Ink)
	return y + 38
}
func (c *canvas) bloomMetaRow(r model.Rect, y float64, label, value string) float64 {
	if y+39 > r.Bottom() {
		return y
	}
	c.txt(label, r.X+2, y+19, 13, 400, c.p.Sub)
	c.rightText(c.ellipsis(value, r.W*.64-8, 13, 400), r.Right()-2, y+19, 13, 400, c.p.Ink)
	c.line(r.X+2, y+35, r.Right()-2, y+35, c.p.Soft)
	return y + 40
}
