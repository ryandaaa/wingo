//go:build windows && amd64

package native

import (
	"context"
	"runtime"
	"sort"
	"strings"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Microsoft windows-rs generated WinRT metadata, not a private database or
// undocumented service: Windows.UI.Notifications.Management.
var iidNotificationStatics = windows.GUID{Data1: 0xff6123cf, Data2: 0x4386, Data3: 0x4aa3, Data4: [8]byte{0xb7, 0x3d, 0xb8, 0x04, 0xe5, 0xb6, 0x3b, 0x23}}

func notificationObject(obj uintptr, slot int, args ...uintptr) uintptr {
	var value uintptr
	var hr uintptr
	switch len(args) {
	case 0:
		hr = com(obj, slot, uintptr(unsafe.Pointer(&value)))
	case 1:
		hr = com(obj, slot, args[0], uintptr(unsafe.Pointer(&value)))
	default:
		return 0
	}
	runtime.KeepAlive(&value)
	if failed(hr) {
		return 0
	}
	return value
}
func notificationListener() uintptr {
	factory, err := winrtFactory("Windows.UI.Notifications.Management.UserNotificationListener", &iidNotificationStatics)
	if err != nil {
		return 0
	}
	defer com(factory, 2)
	return notificationObject(factory, 6)
}
func noticeAccess(listener uintptr) int32 {
	var access int32
	if failed(com(listener, 7, uintptr(unsafe.Pointer(&access)))) {
		return -1
	}
	return access
}

// RequestAccessAsync MUST be called on the actual UI thread. It is not
// synchronously awaited: native WM_TIMER polls IAsyncInfo, leaving the event
// loop free for the OS consent UI and allowing the panel to close.
func (h *host) beginNotificationConsent() {
	inbox := &h.state.WindowsInbox
	n := &h.notices
	inbox.ClearRows()
	inbox.Status = ""
	inbox.Enabled = false
	inbox.Busy = true
	if roInit.Find() != nil {
		h.finishNotificationConsent(-1)
		return
	}
	hr, _, _ := roInit.Call(0) // RO_INIT_SINGLETHREADED
	if failed(hr) {
		h.finishNotificationConsent(-1)
		return
	}
	n.initialized = true
	listener := notificationListener()
	if listener == 0 {
		h.finishNotificationConsent(-1)
		return
	}
	if status := noticeAccess(listener); status != 0 {
		com(listener, 2)
		h.finishNotificationConsent(status)
		return
	}
	n.op = notificationObject(listener, 6)
	com(listener, 2)
	if n.op == 0 {
		h.finishNotificationConsent(-1)
		return
	}
	if failed(com(n.op, 0, uintptr(unsafe.Pointer(&iidAsyncInfo)), uintptr(unsafe.Pointer(&n.info)))) || n.info == 0 {
		h.finishNotificationConsent(-1)
		return
	}
	n.deadline = time.Now().Add(90 * time.Second)
	if id, _, _ := pSetTimer.Call(h.hwnd, 8, 120, 0); id == 0 {
		h.finishNotificationConsent(-1)
	}
}
func (h *host) pollNotificationConsent() {
	n := &h.notices
	if n.op == 0 || n.info == 0 {
		h.finishNotificationConsent(-1)
		return
	}
	var status uint32
	if failed(com(n.info, 7, uintptr(unsafe.Pointer(&status)))) {
		h.finishNotificationConsent(-1)
		return
	}
	if status == 1 {
		var access int32
		if failed(com(n.op, 8, uintptr(unsafe.Pointer(&access)))) {
			access = -1
		}
		h.finishNotificationConsent(access)
	} else if status != 0 || time.Now().After(n.deadline) {
		h.finishNotificationConsent(-1)
	}
}
func (h *host) closeNotificationConsent(cancel bool) {
	n := &h.notices
	if h.hwnd != 0 {
		pKillTimer.Call(h.hwnd, 8)
	}
	if n.info != 0 {
		if cancel {
			com(n.info, 9)
		}
		com(n.info, 10)
		com(n.info, 2)
		n.info = 0
	}
	if n.op != 0 {
		com(n.op, 2)
		n.op = 0
	}
	if n.initialized {
		roUninit.Call()
		n.initialized = false
	}
}
func (h *host) finishNotificationConsent(access int32) {
	h.closeNotificationConsent(access < 0)
	inbox := &h.state.WindowsInbox
	inbox.Busy = false
	inbox.Enabled = access == 1
	h.notices.attempted = false
	switch access {
	case 1:
		inbox.Status = ""
	case 2:
		inbox.Status = "Windows denied notification access"
	default:
		inbox.Status = "Notification access unavailable in this Windows build"
	}
}
func notificationIdentity(n uintptr) (id uint32, created int64, ok bool) {
	if n == 0 {
		return
	}
	ok = !failed(com(n, 8, uintptr(unsafe.Pointer(&id)))) && !failed(com(n, 9, uintptr(unsafe.Pointer(&created)))) && created > 0
	return
}
func parseWindowsNotice(obj uintptr) (model.WindowsNotice, bool) {
	id, created, ok := notificationIdentity(obj)
	if !ok {
		return model.WindowsNotice{}, false
	}
	row := model.WindowsNotice{ID: id, Created: created}
	if app := notificationObject(obj, 7); app != 0 {
		if display := notificationObject(app, 8); display != 0 {
			row.App = winrtString(display, 6)
			com(display, 2)
		}
		com(app, 2)
	}
	notification := notificationObject(obj, 6)
	if notification == 0 {
		return row, false
	}
	defer com(notification, 2)
	visual := notificationObject(notification, 8)
	if visual == 0 {
		return row, false
	}
	defer com(visual, 2)
	// Request generic toast binding explicitly, fallback to first visual binding.
	wide, _ := windows.UTF16FromString("ToastGeneric")
	var hs uintptr
	var binding uintptr
	hr, _, _ := winCreateString.Call(uintptr(unsafe.Pointer(&wide[0])), uintptr(len(wide)-1), uintptr(unsafe.Pointer(&hs)))
	runtime.KeepAlive(wide)
	if !failed(hr) {
		binding = notificationObject(visual, 9, hs)
		winDeleteString.Call(hs)
	}
	if binding == 0 {
		if vec := notificationObject(visual, 8); vec != 0 {
			binding = notificationObject(vec, 6, 0)
			com(vec, 2)
		}
	}
	if binding == 0 {
		return row, false
	}
	defer com(binding, 2)
	texts := notificationObject(binding, 11)
	if texts == 0 {
		return row, false
	}
	defer com(texts, 2)
	var length uint32
	if failed(com(texts, 7, uintptr(unsafe.Pointer(&length)))) {
		return row, false
	}
	parts := make([]string, 0, min(int(length), 8))
	for i := uint32(0); i < min(length, 8); i++ {
		if text := notificationObject(texts, 6, uintptr(i)); text != 0 {
			if v := strings.TrimSpace(winrtString(text, 6)); v != "" {
				parts = append(parts, v)
			}
			com(text, 2)
		}
	}
	if len(parts) > 0 {
		row.Title = parts[0]
		row.Body = strings.Join(parts[1:], " ")
	}
	row = row.Sanitized()
	return row, row.App != "" && (row.Title != "" || row.Body != "")
}
func notificationSnapshot(ctx context.Context, remove *model.WindowsNotice) notificationResult {
	failure := notificationResult{Status: "Windows notification listener unavailable"}
	if ctx.Err() != nil {
		return failure
	}
	done, err := winrtStart()
	if err != nil {
		return failure
	}
	defer done()
	listener := notificationListener()
	if listener == 0 {
		return failure
	}
	defer com(listener, 2)
	if noticeAccess(listener) != 1 {
		failure.Status = "Windows notification access is not allowed"
		return failure
	}
	out := notificationResult{Allowed: true}
	if remove != nil {
		// No clear-all, no click activation, no private app identifiers.
		obj := notificationObject(listener, 11, uintptr(remove.ID))
		id, ct, ok := notificationIdentity(obj)
		if obj != 0 {
			com(obj, 2)
		}
		if !ok || id != remove.ID || ct != remove.Created {
			out.Status = "Notification changed or was already dismissed"
		} else if failed(com(listener, 13, uintptr(remove.ID))) {
			out.Status = "Windows could not dismiss this notification"
		}
	}
	if ctx.Err() != nil {
		return out
	}
	op := notificationObject(listener, 10, 1 /* Toast */)
	var vector uintptr
	if winrtAwaitContext(ctx, op, unsafe.Pointer(&vector), 8*time.Second) != nil || vector == 0 {
		out.Status = "Windows could not read notifications"
		return out
	}
	defer com(vector, 2)
	var total uint32
	if failed(com(vector, 7, uintptr(unsafe.Pointer(&total)))) {
		out.Status = "Windows could not enumerate notifications"
		return out
	}
	// Read only identity/time before selecting latest entries. Avoid parsing
	// arbitrary old private toast bodies or retaining more than displayed.
	type candidate struct {
		index   uint32
		created int64
	}
	count := min(total, 1024)
	out.Partial = count < total
	candidates := make([]candidate, 0, count)
	for i := uint32(0); i < count && ctx.Err() == nil; i++ {
		if obj := notificationObject(vector, 6, uintptr(i)); obj != 0 {
			_, created, ok := notificationIdentity(obj)
			com(obj, 2)
			if ok {
				candidates = append(candidates, candidate{i, created})
			} else {
				out.Partial = true
			}
		} else {
			out.Partial = true
		}
	}
	sort.SliceStable(candidates, func(a, b int) bool { return candidates[a].created > candidates[b].created })
	for _, v := range candidates {
		if ctx.Err() != nil {
			return notificationResult{Allowed: true}
		}
		if len(out.Rows) >= model.MaxNotices {
			out.Partial = true
			break
		}
		if obj := notificationObject(vector, 6, uintptr(v.index)); obj != 0 {
			row, ok := parseWindowsNotice(obj)
			com(obj, 2)
			if ok {
				out.Rows = append(out.Rows, row)
			} else {
				out.Partial = true
			}
		} else {
			out.Partial = true
		}
	}
	// Windows can revoke access during the call and silently return no data.
	if noticeAccess(listener) != 1 {
		return notificationResult{Status: "Windows notification access was revoked"}
	}
	return out
}
