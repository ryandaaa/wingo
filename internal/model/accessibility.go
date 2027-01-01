package model

type AccessibilityFeature struct {
	Known, On bool
}
type AccessibilityState struct {
	Sticky, Filter, Narrator, Magnifier AccessibilityFeature
	Busy                                bool
	Status                              string
}

func (a AccessibilityState) Any() bool {
	for _, feature := range []AccessibilityFeature{a.Sticky, a.Filter, a.Narrator, a.Magnifier} {
		if feature.Known && feature.On {
			return true
		}
	}
	return false
}
func (a AccessibilityState) Feature(name string) AccessibilityFeature {
	switch name {
	case "sticky":
		return a.Sticky
	case "filter":
		return a.Filter
	case "narrator":
		return a.Narrator
	case "magnifier":
		return a.Magnifier
	default:
		return AccessibilityFeature{}
	}
}
