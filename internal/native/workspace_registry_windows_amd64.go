//go:build windows && amd64

package native

import (
	"encoding/binary"
	"errors"
	"fmt"
	"unicode/utf16"

	"github.com/ryandaaa/wingo/internal/model"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const workspaceRegistryKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\VirtualDesktops`

// Bounded reads only. An absent value is distinct from denied/malformed, and
// only REG_BINARY/REG_SZ with the expected bounds are accepted. GetBinaryValue
// would allocate based on registry contents, hence fixed GetValue buffers.
func workspaceValue(path, name string, kind uint32, maxBytes int) ([]byte, bool) {
	k, e := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if errors.Is(e, registry.ErrNotExist) {
		return nil, true
	}
	if e != nil {
		return nil, false
	}
	defer k.Close()
	buf := make([]byte, maxBytes)
	n, typ, e := k.GetValue(name, buf)
	if errors.Is(e, registry.ErrNotExist) {
		return nil, true
	}
	if e != nil || typ != kind || n < 0 || n > len(buf) {
		return nil, false
	}
	return buf[:n], true
}

func readWorkspaceRegistry() (model.WorkspaceRegistry, bool) {
	ids, ok := workspaceValue(workspaceRegistryKey, "VirtualDesktopIDs", registry.BINARY, 16*model.MaxRegistryWorkspaces)
	if !ok {
		return model.WorkspaceRegistry{}, false
	}
	root, ok := workspaceValue(workspaceRegistryKey, "CurrentVirtualDesktop", registry.BINARY, 16)
	if !ok {
		return model.WorkspaceRegistry{}, false
	}
	var session uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session) != nil {
		return model.WorkspaceRegistry{}, false
	}
	path := fmt.Sprintf(`SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\SessionInfo\%d\VirtualDesktops`, session)
	current, ok := workspaceValue(path, "CurrentVirtualDesktop", registry.BINARY, 16)
	if !ok {
		return model.WorkspaceRegistry{}, false
	}
	return model.ParseWorkspaceRegistry(ids, root, current)
}

func readWorkspaceNames(ids []string) map[string]string {
	names := make(map[string]string, len(ids))
	for _, id := range ids {
		raw, ok := workspaceValue(workspaceRegistryKey+`\Desktops\`+id, "Name", registry.SZ, 8192)
		if !ok || len(raw) < 2 || len(raw)%2 != 0 {
			continue
		}
		units := make([]uint16, len(raw)/2)
		for i := range units {
			units[i] = binary.LittleEndian.Uint16(raw[2*i:])
		}
		for len(units) > 0 && units[len(units)-1] == 0 {
			units = units[:len(units)-1]
		}
		names[id] = string(utf16.Decode(units))
	}
	return names
}
