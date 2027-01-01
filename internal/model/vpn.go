package model

type VPNProfile struct {
	ID, Name, State           string
	CanConnect, CanDisconnect bool
}
type VPNDetails struct {
	Profiles []VPNProfile
	Busy     bool
	Status   string
}

func (d VPNDetails) Connected() bool {
	for _, v := range d.Profiles {
		if v.State == "Connected" {
			return true
		}
	}
	return false
}
