//go:build windows

package native

import "github.com/ryandaaa/wingo/internal/model"

func (h *host) startThumbnailWorker() {
	h.thumbJobs = make(chan model.ThumbRequest, 4)
	h.thumbResults = make(chan model.ThumbResult, 8)
	jobs, results, hwnd := h.thumbJobs, h.thumbResults, h.hwnd
	// One decoder at a time: a thumbnail must not spawn more full-size decodes.
	go func() {
		for req := range jobs {
			results <- readLocalThumbnail(req)
			pPostMessage.Call(hwnd, 0x8026, 0, 0)
		}
	}()
}
func (h *host) dispatchThumbnails() {
	if h.thumbJobs == nil {
		return
	}
	t := &h.state.Explorer.Thumbnails
	for _, req := range t.TakeRequests() {
		if req.Key.Edge > 0 {
			h.thumbBacklog = append([]model.ThumbRequest{req}, h.thumbBacklog...)
		} else {
			h.thumbBacklog = append(h.thumbBacklog, req)
		}
	}
	for len(h.thumbBacklog) > 0 {
		req := h.thumbBacklog[0]
		if req.Generation != t.Generation {
			h.thumbBacklog = h.thumbBacklog[1:]
			continue
		}
		select {
		case h.thumbJobs <- req:
			h.thumbBacklog = h.thumbBacklog[1:]
		default:
			return
		}
	}
}
func (h *host) receiveThumbnails() {
	for {
		select {
		case r := <-h.thumbResults:
			h.state.Explorer.Thumbnails.Apply(r)
		default:
			h.dispatchThumbnails()
			return
		}
	}
}
