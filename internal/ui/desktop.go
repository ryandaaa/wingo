package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

func (c *canvas) desktop() {
	if c.s.DesktopIconsHidden {
		return
	}
	specs := map[string]model.App{"bin": {Name: "Recycle Bin", Icon: "trash-2", Color: "#fff7dd"}, "pc": {Name: "This PC", Icon: "monitor", Color: "#a7dcc0"}, "studio": {Name: "Studio", Icon: "shapes", Color: "#d7c6ff"}}
	rects := c.s.DesktopRects(c.w, c.h)
	factor := c.s.DesktopIconFactor()
	iconBase := 44 * factor
	labelSize := 12 * factor
	drawIcon := func(item model.DesktopIconRect) {
		a := specs[item.ID]
		realFile, isFile := c.s.DesktopFileAt(item.ID)
		if isFile {
			a.Name = realFile.Label()
		}
		r := item.Rect
		action := "desktop-icon:" + item.ID
		hover, press := c.hoverLevel(action), c.s.Motion.Press.Level(action)
		if c.s.DesktopDragging(item.ID) {
			hover = 1
			press = 0
		}
		if item.ID == "bin" && c.s.DesktopRecycleHover {
			hover = 1
			c.rr(r.X+2, r.Y-3, r.W-4, r.H, 14, c.p.Active)
		}
		selected := c.s.DesktopIsSelected(item.ID)
		if hover > 0 || press > 0 || selected {
			selectionAlpha := 0.
			if selected {
				selectionAlpha = .13
			}
			c.dc.SetRGBA(1, 1, 1, min(.32, selectionAlpha+.13*hover+.1*press))
			c.dc.DrawRoundedRectangle(r.X+2, r.Y-3, r.W-4, r.H, 14)
			c.dc.Fill()
		}
		size := iconBase
		if !c.s.ReducedMotion {
			size *= 1 - .075*press
		}
		if isFile {
			if realFile.Entry.Dir {
				c.folder(r.X+r.W/2-iconBase/2, r.Y, iconBase, "")
			} else if c.nativeIcon(item.ID, r.X+r.W/2-iconBase/2, r.Y, iconBase) {
				// Local application instances use their original resource,
				// keyed by Desktop identity, not extension or display name.
			} else if model.IconInstanceExt(realFile.Entry.Name) {
				// No icon resource yet: distinguish an app/shortcut from
				// an ordinary blank document while the async load runs.
				c.icon("external-link", r.X+r.W/2-18*factor, r.Y+4*factor, 36*factor, "#fcfff9")
			} else {
				if im := c.s.Explorer.TypeIcons.GetOrRequest(realFile.Entry.Name, c.s.NativeMode && c.s.Explorer.Async); im != nil {
					c.drawThumbnail(im, model.Rect{X: r.X + r.W/2 - 20*factor, Y: r.Y + 2*factor, W: 40 * factor, H: 40 * factor})
				} else {
					// Native class icon first; semantic fallback remains legible
					// without placing every file inside a decorative tile.
					px := int((r.X + r.W/2) * c.scale)
					py := int((r.Y + 22*factor) * c.scale)
					bg := c.im.RGBAAt(px, py)
					ink := "#fcfff9"
					if (int(bg.R)*2126+int(bg.G)*7152+int(bg.B)*722)/10000 > 154 {
						ink = "#143b31"
					}
					c.icon(model.FileKindIcon(realFile.Entry.Name), r.X+r.W/2-19*factor, r.Y+3*factor, 38*factor, ink)
				}
			}
		} else {
			c.appTile(a, r.X+r.W/2-size/2, r.Y+(iconBase-size)/2, size)
		}
		label := a.Name
		if isFile {
			label = c.ellipsis(label, r.W-4, labelSize, 620)
		} else {
			label = a.PresentationName()
		}
		c.opticalCentered(label, r.X+r.W/2, r.Y+60*factor, labelSize, 620, "#fcfff9")
		hitLabel := a.Name
		if !isFile {
			hitLabel = label
		}
		c.hit(r, action, hitLabel)
	}
	for _, item := range rects {
		if !c.s.DesktopDragging(item.ID) {
			drawIcon(item)
		}
	}
	for _, item := range rects {
		if c.s.DesktopDragging(item.ID) {
			drawIcon(item)
		}
	}
	if m := c.s.DesktopMarquee; m.Active && m.Rect.W > 0 && m.Rect.H > 0 {
		// Accent-tinted, transparent rectangle. It does not register hits;
		// the captured drag owns input until release.
		v := parseHex(c.p.Active)
		c.dc.SetRGBA(float64(v.R)/255, float64(v.G)/255, float64(v.B)/255, .20)
		c.dc.DrawRoundedRectangle(m.Rect.X, m.Rect.Y, m.Rect.W, m.Rect.H, 3)
		c.dc.Fill()
		c.stroke(m.Rect.X+.5, m.Rect.Y+.5, max(0, m.Rect.W-1), max(0, m.Rect.H-1), 3, c.p.Active)
	}
}

func (c *canvas) taskbar() {
	if c.s.UsesTopBar() {
		if c.s.TopBarVisible() {
			c.topBar()
		}
		return
	}
	if !c.s.UsesBottomDock() || c.s.DockHideTravel() >= model.DockHideTravel {
		return
	}
	d, visible, _ := c.s.DockPresentation(c.w, c.h)
	if d.Weather.W > 0 && c.s.OverlayBrutal {
		r := d.Weather
		c.bloomAction(r, "shell:return", map[bool]string{true: "", false: "Restore"}[r.W < 80], "arrow-left", c.p.Chrome, c.p.Ink)
	} else if d.Weather.W > 0 && !c.s.NativeMode {
		r := d.Weather
		weatherFill, weatherInk := "#102f28", "#d6f977"
		if c.s.Dark {
			weatherFill, weatherInk = c.p.Chrome, c.p.Ink
		}
		c.rr(r.X, r.Y, r.W, r.H, 25, weatherFill)
		if r.W > 70 {
			c.icon("cloud-sun", r.X+11, r.Y+12, 26, weatherInk)
			c.txt(c.ellipsis("Weather", r.W-43-14, 13, 620), r.X+43, r.Y+21, 13, 620, weatherInk)
			c.txt(c.ellipsis("Not set up", r.W-43-14, 10, 400), r.X+43, r.Y+36, 10, 400, weatherInk)
		} else {
			c.icon("cloud-sun", r.X+(r.W-24)/2, r.Y+13, 24, weatherInk)
		}
		c.hit(r, "panel:Weather", "Weather")
	}
	for i, r := range d.Slots {
		a, icon, label, col := "panel:Start", "", "Start", c.p.Primary
		if i > 0 {
			switch {
			case d.Search && i == 1:
				a, icon, label = "panel:Search", "search", "Search"
			case d.Overflow && i == len(d.Slots)-1:
				a, icon, label = "panel:Overflow", "ellipsis", "More apps"
			default:
				idx := i - 1
				if d.Search {
					idx--
				}
				if idx < 0 || idx >= d.VisibleApps || idx >= len(visible) {
					continue
				}
				name := visible[idx]
				app := c.s.App(name)
				a, icon, label = "app:"+name, app.Icon, name
			}
			col = c.p.Idle
		}
		active := (a == "panel:"+c.s.Panel) || (a == "app:"+c.s.WindowApp()) || label == c.s.Foreground || (c.s.Panel == "Windows" && label == c.s.GroupName)
		level := 0.
		if active {
			level = 1
		}
		if c.s.Motion.Ready && !c.s.ReducedMotion {
			if a == c.s.Motion.Dock.Current || a == c.s.Motion.Dock.Previous {
				level = c.s.Motion.Dock.Level(a)
			}
		}
		if i > 0 {
			col = blendColor(col, c.p.Pop, level)
		}
		col = blendColor(col, c.p.Soft, .12*c.hoverLevel(a))
		dropActive := c.s.DockDropTarget != "" && a == "app:"+c.s.DockDropTarget
		if dropActive {
			col = c.p.Pop
			level = 1
		}
		hit := r
		press := c.pressLevel(a)
		if press > 0 {
			v := min(r.W, r.H) * .015 * press
			r.X += v
			r.Y += v
			r.W -= 2 * v
			r.H -= 2 * v
		}
		tl, tr, br, bl := 6., 6., 6., 6.
		if i == 0 {
			tl, tr, br, bl = 25, 25, 25, 25
		} else if i == len(d.Slots)-1 {
			tr, br = 25, 25
		}
		if i > 0 {
			tl += (25 - tl) * level
			tr += (25 - tr) * level
			br += (25 - br) * level
			bl += (25 - bl) * level
		}
		c.roundCorners(r, tl, tr, br, bl, col)
		ic := blendColor(c.p.Ink, "#102f28", level)
		if dropActive {
			ic = "#202124"
		}
		if i == 0 {
			// Exact Bloom logo path from the approved SVG mask, drawn as Go vector
			// geometry at 28 DIP instead of approximating petals with ellipses.
			c.dc.Push()
			c.dc.Translate(r.X+(r.W-28)/2, r.Y+11)
			c.dc.Scale(.7, .7)
			c.dc.SetHexColor("#d6f977")
			c.dc.MoveTo(17, 15)
			c.dc.CubicTo(-8, 3, 19, -10, 20, 13)
			c.dc.CubicTo(28, -10, 46, 8, 25, 17)
			c.dc.CubicTo(50, 14, 39, 42, 23, 24)
			c.dc.CubicTo(37, 46, 5, 45, 17, 24)
			c.dc.CubicTo(-3, 42, -10, 9, 17, 15)
			c.dc.ClosePath()
			c.dc.Fill()
			c.dc.Pop()
		} else {
			if !c.nativeIcon(label, r.X+r.W/2-14, r.Y+11, 28) {
				c.icon(icon, r.X+r.W/2-12, r.Y+13, 24, ic)
			}
		}
		if a == "app:"+c.s.WindowApp() || c.s.Running[label] {
			c.rr(r.X+r.W/2-9, r.Bottom()-6, 18, 3, 2, c.p.Primary)
		}
		display := label
		if strings.HasPrefix(a, "app:") {
			display = c.s.AppPresentation(label)
		}
		c.hit(hit, a, display)
		c.dragMark(hit, a)
		if dropActive && c.s.Status == "" {
			label := "Open with " + c.s.AppPresentation(c.s.DockDropTarget)
			tw := min(c.w-24, max(130., c.measure(label, 13, 620)+28))
			tx := max(12., min(c.w-tw-12, hit.X+(hit.W-tw)/2))
			ty := hit.Y - 47
			c.rr(tx, ty, tw, 36, 15, c.p.Chrome)
			c.opticalCentered(c.ellipsis(label, tw-16, 13, 620), tx+tw/2, ty+18, 13, 620, c.p.Ink)
			c.paintTop = min(c.paintTop, ty)
		}
	}
	r := d.Tray
	c.rr(r.X, r.Y, r.W, r.H, 25, c.p.Chrome)
	t := model.ArrangeTray(r)
	if v := c.hoverLevel("panel:Tray"); v > 0 || c.s.Panel == "Tray" {
		if c.s.Panel == "Tray" {
			v = 1
		}
		c.rr(t.Hidden.X, t.Hidden.Y, t.Hidden.W, t.Hidden.H, 18, blendColor(c.p.Chrome, c.p.Active, v))
	}
	c.icon("chevron-up", t.Hidden.X+(t.Hidden.W-16)/2, r.Y+17, 16, c.p.Ink)
	c.hit(t.Hidden, "panel:Tray", "Hidden icons")
	fill := "#e0e8dc"
	if c.s.Dark {
		fill = c.p.Soft
	}
	if c.s.Panel == "Quick" {
		fill = c.p.Active
	} else {
		fill = blendColor(fill, c.p.Active, c.hoverLevel("panel:Quick"))
	}
	c.rr(t.Quick.X, t.Quick.Y, t.Quick.W, t.Quick.H, 18, fill)
	wifi := "wifi"
	if c.s.NativeMode && (!c.s.Devices.WiFiConnected) {
		wifi = "wifi-off"
	}
	if t.FullIcons {
		x := t.Quick.X + 10
		for i, ic := range []string{wifi, "volume-2", func() string {
			if c.s.Devices.Charging {
				return "battery-charging"
			}
			return "battery-medium"
		}()} {
			xx := x + float64(i)*24
			c.icon(ic, xx, r.Y+17, 16, c.p.Ink)
			if i == 1 && c.s.Devices.Muted {
				c.line(xx, r.Y+32, xx+16, r.Y+17, c.p.Ink)
			}
		}
	} else {
		c.icon(wifi, t.Quick.X+(t.Quick.W-16)/2, r.Y+17, 16, c.p.Ink)
	}
	c.hit(t.Quick, "panel:Quick", "Quick settings")
	if v := c.hoverLevel("panel:Inbox"); v > 0 || c.s.Panel == "Inbox" {
		if c.s.Panel == "Inbox" {
			v = 1
		}
		c.rr(t.Inbox.X, t.Inbox.Y, t.Inbox.W, t.Inbox.H, t.Inbox.H/2, blendColor(c.p.Chrome, c.p.Active, v))
	}
	bellX := t.Inbox.Right() - 25
	if !t.Clock {
		bellX = t.Inbox.X + (t.Inbox.W-16)/2
	} else {
		clockEnd := bellX - 9
		timeSize, dateSize := 15., 11.
		if !t.FullIcons {
			timeSize, dateSize = 13, 9
		}
		date := c.ellipsis(c.s.Now.Format("Mon, Jan 2"), clockEnd-t.Inbox.X-8, dateSize, 400)
		c.rightText(c.s.Now.Format("15:04"), clockEnd, r.Y+22, timeSize, 750, c.p.Ink)
		c.rightText(date, clockEnd, r.Y+37, dateSize, 400, c.p.Sub)
	}
	c.icon("bell", bellX, r.Y+17, 16, c.p.Ink)
	c.hit(t.Inbox, "panel:Inbox", "Notifications")
}
func (c *canvas) toast() {
	s := c.s.Status
	w := min(420., c.w-36)
	x, y := c.w-w-18, 18.
	if c.s.TopBarVisible() {
		y = model.TopBarHeight + 10
	}
	if c.s.IndependentWindow() {
		y = 68
		if c.s.NativeMode && c.s.NoteSpace.Active {
			y = 8
		} // Above the native title/body HWNDs.
	}
	height := 46.
	c.rr(x, y, w, height, 20, c.p.Primary)
	c.opticalText(c.ellipsis(s, w-66, 13, 550), x+17, y+22, 13, 550, "#fcfff9")
	c.icon("x", x+w-29, y+13, 18, "#fcfff9")
	if c.s.ToastTimed {
		track := w - 38
		c.rr(x+17, y+height-7, track, 3, 1.5, blendColor(c.p.Primary, "#fcfff9", .24))
		length := track * max(0, min(1, c.s.ToastFraction))
		if length > 0 {
			c.rr(x+17, y+height-7, length, 3, 1.5, "#fcfff9")
		}
	}
	if c.s.Packing {
		c.hit(model.Rect{X: x, Y: y, W: w, H: height}, "pack:cancel", "Cancel archive creation")
	} else {
		c.hit(model.Rect{X: x, Y: y, W: w, H: height}, "toast:hover", "Status")
		c.hit(model.Rect{X: x + w - 42, Y: y, W: 42, H: height}, "toast:dismiss", "Dismiss")
	}
}
func (c *canvas) folderPrompt() {
	x, y := (c.w-420)/2, (c.h-160)/2
	c.rr(x, y, 420, 160, 25, c.p.Chrome)
	title := "New folder"
	button := "Create"
	if c.s.Focus == "rename" {
		title = "Rename"
		button = "Save"
	}
	c.txt(title, x+24, y+37, 20, 750, c.p.Ink)
	c.rr(x+24, y+55, 372, 44, 18, c.p.Paper)
	c.editText(c.s.Query, x+38, y+82, 344, 15, c.p.Ink, c.p.Active, true)
	c.button(model.Rect{X: x + 24, Y: y + 110, W: 170, H: 35}, "dismiss", "Cancel", "", "")
	c.button(model.Rect{X: x + 204, Y: y + 110, W: 192, H: 35}, "submit", button, "", c.p.Active)
}
func (c *canvas) batteryLabel() string {
	if !c.s.Devices.Available {
		return "Battery unavailable"
	}
	return fmt.Sprintf("%d%%", c.s.Devices.Battery)
}

// A passive, short-lived volume/brightness indicator; never steals input.
func (c *canvas) mediaIndicator() {
	w := min(310., c.w-32)
	x, y := (c.w-w)/2, max(12., c.h-196)
	c.rr(x, y, w, 70, 27, c.p.Chrome)
	icon := "sun"
	if c.s.MediaIndicator == "Volume" {
		icon = "volume-2"
		if c.s.MediaIndicatorMuted {
			icon = "volume-x"
		}
	}
	c.icon(icon, x+18, y+23, 24, c.p.Ink)
	c.opticalText(c.s.MediaIndicator, x+56, y+22, 13, 650, c.p.Ink)
	label := fmt.Sprintf("%d%%", c.s.MediaIndicatorValue)
	if c.s.MediaIndicatorMuted {
		label = "Muted"
	}
	c.opticalCentered(label, x+w-37, y+22, 13, 650, c.p.Ink)
	track := w - 75
	c.rr(x+56, y+40, track, 12, 6, c.p.Paper)
	value := float64(c.s.MediaIndicatorValue) / 100
	if c.s.MediaIndicatorMuted {
		value = 0
	}
	if value > 0 {
		c.rr(x+56, y+40, track*value, 12, 6, c.p.Pop)
	}
	c.paintTop = min(c.paintTop, y)
}
