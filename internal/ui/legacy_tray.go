package ui

import (
	"fmt"
	"strings"

	"github.com/ryandaaa/wingo/internal/model"
)

// The overflow uses the same panel affordances as recovery, but only actual
// registered bitmaps populate the icon grid. Scroll offsets are grid rows.
func (c *canvas) legacyTray() {
	const cell = 42.
	const inset = 12.
	const footer = 104.
	const maxRows = 3
	items := make([]model.LegacyTrayItem, 0, len(c.s.LegacyTrayItems))
	for _, item := range c.s.LegacyTrayItems {
		if item.Bitmap != nil && !item.Bitmap.Bounds().Empty() {
			items = append(items, item)
		}
	}
	width := min(264., c.w-24)
	columns := max(1, int((width-2*inset-8)/cell))
	totalRows := (len(items) + columns - 1) / columns
	r := c.panelRect(false, 264, 24+cell*float64(max(1, min(maxRows, totalRows)))+footer)
	c.panel(r)
	// Keep recovery controls reachable even when the available height clips
	// the icon viewport. The empty surface isn't a fabricated tray entry.
	recoveryY := r.Bottom() - 92
	c.bloomAction(model.Rect{X: r.X + inset, Y: recoveryY + 46, W: r.W - 2*inset, H: 40}, "shell:return", "Return to Windows", "", c.p.Active, c.p.Ink)
	c.rowButton(model.Rect{X: r.X + inset, Y: recoveryY, W: r.W - 2*inset, H: 39}, "run:panel", "Run command", "terminal", c.p.Paper)
	visibleRows := min(maxRows, max(0, int((recoveryY-r.Y-28)/cell)))
	if visibleRows < 1 {
		return
	}
	rows := min(visibleRows, max(1, totalRows))
	grid := model.Rect{X: r.X + inset, Y: r.Y + 10, W: r.W - 2*inset, H: float64(rows) * cell}
	limit := max(0, totalRows-visibleRows)
	firstRow := max(0, min(c.s.LegacyTrayScroll, limit))
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: grid, Path: "@legacy-tray", Limit: limit})
	if len(items) == 0 {
		c.opticalCentered("No registered tray icons", grid.X+grid.W/2, grid.Y+grid.H/2, 12, 400, c.p.Sub)
		return
	}
	hoverLabel := ""
	x := grid.X + (grid.W-8-float64(columns)*cell)/2
	for i := firstRow * columns; i < min(len(items), (firstRow+visibleRows)*columns); i++ {
		item := items[i]
		slot := i - firstRow*columns
		q := model.Rect{X: x + float64(slot%columns)*cell + 2, Y: grid.Y + float64(slot/columns)*cell + 2, W: cell - 4, H: cell - 4}
		action := fmt.Sprintf("legacy-tray:%d", item.Key)
		if !item.Interactive {
			// Hover and accessible owner labels remain available; this action
			// must never invoke native tray click dispatch.
			action = fmt.Sprintf("legacy-tray-info:%d", item.Key)
		}
		owner := strings.TrimSpace(strings.Join(strings.Fields(item.Name), " "))
		tip := strings.TrimSpace(strings.Join(strings.Fields(item.Tooltip), " "))
		label := owner
		if label == "" {
			label = tip
		}
		if label == "" {
			label = "Tray icon"
		}
		if tip != "" && tip != label {
			label += ": " + tip
		}
		if !item.Interactive {
			label += " (unavailable)"
		}
		hover := c.hoverLevel(action)
		if hover > 0 {
			c.rr(q.X, q.Y, q.W, q.H, 12, blendColor(c.p.Chrome, c.p.Soft, hover))
		}
		if c.s.Hover == action {
			hoverLabel = label
		}
		finish := c.beginPress(q, action)
		c.drawThumbnail(item.Bitmap, model.Rect{X: q.X + 7, Y: q.Y + 7, W: q.W - 14, H: q.H - 14})
		finish()
		c.hit(q, action, label)
	}
	if limit > 0 {
		thumbH := max(12., grid.H*float64(visibleRows)/float64(totalRows))
		c.rr(grid.Right()-3, grid.Y+(grid.H-thumbH)*float64(firstRow)/float64(limit), 3, thumbH, 1.5, c.p.Sub)
	}
	if hoverLabel != "" {
		c.opticalCentered(c.ellipsis(hoverLabel, grid.W, 12, 400), grid.X+grid.W/2, grid.Bottom()+10, 12, 400, c.p.Ink)
	}
}
