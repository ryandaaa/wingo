//go:build windows && !amd64

package native

import "image"

func resolvedLocalAppIcon(string) image.Image { return nil }
