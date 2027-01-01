package model

import "testing"

func TestDesktopOutsideClickDismissesOnlyPane(t *testing.T) {
	for _, panel := range []string{"Start", "Quick", "Tray", "Inbox", "All apps", "Search", "Window switcher", "Run"} {
		s := New(t.TempDir())
		s.Panel = panel
		s.Focus = "search"
		s.Hover = "panel:Quick"
		s.Status = "Copied"
		s.DesktopSelected = "pc"
		s.PanelScrollIndicator = true
		s.Menu = ContextMenu{Items: []MenuItem{{Label: "Example", Action: "noop"}}}
		if !s.DismissDesktopPane() || s.Panel != "" || s.Focus != "" || s.Hover != "" || len(s.Menu.Items) != 0 || s.PanelScrollIndicator {
			t.Fatal(panel)
		}
		if s.Status != "Copied" || s.DesktopSelected != "pc" {
			t.Fatal("unrelated state changed")
		}
		if s.DismissDesktopPane() {
			t.Fatal("second dismiss is not idempotent")
		}
	}
}
