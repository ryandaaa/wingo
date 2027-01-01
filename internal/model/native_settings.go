package model

// NativeSettingsURI limits launchers to the documented Windows Settings
// pages. The separate Studio application is never a substitute for these.
func NativeSettingsURI(page string) (string, bool) {
	switch page {
	case "home":
		return "ms-settings:", true
	case "network-wifi", "bluetooth", "network-vpn", "powersleep", "sound", "display", "network-airplanemode", "privacy-location", "nightlight", "notifications", "batterysaver", "easeofaccess", "easeofaccess-keyboard", "easeofaccess-narrator", "easeofaccess-magnifier":
		return "ms-settings:" + page, true
	default:
		return "", false
	}
}
