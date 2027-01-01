package main

// validSmokeArgs accepts only the fixture launch modes. In particular, no
// overlay, temporary shell, file paths or real-data actions may enter the
// environment-driven UI test mode even if the calling process misconfigures it.
func validSmokeArgs(args []string, interaction bool) bool {
	sandbox, surface := false, ""
	for _, arg := range args {
		switch arg {
		case "-sandbox":
			if sandbox {
				return false
			}
			sandbox = true
		case "-dock", "-files", "-studio", "-tasks", "-calc", "-notes", "-photos", "-player", "-archives", "-capture", "-clipboard", "-disk":
			if surface != "" {
				return false
			}
			surface = arg
		default:
			return false
		}
	}
	if interaction && surface != "" && surface != "-dock" && surface != "-files" {
		return false
	}
	return sandbox
}
