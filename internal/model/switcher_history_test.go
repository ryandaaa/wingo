package model

import (
	"fmt"
	"testing"
)

func testSwitcherCard(id uint64, key, title string) SwitcherCard {
	return SwitcherCard{Key: key, Ref: WindowRef{ID: id, Title: title, Token: fmt.Sprintf("%024x", id)}}
}
func TestSwitcherHistoryRapidAlternation(t *testing.T) {
	a, b, c := testSwitcherCard(1, "A", "Browser"), testSwitcherCard(2, "B", "Notes"), testSwitcherCard(3, "C", "Files")
	var h SwitcherHistory
	h.Reconcile([]SwitcherCard{a, b, c})
	h.Promote("A")
	order, anchor := h.Order([]SwitcherCard{a, b, c}, "A")
	if anchor != 0 || order[SwitchWindowIndex(anchor, 1, len(order))].ID != 2 {
		t.Fatal("A did not select B")
	}
	// B actually took focus; the enumerator may still be stale.
	h.Promote("B")
	order, anchor = h.Order([]SwitcherCard{a, c, b}, "B")
	if anchor != 0 || order[SwitchWindowIndex(anchor, 1, len(order))].ID != 1 {
		t.Fatal("B did not select A")
	}
	// Opening on an unconfirmed pending target does not rewrite history.
	h.Order([]SwitcherCard{a, b, c}, "C")
	order, _ = h.Order([]SwitcherCard{c, a, b}, "")
	if order[0].ID != 2 || order[1].ID != 1 {
		t.Fatal("pending target rewrote confirmed history")
	}
	if h.Promote("not-live") {
		t.Fatal("unknown focus key accepted")
	}
}
func TestSwitcherHistorySnapshotTitleChangeAndWindowReuse(t *testing.T) {
	a, b, c := testSwitcherCard(1, "A", "old"), testSwitcherCard(2, "B", "B"), testSwitcherCard(3, "C", "C")
	var h SwitcherHistory
	h.Reconcile([]SwitcherCard{a, b, c})
	h.Promote("B")
	a.Ref.Title = "changed"
	a.Ref.Token = "fresh-title-token"
	order, _ := h.Order([]SwitcherCard{c, a, b}, "")
	if order[0].ID != 2 || order[1].Token != "fresh-title-token" {
		t.Fatal("title update lost order or stale token")
	}
	// Show Desktop can reorder minimized HWNDs in Z order. Keep verified history.
	order, _ = h.Order([]SwitcherCard{c, b, a}, "")
	if order[0].ID != 2 || order[1].ID != 1 || order[2].ID != 3 {
		t.Fatal("transient reorder replaced history")
	}
	reused := testSwitcherCard(2, "new-owner", "different process")
	order, _ = h.Order([]SwitcherCard{reused, a, c}, "")
	if order[0].ID != 1 || order[2].Title != "different process" || h.Promote("B") {
		t.Fatal("recycled HWND inherited prior rank")
	}
	order, anchor := h.Order([]SwitcherCard{a, c}, "new-owner")
	if anchor != -1 || len(order) != 2 {
		t.Fatal("missing anchor accepted")
	}
}
func TestSwitcherHistoryBounded(t *testing.T) {
	var h SwitcherHistory
	cards := make([]SwitcherCard, 1100)
	for i := range cards {
		cards[i] = testSwitcherCard(uint64(i+1), fmt.Sprint(i+1), "window")
	}
	out, idx := h.Order(cards, "")
	if len(out) != 128 || idx != -1 || len(h.recent) != 1024 {
		t.Fatal(len(out), idx, len(h.recent))
	}
}
