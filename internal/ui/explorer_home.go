package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"math"
	"strings"
)

func (c *canvas) home(r model.Rect) {
	r.X += 4
	r.W = max(1, r.W-8)
	ex := &c.s.Explorer
	places, recent := c.s.HomeItems()
	query := strings.TrimSpace(ex.Tab().Query)
	showRecent := query == "" || len(recent) > 0 || c.s.RecentLoading
	if len(places) == 0 && !showRecent {
		c.emptySearchResult(r, query)
		return
	}
	cols := max(1, min(len(places), int(r.W/79)))
	if query != "" {
		cols = max(1, min(6, int(r.W/95)))
	}
	rows := (len(places) + cols - 1) / cols
	compact := r.W < 400 && r.H < 240
	rowStep, recentOffset, recentHeight, recentGap, recentRow := 88., 72., 74., 37., 40.
	if compact {
		rowStep, recentOffset, recentHeight, recentGap, recentRow = 72, 56, 56, 30, 36
	}
	recentRows := max(0, len(recent)-1)
	needed := recentOffset + float64(rows)*rowStep
	if showRecent {
		if len(places) == 0 {
			needed = 22
		}
		needed += recentGap + recentHeight + 8 + float64(recentRows)*recentRow
	}
	if needed <= r.H {
		c.homeContents(r, places, recent, cols, rows, compact, showRecent)
		return
	}
	const step = 76.
	maxOffset := needed - r.H
	limit := max(1, int(math.Ceil(maxOffset/step)))
	scroll := max(0, min(limit, ex.Tab().Current.Scroll))
	off := min(maxOffset, float64(scroll)*step)
	virt := model.Rect{X: r.X, Y: r.Y - off, W: r.W, H: needed}
	start := len(c.hits)
	c.clipViewport(r, func() { c.homeContents(virt, places, recent, cols, rows, compact, showRecent) })
	out := c.hits[:start]
	for _, hit := range c.hits[start:] {
		if strings.HasPrefix(hit.Action, "qa:") && hit.Rect.H < 45 {
			continue
		}
		out = append(out, hit)
	}
	c.hits = out
	track := model.Rect{X: r.Right() + 7, Y: r.Y + 4, W: 3, H: max(1, r.H-8)}
	thumb := min(track.H, max(20., track.H*r.H/needed))
	c.rr(track.X, track.Y, track.W, track.H, 1.5, c.p.Soft)
	c.rr(track.X, track.Y+(track.H-thumb)*off/maxOffset, track.W, thumb, 1.5, blendColor(c.p.Paper, c.p.Sub, .6))
	c.scrolls = append(c.scrolls, ScrollRegion{r, "@files-home", limit})
}
func (c *canvas) homeContents(r model.Rect, places []model.Place, recent []string, cols, rows int, compact, showRecent bool) {
	if len(places) > 0 {
		c.txt("Quick access", r.X, r.Y+22, 18, 620, c.p.Ink)
	}
	cw := r.W / float64(cols)
	titleY, rowStep, tileH, iconSize, captionY, recentOffset := 43., 88., 79., 48., 67., 72.
	if compact {
		titleY, rowStep, tileH, iconSize, captionY, recentOffset = 36, 72, 68, 42, 55, 56
	}
	for i, v := range places {
		xx, yy := r.X+float64(i%cols)*cw, r.Y+titleY+float64(i/cols)*rowStep
		if yy+tileH > r.Bottom() {
			break
		}
		ic := min(iconSize, cw-20)
		icon := v.Icon
		// Final Astra reference supersedes the previous direct-symbol choice.
		if v.Name == "Documents" {
			icon = "file-text"
		}
		action := "qa:jump:" + v.Path
		if v.Outside {
			action = "qa:external-folder:" + v.Path
		}
		if hover := c.hoverLevel(action); hover > 0 {
			c.rr(xx+4, yy, cw-8, tileH, 12, blendColor(c.p.Paper, c.p.Soft, hover))
		}
		press := c.pressLevel(action)
		size := ic * (1 - .07*press)
		c.folder(xx+cw/2-size/2, yy+7+(ic-size)/2, size, icon)
		c.center(c.ellipsis(v.Name, cw-10, 13, 400), xx+cw/2, yy+captionY, 13, 400, c.p.Ink)
		c.hit(model.Rect{X: xx, Y: yy, W: cw, H: tileH + 4}, action, v.Name)
	}
	if !showRecent {
		return
	}
	y := r.Y + recentOffset + float64(rows)*rowStep
	if len(places) == 0 {
		y = r.Y + 22
	}
	if y+29 > r.Bottom() {
		return
	}
	c.bloomRecent(r, y, recent, compact)
}
