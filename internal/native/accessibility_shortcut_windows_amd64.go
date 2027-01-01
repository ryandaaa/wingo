//go:build windows && amd64

package native

import (
	"fmt"
	"unsafe"
)

var pAccessInput = user32.NewProc("SendInput")
var pAccessAsyncKey = user32.NewProc("GetAsyncKeyState")

type accessKey struct {
	VK, Scan    uint16
	Flags, Time uint32
	_           uint32
	Extra       uintptr
}
type accessInput struct {
	Kind     uint32
	_        uint32
	Keyboard accessKey
	_        [8]byte
}

var _ [40 - unsafe.Sizeof(accessInput{})]byte
var _ [unsafe.Sizeof(accessInput{}) - 40]byte

// Only documented Windows-wide accessibility chords, triggered by an
// explicit corresponding UI switch. Never terminate the accessibility app,
// synthesize text or send arbitrary user input.
func assistiveShortcut(name string, on bool) error {
	var keys []uint16
	switch name {
	case "narrator":
		keys = []uint16{0x5b, 0x11, 0x0d}
	case "magnifier":
		if on {
			keys = []uint16{0x5b, 0x1b}
		} else {
			keys = []uint16{0x5b, 0xbb}
		}
	default:
		return fmt.Errorf("Unsupported accessibility shortcut")
	}
	for _, key := range []uintptr{0x10, 0x11, 0x12, 0x5b, 0x5c, uintptr(keys[len(keys)-1])} {
		if r, _, _ := pAccessAsyncKey.Call(key); int16(r) < 0 {
			return fmt.Errorf("Release keyboard keys and try again")
		}
	}
	event := func(k uint16, up bool) accessInput {
		flag := uint32(0)
		if up {
			flag = 2
		}
		if k == 0x5b {
			flag |= 1
		}
		return accessInput{Kind: 1, Keyboard: accessKey{VK: k, Flags: flag}}
	}
	inputs := make([]accessInput, 0, len(keys)*2)
	for _, k := range keys {
		inputs = append(inputs, event(k, false))
	}
	for i := len(keys) - 1; i >= 0; i-- {
		inputs = append(inputs, event(keys[i], true))
	}
	count, _, _ := pAccessInput.Call(uintptr(len(inputs)), uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(accessInput{}))
	if count != uintptr(len(inputs)) {
		// Release only the keys in this explicit requested shortcut if the
		// OS accepted a partial sequence. The held-key check above prevents
		// releasing a modifier the person was already holding.
		if count > 0 {
			release := inputs[len(keys):]
			pAccessInput.Call(uintptr(len(release)), uintptr(unsafe.Pointer(&release[0])), unsafe.Sizeof(accessInput{}))
		}
		return fmt.Errorf("Windows did not accept the accessibility shortcut")
	}
	return nil
}
