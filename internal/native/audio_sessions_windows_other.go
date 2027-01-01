//go:build windows && !amd64

package native

import "github.com/ryandaaa/wingo/internal/model"

func readAudioDetails() model.AudioDetails {
	return model.AudioDetails{Status: "Audio session controls unavailable on this architecture"}
}
func (a *audioDevice) setSession(string, int, *bool) bool { return false }
