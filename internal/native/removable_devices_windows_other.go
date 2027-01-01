//go:build windows && !amd64

package native

import (
	"errors"
	"github.com/ryandaaa/wingo/internal/model"
)

func readRemovableInventory() (model.RemovableInventory, error) {
	return model.RemovableInventory{}, errors.New("storage mapping requires Windows x64")
}
func performVerifiedEject(model.EjectCandidate) string { return "Safe removal requires Windows x64" }
