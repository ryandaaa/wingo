package model

import "testing"

func TestFullscreenForeground(t *testing.T) {
	m := Bounds{-1920, 0, 0, 1080}
	if !FullscreenForeground(m, m, false) {
		t.Fatal("fullscreen missed")
	}
	if FullscreenForeground(Bounds{-1920, 0, 0, 1040}, m, false) || FullscreenForeground(m, m, true) {
		t.Fatal("maximized framed window would hide dock")
	}
	if FullscreenForeground(Bounds{0, 0, 1920, 1080}, m, false) {
		t.Fatal("wrong monitor")
	}
}
