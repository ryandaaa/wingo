//go:build windows && !amd64

package native

import "errors"

func copyPortableFile(portableRoute, string, *liveFileProgress) error {
	return errors.New("Portable file copy is available only on x64 Windows")
}
