package ui

import "github.com/ryandaaa/wingo/internal/model"

// The file-operation strip only appears in an actual edit window after an
// operation was started. It respects the approved Explorer layout otherwise.
func (c *canvas) fileJob(r model.Rect) float64 {
	v := c.s.FileJob
	if !v.Visible || r.W < 155 || r.H < 82 {
		return 0
	}
	h := 74.
	c.rr(r.X, r.Y, r.W, h, 13, c.p.Chrome)
	labelWidth := r.W - 105
	if !v.Active {
		labelWidth = r.W - 52
	}
	if v.Active && (!v.Tracking || v.CancelRequested) {
		labelWidth = r.W - 25
	}
	c.txt(c.ellipsis(v.Title(), labelWidth, 14, 620), r.X+12, r.Y+22, 14, 620, c.p.Ink)
	c.txt(c.ellipsis(v.Summary(), labelWidth, 11, 400), r.X+12, r.Y+42, 11, 400, c.p.Sub)
	if v.Active && v.Tracking && !v.CancelRequested {
		c.button(model.Rect{X: r.Right() - 87, Y: r.Y + 10, W: 77, H: 34}, "job:cancel", "Cancel", "", c.p.Paper)
	} else if !v.Active {
		c.button(model.Rect{X: r.Right() - 40, Y: r.Y + 8, W: 32, H: 32}, "job:dismiss", "", "x", "")
	}
	if v.Active && v.WorkTotal > 0 {
		width := r.W - 24
		c.rr(r.X+12, r.Y+56, width, 6, 3, c.p.Soft)
		fraction := float64(v.WorkDone) / float64(v.WorkTotal)
		if fraction > 0 {
			c.rr(r.X+12, r.Y+56, width*fraction, 6, 3, c.p.Primary)
		}
	} else if v.Active {
		status := "Waiting for Windows…"
		if v.Op == "batch-rename" {
			status = "Checking source and destination names…"
		}
		c.txt(c.ellipsis(status, r.W-24, 11, 400), r.X+12, r.Y+62, 11, 400, c.p.Sub)
	} else if v.Error != "" && v.Tracking {
		c.txt(c.ellipsis(v.Error, r.W-24, 11, 400), r.X+12, r.Y+62, 11, 400, c.p.Sub)
	}
	return h + 8
}
