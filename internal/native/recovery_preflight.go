package native

import "errors"

// Temporary shell startup may never stack a new session on an old or
// unreadable recovery record. The read-only probes are injected for tests;
// recovery itself remains a separate explicitly invoked operation.
func requireCleanRecovery(shell, gesture func() (bool, error)) error {
	if pending, e := shell(); e != nil || pending {
		if e != nil {
			return errors.New("Windows shell recovery status could not be verified. Run Check WinGo settings.cmd and resolve recovery before starting Mode Brutal.")
		}
		return errors.New("Pending Windows shell recovery. Run Restore WinGo settings.cmd before starting Mode Brutal.")
	}
	if pending, e := gesture(); e != nil || pending {
		if e != nil {
			return errors.New("Touchpad recovery status could not be verified. Run Check WinGo gestures.cmd and resolve recovery before starting Mode Brutal.")
		}
		return errors.New("Pending touchpad recovery. Run Restore WinGo gestures.cmd before starting Mode Brutal.")
	}
	return nil
}
