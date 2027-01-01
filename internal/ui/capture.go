package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	xdraw "golang.org/x/image/draw"
	"image"
	"image/color"
	"image/draw"
)

func (c *canvas) capture() {
	r := c.windowRect()
	v := &c.s.Capture
	if v.Recording.Active {
		c.recordHUD(r)
		return
	}
	if v.Toast && v.Confirmed && v.Image != nil {
		c.captureToast(r)
		return
	}
	if v.Overlay && v.Image != nil {
		c.captureOverlay(r)
		return
	}
	c.appFrame(r, 24, c.p.Chrome)
	if !c.s.IndependentWindow() {
		c.opticalText("Capture", r.X+20, r.Y+26, 18, 650, c.p.Ink)
	}
	modeLabel, actionLabel := "Video", "Capture"
	modeFill := c.p.Paper
	if v.Recording.Mode {
		modeLabel = "Video"
		actionLabel = "Select area"
		modeFill = c.p.Active
	}
	c.bloomAction(model.Rect{X: r.Right() - 235, Y: r.Y + 8, W: 90, H: 36}, "capture:record-mode", modeLabel, "video", modeFill, c.p.Ink)
	actionFill, actionInk := c.p.Active, c.p.Ink
	if c.s.Dark {
		actionFill = c.p.Pop
		actionInk = "#202124"
	}
	c.bloomAction(model.Rect{X: r.Right() - 138, Y: r.Y + 8, W: 118, H: 36}, "capture:take", actionLabel, "monitor", actionFill, actionInk)
	monitorY := 55.
	if c.s.IndependentWindow() && r.W >= 480 {
		monitorY = 9
	}
	c.button(model.Rect{X: r.X + 20, Y: r.Y + monitorY, W: 36, H: 34}, "capture:prev", "", "arrow-left", c.p.Paper)
	c.button(model.Rect{X: r.X + 58, Y: r.Y + monitorY, W: 36, H: 34}, "capture:next", "", "arrow-right", c.p.Paper)
	label := "No monitor available"
	if m, ok := v.SelectedMonitor(); ok {
		label = fmt.Sprintf("%s (%d × %d)", m.Name, m.Width, m.Height)
	}
	room := r.W - 126
	if monitorY == 9 {
		room -= 245
	}
	c.opticalText(c.ellipsis(label, room, 13, 400), r.X+106, r.Y+monitorY+17, 13, 400, c.p.Sub)
	area := model.Rect{X: r.X + 11, Y: r.Y + monitorY + 44, W: r.W - 22, H: r.H - monitorY - 102}
	c.rr(area.X, area.Y, area.W, area.H, 22, c.p.Paper)
	if v.Recording.Done {
		c.recordResult(area)
	} else if v.Recording.Mode && v.Image == nil {
		c.recordSetup(area)
	} else if v.Image == nil {
		c.icon("monitor", area.X+area.W/2-28, area.Y+area.H/2-48, 56, c.p.Sub)
		text := "Capture a monitor"
		if v.Busy {
			text = "Capturing…"
		} else if v.Error != "" {
			text = v.Error
		}
		c.center(c.ellipsis(text, area.W-35, 15, 620), area.X+area.W/2, area.Y+area.H/2+26, 15, 620, c.p.Ink)
	} else {
		inner := model.Rect{X: area.X + 8, Y: area.Y + 8, W: area.W - 16, H: area.H - 16}
		fit := model.FitImage(inner, v.Image.Bounds())
		c.drawThumbnail(v.Image, fit)
		c.hit(fit, "capture:canvas", "Drag to select a region")
		if sel := v.Selection.Intersect(v.Image.Bounds()); !sel.Empty() {
			b := v.Image.Bounds()
			sx := fit.X + fit.W*float64(sel.Min.X-b.Min.X)/float64(b.Dx())
			sy := fit.Y + fit.H*float64(sel.Min.Y-b.Min.Y)/float64(b.Dy())
			sw := fit.W * float64(sel.Dx()) / float64(b.Dx())
			sh := fit.H * float64(sel.Dy()) / float64(b.Dy())
			for _, z := range []model.Rect{{X: fit.X, Y: fit.Y, W: fit.W, H: sy - fit.Y}, {X: fit.X, Y: sy + sh, W: fit.W, H: fit.Bottom() - sy - sh}, {X: fit.X, Y: sy, W: sx - fit.X, H: sh}, {X: sx + sw, Y: sy, W: fit.Right() - sx - sw, H: sh}} {
				dr := image.Rect(int(z.X*c.scale), int(z.Y*c.scale), int(z.Right()*c.scale), int(z.Bottom()*c.scale))
				draw.Draw(c.im, dr, image.NewUniform(color.NRGBA{A: 125}), image.Point{}, draw.Over)
			}
			c.stroke(sx, sy, sw, sh, 2, c.p.Active)
		}
	}
	y := r.Bottom() - 46
	if v.Image != nil && v.Confirmed {
		crop := v.Crop().Bounds()
		c.txt(fmt.Sprintf("%d × %d px, drag to crop", crop.Dx(), crop.Dy()), r.X+16, y+24, 12, 400, c.p.Sub)
		c.button(model.Rect{X: r.Right() - 342, Y: y, W: 90, H: 35}, "capture:reset", "Reset", "", "")
		c.button(model.Rect{X: r.Right() - 246, Y: y, W: 108, H: 35}, "capture:copy", "Copy", "copy", c.p.Paper)
		c.button(model.Rect{X: r.Right() - 132, Y: y, W: 116, H: 35}, "capture:save", "Save PNG", "download", c.p.Active)
	} else if v.Recording.Mode {
		c.opticalText("Recording starts only after you choose an MP4 destination.", r.X+16, y+18, 12, 400, c.p.Sub)
	} else {
		c.txt("Nothing is saved or copied until you choose an action.", r.X+16, y+24, 12, 400, c.p.Sub)
	}
}

func (c *canvas) captureOverlay(r model.Rect) {
	v := &c.s.Capture
	old := c.p
	c.p = utilityPalette(Palette{Chrome: "#27272c", Paper: "#27272c", Ink: "#f3f1f6", Sub: "#b6b4bd", Soft: "#36363d", Active: "#d8c5fa", Pop: "#d8c5fa", Primary: "#d8c5fa"}, c.s)
	defer func() { c.p = old }()
	b := v.Image.Bounds()
	fit := model.FitImage(r, b)
	c.hit(fit, "capture:canvas", "Select screenshot area")
	sel := v.Selection.Intersect(b)
	selectionVisual := model.Rect{}
	if v.Mode != "Screen" {
		q := model.Rect{}
		if !sel.Empty() {
			q = model.Rect{X: fit.X + fit.W*float64(sel.Min.X-b.Min.X)/float64(b.Dx()), Y: fit.Y + fit.H*float64(sel.Min.Y-b.Min.Y)/float64(b.Dy()), W: fit.W * float64(sel.Dx()) / float64(b.Dx()), H: fit.H * float64(sel.Dy()) / float64(b.Dy())}
		}
		selectionVisual = q
		c.drawCaptureBackdrop(r, fit, q, true)
		if q.W == 0 || q.H == 0 {
			prompt := "Drag to select a region"
			if v.Mode == "Window" {
				prompt = "Click a window to select it"
			}
			c.rr(r.X+(r.W-250)/2, r.Y+r.H/2-20, 250, 40, 22, c.p.Chrome)
			c.opticalCentered(prompt, r.X+r.W/2, r.Y+r.H/2, 13, 400, c.p.Ink)
		} else {
			c.stroke(q.X, q.Y, q.W, q.H, map[bool]float64{true: 12, false: 0}[v.Mode == "Window"], utilityTint("#e0ceff", c.s.Accent))
			label := fmt.Sprintf("%d × %d", sel.Dx(), sel.Dy())
			lw := c.measure(label, 12, 530) + 20
			ly := q.Y - 42
			badgeX := q.X
			if ly < 90 {
				ly = q.Bottom() + 9
			}
			if ly+32 > r.Bottom()-124 && ly < r.Bottom()-50 {
				ly = q.Bottom() - 42
				badgeX = q.X + 12
			}
			if ly+32 > r.Bottom()-3 {
				ly = q.Bottom() - 40
				badgeX = q.X + 12
			}
			c.rr(badgeX, ly, lw, 32, 10, c.p.Chrome)
			c.opticalCentered(label, badgeX+lw/2, ly+16, 12, 530, c.p.Ink)
			if v.Mode == "Region" {
				c.hit(q, "capture:move", "Move region")
				for _, p := range []struct {
					code string
					x, y float64
				}{{"nw", q.X, q.Y}, {"n", q.X + q.W/2, q.Y}, {"ne", q.Right(), q.Y}, {"w", q.X, q.Y + q.H/2}, {"e", q.Right(), q.Y + q.H/2}, {"sw", q.X, q.Bottom()}, {"s", q.X + q.W/2, q.Bottom()}, {"se", q.Right(), q.Bottom()}} {
					c.rr(p.x-6, p.y-6, 12, 12, 4, utilityTint("#eadcff", c.s.Accent))
					c.stroke(p.x-6, p.y-6, 12, 12, 4, utilityTint("#9c87ba", c.s.Accent))
					c.hit(model.Rect{X: p.x - 10, Y: p.y - 10, W: 20, H: 20}, "capture:handle:"+p.code, "Resize "+p.code)
				}
			}
		}
	} else {
		c.drawCaptureBackdrop(r, fit, model.Rect{}, false)
	}
	if v.Countdown > 0 {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		c.rr(cx-50, cy-50, 100, 100, 35, c.p.Active)
		c.opticalCentered(fmt.Sprint(v.Countdown), cx, cy, 52, 550, utilityOn("#302143", c.s, c.p.Active))
		return
	}
	barW := min(r.W-20, 647.)
	tb := model.Rect{X: r.X + (r.W-barW)/2, Y: r.Y + 22, W: barW, H: 59}
	c.rr(tb.X, tb.Y, tb.W, tb.H, 28, c.p.Chrome)
	x := tb.X + 8
	cy := tb.Y + 29.5
	for i, a := range []struct {
		label, icon string
		w           float64
	}{{"Region", "scan", 96}, {"Window", "panels-top-left", 104}, {"Screen", "monitor", 97}} {
		w := a.w
		if barW < 630 {
			w *= .71
		}
		q := model.Rect{X: x, Y: tb.Y + 8, W: w, H: 43}
		finish := c.beginPress(q, "capture:mode:"+a.label)
		fill, ink := c.p.Soft, c.p.Ink
		if v.Mode == a.label {
			fill, ink = c.p.Active, utilityOn("#302143", c.s, c.p.Active)
			c.rr(q.X, q.Y, q.W, q.H, 23, fill)
		} else if i == 0 {
			c.roundCorners(q, 22, 8, 8, 22, fill)
		} else if i == 2 {
			c.roundCorners(q, 8, 22, 22, 8, fill)
		} else {
			c.rr(q.X, q.Y, q.W, q.H, 8, fill)
		}
		tw := c.measure(a.label, 13, 500) + 25
		xx := q.X + (q.W-tw)/2
		c.icon(a.icon, xx, q.Y+12.5, 18, ink)
		c.opticalText(a.label, xx+25, cy, 13, 500, ink)
		finish()
		c.hit(q, "capture:mode:"+a.label, a.label)
		x += w + 3
	}
	c.line(x+5, tb.Y+15, x+5, tb.Bottom()-15, c.p.Soft)
	x += 11
	modeW := 77.
	if barW < 630 {
		modeW = 62
	}
	fill, ink := c.p.Soft, c.p.Ink
	if v.Recording.Mode {
		fill, ink = c.p.Active, utilityOn("#302143", c.s, c.p.Active)
	}
	c.bloomAction(model.Rect{X: x, Y: tb.Y + 8, W: modeW, H: 43}, "capture:record-mode", "Video", "video", fill, ink)
	x += modeW + 5
	q := model.Rect{X: x, Y: tb.Y + 8, W: 61, H: 43}
	c.bloomAction(q, "capture:timer", fmt.Sprintf("%ds", v.Delay), "timer", c.p.Chrome, c.p.Ink)
	x += 67
	capRect := model.Rect{X: x, Y: tb.Y + 8, W: max(40, tb.Right()-x-49), H: 43}
	actionLabel, actionIcon := "Capture", "camera"
	if v.Recording.Mode {
		actionLabel = "Record"
		actionIcon = "video"
	}
	if v.Mode == "Screen" || !sel.Empty() {
		c.bloomAction(capRect, "capture:confirm", actionLabel, actionIcon, c.p.Active, utilityOn("#302143", c.s, c.p.Active))
	} else {
		c.bloomAction(capRect, "noop", actionLabel, actionIcon, c.p.Soft, c.p.Sub)
	}
	c.button(model.Rect{X: tb.Right() - 45, Y: tb.Y + 8, W: 38, H: 43}, "capture:cancel", "", "x", "")
	audioY := c.recordAudioOverlay(r, tb, selectionVisual)
	if v.TimerMenu {
		timerY := tb.Bottom() + 14
		if v.Recording.Mode && audioY < tb.Bottom()+20 {
			timerY += 55
		}
		q := model.Rect{X: q.X - 40, Y: timerY, W: 144, H: 166}
		c.rr(q.X, q.Y, q.W, q.H, 18, c.p.Chrome)
		for i, n := range []int{0, 3, 5, 10} {
			label := fmt.Sprintf("%d seconds", n)
			if n == 0 {
				label = "No delay"
			}
			item := model.Rect{X: q.X + 5, Y: q.Y + 5 + float64(i)*39, W: q.W - 10, H: 35}
			finish := c.beginPress(item, fmt.Sprintf("capture:delay:%d", n))
			if v.Delay == n {
				c.rr(item.X, item.Y, item.W, item.H, 14, c.p.Soft)
			}
			c.opticalText(label, item.X+10, item.Y+17.5, 13, 400, c.p.Ink)
			finish()
			c.hit(item, fmt.Sprintf("capture:delay:%d", n), label)
		}
	}
	helper := "Drag the handles to resize"
	if v.Mode == "Window" {
		helper = "Click a window"
		if v.Recording.Mode {
			helper = "Click a window (visible area)"
		}
		if v.SelectedWindow >= 0 && v.SelectedWindow < len(v.Windows) {
			helper = c.ellipsis(v.Windows[v.SelectedWindow].Title, 160, 12, 400)
		}
	} else if v.Mode == "Screen" {
		helper = "Capture the entire monitor"
		if v.Recording.Mode {
			helper = "Record the entire monitor"
		}
	}
	if v.Error != "" {
		helper = v.Error
	}
	if v.Countdown == 0 {
		widths := 13 + c.measure(helper, 12, 400) + 12 + 1 + 10 + 38 + 5 + c.measure(actionLabel, 12, 400) + 10 + 29 + 5 + c.measure("Cancel", 12, 400) + 13
		w := min(r.W-20, widths)
		hx := r.X + (r.W-w)/2
		hy := r.Bottom() - 124
		c.rr(hx, hy, w, 38, 22, c.p.Chrome)
		xx := hx + 13
		c.opticalText(c.ellipsis(helper, max(1, w-(widths-c.measure(helper, 12, 400))), 12, 400), xx, hy+19, 12, 400, c.p.Sub)
		xx += min(c.measure(helper, 12, 400), max(1, w-(widths-c.measure(helper, 12, 400)))) + 12
		c.line(xx, hy+11, xx, hy+27, c.p.Soft)
		xx += 10
		for _, k := range []struct {
			key, label string
			w          float64
		}{{"Enter", actionLabel, 38}, {"Esc", "Cancel", 29}} {
			c.rr(xx, hy+10, k.w, 19, 5, "#3c3b43")
			c.opticalCentered(k.key, xx+k.w/2, hy+19, 11, 400, c.p.Ink)
			xx += k.w + 5
			c.opticalText(k.label, xx, hy+19, 12, 400, c.p.Sub)
			xx += c.measure(k.label, 12, 400) + 10
		}
	}

	if v.Countdown > 0 {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		c.rr(cx-50, cy-50, 100, 100, 35, c.p.Active)
		c.opticalCentered(fmt.Sprint(v.Countdown), cx, cy, 52, 550, utilityOn("#302143", c.s, c.p.Active))
	}
}

func (c *canvas) captureToast(r model.Rect) {
	v := &c.s.Capture
	old := c.p
	c.p = utilityPalette(Palette{Chrome: "#27272c", Paper: "#1b1b1f", Ink: "#f3f1f6", Sub: "#b6b4bd", Soft: "#36363d", Active: "#d8c5fa", Primary: "#d8c5fa", Pop: "#d8c5fa"}, c.s)
	defer func() { c.p = old }()
	c.rr(r.X, r.Y, r.W, r.H, 23, c.p.Chrome)
	c.hit(r, "noop", "Screenshot captured")
	c.stroke(r.X+.5, r.Y+.5, r.W-1, r.H-1, 23, "#39393f")
	thumb := model.Rect{X: r.X + 10, Y: r.Y + 10, W: min(128., r.W*.32), H: r.H - 20}
	c.rr(thumb.X, thumb.Y, thumb.W, thumb.H, 15, c.p.Paper)
	c.drawThumbnail(v.Image, model.Rect{X: thumb.X + 3, Y: thumb.Y + 3, W: thumb.W - 6, H: thumb.H - 6})
	x, y, w := thumb.Right()+12, r.Y+12, r.Right()-thumb.Right()-23
	c.trackedText("Screenshot captured", x, c.opticalBaseline(y+13, 14, 600), 14, 600, -.25, c.p.Ink)
	c.button(model.Rect{X: r.Right() - 38, Y: y, W: 26, H: 26}, "capture:toast-close", "", "x", "")
	b := v.Image.Bounds()
	info := fmt.Sprintf("%d × %d px PNG", b.Dx(), b.Dy())
	if v.Saved {
		info = "PNG saved"
	} else if c.s.Status != "" && !v.Copied {
		info = c.s.Status
	}
	c.opticalText(c.ellipsis(info, w, 12, 400), x, y+41, 12, 400, c.p.Sub)
	y = r.Bottom() - 45
	ww := (w - 4) / 2
	q := model.Rect{X: x, Y: y, W: ww, H: 35}
	finishCopy := c.beginPress(q, "capture:copy")
	c.roundCorners(q, 17, 8, 8, 17, c.p.Active)
	label, icon := "Copy", "copy"
	if v.Copied {
		label, icon = "Copied", "check"
	}
	c.captureToastButton(q, "capture:copy", label, icon, utilityOn("#302143", c.s, c.p.Active))
	finishCopy()
	q = model.Rect{X: x + ww + 4, Y: y, W: ww, H: 35}
	finishSave := c.beginPress(q, "capture:save")
	c.roundCorners(q, 8, 17, 17, 8, c.p.Soft)
	c.captureToastButton(q, "capture:save", "Save", "download", c.p.Ink)
	finishSave()
	if v.Copied || v.Saved {
		track := r.W - 24
		c.rr(r.X+12, r.Bottom()-5, track, 3, 1.5, c.p.Soft)
		length := track * max(0, min(1, v.ToastFraction))
		if length > 0 {
			c.rr(r.X+12, r.Bottom()-5, length, 3, 1.5, c.p.Active)
		}
	}
}
func (c *canvas) captureToastButton(q model.Rect, a, label, icon, ink string) {
	tw := c.measure(label, 12, 500) + 21
	xx := q.X + (q.W-tw)/2
	c.icon(icon, xx, q.Y+10, 15, ink)
	c.opticalText(label, xx+21, q.Y+17.5, 12, 500, ink)
	c.hit(q, a, label)
}

// The snapshot is immutable for a drag gesture. Cache the original raster
// and one dimmed copy; selection is simply a Src blit from the original.
func (c *canvas) drawCaptureBackdrop(r, fit, selection model.Rect, dim bool) {
	src := c.s.Capture.Image
	if src == nil {
		return
	}
	px := func(v model.Rect) image.Rectangle {
		return image.Rect(int(v.X*c.scale), int(v.Y*c.scale), int(v.Right()*c.scale), int(v.Bottom()*c.scale))
	}
	area := px(r)
	dst := px(fit).Sub(area.Min)
	e := c.e
	// Bound reusable background copies. On exceptionally large displays,
	// draw the snapshot directly instead of retaining two huge rasters.
	if int64(area.Dx())*int64(area.Dy()) > 16_000_000 {
		e.captureRasterSource = nil
		e.captureRaster = nil
		e.captureDimRaster = nil
		draw.Draw(c.im, area, image.NewUniform(color.RGBA{R: 39, G: 39, B: 44, A: 255}), image.Point{}, draw.Src)
		target := px(fit)
		if target.Size() == src.Bounds().Size() {
			draw.Draw(c.im, target, src, src.Bounds().Min, draw.Src)
		} else {
			xdraw.BiLinear.Scale(c.im, target, src, src.Bounds(), draw.Src, nil)
		}
		if dim {
			sel := px(selection).Intersect(area)
			shade := image.NewUniform(color.NRGBA{R: 12, G: 12, B: 18, A: 163})
			if sel.Empty() {
				draw.Draw(c.im, area, shade, image.Point{}, draw.Over)
			} else {
				for _, strip := range []image.Rectangle{image.Rect(area.Min.X, area.Min.Y, area.Max.X, sel.Min.Y), image.Rect(area.Min.X, sel.Max.Y, area.Max.X, area.Max.Y), image.Rect(area.Min.X, sel.Min.Y, sel.Min.X, sel.Max.Y), image.Rect(sel.Max.X, sel.Min.Y, area.Max.X, sel.Max.Y)} {
					draw.Draw(c.im, strip, shade, image.Point{}, draw.Over)
				}
			}
		}
		return
	}
	if e.captureRasterSource != src || e.captureRasterFit != dst || e.captureRaster == nil || e.captureRaster.Bounds().Dx() != area.Dx() || e.captureRaster.Bounds().Dy() != area.Dy() {
		e.captureRasterSource = src
		e.captureRasterFit = dst
		bounds := image.Rect(0, 0, area.Dx(), area.Dy())
		e.captureRaster = image.NewRGBA(bounds)
		draw.Draw(e.captureRaster, bounds, image.NewUniform(color.RGBA{R: 39, G: 39, B: 44, A: 255}), image.Point{}, draw.Src)
		if dst.Size() == src.Bounds().Size() {
			draw.Draw(e.captureRaster, dst, src, src.Bounds().Min, draw.Src)
		} else {
			xdraw.BiLinear.Scale(e.captureRaster, dst, src, src.Bounds(), draw.Src, nil)
		}
		e.captureDimRaster = image.NewRGBA(bounds)
		draw.Draw(e.captureDimRaster, bounds, e.captureRaster, image.Point{}, draw.Src)
		draw.Draw(e.captureDimRaster, bounds, image.NewUniform(color.NRGBA{R: 12, G: 12, B: 18, A: 163}), image.Point{}, draw.Over)
	}
	background := e.captureRaster
	if dim {
		background = e.captureDimRaster
	}
	draw.Draw(c.im, area, background, image.Point{}, draw.Src)
	if dim && selection.W > 0 && selection.H > 0 {
		sel := px(selection).Intersect(area)
		draw.Draw(c.im, sel, e.captureRaster, sel.Min.Sub(area.Min), draw.Src)
	}
}
