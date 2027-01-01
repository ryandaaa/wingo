package model

import "testing"

func TestAlwaysOnTopMenuExplicitState(t *testing.T) {
	w := WindowRef{ID: 18, Token: "verified"}
	has := func(action string) bool {
		for _, item := range windowTargetMenu(w) {
			if item.Action == "window:"+action+":"+w.ActionID() {
				return true
			}
		}
		return false
	}
	if !has("pin-top") || has("unpin-top") {
		t.Fatal("un-pinned action")
	}
	w.AlwaysOnTop = true
	if !has("unpin-top") || has("pin-top") {
		t.Fatal("pinned action")
	}
	w.Minimized = true
	if has("pin-top") || has("unpin-top") {
		t.Fatal("minimized window must not get pin action")
	}
}
