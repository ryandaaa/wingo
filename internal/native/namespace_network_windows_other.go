//go:build windows && !amd64

package native

import "github.com/ryandaaa/wingo/internal/model"

func enumerateNetworkNamespace(key string) model.NamespaceListing {
	return model.NamespaceListing{Error: "Native shell discovery is currently available for x64 Windows. Open Windows Network instead."}
}
