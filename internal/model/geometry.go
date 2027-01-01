package model

// Rect and dock geometry are measured in device-independent pixels.
type Rect struct{ X, Y, W, H float64 }

func (r Rect) Contains(x, y float64) bool { return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H }
func (r Rect) Right() float64             { return r.X + r.W }
func (r Rect) Bottom() float64            { return r.Y + r.H }

type DockLayout struct {
	Weather, Tray Rect
	Slots         []Rect
	Overflow      bool
	VisibleApps   int
	Search        bool
}

func Dock(w, h float64, apps int) DockLayout { return dockLayout(w, h, apps, true) }

func dockLayout(w, h float64, apps int, reserveLeft bool) DockLayout {
	const height = 50.0
	const gap = 4.0
	y := h - height - 11
	// Narrow previews remove weather before compromising input targets.
	left := Rect{18, y, 118, height}
	tray := Rect{w - 18 - 246, y, 246, height}
	if w < 860 {
		left.W = 43
	}
	if w < 690 {
		left.W = 0
		tray.W = 106
		// The clock is more useful than a few additional pinned app
		// slots. The existing overflow keeps every app reachable.
		if w >= 520 {
			tray.W = 172
		}
	} else if w < 1000 {
		tray.W = 172
	}
	if !reserveLeft {
		left.W = 0
	}
	tray.X = w - 18 - tray.W
	minX := 12.0
	if left.W > 0 {
		minX = left.Right() + 12
	}
	maxX := tray.X - 12
	room := maxX - minX
	if room < 48 {
		return DockLayout{Weather: left, Tray: tray, Overflow: apps > 0}
	}
	centered := 2 * min(w/2-minX, maxX-w/2)
	if centered >= min(room, 70+float64(apps+1)*64) {
		room = centered
	}
	n := apps + 2
	natural := 70 + float64(n-1)*60 + float64(n-1)*gap
	width := min(natural, room)
	fit := int((width + gap) / 52)
	if fit < 1 {
		fit = 1
	}
	overflow := fit < n
	slots := min(n, fit)
	visible := apps
	search := slots >= 3 || (!overflow && slots >= 2)
	if overflow {
		visible = max(0, slots-2)
		if search {
			visible = max(0, slots-3)
		}
	}
	sw := min(70, width-float64(slots-1)*52)
	if slots == 1 {
		sw = min(70, width)
	}
	other := 0.0
	if slots > 1 {
		other = (width - sw - float64(slots-1)*gap) / float64(slots-1)
	}
	x := min(maxX-width, max(minX, (w-width)/2))
	out := DockLayout{Weather: left, Tray: tray, Overflow: overflow, VisibleApps: visible, Search: search}
	for i := 0; i < slots; i++ {
		a := other
		if i == 0 {
			a = sw
		}
		out.Slots = append(out.Slots, Rect{x, y, a, height})
		x += a + gap
	}
	return out
}

// TrayControls mirrors the approved three-button tray: even outer inset,
// a compact inner status pill, and a clock with right-aligned date + bell.
// Compact layouts keep all three actions accessible and drop redundant text.
type TrayControls struct {
	Hidden, Quick, Inbox Rect
	FullIcons, Clock     bool
}

func ArrangeTray(r Rect) TrayControls {
	if r.W >= 220 {
		return TrayControls{Hidden: Rect{r.X + 8, r.Y + 7, 28, 36}, Quick: Rect{r.X + 40, r.Y + 7, 84, 36}, Inbox: Rect{r.X + 128, r.Y + 5, r.W - 136, 40}, FullIcons: true, Clock: true}
	}
	if r.W >= 160 {
		return TrayControls{Hidden: Rect{r.X + 7, r.Y + 7, 26, 36}, Quick: Rect{r.X + 37, r.Y + 7, 32, 36}, Inbox: Rect{r.X + 73, r.Y + 5, r.W - 80, 40}, Clock: true}
	}
	pad, gap := 6., 4.
	w := (r.W - pad*2 - gap*2) / 3
	return TrayControls{Hidden: Rect{r.X + pad, r.Y + 7, w, 36}, Quick: Rect{r.X + pad + w + gap, r.Y + 7, w, 36}, Inbox: Rect{r.X + pad + (w+gap)*2, r.Y + 7, w, 36}}
}
