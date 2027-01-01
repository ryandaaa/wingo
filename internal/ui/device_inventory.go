package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

func inventoryIcon(class string) string {
	switch strings.ToLower(class) {
	case "display", "monitor":
		return "monitor"
	case "net", "network":
		return "wifi"
	case "diskdrive", "volume", "storage":
		return "hard-drive"
	case "keyboard":
		return "keyboard"
	case "media", "audioendpoint":
		return "volume-2"
	case "image", "camera":
		return "image"
	case "bluetooth":
		return "bluetooth"
	case "battery":
		return "battery-charging"
	default:
		return "monitor"
	}
}
func (c *canvas) deviceInventory() {
	s := c.s
	d := &s.Inventory
	r := c.windowRect()
	c.appFrame(r, 28, c.p.Chrome)
	c.hit(r, "noop", "Device Manager")
	c.previewTitleHit(r)
	if !c.s.IndependentWindow() {
		c.opticalText("Device Manager", r.X+22, r.Y+27, 20, 650, c.p.Ink)
	}
	compact := r.W < 620
	sw := min(370., max(120., r.W-490))
	search := model.Rect{X: r.Right() - 235 - sw, Y: r.Y + 9, W: sw, H: 37}
	if compact {
		search = model.Rect{X: r.X + 20, Y: r.Y + 54, W: r.W - 40, H: 37}
		sw = search.W
	}
	if c.s.IndependentWindow() {
		right := 235.
		if compact {
			right = 108
		}
		search = model.Rect{X: r.X + 14, Y: r.Y + 9, W: max(50, r.W-right-14), H: 37}
		sw = search.W
	}
	c.rr(search.X, search.Y, search.W, search.H, 19, c.p.Paper)
	c.icon("search", search.X+12, search.Y+10, 18, c.p.Sub)
	if s.Focus == "inventory" {
		c.stroke(search.X+1, search.Y+1, search.W-2, search.H-2, 18, c.p.Pop)
		c.editText(d.Query, search.X+39, c.opticalBaseline(search.Y+18.5, 13, 400), sw-50, 13, c.p.Ink, c.p.Active, true)
	} else {
		label := d.Query
		if label == "" {
			label = "Find a device"
		}
		c.opticalText(c.ellipsis(label, sw-48, 13, 400), search.X+39, search.Y+18.5, 13, 400, c.p.Sub)
	}
	c.hit(search, "focus:inventory", "Find a device")
	if compact {
		c.button(model.Rect{X: r.Right() - 96, Y: r.Y + 9, W: 36, H: 37}, "inventory:manager", "", "external-link", c.p.Soft)
	} else {
		c.bloomAction(model.Rect{X: r.Right() - 218, Y: r.Y + 9, W: 158, H: 37}, "inventory:manager", "Windows tools", "external-link", c.p.Soft, c.p.Ink)
	}
	c.button(model.Rect{X: r.Right() - 54, Y: r.Y + 9, W: 36, H: 37}, "inventory:refresh", "", "refresh-cw", c.p.Soft)
	bodyY := r.Y + 61
	if compact && !c.s.IndependentWindow() {
		bodyY += 45
	}
	body := model.Rect{X: r.X + 13, Y: bodyY, W: r.W - 26, H: r.Bottom() - 24 - bodyY}
	navW := min(214., body.W*.24)
	mainX := body.X + navW + 9
	mainW := body.Right() - mainX
	c.rr(body.X, body.Y, navW, body.H, 22, c.p.Paper)
	c.opticalText("Device classes", body.X+14, body.Y+25, 15, 620, c.p.Ink)
	classes := append([]string{""}, d.Classes()...)
	navRows := max(1, int((body.H-46)/36))
	navLimit := max(0, len(classes)-navRows)
	navOff := min(d.ClassScroll, navLimit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: body.X, Y: body.Y + 42, W: navW, H: body.H - 42}, Path: "@inventory-classes", Limit: navLimit})
	for i, cls := range classes[navOff:min(len(classes), navOff+navRows)] {
		y := body.Y + 43 + float64(i)*36
		label := inventoryClassLabel(cls)
		act := "inventory:class:" + cls
		ic := inventoryIcon(cls)
		if cls == "" {
			label = "All devices"
			act = "inventory:all"
			ic = "layers"
		}
		q := model.Rect{X: body.X + 7, Y: y, W: navW - 14, H: 33}
		fill := c.p.Paper
		if d.Class == cls {
			fill = c.p.Active
		} else if s.Hover == act {
			fill = c.p.Soft
		}
		c.rr(q.X, q.Y, q.W, q.H, 11, fill)
		c.icon(ic, q.X+10, q.Y+8, 17, c.p.Ink)
		c.opticalText(c.ellipsis(label, q.W-39, 13, 520), q.X+35, q.Y+16.5, 13, 520, c.p.Ink)
		c.hit(q, act, label)
	}
	main := model.Rect{X: mainX, Y: body.Y, W: mainW, H: body.H}
	c.rr(main.X, main.Y, main.W, main.H, 22, c.p.Paper)
	if d.Loading || d.Snapshot.Error != "" {
		label, sub := "Discovering hardware", "Reading current device classes and status."
		count, action := d.Progress, ""
		if !d.Loading {
			label = "Device inventory unavailable"
			sub = d.Snapshot.Error
			count = 0
			action = "inventory:refresh"
		}
		c.systemWait(main, label, sub, count, "devices found", action, "Refresh")
		return
	}
	rows := d.Filtered()
	title := inventoryClassLabel(d.Class)
	if title == "" {
		title = "All devices"
	}
	x, y, w := main.X+16, main.Y+18, main.W-32
	c.opticalText(title, x, y+12, 21, 650, c.p.Ink)
	attention := 0
	for _, v := range rows {
		if v.Known && v.Problem != 0 {
			attention++
		}
	}
	c.rightText(fmt.Sprintf("%d devices", len(rows)), x+w, c.opticalBaseline(y+13, 13, 500), 13, 500, c.p.Sub)
	if attention > 0 {
		label := fmt.Sprintf("%d devices need attention", attention)
		if attention == 1 {
			label = "1 device needs attention"
		}
		col := "#90560b"
		if s.Dark {
			col = "#ffba79"
		}
		c.opticalText(label, x, y+36, 13, 550, col)
	}
	y += 49
	detailH := 0.
	selected, has := d.Selected()
	if has {
		detailH = 176
	}
	footer := main.Bottom() - detailH - 13
	// Independent metadata columns with real values, never punctuation separators.
	nameW := w * .47
	manufacturerW := w * .31
	c.opticalText("Device", x+10, y+10, 12, 500, c.p.Sub)
	c.opticalText("Manufacturer", x+nameW, y+10, 12, 500, c.p.Sub)
	c.rightText("Status", x+w-8, c.opticalBaseline(y+10, 12, 500), 12, 500, c.p.Sub)
	y += 23
	if len(rows) == 0 {
		c.opticalCentered("No matching devices", main.X+main.W/2, y+55, 17, 630, c.p.Ink)
	}
	visible := max(1, int((footer-y)/41))
	limit := max(0, len(rows)-visible)
	off := min(d.Scroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: y, W: w, H: max(1, footer-y)}, Path: "@inventory", Limit: limit})
	for i, v := range rows[off:min(len(rows), off+visible)] {
		q := model.Rect{X: x, Y: y + float64(i)*41, W: w, H: 39}
		act := "inventory:select:" + v.ID
		if d.Selection == v.ID {
			c.rr(q.X, q.Y, q.W, q.H, 11, c.p.Active)
		} else if s.Hover == act {
			c.rr(q.X, q.Y, q.W, q.H, 11, c.p.Soft)
		}
		c.icon(inventoryIcon(v.Class), q.X+9, q.Y+10, 19, c.p.Sub)
		c.opticalText(c.ellipsis(v.Name, nameW-45, 13, 520), q.X+37, q.Y+19.5, 13, 520, c.p.Ink)
		manufacturer := v.Manufacturer
		if manufacturer == "" {
			manufacturer = "Unknown"
		}
		c.opticalText(c.ellipsis(manufacturer, manufacturerW-10, 12, 400), q.X+nameW, q.Y+19.5, 12, 400, c.p.Sub)
		label := v.StatusLabel()
		col := c.p.Sub
		if v.Problem != 0 {
			col = "#90560b"
			if s.Dark {
				col = "#ffba79"
			}
		}
		c.rightText(c.ellipsis(label, w-nameW-manufacturerW-4, 12, 500), q.Right()-8, c.opticalBaseline(q.Y+19.5, 12, 500), 12, 500, col)
		c.hit(q, act, v.Name)
	}
	if has {
		dy := main.Bottom() - detailH
		card := model.Rect{X: x, Y: dy, W: w, H: detailH - 14}
		c.rr(card.X, card.Y, card.W, card.H, 17, c.p.Soft)
		c.opticalText(c.ellipsis(selected.Name, w-64, 17, 620), card.X+14, card.Y+27, 17, 620, c.p.Ink)
		c.button(model.Rect{X: card.Right() - 38, Y: card.Y + 9, W: 30, H: 31}, "inventory:close-detail", "", "x", "")
		for i, p := range []struct{ k, v string }{{"Class", inventoryClassLabel(selected.Class)}, {"Location", selected.Location}, {"Driver key", selected.Driver}} {
			ww := (w - 35) / 3
			xx := card.X + 14 + float64(i)*ww
			c.opticalText(p.k, xx, card.Y+60, 12, 400, c.p.Sub)
			v := p.v
			if v == "" {
				v = "Unknown"
			}
			c.opticalText(c.ellipsis(v, ww-8, 13, 550), xx, card.Y+80, 13, 550, c.p.Ink)
		}
		c.opticalText("Instance ID", card.X+14, card.Y+110, 12, 400, c.p.Sub)
		c.opticalText(c.ellipsis(selected.Instance, w-136, 12, 500), card.X+14, card.Y+130, 12, 500, c.p.Ink)
		c.bloomAction(model.Rect{X: card.Right() - 108, Y: card.Y + 111, W: 96, H: 33}, "inventory:copy", "Copy ID", "copy", c.p.Paper, c.p.Ink)
	}
	status := "Read-only inventory of present devices"
	if d.Snapshot.Partial {
		status = "Partial device inventory"
	}
	if d.Status != "" {
		status = d.Status
	}
	c.opticalText(c.ellipsis(status, r.W-44, 12, 400), r.X+22, r.Bottom()-12, 12, 400, c.p.Sub)
}

func inventoryClassLabel(v string) string {
	switch strings.ToLower(v) {
	case "net":
		return "Network adapters"
	case "diskdrive":
		return "Disk drives"
	case "display":
		return "Display adapters"
	case "keyboard":
		return "Keyboards"
	case "media":
		return "Audio and video"
	case "battery":
		return "Batteries"
	case "camera":
		return "Cameras"
	case "audioendpoint":
		return "Audio endpoints"
	case "usb":
		return "USB controllers"
	}
	return v
}
