package model

import "testing"

func TestProgrammerExactIntegerOperations(t *testing.T) {
	cases := []struct {
		expr       string
		base, bits int
		want       uint64
	}{
		{"FFFFFFFFFFFFFFFF", 16, 64, ^uint64(0)},
		{"0xffffffffffffffff+1", 10, 64, 0},
		{"~0", 10, 64, ^uint64(0)},
		{"1<<63", 10, 64, uint64(1) << 63},
		{"FF+1", 16, 8, 0},
		{"-1", 10, 8, 255},
		{"0b1010 & 0xF", 10, 64, 10},
		{"1 OR 2 AND 4", 10, 64, 1},
		{"(1+2)<<2", 10, 64, 12},
		{"255>>4", 10, 8, 15},
		{"13 mod 4", 10, 64, 1},
	}
	for _, c := range cases {
		v, e := ProgrammerEvaluate(c.expr, c.base, c.bits)
		if e != nil || v != c.want {
			t.Fatalf("%+v => %d %v", c, v, e)
		}
	}
	for _, c := range []struct {
		expr       string
		base, bits int
	}{{"1<<64", 10, 64}, {"256", 10, 8}, {"FF", 10, 64}, {"1/0", 10, 64}, {"1012", 2, 8}, {"1.5", 10, 64}, {"(1+2", 10, 64}, {"0x10000000000000000", 16, 64}} {
		if _, e := ProgrammerEvaluate(c.expr, c.base, c.bits); e == nil {
			t.Fatalf("invalid accepted %+v", c)
		}
	}
	if FormatProgrammer(^uint64(0), 16) != "FFFFFFFFFFFFFFFF" || len(FormatProgrammer(^uint64(0), 2)) != 64 {
		t.Fatal("exact output lost")
	}
}
func TestProgrammerModeIndependentAndBaseConversion(t *testing.T) {
	s := New(t.TempDir())
	s.Window = "Calc"
	s.CalcInput = "6*7"
	s.EvaluateCalc()
	s.CalcKey("mode:programmer")
	if !s.CalcProgrammer || s.Focus != "calc-programmer" {
		t.Fatal("programmer not active")
	}
	s.CalcProg.Input = "255"
	s.CalcKey("prog:base:16")
	if s.CalcProg.Input != "FF" || s.CalcProg.Base != 16 {
		t.Fatalf("hex %v", s.CalcProg)
	}
	s.CalcKey("prog:bits:8")
	s.CalcKey("prog:key:+")
	s.CalcKey("prog:key:1")
	s.Enter()
	if s.CalcProg.Input != "0" {
		t.Fatalf("wrap %v", s.CalcProg)
	}
	s.CalcKey("prog:base:2")
	s.CalcKey("prog:key:A")
	if s.CalcProg.Input != "0" {
		t.Fatal("disabled digit accepted")
	}
	s.CalcKey("mode:converter")
	if !s.CalcConverter || s.CalcProgrammer {
		t.Fatal("modes overlap")
	}
	s.CalcKey("mode:standard")
	if s.CalcProgrammer || s.CalcConverter || s.CalcInput != "6*7" || s.CalcResult != "42" {
		t.Fatal("standard expression lost")
	}
}
