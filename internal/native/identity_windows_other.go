//go:build windows && !amd64

package native

import "github.com/ryandaaa/wingo/internal/model"

func windowAUMID(uintptr) string                                  { return "" }
func readShortcutIdentities([]model.App) []model.ShortcutIdentity { return nil }
func rawRecentLinkTarget([]byte) string                           { return "" }
