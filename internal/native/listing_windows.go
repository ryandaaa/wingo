//go:build windows

package native

import "github.com/ryandaaa/wingo/internal/model"

func (h *host) startListingWorkers() {
	h.listingResults = make(chan model.ListingResult, 32)
	h.listingJobs = make(chan model.ListingRequest, 16)
	jobs, results, hwnd := h.listingJobs, h.listingResults, h.hwnd
	for i := 0; i < 3; i++ {
		go func() {
			for r := range jobs {
				results <- model.ReadListingObserved(r, func(progress model.ListingResult) {
					results <- progress
					pPostMessage.Call(hwnd, 0x8012, 0, 0)
				})
				pPostMessage.Call(hwnd, 0x8012, 0, 0)
			}
		}()
	}
}
func (h *host) dispatchListings() {
	if h.listingJobs == nil {
		return
	}
	h.listingBacklog = append(h.listingBacklog, h.state.Explorer.TakeRequests()...)
	for len(h.listingBacklog) > 0 {
		r := h.listingBacklog[0]
		if r.Generation != h.state.Explorer.Listing.Generation {
			h.listingBacklog = h.listingBacklog[1:]
			continue
		}
		select {
		case h.listingJobs <- r:
			h.listingBacklog = h.listingBacklog[1:]
		default:
			return
		}
	}
}
func (h *host) receiveListings() {
	for {
		select {
		case r := <-h.listingResults:
			h.state.Explorer.ApplyListing(r)
		default:
			h.dispatchListings()
			return
		}
	}
}
