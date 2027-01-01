package model

import "testing"

func TestDDCRange(t *testing.T) {
	if p, ok := DDCPercent(10, 60, 110); !ok || p != 50 {
		t.Fatal(p, ok)
	}
	if raw, ok := DDCRaw(10, 110, 150); !ok || raw != 110 {
		t.Fatal(raw, ok)
	}
	if p, ok := DDCPercent(1, 0, 100); !ok || p != 0 {
		t.Fatal(p, ok)
	}
	if _, ok := DDCPercent(50, 50, 50); ok {
		t.Fatal("invalid range")
	}
	if !IsInternalDisplayTechnology(0x80000000) || IsInternalDisplayTechnology(10) {
		t.Fatal("technology")
	}
}
