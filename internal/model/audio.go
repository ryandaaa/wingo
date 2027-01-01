package model

type AudioSession struct {
	ID, Name string
	PID      uint32
	Volume   int
	Muted    bool
}
type OutputDevice struct {
	Name, ID                 string
	Default, AllRolesDefault bool
}
type AudioDetails struct {
	Sessions  []AudioSession
	Outputs   []OutputDevice
	Available bool
	Status    string
}
