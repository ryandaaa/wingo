package model

import (
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

func SortedLauncherApps(apps []App) []App {
	a := append([]App(nil), apps...)
	sort.SliceStable(a, func(i, j int) bool { return strings.ToLower(a[i].Name) < strings.ToLower(a[j].Name) })
	return a
}
func AppSection(name string) string {
	r, _ := utf8.DecodeRuneInString(strings.TrimSpace(name))
	if !unicode.IsLetter(r) {
		return "#"
	}
	return string(unicode.ToUpper(r))
}

// Last possible first row that keeps the final page full, including the
// real alphabet-heading heights. There is no empty tail at the scroll limit.
func AppListLimit(a []App, height float64) int {
	if len(a) == 0 {
		return 0
	}
	used := 0.
	start := len(a) - 1
	for i := len(a) - 1; i >= 0; i-- {
		cost := 39.
		if i == len(a)-1 || AppSection(a[i].Name) != AppSection(a[i+1].Name) {
			cost += 22
		}
		if used+cost > height {
			break
		}
		used += cost
		start = i
	}
	return start
}
func PanelScrollbarThumb(track Rect, index, limit, visible int) Rect {
	if limit <= 0 {
		return track
	}
	length := min(track.H, max(26., track.H*float64(max(1, visible))/float64(limit+max(1, visible))))
	position := max(0, min(1, float64(index)/float64(limit)))
	return Rect{X: track.X, Y: track.Y + (track.H-length)*position, W: track.W, H: length}
}
func PanelScrollbarIndex(track, thumb Rect, localY, offset float64, limit int) int {
	if limit <= 0 || track.H <= thumb.H {
		return 0
	}
	fraction := max(0, min(1, (localY-track.Y-offset)/(track.H-thumb.H)))
	return int(math.Round(fraction * float64(limit)))
}

// Real content height; alphabet headings occur once and never jump back to
// the top merely because a different row is partially visible.
func AppListPixelHeight(a []App) int {
	height := 0
	prev := ""
	for _, v := range a {
		ch := AppSection(v.Name)
		if ch != prev {
			height += 22
			prev = ch
		}
		height += 39
	}
	return height
}
func AppListPixelLimit(a []App, viewport float64) int {
	return max(0, AppListPixelHeight(a)-int(math.Floor(viewport)))
}
