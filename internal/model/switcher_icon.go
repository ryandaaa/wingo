package model

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// SwitcherIconApp uses the exact verified discovery source, never a
// coincident application label or arbitrary title. Windows that share an
// executable/package share one bounded icon cache entry across title changes.
func SwitcherIconApp(w WindowRef) (App, bool) {
	if _, _, ok := ParseWindowActionTarget(w.ActionID()); !ok {
		return App{}, false
	}
	a := App{}
	source := ""
	if ValidPackageAUMID(w.AppID) {
		a.AUMID = w.AppID
		source = "package:" + strings.ToLower(w.AppID)
	} else if w.Path != "" {
		a.Path = w.Path
		source = "path:" + strings.ToLower(w.Path)
	} else {
		return App{}, false
	}
	h := sha256.Sum256([]byte(source))
	a.Name = "switcher-icon:" + hex.EncodeToString(h[:12])
	return a, true
}
