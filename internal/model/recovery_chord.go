package model

// ShellChordAction specifies the only keys the temporary WinGo shell may
// handle through its native fallback. Normal Windows mode installs no hook.
type ShellChordAction uint32

const (
	ShellChordNone ShellChordAction = 0
	ShellChordRun  ShellChordAction = 1 << iota
	ShellChordFiles
	ShellChordStudio
	ShellChordDesktop
	ShellChordStart
	ShellChordSwitch
	ShellChordSwitchBack
	ShellChordSwitchCommit
	ShellChordVolumeMute
	ShellChordVolumeDown
	ShellChordVolumeUp
	ShellChordSwitchCancel
	ShellChordTopBar
	ShellChordWorkspaces
	ShellChordSearch
	ShellChordClose
)

// TemporaryShellChord retains only modifier bits, whether a Windows-key
// gesture was used, and held states of explicit shell commands.
// No typed content, titles, timestamps, arbitrary-key history, or recordings.
type TemporaryShellChord struct {
	win, ctrl, alt, shift uint8
	usedWin               bool
	switchGesture         bool
	consumed              ShellChordAction
}
type TemporaryRunChord = TemporaryShellChord

func (c *TemporaryShellChord) Observe(vk uint32, down, injected bool) (consume, activate bool) {
	eat, a := c.ObserveActions(vk, down, injected, ShellChordRun)
	return eat, a == ShellChordRun
}
func (c *TemporaryShellChord) ObserveActions(vk uint32, down, injected bool, enabled ShellChordAction) (consume bool, action ShellChordAction) {
	if injected {
		return false, ShellChordNone
	}
	update := func(m *uint8, bit uint8) {
		if down {
			*m |= bit
		} else {
			*m &^= bit
		}
	}
	switch vk {
	case 0x5b, 0x5c:
		prior := c.win
		bit := uint8(1)
		if vk == 0x5c {
			bit = 2
		}
		if down && prior == 0 {
			c.usedWin = c.ctrl != 0 || c.alt != 0 || c.shift != 0
		}
		update(&c.win, bit)
		if !down && prior != 0 && c.win == 0 {
			start := !c.usedWin && enabled&ShellChordStart != 0
			c.usedWin = false
			if start {
				return false, ShellChordStart
			} // do not swallow Win itself
		}
		return false, ShellChordNone
	}
	if vk == 0x1b {
		if !down && c.consumed&ShellChordSwitchCancel != 0 {
			c.consumed &^= ShellChordSwitchCancel
			return true, ShellChordNone
		}
		if down && c.switchGesture {
			c.switchGesture = false
			c.consumed |= ShellChordSwitchCancel
			return true, ShellChordSwitchCancel
		}
		if down && c.consumed&ShellChordSwitchCancel != 0 {
			return true, ShellChordNone
		}
	}
	// Media keys are their own HID gesture, and repeat while held.
	var media ShellChordAction
	switch vk {
	case 0xad:
		media = ShellChordVolumeMute
	case 0xae:
		media = ShellChordVolumeDown
	case 0xaf:
		media = ShellChordVolumeUp
	}
	if media != 0 {
		if !down && c.consumed&media != 0 {
			c.consumed &^= media
			return true, ShellChordNone
		}
		if down && c.win == 0 && c.ctrl == 0 && c.alt == 0 && enabled&media != 0 {
			if media == ShellChordVolumeMute && c.consumed&media != 0 {
				return true, ShellChordNone
			}
			c.consumed |= media
			return true, media
		}
	}
	if c.win != 0 && down {
		c.usedWin = true
	}
	switch vk {
	case 0xa2, 0x11:
		update(&c.ctrl, 1)
	case 0xa3:
		update(&c.ctrl, 2)
	case 0xa4, 0x12, 0xa5:
		prior := c.alt
		bit := uint8(1)
		if vk == 0xa5 {
			bit = 2
		}
		update(&c.alt, bit)
		if !down && prior != 0 && c.alt == 0 && c.switchGesture {
			c.switchGesture = false
			return false, ShellChordSwitchCommit
		}
	case 0xa0, 0x10:
		update(&c.shift, 1)
	case 0xa1:
		update(&c.shift, 2)
	}
	// In a live temporary shell, Win+Tab opens its workspace overview,
	// not the Alt+Tab app switcher. Track key-up independently even if
	// Win is released first. Injected and unrelated chords still pass.
	if vk == 0x09 {
		if c.consumed&ShellChordWorkspaces != 0 {
			if !down {
				c.consumed &^= ShellChordWorkspaces
			}
			return true, ShellChordNone
		}
		if down && enabled&ShellChordWorkspaces != 0 && c.win != 0 && c.ctrl == 0 && c.alt == 0 && c.shift == 0 {
			c.consumed |= ShellChordWorkspaces
			return true, ShellChordWorkspaces
		}
	}
	var key ShellChordAction
	switch vk {
	case 0x09:
		key = ShellChordSwitch
	case 'R':
		key = ShellChordRun
	case 'E':
		key = ShellChordFiles
	case 'I':
		key = ShellChordStudio
	case 'D':
		key = ShellChordDesktop
	case 'S':
		key = ShellChordSearch
	case 'Q':
		key = ShellChordClose
	case 0x7a:
		key = ShellChordTopBar
	}
	if key == 0 {
		return false, ShellChordNone
	}
	if !down && c.consumed&key != 0 {
		c.consumed &^= key
		return true, ShellChordNone
	}
	if down && c.consumed&key != 0 {
		return true, ShellChordNone
	}
	if key == ShellChordSwitch {
		if down && enabled&key != 0 && c.alt != 0 && c.win == 0 && c.ctrl == 0 {
			c.consumed |= key
			c.switchGesture = true
			if c.shift != 0 {
				return true, ShellChordSwitchBack
			}
			return true, ShellChordSwitch
		}
		return false, ShellChordNone
	}
	if down && enabled&key != 0 && c.win != 0 && c.ctrl == 0 && c.alt == 0 && c.shift == 0 {
		c.consumed |= key
		return true, key
	}
	return false, ShellChordNone
}
