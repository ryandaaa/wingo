package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"math"
	"strings"
)

func taskPalette(dark bool) Palette {
	if dark {
		return Palette{Chrome: "#2b2c30", Paper: "#1e1f22", Ink: "#f4f3f7", Sub: "#b2b3bc", Soft: "#28292c", Active: "#d4c3ff", Primary: "#d4c3ff", Pop: "#d4c3ff"}
	}
	return Palette{Chrome: "#eeedf3", Paper: "#ffffff", Ink: "#25242a", Sub: "#62616d", Soft: "#f5f4f7", Active: "#6546b0", Primary: "#6546b0", Pop: "#6546b0"}
}

var taskNames = []string{"CPU", "Memory", "I/O", "Network", "GPU"}

func taskTones(dark bool) []string {
	if dark {
		return []string{"#d4c3ff", "#afdace", "#ffd38b", "#a5ceff", "#ffad9b"}
	}
	return []string{"#6546b0", "#236953", "#90560b", "#235d9c", "#984132"}
}
func taskValue(s model.TaskSample, i int) (float64, bool) {
	switch i {
	case 0:
		return s.CPU, s.CPUKnown
	case 1:
		return s.Memory, s.MemoryKnown
	case 2:
		return s.IO, s.IOKnown
	case 3:
		return s.Network, s.NetworkKnown
	case 4:
		return s.GPU, s.GPUKnown
	}
	return 0, false
}
func taskString(v float64, known bool, i int) string {
	if !known {
		return "—"
	}
	if i == 2 {
		if v == 0 {
			return "0 MB/s"
		}
		return fmt.Sprintf("%.1f MB/s", v/1e6)
	}
	if i == 3 {
		if v == 0 {
			return "0 Mbps"
		}
		return fmt.Sprintf("%.1f Mbps", v/1e6)
	}
	if (i == 0 || i == 4) && v > 0 && v < 10 {
		if v < .1 {
			return "<0.1%"
		}
		return fmt.Sprintf("%.1f%%", v)
	}
	return fmt.Sprintf("%.0f%%", v)
}
func (c *canvas) tasks() {
	r := c.windowRect()
	s := c.s
	old := c.p
	c.p = utilityPalette(taskPalette(s.Dark), c.s)
	defer func() { c.p = old }()
	colors := taskTones(s.Dark)
	c.appFrame(r, 24, c.p.Chrome)
	c.hit(r, "noop", "Task Manager")
	c.previewTitleHit(r)
	if !s.IndependentWindow() {
		c.trackedText("Task Manager", r.X+24, c.opticalBaseline(r.Y+26, 18, 640), 18, 640, -.5, c.p.Ink)
	}
	c.button(model.Rect{X: r.Right() - 75, Y: r.Y + 8, W: 38, H: 36}, "task:theme", "", map[bool]string{true: "sun", false: "moon"}[s.Dark], "")
	tab := s.TaskTab
	if tab == "" {
		tab = "Processes"
	}
	bootView := tab == "Startup apps" && s.TaskBootView
	if !bootView {
		c.bloomAction(model.Rect{X: r.Right() - 192, Y: r.Y + 8, W: 100, H: 36}, "task:pause", map[bool]string{true: "Resume", false: "Pause"}[s.TaskPaused], map[bool]string{true: "play", false: "pause"}[s.TaskPaused], c.p.Chrome, c.p.Ink)
	}
	tabY := 52.
	if s.IndependentWindow() && tab == "Performance" && r.W >= 680 {
		tabY = 8
	}
	tinyDetail := r.W < 620 && tab == "Processes" && s.TaskSelected != 0 && !s.TaskCompare
	if !tinyDetail {
		x := r.X + 19
		for i, v := range []struct {
			name, icon string
			w          float64
		}{{"Processes", "layers", 130}, {"Performance", "chart-no-axes-combined", 147}, {"Startup apps", "rocket", 151}} {
			w := v.w
			if r.W < 750 {
				w *= .77
			}
			q := model.Rect{X: x, Y: r.Y + tabY, W: w, H: 38}
			finish := c.beginPress(q, "task:tab:"+v.name)
			fill, ink := blendColor(c.p.Chrome, c.p.Ink, .06), c.p.Ink
			if tab == v.name {
				fill, ink = c.p.Active, c.p.Paper
			}
			if tab == v.name {
				c.rr(q.X, q.Y, q.W, q.H, 22, fill)
			} else if i == 0 {
				c.roundCorners(q, 22, 7, 7, 22, fill)
			} else if i == 2 {
				c.roundCorners(q, 7, 22, 22, 7, fill)
			} else {
				c.rr(q.X, q.Y, q.W, q.H, 7, fill)
			}
			ico := v.icon
			if r.W < 750 {
				ico = ""
			}
			tw := c.measure(v.name, 14, 550)
			if ico != "" {
				tw += 27
			}
			tx := q.X + (q.W-tw)/2
			if ico != "" {
				c.icon(ico, tx, q.Y+10, 18, ink)
				tx += 27
			}
			c.opticalText(v.name, tx, q.Y+19, 14, 550, ink)
			finish()
			c.hit(q, "task:tab:"+v.name, v.name)
			x += w + 4
		}
		if r.W >= 720 && tab == "Processes" {
			for i, v := range []struct {
				label, act string
				on         bool
			}{{"A  Focus", "task:focus", !s.TaskCompare}, {"B  Compare", "task:compare", s.TaskCompare}} {
				q := model.Rect{X: r.Right() - 207 + float64(i)*93, Y: r.Y + 54, W: 91, H: 34}
				fill, ink := c.p.Chrome, c.p.Ink
				if v.on {
					fill, ink = c.p.Ink, c.p.Chrome
				}
				c.bloomAction(q, v.act, v.label, "", fill, ink)
			}
		}
	}
	bodyTop := r.Y + tabY + 51
	if tinyDetail {
		bodyTop = r.Y + 50
	}
	if !tinyDetail && (tab == "Processes" || tab == "Startup apps") {
		label := "Search processes"
		if tab == "Startup apps" {
			label = "Find a startup app"
			if s.TaskBootView {
				label = "Find startup slowdown"
			}
		}
		if r.W >= 620 {
			edge := 205.
			if bootView {
				edge = 90
			}
			sw := min(360., r.W-edge-185)
			sx := r.Right() - edge - sw
			if s.IndependentWindow() {
				sx = r.X + 19
				sw = max(80, r.W-edge-19)
			}
			c.taskSearch(model.Rect{X: sx, Y: r.Y + 8, W: sw, H: 36}, label)
		} else {
			c.taskSearch(model.Rect{X: r.X + 19, Y: r.Y + 99, W: r.W - 38, H: 38}, label)
			bodyTop += 45
		}
	}
	body := model.Rect{X: r.X + 12, Y: bodyTop, W: r.W - 24, H: r.Bottom() - 38 - bodyTop}
	c.rr(body.X, body.Y, body.W, body.H, 25, c.p.Paper)
	if tab == "Performance" {
		c.taskPerformance(body, colors)
	} else if tab == "Startup apps" {
		if s.TaskBootView {
			c.taskBootHistory(body)
		} else {
			c.taskStartup(body)
		}
	} else {
		detail := s.TaskSelected != 0 && !s.TaskCompare
		if detail && body.W <= 900 {
			// Compact windows show a real detail page, never a clipped
			// overlay across metrics and process rows.
			c.taskDetail(body, colors)
		} else {
			sheet := body
			if detail {
				sheet.W -= 310
			}
			c.taskProcesses(sheet, colors)
			if detail {
				c.taskDetail(model.Rect{X: sheet.Right() + 10, Y: body.Y, W: 300, H: body.H}, colors)
			}
		}
	}
	status, refresh := "Live Windows process counters", "Refresh every 2 s"
	if tab == "Processes" {
		status = "Memory: private working set"
	}
	if s.TaskPaused {
		refresh = "Paused"
	}
	if s.Tasks.Time.IsZero() {
		refresh = "Waiting for first sample"
	}
	if tab == "Startup apps" {
		status = "Registered Windows startup entries"
		if bootView {
			status = "Local Windows diagnostics"
			refresh = "On demand"
			if s.TaskBoot.Loading {
				refresh = "Reading log"
			}
		}
	}
	if !s.NativeMode {
		status = "Design fixture (sample values)"
	}
	status = c.ellipsis(status, max(20., r.W-70-c.measure(refresh, 12, 400)), 12, 400)
	c.opticalText(status, r.X+25, r.Bottom()-18, 12, 400, c.p.Sub)
	c.rightText(refresh, r.Right()-26, c.opticalBaseline(r.Bottom()-18, 12, 400), 12, 400, c.p.Sub)

}
func (c *canvas) taskSearch(q model.Rect, label string) {
	cy := q.Y + q.H/2
	fill := c.p.Paper
	if c.s.Dark {
		fill = blendColor(c.p.Chrome, c.p.Ink, .055)
	}
	c.rr(q.X, q.Y, q.W, q.H, q.H/2, fill)
	if c.s.Focus == "task" {
		c.stroke(q.X+1, q.Y+1, q.W-2, q.H-2, q.H/2, c.p.Active)
	}
	c.icon("search", q.X+13, cy-9, 18, c.p.Ink)
	textRoom := q.W - 53
	if q.W > 165 {
		textRoom = q.W - 105
	}
	v := c.s.TaskQuery
	if v == "" {
		v = label
	}
	if c.s.Focus == "task" {
		if c.s.TaskQuery == "" {
			c.opticalText(c.ellipsis(label, max(1, textRoom-3), 13, 400), q.X+43, cy, 13, 400, c.p.Sub)
		}
		c.editText(c.s.TaskQuery, q.X+40, c.opticalBaseline(cy, 13, 400), max(1, textRoom), 13, c.p.Ink, c.p.Active, true)
	} else {
		c.opticalText(c.ellipsis(v, max(1, textRoom), 13, 400), q.X+40, cy, 13, 400, c.p.Sub)
	}
	if q.W > 165 {
		c.rr(q.Right()-67, cy-11, 32, 22, 6, blendColor(c.p.Soft, c.p.Ink, .10))
		c.opticalCentered("Ctrl", q.Right()-51, cy, 12, 400, c.p.Ink)
		c.rr(q.Right()-30, cy-11, 20, 22, 6, blendColor(c.p.Soft, c.p.Ink, .10))
		c.opticalCentered("F", q.Right()-20, cy, 12, 400, c.p.Ink)
	}
	c.hit(q, "focus:task", label)
}
func (c *canvas) taskPlot(q model.Rect, index int, col string, grid bool) {
	c.taskPlotHistory(q, index, col, grid, c.s.TaskHistory)
}
func (c *canvas) taskPlotHistory(q model.Rect, index int, col string, grid bool, hist []model.TaskSample) {
	maxV := 100.
	if index == 2 || index == 3 {
		maxV = 1e6
		for _, a := range hist {
			v, k := taskValue(a, index)
			if k {
				maxV = max(maxV, v)
			}
		}
	}
	if grid {
		for i := 1; i < 5; i++ {
			y := q.Y + float64(i)*q.H/4
			c.line(q.X, y, q.Right(), y, c.p.Soft)
		}
	}
	if len(hist) < 2 {
		return
	}
	// Draw only real adjacent samples. Unknown metrics have no trace.
	step := q.W / float64(max(1, len(hist)-1))
	for i := 1; i < len(hist); i++ {
		v0, k0 := taskValue(hist[i-1], index)
		v1, k1 := taskValue(hist[i], index)
		if !k0 || !k1 {
			continue
		}
		y0 := q.Bottom() - min(1., max(0., v0/maxV))*q.H
		y1 := q.Bottom() - min(1., max(0., v1/maxV))*q.H
		c.dc.SetHexColor(col)
		c.dc.SetLineWidth(1.6)
		c.dc.DrawLine(q.X+float64(i-1)*step, y0, q.X+float64(i)*step, y1)
		c.dc.Stroke()
	}
}

type taskLine struct {
	header string
	count  int
	proc   model.Process
	detail bool
	tree   *model.ProcessTreeRow
}

func (c *canvas) taskProcesses(r model.Rect, colors []string) {
	s := c.s
	x := r.X + 13
	y := r.Y + 14
	w := r.W - 26
	nameW := w*.31 + 4
	gap := 4.
	mw := (w - nameW - 5*gap) / 5
	if r.W < 750 {
		nameW = w * .35
		mw = (w - nameW - 5*gap) / 5
	}
	// Use the vacated summary area for a real process count, never an empty control or placeholder.
	c.opticalText("Processes", x+13, y+24, 13, 400, c.p.Sub)
	// A compact view toggle sits in the existing process summary rather
	// than adding another title-bar control or shifting metric columns.
	treeWidth := 72.
	treeLabel := "Tree"
	if nameW < 160 {
		treeWidth = 35
		treeLabel = ""
	}
	treeFill := c.p.Soft
	treeInk := c.p.Ink
	if s.TaskTree {
		treeFill = c.p.Active
		treeInk = c.p.Paper
	}
	treeButton := model.Rect{X: x + nameW - treeWidth - 5, Y: y + 8, W: treeWidth, H: 32}
	c.bloomAction(treeButton, "task:tree", treeLabel, "network", treeFill, treeInk)
	if treeLabel == "" {
		c.hit(treeButton, "task:tree", "Process tree")
	}

	count := "—"
	if !s.Tasks.Time.IsZero() {
		count = fmt.Sprint(len(s.Tasks.Processes))
	}
	c.trackedText(count, x+13, c.opticalBaseline(y+49, 25, 600), 25, 600, -.5, c.p.Ink)
	if strings.TrimSpace(s.TaskQuery) != "" && !s.Tasks.Time.IsZero() {
		c.opticalText(fmt.Sprintf("%d shown", len(s.ProcessRows())), x+62, y+50, 12, 400, c.p.Sub)
	}
	c.opticalText("Name", x+13, y+93, 13, 400, c.p.Sub)
	if s.TaskSort == "Name" {
		c.icon("arrow-down", x+57, y+86, 14, c.p.Sub)
	}
	c.hit(model.Rect{X: x, Y: y + 68, W: nameW, H: 42}, "task-sort:Name", "Sort process name")
	sample := s.Tasks.Sample()
	for i, n := range taskNames {
		q := model.Rect{X: x + nameW + float64(i)*(mw+gap), Y: y, W: mw, H: 110}
		fill := c.p.Soft
		if s.TaskSort == n {
			fill = blendColor(c.p.Paper, colors[i], .14)
		}
		if i == 0 {
			c.roundCorners(q, 20, 9, 9, 20, fill)
		} else if i == 4 {
			c.roundCorners(q, 9, 20, 20, 9, fill)
		} else {
			c.rr(q.X, q.Y, q.W, q.H, 9, fill)
		}
		v, k := taskValue(sample, i)
		c.opticalText(c.ellipsis(n, mw-24, 13, 400), q.X+12, q.Y+24, 13, 400, c.p.Sub)
		label := taskString(v, k, i)
		fs := 25.
		if mw < 110 {
			fs = 17
		}
		if c.measure(label, fs, 600) > mw-20 {
			fs = 15
		}
		c.trackedText(label, q.X+12, c.opticalBaseline(q.Y+49, fs, 600), fs, 600, -.7, c.p.Ink)
		if s.TaskSort == n {
			c.icon("arrow-down", q.Right()-23, q.Y+11, 14, c.p.Sub)
		}
		c.taskPlot(model.Rect{X: q.X + 2, Y: q.Bottom() - 42, W: max(1, q.W-4), H: 40}, i, colors[i], false)
		c.hit(q, "task-sort:"+n, "Sort "+n)
	}
	y += 124
	if s.Tasks.Time.IsZero() {
		c.opticalCentered("Reading process identities and counters", r.X+r.W/2, y+90, 17, 630, c.p.Ink)
		c.opticalCentered("CPU and I/O rates appear after the next sample.", r.X+r.W/2, y+120, 13, 400, c.p.Sub)
		return
	}
	if s.Tasks.Error != "" {
		c.opticalCentered("Process list unavailable", r.X+r.W/2, y+80, 18, 630, c.p.Ink)
		c.opticalCentered(c.ellipsis(s.Tasks.Error, r.W-40, 13, 400), r.X+r.W/2, y+110, 13, 400, c.p.Sub)
		return
	}
	rows := s.ProcessRows()
	var lines []taskLine
	treeMode := s.TaskTree && strings.TrimSpace(s.TaskQuery) == ""
	if treeMode {
		for _, row := range s.ProcessTreeRows() {
			v := row
			lines = append(lines, taskLine{proc: v.Process, tree: &v})
			if s.TaskCompare && s.TaskSelected == v.Process.PID {
				lines = append(lines, taskLine{proc: v.Process, detail: true})
			}
		}
	} else {
		for _, apps := range []bool{true, false} {
			var g []model.Process
			for _, p := range rows {
				if p.App == apps {
					g = append(g, p)
				}
			}
			if len(g) == 0 {
				continue
			}
			header := "Background processes"
			collapsed := s.TaskBackgroundCollapsed
			if apps {
				header = "Apps"
				collapsed = s.TaskAppsCollapsed
			}
			lines = append(lines, taskLine{header: header, count: len(g)})
			if !collapsed {
				for _, p := range g {
					lines = append(lines, taskLine{proc: p})
					if s.TaskCompare && s.TaskSelected == p.PID {
						lines = append(lines, taskLine{proc: p, detail: true})
					}
				}
			}
		}
	}
	if len(lines) == 0 {
		c.opticalCentered("No matching processes", r.X+r.W/2, y+75, 18, 630, c.p.Ink)
		return
	}
	visible := max(1, int((r.Bottom()-y)/46))
	limit := max(0, len(lines)-visible)
	start := min(s.TaskScroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{model.Rect{X: x, Y: y, W: w, H: max(1, r.Bottom()-y)}, "@tasks", limit})
	maxima := []float64{1, 1, 1, 1, 1}
	for _, p := range rows {
		v := []float64{p.CPU, float64(p.Memory), p.IO, p.Network, p.GPU}
		for i, z := range v {
			maxima[i] = max(maxima[i], z)
		}
	}
	for _, l := range lines[start:] {
		if y+42 > r.Bottom() {
			break
		}
		if l.header != "" {
			act := "task:background"
			closed := s.TaskBackgroundCollapsed
			if l.header == "Apps" {
				act = "task:apps"
				closed = s.TaskAppsCollapsed
			}
			c.icon(map[bool]string{true: "chevron-right", false: "chevron-down"}[closed], x+10, y+15, 15, c.p.Ink)
			c.opticalText(l.header, x+32, y+23, 14, 620, c.p.Ink)
			c.opticalText(fmt.Sprint(l.count), x+39+c.measure(l.header, 14, 620), y+23, 12, 400, c.p.Sub)
			c.hit(model.Rect{X: x, Y: y, W: nameW, H: 43}, act, l.header)
			y += 42
			continue
		}
		p := l.proc
		if l.detail {
			c.rr(x+6, y+2, w-12, 69, 14, c.p.Soft)
			c.opticalText(fmt.Sprintf("PID %d", p.PID), x+23, y+25, 13, 500, c.p.Ink)
			c.opticalText(fmt.Sprintf("%d threads", p.Threads), x+145, y+25, 13, 500, c.p.Ink)
			c.opticalText("Process identity verified on refresh", x+23, y+49, 12, 400, c.p.Sub)
			if p.App && p.Created > 0 && !strings.EqualFold(p.Name, "explorer.exe") {
				c.button(model.Rect{X: x + w - 150, Y: y + 16, W: 135, H: 36}, "task:end", "End task", "x", c.p.Chrome)
			}
			y += 77
			continue
		}
		q := model.Rect{X: x + 4, Y: y, W: w - 8, H: 46}
		act := "task:select:" + model.TaskProcessToken(p)
		if s.TaskSelected == p.PID && s.TaskSelectedCreated == p.Created {
			c.rr(q.X, q.Y+2, q.W, q.H-4, 14, blendColor(c.p.Paper, colors[0], .14))
		} else if c.s.Hover == act {
			c.rr(q.X, q.Y+2, q.W, q.H-4, 14, c.p.Soft)
		}
		ico := taskProcessIcon(p.Name, p.App)
		logoColor := []string{"#c8b6f6", "#8ed5be", "#f3cb80", "#96c5ec", "#f5aa96"}[int(p.PID)%5]
		if !p.App {
			logoColor = blendColor(c.p.Sub, c.p.Paper, .1)
		}
		indent := 0.
		var treeHit model.Rect
		if l.tree != nil {
			maxDepth := min(4., max(0., (nameW-120)/17))
			depth := min(float64(l.tree.Depth), maxDepth)
			indent = 21 + 17*depth
			if l.tree.Children > 0 {
				treeHit = model.Rect{X: x + 4 + 17*depth, Y: y + 3, W: 26, H: 40}
				c.icon(map[bool]string{true: "chevron-right", false: "chevron-down"}[l.tree.Collapsed], treeHit.X+6, y+16, 14, c.p.Sub)
			}
		}
		c.rr(x+13+indent, y+9, 27, 27, 9, logoColor)
		c.icon(ico, x+18+indent, y+14, 17, "#24242b")
		c.opticalText(c.ellipsis(p.PresentationName(), max(16., nameW-62-indent), 14, 400), x+49+indent, y+23, 14, 400, c.p.Ink)
		vals := []float64{p.CPU, float64(p.Memory), p.IO, p.Network, p.GPU}
		known := []bool{p.CPUKnown, p.MemoryKnown, p.IOKnown, p.NetworkKnown, p.GPUKnown}
		for i, v := range vals {
			m := model.Rect{X: x + nameW + float64(i)*(mw+gap), Y: y + 3, W: mw, H: 39}
			if known[i] && v > 0 {
				c.rr(m.X, m.Y, m.W, m.H, 11, blendColor(c.p.Paper, colors[i], min(.29, .29*v/maxima[i])))
			}
			val := taskString(v, known[i], i)
			if (i == 0 || i == 4) && known[i] {
				val = fmt.Sprintf("%.1f%%", v)
			}
			if i == 1 && known[i] {
				val = taskComma(fmt.Sprintf("%.0f", v/(1<<20))) + " MB"
			}
			c.rightText(c.ellipsis(val, m.W-15, 13, 400), m.Right()-12, c.opticalBaseline(m.Y+19.5, 13, 400), 13, 400, c.p.Ink)
		}
		c.hit(q, act, p.PresentationName())
		if treeHit.W > 0 {
			c.hit(treeHit, "task:tree-node:"+l.tree.Key, map[bool]string{true: "Expand ", false: "Collapse "}[l.tree.Collapsed]+p.Name)
		}
		y += 46
	}
}
func (c *canvas) taskPerformance(r model.Rect, colors []string) {
	s := c.s
	x, y, w := r.X+24, r.Y+24, r.W-48
	selected := 0
	for i, n := range taskNames {
		if s.TaskMetric == n {
			selected = i
		}
	}
	sample := s.Tasks.Sample()
	if s.TaskCompare {
		c.trackedText("System activity", x, c.opticalBaseline(y+13, 18, 630), 18, 630, -.5, c.p.Ink)
		c.rightText("Latest measured samples", x+w, c.opticalBaseline(y+13, 12, 400), 12, 400, c.p.Sub)
		y += 42
		rh := min(105., (r.H-96)/5)
		for i, n := range taskNames {
			q := model.Rect{X: x, Y: y + float64(i)*rh, W: w, H: rh - 8}
			c.rr(q.X, q.Y, q.W, q.H, 17, c.p.Soft)
			v, k := taskValue(sample, i)
			c.opticalText(n, q.X+16, q.Y+19, 14, 550, c.p.Sub)
			c.opticalText(taskString(v, k, i), q.X+16, q.Y+44, 22, 600, c.p.Ink)
			graph := model.Rect{X: q.X + min(190., q.W*.28), Y: q.Y + 12, W: q.W - min(400., q.W*.50), H: q.H - 24}
			c.taskPlot(graph, i, colors[i], false)
			if !k {
				c.opticalCentered("Unavailable", graph.X+graph.W/2, graph.Y+graph.H/2, 12, 400, c.p.Sub)
			}
			c.hit(q, "task:metric:"+n, n)
		}
		return
	}
	dw := min(390., w*.36)
	dial := model.Rect{X: x, Y: y, W: dw, H: r.H - 48}
	c.rr(dial.X, dial.Y, dial.W, dial.H, 24, c.p.Soft)
	cx, cy := dial.X+dial.W/2, dial.Y+min(dial.H*.43, dial.W*.58)
	rad := min(dial.W*.38, dial.H*.33)
	v, k := taskValue(sample, selected)
	fraction := 0.
	if k && selected != 2 && selected != 3 {
		fraction = min(100., max(0., v))
	}
	for j := 0; j < 100; j++ {
		a := float64(j)*math.Pi/50 - math.Pi/2
		fill := float64(j) < fraction
		h := 9.
		col := blendColor(c.p.Soft, c.p.Sub, .28)
		if j%5 == 0 {
			h = 14
		}
		if fill {
			h = 21 + 7*math.Sin(float64(j)*.48)
			col = colors[selected]
		}
		c.dc.SetHexColor(col)
		c.dc.SetLineWidth(3.5)
		c.dc.SetLineCapRound()
		c.dc.DrawLine(cx+(rad-h)*math.Cos(a), cy+(rad-h)*math.Sin(a), cx+rad*math.Cos(a), cy+rad*math.Sin(a))
		c.dc.Stroke()
	}
	c.opticalCentered(taskNames[selected], cx, cy-46, 16, 550, c.p.Sub)
	value := taskString(v, k, selected)
	fs := 48.
	if c.measure(value, fs, 550) > 2*rad-48 {
		fs = 30
	}
	c.trackedText(value, cx-c.measure(value, fs, 550)/2, c.opticalBaseline(cy, fs, 550), fs, 550, -1.2, c.p.Ink)
	label := "Utilization"
	if selected == 2 || selected == 3 {
		label = "Measured throughput"
	}
	if !k {
		label = "Unavailable"
	}
	c.opticalCentered(label, cx, cy+43, 13, 400, c.p.Sub)
	c.opticalCentered("Windows counters", cx, min(dial.Bottom()-35, cy+rad+45), 18, 630, c.p.Ink)
	xx := dial.Right() + 24
	ww := r.Right() - 24 - xx
	sw := (ww - 16) / 5
	for i, n := range taskNames {
		q := model.Rect{X: xx + float64(i)*(sw+4), Y: y, W: sw, H: 39}
		fill := c.p.Soft
		if selected == i {
			fill = blendColor(c.p.Paper, colors[i], .18)
		}
		c.rr(q.X, q.Y, q.W, q.H, 20, fill)
		c.opticalCentered(c.ellipsis(n, q.W-8, 13, 500), q.X+q.W/2, q.Y+19.5, 13, 500, c.p.Ink)
		c.hit(q, "task:metric:"+n, n)
	}
	c.trackedText(taskNames[selected]+" activity", xx, c.opticalBaseline(y+80, 18, 630), 18, 630, -.45, c.p.Ink)
	graph := model.Rect{X: xx, Y: y + 115, W: ww, H: min(370., max(100., r.H*.53))}
	c.taskPlot(graph, selected, colors[selected], true)
	if !k {
		c.opticalCentered("Counter unavailable", graph.X+graph.W/2, graph.Y+graph.H/2, 16, 620, c.p.Sub)
	} else if len(s.TaskHistory) < 2 {
		c.opticalCentered("Collecting measured samples", graph.X+graph.W/2, graph.Y+graph.H/2, 14, 400, c.p.Sub)
	}
	c.opticalText("Last 60 samples", xx, graph.Bottom()+20, 12, 400, c.p.Sub)
	if selected == 2 && s.Tasks.DiskBusyKnown {
		c.opticalText(fmt.Sprintf("Physical disk active %.0f%%", s.Tasks.DiskBusy), xx, graph.Bottom()+38, 12, 400, c.p.Sub)
	}
	c.rightText("Now", graph.Right(), c.opticalBaseline(graph.Bottom()+20, 12, 400), 12, 400, c.p.Sub)
	c.opticalText(fmt.Sprintf("%d processes", len(s.Tasks.Processes)), xx, graph.Bottom()+60, 18, 620, c.p.Ink)
	if s.Tasks.MemoryTotal > 0 {
		c.opticalText("Available memory  "+bytesLabel(s.Tasks.MemoryAvailable), xx+min(200., ww*.45), graph.Bottom()+60, 14, 400, c.p.Sub)
	}
}
func (c *canvas) taskStartup(r model.Rect) {
	x, y, w := r.X+24, r.Y+24, r.W-48
	c.trackedText("Launch at sign-in", x, c.opticalBaseline(y+19, 18, 630), 18, 630, -.5, c.p.Ink)
	c.bloomAction(model.Rect{X: r.Right() - 154, Y: y + 1, W: 130, H: 36}, "task:boot-history", "Boot history", "", c.p.Soft, c.p.Ink)
	y += 65
	entries := c.s.Tasks.Startup
	filter := strings.ToLower(c.s.TaskQuery)
	var rows []model.StartupEntry
	for _, v := range entries {
		if strings.Contains(strings.ToLower(v.Name+" "+v.Command+" "+v.Source), filter) {
			rows = append(rows, v)
		}
	}
	nameW, commandW := w*.31, w*.48
	for _, v := range []struct {
		label string
		x     float64
	}{{"Name", x + 8}, {"Command", x + nameW}, {"Source", x + nameW + commandW}} {
		c.opticalText(v.label, v.x, y+12, 12, 500, c.p.Sub)
	}
	y += 29
	footer := r.Bottom() - 63
	if len(rows) == 0 {
		c.systemWait(model.Rect{X: x, Y: y, W: w, H: max(1, footer-y)}, "No matching startup entries", "Try a different search.", 0, "", "", "")
	}
	vis := max(0, int((footer-y)/43))
	limit := max(0, len(rows)-vis)
	start := min(c.s.TaskScroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: y, W: w, H: max(1, footer-y)}, Path: "@tasks", Limit: limit})
	for _, v := range rows[start:min(len(rows), start+vis)] {
		cy := y + 20
		c.opticalText(c.ellipsis(v.Name, nameW-18, 13, 550), x+8, cy, 13, 550, c.p.Ink)
		c.opticalText(c.ellipsis(v.Command, commandW-12, 12, 400), x+nameW, cy, 12, 400, c.p.Sub)
		c.opticalText(c.ellipsis(v.Source, w-nameW-commandW-8, 12, 500), x+nameW+commandW, cy, 12, 500, c.p.Sub)
		y += 43
	}

	c.bloomAction(model.Rect{X: x, Y: r.Bottom() - 53, W: min(260., w), H: 40}, "task:startup-settings", "Open Windows startup settings", "settings", c.p.Active, c.p.Paper)
}
func (c *canvas) taskDetail(r model.Rect, colors []string) {
	s := c.s
	c.rr(r.X, r.Y, r.W, r.H, 25, c.p.Paper)
	c.hit(r, "noop", "Process details")
	x, y, w := r.X+18, r.Y+18, r.W-36
	c.button(model.Rect{X: r.Right() - 54, Y: y, W: 37, H: 37}, "task:close-detail", "", "x", "")
	var p model.Process
	found := false
	for _, v := range s.Tasks.Processes {
		if v.PID == s.TaskSelected && v.Created == s.TaskSelectedCreated {
			p = v
			found = true
			break
		}
	}
	if !found {
		c.opticalText("Process exited", x, y+70, 18, 630, c.p.Ink)
		return
	}
	if r.H < 550 || r.W >= 520 || s.TaskMetric == "Memory" {
		c.compactTaskDetail(r, p, colors)
		return
	}
	c.rr(x, y, 45, 45, 15, colors[0])
	c.icon("monitor", x+11, y+11, 23, "#25242a")
	c.trackedText(c.ellipsis(p.PresentationName(), w-20, 19, 630), x, c.opticalBaseline(y+74, 19, 630), 19, 630, -.5, c.p.Ink)
	y += 104
	c.opticalText(fmt.Sprintf("PID %d", p.PID), x, y, 13, 400, c.p.Sub)
	c.rightText(fmt.Sprintf("%d threads", p.Threads), x+w, c.opticalBaseline(y, 13, 400), 13, 400, c.p.Sub)
	y += 26
	metric := 0
	for i, n := range taskNames {
		if s.TaskMetric == n {
			metric = i
		}
	}
	burst := model.Rect{X: x, Y: y, W: w, H: 112}
	c.rr(burst.X, burst.Y, burst.W, burst.H, 18, c.p.Soft)
	c.opticalText(taskNames[metric], x+12, y+20, 13, 500, c.p.Sub)
	var latest model.TaskSample
	if len(s.TaskProcessHistory) > 0 {
		latest = s.TaskProcessHistory[len(s.TaskProcessHistory)-1]
	} else {
		latest = model.TaskSample{CPU: p.CPU, CPUKnown: p.CPUKnown, IO: p.IO, IOKnown: p.IOKnown}
		if s.Tasks.MemoryTotal > 0 {
			latest.Memory = 100 * float64(p.Memory) / float64(s.Tasks.MemoryTotal)
			latest.MemoryKnown = p.MemoryKnown
		}
	}
	val, latestKnown := taskValue(latest, metric)
	c.opticalText(taskString(val, latestKnown, metric), x+12, y+49, 24, 620, colors[metric])
	c.taskPlotHistory(model.Rect{X: x + 8, Y: y + 65, W: w - 16, H: 39}, metric, colors[metric], false, s.TaskProcessHistory)
	y += 125
	vals := []float64{p.CPU, float64(p.Memory), p.IO, p.Network, p.GPU}
	known := []bool{p.CPUKnown, p.MemoryKnown, p.IOKnown, p.NetworkKnown, p.GPUKnown}
	for i, n := range taskNames {
		v := vals[i]
		label := taskString(v, known[i], i)
		if i == 1 && known[i] {
			label = bytesLabel(p.Memory)
		}
		c.opticalText(n, x, y+11, 13, 550, c.p.Ink)
		c.rightText(label, x+w, c.opticalBaseline(y+11, 12, 400), 12, 400, c.p.Sub)
		perc := 0.
		if i == 0 || i == 4 {
			perc = min(1., v/100)
		} else if i == 1 && s.Tasks.MemoryTotal > 0 {
			perc = min(1., v/float64(s.Tasks.MemoryTotal))
		} else {
			perc = min(1., v/1e6)
		}
		for j := 0; j < 18; j++ {
			col := c.p.Soft
			if known[i] && float64(j) < 18*perc {
				col = colors[i]
			}
			c.rr(x+float64(j)*(w/18), y+23, w/18-2, 7, 2, col)
		}
		c.hit(model.Rect{X: x, Y: y, W: w, H: 38}, "task:metric:"+n, n)
		y += 39
	}
	if p.App && p.Created > 0 && !strings.EqualFold(p.Name, "explorer.exe") {
		c.bloomAction(model.Rect{X: x, Y: y + 22, W: w, H: 40}, "task:end", "End task", "x", c.p.Soft, map[bool]string{true: "#e49b92", false: "#a3342f"}[s.Dark])
	}
	if s.Status != "" {
		c.opticalText(c.ellipsis(s.Status, w, 12, 400), x, r.Bottom()-26, 12, 400, c.p.Sub)
	}
}

func taskProcessIcon(name string, app bool) string {
	n := strings.ToLower(name)
	switch {
	case strings.Contains(n, "jelajah") || strings.Contains(n, "chrome") || strings.Contains(n, "firefox") || strings.Contains(n, "edge"):
		return "globe"
	case strings.Contains(n, "code"):
		return "code"
	case strings.Contains(n, "nada") || strings.Contains(n, "music"):
		return "music"
	case strings.Contains(n, "files") || strings.Contains(n, "explorer"):
		return "folder-open"
	case strings.Contains(n, "terminal") || strings.Contains(n, "cmd"):
		return "terminal"
	case strings.Contains(n, "baca"):
		return "book-open"
	case strings.Contains(n, "audio"):
		return "audio-lines"
	default:
		if app {
			return "monitor"
		}
		return "activity"
	}
}

func taskComma(v string) string {
	for i := len(v) - 3; i > 0; i -= 3 {
		v = v[:i] + "," + v[i:]
	}
	return v
}
