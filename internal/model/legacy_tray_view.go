package model

import "image"

// LegacyTrayItem is a display snapshot, not an identity or dispatch capability.
// Native code must revalidate Key and the registered owner before dispatch.
type LegacyTrayItem struct {
	Key         uint64
	Name        string
	Tooltip     string
	Bitmap      image.Image
	Interactive bool
}
