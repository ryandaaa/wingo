//go:build windows && !amd64

package native

import (
	"image"

	"github.com/ryandaaa/wingo/internal/model"
)

func loadPhotoPlatform(path string, emit func(model.PhotoProgress)) model.PhotoResult {
	return model.LoadPhotoObserved(path, emit)
}
func loadPhotoThumbnailPlatform(path string) image.Image { return model.LoadPhotoThumbnail(path) }
