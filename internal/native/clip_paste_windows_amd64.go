//go:build windows && amd64

package native

import (
	"errors"
	"unsafe"
)

func sendClipPasteChord() error {
	for _, k := range []uintptr{0x10, 0x11, 0x12, 0x5b, 0x5c, 'V'} {
		if r, _, _ := pAccessAsyncKey.Call(k); int16(r) < 0 {
			return errors.New("release keyboard modifiers")
		}
	}
	inputs := []accessInput{{Kind: 1, Keyboard: accessKey{VK: 0x11}}, {Kind: 1, Keyboard: accessKey{VK: 'V'}}, {Kind: 1, Keyboard: accessKey{VK: 'V', Flags: 2}}, {Kind: 1, Keyboard: accessKey{VK: 0x11, Flags: 2}}}
	n, _, _ := pAccessInput.Call(4, uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(accessInput{}))
	if n != 4 {
		if n > 0 {
			pAccessInput.Call(2, uintptr(unsafe.Pointer(&inputs[2])), unsafe.Sizeof(accessInput{}))
		}
		return errors.New("paste shortcut not accepted")
	}
	return nil
}
