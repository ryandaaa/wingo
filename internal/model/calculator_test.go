package model

import (
	"math"
	"testing"
)

func TestCalculator(t *testing.T) {
	for expr, want := range map[string]float64{"1+2*3": 7, "-2^2": -4, "2^3^2": 512, "(1+2)×3": 9, "2(3+4)": 14, "50%*200": 100, "200+10%": 220, "7%3": 1, "sqrt(16)": 4, "sin(90)": 1, "5!": 120, "1E-3": .001, "0,1+0,2": .3, "sqrt(9": 3} {
		v, e := Calculate(expr, true)
		if e != nil || math.Abs(v-want) > 1e-9 {
			t.Errorf("%s => %v %v, want %v", expr, v, e, want)
		}
	}
	for _, expr := range []string{"1/0", "hello(1)", "0/0", "2**3", "sqrt(-1)", "exec('x')"} {
		if _, e := Calculate(expr, true); e == nil {
			t.Fatal("accepted", expr)
		}
	}
	if _, ok := SearchCalculation("file-1.txt"); ok {
		t.Fatal("file query stolen")
	}
	if result, ok := SearchCalculation("20*5"); !ok || result != "100" {
		t.Fatal(result, ok)
	}
}
