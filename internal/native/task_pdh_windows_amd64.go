//go:build windows && amd64

package native

import (
	"encoding/binary"
	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"math"
	"sync"
	"unicode/utf16"
	"unsafe"
)

var pdh = windows.NewLazySystemDLL("pdh.dll")
var pdhOpen = pdh.NewProc("PdhOpenQueryW")
var pdhAdd = pdh.NewProc("PdhAddEnglishCounterW")
var pdhCollect = pdh.NewProc("PdhCollectQueryData")
var pdhArray = pdh.NewProc("PdhGetFormattedCounterArrayW")
var pdhValue = pdh.NewProc("PdhGetFormattedCounterValue")
var pdhClose = pdh.NewProc("PdhCloseQuery")

type taskCounterSampler struct {
	mu       sync.Mutex
	query    uintptr
	counters [3]uintptr
	started  bool
	disabled bool
}

func (s *taskCounterSampler) init() {
	if s.query != 0 || s.disabled {
		return
	}
	if pdhOpen.Find() != nil || pdhAdd.Find() != nil || pdhArray.Find() != nil {
		s.disabled = true
		return
	}
	if r, _, _ := pdhOpen.Call(0, 0, uintptr(unsafe.Pointer(&s.query))); uint32(r) != 0 || s.query == 0 {
		s.disabled = true
		return
	}
	for i, path := range []string{`\GPU Engine(*)\Utilization Percentage`, `\Network Interface(*)\Bytes Total/sec`, `\PhysicalDisk(_Total)\% Idle Time`} {
		p, _ := windows.UTF16PtrFromString(path)
		var counter uintptr
		if r, _, _ := pdhAdd.Call(s.query, uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&counter))); uint32(r) == 0 {
			s.counters[i] = counter
		}
	}
}
func (s *taskCounterSampler) sample(out *model.ProcessSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.init()
	if s.query == 0 {
		return
	}
	if r, _, _ := pdhCollect.Call(s.query); uint32(r) != 0 {
		return
	}
	if !s.started {
		s.started = true
		return
	}
	gpu, per, known := model.GPUCounterUsage(pdhCounterArray(s.counters[0]))
	if known {
		out.GPU, out.GPUKnown = gpu, true
		for i := range out.Processes {
			if v, ok := per[out.Processes[i].PID]; ok {
				out.Processes[i].GPU = v
				out.Processes[i].GPUKnown = true
			}
		}
	}
	if v, ok := model.NetworkCounterRate(pdhCounterArray(s.counters[1])); ok {
		out.Network, out.NetworkKnown = v, true
	}
	if counter := s.counters[2]; counter != 0 {
		var value struct {
			Status uint32
			_      uint32
			Double float64
		}
		if r, _, _ := pdhValue.Call(counter, 0x200, 0, uintptr(unsafe.Pointer(&value))); uint32(r) == 0 && (value.Status == 0 || value.Status == 1) && !math.IsNaN(value.Double) && !math.IsInf(value.Double, 0) {
			out.DiskBusy = max(0., min(100., 100-value.Double))
			out.DiskBusyKnown = true
		}
	}

}

// The PDH buffer is caller-owned and all pointer values are checked to be
// within that buffer before decoding. Never fabricate missing samples.
func pdhCounterArray(counter uintptr) []model.NamedCounter {
	if counter == 0 {
		return nil
	}
	var size, count uint32
	r, _, _ := pdhArray.Call(counter, 0x200, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	if uint32(r) != 0x800007D2 || size < 24 || size > 2<<20 {
		return nil
	}
	buf := make([]byte, size)
	r, _, _ = pdhArray.Call(counter, 0x200, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0])))
	if uint32(r) != 0 || size > uint32(len(buf)) || count > 8192 || uint64(count)*24 > uint64(size) {
		return nil
	}
	base := uintptr(unsafe.Pointer(&buf[0]))
	end := base + uintptr(size)
	u := binary.LittleEndian
	out := make([]model.NamedCounter, 0, count)
	for i := uint32(0); i < count; i++ {
		pos := int(i) * 24
		item := buf[pos : pos+24]
		ptr := uintptr(u.Uint64(item))
		status := u.Uint32(item[8:12])
		if status != 0 && status != 1 || ptr < base || ptr >= end || ptr%2 != 0 {
			continue
		}
		off := int(ptr - base)
		if off < int(count)*24 {
			continue
		}
		units := []uint16{}
		terminated := false
		for k := off; k+1 < int(size) && len(units) < 4096; k += 2 {
			x := u.Uint16(buf[k : k+2])
			if x == 0 {
				terminated = true
				break
			}
			units = append(units, x)
		}
		if !terminated {
			continue
		}
		value := math.Float64frombits(u.Uint64(item[16:24]))
		if math.IsNaN(value) || math.IsInf(value, 0) {
			continue
		}
		out = append(out, model.NamedCounter{Name: string(utf16.Decode(units)), Value: value})
	}
	return out
}
func (s *taskCounterSampler) close() {
	if !s.mu.TryLock() {
		return
	}
	defer s.mu.Unlock()
	if s.query != 0 {
		pdhClose.Call(s.query)
		s.query = 0
	}
	s.disabled = true
}
