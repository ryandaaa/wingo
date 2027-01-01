package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
)

// The current-folder filter stays instant. Recursive search is an explicit
// action and uses a read-only result surface, never stale file selections.
func (c *canvas) folderFindOffer(r model.Rect) float64 {
	if !c.s.FolderFindAvailable() || r.H < 75 {
		return 0
	}
	c.button(model.Rect{X: r.X, Y: r.Y + 4, W: min(175., r.W), H: 32}, "folderfind:begin", "Search subfolders", "search", c.p.Active)
	return 42
}
func (c *canvas) folderFindToolbar(r model.Rect) {
	view := c.s.FolderFind
	bw := min(116., r.W*.38)
	label := fmt.Sprintf("%d matches", len(view.Rows))
	btn := "Back to folder"
	if view.Loading {
		label = fmt.Sprintf("Searching… %d names", view.Indexed)
		btn = "Cancel"
	} else if view.Error != "" {
		label = view.Error
	} else if view.Partial {
		label += " (limited)"
	}
	if len(view.Rows) == 1 && !view.Loading && view.Error == "" {
		label = "1 match"
		if view.Partial {
			label += " (limited)"
		}
	}
	c.txt(c.ellipsis(label, r.W-bw-12, 14, 620), r.X+5, r.Y+25, 14, 620, c.p.Ink)
	c.button(model.Rect{X: r.Right() - bw, Y: r.Y, W: bw, H: 38}, "folderfind:close", c.ellipsis(btn, bw-12, 13, 620), "", c.p.Chrome)
}
func (c *canvas) folderFindResults(r model.Rect) {
	view := c.s.FolderFind
	y := r.Y + 5
	if view.Loading || view.Error != "" {
		return
	}
	if len(view.Rows) == 0 {
		title := "No matching names in this folder"
		if view.Partial {
			title = "No matches in the indexed portion"
		}
		c.emptyFilesCenter(r, filesEmptySpec{Title: title, Icon: "search"})
		return
	}
	rowH := 47.
	maxRows := max(0, int((r.Bottom()-y)/rowH))
	if maxRows < 1 {
		return
	}
	limit := max(0, len(view.Rows)-maxRows)
	start := min(c.s.Explorer.Tab().Current.Scroll, limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: r.X, Y: y, W: r.W, H: r.Bottom() - y}, Path: view.Key.Folder, Limit: limit})
	for _, v := range view.Rows[start:min(start+maxRows, len(view.Rows))] {
		row := model.Rect{X: r.X, Y: y, W: r.W, H: rowH - 3}
		act := "folderfind:select:" + v.Path
		if view.Selected == v.Path {
			c.rr(row.X, row.Y, row.W, row.H, 10, c.p.Active)
		} else if c.s.Hover == act {
			c.rr(row.X, row.Y, row.W, row.H, 10, c.p.Soft)
		}
		if v.Directory {
			c.folder(row.X+10, row.Y+8, 26, "")
		} else {
			c.fileKindIcon(v.Name, row.X+10, row.Y+8, 26)
		}
		c.txt(c.ellipsis(v.Name, row.W-60, 13, 620), row.X+46, row.Y+17, 13, 620, c.p.Ink)
		rel, _ := filepath.Rel(view.Key.Folder, filepath.Dir(v.Path))
		if rel == "." {
			rel = "Current folder"
		}
		c.txt(c.ellipsis(filepath.ToSlash(rel), row.W-60, 11, 400), row.X+46, row.Y+33, 11, 400, c.p.Sub)
		c.hit(row, act, "Select "+v.Name)
		y += rowH
	}
}
