//go:build windows && !amd64

package native

import "errors"

func sendClipPasteChord() error { return errors.New("paste shortcut unsupported on this architecture") }
