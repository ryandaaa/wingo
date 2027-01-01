package main

import "testing"

func TestSmokeRequiresExplicitFixtureOnly(t *testing.T) {
	for _, tc := range []struct {
		name              string
		args              []string
		interaction, want bool
	}{
		{"preview", []string{"-sandbox"}, true, true},
		{"files", []string{"-sandbox", "-files"}, true, true},
		{"dock", []string{"-dock", "-sandbox"}, true, true},
		{"player render", []string{"-player", "-sandbox"}, false, true},
		{"player interaction disabled", []string{"-player", "-sandbox"}, true, false},
		{"media path forbidden", []string{"-sandbox", "-media", "C:\\local.wav"}, false, false},
		{"player with path forbidden", []string{"-player", "-sandbox", "-media", "C:\\local.wav"}, false, false},
		{"notes render", []string{"-notes", "-sandbox"}, false, true},
		{"task render", []string{"-tasks", "-sandbox"}, false, true},
		{"missing sandbox", []string{"-files"}, false, false},
		{"real file", []string{"-sandbox", "-photo", "C:\\photo.png"}, false, false},
		{"edit real folder", []string{"-files", "-edit-root", "C:\\Users"}, false, false},
		{"overlay", []string{"-overlay", "-sandbox"}, false, false},
		{"brutal", []string{"-brutal", "-sandbox"}, false, false},
		{"guarded all-display brutal", []string{"-brutal-all-guarded", "-sandbox"}, false, false},
		{"guarded brutal", []string{"-brutal-guarded", "-sandbox"}, false, false},
		{"registry guard", []string{"-brutal-registry-guard", "-sandbox"}, false, false},
		{"registry restore", []string{"-restore-shell-settings", "-sandbox"}, false, false},
		{"registry check", []string{"-check-shell-settings", "-sandbox"}, false, false},
		{"watchdog", []string{"-brutal-watch", "-sandbox"}, false, false},
		{"bad interaction surface", []string{"-notes", "-sandbox"}, true, false},
		{"two surfaces", []string{"-files", "-dock", "-sandbox"}, false, false},
		{"duplicate sandbox", []string{"-sandbox", "-sandbox"}, false, false},
		{"overlay child", []string{"-dock", "-sandbox", "-overlay-parent", "100"}, true, false},
		{"archive worker", []string{"-sevenzip-worker", "-sandbox"}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := validSmokeArgs(tc.args, tc.interaction); got != tc.want {
				t.Fatalf("validSmokeArgs(%q, %v) = %v, want %v", tc.args, tc.interaction, got, tc.want)
			}
		})
	}
}
