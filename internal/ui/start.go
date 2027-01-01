package ui

import (
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
)

func (c *canvas) searchBar(r model.Rect) {
	c.rr(r.X, r.Y, r.W, r.H, 25, c.p.Primary)
	c.icon("search", r.X+20, r.Y+(r.H-18)/2, 18, "#fcfff9")
	q := c.s.Query
	if q == "" {
		q = "Search apps and files"
	}
	if c.s.Focus == "search" {
		c.editText(c.s.Query, r.X+53, r.Y+r.H/2+5, r.W-70, 15, "#fcfff9", c.p.Active, true)
		if c.s.Query == "" {
			c.txt(c.ellipsis("Search apps and files", r.W-78, 15, 400), r.X+58, r.Y+r.H/2+5, 15, 400, blendColor("#fcfff9", c.p.Primary, .30))
		}
	} else {
		c.txt(c.ellipsis(q, r.W-70, 15, 400), r.X+53, r.Y+r.H/2+5, 15, 400, "#fcfff9")
	}
	if c.s.Focus == "search" {
		// Keep the focus indication on the outer capsule, not a second
		// rectangular text field inside it.
		ring := c.p.Pop
		if c.s.EffectiveAccent() == "#185243" && !c.s.Dark {
			ring = "#cdf28e"
		}
		c.stroke(r.X+1, r.Y+1, r.W-2, r.H-2, (r.H-2)/2, ring)
	}
	c.hit(r, "focus:search", "Search apps and files")
}
func (c *canvas) start() {
	q := c.s.Query
	all := c.s.Panel == "All apps"
	recentAll := c.s.Panel == "Recent"
	h := 630.
	rows := c.s.SearchRows()
	calc, calcOK := model.SearchCalculation(q)
	choice := c.s.SearchSelection(rows, calcOK)
	if c.s.Panel == "Start" && q == "" && len(c.s.Recent) == 0 {
		h = 530
	}
	if c.s.Panel == "Search" || q != "" {
		h = max(570., 180+min(9., float64(len(rows)))*42)
		if c.s.AppsLoading {
			h += 24
		}
		if c.s.NativeMode && (c.s.Explorer.ReadOnly || c.s.IndexLoading || c.s.IndexStatus != "") {
			h += 40
			if c.s.IndexStatus != "" && !c.s.IndexLoading {
				h += 24
			}
		}
		if c.s.FileSearchPending() || model.IsContentSearch(q) {
			h += 24
			if c.s.FileSearchPending() && model.IsContentSearch(q) {
				h += 38
			}
		}
		if calcOK {
			h += 46
		}
	}
	r := c.panelRect(true, 592, h)
	c.panel(r)
	pad := 24.
	if r.W < 440 {
		pad = 14
	}
	x, y := r.X+pad, r.Y+19
	w := r.W - 2*pad
	tiny := r.H < 320
	searchH := 55.
	if tiny {
		searchH = 44
		y = r.Y + 12
	}
	footerTop := r.Bottom() - 55
	if r.H < 175 {
		footerTop = r.Bottom() - 7
	}
	if all || recentAll {
		c.button(model.Rect{X: x, Y: y, W: 44, H: searchH - 9}, "panel:Start", "", "arrow-left", c.p.Active)
		c.searchBar(model.Rect{X: x + 52, Y: y, W: w - 52, H: searchH - 9})
	} else {
		c.searchBar(model.Rect{X: x, Y: y, W: w, H: searchH})
	}
	y += searchH + 15
	if c.s.AppsLoading && (all || q != "" || c.s.Panel == "Search") && y+22 <= footerTop {
		c.txt("Finding installed apps…", x+8, y+15, 12, 400, c.p.Sub)
		y += 24
	}
	if footerTop-y < 24 {
		return
	}
	if q != "" || c.s.Panel == "Search" {
		if calcOK && y+40 <= footerTop {
			fill := c.p.Paper
			if choice == model.SearchCalcAction {
				fill = c.p.Active
			}
			c.rowButton(model.Rect{X: x, Y: y, W: w, H: 40}, model.SearchCalcAction, "= "+calc, "calculator", fill)
			y += 46
		}
		if c.s.IndexLoading && y+32 <= footerTop {
			label := fmt.Sprintf("Indexing… %d names", c.s.IndexProgress.Indexed)
			if c.s.IndexGlobal {
				label = fmt.Sprintf("Reading local drives… %d names", c.s.IndexProgress.Indexed)
				if c.s.IndexRefreshing {
					label = "Refreshing NTFS journal…"
				}
			}
			if c.s.IndexCancelRequested {
				label = "Canceling index…"
			}
			maxLabel := w - 94
			if c.s.IndexCancelRequested {
				maxLabel = w - 16
			}
			c.txt(c.ellipsis(label, maxLabel, 13, 400), x+8, y+22, 13, 400, c.p.Sub)
			if !c.s.IndexCancelRequested {
				c.button(model.Rect{X: x + w - 77, Y: y, W: 77, H: 30}, "index:cancel", "Cancel", "", "")
			}
			y += 36
		} else if c.s.NativeMode && (c.s.Explorer.ReadOnly || c.s.IndexStatus != "") && y+35 <= footerTop {
			if c.s.Index.Finished.IsZero() {
				label := "Index selected folder"
				if c.s.IndexStatus != "" {
					label = "Rebuild index"
				}
				if c.s.IndexStatus != "" {
					c.txt(c.ellipsis(c.s.IndexStatus, w-10, 12, 400), x+4, y+15, 12, 400, c.p.Sub)
					y += 21
				}
				if y+34 <= footerTop {
					if c.s.Explorer.ReadOnly && w >= 340 {
						half := (w - 6) / 2
						c.bloomAction(model.Rect{X: x, Y: y, W: half, H: 34}, "index:build", "Index folder", "folder-open", c.p.Paper, c.p.Ink)
						c.bloomAction(model.Rect{X: x + half + 6, Y: y, W: half, H: 34}, "index:volumes", "Index local drives", "hard-drive", c.p.Active, c.p.Ink)
					} else {
						c.button(model.Rect{X: x, Y: y, W: w, H: 34}, "index:build", label, "folder-open", c.p.Active)
					}
					y += 40
				}
			} else {
				label := fmt.Sprintf("%d names indexed", len(c.s.Index.Entries))
				if c.s.Index.Global() {
					label = fmt.Sprintf("%d %s, %d names", len(c.s.Index.Volumes), map[bool]string{true: "drive", false: "drives"}[len(c.s.Index.Volumes) == 1], len(c.s.Index.Entries))
					for _, v := range c.s.Index.Volumes {
						if v.Message != "" {
							label = "Journal changed; rebuild needed"
							break
						}
					}
				}
				if c.s.Index.Partial || c.s.Index.Skipped > 0 {
					label += " (partial)"
				}
				maxLabel := w - 103
				if c.s.Explorer.ReadOnly && w >= 340 {
					maxLabel = w - 186
					other, otherLabel := "index:volumes", "Drives"
					if c.s.Index.Global() {
						other, otherLabel = "index:build", "Folder"
					}
					c.bloomAction(model.Rect{X: x + w - 164, Y: y, W: 74, H: 30}, other, otherLabel, "", c.p.Paper, c.p.Ink)
				}
				c.txt(c.ellipsis(label, maxLabel, 12, 400), x+8, y+22, 12, 400, c.p.Sub)
				act := "index:build"
				if c.s.Index.Global() {
					act = "index:volumes"
				}
				c.bloomAction(model.Rect{X: x + w - 87, Y: y, W: 87, H: 30}, act, "Rebuild", "", c.p.Soft, c.p.Ink)
				y += 36
			}
		}
		if c.s.NativeMode && c.s.Explorer.ReadOnly && !c.s.IndexLoading && y+31 <= footerTop {
			c.button(model.Rect{X: x, Y: y, W: w, H: 28}, "index:exclusions", "Search exclusions", "sliders-horizontal", c.p.Paper)
			y += 32
		}
		if c.s.FileSearchPending() && model.IsContentSearch(q) && y+60 <= footerTop {
			p := c.s.ContentProgressCurrent()
			c.rr(x, y, w, 57, 16, c.p.Paper)
			c.icon("search", x+14, y+16, 25, c.p.Sub)
			c.opticalText("Reading file contents", x+51, y+19, 14, 650, c.p.Ink)
			c.opticalText(fmt.Sprintf("%d checked, %d matches", p.Scanned, p.Matched), x+51, y+40, 12, 400, c.p.Sub)
			if w >= 300 {
				c.bloomAction(model.Rect{X: x + w - 93, Y: y + 11, W: 82, H: 35}, "clear:search", "Cancel", "", c.p.Soft, c.p.Ink)
			}
			y += 65
		} else if (c.s.FileSearchPending() || model.IsContentSearch(q)) && y+24 <= footerTop {
			label := "Searching indexed files…"
			if model.IsContentSearch(q) {
				p := c.s.ContentProgressCurrent()
				if _, err := model.ParseContentQuery(q); err != nil {
					label = err.Error()
				} else if p.Message != "" {
					label = p.Message
				} else if c.s.Index.Finished.IsZero() {
					label = "Index a folder or drive before content search"
				} else if c.s.FileSearchPending() {
					label = fmt.Sprintf("Reading contents… %d files checked, %d matches", p.Scanned, p.Matched)
				} else {
					label = fmt.Sprintf("%d checked, %d matches", p.Scanned, p.Matched)
					if p.Partial {
						label += fmt.Sprintf(", %d skipped (bounded scan)", p.Skipped)
					}
				}
			}
			c.txt(c.ellipsis(label, w-16, 12, 400), x+8, y+15, 12, 400, c.p.Sub)
			y += 24
		}
		if y+24 > footerTop {
			// No room for results on the smallest screen.
		} else if q == "" {
			c.txt("Type to find apps", x+8, y+20, 14, 400, c.p.Sub)
		} else if len(rows) == 0 && (c.s.AppsLoading || c.s.IndexLoading || c.s.FileSearchPending()) {
			// Do not claim an empty match while native discovery is pending.
		} else if len(rows) == 0 && !calcOK {
			c.icon("search", x+8, y+3, 22, c.p.Sub)
			label := "No matching apps or files"
			if model.IsContentSearch(q) {
				label = "No content matches"
			}
			if !model.IsContentSearch(q) && c.s.NativeMode && (c.s.Explorer.ReadOnly || c.s.IndexStatus != "") && c.s.Index.Finished.IsZero() {
				label = "No matching apps"
			}
			c.txt(label, x+39, y+20, 13, 400, c.p.Sub)
			if w >= 380 && y+34 <= footerTop {
				c.button(model.Rect{X: x + w - 118, Y: y - 3, W: 118, H: 34}, "clear:search", "Clear search", "", c.p.Active)
			} else if y+67 <= footerTop {
				c.button(model.Rect{X: x + 5, Y: y + 30, W: 118, H: 32}, "clear:search", "Clear search", "", c.p.Active)
			}
		} else {
			n := len(rows)
			visible := max(1, min(9, int((footerTop-y)/42)))
			limit := max(0, n-visible)
			start := min(c.s.PanelScroll, limit)
			area := model.Rect{X: x, Y: y, W: w, H: max(0, footerTop-y)}
			c.scrolls = append(c.scrolls, ScrollRegion{area, "@panel", limit})
			if limit > 0 {
				c.panelScrollbar(area, start, limit, visible, "")
				w -= 20
			}
			for i := start; i < n && i < start+visible; i++ {
				if y+40 > footerTop {
					break
				}
				row := rows[i]
				a, act := row.App, row.Action
				finish := c.beginPress(model.Rect{X: x, Y: y, W: w, H: 40}, act)
				if c.s.Focus == "search" && act == choice {
					c.rr(x, y, w, 40, 13, c.p.Active)
				}
				if row.File {
					c.icon(a.Icon, x+14, y+9, 23, c.p.Sub)
					c.txt(c.ellipsis(a.Name, w-60, 13, 620), x+49, y+16, 13, 620, c.p.Ink)
					parent, err := filepath.Rel(c.s.Explorer.Root, filepath.Dir(a.Path))
					if err != nil || parent == "." {
						parent = "Selected folder"
					}
					c.txt(c.ellipsis(filepath.ToSlash(parent), w-60, 11, 400), x+49, y+31, 11, 400, c.p.Sub)
				} else {
					c.appTile(a, x+8, y+4, 30)
					c.txt(c.ellipsis(a.PresentationName(), w-60, 14, 620), x+49, y+25, 14, 620, c.p.Ink)
				}
				finish()
				label := a.Name
				if !row.File {
					label = a.PresentationName()
				}
				c.hit(model.Rect{X: x, Y: y, W: w, H: 40}, act, label)
				y += 42
			}

		}
	} else if recentAll {
		c.txt("Recent", x, y+20, 18, 750, c.p.Ink)
		y += 31
		visible := max(1, int((footerTop-y)/42))
		limit := max(0, len(c.s.Recent)-visible)
		start := min(c.s.PanelScroll, limit)
		area := model.Rect{X: x, Y: y, W: w, H: max(0, footerTop-y)}
		c.scrolls = append(c.scrolls, ScrollRegion{area, "@panel", limit})
		if limit > 0 {
			c.panelScrollbar(area, start, limit, visible, "")
			w -= 20
		}
		for _, p := range c.s.Recent[start:] {
			if y+38 > footerTop {
				break
			}
			c.rowButton(model.Rect{X: x, Y: y, W: w, H: 38}, c.s.RecentAction(p), filepath.Base(p), model.FileKindIcon(p), c.p.Paper)
			y += 42
		}
	} else if all {
		a := model.SortedLauncherApps(c.s.Apps)
		area := model.Rect{X: x, Y: y, W: w, H: max(0, footerTop-y)}
		limit := model.AppListPixelLimit(a, area.H)
		start := max(0, min(c.s.PanelScroll, limit))
		c.scrolls = append(c.scrolls, ScrollRegion{area, "@all-apps", limit})
		if limit > 0 {
			w -= 20
		}
		view := model.Rect{X: x, Y: y, W: w, H: area.H}
		letter := ""
		c.clipViewport(view, func() {
			yy := area.Y - float64(start)
			prev := ""
			for _, v := range a {
				ch := model.AppSection(v.Name)
				if ch != prev {
					if yy+22 > area.Y && yy < area.Bottom() {
						c.txt(ch, x+12, yy+15, 14, 750, c.p.Ink)
					}
					yy += 22
					prev = ch
				}
				if yy >= area.Bottom() {
					break
				}
				if yy+39 > area.Y {
					if letter == "" {
						letter = ch
					}
					q := model.Rect{X: x, Y: yy, W: w, H: 38}
					finish := c.beginPress(q, "app:"+v.Name)
					c.appTile(v, x+8, yy+3, 31)
					c.txt(c.ellipsis(v.PresentationName(), w-60, 14, 400), x+52, yy+23, 14, 400, c.p.Ink)
					finish()
					c.hit(q, "app:"+v.Name, v.PresentationName())
				}
				yy += 39
			}
		})
		if limit > 0 {
			if !c.s.PanelScrollIndicator {
				letter = ""
			}
			c.panelScrollbar(area, start, limit, max(1, int(area.H)), letter)
		}
	} else {
		if y+29 <= footerTop {
			c.txt("Pinned", x, y+21, 18, 750, c.p.Ink)
			bx := x + w - 110
			bw := 110.
			finishApps := c.beginPress(model.Rect{X: bx, Y: y - 1, W: bw, H: 34}, "panel:All apps")
			c.rr(bx, y-1, bw, 34, 17, c.p.Active)
			c.txt("All apps", bx+15, y+21, 14, 620, c.p.Ink)
			c.icon("chevron-right", bx+bw-29, y+8, 16, c.p.Ink)
			finishApps()
			c.hit(model.Rect{X: bx, Y: y - 1, W: bw, H: 34}, "panel:All apps", "All apps")
			y += 51
			if tiny {
				y -= 13
			}
			cols := 6
			if w < 460 {
				cols = max(3, int(w/77))
			}
			cell := w / float64(cols)
			rowH, iconSize := 88., 42.
			available := max(0., footerTop-y)
			if available < 176 {
				rowH = 68
				iconSize = 34
			}
			if cell < 65 {
				iconSize = min(iconSize, 32)
			}
			n := len(c.s.Pinned)
			requiredRows := max(1, (min(n, 12)+cols-1)/cols)
			recentCount := min(4, len(c.s.Recent))
			recentH := 36. + float64((recentCount+1)/2)*47
			showRecent := recentCount > 0 && float64(requiredRows)*rowH+recentH <= available
			gridAvailable := available
			if showRecent {
				gridAvailable -= recentH
			}
			visibleRows := max(0, int(gridAvailable/rowH))
			visible := visibleRows * cols
			if visible > 0 && n > 0 {
				limit := max(0, n-visible)
				start := min(c.s.PanelScroll, limit)
				area := model.Rect{X: x, Y: y, W: w, H: float64(visibleRows) * rowH}
				c.scrolls = append(c.scrolls, ScrollRegion{area, "@panel", limit})
				if limit > 0 {
					c.panelScrollbar(area, start, limit, visible, "")
					cell = (w - 20) / float64(cols)
				}
				for i := start; i < min(n, start+visible); i++ {
					idx := i - start
					a := c.s.App(c.s.Pinned[i])
					xx := x + float64(idx%cols)*cell
					yy := y + float64(idx/cols)*rowH
					rr := model.Rect{X: xx + 2, Y: yy - 3, W: cell - 4, H: rowH - 6}
					act := "app:" + a.Name
					finish := c.beginPress(rr, act)
					if h := c.hoverLevel(act); h > 0 {
						c.rr(rr.X, rr.Y, rr.W, rr.H, 18, blendColor(c.p.Chrome, c.p.Soft, h))
					}
					c.appTile(a, xx+(cell-iconSize)/2, yy, iconSize)
					c.center(c.ellipsis(a.PresentationName(), cell-8, 12, 400), xx+cell/2, yy+iconSize+15, 12, 400, c.p.Ink)
					finish()
					c.hit(rr, act, a.PresentationName())
				}
				used := min(visibleRows, (min(n-start, visible)+cols-1)/cols)
				y += float64(used)*rowH + 6
			}
			if showRecent && y+recentH <= footerTop+6 {
				c.txt("Recent", x, y+19, 18, 750, c.p.Ink)
				if len(c.s.Recent) > 4 {
					bx := x + w - 90
					finishRecent := c.beginPress(model.Rect{X: bx, Y: y - 2, W: 90, H: 34}, "panel:Recent")
					c.rr(bx, y-2, 90, 34, 17, c.p.Active)
					c.txt("More", bx+16, y+20, 13, 620, c.p.Ink)
					c.icon("chevron-right", bx+63, y+7, 15, c.p.Ink)
					finishRecent()
					c.hit(model.Rect{X: bx, Y: y - 2, W: 90, H: 34}, "panel:Recent", "More recent files")
				}
				for i, p := range c.s.Recent[:recentCount] {
					xx := x + float64(i%2)*w/2
					yy := y + 32 + float64(i/2)*47
					rr := model.Rect{X: xx, Y: yy, W: w/2 - 4, H: 43}
					finish := c.beginPress(rr, c.s.RecentAction(p))
					tl, tr, br, bl := 6., 6., 6., 6.
					if i == 0 {
						tl = 21
					}
					if i == 1 {
						tr = 21
					}
					if i == recentCount-1 && i%2 == 0 {
						tr, br = 21, 21
					}
					if i >= recentCount-2 {
						if i%2 == 0 {
							bl = 21
						} else {
							br = 21
						}
					}
					c.roundCorners(rr, tl, tr, br, bl, c.p.Paper)
					c.fileKindIcon(filepath.Base(p), xx+12, yy+13, 18)
					c.txt(c.ellipsis(filepath.Base(p), w/2-55, 13, 400), xx+40, yy+27, 13, 400, c.p.Ink)
					finish()
					c.hit(rr, c.s.RecentAction(p), "Open recent")
				}
			}
		}
	}
	if r.H < 175 {
		return
	}

	c.icon("user-round", x+5, r.Bottom()-40, 21, c.p.Ink)
	c.txt(c.ellipsis("Local profile", w-105, 13, 620), x+34, r.Bottom()-25, 13, 620, c.p.Ink)
	// The lavender fill stays light in both themes. Keep its glyph dark
	// rather than inheriting the low-contrast white dark-theme text color.
	powerInk := c.p.Ink
	if c.s.Dark {
		c.p.Ink = "#302346"
	}
	c.button(model.Rect{X: r.Right() - 76, Y: r.Bottom() - 51, W: 52, H: 40}, "panel:Power", "", "power", c.p.Pink)
	c.p.Ink = powerInk
}

func (c *canvas) panelScrollbar(area model.Rect, index, limit, visible int, letter string) {
	if limit <= 0 || area.H < 30 {
		return
	}
	track := model.Rect{X: area.Right() - 16, Y: area.Y + 2, W: 16, H: area.H - 4}
	thumb := model.PanelScrollbarThumb(track, index, limit, visible)
	active := c.s.PanelScrollIndicator || c.s.Hover == "panel-scroll:thumb" || c.s.Hover == "panel-scroll:track"
	c.rr(track.X+5, track.Y, 6, track.H, 3, c.p.Soft)
	width := 7.
	if active {
		width = 11
	}
	col := c.p.Sub
	if active {
		col = c.p.Pop
	}
	c.rr(thumb.X+(thumb.W-width)/2, thumb.Y, width, thumb.H, width/2, col)
	c.hit(track, "panel-scroll:track", "Scroll apps")
	c.hit(thumb, "panel-scroll:thumb", "Drag scrollbar")
	if letter != "" {
		size := 54.
		cy := max(area.Y+size/2, min(area.Bottom()-size/2, thumb.Y+thumb.H/2))
		x := track.X - size - 10
		c.rr(x, cy-size/2, size, size, 20, c.p.Primary)
		c.opticalCentered(letter, x+size/2, cy, 29, 750, "#fcfff9")
	}
}
