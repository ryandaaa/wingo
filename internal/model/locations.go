package model

type Drive struct {
	Path, Label, Kind   string
	Capacity, Available uint64
	SpaceKnown          bool
	EjectToken          string
}
type Place struct {
	Name, Icon, Path string
	Outside          bool
}

func (e *Explorer) ShowDrives() {
	t := e.Tab()
	if t.Special == "Drives" {
		return
	}
	t.Back = append(t.Back, t.snapshot())
	t.Forward = nil
	t.Current = Location{}
	t.Trail = nil
	t.Query = ""
	t.Multi = nil
	t.Anchor = ""
	t.Special = "Drives"
}

func (e *Explorer) ShowGallery(p string) {
	if p == "" || !Inside(e.Root, p) {
		return
	}
	if e.Tab().Special == "Gallery" && e.Tab().Current.Path == p {
		return
	}
	e.Jump(p)
	e.Tab().Special = "Gallery"
	e.Tab().View = Grid
}
