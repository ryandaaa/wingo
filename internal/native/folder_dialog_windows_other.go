//go:build windows && !amd64

package native

import "errors"

func chooseFolder(uintptr, string, string) (string, error) {
	return "", errors.New("Folder picker available in the Windows x64 build")
}
