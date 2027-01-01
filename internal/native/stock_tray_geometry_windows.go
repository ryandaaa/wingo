//go:build windows

package native

import (
	"errors"
	"strings"
	"syscall"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
)

type stockTrayGeometryContext struct {
	pid         uint32
	primary     uintptr
	seenPrimary bool
	invalid     bool
	rects       []model.Bounds
}

var stockTrayGeometryContexts callbackRegistry[stockTrayGeometryContext]
var stockTrayGeometryCallback = syscall.NewCallback(func(hwnd, token uintptr) uintptr {
	c, ok := stockTrayGeometryContexts.get(token)
	if !ok {
		return 0
	}
	var pid uint32
	pWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid != c.pid {
		return 1
	}
	class := strings.ToLower(windowClass(hwnd))
	if class != "shell_traywnd" && class != "shell_secondarytraywnd" {
		return 1
	}
	if class == "shell_traywnd" {
		if hwnd != c.primary || c.seenPrimary {
			c.invalid = true
			return 0
		}
		c.seenPrimary = true
	}
	if len(c.rects) >= 8 {
		c.invalid = true
		return 0
	}
	var r rect
	if got, _, _ := pWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); got == 0 {
		c.invalid = true
		return 0
	}
	if r.R > r.L && r.B > r.T {
		c.rects = append(c.rects, asBounds(r))
	}
	return 1
})

// The only accepted geometry is from the exact verified stock Explorer
// process, not a similarly named window belonging to another owner.
func verifiedStockTrayRects() ([]model.Bounds, error) {
	pid, identity, e := requireStockExplorer()
	if e != nil {
		return nil, e
	}
	tray, trayPID := stockShellSnapshot()
	if tray == 0 || trayPID != pid {
		return nil, errors.New("stock tray changed")
	}
	ctx := &stockTrayGeometryContext{pid: pid, primary: tray}
	token := stockTrayGeometryContexts.add(ctx)
	defer stockTrayGeometryContexts.remove(token)
	if ret, _, _ := pEnumWindows.Call(stockTrayGeometryCallback, token); ret == 0 || ctx.invalid || !ctx.seenPrimary {
		return nil, errors.New("stock tray geometry could not be verified")
	}
	after, trayPID := stockShellSnapshot()
	current, id, e := requireStockExplorer()
	if e != nil || after != tray || trayPID != pid || current != pid || id.Started != identity.Started || !strings.EqualFold(id.Path, identity.Path) {
		return nil, errors.New("stock Explorer changed during geometry observation")
	}
	return ctx.rects, nil
}
