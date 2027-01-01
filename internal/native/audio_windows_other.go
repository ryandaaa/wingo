//go:build windows && !amd64

package native

type audioDevice struct{}

func (*audioDevice) init()                   {}
func (*audioDevice) close()                  {}
func (*audioDevice) read() (int, bool, bool) { return 0, false, false }
func (*audioDevice) set(int) bool            { return false }
func (*audioDevice) mute(bool) bool          { return false }
