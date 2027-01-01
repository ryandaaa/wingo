package ui

import (
	"errors"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"path/filepath"
	"strings"
)

func (c *canvas) windowRect() model.Rect { return c.s.PreviewWindowRect(c.w, c.h) }
func (c *canvas) previewTitleHit(r model.Rect) {
	if c.s.Surface == model.SurfacePreview {
		c.hit(model.Rect{X: r.X, Y: r.Y, W: r.W, H: 44}, "preview:move", "Move window")
	}
}

func (c *canvas) explorer() {
	// The final Files reference has its own neutral dark surfaces, while the
	// surrounding stock-approved Bloom shell palette remains unchanged.
	previousPalette := c.p
	defer func() { c.p = previousPalette }()
	if c.s.Dark {
		c.p.Chrome = "#2c2d30"
		c.p.Paper = "#202124"
		c.p.Ink = "#f4f4f6"
		c.p.Sub = "#c0c1c7"
		c.p.Soft = "#36373b"
		if c.s.EffectiveAccent() == "" || c.s.EffectiveAccent() == "#185243" {
			c.p.Primary = "#56565e"
			c.p.Active = "#49494f"
		}
	}
	r := c.windowRect()
	c.appFrame(r, 24, c.p.Chrome)
	c.hit(r, "noop", "Files")
	c.previewTitleHit(r)
	ex := &c.s.Explorer
	t := ex.Tab()
	railW := c.s.FilesTabRailWidth(r.W)
	availableWorkW := r.W - railW - c.s.EffectiveFilesSidebar(r.W) - 9
	compactInspector := availableWorkW < 600 || r.H < 480 || ex.ColumnDetailPage() || (ex.ColumnDepth() == 2 && availableWorkW < 720)
	if compactInspector && ex.DetailsVisible() && !c.s.FolderFindActive() {
		c.compactFilesInspector(r)
		return
	}
	top := r.Y + 9
	if !c.s.IndependentWindow() {
		c.previewWindowControls(r, top)
		top += 49
	}
	x, y := r.X+8, top
	bodyY := top + 48
	c.filesTabRail(model.Rect{X: r.X, Y: bodyY, W: railW, H: r.Bottom() - 28 - bodyY}, r.W >= 640)
	for i, a := range []struct{ act, icon string }{{"sidebar:toggle", "menu"}, {"back", "arrow-left"}, {"forward", "arrow-right"}, {"up", "arrow-up"}, {"refresh", "refresh-cw"}} {
		c.button(model.Rect{X: x + float64(i)*36, Y: y, W: 36, H: 38}, a.act, "", a.icon, "")
	}
	addrX := x + 187
	addrW := r.Right() - addrX - min(352., max(280., r.W*.30))
	if addrW < 140 {
		addrW = max(100, r.Right()-addrX-160)
	}
	c.rr(addrX, y, addrW, 37, 20, c.p.Paper)
	c.icon("monitor", addrX+14, y+9, 19, c.p.Ink)
	c.icon("chevron-right", addrX+38, y+12, 13, c.p.Sub)
	path := ex.DisplayName()
	if t.Current.Path != "" && t.Special != "Gallery" {
		if rel, err := filepath.Rel(ex.Root, t.Current.Path); err == nil && rel != "." {
			path = strings.ReplaceAll(rel, string(filepath.Separator), "  ›  ")
		}
	}
	if c.s.Focus == "address" {
		c.editText(c.s.Query, addrX+60, c.opticalBaseline(y+18.5, 13, 400), addrW-71, 13, c.p.Ink, c.p.Active, true)
	} else {
		c.pathCrumbs(path, addrX+60, y+18.5, addrW-72)
	}
	c.hit(model.Rect{X: addrX, Y: y, W: addrW, H: 37}, "focus:address", "Address")
	searchX := addrX + addrW + 7
	searchW := r.Right() - searchX - 13
	c.rr(searchX, y, searchW, 37, 20, c.p.Paper)
	c.icon("search", searchX+12, y+9, 19, c.p.Sub)
	q := "Search " + ex.DisplayName()
	if t.Query != "" {
		q = t.Query
	}
	homeQuery := t.Current.Path == "" && t.Special == "" && ex.NamespaceKey() == "" && strings.TrimSpace(t.Query) != ""
	showHomeClear := false
	if homeQuery {
		p, recent := c.s.HomeItems()
		showHomeClear = len(p)+len(recent) > 0
	}
	searchTextW := searchW - 46
	if showHomeClear {
		searchTextW -= 27
	}
	if c.s.Focus == "file" {
		c.editText(t.Query, searchX+37, c.opticalBaseline(y+18.5, 13, 400), searchTextW, 13, c.p.Ink, c.p.Active, true)
	} else {
		c.opticalText(c.ellipsis(q, searchTextW, 13, 400), searchX+37, y+18.5, 13, 400, c.p.Sub)
	}
	c.hit(model.Rect{X: searchX, Y: y, W: searchW, H: 37}, "focus:file", "Search folder")
	if showHomeClear {
		c.button(model.Rect{X: searchX + searchW - 31, Y: y + 3, W: 27, H: 31}, "clear:file", "", "x", "")
	}
	fullSideW := c.s.FilesSidebarOpenWidth(r.W)
	sideProgress := 1.
	if c.s.FilesSidebarHidden {
		sideProgress = 0
	}
	if c.s.Motion.SidebarReady && !c.s.ReducedMotion {
		sideProgress = c.s.Motion.SidebarProgress
	}
	sideW := 10 + (fullSideW-10)*sideProgress
	sidePad := 12.
	sideX := r.X + railW
	xx, yy := sideX+12, bodyY+14
	type sideItem struct{ name, icon, action, path string }
	var side []sideItem
	if ex.ReadOnly {
		side = []sideItem{{"Home", "home", "jump:", ""}}
		for _, v := range c.s.Places {
			if v.Name == "Pictures" && !v.Outside {
				side = append(side, sideItem{"Gallery", "image", "gallery:" + v.Path, "#gallery"})
				break
			}
		}
		side = append(side, sideItem{"This PC", "monitor", "thispc", "#drives"})
		if len(c.s.Places) == 0 {
			side = append(side, sideItem{"Selected folder", "folder-open", "jump:" + ex.Root, ex.Root})
		}
		for _, v := range c.s.Places {
			a := "jump:" + v.Path
			if v.Outside {
				a = "external-folder:" + v.Path
			}
			side = append(side, sideItem{v.Name, v.Icon, a, v.Path})
		}
		side = append(side, sideItem{"Portable devices", "hard-drive", "namespace:" + model.PortableNamespace, "#portable"}, sideItem{"Network", "network", "namespace:" + model.NetworkNamespace, "#network"}, sideItem{"Recycle Bin", "trash-2", "namespace:" + model.RecycleNamespace, "#bin"})
	} else {
		side = []sideItem{{"Home", "home", "jump:", ""}, {"Gallery", "image", "gallery:" + filepath.Join(ex.Root, "Pictures"), "#gallery"}, {"This PC", "monitor", "jump:" + ex.Root, ex.Root}}
		for _, v := range []struct{ name, icon string }{{"Desktop", "monitor"}, {"Downloads", "download"}, {"Documents", "file-text"}, {"Pictures", "image"}, {"Music", "music"}, {"Videos", "video"}} {
			p := filepath.Join(ex.Root, v.name)
			side = append(side, sideItem{v.name, v.icon, "jump:" + p, p})
		}
		// The reference has the Network route in this position. Sandbox
		// never silently enumerates the user's actual network.
		side = append(side, sideItem{"Network", "network", "sandbox:network", "#network"}, sideItem{"Recycle Bin", "trash-2", "jump:" + filepath.Join(ex.Root, "Recycle Bin"), filepath.Join(ex.Root, "Recycle Bin")})
	}
	// Explicit pins are a quiet group directly under the primary routes.
	// Move duplicates from fixed locations instead of showing them twice.
	pins := c.s.VisibleFolderPins()
	if len(pins) > 0 && len(side) >= 3 {
		pinned := make([]sideItem, 0, len(pins))
		for _, p := range pins {
			name := model.FolderPinLabel(p)
			for i := 3; i < len(side); i++ {
				if model.SameFolderPin(side[i].path, p) {
					name = side[i].name
					side = append(side[:i], side[i+1:]...)
					break
				}
			}
			icon := "folder-open"
			if _, ok := model.NetworkFolderPin(p); ok {
				icon = "network"
			}
			pinned = append(pinned, sideItem{name, icon, "folderpin:open:" + p, p})
		}
		merged := append([]sideItem{}, side[:3]...)
		merged = append(merged, pinned...)
		side = append(merged, side[3:]...)
	}
	if sideProgress > .01 {
		renderSidebar := func() {
			bodyH := max(1., r.Bottom()-20-yy)
			visible := max(1, int((bodyH-44)/43))
			limit := max(0, len(side)-visible)
			start := min(c.s.FilesSidebarScroll, limit)
			c.scrolls = append(c.scrolls, ScrollRegion{Rect: model.Rect{X: sideX, Y: yy, W: fullSideW - 5, H: bodyH}, Path: "@files-sidebar", Limit: limit})
			for i := start; i < len(side); i++ {
				v := side[i]
				if (i == 3 || v.name == "Network") && i != start {
					c.line(sideX+sidePad+8, yy+3, sideX+fullSideW-sidePad-8, yy+3, c.p.Soft)
					yy += 22
				}
				if yy+39 > r.Bottom()-20 {
					break
				}
				fill := ""
				if (model.PortableNamespaceKey(t.Special) && v.path == "#portable") || (t.Special == model.RecycleNamespace && v.path == "#bin") || ((t.Special == model.NetworkNamespace || strings.HasPrefix(t.Special, model.NetworkServerPrefix)) && v.path == "#network") || (t.Special == "Gallery" && v.path == "#gallery") || (t.Special == "Drives" && v.path == "#drives") || (t.Special == "" && (v.path == t.Current.Path || v.path != "" && t.Current.Path != "" && model.SameFolderPin(v.path, t.Current.Path))) {
					fill = c.p.Active
				}
				c.rowButton(model.Rect{X: xx, Y: yy, W: fullSideW - 2*sidePad, H: 41}, v.action, v.name, v.icon, fill)
				yy += 43
			}
		}
		if sideProgress < .98 {
			beforeHits, beforeScrolls := len(c.hits), len(c.scrolls)
			c.clipViewport(model.Rect{X: sideX, Y: bodyY, W: sideW, H: r.Bottom() - 28 - bodyY}, renderSidebar)
			c.hits = c.hits[:beforeHits]
			c.scrolls = c.scrolls[:beforeScrolls]
		} else {
			renderSidebar()
		}
	}
	work := model.Rect{X: sideX + sideW, Y: bodyY, W: r.W - railW - sideW - 9, H: r.Bottom() - 28 - bodyY}
	detailProgress := 0.
	if ex.DetailsVisible() {
		detailProgress = 1
	}
	if c.s.Motion.DetailReady && !c.s.ReducedMotion {
		detailProgress = c.s.Motion.DetailProgress
	}
	if compactInspector || ex.ColumnDepth() >= 3 {
		detailProgress = 0
	}
	detailSpace := min(302., work.W*.34) + 6
	work.W -= detailSpace * detailProgress
	c.roundCorners(work, 29, 8, 29, 29, c.p.Paper)
	c.hit(work, "noop", "Files content")

	wx, wy := work.X+22, work.Y+15
	compactHome := t.Current.Path == "" && t.Special == "" && ex.NamespaceKey() == "" && !c.s.FolderFindActive() && (work.W < 495 || homeQuery)
	toolWidth := 210.
	if work.W < 495 {
		toolWidth = 142
	}
	if !compactHome && ex.CanEdit() && !c.s.FileJob.Active {
		c.bloomAction(model.Rect{X: wx, Y: wy, W: 95, H: 40}, "newfolder", "New", "plus", c.p.Primary, "#fcfff9")
		selected := len(ex.SelectedPaths())
		for i, a := range []struct{ act, icon string }{{"fileop:cut", "scissors"}, {"fileop:copy", "copy"}, {"fileop:paste", "clipboard"}, {"fileop:rename", "text-cursor-input"}, {"fileop:delete", "trash-2"}} {
			if wx+110+float64(i)*39+39 > work.Right()-toolWidth {
				break
			}
			q := model.Rect{X: wx + 108 + float64(i)*39, Y: wy, W: 38, H: 40}
			// Paste may use an external Windows clipboard. Other actions
			// have no target until a visible row is explicitly selected.
			disabled := a.act != "fileop:paste" && selected == 0 || a.act == "fileop:rename" && selected != 1 && !c.s.CanBatchRename()
			if disabled {
				c.icon(a.icon, q.X+(q.W-18)/2, q.Y+(q.H-18)/2, 18, blendColor(c.p.Ink, c.p.Paper, .65))
				continue
			}
			c.button(q, a.act, "", a.icon, "")
		}
	} else if !compactHome && ex.CanEnableLiveEdit() && !c.s.FileJob.Active {
		// Safe default reads real files. Make the explicit scoped edit
		// handoff visible instead of hiding it in an obscure right click.
		space := work.Right() - toolWidth - wx
		if space >= 38 {
			bw := min(134., space)
			label := "Edit folder…"
			if bw < 112 {
				bw = 38
				label = ""
			}
			q := model.Rect{X: wx, Y: wy, W: bw, H: 40}
			c.bloomAction(q, "live-edit:enable", label, "pen-line", c.p.Soft, c.p.Ink)
			if label == "" {
				c.hit(q, "live-edit:enable", "Open editable folder")
			}
			if len(ex.SelectedPaths()) > 0 && space >= bw+44 {
				c.button(model.Rect{X: wx + bw + 6, Y: wy, W: 38, H: 40}, "fileop:copy", "", "copy", "")
			}
		}
	}
	if ex.NamespaceKey() != "" {
		fallback := "system:network"
		title := "Windows Network"
		if ex.NamespaceKey() == model.RecycleNamespace {
			fallback = "system:recycle-bin"
			title = "Windows Recycle Bin"
		}
		width := min(176., work.W-70)
		if work.W < 315 {
			width = 40
			title = ""
		}
		if !model.PortableNamespaceKey(ex.NamespaceKey()) {
			c.button(model.Rect{X: work.Right() - 45 - width, Y: wy, W: width, H: 40}, fallback, c.ellipsis(title, width-45, 13, 400), "external-link", "")
		}
		if work.W >= 210 {
			if row, ok := ex.NamespaceEntry(t.Current.Selected); ok {
				action, label, icon := "namespace-open", "Open", "folder-open"
				if ex.NamespaceKey() == model.RecycleNamespace {
					action, label, icon = "namespace-restore", "Restore", "arrow-up"
				}
				if model.PortableNamespaceKey(ex.NamespaceKey()) && !row.Dir {
					if row.PortableCopyable {
						c.button(model.Rect{X: wx, Y: wy, W: 150, H: 40}, "namespace-copy-out", "Copy to folder", "copy", c.p.Active)
					}
				} else {
					c.button(model.Rect{X: wx, Y: wy, W: 102, H: 40}, action, label, icon, c.p.Active)
				}
			}
		}
	} else if !c.s.FolderFindActive() && !compactHome {
		if work.W >= 495 {
			c.button(model.Rect{X: work.Right() - 210, Y: wy, W: 87, H: 40}, "sort", "Sort", "arrow-down-up", "")
			c.button(model.Rect{X: work.Right() - 123, Y: wy, W: 82, H: 40}, "panel:View", "View", "columns-3", "")
		} else {
			c.button(model.Rect{X: work.Right() - 137, Y: wy, W: 45, H: 40}, "sort", "", "sort-asc", "")
			c.button(model.Rect{X: work.Right() - 88, Y: wy, W: 44, H: 40}, "panel:View", "", "columns-3", "")
		}
	}
	if !c.s.FolderFindActive() && !compactHome {
		c.button(model.Rect{X: work.Right() - 39, Y: wy, W: 36, H: 40}, "detail", "", "panel-right", "")
	} else if c.s.FolderFindActive() {
		c.folderFindToolbar(model.Rect{X: wx, Y: wy, W: work.W - 34, H: 40})
	}
	content := model.Rect{X: wx, Y: wy + 53, W: work.W - 44, H: work.H - 79}
	if compactHome {
		// Home isn't an editable folder; use the narrow viewport for actual
		// Quick access and Recent rather than disabled folder commands.
		content.Y = wy
		content.H = work.H - 26
	} else {
		c.line(wx, wy+50, work.Right()-22, wy+50, c.p.Soft)
	}
	if c.s.FilesDropTarget != "" && c.s.FilesDropTarget == t.Current.Path {
		c.stroke(content.X+1, content.Y+1, content.W-2, content.H-2, 17, map[bool]string{true: c.p.Pop, false: c.p.Primary}[c.s.Dark])
	}
	if h := c.fileJob(content); h > 0 {
		content.Y += h
		content.H = max(0, content.H-h)
	}
	if c.s.FolderFindActive() {
		c.folderFindResults(content)
	} else if ex.NamespaceKey() != "" {
		c.namespaceList(content)
	} else if t.Special == "Drives" {
		c.driveList(content)
	} else if t.Current.Path == "" {
		c.home(content)
	} else if c.bloomPicturesEmpty(content) {
		// The approved Pictures empty art belongs to the whole workspace,
		// not a cramped Miller column.
	} else if t.View == model.Columns && t.Query == "" && t.Special != "Gallery" {
		c.columns(content)
	} else {
		h := c.folderFindOffer(content)
		content.Y += h
		content.H = max(0, content.H-h)
		c.listing(content)
	}
	if detailProgress > .01 {
		dr := model.Rect{X: work.Right() + 17, Y: work.Y + 10, W: max(0, detailSpace-27), H: work.H - 20}
		clipW := max(0, min(dr.W, r.Right()-20-dr.X))
		if clipW > 0 && dr.H > 0 {
			before := len(c.hits)
			c.clipViewport(model.Rect{X: dr.X, Y: dr.Y, W: clipW, H: dr.H}, func() {
				if ex.NamespaceKey() != "" {
					c.namespaceDetails(dr)
				} else {
					c.detailsPane(dr)
				}
			})
			if detailProgress < .98 {
				c.hits = c.hits[:before]
			}
		}
	}

	if sideProgress >= .98 && !c.s.FilesSidebarHidden {
		grip := model.Rect{X: sideX + sideW - 5, Y: bodyY - 2, W: 10, H: work.H + 5}
		if c.s.Hover == "sidebar:resize" {
			c.rr(grip.X+4, grip.Y+8, 2, grip.H-16, 1, c.p.Sub)
		}
		c.hit(grip, "sidebar:resize", "Resize navigation sidebar")
	}
	if c.s.Panel == "Sort" {
		pr := model.Rect{X: work.Right() - 185, Y: wy + 43, W: 174, H: 269}
		c.rr(pr.X, pr.Y, pr.W, pr.H, 15, c.p.Chrome)
		c.hit(pr, "noop", "Sort menu")
		for i, v := range []string{"Name", "Date modified", "Type", "Size", "Ascending", "Descending", "Folders first"} {
			icon := "circle"
			if v == ex.ActiveSort() || v == "Ascending" && !ex.SortDescending() || v == "Descending" && ex.SortDescending() || v == "Folders first" && ex.FoldersFirst() {
				icon = "check"
			}
			c.rowButton(model.Rect{X: pr.X + 5, Y: pr.Y + 4 + float64(i)*37, W: pr.W - 10, H: 35}, "sort:"+v, v, icon, "")
		}
	}
	if c.s.Panel == "View" {
		pr := model.Rect{X: work.Right() - 181, Y: wy + 43, W: 160, H: 164}
		c.rr(pr.X, pr.Y, pr.W, pr.H, 15, c.p.Chrome)
		c.hit(pr, "noop", "View menu")
		for i, v := range []model.View{model.Columns, model.Details, model.Grid, model.List} {
			ic := "circle"
			if v == t.View {
				ic = "check"
			}
			c.rowButton(model.Rect{X: pr.X + 5, Y: pr.Y + 5 + float64(i)*38, W: pr.W - 10, H: 36}, "view:"+string(v), string(v), ic, "")
		}
	}
	label := ""
	if c.s.FolderFindActive() {
		label = "Subfolder search"
	} else if ex.NamespaceKey() != "" {
		v := ex.NamespaceListing()
		label = fmt.Sprintf("%d items", len(ex.NamespaceRows()))
		if v.Loading || !v.Loaded {
			label = "Reading " + ex.DisplayName()
		} else if v.Partial {
			label += " (limited)"
		} else if v.Error != "" {
			label += " (unavailable)"
		}
	} else if t.Special == "Drives" {
		label = fmt.Sprintf("%d drives", len(c.s.Drives))
		if c.s.DrivesLoading {
			label = "Reading drives…"
		}
	} else if t.Current.Path == "" {
		places, recent := c.s.HomeItems()
		if strings.TrimSpace(t.Query) != "" {
			count := len(places) + len(recent)
			label = fmt.Sprintf("%d results", count)
			if count == 1 {
				label = "1 result"
			}
		} else {
			label = fmt.Sprintf("%d items", len(recent))
			if len(recent) == 1 {
				label = "1 item"
			}
		}
	} else {
		rows, err := ex.Read(t.Current.Path, t.Query)
		switch {
		case errors.Is(err, model.ErrLoading):
			label = ex.ListingProgress(t.Current.Path).Label()
		case err != nil:
			label = "Folder unavailable"
		default:
			label = fmt.Sprintf("%d items", len(rows))
			if len(rows) == 1 {
				label = "1 item"
			}
		}
	}
	if n := len(ex.SelectedPaths()); n > 0 {
		label += fmt.Sprintf(", %d selected", n)
	}
	if c.s.FilesDropTarget != "" {
		label = "Copy into " + filepath.Base(c.s.FilesDropTarget)
		if c.s.FilesRightDrag {
			label = "Drop into " + filepath.Base(c.s.FilesDropTarget)
		}
	}
	labelW := max(50, r.W*.55)
	if c.s.FilesFullscreen {
		labelW = min(labelW, max(50, r.W-350))
	}
	c.opticalText(c.ellipsis(label, labelW, 11, 400), r.X+16, r.Bottom()-14, 11, 400, c.p.Sub)
	mode := "Preview workspace"
	if ex.ReadOnly {
		mode = "Read-only filesystem"
		if ex.LiveEdit {
			mode = "Editable selected folder"
		}
	}
	if ex.NamespaceKey() != "" {
		mode = "Windows shell namespace"
	}
	if c.s.FilesFullscreen {
		exit := model.Rect{X: r.Right() - 144, Y: r.Bottom() - 27, W: 136, H: 24}
		c.button(exit, "files:fullscreen", "Exit fullscreen (F11)", "", c.p.Soft)
		c.rightText(mode, exit.X-12, c.opticalBaseline(r.Bottom()-14, 11, 400), 11, 400, c.p.Sub)
	} else {
		c.rightText(mode, r.Right()-16, c.opticalBaseline(r.Bottom()-14, 11, 400), 11, 400, c.p.Sub)
	}
}

func (c *canvas) pathCrumbs(path string, x, cy, width float64) {
	parts := strings.Split(path, "  ›  ")
	measure := func(parts []string) float64 {
		v := 0.
		for i, p := range parts {
			if i > 0 {
				v += 20
			}
			v += c.measure(p, 13, 400)
		}
		return v
	}
	if len(parts) > 1 && measure(parts) > width {
		for len(parts) > 1 && measure(append([]string{"…"}, parts[1:]...)) > width {
			parts = parts[1:]
		}
		parts = append([]string{"…"}, parts...)
	}
	for i, v := range parts {
		if i > 0 {
			if width < 22 {
				return
			}
			c.icon("chevron-right", x+3, cy-6.5, 13, c.p.Sub)
			x += 20
			width -= 20
		}
		label := c.ellipsis(v, width, 13, 400)
		c.opticalText(label, x, cy, 13, 400, c.p.Ink)
		w := c.measure(label, 13, 400)
		x += w
		width -= w
		if width < 10 {
			return
		}
	}
}
