package model

import "testing"

func TestTemporaryRunChordOnlyWinR(t *testing.T) {
	var c TemporaryRunChord
	check := func(key uint32, down, injected, consume, activate bool) {
		t.Helper()
		a, b := c.Observe(key, down, injected)
		if a != consume || b != activate {
			t.Fatal(key, down, injected, a, b)
		}
	}
	check('R', true, false, false, false)
	check('R', false, false, false, false)
	check(0x5b, true, false, false, false)
	check('A', true, false, false, false)
	check('R', true, true, false, false)
	check('R', true, false, true, true)
	check('R', true, false, true, false)
	check(0x5b, false, false, false, false)
	check('R', false, false, true, false)
	check('R', true, false, false, false)
	check(0x5c, true, false, false, false)
	check(0xa2, true, false, false, false)
	check('R', true, false, false, false)
	check(0xa2, false, false, false, false)
	check(0xa4, true, false, false, false)
	check('R', true, false, false, false)
	check(0xa4, false, false, false, false)
	check(0xa0, true, false, false, false)
	check('R', true, false, false, false)
	check(0xa0, false, false, false, false)
	check('R', true, false, true, true)
	check('R', false, false, true, false)
	check(0x5c, false, false, false, false)
}

func TestTemporaryShellOnlyExplicitCoreChords(t *testing.T) {
	var c TemporaryShellChord
	mask := ShellChordRun | ShellChordFiles | ShellChordStudio | ShellChordDesktop | ShellChordStart
	check := func(key uint32, down bool, wantEat bool, want ShellChordAction) {
		t.Helper()
		eat, a := c.ObserveActions(key, down, false, mask)
		if eat != wantEat || a != want {
			t.Fatal(key, down, eat, a, wantEat, want)
		}
	}
	// Bare Win opens Start on key release; unrelated system keys are passed.
	check(0x5b, true, false, ShellChordNone)
	check(0x5b, false, false, ShellChordStart)
	check(0x5b, true, false, ShellChordNone)
	check('L', true, false, ShellChordNone)
	check('L', false, false, ShellChordNone)
	check(0x5b, false, false, ShellChordNone)
	for _, v := range []struct {
		key uint32
		act ShellChordAction
	}{{'R', ShellChordRun}, {'E', ShellChordFiles}, {'I', ShellChordStudio}, {'D', ShellChordDesktop}} {
		check(0x5c, true, false, ShellChordNone)
		check(v.key, true, true, v.act)
		check(v.key, true, true, ShellChordNone)
		check(0x5c, false, false, ShellChordNone)
		check(v.key, false, true, ShellChordNone)
	}
	check(0xa2, true, false, ShellChordNone)
	check(0xa0, true, false, ShellChordNone)
	check(0x1b, true, false, ShellChordNone)
	check(0x1b, false, false, ShellChordNone)
	check(0xa0, false, false, ShellChordNone)
	check(0xa2, false, false, ShellChordNone)
	// Already registered native chord remains untouched, and cannot cause Start.
	mask = ShellChordStart
	check(0x5b, true, false, ShellChordNone)
	check('E', true, false, ShellChordNone)
	check('E', false, false, ShellChordNone)
	check(0x5b, false, false, ShellChordNone)
}

func TestTemporaryWorkspaceChordSeparateFromAltTab(t *testing.T) {
	var c TemporaryShellChord
	mask := ShellChordStart | ShellChordSwitch | ShellChordWorkspaces
	check := func(key uint32, down, inject, consume bool, want ShellChordAction) {
		t.Helper()
		eat, a := c.ObserveActions(key, down, inject, mask)
		if eat != consume || a != want {
			t.Fatal(key, down, inject, eat, a, consume, want)
		}
	}
	check(0x5b, true, false, false, ShellChordNone)
	check(0x09, true, false, true, ShellChordWorkspaces)
	check(0x09, true, false, true, ShellChordNone)
	check(0x5b, false, false, false, ShellChordNone)
	check(0x09, false, false, true, ShellChordNone)
	check(0xa4, true, false, false, ShellChordNone)
	check(0x09, true, false, true, ShellChordSwitch)
	check(0x09, false, false, true, ShellChordNone)
	check(0xa4, false, false, false, ShellChordSwitchCommit)
	// injected gestures do not become trusted commands.
	check(0x5b, true, true, false, ShellChordNone)
	check(0x09, true, true, false, ShellChordNone)
	check(0x5b, false, true, false, ShellChordNone)
	check(0x5b, true, false, false, ShellChordNone)
	check(0xa2, true, false, false, ShellChordNone)
	check(0x09, true, false, false, ShellChordNone)
	check(0x09, false, false, false, ShellChordNone)
	check(0xa2, false, false, false, ShellChordNone)
	check(0x5b, false, false, false, ShellChordNone)
}

func TestTemporarySearchAndCloseOnlyExactEnabledChords(t *testing.T) {
	var c TemporaryShellChord
	mask := ShellChordStart | ShellChordSearch | ShellChordClose
	check := func(key uint32, down, inject, eat bool, action ShellChordAction) {
		t.Helper()
		got, a := c.ObserveActions(key, down, inject, mask)
		if got != eat || a != action {
			t.Fatalf("%d down=%v injected=%v: %v %v", key, down, inject, got, a)
		}
	}
	for _, v := range []struct {
		key    uint32
		action ShellChordAction
	}{{'S', ShellChordSearch}, {'Q', ShellChordClose}} {
		check(v.key, true, false, false, ShellChordNone)
		check(v.key, false, false, false, ShellChordNone)
		check(0x5b, true, false, false, ShellChordNone)
		check(v.key, true, true, false, ShellChordNone)
		check(v.key, true, false, true, v.action)
		check(v.key, true, false, true, ShellChordNone)
		check(0x5b, false, false, false, ShellChordNone)
		check(v.key, false, false, true, ShellChordNone)
	}
	check(0x5b, true, false, false, ShellChordNone)
	check(0xa2, true, false, false, ShellChordNone)
	check('Q', true, false, false, ShellChordNone)
	check('Q', false, false, false, ShellChordNone)
	check(0xa2, false, false, false, ShellChordNone)
	check(0x5b, false, false, false, ShellChordNone)
	mask = ShellChordStart
	check(0x5b, true, false, false, ShellChordNone)
	check('S', true, false, false, ShellChordNone)
	check('S', false, false, false, ShellChordNone)
	check(0x5b, false, false, false, ShellChordNone)
}
