package model

// Power modes correspond to Windows' overlay setting, not legacy power plans.
// Keep the chosen mode distinct from the effective mode (which can be changed
// by Windows energy saver or the device's power source).
type PowerMode string

const (
	PowerEfficiency  PowerMode = "Power efficiency"
	PowerBalanced    PowerMode = "Balanced"
	PowerPerformance PowerMode = "Best performance"
)

var PowerModes = []PowerMode{PowerBalanced, PowerPerformance, PowerEfficiency}

func (p PowerMode) Valid() bool {
	return p == PowerEfficiency || p == PowerBalanced || p == PowerPerformance
}

type PowerDetails struct {
	Chosen, Effective PowerMode
	CanChange, Busy   bool
	Status            string
}
