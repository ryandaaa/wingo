package model

// ChildSurfaceArgs preserves the parent preview's sandbox for modes whose
// ordinary defaults would otherwise browse the real home directory. An
// explicit selected folder remains an explicit read-only browse target.
func ChildSurfaceArgs(mode, browse string, dark, sandbox bool) []string {
	args := []string{"-" + mode}
	if mode == "record-capture" {
		args = []string{"-capture", "-record-capture"}
	} else if mode == "files-recycle" || mode == "files-pc" {
		args = []string{"-files", "-files-view", mode[6:]}
		if sandbox {
			args = append(args, "-sandbox")
		}
	} else if mode == "files-edit" {
		args = []string{"-files", "-edit-root", browse}
	} else if browse != "" {
		if mode == "photo" || mode == "note" || mode == "archive" || mode == "media" {
			args = append(args, browse)
		} else {
			args = append(args, "-browse", browse)
		}
	} else if sandbox && (mode == "files" || mode == "disk" || mode == "dock") {
		args = append(args, "-sandbox")
	}
	if dark {
		args = append(args, "-dark")
	}
	return args
}
