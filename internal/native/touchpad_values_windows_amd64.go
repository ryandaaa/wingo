//go:build windows && amd64

package native

import (
	"errors"
	"runtime"
	"sort"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
)

var (
	touchpadGetValueCaps  = touchpadHID.NewProc("HidP_GetValueCaps")
	touchpadGetUsageValue = touchpadHID.NewProc("HidP_GetUsageValue")
	touchpadGetUsages     = touchpadHID.NewProc("HidP_GetUsages")
)

const hidSuccess = 0x00110000

// HIDP_VALUE_CAPS on amd64; both union variants are eight USHORTs.
type touchpadValueCaps struct {
	Page                                                             uint16
	ReportID, Alias                                                  uint8
	BitField, Link, LinkUsage, LinkPage                              uint16
	Range, StringRange, DesignatorRange, Absolute, HasNull, Reserved uint8
	BitSize, ReportCount                                             uint16
	Reserved2                                                        [5]uint16
	UnitsExp, Units                                                  uint32
	LogicalMin, LogicalMax, PhysicalMin, PhysicalMax                 int32
	UsageUnion                                                       [8]uint16
}

func (c touchpadValueCaps) hasUsage(page, usage uint16) bool {
	if c.Page != page || c.Alias != 0 || c.BitSize == 0 || c.BitSize > 32 || c.ReportCount == 0 {
		return false
	}
	if c.Range == 0 {
		return c.ReportCount == 1 && c.UsageUnion[0] == usage
	}
	lo, hi := c.UsageUnion[0], c.UsageUnion[1]
	return hi >= lo && uint32(hi)-uint32(lo)+1 == uint32(c.ReportCount) && usage >= lo && usage <= hi
}

type touchpadFingerLayout struct {
	Link uint16
	X, Y touchpadAxis
}
type touchpadReportLayout struct {
	Device      uint64
	ReportBytes uint16
	ReportID    uint8
	Slots       []touchpadFingerLayout
	preparsed   []uint64
}

func buildTouchpadReportLayout(d precisionTouchpadLayout) (touchpadReportLayout, error) {
	bad := func() (touchpadReportLayout, error) {
		return touchpadReportLayout{}, errors.New("unsupported touchpad contact descriptor")
	}
	if d.Device == 0 || len(d.Preparsed) == 0 || d.ValueCaps == 0 || d.ValueCaps > 256 || d.ReportBytes == 0 || touchpadGetValueCaps.Find() != nil || touchpadGetUsageValue.Find() != nil || touchpadGetUsages.Find() != nil {
		return bad()
	}
	n := d.ValueCaps
	caps := make([]touchpadValueCaps, n)
	r, _, _ := touchpadGetValueCaps.Call(0, uintptr(unsafe.Pointer(&caps[0])), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&d.Preparsed[0])))
	runtime.KeepAlive(d.Preparsed)
	if uint32(r) != hidSuccess || n == 0 || int(n) > len(caps) {
		return bad()
	}
	caps = caps[:n]
	// Top-level ContactCount and ScanTime must belong to one unambiguous report.
	found := false
	var reportID uint8
	for _, c := range caps {
		if c.Link != 0 || !c.hasUsage(0x0d, 0x54) {
			continue
		}
		if found {
			return bad()
		}
		found, reportID = true, c.ReportID
	}
	if !found {
		return bad()
	}
	scan := 0
	for _, c := range caps {
		if c.Link == 0 && c.ReportID == reportID && c.hasUsage(0x0d, 0x56) {
			scan++
		}
	}
	if scan != 1 {
		return bad()
	}
	find := func(link, page, usage uint16) (touchpadValueCaps, bool) {
		var v touchpadValueCaps
		n := 0
		for _, c := range caps {
			if c.Link == link && c.ReportID == reportID && c.hasUsage(page, usage) {
				v = c
				n++
			}
		}
		return v, n == 1
	}
	var slots []touchpadFingerLayout
	seen := map[uint16]bool{}
	for _, c := range caps {
		if c.ReportID != reportID || c.Link == 0 || c.LinkPage != 0x0d || c.LinkUsage != 0x22 || !c.hasUsage(0x01, 0x30) || seen[c.Link] {
			continue
		}
		seen[c.Link] = true
		x, okx := find(c.Link, 0x01, 0x30)
		y, oky := find(c.Link, 0x01, 0x31)
		_, okid := find(c.Link, 0x0d, 0x51)
		if !okx || !oky || !okid {
			return bad()
		}
		ax, okx := physicalTouchpadAxis(x.LogicalMin, x.LogicalMax, x.PhysicalMin, x.PhysicalMax, x.Units, x.UnitsExp)
		ay, oky := physicalTouchpadAxis(y.LogicalMin, y.LogicalMax, y.PhysicalMin, y.PhysicalMax, y.Units, y.UnitsExp)
		if !okx || !oky {
			return bad()
		}
		slots = append(slots, touchpadFingerLayout{c.Link, ax, ay})
	}
	if len(slots) == 0 || len(slots) > maxTouchpadContacts {
		return bad()
	}
	sort.Slice(slots, func(i, j int) bool { return slots[i].Link < slots[j].Link })
	return touchpadReportLayout{d.Device, d.ReportBytes, reportID, slots, d.Preparsed}, nil
}

// Called only on a report of this verified device; no registration or
// dispatch occurs here. Unknown/malformed reports reset the assembler;
// caller must cancel any active gesture, never fabricate a release.
func (l touchpadReportLayout) decode(report []byte, a *touchpadFrameAssembler) ([]model.TouchpadContact, bool, error) {
	bad := func() ([]model.TouchpadContact, bool, error) {
		a.reset()
		return nil, false, errors.New("invalid precision touchpad contact report")
	}
	if l.Device == 0 || len(l.preparsed) == 0 || len(l.Slots) == 0 || len(report) == 0 || len(report) != int(l.ReportBytes) || report[0] != l.ReportID {
		return bad()
	}
	pp := uintptr(unsafe.Pointer(&l.preparsed[0]))
	rp := uintptr(unsafe.Pointer(&report[0]))
	value := func(page, link, usage uint16) (uint32, bool) {
		var v uint32
		r, _, _ := touchpadGetUsageValue.Call(0, uintptr(page), uintptr(link), uintptr(usage), uintptr(unsafe.Pointer(&v)), pp, rp, uintptr(len(report)))
		return v, uint32(r) == hidSuccess
	}
	defer runtime.KeepAlive(l.preparsed)
	defer runtime.KeepAlive(report)
	count, okc := value(0x0d, 0, 0x54)
	scan, oks := value(0x0d, 0, 0x56)
	if !okc || !oks || count > maxTouchpadContacts {
		return bad()
	}
	need, err := a.begin(int(count), scan, len(l.Slots))
	if err != nil {
		return nil, false, err
	}
	var slots [maxTouchpadContacts]touchpadSlot
	for i := 0; i < need; i++ {
		f := l.Slots[i]
		id, okid := value(0x0d, f.Link, 0x51)
		x, okx := value(0x01, f.Link, 0x30)
		y, oky := value(0x01, f.Link, 0x31)
		if !okid || !okx || !oky {
			return bad()
		}
		mx, okx := f.X.position(x)
		my, oky := f.Y.position(y)
		if !okx || !oky {
			return bad()
		}
		var usages [32]uint16
		n := uint32(len(usages))
		r, _, _ := touchpadGetUsages.Call(0, 0x0d, uintptr(f.Link), uintptr(unsafe.Pointer(&usages[0])), uintptr(unsafe.Pointer(&n)), pp, rp, uintptr(len(report)))
		if uint32(r) != hidSuccess || n > uint32(len(usages)) {
			return bad()
		}
		var tip, confidence bool
		for _, u := range usages[:n] {
			tip = tip || u == 0x42
			confidence = confidence || u == 0x47
		}
		slots[i] = touchpadSlot{model.TouchpadContact{ID: id, X: mx, Y: my}, tip, confidence}
	}
	return a.append(slots[:need])
}
