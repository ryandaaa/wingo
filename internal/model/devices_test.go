package model

import "testing"

func TestRadioAggregate(t *testing.T) {
	rows := []RadioObservation{{1, 1}, {1, 2}, {3, 3}, {2, 1}}
	w, b := RadioAggregate(rows, 1), RadioAggregate(rows, 3)
	if !w.Known || !w.On || !w.CanChange || !b.Known || b.On || b.CanChange {
		t.Fatal(w, b)
	}
	if got := RadioAggregate(rows, 4); got.Known || got.CanChange {
		t.Fatal(got)
	}
}
func TestMediaSessionRevalidation(t *testing.T) {
	m := MediaSession{Active: true, Source: "app", Title: "a", Artist: "b", Playing: true, CanPause: true, CanNext: true}
	if !m.Can("pause") || m.Can("play") || !m.Can("next") || !m.SameTarget(m) {
		t.Fatal(m)
	}
	other := m
	other.Title = "new"
	if m.SameTarget(other) {
		t.Fatal("different track accepted")
	}
	other = m
	other.Source = "other"
	if m.SameTarget(other) {
		t.Fatal("different app accepted")
	}
}
