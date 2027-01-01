package model

import "fmt"

type AudioRoleIO struct {
	Read func(role int) (string, error)
	Set  func(role int, id string) error
	Wait func(role int, id string) bool
}

// Switch the three render roles only after reading all original endpoints.
// If a request fails, restore only roles that still show the chosen endpoint;
// don't overwrite another app's concurrent change. The system can reject a
// rollback, so errors must explicitly distinguish incomplete restoration.
func SwitchAudioDefaults(target string, io AudioRoleIO) error {
	if target == "" || io.Read == nil || io.Set == nil || io.Wait == nil {
		return fmt.Errorf("Invalid audio endpoint")
	}
	var old [3]string
	for i := range old {
		v, e := io.Read(i)
		if e != nil || v == "" {
			return fmt.Errorf("Could not read all current audio defaults")
		}
		old[i] = v
	}
	attempted := []int{}
	restore := func(cause error) error {
		complete := true
		for k := len(attempted) - 1; k >= 0; k-- {
			i := attempted[k]
			v, e := io.Read(i)
			if e != nil {
				complete = false
				continue
			}
			if v == old[i] {
				continue
			}
			if v != target {
				complete = false
				continue
			}
			if e = io.Set(i, old[i]); e != nil || !io.Wait(i, old[i]) {
				complete = false
			}
		}
		if !complete {
			return fmt.Errorf("%v; some audio roles may have changed. Check Windows sound settings", cause)
		}
		return fmt.Errorf("%v; original audio defaults restored", cause)
	}
	for role, current := range old {
		if current == target {
			continue
		}
		live, e := io.Read(role)
		if e != nil || live != current {
			return restore(fmt.Errorf("Audio default changed while switching"))
		}
		attempted = append(attempted, role)
		if e = io.Set(role, target); e != nil {
			return restore(e)
		}
		if !io.Wait(role, target) {
			return restore(fmt.Errorf("Could not verify new audio default"))
		}
	}
	for i := range old {
		if !io.Wait(i, target) {
			return restore(fmt.Errorf("Audio defaults did not all match the selected output"))
		}
	}
	return nil
}
