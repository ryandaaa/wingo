package model

import "strings"

// Only WinGo's own executable surfaces carry the new presentation names.
// Canonical launch/group keys and AppUserModelIDs remain unchanged.
var internalAppIDs = map[string]string{
	"Clipboard":       "Clipboard",
	"Screenshot":      "Capture",
	"Notes":           "Notes",
	"Archives":        "Archives",
	"Photos":          "Photos",
	"Player":          "Player",
	"Calculator":      "Calculator",
	"Files":           "Files",
	"Studio":          "Studio",
	"Registry Editor": "Registry",
	"Event Viewer":    "Events",
	"Device Manager":  "Devices",
	"Task Manager":    "Tasks",
	"Disk usage":      "Disk",
}

func InternalAppTitle(name string) string {
	if _, ok := internalAppIDs[name]; ok {
		return strings.ToLower(name) + "."
	}
	return name
}

// InternalAppFromTitle recognizes both generations of captions. The caller
// must first verify executable identity; a foreign window title is not proof.
func InternalAppFromTitle(title string) (name, appID string, ok bool) {
	for canonical, id := range internalAppIDs {
		if title == InternalAppTitle(canonical) || title == "WinGo "+canonical {
			return canonical, "WinGo.Internal." + id, true
		}
	}
	return "", "", false
}

// PresentationName keeps installed shortcut and file names unchanged.
func (a App) PresentationName() string {
	if a.Path != "" || a.AUMID != "" {
		return a.Name
	}
	return InternalAppTitle(a.Name)
}

func (w WindowRef) PresentationTitle() string {
	name, id, ok := InternalAppFromTitle(w.Title)
	if ok && w.AppID == id && w.Name == name {
		return InternalAppTitle(name)
	}
	if w.Title != "" {
		return w.Title
	}
	return w.Name
}

func (s *State) AppPresentation(name string) string {
	if group := s.WindowGroups[name]; len(group) > 0 {
		// Group identity wins over the installed app with a coincident label.
		for _, w := range group {
			canonical, id, ok := InternalAppFromTitle(w.Title)
			if ok && w.AppID == id && w.Name == canonical {
				return InternalAppTitle(canonical)
			}
		}
		return name
	}
	return s.App(name).PresentationName()
}
