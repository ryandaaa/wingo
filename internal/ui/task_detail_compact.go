package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

// Compact displays retain a fixed close/header and action footer. Scroll
// internal metric groups instead of letting controls escape the panel.
func (c *canvas) compactTaskDetail(r model.Rect, p model.Process, colors []string) {
	s := c.s
	if r.W >= 520 && r.H >= 260 {
		c.wideCompactTaskDetail(r, p, colors)
		return
	}
	x, y, w := r.X+18, r.Y+18, r.W-36
	c.opticalText(c.ellipsis(p.PresentationName(), max(20., w-44), 18, 630), x, y+19, 18, 630, c.p.Ink)
	tiny := r.H < 220
	identityRow := func(cy float64) {
		c.opticalText(fmt.Sprintf("PID %d", p.PID), x, cy, 12, 400, c.p.Sub)
		c.rightText(fmt.Sprintf("%d threads", p.Threads), x+w, c.opticalBaseline(cy, 12, 400), 12, 400, c.p.Sub)
	}
	top := y + 64
	if tiny {
		top = y + 41
	} else {
		identityRow(y + 47)
	}
	end := r.Bottom() - 14
	action := p.App && p.Created > 0 && !strings.EqualFold(p.Name, "explorer.exe")
	if action && r.H >= 140 {
		aw := min(w, 180.)
		c.bloomAction(model.Rect{X: x + w - aw, Y: end - 38, W: aw, H: 38}, "task:end", "End task", "x", c.p.Soft, map[bool]string{true: "#e49b92", false: "#a3342f"}[s.Dark])
		end -= 49
	}
	available := max(1., end-top)
	metric := 0
	for i, n := range taskNames {
		if s.TaskMetric == n {
			metric = i
		}
	}
	latest := model.TaskSample{CPU: p.CPU, CPUKnown: p.CPUKnown, IO: p.IO, IOKnown: p.IOKnown, Network: p.Network, NetworkKnown: p.NetworkKnown, GPU: p.GPU, GPUKnown: p.GPUKnown}
	if s.Tasks.MemoryTotal > 0 {
		latest.Memory = 100 * float64(p.Memory) / float64(s.Tasks.MemoryTotal)
		latest.MemoryKnown = p.MemoryKnown
	}
	if len(s.TaskProcessHistory) > 0 {
		latest = s.TaskProcessHistory[len(s.TaskProcessHistory)-1]
	}
	chartH := min(86., max(28., available))
	heights := []float64{chartH, 35, 35, 35, 35, 35}
	chartIndex := 0
	if tiny {
		heights = append([]float64{27}, heights...)
		chartIndex = 1
	}
	limit := len(heights) - 1
	total := heights[limit]
	for limit > 0 && total+heights[limit-1] <= available {
		limit--
		total += heights[limit]
	}
	start := min(s.TaskDetailScroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: r, Path: "@task-detail", Limit: limit})
	yy := top
	for i := start; i < len(heights); i++ {
		rh := heights[i]
		if yy+rh > end {
			break
		}
		if tiny && i == 0 {
			identityRow(yy + 12)
		} else if i == chartIndex {
			q := model.Rect{X: x, Y: yy, W: w, H: rh - 5}
			c.rr(q.X, q.Y, q.W, q.H, 16, c.p.Soft)
			value, known := taskValue(latest, metric)
			c.opticalText(taskNames[metric], x+11, q.Y+14, 12, 500, c.p.Sub)
			c.rightText(c.ellipsis(taskString(value, known, metric), w*.55, 14, 600), x+w-11, c.opticalBaseline(q.Y+14, 14, 600), 14, 600, colors[metric])
			if q.H >= 55 {
				c.taskPlotHistory(model.Rect{X: x + 9, Y: q.Y + 31, W: w - 18, H: q.H - 37}, metric, colors[metric], false, s.TaskProcessHistory)
			}
		} else {
			k := i - chartIndex - 1
			vals := []float64{p.CPU, float64(p.Memory), p.IO, p.Network, p.GPU}
			known := []bool{p.CPUKnown, p.MemoryKnown, p.IOKnown, p.NetworkKnown, p.GPUKnown}
			v := vals[k]
			label := taskString(v, known[k], k)
			if k == 1 && known[k] {
				label = bytesLabel(p.Memory)
			}
			c.opticalText(taskNames[k], x, yy+10, 12, 550, c.p.Ink)
			c.rightText(label, x+w, c.opticalBaseline(yy+10, 12, 400), 12, 400, c.p.Sub)
			frac := 0.
			if k == 0 || k == 4 {
				frac = min(1., max(0., v/100))
			} else if k == 1 && s.Tasks.MemoryTotal > 0 {
				frac = min(1., v/float64(s.Tasks.MemoryTotal))
			} else {
				frac = min(1., v/1e6)
			}
			for j := 0; j < 18; j++ {
				fill := c.p.Soft
				if known[k] && float64(j) < 18*frac {
					fill = colors[k]
				}
				c.rr(x+float64(j)*(w/18), yy+22, w/18-2, 6, 2, fill)
			}
			c.hit(model.Rect{X: x, Y: yy, W: w, H: rh}, "task:metric:"+taskNames[k], taskNames[k])
		}
		yy += rh
	}
	if limit > 0 && available > 24 {
		th := max(18., available/float64(limit+1))
		c.rr(r.Right()-8, top+float64(start)/float64(limit)*(available-th), 3, th, 1.5, c.p.Soft)
	}
}

func (c *canvas) wideCompactTaskDetail(r model.Rect, p model.Process, colors []string) {
	s := c.s
	x, y, w := r.X+24, r.Y+18, r.W-48
	c.opticalText(c.ellipsis(p.PresentationName(), w-50, 22, 650), x, y+19, 22, 650, c.p.Ink)
	c.opticalText(fmt.Sprintf("PID %d", p.PID), x, y+47, 13, 400, c.p.Sub)
	c.opticalText(fmt.Sprintf("%d threads", p.Threads), x+min(145., w*.25), y+47, 13, 400, c.p.Sub)
	top := y + 72
	bottom := r.Bottom() - 18
	if p.App && p.Created > 0 && !strings.EqualFold(p.Name, "explorer.exe") {
		aw := min(170., w*.35)
		c.bloomAction(model.Rect{X: x + w - aw, Y: bottom - 38, W: aw, H: 38}, "task:end", "End task", "x", c.p.Soft, map[bool]string{true: "#e49b92", false: "#a3342f"}[s.Dark])
		bottom -= 50
	}
	available := max(1., bottom-top)
	chartW := min(300., w*.43)
	chart := model.Rect{X: x, Y: top, W: chartW, H: min(available, 190.)}
	metric := 0
	for i, n := range taskNames {
		if s.TaskMetric == n {
			metric = i
		}
	}
	latest := model.TaskSample{CPU: p.CPU, CPUKnown: p.CPUKnown, IO: p.IO, IOKnown: p.IOKnown, Network: p.Network, NetworkKnown: p.NetworkKnown, GPU: p.GPU, GPUKnown: p.GPUKnown}
	if s.Tasks.MemoryTotal > 0 {
		latest.Memory = 100 * float64(p.Memory) / float64(s.Tasks.MemoryTotal)
		latest.MemoryKnown = p.MemoryKnown
	}
	if len(s.TaskProcessHistory) > 0 {
		latest = s.TaskProcessHistory[len(s.TaskProcessHistory)-1]
	}
	v, k := taskValue(latest, metric)
	c.rr(chart.X, chart.Y, chart.W, chart.H, 21, c.p.Soft)
	c.opticalText(taskNames[metric], chart.X+15, chart.Y+20, 14, 500, c.p.Sub)
	c.opticalText(c.ellipsis(taskString(v, k, metric), chart.W-30, 26, 620), chart.X+15, chart.Y+49, 26, 620, colors[metric])
	if chart.H >= 85 {
		c.taskPlotHistory(model.Rect{X: chart.X + 10, Y: chart.Y + 72, W: chart.W - 20, H: chart.H - 82}, metric, colors[metric], false, s.TaskProcessHistory)
	}
	mx, mw := chart.Right()+20, w-chartW-20
	rh := 35.
	visible := max(1, int(available/rh))
	limit := max(0, len(taskNames)-visible)
	start := min(s.TaskDetailScroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: r, Path: "@task-detail", Limit: limit})
	vals := []float64{p.CPU, float64(p.Memory), p.IO, p.Network, p.GPU}
	known := []bool{p.CPUKnown, p.MemoryKnown, p.IOKnown, p.NetworkKnown, p.GPUKnown}
	yy := top
	for i := start; i < len(taskNames) && yy+rh <= bottom; i++ {
		value := vals[i]
		text := taskString(value, known[i], i)
		if i == 1 && known[i] {
			text = bytesLabel(p.Memory)
		}
		c.opticalText(taskNames[i], mx, yy+10, 13, 550, c.p.Ink)
		c.rightText(text, mx+mw, c.opticalBaseline(yy+10, 12, 400), 12, 400, c.p.Sub)
		frac := 0.
		if i == 0 || i == 4 {
			frac = min(1., max(0., value/100))
		} else if i == 1 && s.Tasks.MemoryTotal > 0 {
			frac = min(1., value/float64(s.Tasks.MemoryTotal))
		} else {
			frac = min(1., value/1e6)
		}
		for j := 0; j < 18; j++ {
			fill := c.p.Soft
			if known[i] && float64(j) < 18*frac {
				fill = colors[i]
			}
			c.rr(mx+float64(j)*(mw/18), yy+22, mw/18-2, 6, 2, fill)
		}
		c.hit(model.Rect{X: mx, Y: yy, W: mw, H: rh}, "task:metric:"+taskNames[i], taskNames[i])
		yy += rh
	}
	if limit > 0 && available > 24 {
		th := max(18., available/float64(limit+1))
		c.rr(r.Right()-8, top+float64(start)/float64(limit)*(available-th), 3, th, 1.5, c.p.Soft)
	}
}
