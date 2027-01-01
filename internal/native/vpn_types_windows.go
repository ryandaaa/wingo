//go:build windows

package native

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Native RAS structures mirror Microsoft SDK layout:
// microsoft.github.io/windows-docs-rs/doc/windows/Win32/NetworkManagement/Rras/
// RASCONNW and RASDIALDLG are packed to 4 bytes, including pointer-sized fields;
// represent those fields as DWORD arrays to avoid Go's 8-byte pointer alignment.
type rasPointer [unsafe.Sizeof(uintptr(0)) / 4]uint32

func (p rasPointer) value() uintptr {
	var n uintptr
	for i := len(p) - 1; i >= 0; i-- {
		n = n<<32 | uintptr(p[i])
	}
	return n
}
func rasPtr(n uintptr) (p rasPointer) {
	for i := range p {
		p[i] = uint32(n)
		n >>= 32
	}
	return
}

type rasEntryName struct {
	Size  uint32
	Name  [257]uint16
	Flags uint32
	Book  [261]uint16
}
type rasConnection struct {
	Size        uint32
	Handle      rasPointer
	Name        [257]uint16
	DeviceType  [17]uint16
	DeviceName  [129]uint16
	Book        [260]uint16
	Subentry    uint32
	ID          windows.GUID
	Flags       uint32
	LUID        [2]uint32
	Correlation windows.GUID
}
type rasDialDialog struct {
	Size                uint32
	Owner               rasPointer
	Flags               uint32
	X, Y                int32
	Subentry, Error     uint32
	Reserved, Reserved2 rasPointer
}
type rasTunnelEndpoint struct {
	Kind    uint32
	Address [4]uint32
}
type rasStatus struct {
	Size, State, Error uint32
	DeviceType         [17]uint16
	DeviceName, Phone  [129]uint16
	Local, Remote      rasTunnelEndpoint
	Substate           uint32
}

// Only Type and ID are consumed. Never read or request saved dial credentials.
type rasEntryProperties struct {
	Size, Options, CountryID, CountryCode                                                                                                                                                 uint32
	Area                                                                                                                                                                                  [11]uint16
	Phone                                                                                                                                                                                 [129]uint16
	Alternate                                                                                                                                                                             uint32
	IPv4                                                                                                                                                                                  [5][4]byte
	FrameSize, NetProtocols, FramingProtocol                                                                                                                                              uint32
	Script, AutoDLL, AutoFunc                                                                                                                                                             [260]uint16
	DeviceType                                                                                                                                                                            [17]uint16
	DeviceName                                                                                                                                                                            [129]uint16
	X25Pad                                                                                                                                                                                [33]uint16
	X25Address, X25Facilities, X25UserData                                                                                                                                                [201]uint16
	Channels, Reserved1, Reserved2, Subentries, DialMode, DialExtraPercent, DialExtraSeconds, HangUpExtraPercent, HangUpExtraSeconds, IdleDisconnectSeconds, Type, Encryption, CustomAuth uint32
	ID                                                                                                                                                                                    windows.GUID
	CustomDialDLL                                                                                                                                                                         [260]uint16
	VPNStrategy, Options2, Options3                                                                                                                                                       uint32
	DNSSuffix                                                                                                                                                                             [256]uint16
	TCPWindow                                                                                                                                                                             uint32
	PrerequisiteBook                                                                                                                                                                      [260]uint16
	PrerequisiteEntry                                                                                                                                                                     [257]uint16
	RedialCount, RedialPause                                                                                                                                                              uint32
	IPv6DNS, IPv6DNSAlt                                                                                                                                                                   [16]byte
	IPv4Metric, IPv6Metric                                                                                                                                                                uint32
	IPv6                                                                                                                                                                                  [16]byte
	IPv6PrefixLength, NetworkOutageTime                                                                                                                                                   uint32
	IDi, IDr                                                                                                                                                                              [257]uint16
	IMSConfig, IDiType, IDrType, DisableIKEv2Frag                                                                                                                                         uint32
}
