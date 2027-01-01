package model

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Only the fixed Winlogon AutoRestartShell DWORD is leased, never the
// Winlogon Shell value. Absent is distinct from a present DWORD of zero.
type ShellRestartValue struct {
	Present bool
	DWORD   uint32
}

const ShellRestartBackupSize = 12

var ShellRestartDisabled = ShellRestartValue{Present: true}

type ShellRestartStore interface {
	ReadSetting() (ShellRestartValue, error)
	WriteSetting(ShellRestartValue) error // durable, including deletion
	FlushSetting() error
	ReadBackup() (ShellRestartValue, bool, error)
	SaveBackup(ShellRestartValue) error // durable before setting changes
	ClearBackup() error
}

func EncodeShellRestartBackup(v ShellRestartValue) []byte {
	b := make([]byte, ShellRestartBackupSize)
	copy(b, "WGBR001")
	if v.Present {
		b[7] = 1
		binary.LittleEndian.PutUint32(b[8:], v.DWORD)
	}
	return b
}
func DecodeShellRestartBackup(b []byte) (ShellRestartValue, error) {
	if len(b) != ShellRestartBackupSize || string(b[:7]) != "WGBR001" || b[7] > 1 || (b[7] == 0 && binary.LittleEndian.Uint32(b[8:]) != 0) {
		return ShellRestartValue{}, errors.New("Invalid WinGo recovery backup; no setting changed")
	}
	return ShellRestartValue{b[7] == 1, binary.LittleEndian.Uint32(b[8:])}, nil
}

// Called under the machine-wide recovery mutex. No setting changes are
// attempted without a verified durable snapshot, even if the value was absent.
func BeginShellRestartLease(s ShellRestartStore) error {
	if _, exists, err := s.ReadBackup(); err != nil {
		return err
	} else if exists {
		return errors.New("Pending WinGo recovery backup exists; run Restore WinGo settings first")
	}
	old, err := s.ReadSetting()
	if err != nil {
		return err
	}
	if err = s.SaveBackup(old); err != nil {
		return err
	}
	if v, exists, e := s.ReadBackup(); e != nil || !exists || v != old {
		return errors.New("Could not verify the saved Windows setting; no change attempted")
	}
	if old == ShellRestartDisabled {
		return nil
	}
	if err = s.WriteSetting(ShellRestartDisabled); err == nil {
		if v, e := s.ReadSetting(); e == nil && v == ShellRestartDisabled {
			return nil
		}
		err = errors.New("Could not verify AutoRestartShell was disabled")
	}
	if e := RestoreShellRestartLease(s); e != nil {
		return fmt.Errorf("%v; recovery pending: %w", err, e)
	}
	return err
}

// Idempotent, and preserves an unrelated external change rather than
// blindly overwriting it. A failed restoration retains its durable backup.
func RestoreShellRestartLease(s ShellRestartStore) error {
	old, exists, err := s.ReadBackup()
	if err != nil || !exists {
		return err
	}
	current, err := s.ReadSetting()
	if err != nil {
		return err
	}
	if current != old {
		if current != ShellRestartDisabled {
			return errors.New("AutoRestartShell changed outside WinGo; original backup retained")
		}
		if err = s.WriteSetting(old); err != nil {
			return err
		}
	}
	if v, e := s.ReadSetting(); e != nil || v != old {
		return errors.New("Windows setting was not restored; recovery backup retained")
	}
	if err = s.FlushSetting(); err != nil {
		return err
	}
	return s.ClearBackup()
}
