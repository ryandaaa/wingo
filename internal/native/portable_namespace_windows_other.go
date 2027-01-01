//go:build windows && !amd64

package native

import "github.com/ryandaaa/wingo/internal/model"

func enumeratePortableNamespace(key string, route portableRoute) (model.NamespaceListing, map[string]portableRoute) {
	return model.NamespaceListing{Error: "Portable device browsing is currently available only on x64 Windows"}, nil
}
