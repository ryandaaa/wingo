//go:build windows

package native

import (
	"time"

	"github.com/ryandaaa/wingo/internal/model"
)

func (h *host) switcherCards() []model.SwitcherCard {
	refs := h.switcherWindowRefs()
	cards := make([]model.SwitcherCard, 0, min(len(refs), 1024))
	for _, w := range refs {
		if len(cards) >= 1024 {
			break
		}
		if w.ID == 0 || w.ID == uint64(h.hwnd) || w.Token == "" {
			continue
		}
		key := ""
		if id, ok := h.windowIDs[uintptr(w.ID)]; ok {
			key = id.Identity.Token(w.ID, "")
		} else if h.smoke != nil {
			key = w.ActionID() // disposable synthetic smoke only
		}
		if key != "" {
			cards = append(cards, model.SwitcherCard{Ref: w, Key: key})
		}
	}
	return cards
}

// A foreground dialog belongs to its nearest listed owner, not an
// arbitrary hidden ancestor. Only identities from completed discovery can
// be ranked. Re-read the live identity once at the anchor boundary.
func (h *host) switcherKeyForForeground(hwnd uintptr) string {
	for i := 0; i < 16 && hwnd != 0 && hwnd != h.hwnd; i++ {
		if id, ok := h.windowIDs[hwnd]; ok {
			if !id.Identity.Equal(readWindowIdentity(hwnd, nil)) {
				return ""
			}
			return id.Identity.Token(uint64(hwnd), "")
		}
		if h.smoke != nil {
			for _, w := range h.windowRefs {
				if w.ID == uint64(hwnd) && w.Token != "" {
					return w.ActionID()
				}
			}
		}
		owner, _, _ := pGetWindow.Call(hwnd, 4) // GW_OWNER
		if owner == hwnd {
			break
		}
		hwnd = owner
	}
	return ""
}
func (h *host) rememberSwitcherForeground(hwnd uintptr, explicit bool) {
	if hwnd == 0 || hwnd == h.hwnd || !h.state.IndependentDock() || h.smoke != nil {
		return
	}
	// Show Desktop briefly promotes other windows while minimizing/restoring
	// them; those are not user selections. Explicitly confirmed switches
	// remain eligible even during that interval.
	if !explicit && time.Since(h.showDesktopAt) < 500*time.Millisecond {
		return
	}
	if actual, _, _ := pForeground.Call(); actual != hwnd {
		return
	}
	if iconic, _, _ := pIsIconic.Call(hwnd); iconic != 0 {
		return
	}
	if key := h.switcherKeyForForeground(hwnd); key != "" {
		h.switcherHistory.Promote(key)
	}
}

// Windows may focus a dialog owned by the selected app rather than the exact
// top-level card. Treat it as successful only when the verified card identity
// is the same; an unrelated foreground window never satisfies the selection.
func (h *host) switcherFocusMatches(target windowApp, actual uintptr) bool {
	if actual == 0 || target.Handle == 0 {
		return false
	}
	if actual == target.Handle {
		return true
	}
	key := target.Identity.Token(uint64(target.Handle), "")
	return key != "" && h.switcherKeyForForeground(actual) == key
}
