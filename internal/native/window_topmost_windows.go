//go:build windows

package native

// No show/restore, resize, move or focus change. Caller validates the
// explicitly selected normal application's live identity and ordinary token.
func setWindowTopmost(hwnd uintptr, pinned bool) bool {
	if hwnd == 0 {
		return false
	}
	order := ^uintptr(1) // HWND_NOTOPMOST
	if pinned {
		order = ^uintptr(0) // HWND_TOPMOST
	}
	// SWP_NOSIZE | SWP_NOMOVE | SWP_NOACTIVATE | SWP_NOOWNERZORDER
	result, _, _ := pSetWindowPos.Call(hwnd, order, 0, 0, 0, 0, 0x213)
	return result != 0
}
