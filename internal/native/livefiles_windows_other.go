//go:build windows && !amd64

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
)

func runLiveFileOperation(owner uintptr, plan model.LiveFilePlan, reports ...*liveFileProgress) error {
	return errors.New("Live file operations unavailable on this architecture")
}
