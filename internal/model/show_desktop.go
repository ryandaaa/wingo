package model

import "strings"

// Show desktop applies only to ordinary titled windows that were not already
// minimized. The native adapter must also verify the live HWND and same user.
func ShowDesktopEligible(id WindowIdentity, title string, minimized, canMinimize bool) bool {
	if !id.Valid() || strings.TrimSpace(title) == "" || minimized || !canMinimize {
		return false
	}
	switch strings.ToLower(id.Class) {
	case "progman", "workerw", "shell_traywnd", "shell_secondarytraywnd", "windows.ui.core.corewindow":
		return false
	}
	return true
}

type ShowDesktopRecord struct {
	HWND         uint64
	Identity     WindowIdentity
	Token        string
	WasMaximized bool
}

func (v ShowDesktopRecord) Matches(hwnd uint64, live WindowIdentity, title string, minimized bool) bool {
	return hwnd != 0 && hwnd == v.HWND && minimized && v.Identity.Equal(live) && v.Token == live.Token(hwnd, title)
}

// A downward gesture is a one-way show operation. An explicit Win+D/menu
// toggle restores only when there are no newly open eligible windows.
func DesktopShouldRestore(toggle bool, saved, open int) bool {
	return toggle && saved > 0 && open == 0
}
