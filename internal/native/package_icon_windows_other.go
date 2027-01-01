//go:build windows && !amd64

package native

import "image"

func packagedAppIcon(string) image.Image { return nil }
