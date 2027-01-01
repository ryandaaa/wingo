//go:build windows && !amd64

package native

const playerTickTimer = 178

type mediaPlayerHost struct{}

func (h *host) startPlayerHost() {
	h.state.Player.Loading = false
	h.state.Player.Error = "Player requires Windows x64"
}
func (h *host) closePlayerHost()                         {}
func (h *host) playerTick()                              {}
func (h *host) playerAction(a string) bool               { return h.state.Window == "Player" }
func (h *host) playerKey(wp uintptr, ctrl bool) bool     { return false }
func (h *host) layoutMediaPlayer(w, ht int, dpi uintptr) {}
