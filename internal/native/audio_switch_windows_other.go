//go:build windows && !amd64

package native

import "fmt"

func switchAudioOutput(string) error {
	return fmt.Errorf("Audio output switching is not supported on this architecture")
}
