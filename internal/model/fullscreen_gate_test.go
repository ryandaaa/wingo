package model

import "testing"

func TestFullscreenGateCannotHideBarOnStaleMaximize(t *testing.T) {
	var g FullscreenGate
	if g.Observe("app", false, true, false, true) {
		t.Fatal("startup misclassified stale maximize")
	}
	if g.Observe("app", false, false, true, true) {
		t.Fatal("normal work area")
	}
	if !g.Observe("app", false, true, false, true) {
		t.Fatal("observed retained-style fullscreen transition missed")
	}
	if g.Observe("", false, false, false, false) {
		t.Fatal("desktop hid bar")
	}
	if !g.Observe("app", false, true, false, true) {
		t.Fatal("return to same fullscreen app missed")
	}
	if g.Observe("app", false, false, true, true) {
		t.Fatal("leaving fullscreen did not reveal")
	}
	if g.Observe("other", false, true, false, true) {
		t.Fatal("other identity inherited fullscreen")
	}
	if !g.Observe("game", true, false, false, false) {
		t.Fatal("strict fullscreen startup missed")
	}
	g.Observe("normal", false, false, true, false)
	if g.Observe("normal", false, true, false, true) {
		t.Fatal("ordinary maximize transition misclassified")
	}
}
