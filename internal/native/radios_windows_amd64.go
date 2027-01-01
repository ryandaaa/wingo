//go:build windows && amd64

package native

import (
	"time"
	"unsafe"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
)

// Windows.Devices.Radios.IRadioStatics (Microsoft metadata / windows-rs).
var iidRadioStatics = windows.GUID{Data1: 0x5fb6a12e, Data2: 0x67cb, Data3: 0x46ae, Data4: [8]byte{0xaa, 0xe9, 0x65, 0x91, 0x9f, 0x86, 0xef, 0xf4}}

type observedRadio struct {
	ptr uintptr
	model.RadioObservation
}

func radioList(factory uintptr) ([]observedRadio, error) {
	var op, view uintptr
	if failed(com(factory, 6, uintptr(unsafe.Pointer(&op)))) {
		return nil, errRadio
	}
	if err := winrtAwait(op, unsafe.Pointer(&view), 6*time.Second); err != nil {
		return nil, err
	}
	if view == 0 {
		return nil, errRadio
	}
	defer com(view, 2)
	var n uint32
	if failed(com(view, 7, uintptr(unsafe.Pointer(&n)))) || n > 32 {
		return nil, errRadio
	}
	rows := make([]observedRadio, 0, n)
	for i := uint32(0); i < n; i++ {
		var r uintptr
		if failed(com(view, 6, uintptr(i), uintptr(unsafe.Pointer(&r)))) || r == 0 {
			freeRadios(rows)
			return nil, errRadio
		}
		var kind, state int32
		if failed(com(r, 11, uintptr(unsafe.Pointer(&kind)))) || failed(com(r, 9, uintptr(unsafe.Pointer(&state)))) {
			com(r, 2)
			freeRadios(rows)
			return nil, errRadio
		}
		rows = append(rows, observedRadio{ptr: r, RadioObservation: model.RadioObservation{Kind: kind, State: state}})
	}
	return rows, nil
}
func freeRadios(rows []observedRadio) {
	for _, r := range rows {
		com(r.ptr, 2)
	}
}
func observations(rows []observedRadio) []model.RadioObservation {
	out := make([]model.RadioObservation, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.RadioObservation)
	}
	return out
}
func readOrChangeRadios(kind int32, on bool) model.RadioDetails {
	done, err := winrtStart()
	if err != nil {
		return model.RadioDetails{Status: "Radio controls unavailable."}
	}
	defer done()
	factory, err := winrtFactory("Windows.Devices.Radios.Radio", &iidRadioStatics)
	if err != nil {
		return model.RadioDetails{Status: "Radio controls unavailable."}
	}
	defer com(factory, 2)
	rows, err := radioList(factory)
	if err != nil {
		return model.RadioDetails{Status: "Cannot read radio state. Use Windows settings."}
	}
	defer freeRadios(rows)
	before := observations(rows)
	d := model.RadioDetails{WiFi: model.RadioAggregate(before, 1), Bluetooth: model.RadioAggregate(before, 3)}
	if kind != 1 && kind != 3 {
		return d
	}
	target := model.RadioAggregate(before, kind)
	if !target.Known || !target.CanChange {
		d.Status = "Radio is not controllable. Use Windows settings."
		return d
	}
	// Only initiated by an explicit click, never during a passive snapshot.
	var op uintptr
	var access int32
	if failed(com(factory, 9, uintptr(unsafe.Pointer(&op)))) || winrtAwait(op, unsafe.Pointer(&access), 25*time.Second) != nil || access != 1 {
		d.Status = "Windows did not grant radio control. Use Windows settings."
		return d
	}
	var desired int32 = 2
	if on {
		desired = 1
	}
	ok := true
	for _, r := range rows {
		if r.Kind != kind || r.State == desired {
			continue
		}
		var op uintptr
		var allowed int32
		if failed(com(r.ptr, 6, uintptr(desired), uintptr(unsafe.Pointer(&op)))) || winrtAwait(op, unsafe.Pointer(&allowed), 8*time.Second) != nil || allowed != 1 {
			ok = false
		}
	}
	after, err := radioList(factory)
	if err != nil {
		d.Status = "Radio change requested; final state unavailable."
		d.WiFi = model.RadioState{}
		d.Bluetooth = model.RadioState{}
		return d
	}
	defer freeRadios(after)
	obs := observations(after)
	d.WiFi, d.Bluetooth = model.RadioAggregate(obs, 1), model.RadioAggregate(obs, 3)
	all := false
	for _, r := range obs {
		if r.Kind == kind {
			all = true
			if r.State != desired {
				ok = false
			}
		}
	}
	if !all || !ok {
		d.Status = "At least one radio refused the change. Use Windows settings."
	}
	return d
}
