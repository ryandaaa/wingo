package model

import (
	"math"
	"testing"
)

func TestUnitConversionsAndBoundaries(t *testing.T) {
	cases := []struct {
		value              float64
		category, from, to int
		want               float64
	}{
		{100, 0, 3, 7, 100000. / 1609.344},
		{32, 2, 1, 0, 0}, {0, 2, 0, 1, 32}, {273.15, 2, 2, 0, 0}, {-459.67, 2, 1, 2, 0},
		{1, 7, 7, 3, 1048576. / 1e6},
		{1, 4, 7, 0, 3.785411784},
		{1, 11, 1, 0, 180 / math.Pi},
		{1e308, 0, 3, 3, 1e308},
	}
	for _, c := range cases {
		v, e := ConvertUnit(c.value, c.category, c.from, c.to)
		if e != nil || math.Abs(v-c.want) > math.Max(1, math.Abs(c.want))*1e-10 {
			t.Fatalf("%+v => %v %v", c, v, e)
		}
	}
	for _, c := range []struct {
		value              float64
		category, from, to int
	}{{-1, 2, 2, 0}, {math.Inf(1), 0, 0, 1}, {1, 99, 0, 1}, {1, 0, -1, 2}, {1e308, 0, 3, 0}} {
		if _, e := ConvertUnit(c.value, c.category, c.from, c.to); e == nil {
			t.Fatalf("invalid accepted %+v", c)
		}
	}
}
func TestConverterKeepsCalculatorExpressionAndStaleMenuBound(t *testing.T) {
	s := New(t.TempDir())
	s.Window = "Calc"
	s.CalcInput = "6*7"
	s.EvaluateCalc()
	s.CalcKey("mode:converter")
	if !s.CalcConverter || s.Focus != "calc-unit" {
		t.Fatal("converter mode")
	}
	s.CalcKey("unit:category:2")
	s.CalcUnits.Input = "32"
	s.CalcKey("unit:from:2:1")
	s.CalcKey("unit:to:2:0")
	if got, e := s.CalcUnitResult(); e != nil || got != "0" {
		t.Fatalf("result %q %v", got, e)
	}
	s.CalcKey("unit:from:0:7") // stale menu from Length
	if s.CalcUnits.From != 1 {
		t.Fatal("stale unit selected")
	}
	s.CalcKey("unit:swap")
	if got, e := s.CalcUnitResult(); e != nil || got != "32" {
		t.Fatalf("swap %q %v", got, e)
	}
	s.CalcUnitMenu("category", 10, 20)
	if len(s.Menu.Items) != len(CalcUnitCategories) {
		t.Fatal("categories missing")
	}
	s.CalcKey("mode:standard")
	if s.CalcConverter || s.CalcInput != "6*7" || s.CalcResult != "42" {
		t.Fatalf("expression lost %q %q", s.CalcInput, s.CalcResult)
	}
}
