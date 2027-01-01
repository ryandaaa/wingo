//go:build windows

package native

import (
	"errors"
	"golang.org/x/sys/windows/registry"
)

// GetBinaryValue can allocate the whole registry blob before validation.
// These recovery records have fixed sizes; a corrupt/oversized value must
// remain pending and should never trigger a large allocation or overwrite.
func fixedRecoveryRecord(expected int, read func([]byte) (int, uint32, error)) ([]byte, bool, error) {
	if expected <= 0 || expected > 64 {
		return nil, false, errors.New("invalid recovery record size")
	}
	b := make([]byte, expected)
	n, kind, e := read(b)
	if errors.Is(e, registry.ErrNotExist) {
		return nil, false, nil
	}
	if e != nil || n != expected || kind != registry.BINARY {
		return nil, true, errors.New("invalid or unreadable recovery record; no settings changed")
	}
	return b, true, nil
}
func readFixedRecoveryRecord(k registry.Key, name string, expected int) ([]byte, bool, error) {
	return fixedRecoveryRecord(expected, func(buf []byte) (int, uint32, error) { return k.GetValue(name, buf) })
}
func verifyNoPendingBrutalRecovery() error {
	return requireCleanRecovery(
		func() (bool, error) { _, pending, e := (restartRegistryStore{}).ReadBackup(); return pending, e },
		func() (bool, error) { _, pending, e := (touchpadRegistryStore{}).Backup(); return pending, e },
	)
}
