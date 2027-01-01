//go:build windows && !amd64

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
)

func readCachedShellThumbnail(req model.ThumbRequest) model.ThumbResult {
	return model.ThumbResult{ThumbRequest: req, Err: errors.New("cached Shell thumbnail unavailable on this architecture")}
}
