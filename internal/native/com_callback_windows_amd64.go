//go:build windows && amd64

package native

import "golang.org/x/sys/windows"

// Shared native allocation and IUnknown/IAgileObject identities for
// reference-counted callbacks. The callback object must never hold Go pointers.
var iidCallbackUnknown = windows.GUID{Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
var iidCallbackAgile = windows.GUID{Data1: 0x94ea2b94, Data2: 0xe9cc, Data3: 0x49e0, Data4: [8]byte{0xc0, 0xff, 0xee, 0x64, 0xca, 0x8f, 0x5b, 0x90}}
var pCallbackAlloc = ole32.NewProc("CoTaskMemAlloc")
var pCallbackFree = ole32.NewProc("CoTaskMemFree")
