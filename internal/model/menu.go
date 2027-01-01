package model

import (
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

type MenuItem struct{ Label, Icon, Action string }
type ContextMenu struct {
	Scroll       int
	KeyIndex     int // 1-based; zero means no keyboard highlight
	X, Y         float64
	Items        []MenuItem
	FilesContext *FilesMenuContext
}

func (s *State) Context(action string, x, y float64) {
	s.Menu = ContextMenu{}
	if token, ok := strings.CutPrefix(action, "live-window:"); ok {
		action = "activate-window:" + token
	}
	var items []MenuItem
	switch {
	case action == "photo:canvas" && s.Window == "Photo":
		if s.Photo.Gallery || s.Photo.Loading || s.Photo.Image == nil || s.Photo.Error != "" {
			return
		}
		label := "Copy image"
		if s.Photo.GIF != nil {
			label = "Copy current frame"
		}
		items = []MenuItem{{label, "copy", "photo:copy"}}
	case strings.HasPrefix(action, "task:select:") && s.Window == "Tasks":
		token := strings.TrimPrefix(action, "task:select:")
		p, ok := s.ResolveTaskProcess(token)
		if !ok || p.PID == 0 || p.Created == 0 {
			return
		}
		items = []MenuItem{{"Open file location", "folder-open", "task:locate:" + token}, {"Copy executable path", "copy", "task:copy-exe:" + token}}
	case action == "desktop:background" && s.DesktopLayer() && s.Window == "":
		toggle := "Hide desktop icons"
		if s.DesktopIconsHidden {
			toggle = "Show desktop icons"
		}
		items = []MenuItem{{"Open Desktop folder", "folder-open", "desktop:open-folder"}, {"Refresh", "refresh-cw", "desktop:refresh"}, {toggle, "monitor", "desktop:toggle-icons"}, {"Personalize", "shapes", "app:Studio"}, {"Display settings", "sliders-horizontal", "system-settings:display"}}
		if s.NativeMode {
			items = append(items, MenuItem{"Icon size: " + DesktopIconSizeLabel(s.DesktopIconSize), "monitor", "desktop:icon-size-menu"})
		}
		if !s.DesktopIconsHidden && s.NativeMode {
			label := "Save icon layout"
			if s.DesktopLayoutSaved {
				label = "Replace saved icon layout"
			}
			items = append(items, MenuItem{label, "save", "desktop:save-layout"})
		}
		if s.DesktopLayoutSaved && s.NativeMode {
			items = append(items, MenuItem{"Restore saved icon layout", "arrow-left", "desktop:restore-layout"})
		}
		if s.DesktopLayoutPrevious && s.NativeMode {
			items = append(items, MenuItem{"Restore previous icon layout", "arrow-right", "desktop:restore-previous-layout"})
		}
		if len(s.DesktopPositions) > 0 {
			items = append(items, MenuItem{"Reset icon positions", "arrow-left", "desktop:reset"})
		}
	case action == "desktop:icon-size-menu" && s.DesktopLayer() && s.Window == "" && s.NativeMode:
		for _, size := range []string{"small", "medium", "large"} {
			icon := ""
			if CleanDesktopIconSize(s.DesktopIconSize) == size {
				icon = "check"
			}
			items = append(items, MenuItem{DesktopIconSizeLabel(size), icon, "desktop:icon-size:" + size})
		}
	case strings.HasPrefix(action, "archive:select:") && s.Window == "Archive":
		a := &s.Archive
		if a.Busy || a.Extracting || a.ExtractPanel || a.Error != "" {
			return
		}
		name := strings.TrimPrefix(action, "archive:select:")
		found := false
		for _, entry := range a.Visible() {
			if entry.Name != name {
				continue
			}
			found = true
			if !a.Selected[path.Join(a.Folder, name)] {
				a.Select(name, false, false)
			}
			if entry.Directory {
				items = append(items, MenuItem{"Open folder", "folder-open", "archive:folder:" + name})
			}
			break
		}
		if !found {
			return
		}
		items = append(items, MenuItem{"Extract selected", "download", "archive:extract-selected"}, MenuItem{"Copy name", "copy", "archive:copy-name:" + name}, MenuItem{"Copy path in archive", "copy", "archive:copy-path:" + name})
	case strings.HasPrefix(action, "external-folder:") && s.Window == "Files" && s.Explorer.Tab().Special == "Drives":
		root := strings.TrimPrefix(action, "external-folder:")
		for _, d := range s.Drives {
			if d.Path != root {
				continue
			}
			items = []MenuItem{{"Open", "folder-open", action}}
			if s.Explorer.ReadOnly && d.EjectToken != "" {
				items = append(items, MenuItem{"Safely eject device…", "external-link", "drive:eject:" + d.EjectToken})
			}
			break
		}
	case strings.HasPrefix(action, "recentfile:"):
		if !s.CanOpenRecent(strings.TrimPrefix(action, "recentfile:")) {
			return
		}
		items = []MenuItem{{"Open", "external-link", action}}
	case strings.HasPrefix(action, "desktop-icon:"):
		id := strings.TrimPrefix(action, "desktop-icon:")
		if s.DesktopIconAction(id) == "" {
			return
		}
		open := action
		if _, ok := s.DesktopFileAt(id); ok {
			open = "desktop-file:open:" + id
		}
		items = []MenuItem{{"Open", "external-link", open}}
	case strings.HasPrefix(action, "search-result:"):
		row, ok := s.ResolveSearchRow(action)
		if !ok {
			return
		}
		if row.File {
			items = []MenuItem{{"Open", "external-link", action}}
			break
		}
		s.Context("app:"+row.App.Name, x, y)
		for i, item := range s.Menu.Items {
			if item.Action == "app:"+row.App.Name {
				s.Menu.Items[i].Action = action
			}
			if item.Action == "app:new:"+row.App.Name {
				s.Menu.Items[i].Action = "search-new:" + strings.TrimPrefix(action, "search-result:")
			}
		}
		return
	case strings.HasPrefix(action, "tab:") || action == "newtab":
		if s.Window != "Files" {
			return
		}
		if n, ok := strings.CutPrefix(action, "tab:"); ok {
			i, err := strconv.Atoi(n)
			if err != nil || i < 0 || i >= len(s.Explorer.Tabs) {
				return
			}
			items = append(items, MenuItem{"Close tab", "x", "untab:" + n})
		}
		if s.Explorer.HasClosedTabs() {
			items = append(items, MenuItem{"Reopen closed tab", "arrow-left", "reopentab"})
		}
	case strings.HasPrefix(action, "folderfind:select:"):
		path := strings.TrimPrefix(action, "folderfind:select:")
		if !s.SelectFolderFind(path) {
			return
		}
		items = []MenuItem{{"Open", "external-link", "folderfind:open:" + path}, {"Open containing folder", "folder-open", "folderfind:parent:" + path}, {"Copy path", "copy", "copy-path"}}
	case strings.HasPrefix(action, "folderpin:open:"):
		p := strings.TrimPrefix(action, "folderpin:open:")
		if !s.HasFolderPin(p) {
			return
		}
		items = []MenuItem{{"Open", "folder-open", action}, {"Unpin folder", "x", "folderpin:remove:" + p}}
	case action == "noop" && s.FolderFindActive():
		return
	case strings.HasPrefix(action, "namespace-select:"):
		id := strings.TrimPrefix(action, "namespace-select:")
		if _, ok := s.Explorer.NamespaceEntry(id); !ok {
			return
		}
		s.Explorer.Select(id)
		if s.Explorer.NamespaceKey() == RecycleNamespace {
			items = []MenuItem{{"Restore…", "arrow-up", "namespace-restore"}, {"Open Windows Recycle Bin", "external-link", "system:recycle-bin"}}
		} else {
			if v, ok := s.Explorer.NamespaceEntry(id); ok && (!PortableNamespaceKey(s.Explorer.NamespaceKey()) || v.Dir) {
				items = []MenuItem{{"Open", "folder-open", "namespace-open"}}
			} else if ok && v.PortableCopyable && PortableNamespaceKey(s.Explorer.NamespaceKey()) {
				items = []MenuItem{{"Copy to folder…", "copy", "namespace-copy-out"}}
			}
		}
		if row, ok := s.Explorer.NamespaceEntry(id); ok && strings.HasPrefix(s.Explorer.NamespaceKey(), NetworkServerPrefix) {
			if pin, ok := s.FolderPinMenuItem(row.Path); ok {
				items = append(items, pin)
			}
		}
		items = append(items, MenuItem{"Details", "panel-right", "detail"})
	case strings.HasPrefix(action, "select:") || strings.HasPrefix(action, "go:"):
		_, p, _ := strings.Cut(action, ":")
		if p == "" {
			return
		}
		if !s.Explorer.Tab().IsSelected(p) {
			s.Explorer.Select(p)
		}
		items = []MenuItem{{"Open", "external-link", "open-selected"}, {"Cut", "scissors", "fileop:cut"}, {"Copy", "copy", "fileop:copy"}, {"Rename", "pen-line", "fileop:rename"}}
		if s.CanBatchRename() {
			items[3] = MenuItem{"Rename selected…", "pen-line", "batch-rename:open"}
		}
		if item, ok := s.ShellFileEntry(); ok && CanOpenWith(item) {
			items = append(items[:1], append([]MenuItem{{"Open with…", "external-link", "shell-file:open-with"}}, items[1:]...)...)
		}
		if len(s.Explorer.SelectedPaths()) == 1 && IsPortableArchive(p) {
			items = append(items, MenuItem{"Open in 7-Zip", "folder-open", "archive:open-selected"})
		}
		if len(s.Explorer.SelectedPaths()) == 1 {
			switch strings.ToLower(filepath.Ext(p)) {
			case ".txt", ".md", ".log", ".ini", ".csv", ".json", ".xml":
				items = append(items, MenuItem{"Open in " + InternalAppTitle("Notes"), "file-text", "note:open-selected"})
			}
		}
		if !s.Packing {
			items = append(items, MenuItem{"Create ZIP archive…", "file-archive", "pack:selected"})
		}
		if IsPhoto(p) {
			items = append(items, MenuItem{"Open in " + InternalAppTitle("Photos"), "image", "photo:open-selected"})
		}
		if !s.Explorer.LiveEdit && filepath.Base(filepath.Dir(p)) == "Recycle Bin" {
			items = append(items, MenuItem{"Restore", "arrow-up", "fileop:restore"})
		} else {
			items = append(items, MenuItem{"Move to Recycle Bin", "trash-2", "fileop:delete"})
		}
		if pin, ok := s.FolderPinMenuItem(p); ok {
			items = append(items, pin)
		}
		if _, ok := s.CommandFolder(false); ok {
			items = append(items, MenuItem{"Open Command Prompt here", "terminal", "folder-command:selected"})
		}
		items = append(items, MenuItem{"Copy path", "copy", "copy-path"})
		if s.FileChecksumActive {
			items = append(items, MenuItem{"Cancel checksum", "x", "file:checksum-cancel"})
		} else if item, ok := s.ShellFileEntry(); ok && !item.Dir {
			items = append(items, MenuItem{"Copy SHA-256", "copy", "file:checksum"})
		}
		items = append(items, MenuItem{"Details", "panel-right", "show-details"})
		if _, ok := s.ShellFileEntry(); ok {
			items = append(items, MenuItem{"Windows properties", "info", "shell-file:properties"})
		}
	case strings.HasPrefix(action, "activate-window:"):
		id := strings.TrimPrefix(action, "activate-window:")
		for _, group := range s.WindowGroups {
			for _, w := range group {
				if w.ActionID() == id && w.Token != "" {
					items = windowTargetMenu(w)
					break
				}
			}
		}
	case strings.HasPrefix(action, "app:"):
		_, n, _ := strings.Cut(action, ":")
		pin := "Pin to Start"
		for _, v := range s.Pinned {
			if v == n {
				pin = "Unpin from Start"
			}
		}
		dock := "Pin to taskbar"
		for _, v := range s.DockPinned {
			if v == n {
				dock = "Unpin from taskbar"
			}
		}
		items = []MenuItem{{"Open", "external-link", action}, {pin, "check", "pin:" + n}}
		if !s.UsesTopBar() {
			items = append(items, MenuItem{dock, "check", "dockpin:" + n})
		}
		if group := s.WindowGroups[n]; s.IndependentDock() && s.NativeMode {
			items[0] = MenuItem{"Open new window", "external-link", "app:new:" + n}
			if s.App(n).Packaged() {
				items[0].Label = "Open app"
			}
			if len(group) > 0 || s.App(n).Path != "" {
				items = append(items, MenuItem{"App actions", "layers", "jump:panel:" + n})
			}
			if len(group) == 1 && group[0].Token != "" {
				items = append(items, windowTargetMenu(group[0])...)
			}
		} else if len(group) == 1 && s.IndependentDock() {
			items = append(items, MenuItem{"Arrange window", "layout-grid", "snap:choose:" + group[0].ActionID()})
		}

		if group := s.WindowGroups[n]; len(group) > 1 {
			for i, w := range group {
				if i >= 8 {
					break
				}
				title := w.Title
				if title == "" {
					title = w.Name
				}
				items = append(items, MenuItem{title, "monitor", "activate-window:" + w.ActionID()})
			}
		}
	case action == "noop" && s.Window == "Files":
		items = []MenuItem{{"New folder", "folder-plus", "newfolder"}, {"Paste", "clipboard", "fileop:paste"}, {"Refresh", "refresh-cw", "refresh"}}
		if s.Explorer.NamespaceKey() != "" {
			items = []MenuItem{{"Refresh", "refresh-cw", "refresh"}}
		} else if s.Explorer.LiveEdit && s.Explorer.LiveUndoAvailable && s.Explorer.CanEdit() {
			items = append(items, MenuItem{"Undo last move or rename…", "arrow-left", "fileop:undo"})
		} else if s.Explorer.LiveEdit && s.Explorer.LiveRedoAvailable && s.Explorer.CanEdit() {
			items = append(items, MenuItem{"Redo last move or rename…", "arrow-right", "fileop:redo"})
		}
		if _, ok := s.CommandFolder(true); ok {
			items = append(items, MenuItem{"Open Command Prompt here", "terminal", "folder-command:current"})
		}
		if pin, ok := s.FolderPinMenuItem(s.Explorer.Tab().Current.Path); ok {
			items = append(items, pin)
		}
		if s.Explorer.CanEnableLiveEdit() {
			items = append(items, MenuItem{"Enable editing here…", "pen-line", "live-edit:enable"})
		}
	}
	if len(s.Explorer.SelectedPaths()) > 1 && s.Window == "Files" {
		out := items[:0]
		for _, v := range items {
			if v.Action != "fileop:rename" && v.Action != "open-selected" {
				out = append(out, v)
			}
		}
		items = out
	}
	if (!s.Explorer.CanEdit() || s.FileJob.Active) && s.Window == "Files" {
		out := items[:0]
		for _, v := range items {
			if (!strings.HasPrefix(v.Action, "fileop:") || v.Action == "fileop:copy" && !s.FileJob.Active) && v.Action != "newfolder" {
				out = append(out, v)
			}
		}
		items = out
	}
	if (s.IndependentDock() || s.IndependentDesktop()) && action != "" {
		if s.IndependentDock() && (action == "panel:Start" || action == "panel:Tray" || action == "noop" || action == "desktop:background") {
			desktopLabel := "Show desktop"
			if s.DesktopShown {
				desktopLabel = "Restore windows"
			}
			items = append(items, MenuItem{desktopLabel, "monitor", "desktop:show"})

			items = append(items, MenuItem{"Run command", "terminal", "run:panel"}, MenuItem{"Keyboard shortcuts", "keyboard", "shortcut:panel"}, MenuItem{"Automatic tiling", "layout-grid", "tile:panel"}, MenuItem{"Workspaces", "layers", "workspace:panel"}, MenuItem{"Emoji & symbols", "shapes", "emoji:panel"})
			label := "Enable drag snap"
			if s.DragSnapEnabled {
				label = "Disable drag snap"
			}
			items = append(items, MenuItem{label, "monitor", "tile:drag-snap"})
		}
		if s.SnapUndo {
			items = append(items, MenuItem{"Undo last window move", "arrow-left", "snap:undo"})
		}
		items = append(items, MenuItem{"Return to Windows", "x", "shell:return"})
	}
	if s.OverlayMulti && !s.OverlayPrimary {
		filtered := items[:0]
		for _, v := range items {
			if v.Action != "shortcut:panel" {
				filtered = append(filtered, v)
			}
		}
		items = filtered
	}
	if len(items) > 0 {
		s.Menu = ContextMenu{X: x, Y: y, Items: items}
		s.BindFilesMenu()
		s.Focus = ""
	}
}

func windowTargetMenu(w WindowRef) []MenuItem {
	target := w.ActionID()
	out := []MenuItem{{"Activate", "monitor", "activate-window:" + target}}
	if w.Minimized || w.Maximized {
		out = append(out, MenuItem{"Restore", "monitor", "window:restore:" + target})
	}
	if !w.Minimized && w.CanMinimize {
		out = append(out, MenuItem{"Minimize", "minus", "window:minimize:" + target})
	}
	if !w.Minimized && !w.Maximized && w.CanMaximize {
		out = append(out, MenuItem{"Maximize", "monitor", "window:maximize:" + target})
	}
	if w.CanResize {
		out = append(out, MenuItem{"Arrange window", "layout-grid", "snap:choose:" + target})
	}
	if !w.Minimized {
		if w.AlwaysOnTop {
			out = append(out, MenuItem{"Remove always on top", "pin", "window:unpin-top:" + target})
		} else {
			out = append(out, MenuItem{"Always on top", "pin", "window:pin-top:" + target})
		}
	}
	out = append(out, MenuItem{"Close window…", "x", "window:close:" + target})
	return out
}
