//go:build windows && !amd64

package native

import (
	"image"

	"github.com/ryandaaa/wingo/internal/model"
)

func loadPhotoPlatform(path string, emit func(model.PhotoProgress), albums ...[]string) model.PhotoResult {
	var known []string
	if len(albums) > 0 {
		known = albums[0]
	}
	return model.LoadPhotoKnownAlbum(path, emit, known)
}
func loadPhotoThumbnailPlatform(path string) image.Image { return model.LoadPhotoThumbnail(path) }
