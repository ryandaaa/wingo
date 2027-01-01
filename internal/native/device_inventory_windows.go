//go:build windows

package native

import (
	"errors"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"strings"
	"time"
)

func readDeviceInventory(progress func(int)) model.InventorySnapshot {
	last := time.Time{}
	r := model.InventorySnapshot{}
	set, e := windows.SetupDiGetClassDevsEx(nil, "", 0, windows.DIGCF_PRESENT|windows.DIGCF_ALLCLASSES, 0, "")
	if e != nil {
		r.Error = e.Error()
		return r
	}
	defer windows.SetupDiDestroyDeviceInfoList(set)
	prop := func(d *windows.DevInfoData, k windows.SPDRP) string {
		v, e := set.DeviceRegistryProperty(d, k)
		if e != nil {
			return ""
		}
		s, ok := v.(string)
		if !ok || len(s) > 4096 {
			return ""
		}
		return strings.TrimSpace(s)
	}
	seen := map[string]bool{}
	for i := 0; i < 1024; i++ {
		d, e := set.EnumDeviceInfo(i)
		if errors.Is(e, windows.ERROR_NO_MORE_ITEMS) {
			break
		}
		if e != nil {
			r.Partial = true
			break
		}
		instance, e := set.DeviceInstanceID(d)
		if e != nil || instance == "" || len(instance) > 4096 {
			r.Partial = true
			continue
		}
		id := model.DeviceIdentifier(instance)
		if seen[id] {
			continue
		}
		seen[id] = true
		name := prop(d, windows.SPDRP_FRIENDLYNAME)
		if name == "" {
			name = prop(d, windows.SPDRP_DEVICEDESC)
		}
		if name == "" {
			name = "Unnamed device"
		}
		class := prop(d, windows.SPDRP_CLASS)
		if class == "" {
			class = "Other"
		}
		v := model.InventoryDevice{ID: id, Name: name, Class: class, Instance: instance, Manufacturer: prop(d, windows.SPDRP_MFG), Location: prop(d, windows.SPDRP_LOCATION_INFORMATION), Driver: prop(d, windows.SPDRP_DRIVER)}
		var status, problem uint32
		if e = windows.CM_Get_DevNode_Status(&status, &problem, d.DevInst, 0); e == nil {
			v.Known = true
			v.Started = status&8 != 0
			if status&0x400 != 0 {
				v.Problem = problem
				if v.Problem == 0 {
					v.Known = false
				}
			}
		}
		r.Devices = append(r.Devices, v)
		if progress != nil && time.Since(last) >= 100*time.Millisecond {
			progress(len(r.Devices))
			last = time.Now()
		}
		if i == 1023 {
			r.Partial = true
		}
	}
	return r
}
func (h *host) requestDeviceInventory() {
	if h.inventoryBusy || h.smoke != nil {
		return
	}
	h.inventoryBusy = true
	h.state.Inventory.Loading = true
	h.state.Inventory.Progress = 0
	if h.inventoryResults == nil {
		h.inventoryResults = make(chan model.InventorySnapshot, 1)
	}
	hwnd, ch := h.hwnd, h.inventoryResults
	go func() {
		ch <- readDeviceInventory(func(n int) { h.inventoryProgress.Store(int32(n)); pPostMessage.Call(hwnd, 0x8054, 0, 0) })
		pPostMessage.Call(hwnd, 0x8053, 0, 0)
	}()
}
func (h *host) finishDeviceInventory() {
	select {
	case r := <-h.inventoryResults:
		h.inventoryBusy = false
		h.state.Inventory.Apply(r)
	default:
	}
}
func (h *host) deviceInventoryAction(a string) bool {
	if h.state.Window != "Devices" || !strings.HasPrefix(a, "inventory:") {
		return false
	}
	s := &h.state.Inventory
	switch a {
	case "inventory:refresh":
		h.requestDeviceInventory()
	case "inventory:all":
		s.Class = ""
		s.Scroll = 0
	case "inventory:close-detail":
		s.Selection = ""
	case "inventory:manager":
		if e := shellOpen("devmgmt.msc", h.hwnd); e != nil {
			s.Status = e.Error()
		}
	case "inventory:copy":
		if v, ok := s.Selected(); ok {
			if e := writeClipboard(h.hwnd, v.Instance); e != nil {
				s.Status = e.Error()
			} else {
				s.Status = "Instance ID copied"
			}
		}
	default:
		if class, ok := strings.CutPrefix(a, "inventory:class:"); ok {
			for _, c := range s.Classes() {
				if c == class {
					s.Class = c
					s.Scroll = 0
					s.Selection = ""
				}
			}
		}
		if id, ok := strings.CutPrefix(a, "inventory:select:"); ok {
			for i, v := range s.Filtered() {
				if v.ID == id {
					for _, reg := range h.frame.Scrolls {
						if reg.Path == "@inventory" {
							visible := max(1, int((reg.Rect.H-176)/41))
							if s.Selection != "" {
								visible = max(1, int(reg.Rect.H/41))
							}
							if i >= s.Scroll+visible {
								s.Scroll = max(0, i-visible+1)
							}
							break
						}
					}
					s.Selection = id
					s.Status = fmt.Sprintf("%s selected", v.Name)
					break
				}
			}
		}
	}
	return true
}
