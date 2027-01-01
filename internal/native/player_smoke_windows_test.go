//go:build windows

package native

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ryandaaa/wingo/internal/model"
)

// CI launches an isolated console test for better startup diagnostics than a
// GUI executable can emit. The fixture does not initialize MFPlay or audio;
// the separately gated native silent-source test covers metadata.
func TestNativePlayerWindowSmoke(t *testing.T) {
	if os.Getenv("WINGO_TEST_PLAYER_SMOKE") != "1" {
		t.Skip("isolated native player smoke is opt-in")
	}
	out := t.TempDir()
	t.Setenv("WINGO_SMOKE_DIR", out)
	t.Setenv("WINGO_SMOKE_INTERACTION", "")
	s := model.New(t.TempDir())
	s.Surface = model.SurfaceWindow
	s.Window = "Player"
	if err := Run(s); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"smoke.json", "player.png"} {
		if v, e := os.Stat(filepath.Join(out, name)); e != nil || v.Size() == 0 {
			t.Fatalf("missing %s: %v", name, e)
		}
	}
}
