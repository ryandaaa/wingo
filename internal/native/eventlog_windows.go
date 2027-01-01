//go:build windows

package native

import (
	"context"
	"errors"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"time"
	"unsafe"
)

var evtDLL = windows.NewLazySystemDLL("wevtapi.dll")
var pEvtQuery = evtDLL.NewProc("EvtQuery")
var pEvtNext = evtDLL.NewProc("EvtNext")
var pEvtRender = evtDLL.NewProc("EvtRender")
var pEvtClose = evtDLL.NewProc("EvtClose")
var pEvtPublisher = evtDLL.NewProc("EvtOpenPublisherMetadata")
var pEvtMessage = evtDLL.NewProc("EvtFormatMessage")

func openEventQuery(channel, xpath string) (uintptr, error) {
	if !model.ValidEventChannel(channel) && channel != model.BootLogChannel {
		return 0, errors.New("Unsupported local event channel")
	}
	if e := pEvtQuery.Find(); e != nil {
		return 0, e
	}
	p, _ := windows.UTF16PtrFromString(channel)
	q, _ := windows.UTF16PtrFromString(xpath)
	// Local channel path and reverse order; no remote session or log mutation.
	h, _, e := pEvtQuery.Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(q)), 0x201)
	if h == 0 {
		return 0, e
	}
	return h, nil
}
func renderEventXMLRaw(evt uintptr) ([]byte, error) {
	var required, props uint32
	pEvtRender.Call(0, evt, 1, 0, 0, uintptr(unsafe.Pointer(&required)), uintptr(unsafe.Pointer(&props)))
	if required < 2 || required > model.MaxEventXML || required%2 != 0 {
		return nil, errors.New("Event XML unavailable or too large")
	}
	buf := make([]uint16, required/2)
	ok, _, e := pEvtRender.Call(0, evt, 1, uintptr(required), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&required)), uintptr(unsafe.Pointer(&props)))
	if ok == 0 || required > uint32(len(buf))*2 {
		return nil, fmt.Errorf("Event render: %v", e)
	}
	return []byte(windows.UTF16ToString(buf)), nil
}
func renderEventXML(evt uintptr) (model.EventDetail, error) {
	raw, e := renderEventXMLRaw(evt)
	if e != nil {
		return model.EventDetail{}, e
	}
	return model.ParseEventXML(raw)
}
func readEventSnapshot(ctx context.Context, channel string, progress func(int)) model.EventSnapshot {
	out := model.EventSnapshot{Channel: channel}
	q, e := openEventQuery(channel, "*")
	if e != nil {
		out.Error = e.Error()
		return out
	}
	defer pEvtClose.Call(q)
	last := time.Time{}
	seen := map[string]bool{}
	for calls := 0; calls < 32 && len(out.Events) < model.MaxEventRecords; calls++ {
		if ctx.Err() != nil {
			out.Partial = true
			out.Canceled = true
			break
		}
		var handles [16]uintptr
		var n uint32
		ok, _, e := pEvtNext.Call(q, uintptr(min(16, model.MaxEventRecords-len(out.Events))), uintptr(unsafe.Pointer(&handles[0])), 500, 0, uintptr(unsafe.Pointer(&n)))
		if n > 16 {
			out.Partial = true
			break
		}
		if ok == 0 && n == 0 {
			if e == windows.ERROR_NO_MORE_ITEMS {
				break
			}
			if len(out.Events) == 0 {
				out.Error = fmt.Sprintf("Event read: %v", e)
			} else {
				out.Partial = true
			}
			break
		}
		for _, evt := range handles[:n] {
			if evt == 0 {
				continue
			}
			d, e := renderEventXML(evt)
			pEvtClose.Call(evt)
			if e != nil || d.Record.Channel != channel {
				out.Partial = true
				continue
			}
			key := d.Record.ActionID()
			if seen[key] {
				continue
			}
			seen[key] = true
			out.Events = append(out.Events, d.Record)
		}
		if progress != nil && time.Since(last) >= 100*time.Millisecond {
			progress(len(out.Events))
			last = time.Now()
		}
		if n == 0 {
			break
		}
		if len(out.Events) >= model.MaxEventRecords || calls == 31 {
			out.Partial = true
		}
	}
	if ctx.Err() != nil {
		out.Canceled = true
		out.Partial = true
	}
	return out
}
func formatEventMessage(evt uintptr, provider string) string {
	if pEvtPublisher.Find() != nil || pEvtMessage.Find() != nil {
		return ""
	}
	name, e := windows.UTF16PtrFromString(provider)
	if e != nil {
		return ""
	}
	meta, _, _ := pEvtPublisher.Call(0, uintptr(unsafe.Pointer(name)), 0, 0, 0)
	if meta == 0 {
		return ""
	}
	defer pEvtClose.Call(meta)
	var required uint32
	pEvtMessage.Call(meta, evt, 0, 0, 0, 1, 0, 0, uintptr(unsafe.Pointer(&required)))
	if required == 0 || required > 16000 {
		return ""
	}
	b := make([]uint16, required)
	ok, _, _ := pEvtMessage.Call(meta, evt, 0, 0, 0, 1, uintptr(len(b)), uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&required)))
	if ok == 0 || required > uint32(len(b)) {
		return ""
	}
	return windows.UTF16ToString(b)
}
func readEventDetail(expected model.EventRecord) model.EventDetail {
	out := model.EventDetail{Record: expected}
	q, e := openEventQuery(expected.Channel, fmt.Sprintf("*[System[EventRecordID=%d]]", expected.RecordID))
	if e != nil {
		out.Error = e.Error()
		return out
	}
	defer pEvtClose.Call(q)
	var evt uintptr
	var n uint32
	ok, _, e := pEvtNext.Call(q, 1, uintptr(unsafe.Pointer(&evt)), 750, 0, uintptr(unsafe.Pointer(&n)))
	if ok == 0 || n != 1 || evt == 0 {
		if evt != 0 {
			pEvtClose.Call(evt)
		}
		out.Error = "Event rotated or no longer accessible"
		return out
	}
	defer pEvtClose.Call(evt)
	d, e := renderEventXML(evt)
	if e != nil || !d.Record.Equal(expected) {
		out.Error = "Event changed or is no longer accessible"
		return out
	}
	if d.Message == "" {
		d.Message = formatEventMessage(evt, expected.Provider)
	}
	if d.Message == "" {
		d.Error = "Formatted message unavailable. Showing recorded event data."
	}
	return d
}

type eventJobResult struct {
	Snapshot *model.EventSnapshot
	Detail   *model.EventDetail
}

func (h *host) requestEvents() {
	s := &h.state.EventLog
	if h.eventBusy || h.smoke != nil {
		return
	}
	if !model.ValidEventChannel(s.Channel) {
		s.Channel = "System"
	}
	channel := s.Channel
	ctx, cancel := context.WithCancel(context.Background())
	h.eventCancel = cancel
	s.Loading = true
	s.Progress = 0
	s.Status = ""
	h.eventProgress.Store(nil)
	h.eventBusy = true
	if h.eventResults == nil {
		h.eventResults = make(chan eventJobResult, 1)
	}
	ch, hwnd := h.eventResults, h.hwnd
	go func() {
		snap := readEventSnapshot(ctx, channel, func(n int) {
			h.eventProgress.Store(&readingProgress{Key: channel, Count: n})
			pPostMessage.Call(hwnd, 0x8055, 0, 0)
		})
		ch <- eventJobResult{Snapshot: &snap}
		pPostMessage.Call(hwnd, 0x8056, 0, 0)
	}()
}
func (h *host) requestEventDetail() {
	s := &h.state.EventLog
	if h.eventBusy || h.smoke != nil {
		return
	}
	selected, ok := s.SelectedRecord()
	if !ok {
		return
	}
	h.eventBusy = true
	s.DetailLoading = true
	if h.eventResults == nil {
		h.eventResults = make(chan eventJobResult, 1)
	}
	ch, hwnd := h.eventResults, h.hwnd
	go func() {
		d := readEventDetail(selected)
		ch <- eventJobResult{Detail: &d}
		pPostMessage.Call(hwnd, 0x8056, 0, 0)
	}()
}
func (h *host) finishEventJob() {
	select {
	case result := <-h.eventResults:
		h.eventBusy = false
		s := &h.state.EventLog
		if result.Snapshot != nil {
			if h.eventCancel != nil {
				h.eventCancel()
				h.eventCancel = nil
			}
			if !s.Apply(*result.Snapshot) {
				h.requestEvents()
				return
			}
			if s.Selected != "" {
				h.requestEventDetail()
			}
		}
		if result.Detail != nil {
			if s.Loading {
				h.requestEvents()
				return
			}
			if !s.ApplyDetail(*result.Detail) {
				if s.Loading {
					h.requestEvents()
				} else if s.Selected != "" {
					h.requestEventDetail()
				}
			}
		}
	default:
	}
}
func (h *host) eventAction(a string) bool {
	if h.state.Window != "Events" || len(a) < 6 || a[:6] != "event:" {
		return false
	}
	s := &h.state.EventLog
	switch a {
	case "event:System", "event:Application":
		channel := a[6:]
		if s.Channel == channel {
			return true
		}
		if h.eventCancel != nil {
			h.eventCancel()
		}
		s.Channel = channel
		s.Progress = 0
		s.Status = ""
		s.Selected = ""
		s.Detail = model.EventDetail{}
		s.Scroll = 0
		s.Loading = true
		h.requestEvents()
	case "event:cancel":
		if h.eventCancel != nil {
			h.eventCancel()
			s.Status = "Canceling event read"
		}
	case "event:clear-search":
		s.Query = ""
		s.Scroll = 0
		h.state.SetFocus("events")
	case "event:refresh":
		s.Loading = true
		h.requestEvents()
	case "event:All", "event:Errors", "event:Warnings":
		s.Severity = a[6:]
		s.Scroll = 0
		if _, ok := s.SelectedRecord(); !ok {
			s.Selected = ""
			s.Detail = model.EventDetail{}
		}
	case "event:close-detail":
		s.Selected = ""
		s.Detail = model.EventDetail{}
		s.DetailLoading = false
	case "event:copy":
		if v, ok := s.SelectedRecord(); ok && s.Detail.Record.Equal(v) {
			if e := writeClipboard(h.hwnd, s.Detail.CopyText()); e == nil {
				s.Status = "Event details copied"
			} else {
				s.Status = e.Error()
			}
		}
	case "event:windows":
		if e := shellOpen("eventvwr.msc", h.hwnd); e != nil {
			s.Status = e.Error()
		}
	default:
		if len(a) > 13 && a[:13] == "event:select:" {
			id := a[13:]
			for i, v := range s.Filtered() {
				if v.ActionID() == id {
					s.Selected = id
					s.Detail = model.EventDetail{}
					s.DetailLoading = true
					s.DetailScroll = 0
					for _, reg := range h.frame.Scrolls {
						if reg.Path == "@events" {
							n := max(1, int((reg.Rect.H-190)/39))
							if i >= s.Scroll+n {
								s.Scroll = max(0, i-n+1)
							}
							break
						}
					}
					h.requestEventDetail()
					break
				}
			}
		}
	}
	return true
}
