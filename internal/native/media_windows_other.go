//go:build windows && !amd64

package native

import "github.com/ryandaaa/wingo/internal/model"

func readOrChangeMedia(action string, expected model.MediaSession) model.MediaSession {
	return model.MediaSession{Status: "Media integration unavailable"}
}
