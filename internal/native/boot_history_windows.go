//go:build windows

package native

import (
	"context"
	"fmt"
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

func readBootHistory(ctx context.Context, emit func(int)) model.BootHistory {
	out := model.BootHistory{}
	q, e := openEventQuery(model.BootLogChannel, "*[System[(EventID=100 or EventID=101 or EventID=103)]]")
	if e != nil {
		out.Error = "Boot performance log unavailable: " + e.Error()
		return out
	}
	defer pEvtClose.Call(q)
	for out.Progress < 200 {
		if ctx.Err() != nil {
			out.Partial = true
			out.Error = "Boot history read stopped"
			break
		}
		var hs [16]uintptr
		var count uint32
		ok, _, e := pEvtNext.Call(q, uintptr(min(16, 200-out.Progress)), uintptr(unsafe.Pointer(&hs[0])), 500, 0, uintptr(unsafe.Pointer(&count)))
		if count > 16 {
			out.Partial = true
			break
		}
		if ok == 0 && count == 0 {
			if e != windows.ERROR_NO_MORE_ITEMS {
				out.Partial = true
				out.Error = fmt.Sprintf("Boot log read: %v", e)
			}
			break
		}
		for _, ev := range hs[:count] {
			if ev == 0 {
				continue
			}
			raw, e := renderEventXMLRaw(ev)
			pEvtClose.Call(ev)
			out.Progress++
			if e != nil {
				out.Partial = true
				continue
			}
			s, i, e := model.ParseBootEvent(raw)
			if e != nil {
				out.Partial = true
				continue
			}
			out.Add(s, i)
		}
		if emit != nil {
			emit(out.Progress)
		}
		if count == 0 {
			break
		}
	}
	if out.Progress >= 200 {
		out.Partial = true
	}
	out.Sort()
	return out
}
func (h *host) requestBootHistory() {
	if h.state.TaskBoot.Loading || h.smoke != nil {
		return
	}
	s := &h.state.TaskBoot
	s.Loading = true
	s.CancelRequested = false
	s.Error = ""
	s.Progress = 0
	h.taskBootProgress.Store(0)
	if h.taskBootResult == nil {
		h.taskBootResult = make(chan model.BootHistory, 1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	h.taskBootCancel = cancel
	ch, hwnd := h.taskBootResult, h.hwnd
	go func() {
		result := readBootHistory(ctx, func(n int) { h.taskBootProgress.Store(int32(n)); pPostMessage.Call(hwnd, 0x8059, 0, 0) })
		ch <- result
		pPostMessage.Call(hwnd, 0x805a, 0, 0)
	}()
}
func (h *host) finishBootHistory() {
	select {
	case r := <-h.taskBootResult:
		if h.taskBootCancel != nil {
			h.taskBootCancel()
			h.taskBootCancel = nil
		}
		h.state.TaskBoot = r
	default:
	}
}
