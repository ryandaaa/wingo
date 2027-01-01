//go:build windows

package native

// Internal route only. Device/Object IDs are never ordinary filesystem paths
// and are not exposed as UI actions. Only discovered child routes can open.
type portableRoute struct {
	Device, Object, Name, Parent, Unique, ParentKey string
	Size                                            uint64
	Copyable                                        bool
}
