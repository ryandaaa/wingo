package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"strings"
)

func (c *canvas) namespaceList(r model.Rect) {
	ex := &c.s.Explorer
	listing := ex.NamespaceListing()
	key := ex.NamespaceKey()
	if listing.Loading || !listing.Loaded {
		c.icon("refresh-cw", r.X+8, r.Y+14, 20, c.p.Sub)
		c.txt("Reading "+ex.DisplayName()+"…", r.X+39, r.Y+29, 14, 400, c.p.Sub)
		return
	}
	rows := ex.NamespaceRows()
	y := r.Y
	if listing.Error != "" || listing.Partial {
		message := listing.Error
		if message == "" {
			message = "Showing a limited result"
		}
		if listing.Partial && listing.Error != "" {
			message += ". Some items may be missing"
		}
		c.txt(c.ellipsis(message, r.W-14, 12, 400), r.X+7, y+18, 12, 400, c.p.Sub)
		y += 29
	}
	if len(rows) == 0 {
		e := filesEmptySpec{Title: "No items found", Icon: "network", Action: "refresh", Button: "Refresh"}
		if ex.Tab().Query != "" {
			e.Title = "No matching items"
			e.Icon = "search"
			e.Action = "clear:file"
			e.Button = "Clear search"
		} else if listing.Error != "" || listing.Partial {
			e.Title = "No readable items"
		} else if key == model.RecycleNamespace {
			e.Title = "Recycle Bin is empty"
			e.Icon = "trash-2"
			e.Action = ""
			e.Button = ""
		} else if key == model.PortableNamespace {
			e.Title = "No portable devices connected"
			e.Icon = "hard-drive"
		} else if model.PortableNamespaceKey(key) {
			e.Title = "No readable objects"
			e.Icon = "folder-open"
		} else if key == model.NetworkNamespace {
			e.Title = "No computers discovered"
		} else {
			e.Title = "No shares discovered"
		}
		c.emptyFilesCenter(model.Rect{X: r.X, Y: y, W: r.W, H: max(0, r.Bottom()-y)}, e)
		return
	}
	recycle := key == model.RecycleNamespace
	compact := r.W < 455
	rh := 38.
	if compact {
		rh = 49
	}
	if recycle {
		nameW := r.W * .36
		if compact {
			nameW = r.W * .67
		}
		hdr := func(x, w float64, label, act string) {
			c.txt(c.ellipsis(label, w-10, 11, 620), x+7, y+16, 11, 620, c.p.Sub)
			c.hit(model.Rect{X: x, Y: y, W: w, H: 27}, act, label)
		}
		hdr(r.X, nameW, "Name", "sort:Name")
		if compact {
			hdr(r.X+nameW, r.W-nameW, "Deleted", "sort:Date modified")
		} else {
			locW := r.W * .30
			dateW := r.W * .23
			c.txt("Original location", r.X+nameW+7, y+16, 11, 620, c.p.Sub)
			hdr(r.X+nameW+locW, dateW, "Deleted", "sort:Date modified")
			hdr(r.X+nameW+locW+dateW, r.W-nameW-locW-dateW, "Size", "sort:Size")
		}
		y += 27
		c.line(r.X, y, r.Right(), y, c.p.Soft)
		y += 5
	}
	body := model.Rect{X: r.X, Y: y, W: r.W, H: max(0, r.Bottom()-y)}
	visible := max(1, int(body.H/rh))
	limit := max(0, len(rows)-visible)
	start := min(max(ex.Tab().Current.Scroll, 0), limit)
	c.scrolls = append(c.scrolls, ScrollRegion{Rect: body, Path: "@namespace", Limit: limit})
	for i := start; i < len(rows) && i < start+visible; i++ {
		v := rows[i]
		yy := y + float64(i-start)*rh
		if yy+rh > r.Bottom() {
			break
		}
		action := "namespace-select:" + v.ID
		if ex.Tab().Current.Selected == v.ID {
			c.rr(r.X, yy, r.W, rh-2, 11, c.p.Active)
		} else if c.s.Hover == action {
			c.rr(r.X, yy, r.W, rh-2, 11, c.p.Chrome)
		}
		icon := "monitor"
		if recycle {
			icon = model.FileKindIcon(v.Name)
			if v.Dir {
				icon = "folder-open"
			}
		} else if model.PortableNamespaceKey(key) {
			icon = model.FileKindIcon(v.Name)
			if v.Dir {
				icon = "folder-open"
			}
			if key == model.PortableNamespace {
				icon = "hard-drive"
			}
		} else if strings.HasPrefix(key, model.NetworkServerPrefix) {
			icon = "folder-open"
		}
		c.icon(icon, r.X+9, yy+10, 19, c.p.Ink)
		if recycle {
			if compact {
				c.txt(c.ellipsis(v.Name, r.W*.67-45, 13, 620), r.X+38, yy+19, 13, 620, c.p.Ink)
				c.txt(c.ellipsis(v.Path, r.W*.67-44, 11, 400), r.X+38, yy+36, 11, 400, c.p.Sub)
				c.txt(c.ellipsis(v.Deleted.Local().Format("02 Jan 2006"), r.W*.33-10, 11, 400), r.X+r.W*.67+6, yy+24, 11, 400, c.p.Sub)
			} else {
				c.txt(c.ellipsis(v.Name, r.W*.36-44, 13, 400), r.X+38, yy+23, 13, 400, c.p.Ink)
				c.txt(c.ellipsis(v.Path, r.W*.30-11, 11, 400), r.X+r.W*.36+7, yy+23, 11, 400, c.p.Sub)
				c.txt(c.ellipsis(v.Deleted.Local().Format("02 Jan 2006 15:04"), r.W*.23-11, 11, 400), r.X+r.W*.66+7, yy+23, 11, 400, c.p.Sub)
				if !v.Dir {
					c.txt(c.ellipsis(bytesLabel(v.Size), r.W*.11-10, 11, 400), r.X+r.W*.89+7, yy+23, 11, 400, c.p.Sub)
				}
			}
		} else {
			c.txt(c.ellipsis(v.Name, r.W*.65-46, 14, 620), r.X+38, yy+24, 14, 620, c.p.Ink)
			c.txt(c.ellipsis(v.Kind, r.W*.35-45, 11, 400), r.X+r.W*.65+8, yy+24, 11, 400, c.p.Sub)
			if v.Dir {
				c.icon("chevron-right", r.Right()-24, yy+10, 18, c.p.Sub)
			}
		}
		c.hit(model.Rect{X: r.X, Y: yy, W: r.W, H: rh - 1}, action, v.Name)
	}
}

func (c *canvas) namespaceDetails(r model.Rect) float64 {
	if r.W < 90 {
		return r.Y
	}
	c.inspectorHeader(r)
	ex := &c.s.Explorer
	v, ok := ex.NamespaceEntry(ex.Tab().Current.Selected)
	if !ok {
		c.inspectorEmpty(r, "Select an item")
		return r.Y + min(r.H*.42, 150) + 42
	}
	icon := "monitor"
	if ex.NamespaceKey() == model.RecycleNamespace {
		icon = model.FileKindIcon(v.Name)
		if v.Dir {
			icon = "folder"
		}
	} else if model.PortableNamespaceKey(ex.NamespaceKey()) {
		icon = model.FileKindIcon(v.Name)
		if v.Dir {
			icon = "folder"
		}
		if ex.NamespaceKey() == model.PortableNamespace {
			icon = "hard-drive"
		}
	} else if strings.HasPrefix(ex.NamespaceKey(), model.NetworkServerPrefix) {
		icon = "folder"
	}
	size := ""
	if (ex.NamespaceKey() == model.RecycleNamespace || model.PortableNamespaceKey(ex.NamespaceKey()) && v.SizeKnown) && !v.Dir {
		size = bytesLabel(v.Size)
	}
	y := c.inspectorIdentity(r, r.Y+48, v.Name, icon, v.Kind, size)
	if ex.NamespaceKey() == model.RecycleNamespace {
		d := v.Deleted.Local()
		y = c.inspectorDate(r, y, "Deleted", d.Format("2 Jan 2006"), d.Format("15:04"))
	}
	if model.PortableNamespaceKey(ex.NamespaceKey()) {
		return y
	}
	return c.inspectorLocation(r, y, v.Path)
}
