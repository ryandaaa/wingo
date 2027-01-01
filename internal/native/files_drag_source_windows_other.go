//go:build windows && !amd64

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
)

func nativeFileDrag(uintptr, string, []model.Entry) (bool, error) {
	return false, errors.New("Native file drag requires Windows x64")
}
