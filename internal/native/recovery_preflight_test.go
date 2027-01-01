package native

import (
	"errors"
	"strings"
	"testing"
)

func TestRequireCleanRecovery(t *testing.T) {
	clean := func() (bool, error) { return false, nil }
	pending := func() (bool, error) { return true, nil }
	unknown := func() (bool, error) { return false, errors.New("denied") }
	if e := requireCleanRecovery(clean, clean); e != nil {
		t.Fatal(e)
	}
	if e := requireCleanRecovery(pending, clean); e == nil || !strings.Contains(e.Error(), "Restore WinGo settings.cmd") {
		t.Fatal(e)
	}
	if e := requireCleanRecovery(clean, pending); e == nil || !strings.Contains(e.Error(), "Restore WinGo gestures.cmd") {
		t.Fatal(e)
	}
	if e := requireCleanRecovery(unknown, clean); e == nil || !strings.Contains(e.Error(), "Check WinGo settings.cmd") {
		t.Fatal(e)
	}
	if e := requireCleanRecovery(clean, unknown); e == nil || !strings.Contains(e.Error(), "Check WinGo gestures.cmd") {
		t.Fatal(e)
	}
}
