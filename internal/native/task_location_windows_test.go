//go:build windows && amd64

package native

import (
	"path/filepath"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

func TestSelectedTaskExecutableOnlyVerifiedOwnLifetime(t *testing.T) {
	ph := windows.CurrentProcess()
	path := taskImagePath(ph)
	if path == "" {
		t.Fatal("own image unavailable")
	}
	var c, exit, k, u windows.Filetime
	if e := windows.GetProcessTimes(ph, &c, &exit, &k, &u); e != nil {
		t.Fatal(e)
	}
	p := model.Process{Name: filepath.Base(path), PID: windows.GetCurrentProcessId(), Created: ticks(c)}
	// Non-destructive read of this test executable, no clipboard or app launch.
	if got, e := selectedTaskExecutable(p); e != nil || got != path {
		t.Fatalf("own image %q: %v", got, e)
	}
	p.Created++
	if _, e := selectedTaskExecutable(p); e == nil {
		t.Fatal("wrong process creation accepted")
	}
	p.Created = ticks(c)
	p.Name = "different.exe"
	if _, e := selectedTaskExecutable(p); e == nil {
		t.Fatal("wrong executable name accepted")
	}
}
