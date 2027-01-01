//go:build windows && !amd64

package native

import "github.com/ryandaaa/wingo/internal/model"

func readOrChangeRadios(kind int32, on bool) model.RadioDetails {
	return model.RadioDetails{Status: "Radio controls unavailable on this architecture."}
}
