package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"math"
)

// Preserve Astra's original lavender when selected. All other Studio accents
// tint only interactive roles; surrounding surfaces and semantic chart colors
// retain the supplied monochrome/expressive design.
const utilityLavenderAccent = "#4233a0"

func utilityTint(role, accent string) string {
	if role == "" || accent == "" || accent == utilityLavenderAccent {
		return role
	}
	ref := parseHex(role)
	// Approximate role tone rather than copying lavender's hue. Deep action
	// fills remain deep, pastel actions retain enough contrast on dark canvases.
	light := (.2126*float64(ref.R) + .7152*float64(ref.G) + .0722*float64(ref.B)) / 255
	if light > .55 {
		return blendColor(accent, "#ffffff", max(.60, min(.86, (light-.25)/.85)))
	}
	if light < .23 {
		return blendColor(accent, "#17191c", .65)
	}
	return accent
}
func utilityPalette(p Palette, s *model.State) Palette {
	p.Active = utilityTint(p.Active, s.EffectiveAccent())
	p.Primary = utilityTint(p.Primary, s.EffectiveAccent())
	p.Pop = utilityTint(p.Pop, s.EffectiveAccent())
	return p
}
func utilityAccentContrast(fill string) string {
	// WCAG relative luminance, selecting the higher contrast neutral ink.
	c := parseHex(fill)
	lin := func(v uint8) float64 {
		a := float64(v) / 255
		if a <= .04045 {
			return a / 12.92
		}
		return math.Pow((a+.055)/1.055, 2.4)
	}
	y := .2126*lin(c.R) + .7152*lin(c.G) + .0722*lin(c.B)
	if (y+.05)/.05 > 1.05/(y+.05) {
		return "#17191c"
	}
	return "#ffffff"
}
func utilityOn(original string, s *model.State, fill string) string {
	if s.EffectiveAccent() == "" || s.EffectiveAccent() == utilityLavenderAccent {
		return original
	}
	return utilityAccentContrast(fill)
}
