//go:build windows

package native

import (
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The GUI build has no console. Make a startup failure actionable, while
// leaving the stock shell untouched. Native smoke runs must not wait on UI.
func ReportStartupError(err error) {
	if err == nil || os.Getenv("WINGO_SMOKE_DIR") != "" {
		return
	}
	title, _ := windows.UTF16PtrFromString("WinGo could not start")
	text, e := windows.UTF16PtrFromString(err.Error() + "\n\nIf the Windows taskbar is missing, press Ctrl+Shift+Esc, choose Run new task, and enter explorer.exe.")
	if e != nil {
		return
	}
	pNoteMessage.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
	runtime.KeepAlive(title)
	runtime.KeepAlive(text)
}
