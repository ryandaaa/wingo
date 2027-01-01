//go:build windows

package native

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	touchpadSettingsPath  = `Software\Microsoft\Windows\CurrentVersion\PrecisionTouchPad`
	touchpadRecoveryPath  = `Software\WinGoBloomRecovery`
	touchpadRecoveryValue = "PendingThreeFingerGestures"
)

// The only mutable names. Do not add two-finger, tapping, four-finger or
// unrelated keys to this lease. Unknown four-finger mappings remain Windows'.
var touchpadThreeNames = [5]string{"ThreeFingerSlideEnabled", "ThreeFingerLeft", "ThreeFingerUp", "ThreeFingerRight", "ThreeFingerDown"}

type touchpadRegistryStore struct{ key registry.Key }

func openTouchpadRegistryStore(write bool) (touchpadRegistryStore, error) {
	access := uint32(registry.QUERY_VALUE)
	if write {
		access |= registry.SET_VALUE
	}
	// Never create a missing precision-touchpad settings key.
	key, e := registry.OpenKey(registry.CURRENT_USER, touchpadSettingsPath, access)
	return touchpadRegistryStore{key}, e
}
func (s touchpadRegistryStore) ReadValue(index int) (model.TouchpadDWORD, error) {
	if index < 0 || index >= len(touchpadThreeNames) {
		return model.TouchpadDWORD{}, errors.New("unsupported gesture setting")
	}
	n, typ, e := s.key.GetIntegerValue(touchpadThreeNames[index])
	if errors.Is(e, registry.ErrNotExist) {
		return model.TouchpadDWORD{}, nil
	}
	if e != nil {
		return model.TouchpadDWORD{}, e
	}
	if typ != registry.DWORD || n > 0xffffffff {
		return model.TouchpadDWORD{}, errors.New("gesture setting is not a DWORD")
	}
	return model.TouchpadDWORD{Present: true, Value: uint32(n)}, nil
}
func (s touchpadRegistryStore) WriteValue(index int, v model.TouchpadDWORD) error {
	if index < 0 || index >= len(touchpadThreeNames) {
		return errors.New("unsupported gesture setting")
	}
	if !v.Present {
		e := s.key.DeleteValue(touchpadThreeNames[index])
		if errors.Is(e, registry.ErrNotExist) {
			return nil
		}
		return e
	}
	return s.key.SetDWordValue(touchpadThreeNames[index], v.Value)
}
func (s touchpadRegistryStore) FlushValues() error { return flushRecoveryKey(s.key) }
func (s touchpadRegistryStore) Backup() (model.TouchpadThreeSettings, bool, error) {
	k, e := registry.OpenKey(registry.CURRENT_USER, touchpadRecoveryPath, registry.QUERY_VALUE)
	if errors.Is(e, registry.ErrNotExist) {
		return model.TouchpadThreeSettings{}, false, nil
	}
	if e != nil {
		return model.TouchpadThreeSettings{}, false, e
	}
	defer k.Close()
	b, typ, e := k.GetBinaryValue(touchpadRecoveryValue)
	if errors.Is(e, registry.ErrNotExist) {
		return model.TouchpadThreeSettings{}, false, nil
	}
	if e != nil || typ != registry.BINARY {
		return model.TouchpadThreeSettings{}, true, errors.New("invalid pending touchpad recovery record")
	}
	v, e := model.DecodeTouchpadThreeBackup(b)
	return v, true, e
}
func (s touchpadRegistryStore) SaveBackup(v model.TouchpadThreeSettings) error {
	k, _, e := registry.CreateKey(registry.CURRENT_USER, touchpadRecoveryPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if e != nil {
		return e
	}
	defer k.Close()
	if _, _, e = k.GetBinaryValue(touchpadRecoveryValue); !errors.Is(e, registry.ErrNotExist) {
		return errors.New("pending touchpad recovery record exists")
	}
	if e = k.SetBinaryValue(touchpadRecoveryValue, model.EncodeTouchpadThreeBackup(v)); e != nil {
		return e
	}
	return flushRecoveryKey(k)
}
func (s touchpadRegistryStore) ClearBackup() error {
	k, e := registry.OpenKey(registry.CURRENT_USER, touchpadRecoveryPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if errors.Is(e, registry.ErrNotExist) {
		return nil
	}
	if e != nil {
		return e
	}
	defer k.Close()
	if e = k.DeleteValue(touchpadRecoveryValue); e != nil && !errors.Is(e, registry.ErrNotExist) {
		return e
	}
	return flushRecoveryKey(k)
}
func touchpadRecoveryMutex() (windows.Handle, error) {
	token := windows.GetCurrentProcessToken()
	if token.IsElevated() {
		return 0, errors.New("gesture recovery must run as normal user")
	}
	user, e := token.GetTokenUser()
	if e != nil {
		return 0, e
	}
	// One per Windows user across sessions; the SID is not printed or stored.
	hash := sha256.Sum256([]byte(user.User.Sid.String()))
	name, e := windows.UTF16PtrFromString(`Global\WinGoBloomTouchpadLease-v1-` + hex.EncodeToString(hash[:16]))
	if e != nil {
		return 0, e
	}
	h, e := windows.CreateMutex(nil, false, name)
	if e != nil {
		if h != 0 {
			windows.CloseHandle(h)
		}
		return 0, fmt.Errorf("another touchpad lease may be active: %w", e)
	}
	return h, nil
}
