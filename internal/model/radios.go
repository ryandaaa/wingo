package model

// RadioState is the result of an actual WinRT radio query. A network can be
// disconnected while its radio is enabled. Disabled means hardware/policy
// prevents changing it, not an ordinary software off state.
type RadioState struct{ Known, On, CanChange bool }
type RadioDetails struct {
	WiFi, Bluetooth RadioState
	Busy            bool
	Status          string
}
type RadioObservation struct{ Kind, State int32 }

func RadioAggregate(rows []RadioObservation, kind int32) RadioState {
	result := RadioState{}
	for _, r := range rows {
		if r.Kind != kind {
			continue
		}
		if !result.Known {
			result.Known = true
			result.CanChange = true
		}
		if r.State == 1 {
			result.On = true
		}
		if r.State != 1 && r.State != 2 {
			result.CanChange = false
		}
	}
	return result
}
