package model

import "testing"

func TestCalculatorWorkspaceMemoryScienceHistory(t *testing.T) {
	s := New(t.TempDir())
	if !s.CalcHideHistory {
		t.Fatal("history must start hidden")
	}
	s.CalcKey("mode:scientific")
	if !s.CalcScientific {
		t.Fatal("mode")
	}
	for _, k := range []string{"3", "0", "sin", "="} {
		s.CalcKey(k)
	}
	if s.CalcResult != "0.5" {
		t.Fatal(s.CalcInput, s.CalcResult, s.CalcError)
	}
	s.CalcKey("ms")
	if !s.CalcHasMemory || s.CalcMemory != 0.5 {
		t.Fatal(s.CalcMemory)
	}
	s.CalcKey("ac")
	s.CalcKey("mr")
	s.CalcKey("+")
	s.CalcKey("2")
	s.CalcKey("=")
	if s.CalcResult != "2.5" {
		t.Fatal(s.CalcResult, s.CalcError)
	}
	s.CalcKey("m+")
	if s.CalcMemory != 3 {
		t.Fatal(s.CalcMemory)
	}
	s.CalcKey("history")
	if s.CalcHideHistory {
		t.Fatal("history did not open")
	}
	s.CalcKey("reuse:1")
	if s.CalcInput != "0.5" {
		t.Fatal(s.CalcInput)
	}
	s.CalcKey("clearhistory")
	if len(s.CalcHistory) != 0 {
		t.Fatal("clear history")
	}
	s.CalcKey("mc")
	if s.CalcHasMemory {
		t.Fatal("clear memory")
	}
}
func TestCalculatorTypedEqualsAndPastedExpression(t *testing.T) {
	s := New(t.TempDir())
	s.Window = "Calc"
	s.SetFocus("calc")
	for _, r := range "123+4=" {
		s.Input(r)
	}
	if s.CalcResult != "127" || s.CalcInput != "123+4" || s.CalcError != "" {
		t.Fatal(s.CalcInput, s.CalcResult, s.CalcError)
	}
	s.Input('=')
	if len(s.CalcHistory) != 1 {
		t.Fatal("duplicate equals", s.CalcHistory)
	}
	for _, r := range "+3=" {
		s.Input(r)
	}
	if s.CalcResult != "130" {
		t.Fatal(s.CalcResult, s.CalcInput)
	}
	s.SelectAll()
	s.ReplaceText("9*2=")
	if s.CalcResult != "18" || s.CalcInput != "9*2" {
		t.Fatal(s.CalcInput, s.CalcResult)
	}
}
