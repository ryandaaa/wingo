package ui

import "github.com/ryandaaa/wingo/internal/model"

func (c *canvas) accessibilityPanel(r model.Rect, x, y, w float64) {
	d := c.s.Devices.Accessibility
	if d.Status != "" {
		c.txt(c.ellipsis(d.Status, w, 12, 400), x, y+14, 12, 400, c.p.Sub)
		y += 24
	}
	rows := []struct {
		name, action, settings string
		value                  model.AccessibilityFeature
	}{
		{"Narrator", "narrator", "easeofaccess-narrator", d.Narrator},
		{"Magnifier", "magnifier", "easeofaccess-magnifier", d.Magnifier},
		{"Sticky keys", "sticky", "easeofaccess-keyboard", d.Sticky},
		{"Filter keys", "filter", "easeofaccess-keyboard", d.Filter},
		{"WinGo reduced motion", "motion", "", model.AccessibilityFeature{Known: true, On: c.s.ReducedMotion}},
	}
	visible := max(1, int((r.Bottom()-y-51)/42))
	limit := max(0, len(rows)-visible)
	start := min(max(0, c.s.PanelScroll), limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: x, Y: y, W: w, H: max(0, r.Bottom()-y-50)}, Path: "@panel", Limit: limit})
	for i, row := range rows[start:min(len(rows), start+visible)] {
		yy := y + float64(i)*42
		c.txt(row.name, x, yy+21, 14, 620, c.p.Ink)
		if row.action == "motion" {
			c.switchAt(x+w-52, yy, "motion", row.value.On)
		} else if row.value.Known {
			c.switchControl(x+w-52, yy, "access:"+row.action, row.value.On, !d.Busy)
		} else if !d.Busy {
			c.button(model.Rect{X: x + w - 91, Y: yy, W: 91, H: 32}, "system-settings:"+row.settings, "Settings", "external-link", "")
		} else {
			c.txt("Checking…", x+w-82, yy+21, 11, 400, c.p.Sub)
		}
	}
	c.button(model.Rect{X: x, Y: r.Bottom() - 46, W: w, H: 35}, "system-settings:easeofaccess", "Accessibility settings", "settings", c.p.Paper)
}
