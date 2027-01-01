package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

func bootTimeLabel(v model.BootDuration) string {
	if !v.Known {
		return "—"
	}
	if v.MS < 1000 {
		return fmt.Sprintf("%d ms", v.MS)
	}
	return fmt.Sprintf("%.1f s", float64(v.MS)/1000)
}
func (c *canvas) taskBootHistory(r model.Rect) {
	h := &c.s.TaskBoot
	x, y, w := r.X+24, r.Y+20, r.W-48
	c.opticalText("Boot history", x, y+20, 20, 650, c.p.Ink)
	c.bloomAction(model.Rect{X: r.Right() - 182, Y: y + 2, W: 132, H: 36}, "task:boot-back", "Startup apps", "arrow-left", c.p.Soft, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 44, Y: y + 2, W: 32, H: 36}, "task:boot-refresh", "", "refresh-cw", c.p.Soft)
	area := model.Rect{X: x, Y: y + 56, W: w, H: r.Bottom() - y - 90}
	if h.Loading {
		title, detail, action := "Reading startup diagnostics", "Checking recorded boot durations and slowdowns.", "task:boot-cancel"
		if h.CancelRequested {
			title = "Canceling diagnostic read"
			detail = "Closing the local event query."
			action = ""
		}
		c.systemWait(area, title, detail, h.Progress, "events read", action, "Cancel")
		return
	}
	if len(h.Samples) == 0 && len(h.Impacts) == 0 {
		title, detail := "No boot records", "Windows may not have recorded boot performance yet."
		if h.Error != "" {
			title = "Boot history unavailable"
			detail = h.Error
		}
		c.systemWait(area, title, detail, 0, "", "task:boot-refresh", "Refresh")
		return
	}
	gap := 12.
	left, right := model.Rect{X: area.X, Y: area.Y, W: (area.W - gap) * .57, H: area.H}, model.Rect{}
	right = model.Rect{X: left.Right() + gap, Y: area.Y, W: area.Right() - left.Right() - gap, H: area.H}
	if area.W < 700 {
		left.W = area.W
		left.H = max(100., area.H*.48)
		right = model.Rect{X: area.X, Y: left.Bottom() + gap, W: area.W, H: max(1, area.Bottom()-left.Bottom()-gap)}
	}
	c.rr(left.X, left.Y, left.W, left.H, 18, c.p.Soft)
	c.rr(right.X, right.Y, right.W, right.H, 18, c.p.Soft)
	lx, ly, lw := left.X+13, left.Y+16, left.W-26
	c.opticalText("Recorded boots", lx, ly+9, 16, 650, c.p.Ink)
	c.rightText(fmt.Sprintf("%d boots", len(h.Samples)), left.Right()-14, c.opticalBaseline(ly+9, 12, 400), 12, 400, c.p.Sub)
	ly += 33
	cols := []float64{lx, lx + lw*.25, lx + lw*.40, lx + lw*.60, lx + lw*.81}
	widths := []float64{lw * .25, lw * .15, lw * .20, lw * .21, lw * .19}
	for i, label := range []string{"Date", "Time", "Total", "Main path", "Post boot"} {
		c.opticalText(c.ellipsis(label, widths[i]-5, 11, 500), cols[i], ly+8, 11, 500, c.p.Sub)
	}
	ly += 27
	vis := max(0, int((left.Bottom()-ly-10)/43))
	lim := max(0, len(h.Samples)-vis)
	off := min(c.s.TaskBootSampleScroll, lim)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: lx, Y: ly, W: lw, H: max(1, left.Bottom()-ly)}, Path: "@task-boot-samples", Limit: lim})
	for i, v := range h.Samples[off:min(len(h.Samples), off+vis)] {
		cy := ly + float64(i)*43 + 17
		date := v.Time.Local().Format("02 Jan 2006")
		if widths[0] < 80 {
			date = v.Time.Local().Format("02 Jan")
		}
		c.opticalText(c.ellipsis(date, widths[0]-5, 12, 550), cols[0], cy, 12, 550, c.p.Ink)
		c.opticalText(v.Time.Local().Format("15:04"), cols[1], cy, 11, 400, c.p.Sub)
		for j, d := range []model.BootDuration{v.Total, v.Main, v.Post} {
			c.opticalText(c.ellipsis(bootTimeLabel(d), widths[j+2]-5, 13, 550), cols[j+2], cy, 13, 550, c.p.Ink)
		}

	}
	rx, ry, rw := right.X+13, right.Y+16, right.W-26
	var impacts []model.BootImpact
	for _, v := range h.Impacts {
		if strings.Contains(strings.ToLower(v.Name+" "+v.Friendly), strings.ToLower(c.s.TaskQuery)) {
			impacts = append(impacts, v)
		}
	}
	c.opticalText(c.ellipsis("Recorded startup slowdowns", rw-30, 16, 650), rx, ry+9, 16, 650, c.p.Ink)
	ry += 33
	c.opticalText("App or service", rx, ry+8, 11, 500, c.p.Sub)
	c.rightText("Worst recorded delay", rx+rw, c.opticalBaseline(ry+8, 11, 500), 11, 500, c.p.Sub)
	ry += 27
	maxRows := max(0, int((right.Bottom()-ry-10)/43))
	il := max(0, len(impacts)-maxRows)
	ioff := min(c.s.TaskBootImpactScroll, il)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: rx, Y: ry, W: rw, H: max(1, right.Bottom()-ry)}, Path: "@task-boot-impact", Limit: il})
	for i, v := range impacts[ioff:min(len(impacts), ioff+maxRows)] {
		cy := ry + float64(i)*43 + 17
		name := v.Friendly
		if name == "" {
			name = v.Name
		}
		c.opticalText(c.ellipsis(name, rw-92, 13, 550), rx, cy, 13, 550, c.p.Ink)
		c.rightText(bootTimeLabel(v.Delay), rx+rw, c.opticalBaseline(cy, 13, 550), 13, 550, c.p.Ink)
	}
	if len(impacts) == 0 {
		c.opticalText("No matching slowdown records", rx, ry+20, 12, 400, c.p.Sub)
	}
	status := "Read-only Windows diagnostics"
	if h.Partial {
		status = "Recent or partial Windows diagnostics"
	}
	if h.Error != "" {
		status = h.Error
	}
	if c.s.NativeMode {
		c.opticalText(c.ellipsis(status, w, 12, 400), x, r.Bottom()-16, 12, 400, c.p.Sub)
	}
}
