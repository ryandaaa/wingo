package ui

import (
	"github.com/ryandaaa/wingo/internal/model"
	"testing"
)

func TestUtilityAccentGlobalPalette(t *testing.T) {
	s := model.New(t.TempDir())
	for _, dark := range []bool{false, true} {
		s.Dark = dark
		for _, base := range []Palette{diskPalette(dark), taskPalette(dark), photoPalette(dark), NotesPalette(dark), zipPalette(dark), clipPalette(dark)} {
			s.Accent = utilityLavenderAccent
			if p := utilityPalette(base, s); p != base {
				t.Fatal("Astra lavender changed", p, base)
			}
			for _, accent := range []string{"#185243", "#853468", "#a23f1a", "#24272d"} {
				s.Accent = accent
				p := utilityPalette(base, s)
				if p.Active == base.Active || p.Chrome != base.Chrome || p.Paper != base.Paper || p.Ink != base.Ink {
					t.Fatal("accent or surface mismatch", accent, p, base)
				}
			}
		}
	}
}
