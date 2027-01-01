package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/image/font"
	"math"
	"strings"
)

// The Astra calculator is a compact expression sheet plus optional history.
// Colors and dimensions are taken from Bloom-Calculator-01.html.
type calcColors struct{ frame, paper, ink, sub, soft, key, fn, op, accent, on, display, displayInk string }

func calculatorColors(dark bool) calcColors {
	if dark {
		return calcColors{"#28282c", "#202024", "#f4f3f7", "#b5b4bf", "#303035", "#323237", "#3c3a45", "#454052", "#d9c5ff", "#342154", "#d4c3f6", "#272039"}
	}
	return calcColors{"#eeedf2", "#f9f8fb", "#25242b", "#64636e", "#e5e3eb", "#e7e5ed", "#dfdbe9", "#ddd4ef", "#5e419e", "#ffffff", "#e1d5f8", "#30234a"}
}
func (c *canvas) calculator() {
	p := calculatorColors(c.s.Dark)
	p.accent = utilityTint(p.accent, c.s.EffectiveAccent())
	p.on = utilityOn(p.on, c.s, p.accent)
	if c.s.EffectiveAccent() != utilityLavenderAccent && c.s.EffectiveAccent() != "" {
		p.display = utilityTint(p.display, c.s.EffectiveAccent())
		p.displayInk = utilityAccentContrast(p.display)
		p.op = blendColor(p.key, p.accent, .22)
		p.fn = blendColor(p.key, p.accent, .10)
	}
	old := c.p
	defer func() { c.p = old }()
	c.p = Palette{Chrome: p.frame, Paper: p.paper, Ink: p.ink, Sub: p.sub, Soft: p.soft, Active: p.accent, Primary: p.accent, Pop: p.accent}
	r := c.windowRect()
	c.appFrame(r, 27, p.frame)
	c.hit(r, "noop", "Calculator")
	c.previewTitleHit(r)
	headerH := 60.
	if r.W <= 760 {
		headerH = 54
	}
	cy := r.Y + headerH/2
	nx := r.X + 14
	if !c.s.IndependentWindow() {
		c.trackedText("Calculator", r.X+18, c.opticalBaseline(cy, 16, 620), 16, 620, -.45, p.ink)
		nx = r.X + max(110., c.measure("Calculator", 16, 620)+32)
	}
	right := r.Right() - 18
	if !c.s.IndependentWindow() {
		c.button(model.Rect{X: right - 34, Y: cy - 17, W: 34, H: 34}, "close", "", "x", "")
		right -= 40
	}
	reserved := 92.
	if c.s.CalcConverter || c.s.CalcProgrammer {
		reserved = 42
	}
	available := max(70., right-reserved-nx-7)
	modes := []struct {
		label, act string
		active     bool
	}{
		{"Standard", "calc:mode:standard", !c.s.CalcScientific && !c.s.CalcConverter && !c.s.CalcProgrammer},
		{"Scientific", "calc:mode:scientific", c.s.CalcScientific && !c.s.CalcConverter && !c.s.CalcProgrammer},
		{"Convert", "calc:mode:converter", c.s.CalcConverter},
		{"Programmer", "calc:mode:programmer", c.s.CalcProgrammer},
	}
	if available < 310 {
		modes[0].label = "Std"
		modes[1].label = "Sci"
		modes[3].label = "Prog"
	}
	basePad := 28.
	if r.W <= 760 {
		basePad = 20
	}
	var totalWidth float64
	for _, k := range modes {
		totalWidth += c.measure(k.label, 13, 400) + basePad + 3
	}
	factor := min(1., available/totalWidth)
	for i, k := range modes {
		kw := (c.measure(k.label, 13, 400) + basePad) * factor
		b := model.Rect{X: nx, Y: cy - 17, W: kw, H: 34}
		finish := c.beginPress(b, k.act)
		fill, ink := p.soft, p.ink
		if k.active {
			fill, ink = p.accent, p.on
			c.rr(b.X, b.Y, b.W, b.H, 22, fill)
		} else if i == 0 {
			c.roundCorners(b, 20, 7, 7, 20, fill)
		} else if i == len(modes)-1 {
			c.roundCorners(b, 7, 20, 20, 7, fill)
		} else {
			c.rr(b.X, b.Y, b.W, b.H, 7, fill)
		}
		c.opticalCentered(c.ellipsis(k.label, max(5., b.W-6), 13, 400), b.X+b.W/2, cy, 13, 400, ink)
		finish()
		c.hit(b, k.act, k.label)
		nx += kw + 3
	}
	c.button(model.Rect{X: right - 42, Y: cy - 17, W: 42, H: 34}, "calc:theme", "", map[bool]string{true: "sun", false: "moon"}[c.s.Dark], "")
	if !c.s.CalcConverter && !c.s.CalcProgrammer {
		histFill := ""
		if !c.s.CalcHideHistory {
			histFill = p.soft
		}
		c.button(model.Rect{X: right - 92, Y: cy - 17, W: 42, H: 34}, "calc:history", "", "clock", histFill)
	}
	margin := 10.
	if r.W <= 760 {
		margin = 6
	}
	main := model.Rect{X: r.X + margin, Y: r.Y + headerH, W: r.W - 2*margin, H: max(1, r.H-headerH-margin)}
	if c.s.CalcConverter {
		c.calcConverter(main, p)
		return
	}
	if c.s.CalcProgrammer {
		c.calcProgrammer(main, p)
		return
	}
	showAside := !c.s.CalcHideHistory
	if showAside && r.W <= 760 {
		c.calcHistory(main, p)
		return
	}
	asideW := 300.
	section := main
	if showAside && r.W > 760 {
		section.W -= asideW + 9
	}
	c.rr(section.X, section.Y, section.W, section.H, 21, p.paper)
	pad := 13.
	dispPad := 36.
	minDisplay := 148.
	if r.W <= 760 {
		pad = 9
		dispPad = 28
		minDisplay = 124
	}
	x, y, w := section.X+pad, section.Y+pad, section.W-2*pad
	h := section.H - 2*pad
	scienceH := 0.
	gaps := 16.
	if c.s.CalcScientific {
		scienceH = 74
		gaps += 8
	}
	free := max(1., h-32-scienceH-gaps)
	dh := max(minDisplay, dispPad+(free-dispPad)*1.05/3.25)
	if free-dh < 145 {
		dh = max(75, free-145)
	}
	keypadH := max(1., free-dh)
	display := model.Rect{X: x, Y: y, W: w, H: dh}
	c.rr(x, y, w, dh, 22, p.display)
	copyY := 19.
	if dh < 125 {
		copyY = 8
	}
	copyRect := model.Rect{X: display.Right() - 22 - 34, Y: y + copyY, W: 34, H: 28}
	finishCopy := c.beginPress(copyRect, "calc:copy")
	c.rr(copyRect.X, copyRect.Y, copyRect.W, copyRect.H, 15, blendColor(p.display, p.displayInk, .05))
	c.icon("copy", copyRect.X+9, copyRect.Y+6, 16, p.displayInk)
	finishCopy()
	c.hit(copyRect, "calc:copy", "Copy result")
	if c.s.CalcScientific {
		angle := "Degrees"
		if c.s.CalcRadians {
			angle = "Radians"
		}
		c.opticalText(angle, x+22, y+33, 12, 400, p.displayInk)
	}
	if c.s.CalcHasMemory {
		off := 0.
		if c.s.CalcScientific {
			off = 75
		}
		c.opticalText("M", x+22+off, y+33, 12, 620, p.displayInk)
	}
	result := "0"
	expr := strings.TrimSpace(c.s.CalcInput)
	if v, err := c.s.CalcValue(); err == nil {
		result = model.FormatCalculation(v)
	} else if expr != "" {
		result = c.ellipsis(expr, w-44, 40, 530)
		expr = ""
	}
	if c.s.CalcEvaluated {
		expr += " ="
	}
	if c.s.CalcError != "" {
		result = "Error"
		expr = c.s.CalcError
	}
	fs := min(75., max(40., .064*(r.W+34)))
	if len([]rune(result)) > 11 {
		fs = min(fs, 50.)
	}
	if len([]rune(result)) > 17 {
		fs = min(fs, 35.)
	}
	// Use actual glyph bounds so the expression and result have a consistent
	// optical gap across Onest sizes, DPI and the word "Error".
	fs = min(fs, max(26, dh-70))
	track := -.035 * fs
	result = c.ellipsis(result, w-44, fs, 530)
	tw := c.measure(result, fs, 530) + float64(max(0, len([]rune(result))-1))*track
	rb, _ := font.BoundString(c.physicalFace(fs, 530), result)
	bottomPad := min(18., dh*.13)
	baseline := display.Bottom() - bottomPad - float64(rb.Max.Y)/64/c.scale
	resultTop := baseline + float64(rb.Min.Y)/64/c.scale
	c.trackedText(result, display.Right()-22-tw, baseline, fs, 530, track, p.displayInk)
	if expr != "" {
		es := 18.
		if dh < 110 {
			es = 15
		}
		eb, _ := font.BoundString(c.physicalFace(es, 400), expr)
		exprBaseline := resultTop - 10 - float64(eb.Max.Y)/64/c.scale
		exprRight := display.Right() - 22
		if exprBaseline+float64(eb.Min.Y)/64/c.scale < copyRect.Bottom()+4 {
			exprRight = copyRect.X - 9
		}
		c.rightText(c.ellipsis(expr, max(1, exprRight-display.X-22), es, 400), exprRight, exprBaseline, es, 400, blendColor(p.displayInk, p.display, .30))
	}

	c.hit(model.Rect{X: x, Y: y + 48, W: w, H: max(1, dh-48)}, "focus:calc", "Calculator display")
	y += dh + 8
	mem := []struct{ label, key string }{{"MC", "mc"}, {"MR", "mr"}, {"M+", "m+"}, {"M−", "m-"}, {"MS", "ms"}}
	mw := (w - 12) / 5
	for i, a := range mem {
		q := model.Rect{X: x + float64(i)*(mw+3), Y: y, W: mw, H: 32}
		finish := c.beginPress(q, "calc:"+a.key)
		ink := p.sub
		enabled := c.s.CalcHasMemory || i >= 2
		if !enabled {
			ink = blendColor(p.paper, p.sub, .35)
		}
		if enabled && c.s.Hover == "calc:"+a.key {
			c.rr(q.X, q.Y, q.W, q.H, 7, p.soft)
		}
		c.opticalCentered(a.label, q.X+q.W/2, q.Y+16, 12, 400, ink)
		finish()
		if enabled {
			c.hit(q, "calc:"+a.key, a.label)
		}
	}
	y += 40
	if c.s.CalcScientific {
		angle := "DEG"
		if c.s.CalcRadians {
			angle = "RAD"
		}
		keys := []struct{ label, key string }{{angle, "angle"}, {"sin", "sin"}, {"cos", "cos"}, {"tan", "tan"}, {"π", "pi"}, {"log", "log"}, {"ln", "ln"}, {"eˣ", "exp"}, {"x²", "square"}, {"xʸ", "^"}}
		sw := (w - 16) / 5
		for i, a := range keys {
			q := model.Rect{X: x + float64(i%5)*(sw+4), Y: y + float64(i/5)*39, W: sw, H: 35}
			finish := c.beginPress(q, "calc:"+a.key)
			c.rr(q.X, q.Y, q.W, q.H, 9, p.soft)
			cx, cy := q.X+q.W/2, q.Y+17.5
			switch a.key {
			case "pi":
				c.dc.SetHexColor(p.ink)
				c.dc.SetLineWidth(1.2)
				c.dc.DrawLine(cx-4, cy-3, cx+4, cy-3)
				c.dc.Stroke()
				c.dc.DrawLine(cx-2, cy-3, cx-3, cy+4)
				c.dc.Stroke()
				c.dc.DrawLine(cx+2, cy-3, cx+2, cy+4)
				c.dc.Stroke()
			case "exp", "^":
				base, sup := "e", "x"
				if a.key == "^" {
					base, sup = "x", "y"
				}
				c.opticalText(base, cx-6, cy, 14, 400, p.ink)
				c.opticalText(sup, cx+1, cy-4, 9, 400, p.ink)
			default:
				c.opticalCentered(a.label, cx, cy, 14, 400, p.ink)
			}
			finish()
			c.hit(q, "calc:"+a.key, a.label)
		}
		y += 82
	}
	keys := []struct{ label, key string }{{"AC", "ac"}, {"%", "percent"}, {"", "back"}, {"÷", "/"}, {"7", "7"}, {"8", "8"}, {"9", "9"}, {"×", "*"}, {"4", "4"}, {"5", "5"}, {"6", "6"}, {"−", "-"}, {"1", "1"}, {"2", "2"}, {"3", "3"}, {"+", "+"}, {"±", "±"}, {"0", "0"}, {".", "."}, {"=", "="}}
	kw := (w - 15) / 4
	kh := max(18., (keypadH-20)/5)
	for i, a := range keys {
		q := model.Rect{X: x + float64(i%4)*(kw+5), Y: y + float64(i/4)*(kh+5), W: kw, H: kh}
		finish := c.beginPress(q, "calc:"+a.key)
		fill, ink, radius, size := p.key, p.ink, 16., 28.
		if i < 3 {
			fill, size = p.fn, 20
		}
		if i%4 == 3 {
			fill, radius, size = p.op, 8, 29
		}
		if a.key == "=" {
			fill, ink, size = p.accent, p.on, 35
		}
		fill = blendColor(fill, ink, .1*c.hoverLevel("calc:"+a.key))
		if a.key == "=" {
			c.roundCorners(q, 9, 9, 26, 26, fill)
		} else if i == 3 {
			c.roundCorners(q, 24, 24, 8, 8, fill)
		} else {
			c.rr(q.X, q.Y, q.W, q.H, radius, fill)
		}
		if a.key == "back" {
			c.icon("delete", q.X+q.W/2-11.5, q.Y+q.H/2-11.5, 23, ink)
		} else {
			c.opticalCentered(a.label, q.X+q.W/2, q.Y+q.H/2, size, 490, ink)
		}
		finish()
		c.hit(q, "calc:"+a.key, a.label)
	}
	if showAside {
		h := model.Rect{X: main.Right() - asideW, Y: main.Y, W: asideW, H: main.H}
		if r.W <= 760 {
			h.W = min(340., main.W-8)
			h.X = main.Right() - h.W
		}
		c.calcHistory(h, p)
	}
}
func (c *canvas) calcHistory(r model.Rect, p calcColors) {
	c.rr(r.X, r.Y, r.W, r.H, 21, p.paper)
	c.hit(r, "noop", "History pane")
	x, y := r.X+16, r.Y+17
	w := r.W - 32
	c.opticalText("History", x, y+19, 18, 610, p.ink)
	c.button(model.Rect{X: x + w - 88, Y: y + 2, W: 42, H: 34}, "calc:clearhistory", "", "trash-2", "")
	c.button(model.Rect{X: x + w - 42, Y: y + 2, W: 42, H: 34}, "calc:history", "", "x", "")
	body := model.Rect{X: x, Y: y + 50, W: w, H: max(1, r.H-114)}
	rows := c.s.CalcHistory
	if len(rows) == 0 {
		cx, cy := body.X+body.W/2, body.Y+body.H/2-18
		receipt := func(xx, yy, angle, height float64, label, fill string) {
			c.dc.Push()
			c.dc.Translate(xx, yy)
			c.dc.Rotate(angle)
			c.dc.SetHexColor(fill)
			half := height / 2
			c.dc.MoveTo(-42, -half+7)
			c.dc.QuadraticTo(-42, -half, -35, -half)
			c.dc.LineTo(35, -half)
			c.dc.QuadraticTo(42, -half, 42, -half+7)
			c.dc.LineTo(42, half-7)
			for i := 0; i < 6; i++ {
				px := 42 - float64(i)*14
				c.dc.LineTo(px-7, half)
				c.dc.LineTo(px-14, half-7)
			}
			c.dc.LineTo(-42, -half+7)
			c.dc.ClosePath()
			c.dc.Fill()
			c.dc.SetHexColor(p.displayInk)
			c.dc.SetFontFace(c.face(18, 600))
			c.dc.DrawString(label, -30, -half+26)
			c.dc.Pop()
		}
		receipt(cx-37, cy, -8*math.Pi/180, 72, "12 × 8", p.display)
		receipt(cx+37, cy+3, 10*math.Pi/180, 64, "= 96", "#9bdac4")
		c.opticalCentered("Your calculations will appear here.", cx, cy+65, 13, 400, p.sub)
	} else {
		scroll := min(c.s.CalcHistoryScroll, max(0, len(rows)-1))
		maxRows := max(1, int(body.H/76))
		limit := max(0, len(rows)-maxRows)
		scroll = min(scroll, limit)
		c.scrolls = append(c.scrolls, ScrollRegion{body, "@calc-history", limit})
		for i := scroll; i < min(len(rows), scroll+maxRows); i++ {
			v := rows[i]
			q := model.Rect{X: body.X, Y: body.Y + float64(i-scroll)*76, W: body.W, H: 70}
			if c.s.Hover == fmt.Sprintf("calc:reuse:%d", i) {
				c.rr(q.X, q.Y, q.W, q.H, 13, p.soft)
			}
			c.icon("corner-up-left", q.X+9, q.Y+27, 16, p.sub)
			c.rightText(c.ellipsis(v.Expression, q.W-42, 13, 400), q.Right()-13, q.Y+23, 13, 400, p.sub)
			fs := 26.
			if len(v.Result) > 12 {
				fs = 20
			}
			if len(v.Result) > 16 {
				fs = 16
			}
			c.rightText(c.ellipsis(v.Result, q.W-42, fs, 620), q.Right()-13, q.Y+54, fs, 620, p.ink)
			c.line(q.X, q.Bottom(), q.Right(), q.Bottom(), p.soft)
			c.hit(q, fmt.Sprintf("calc:reuse:%d", i), v.Expression)
		}
	}
	c.rr(r.Right()-122, r.Bottom()-35, 40, 19, 5, p.soft)
	c.opticalCentered("Enter", r.Right()-102, r.Bottom()-25.5, 11, 400, p.sub)
	c.opticalText("Calculate", r.Right()-75, r.Bottom()-25.5, 12, 400, p.sub)
}
