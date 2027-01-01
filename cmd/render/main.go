package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
	xdraw "golang.org/x/image/draw"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func main() {
	screen := flag.String("screen", "desktop", "desktop/start/quick/inbox/explorer/studio/empty")
	motionDemo := flag.Bool("motion-demo", false, "render timed panel transition test frames")
	accent := flag.String("accent", "", "override Studio accent for render")
	dark := flag.Bool("dark", false, "dark theme")
	surface := flag.String("surface", "preview", "preview/window/dock/overlay-desktop")
	w := flag.Int("width", 1366, "physical width")
	h := flag.Int("height", 768, "physical height")
	scale := flag.Float64("scale", 1, "DPI scaling")
	out := flag.String("out", "render.png", "output PNG")
	flag.Parse()
	root, err := model.SampleRoot()
	must(err)
	defer os.RemoveAll(root)
	s := model.New(root)
	s.Now = time.Date(2026, 12, 31, 16, 42, 0, 0, time.Local)
	s.Month = time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	s.Dark = *dark
	switch *screen {
	case "multi-primary", "multi-primary-menu", "multi-secondary", "multi-secondary-menu":
		s.Surface = model.SurfaceDock
		s.OverlayMulti = true
		s.OverlayPrimary = strings.HasPrefix(*screen, "multi-primary")
		s.NativeMode = true
		s.DockPinned = []string{"Files", "Jelajah", "Nada", "Baca", "Tonton", "Studio"}
		s.DockApps = append([]string{}, s.DockPinned...)
		if s.OverlayPrimary {
			s.Running = map[string]bool{"Files": true, "Jelajah": true}
			s.Foreground = "Jelajah"
			s.WindowGroups = map[string][]model.WindowRef{"Jelajah": {{ID: 100, Title: "Project dashboard", Name: "Jelajah", Token: "example"}}}
		} else {
			s.Running = map[string]bool{"Tonton": true, "Notes": true}
			s.DockApps = append(s.DockApps, "Notes")
			s.Foreground = "Notes"
		}
		if strings.HasSuffix(*screen, "-menu") {
			s.Context("panel:Tray", float64(*w) / *scale - 330, float64(*h) / *scale - 360)
		}
	case "start", "start-native":
		s.Panel = "Start"
		if *screen == "start-native" {
			s.NativeMode = true
		}
		for i, name := range []string{"Documents/Sprint notes.txt", "Downloads/Notes.txt", "Documents/README.md"} {
			p := filepath.Join(root, filepath.FromSlash(name))
			info, err := os.Stat(p)
			if err == nil {
				s.RecordRecent(p, s.Now.Add(time.Duration(i-3)*time.Hour), info.Size(), true)
			}
		}
	case "quick", "quick-dark", "quick-media", "quick-media-paused", "quick-media-unseekable", "quick-media-drag", "quick-media-compact", "quick-media-bottom":
		s.Panel = "Quick"
		s.Devices.Media = model.MediaSession{Source: "example.player", Title: "Example track", Artist: "Example artist", Active: true, Playing: false, CanPlay: true}
		if strings.HasPrefix(*screen, "quick-media") {
			const second = model.MediaTicksPerSecond
			s.Devices.Media = model.MediaSession{Source: "example.player", Title: "Evening playlist", Artist: "Local media player", Active: true, Playing: *screen != "quick-media-paused", CanPlay: true, CanPause: true, CanNext: true, CanPrevious: true, CanSeek: *screen != "quick-media-unseekable", Timeline: model.MediaTimeline{Start: 0, End: 237 * second, MinSeek: 0, MaxSeek: 237 * second, Position: 94 * second, Updated: s.Now, Rate: 1}}
			if *screen == "quick-media-compact" {
				s.PanelScroll = 1
			}
			if *screen == "quick-media-bottom" {
				s.PanelScroll = 99
			}
			if *screen == "quick-media-drag" {
				s.SliderPreview = model.SliderPreview{Active: true, Prefix: "media:seek:", Fraction: .68}
			}
		}
		if *screen == "quick-dark" {
			s.Window = "Files"
			s.Explorer.Jump(filepath.Join(root, "Documents"))
			s.Explorer.Go(filepath.Join(root, "Documents", "WinGo"))
		}
		s.Devices.BrightnessAvailable = true
		s.Devices.Brightness = 85
		s.Devices.AudioAvailable = true
		s.Devices.Volume = 54
		s.Devices.Available = true
		s.Devices.Battery = 82
		s.Devices.WiFiConnected = true
		s.Devices.Radios.WiFi = model.RadioState{Known: true, On: true, CanChange: true}
		s.Devices.Radios.Bluetooth = model.RadioState{Known: true, On: true, CanChange: true}
	case "calendar-direct":
		s.NativeMode = true
		s.WindowsInbox.Selected = true
		s.Act("app:Calendar")
	case "files-filter-selection":
		s.Window = "Files"
		dir := filepath.Join(root, "Documents")
		s.Explorer.Jump(dir)
		s.Explorer.Tab().View = model.Details
		s.Explorer.Select(filepath.Join(dir, "README.md"))
		s.Explorer.Detail = true
		s.Act("focus:file")
		s.ReplaceText("Sprint")
		s.SetFocus("")
	case "windows-inbox-consent", "windows-inbox-demo", "windows-inbox-denied", "windows-inbox-empty":
		s.NativeMode = true
		s.Panel = "Inbox"
		s.WindowsInbox.Selected = true
		if *screen == "windows-inbox-demo" {
			s.WindowsInbox.Enabled = true
			s.WindowsInbox.SetRows([]model.WindowsNotice{{ID: 3, Created: 134324927000000000, App: "Example Calendar", Title: "Design review", Body: "Starts in 15 minutes"}, {ID: 2, Created: 134324926000000000, App: "Example Files", Title: "Export finished", Body: "Your document is ready"}, {ID: 1, Created: 134324925000000000, App: "Example Mail", Title: "New message", Body: "A sample notification"}}, false)
		} else if *screen == "windows-inbox-empty" {
			s.WindowsInbox.Enabled = true
			s.WindowsInbox.SetRows(nil, false)
		} else if *screen == "windows-inbox-denied" {
			s.WindowsInbox.Status = "Windows denied notification access"
		}
	case "inbox-demo", "inbox-compact-calendar", "inbox-native-demo":
		s.Panel = "Inbox"
		if *screen == "inbox-compact-calendar" {
			s.InboxCalendar = true
		}
		if *screen == "inbox-native-demo" {
			s.NativeMode = true
		}
		s.Notify("Mail", "Design review", "The updated desktop mockups are ready.", "inbox")
		s.Notify("Files", "Copy complete", "3 items copied to Documents.", "folder-open")
	case "inbox", "inbox-native-empty":
		s.Panel = "Inbox"
		if *screen == "inbox-native-empty" {
			s.NativeMode = true
		}
	case "studio-wallpaper", "studio-wallpaper-custom", "studio-wallpaper-wait", "desktop-wallpaper-custom":
		if *screen != "desktop-wallpaper-custom" {
			s.Window = "Studio"
			s.StudioPage = "Wallpaper"
		}
		if *screen == "studio-wallpaper-wait" {
			s.WallpaperLoading = true
			s.WallpaperPendingName = "DSC_2797.jpg"
		}
		if *screen == "studio-wallpaper-custom" || *screen == "desktop-wallpaper-custom" {
			// Use the already supplied Astra Photos local image fixture rather
			// than adding new imagery to the actual application.
			p := filepath.Join(root, "DSC_2797.jpg")
			data, e := os.ReadFile(filepath.Join("dist", "astra-photo-fixture", "DSC_2797.jpg"))
			must(e)
			must(os.WriteFile(p, data, 0600))
			s.WallpaperPath = p
			s.WallpaperLoadedPath = p
			s.WallpaperImage, e = model.LoadWallpaper(p)
			must(e)
		}
	case "studio", "studio-accent-demo":
		s.Window = "Studio"
		if *screen == "studio-accent-demo" {
			s.Accent = "#4233a0"
		}
		s.Devices.BrightnessAvailable = true
		s.Devices.Brightness = 85
		s.Devices.AudioAvailable = true
		s.Devices.Volume = 54
		s.Devices.WiFiConnected = true
		s.Devices.Radios.WiFi = model.RadioState{Known: true, On: true, CanChange: true}
		s.Devices.Radios.Bluetooth = model.RadioState{Known: true, On: true, CanChange: true}
		s.Devices.BluetoothDevices = []model.BluetoothDevice{{Name: "Example headphones", Connected: true, Paired: true}}
	case "recycle-native-demo", "recycle-native-empty":
		s.Window = "Files"
		s.Explorer.ReadOnly = true
		s.Explorer.ShowNamespace(model.RecycleNamespace)
		s.Explorer.BeginNamespace(model.RecycleNamespace, false)
		rows := []model.NamespaceItem{}
		if *screen == "recycle-native-demo" {
			for i, n := range []string{"Old draft.docx", "Cover.png", "Research notes", "Budget.xlsx"} {
				rows = append(rows, model.NamespaceItem{ID: fmt.Sprintf("example-%d", i), Name: n, Path: `C:\Users\Example\Documents\` + n, Kind: "File", Size: uint64(24576 * (i + 1)), Deleted: s.Now.Add(-time.Duration(i*3+1) * time.Hour), Dir: i == 2})
			}
			rows[2].Kind = "Folder"
			s.Explorer.Select(rows[0].ID)
		}
		s.Explorer.FinishNamespace(model.RecycleNamespace, model.NamespaceListing{Rows: rows})
	case "network-demo", "network-shares-demo":
		s.Window = "Files"
		s.Explorer.ReadOnly = true
		key := model.NetworkNamespace
		paths := []string{`\\HOME-NAS`, `\\DESKTOP-EXAMPLE`, `\\OFFICE-PC`}
		server := ""
		if *screen == "network-shares-demo" {
			server = `\\HOME-NAS`
			key = model.NetworkServerPrefix + server
			paths = []string{`\\HOME-NAS\Documents`, `\\HOME-NAS\Shared`, `\\HOME-NAS\Archive`}
		}
		s.Explorer.ShowNamespace(key)
		key = s.Explorer.NamespaceKey()
		s.Explorer.BeginNamespace(key, false)
		s.Explorer.FinishNamespace(key, model.NamespaceListing{Rows: model.NetworkItems(paths, server)})
	case "explorer", "explorer-tab-hover":
		s.Window = "Files"
		s.Explorer.Jump(filepath.Join(root, "Documents"))
		s.Explorer.Go(filepath.Join(root, "Documents", "WinGo"))
		s.Explorer.Go(filepath.Join(root, "Documents", "WinGo", "Design"))
		if *screen == "explorer-tab-hover" {
			s.Hover = "tab:0"
		}
	case "inline-folder", "inline-folder-grid", "inline-folder-columns", "column-empty", "file-search-empty", "file-list-loading":
		s.Window = "Files"
		dir := filepath.Join(root, "Documents", "WinGo")
		s.Explorer.Jump(dir)
		s.Explorer.Tab().View = model.Details
		if *screen == "inline-folder-grid" {
			s.Explorer.Tab().View = model.Grid
		}
		if *screen == "inline-folder-columns" || *screen == "column-empty" {
			s.Explorer.Tab().View = model.Columns
		}
		if *screen == "column-empty" {
			p := filepath.Join(dir, "Empty project")
			must(os.Mkdir(p, 0700))
			s.Explorer.Go(p)
		}
		if *screen == "file-search-empty" {
			s.Explorer.Tab().Query = "annual report"
		}
		if *screen == "file-list-loading" {
			s.Explorer.Async = true
			s.Explorer.Read(dir, "")
			for _, req := range s.Explorer.TakeRequests() {
				model.ReadListingObserved(req, func(r model.ListingResult) {
					if r.Progress != nil && r.Progress.Stage == "metadata" && r.Progress.Read == 0 {
						s.Explorer.ApplyListing(r)
					}
				})
			}
		}
		if *screen == "inline-folder" || *screen == "inline-folder-grid" || *screen == "inline-folder-columns" {
			s.Act("newfolder")
		}
	case "read-only-edit", "read-only-edit-detail":
		s.Window = "Files"
		s.NativeMode = true
		s.Explorer.ReadOnly = true
		dir := filepath.Join(root, "Documents")
		s.Explorer.Jump(dir)
		s.Explorer.Tab().View = model.Details
		s.Explorer.Select(filepath.Join(dir, "Sprint notes.txt"))
		s.Explorer.Detail = *screen == "read-only-edit-detail"
	case "file-shell-menu", "file-shell-folder-menu":
		s.Window = "Files"
		s.NativeMode = true
		s.Explorer.ReadOnly = true
		dir := filepath.Join(root, "Documents")
		s.Explorer.Jump(dir)
		s.Explorer.Tab().View = model.Details
		target := filepath.Join(dir, "Sprint notes.txt")
		if *screen == "file-shell-folder-menu" {
			target = filepath.Join(dir, "WinGo")
		}
		s.Context("select:"+target, 350, 220)
	case "file-document":
		s.Window = "Files"
		dir := filepath.Join(root, "Documents")
		p := filepath.Join(dir, "Project_Review_Engineering_2026_Draft.docx")
		must(os.WriteFile(p, make([]byte, 355400), 0600))
		s.Explorer.Jump(dir)
		s.Explorer.Tab().View = model.Details
		s.Explorer.Select(p)
		s.Explorer.Detail = true
	case "gallery", "file-detail", "file-sort":
		s.Window = "Files"
		dir := filepath.Join(root, "Pictures")
		data, er := os.ReadFile(filepath.Join("internal", "assets", "wallpaper.png"))
		must(er)
		for _, name := range []string{"Bloom wallpaper.png", "Palette reference.png", "Window design.png"} {
			must(os.WriteFile(filepath.Join(dir, name), data, 0600))
		}
		must(os.WriteFile(filepath.Join(dir, "Visual notes.txt"), []byte("Offline visual fixture"), 0600))
		s.Explorer.Jump(dir)
		if *screen == "gallery" {
			s.Explorer.ShowGallery(dir)
		}
		s.Explorer.Tab().View = model.Grid
		for _, v := range model.ReadListing(model.ListingRequest{Path: dir}).Entries {
			s.Explorer.Thumbnails.GetOrRequest(root, v, true)
		}
		for _, r := range s.Explorer.Thumbnails.TakeRequests() {
			s.Explorer.Thumbnails.Apply(model.ReadThumbnail(r))
		}
		s.Explorer.Select(filepath.Join(dir, "Bloom wallpaper.png"))
		if *screen == "file-detail" {
			s.Explorer.Tab().View = model.Details
			s.Explorer.Detail = true
			if v, ok := s.Explorer.EntryAt(filepath.Join(dir, "Bloom wallpaper.png")); ok {
				s.Explorer.Thumbnails.GetInspectorPhoto(root, v, true)
				for _, req := range s.Explorer.Thumbnails.TakeRequests() {
					s.Explorer.Thumbnails.Apply(model.ReadThumbnail(req))
				}
			}
		}
		if *screen == "file-sort" {
			s.Explorer.Tab().View = model.Details
			s.Panel = "Sort"
		}
	case "tabs", "tab-reopen-demo", "tabs-compact":
		s.Window = "Files"
		s.Explorer.Jump(filepath.Join(root, "Documents"))
		s.Explorer.NewTab()
		s.Explorer.Jump(filepath.Join(root, "Downloads"))
		s.Explorer.NewTab()
		s.Explorer.Jump(filepath.Join(root, "Pictures"))
		s.Explorer.SelectTab(1)
		s.Explorer.Select(filepath.Join(root, "Downloads", "Notes.txt"))
		s.Explorer.Detail = true
		s.Explorer.Tab().View = model.Details
		if *screen == "tabs-compact" {
			s.Act("tabs:collapse")
			s.Explorer.Detail = false
		}
		if *screen == "tab-reopen-demo" {
			s.Explorer.CloseTab(1)
			s.Context("newtab", 455, 85)
		}
	case "details", "grid", "list", "grid-scroll-demo", "full-empty", "full-empty-search", "files-drop-folder", "files-drop-current", "files-drop-grid":
		s.Window = "Files"
		s.Explorer.Go(filepath.Join(root, "Documents"))
		switch *screen {
		case "full-empty", "full-empty-search":
			s.Explorer.Jump(filepath.Join(root, "Pictures"))
			s.Explorer.Tab().View = model.Details
			if *screen == "full-empty-search" {
				s.Explorer.Tab().Query = "missing"
			}
		case "details":
			s.Explorer.Tab().View = model.Details
		case "grid":
			s.Explorer.Tab().View = model.Grid
		case "grid-scroll-demo":
			s.Explorer.Tab().View = model.Grid
			dir := s.Explorer.Tab().Current.Path
			for i := 0; i < 32; i++ {
				p := filepath.Join(dir, fmt.Sprintf("Project-%02d.md", i))
				must(os.WriteFile(p, []byte("Sample"), 0600))
			}
			s.Explorer.Tab().Current.Scroll = 13
			for j, r := range "project-18" {
				s.Explorer.Typeahead(r, s.Now.Add(time.Duration(j)*10*time.Millisecond), 12)
			}

		case "list":
			s.Explorer.Tab().View = model.List
		case "files-drop-folder", "files-drop-current", "files-drop-grid":
			s.Explorer.Tab().View = model.Details
			s.FilesDropTarget = filepath.Join(root, "Documents", "Design")
			if *screen == "files-drop-current" {
				s.FilesDropTarget = filepath.Join(root, "Documents")
			}
			if *screen == "files-drop-grid" {
				s.Explorer.Tab().View = model.Grid
			}

		}
	case "pinned-folders":
		s.Window = "Files"
		dir := filepath.Join(root, "Documents")
		s.Explorer.Jump(dir)
		s.ChangeFolderPin(filepath.Join(dir, "WinGo"), true)
		s.ChangeFolderPin(filepath.Join(dir, "Archive"), true)
		s.Explorer.Jump(filepath.Join(dir, "WinGo"))
	case "desktop-menu":
		s.Context("desktop:background", 220, 160)
	case "desktop-hover":
		s.Hover = "desktop-icon:pc"
	case "desktop-drag":
		s.MoveDesktopIcon("pc", 420, 240, float64(*w), float64(*h))
	case "home-empty", "home-single", "folder-inspector", "folder-inspector-selected", "folder-inspector-scrolled":
		s.Window = "Files"
		if *screen == "home-single" {
			p := filepath.Join(root, "Documents", "README.md")
			if info, err := os.Stat(p); err == nil {
				s.RecordRecent(p, s.Now.Add(-20*time.Second), info.Size(), true)
			}
		}
		if *screen == "folder-inspector" || *screen == "folder-inspector-selected" || *screen == "folder-inspector-scrolled" {
			dir := filepath.Join(root, "Documents", "WinGo")
			data, err := os.ReadFile(filepath.Join("internal", "assets", "wallpaper.png"))
			must(err)
			must(os.WriteFile(filepath.Join(dir, "Desktop.png"), data, 0600))
			// A genuine fixture file, not a made-up preview: decode its actual pixels.
			for _, v := range model.ReadListing(model.ListingRequest{Path: dir}).Entries {
				s.Explorer.Thumbnails.GetOrRequest(root, v, true)
			}
			for _, request := range s.Explorer.Thumbnails.TakeRequests() {
				s.Explorer.Thumbnails.Apply(model.ReadThumbnail(request))
			}
			s.Explorer.Jump(filepath.Join(root, "Documents"))
			if *screen == "folder-inspector" || *screen == "folder-inspector-scrolled" {
				s.Explorer.Go(dir)
				s.Explorer.Tab().View = model.Columns
			} else {
				s.Explorer.Tab().View = model.Details
				s.Explorer.Select(dir)
			}
			s.Explorer.Detail = true
			if *screen == "folder-inspector-scrolled" {
				s.FilesDetailScroll = 4
			}
		}
	case "home", "home-scrolled", "home-search-places", "home-search-recent", "home-search-empty":
		s.Window = "Files"
		if *screen == "home-scrolled" {
			s.Explorer.Tab().Current.Scroll = 4
		}
		for i, name := range []string{"Documents/Sprint notes.txt", "Downloads/Notes.txt", "Documents/README.md"} {
			p := filepath.Join(root, filepath.FromSlash(name))
			info, err := os.Stat(p)
			if err == nil {
				s.RecordRecent(p, s.Now.Add(time.Duration(i-3)*time.Hour), info.Size(), true)
			}
		}
		switch *screen {
		case "home-search-places":
			s.Explorer.Tab().Query = "down"
		case "home-search-recent":
			s.Explorer.Tab().Query = "notes"
		case "home-search-empty":
			s.Explorer.Tab().Query = "annual report"
		}
	case "allapps":
		s.Panel = "All apps"
	case "return-native-demo", "windowgroup-native-demo", "windowgroup-preview-demo", "windowgroup-preview-fixture":
		s.NativeMode = true
		s.Surface = model.SurfaceDock
		if *screen == "return-native-demo" {
			s.Panel = "Tray"
		} else {
			s.Panel = "Windows"
			s.GroupName = "Jelajah"
			s.WindowGroups = map[string][]model.WindowRef{"Jelajah": {{ID: 1, Token: "000000000000000000000001", Title: "Example design reference", CanResize: true, CanMinimize: true, CanMaximize: true}, {ID: 2, Token: "000000000000000000000002", Title: "Example reading list", CanResize: true, Minimized: true}}}
			s.GroupSelection = s.WindowGroups["Jelajah"][0].ActionID()
			if *screen == "windowgroup-preview-fixture" {
				s.GroupPreview = true
				s.GroupName = "Files"
				s.WindowGroups = map[string][]model.WindowRef{"Files": {{ID: 1, Token: "000000000000000000000001", Title: "Design folder", CanResize: true}, {ID: 2, Token: "000000000000000000000002", Title: "Documents", CanResize: true}}}
				s.GroupSelection = s.WindowGroups["Files"][0].ActionID()
				s.GroupPreviewFixtures = map[string]image.Image{}
				for i, v := range s.WindowGroups["Files"] {
					sample := model.New(root)
					sample.Dark = *dark
					sample.Window = "Files"
					sample.Surface = model.SurfaceWindow
					sample.Explorer.Jump(filepath.Join(root, "Documents"))
					if i == 0 {
						sample.Explorer.Go(filepath.Join(root, "Documents", "WinGo"))
					}
					eng, e := ui.New()
					must(e)
					frame := eng.Render(sample, 960, 600, 1)
					eng.Close()
					s.GroupPreviewFixtures[v.ActionID()] = frame.Image
				}
			}
			if *screen == "windowgroup-preview-demo" {
				s.GroupPreview = true
				s.GroupPreviewUnavailable = map[string]bool{s.WindowGroups["Jelajah"][0].ActionID(): true, s.WindowGroups["Jelajah"][1].ActionID(): true}
			}
			s.Running = map[string]bool{"Jelajah": true}
		}
	case "tray":
		s.Panel = "Tray"
	case "brutal-tray", "brutal-run", "brutal-commands", "brutal-restore-windows", "brutal-start", "brutal-shortcuts":
		s.NativeMode = true
		s.OverlayBrutal = true
		s.BrutalActive = true
		s.Surface = model.SurfaceDock
		s.Panel = "Tray"
		if *screen == "brutal-run" {
			s.Panel = "Run"
			s.RunInput = "explorer.exe"
			s.SetFocus("run")
		}
		if *screen == "brutal-start" {
			s.Panel = "Start"
			s.BrutalStartKey = true
		}
		if *screen == "brutal-shortcuts" {
			s.Panel = "Shortcuts"
			s.BrutalStartKey = true
			s.ShortcutsEnabled = true
			s.NativeMode = false
			s.ShortcutBindings = []model.ShortcutBinding{
				{Name: "Search", Requested: "Alt + Space", Actual: "Alt + Space", Registered: true},
				{Name: "Run", Requested: "Win + R", Actual: "Win + R", Registered: true},
				{Name: "Files", Requested: "Win + E", Actual: "Win + E", Registered: true},
				{Name: "Studio", Requested: "Win + I", Actual: "Win + I", Registered: true},
				{Name: "Show desktop", Requested: "Win + D", Actual: "Win + D", Registered: true},
				{Name: "Task Manager", Requested: "Ctrl + Alt + T", Actual: "Ctrl + Alt + T", Registered: true},
				{Name: "Clipboard", Requested: "Win + V", Actual: "Ctrl + Alt + V", Registered: true},
				{Name: "Emoji", Requested: "Win + .", Actual: "Ctrl + Alt + .", Registered: true},
			}
		}
		if *screen == "brutal-commands" || *screen == "brutal-restore-windows" {
			s.Panel = ""
			s.DesktopShown = *screen == "brutal-restore-windows"
			s.Context("panel:Tray", float64(*w)/2, float64(*h)-100)
		}
	case "search-index-drives", "search-index-setup":
		s.Panel = "Search"
		s.NativeMode = true
		s.Explorer.ReadOnly = true
		s.Query = "report"
		s.SetFocus("search")
		if *screen == "search-index-drives" {
			s.Index = model.FileIndex{Root: "Local drives", Finished: s.Now, Volumes: []model.VolumeIndexStat{{Root: root, Backend: "Accessible folder walk", Indexed: 3, Partial: true}}, Partial: true}
			for _, n := range []string{"Documents/Annual report.pdf", "Documents/Report draft.docx", "Downloads/Report notes.txt"} {
				s.Index.Entries = append(s.Index.Entries, model.IndexEntryFor(filepath.Join(root, filepath.FromSlash(n)), filepath.Base(n), false))
			}
			if k, ok := s.CurrentIndexQuery(); ok {
				s.ApplyIndexQuery(k, s.Index.Query(s.Query, 64))
			}
		}
	case "search-content", "search-content-progress", "search-content-empty":
		s.Panel = "Search"
		s.NativeMode = true
		s.Explorer.Async = true
		s.Explorer.ReadOnly = true
		s.SetFocus("search")
		s.Query = "text:annual report"
		for _, n := range []string{"Report draft.md", "Meeting notes.txt", "Project plan.txt"} {
			text := "Annual report planning"
			if n == "Project plan.txt" {
				text = "Other work"
			}
			must(os.WriteFile(filepath.Join(root, "Documents", n), []byte(text), 0600))
		}
		s.Index = model.BuildIndex(context.Background(), root, 1024)
		if *screen == "search-content-empty" {
			s.Query = "text:unmatched phrase"
		}
		k, ok := s.CurrentIndexQuery()
		if ok {
			if *screen == "search-content-progress" {
				s.ApplyContentProgress(k, model.ContentProgress{Scanned: 7})
			} else {
				rows, p, e := s.Index.SearchContent(context.Background(), s.Query, func(path string, budget int64) ([]byte, error) {
					fs, e := os.OpenRoot(root)
					if e != nil {
						return nil, e
					}
					defer fs.Close()
					rel, e := filepath.Rel(root, path)
					if e != nil {
						return nil, e
					}
					return model.ReadContentFile(fs, rel, budget)
				}, nil)
				must(e)
				s.ApplyIndexQuery(k, rows)
				s.ApplyContentProgress(k, p)
			}
		}
	case "workspaces", "workspaces-empty", "workspaces-loading":
		s.Panel = "Workspaces"
		if *screen == "workspaces-loading" {
			s.WorkspaceLoading = true
			break
		}
		var rows []model.WorkspaceWindow
		if *screen == "workspaces" {
			for i, v := range []struct {
				title, name, key string
				current          bool
			}{
				{"Design review", "Jelajah", "A", true}, {"Notes — A quieter desktop", "Notes", "A", true}, {"WinGo project", "Files", "A", true}, {"Build output", "Terminal", "B", false}, {"Music library", "Nada", "B", false}, {"Research PDF", "Baca", "C", false},
			} {
				rows = append(rows, model.WorkspaceWindow{Ref: model.WindowRef{ID: uint64(i + 1), Token: fmt.Sprintf("%024x", i+1), Title: v.title, Name: v.name}, Current: v.current, Desktop: v.key})
			}
		}
		s.SetWorkspaceSnapshot(model.WorkspaceSnapshot{Available: true, Groups: model.GroupWorkspaces(rows)})
		if len(rows) > 0 {
			s.WorkspaceSelected = rows[0].Ref.ActionID()
			s.WorkspaceTarget = "b"
			s.WorkspaceStatus = "Design fixture (example desktop windows)"
		}
	case "emoji-panel", "emoji-search", "emoji-symbols", "emoji-recent-empty":
		s.Panel = "Emoji"
		s.Emoji.Reset()
		s.SetFocus("emoji")
		if *screen == "emoji-search" {
			s.Emoji.Query = "heart"
			s.SetFocus("emoji")
		}
		if *screen == "emoji-symbols" {
			s.Emoji.ChooseCategory(model.EmojiSymbols)
		}
		if *screen == "emoji-recent-empty" {
			s.Emoji.ChooseCategory(model.EmojiRecent)
		}
	case "jump-actions", "jump-empty", "jump-loading":
		s.Panel = "App actions"
		s.JumpApp = "Jelajah"
		if *screen == "jump-loading" {
			s.JumpLoading = true
		} else if *screen == "jump-empty" {
			s.JumpList.Status = "This app has no matching custom actions"
		} else {
			s.JumpList = model.JumpSnapshot{Status: "Design fixture (example app actions)", Groups: []model.JumpGroup{{Title: "Tasks", Items: []model.JumpAction{{ID: "demo-1", Title: "New window"}, {ID: "demo-2", Title: "New private window"}}}, {Title: "Recently closed", Items: []model.JumpAction{{ID: "demo-3", Title: "Design reference"}, {ID: "demo-4", Title: "Reading list"}}}}}
		}
	case "run-panel":
		s.Panel = "Run"
		s.RunInput = `notepad.exe`
		s.SetFocus("run")
		s.RunHistory = []string{"calc.exe", "notepad.exe", "ms-settings:display"}
		s.RunCursor = -1
	case "shortcuts-panel":
		s.Panel = "Shortcuts"
		s.ShortcutBindings = []model.ShortcutBinding{{Name: "Search", Requested: "Alt + Space", Actual: "Alt + Space", Registered: true}, {Name: "Run", Requested: "Win + R", Actual: "Ctrl + Alt + R", Registered: true}, {Name: "Files", Requested: "Win + E", Actual: "Ctrl + Alt + E", Registered: true}, {Name: "Studio", Requested: "Win + I", Actual: "Ctrl + Alt + I", Registered: true}, {Name: "Screenshot", Requested: "Win + Shift + S", Actual: "Ctrl + Alt + S", Registered: true}, {Name: "Clipboard", Requested: "Win + V", Actual: "Ctrl + Alt + V", Registered: true}, {Name: "Task Manager", Requested: "Ctrl + Shift + Esc"}}
		s.ShortcutsEnabled = true
	case "search", "search-hit", "search-keyboard":
		s.Panel = "Search"
		s.Query = "xxz"
		if *screen == "search-keyboard" {
			s.Query = "readme"
			s.SetFocus("search")
			s.StepSearch(1, 5)
		}
		if *screen == "search-hit" {
			s.Query = "design"
			s.SetFocus("search")
		}
	case "filejob-demo", "filejob-partial-demo":
		s.Window = "Files"
		s.Explorer.ReadOnly = true
		s.Explorer.LiveEdit = true
		s.Explorer.Go(filepath.Join(root, "Documents"))
		s.FileJob = model.FileJobView{Visible: true, Active: true, Tracking: true, Op: "copy", Total: 5, Confirmed: 2, Unconfirmed: 3, WorkTotal: 100, WorkDone: 42}
		if *screen == "filejob-partial-demo" {
			s.FileJob.Active = false
			s.FileJob.FinishedCallback = true
			s.FileJob.Confirmed = 3
			s.FileJob.Failed = 1
			s.FileJob.Unconfirmed = 1
			s.FileJob.Error = "Windows reported an incomplete operation"
		}
	case "folderfind-demo", "folderfind-loading":
		s.Window = "Files"
		s.NativeMode = true
		s.Explorer.Async = true
		dir := filepath.Join(root, "Documents")
		s.Explorer.Go(dir)
		s.Explorer.Tab().Query = "readme"
		k, ok := s.BeginFolderFind()
		if !ok {
			panic("folder find fixture unavailable")
		}
		for _, name := range []string{"README.md", "WinGo/README.md", "WinGo/src/README.md"} {
			path := filepath.Join(dir, filepath.FromSlash(name))
			must(os.MkdirAll(filepath.Dir(path), 0700))
			must(os.WriteFile(path, []byte("Sample"), 0600))
		}
		if *screen == "folderfind-loading" {
			s.FolderFind.Indexed = 1240
		} else {
			idx := model.BuildIndex(context.Background(), dir, 1000)
			rows, err := idx.QueryFolderNames(context.Background(), k.Query, 512)
			must(err)
			s.ApplyFolderFind(k, rows, model.IndexProgress{Indexed: len(idx.Entries)}, idx.Partial, "")
			if len(rows) > 1 {
				s.SelectFolderFind(rows[1].Path)
			}
		}
	case "file-search":
		s.Window = "Files"
		s.Explorer.Go(filepath.Join(root, "Documents"))
		s.Explorer.Tab().Query = "xxz"
	case "bin":
		s.Window = "Files"
		s.Explorer.Go(filepath.Join(root, "Recycle Bin"))
		s.Explorer.Tab().View = model.Details
	case "clipboard-astra", "clipboard-astra-empty", "clipboard-astra-confirm", "clipboard-astra-off":
		s.Window = "Clipboard"
		s.ClipHistory.PasteTarget = true
		if *screen != "clipboard-astra-off" {
			s.ClipHistory.Start()
		}
		if *screen == "clipboard-astra" || *screen == "clipboard-astra-confirm" {
			s.ClipHistory.Add(`C:\Users\Demo\Documents\WinGo`, s.Now.Add(-12*time.Minute))
			s.ClipHistory.Add("go build -trimpath ./cmd/wingo", s.Now.Add(-8*time.Minute))
			fixture, _ := filepath.Glob(filepath.Join("dist", "astra-capture-fixture.*"))
			if len(fixture) > 0 {
				im := model.LoadPhoto(fixture[0])
				if im.Err == nil {
					crop := image.NewRGBA(image.Rect(0, 0, 818, 416))
					draw.Draw(crop, crop.Bounds(), im.Image, image.Pt(353, 147), draw.Src)
					s.ClipHistory.AddImage(crop, s.Now.Add(-2*time.Minute))
				}
			}
			s.ClipHistory.Add("Keep the expressive parts where they actually help.", s.Now)
			selected := s.ClipHistory.Selected
			s.ClipHistory.Add("Every element must justify its existence.", s.Now.Add(-15*time.Minute))
			s.ClipHistory.Pin(s.ClipHistory.Selected)
			s.ClipHistory.Selected = selected
		}
		s.ClipHistory.ConfirmClear = *screen == "clipboard-astra-confirm"
	case "clipboard":
		s.Window = "Clipboard"
		s.ClipHistory.Start()
		s.ClipHistory.Add("Example text copied during this session.", s.Now)
		s.ClipHistory.Add("WinGo Bloom visual QA", s.Now)
		s.ClipHistory.Pin(2)
	case "clipboard-off":
		s.Window = "Clipboard"
	case "capture-astra", "capture-astra-screen", "capture-astra-timer", "capture-astra-window", "capture-astra-toast", "record-select":
		s.Window = "Capture"
		fixture, _ := filepath.Glob(filepath.Join("dist", "astra-capture-fixture.*"))
		if len(fixture) > 0 {
			photo := model.LoadPhoto(fixture[0])
			if photo.Err == nil {
				im := image.NewRGBA(photo.Image.Bounds())
				draw.Draw(im, im.Bounds(), photo.Image, photo.Image.Bounds().Min, draw.Src)
				s.Capture.SetImage(im)
				s.Capture.Overlay = true
				s.Capture.Mode = "Region"
				b := im.Bounds()
				s.Capture.Selection = image.Rect(int(float64(b.Dx())*353/1366), int(float64(b.Dy())*147/768), int(float64(b.Dx())*1170/1366), int(float64(b.Dy())*561/768))
			}
		}
		if *screen == "capture-astra-toast" && s.Capture.Image != nil {
			crop := s.Capture.Crop()
			s.Capture.SetImage(crop)
			s.Capture.Overlay = false
			s.Capture.Confirmed = true
			s.Capture.Toast = true
		}
		if *screen == "capture-astra-screen" {
			s.Capture.SetMode("Screen")
		}
		if *screen == "capture-astra-timer" {
			s.Capture.TimerMenu = true
			s.Capture.Delay = 3
		}
		if *screen == "capture-astra-window" {
			s.Capture.Mode = "Window"
		}
		if *screen == "record-select" {
			s.Capture.Recording.Mode = true
			s.Capture.Recording.SystemSound = true
		}
	case "record-setup", "record-hud", "record-paused", "record-finalizing", "record-result", "record-failed":
		s.Window = "Capture"
		s.Surface = model.SurfaceWindow
		s.Capture.Monitors = []model.CaptureMonitor{{Name: "Example monitor", ID: "example", Width: 1920, Height: 1080}}
		s.Capture.Recording.Mode = true
		s.Capture.Recording.SystemSound = true
		if *screen == "record-hud" || *screen == "record-paused" || *screen == "record-finalizing" {
			s.Capture.Recording.Active = true
			s.Capture.Recording.ElapsedMS = 42600
			s.Capture.Recording.Frames = 1278
			s.Capture.Recording.HUDExcluded = true
			s.Capture.Recording.Paused = *screen == "record-paused"
			s.Capture.Recording.Stopping = *screen == "record-finalizing"
		}
		if *screen == "record-result" || *screen == "record-failed" {
			s.Capture.Recording.Done = true
			s.Capture.Recording.Width = 1280
			s.Capture.Recording.Height = 720
			if *screen == "record-result" {
				s.Capture.Recording.Path = "Videos/Recording-example.mp4"
				s.Capture.Recording.ElapsedMS = 42600
				s.Capture.Recording.Frames = 1278
			}
			if *screen == "record-failed" {
				s.Capture.Recording.Error = "Windows Media Foundation is unavailable."
			}
		}
	case "capture":
		s.Window = "Capture"
		s.Capture.Monitors = []model.CaptureMonitor{{Name: "Example monitor", Width: 1600, Height: 1000}}
		photo := model.LoadPhoto(filepath.Join("internal", "assets", "wallpaper.png"))
		if photo.Err == nil {
			im := image.NewRGBA(photo.Image.Bounds())
			draw.Draw(im, im.Bounds(), photo.Image, photo.Image.Bounds().Min, draw.Src)
			s.Capture.SetImage(im)
			s.Capture.Selection = image.Rect(180, 140, 1250, 780)
			s.Capture.Confirmed = true
		}
	case "tiling", "tiling-active":
		s.Panel = "Tiling"
		s.TilingConfig = model.TileConfigDefault()
		s.TilingActive = *screen == "tiling-active"
		if s.TilingActive {
			s.TilingStatus = "Design fixture (3 tiled windows)"
		}
		for i, n := range []string{"Jelajah", "Visual Studio Code", "Files", "Notes"} {
			s.TilingWindows = append(s.TilingWindows, model.TileWindow{ID: uint64(i + 1), Name: n, Action: fmt.Sprintf("%d/000000000000000000000001", i+1), Floating: i == 3})
		}
	case "dock-drop":
		s.Surface = model.SurfaceDock
		s.DockDropTarget = "Jelajah"
	case "snap":
		s.Panel = "Snap"
		s.SnapTitle = "Example editor"
		s.SnapUndo = true
	case "archive-astra", "archive-astra-extract", "archive-astra-empty":
		s.Window = "Archive"
		s.Archive = ui.ArchiveFixture()
		if *screen == "archive-astra-empty" {
			s.Archive.Entries = nil
			s.Archive.Total = 0
			s.Archive.Compressed = 0
		}
		if *screen == "archive-astra-extract" {
			s.Archive.ExtractPanel = true
			s.Archive.ExtractParent = "Downloads"
			s.Archive.OpenAfter = true
		}
	case "archive-tar", "archive-targz", "archive-7z", "archive-7z-extract", "archive-targz-wait":
		s.Window = "Archive"
		ext := ".tar"
		if *screen == "archive-targz" || *screen == "archive-targz-wait" {
			ext = ".tar.gz"
		}
		if *screen == "archive-7z" || *screen == "archive-7z-extract" {
			ext = ".7z"
		}
		p, e := filepath.Abs(filepath.Join("internal", "model", "testdata", "Bloom assets"+ext))
		must(e)
		if ext == ".7z" {
			var request, response bytes.Buffer
			must(model.WriteSevenZipRequest(&request, p, false, nil))
			must(model.RunSevenZipWorker(&request, &response))
			s.Archive, e = model.ReadSevenZipResponse(&response, p)
			must(e)
		} else {
			s.Archive = model.LoadArchive(p)
			if s.Archive.Error != "" {
				panic(s.Archive.Error)
			}
		}
		if *screen == "archive-7z-extract" {
			s.Archive.ExtractPanel = true
			s.Archive.ExtractParent = "Downloads"
			s.Archive.OpenAfter = true
		}
		if *screen == "archive-targz-wait" {
			s.Archive.Busy = true
			s.Archive.Progress = model.ArchiveProgress{Stage: "Reading and validating TAR entries", Done: 4}
		}
	case "archive", "archive-wait":
		s.Window = "Archive"
		s.Archive = model.Archive{Path: "Design assets.zip", Total: 3200000, Compressed: 1800000, Entries: []model.ArchiveEntry{{Name: "References/mockup.png", Size: 2000000}, {Name: "Fonts/Onest.ttf", Size: 1000000}, {Name: "README.md", Size: 200000}}}
		if *screen == "archive-wait" {
			s.Archive.Busy = true
		}
	case "notes-library", "notes-compact-list", "notes-saving", "notes-save-failed", "notes-loading", "notes-checking", "notes-load-failed", "notes-find":
		s.Window = "Notes"
		s.NoteSpace = ui.NotesFixture(s.Now)
		switch *screen {
		case "notes-find":
			s.NoteSpace.FindOpen = true
			s.NoteSpace.FindQuery = "room"
			s.NoteSpace.FindStatus = "Match"
			s.SetFocus("notes-find")
		case "notes-compact-list":
			s.Panel = "Notes sidebar"
		case "notes-saving":
			s.NoteSpace.Dirty = true
		case "notes-save-failed":
			s.NoteSpace.Dirty = true
			s.NoteSpace.Error = "Could not write note library"
		case "notes-loading", "notes-checking", "notes-load-failed":
			s.NoteSpace = model.NewNoteWorkspace()
			s.NoteSpace.LoadProgress = model.NoteLoadProgress{Stage: "Reading local library", Read: 2 << 20, Total: 8 << 20}
			if *screen == "notes-checking" {
				s.NoteSpace.LoadProgress = model.NoteLoadProgress{Stage: "Checking note records", Read: 8 << 20, Total: 8 << 20}
			}
			if *screen == "notes-load-failed" {
				s.NoteSpace.Loading = false
				s.NoteSpace.Error = "Could not read note library"
			}
		}
	case "notes":
		s.Window = "Notes"
		s.Note = model.EmptyNote()
		s.Note.Path = "Sprint notes.txt"
		s.Note.Text = "WinGo Bloom\n\nWindow surfaces, not a replacement shell.\nKeep the approved design intact.\n\nNext: validate the Windows build."
	case "photo-astra", "photo-astra-details", "photo-astra-gallery":
		s.Window = "Photo"
		folder := filepath.Join("dist", "astra-photo-fixture")
		var files []string
		for i := 0; i < 12; i++ {
			files = append(files, filepath.Join(folder, fmt.Sprintf("DSC_%d.jpg", 2804-i)))
		}
		s.Photo.Picked = files
		s.Photo.Apply(model.LoadPhoto(files[0]))
		s.Photo.Thumbs = map[string]image.Image{}
		for _, v := range files {
			s.Photo.Thumbs[v] = model.LoadPhotoThumbnail(v)
		}
		s.Photo.Gallery = *screen == "photo-astra-gallery"
		s.Photo.Details = *screen == "photo-astra-details"
	case "photo-gif", "photo-gif-paused":
		s.Window = "Photo"
		source, e := os.Open(filepath.Join("internal", "assets", "wallpaper.png"))
		must(e)
		base, _, e := image.Decode(source)
		must(e)
		must(source.Close())
		crop := image.NewRGBA(image.Rect(0, 0, 1008, 568))
		xdraw.BiLinear.Scale(crop, crop.Bounds(), base, base.Bounds(), draw.Src, nil)
		// Adaptive fixture-only palette preserves the source illustration
		// without introducing artificial checkerboard dithering.
		type sample struct{ n, r, g, b int }
		hist := map[uint16]sample{}
		for yy := 0; yy < 568; yy += 2 {
			for xx := 0; xx < 1008; xx += 2 {
				v := crop.RGBAAt(xx, yy)
				k := uint16(v.R>>4)<<8 | uint16(v.G>>4)<<4 | uint16(v.B>>4)
				a := hist[k]
				a.n++
				a.r += int(v.R)
				a.g += int(v.G)
				a.b += int(v.B)
				hist[k] = a
			}
		}
		keys := make([]uint16, 0, len(hist))
		for k := range hist {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			a, b := hist[keys[i]], hist[keys[j]]
			if a.n != b.n {
				return a.n > b.n
			}
			return keys[i] < keys[j]
		})
		var pal color.Palette
		for _, k := range keys[:min(256, len(keys))] {
			a := hist[k]
			pal = append(pal, color.RGBA{uint8(a.r / a.n), uint8(a.g / a.n), uint8(a.b / a.n), 255})
		}
		var frames []*image.Paletted
		for i := 0; i < 4; i++ {
			frame := image.NewPaletted(image.Rect(0, 0, 960, 540), pal)
			draw.Draw(frame, frame.Bounds(), crop, image.Pt(i*16, 14), draw.Src)
			frames = append(frames, frame)
		}
		path := filepath.Join(root, "Bloom motion.gif")
		fp, e := os.Create(path)
		must(e)
		must(gif.EncodeAll(fp, &gif.GIF{Image: frames, Delay: []int{15, 15, 15, 15}, LoopCount: 0, Config: image.Config{ColorModel: pal, Width: 960, Height: 540}}))
		must(fp.Close())
		s.Photo.Apply(model.LoadPhoto(path))
		if s.Photo.GIF != nil {
			s.Photo.GIF.Advance()
			if *screen == "photo-gif-paused" {
				s.Photo.GIF.Advance()
			}
			s.Photo.Image = s.Photo.GIF.Image()
			s.Photo.GIFPlaying = *screen == "photo-gif"
		}
	case "photo", "photo-wait":
		s.Window = "Photo"
		if *screen == "photo-wait" {
			s.Photo.Loading = true
			s.Photo.Path = filepath.Join("internal", "assets", "wallpaper.png")
			model.LoadPhotoObserved(s.Photo.Path, func(p model.PhotoProgress) {
				if p.Stage == "Decoding image" {
					s.Photo.Progress = p
				}
			})
		} else {
			s.Photo.Apply(model.LoadPhoto(filepath.Join("internal", "assets", "wallpaper.png")))
		}
	case "player-empty", "player-audio", "player-video":
		s.Window = "Player"
		if *screen != "player-empty" {
			s.Player.Queue = []string{filepath.Join(root, "Local recording.wav"), filepath.Join(root, "Sample clip.mp4"), filepath.Join(root, "Second recording.wav")}
			s.Player.Index = 0
			s.Player.QueueOpen = true
			s.Player.Snapshot = model.PlayerSnapshot{State: model.PlayerPlaying, Known: true, Position: 54 * model.PlayerSecond, Duration: 210 * model.PlayerSecond, PositionKnown: true, DurationKnown: true, Volume: .7, VolumeKnown: true, MutedKnown: true}
			if *screen == "player-video" {
				s.Player.Index = 1
				s.Player.Snapshot.VideoKnown = true
				s.Player.Snapshot.Width = 1280
				s.Player.Snapshot.Height = 720
			}
		}
	case "calc-programmer", "calc-programmer-binary":
		s.Window = "Calc"
		s.CalcKey("mode:programmer")
		s.CalcProg.Base = 16
		s.CalcProg.Bits = 64
		s.CalcProg.Input = "FF00 | 00FF"
		if *screen == "calc-programmer-binary" {
			s.CalcProg.Base = 2
			s.CalcProg.Input = "~0"
		}
		s.SetFocus("calc-programmer")
	case "calc-converter", "calc-converter-menu":
		s.Window = "Calc"
		s.CalcKey("mode:converter")
		s.CalcUnits.Category = 0
		s.CalcUnits.From = 3
		s.CalcUnits.To = 7
		s.CalcUnits.Input = "100"
		s.SetFocus("calc-unit")
		if *screen == "calc-converter-menu" {
			s.CalcUnitMenu("category", 32, 90)
		}
	case "calc-empty", "calc-science":
		s.Window = "Calc"
		if *screen == "calc-science" {
			s.CalcScientific = true
		}
	case "calc":
		s.Window = "Calc"
		s.CalcInput = "200+10%"
		s.EvaluateCalc()
	case "disk-astra", "disk-astra-path", "disk-astra-wait", "disk-allocated", "disk-allocated-detail", "disk-allocated-partial", "disk-allocated-wait", "disk-allocated-unknown":
		s.Window = "Disk"
		s.DiskOrigin = "Local Disk (C:)"
		s.Disk = model.DiskReport{Root: "Local Disk (C:)", Capacity: 476000000000, Available: 183700000000, Finished: s.Now}
		for i, v := range []struct {
			name string
			size float64
		}{{"Users", 123.2}, {"Program Files", 64.7}, {"Windows", 42.4}, {"Games", 28.8}, {"ProgramData", 15.4}, {"Recovery", 7.4}, {"System files", 6.3}, {"Temporary files", 4.1}} {
			s.Disk.Items = append(s.Disk.Items, model.DiskItem{Name: v.name, Path: fmt.Sprintf("example-%d", i), Bytes: uint64(v.size * 1e9), Directory: true})
			s.Disk.Bytes += uint64(v.size * 1e9)
		}
		if strings.HasPrefix(*screen, "disk-allocated") {
			s.DiskAllocated = true
			s.Disk.Allocated = true
			for i := range s.Disk.Items {
				s.Disk.Items[i].LogicalBytes = s.Disk.Items[i].Bytes * 12 / 10
				s.Disk.LogicalBytes += s.Disk.Items[i].LogicalBytes
			}
			s.Disk.Items = append(s.Disk.Items, model.DiskItem{Name: "backup.log", Path: "example-file", Bytes: 4096, LogicalBytes: 1692}, model.DiskItem{Name: "original-copy.log", Path: "example-shared", LogicalBytes: 1692, SharedLinks: 1})
			s.Disk.Bytes += 4096
			s.Disk.SharedLinks = 1
			s.Disk.LogicalBytes += 3384
			s.Disk.Files = 9851
			if *screen == "disk-allocated-detail" {
				s.DiskSelected = "example-shared"
			}
			if *screen == "disk-allocated-partial" {
				s.Disk.UnknownAllocation = 12
				s.Disk.Skipped = 4
				s.Disk.Partial = true
				s.Disk.Items = append(s.Disk.Items, model.DiskItem{Name: "unavailable.bin", Path: "example-unavailable", LogicalBytes: 64000, UnknownAllocation: 1})
			}
			if *screen == "disk-allocated-wait" {
				s.DiskLoading = true
				s.Disk.Finished = time.Time{}
				s.Disk.Items = nil
			}
			if *screen == "disk-allocated-unknown" {
				s.Disk.Bytes = 0
				s.Disk.Items = []model.DiskItem{{Name: "unavailable.bin", Path: "example-unavailable", UnknownAllocation: 1, LogicalBytes: 64000}}
				s.Disk.Files = 1
				s.Disk.UnknownAllocation = 1
				s.Disk.SharedLinks = 0
				s.Disk.Partial = true
			}
		}
		if *screen == "disk-astra-path" {
			s.DiskPathMode = true
		}
		if *screen == "disk-astra-wait" {
			s.DiskLoading = true
			s.Disk.Finished = time.Time{}
			s.Disk.Files = 8329
			s.Disk.Dirs = 95
		}
	case "disk":
		s.Window = "Disk"
		s.Disk = model.DiskUsage(context.Background(), root, 500000)
	case "registry-keys", "registry-detail", "registry-loading", "registry-empty":
		s.Window = "Registry"
		s.Surface = model.SurfaceWindow
		s.Registry.Init()
		s.Registry.Navigate("HKCU\\Software\\WinGo")
		if *screen == "registry-loading" {
			s.Registry.Progress = 24
			break
		}
		values := []model.RegistryValueMeta{{Name: "", Kind: 1, Size: 0, Known: true}, {Name: "Accent", Kind: 1, Size: 16, Known: true}, {Name: "EnableAnimations", Kind: 4, Size: 4, Known: true}, {Name: "FolderPins", Kind: 7, Size: 34, Known: true}, {Name: "WindowLayout", Kind: 3, Size: 128, Known: true}}
		for i := range values {
			values[i].ID = model.RegistryValueID(s.Registry.Key, values[i].Name)
		}
		s.Registry.Apply(model.RegistrySnapshot{Key: s.Registry.Key, Children: []string{"Appearance", "Files", "Keyboard", "Workspace"}, Values: values})
		s.Registry.Status = "Design fixture (example registry key)"
		if *screen == "registry-empty" {
			s.Registry.Query = "unmatched"
		}
		if *screen == "registry-detail" {
			s.Registry.Selected = values[1].ID
			s.Registry.Detail = model.RegistryValueDetail{Key: s.Registry.Key, Meta: values[1], Text: "#d4c3ff", CopyText: "#d4c3ff"}
		}
	case "events-list", "events-detail", "events-loading", "events-empty":
		s.Window = "Events"
		s.Surface = model.SurfaceWindow
		s.EventLog.Channel = "System"
		if *screen == "events-loading" {
			s.EventLog.Loading = true
			s.EventLog.Progress = 42
			break
		}
		if *screen == "events-empty" {
			s.EventLog.Query = "unmatched"
		}
		list := []model.EventRecord{}
		for i, v := range []struct {
			p     string
			id    uint32
			level uint8
		}{{"Example Service Control", 7036, 4}, {"Example storage", 129, 3}, {"Example device setup", 20001, 4}, {"Example network driver", 10400, 2}, {"Example power manager", 105, 4}, {"Example kernel", 1, 4}, {"Example DNS client", 1014, 3}, {"Example system", 6005, 4}, {"Example update service", 19, 4}} {
			list = append(list, model.EventRecord{Channel: "System", RecordID: uint64(1000 - i), EventID: v.id, Provider: v.p, Level: v.level, Time: s.Now.Add(-time.Duration(i*17+1) * time.Minute)})
		}
		s.EventLog.Apply(model.EventSnapshot{Channel: "System", Events: list})
		s.EventLog.Status = "Design fixture (example events)"
		if *screen == "events-detail" {
			if *scale >= 1.5 {
				s.EventLog.Scroll = 2
			}
			s.EventLog.Selected = list[3].ActionID()
			s.EventLog.Detail = model.EventDetail{Record: list[3], Message: "The example network adapter was temporarily disconnected. This is synthetic data for layout verification; no real system log was accessed.", Fields: []model.EventField{{Name: "Adapter", Value: "Example Wireless"}, {Name: "Status", Value: "Disconnected"}}}
		}
	case "inventory-devices", "inventory-detail", "inventory-loading":
		s.Window = "Devices"
		s.Surface = model.SurfaceWindow
		if *screen == "inventory-loading" {
			s.Inventory.Loading = true
			break
		}
		rows := []model.InventoryDevice{
			{Name: "Integrated graphics", Class: "Display", Manufacturer: "Example Graphics", Known: true, Started: true, Instance: "PCI\\EXAMPLE-GPU", Driver: "{example-display}\\0000", Location: "PCI bus 0"},
			{Name: "Wireless network adapter", Class: "Net", Manufacturer: "Example Network", Known: true, Started: true, Instance: "PCI\\EXAMPLE-NET", Driver: "{example-net}\\0001", Location: "PCI bus 2"},
			{Name: "Bluetooth adapter", Class: "Bluetooth", Manufacturer: "Example Wireless", Known: true, Started: true, Instance: "USB\\EXAMPLE-BT"},
			{Name: "Internal keyboard", Class: "Keyboard", Manufacturer: "Example Input", Known: true, Started: true, Instance: "ACPI\\EXAMPLE-KBD"},
			{Name: "NVMe solid-state drive", Class: "DiskDrive", Manufacturer: "Example Storage", Known: true, Started: true, Instance: "SCSI\\EXAMPLE-SSD"},
			{Name: "USB audio device", Class: "Media", Manufacturer: "Example Audio", Known: true, Problem: 22, Instance: "USB\\EXAMPLE-AUDIO"},
			{Name: "System battery", Class: "Battery", Manufacturer: "Example Power", Known: true, Started: true, Instance: "ACPI\\EXAMPLE-BATTERY"},
			{Name: "USB camera", Class: "Camera", Manufacturer: "Example Camera", Known: false, Instance: "USB\\EXAMPLE-CAM"},
		}
		for i := range rows {
			rows[i].ID = model.DeviceIdentifier(rows[i].Instance)
		}
		s.Inventory.Apply(model.InventorySnapshot{Devices: rows})
		s.Inventory.Status = "Design fixture (example devices)"
		if *screen == "inventory-detail" {
			s.Inventory.Selection = rows[1].ID
		}
	case "tasks-boot", "tasks-boot-loading", "tasks-boot-unavailable":
		s.Window = "Tasks"
		s.Surface = model.SurfaceWindow
		s.TaskTab = "Startup apps"
		s.TaskBootView = true
		if *screen == "tasks-boot-loading" {
			s.TaskBoot.Loading = true
			s.TaskBoot.Progress = 37
			break
		}
		if *screen == "tasks-boot-unavailable" {
			s.TaskBoot.Error = "Windows denied access to the local performance log."
			break
		}
		for i, v := range []struct{ total, main, post uint32 }{{41200, 14800, 26400}, {36900, 14800, 22100}, {51300, 19400, 31900}, {32000, 12400, 19600}, {38200, 15800, 22400}} {
			s.TaskBoot.Samples = append(s.TaskBoot.Samples, model.BootSample{Time: s.Now.Add(-time.Duration(i) * 24 * time.Hour), Record: uint64(i + 1), Total: model.BootDuration{MS: v.total, Known: true}, Main: model.BootDuration{MS: v.main, Known: true}, Post: model.BootDuration{MS: v.post, Known: true}})
		}
		for i, v := range []struct {
			name  string
			delay uint32
		}{{"Example sync client", 6400}, {"Example audio service", 3100}, {"Example update agent", 850}, {"Example status app", 370}} {
			s.TaskBoot.Impacts = append(s.TaskBoot.Impacts, model.BootImpact{Name: v.name, Friendly: v.name, Record: uint64(10 + i), Delay: model.BootDuration{MS: v.delay, Known: true}})
		}
		s.Status = ""
		s.TaskBoot.Error = "Design fixture (example boot measurements)"
	case "tasks-astra", "tasks-astra-detail", "tasks-astra-performance", "tasks-astra-startup", "tasks-astra-counters", "tasks-tree", "tasks-tree-collapsed", "tasks-detail-scroll", "tasks-roles", "tasks-roles-menu", "tasks-memory-detail":
		s.Window = "Tasks"
		s.TaskSort = "CPU"
		s.Tasks = model.ProcessSnapshot{Time: s.Now, CPU: 32, CPUKnown: true, MemoryTotal: 12 << 30, MemoryAvailable: 5669356831, IO: 1_400_000, IOKnown: true}
		for i, v := range []struct {
			name         string
			cpu, mem, io float64
		}{{"Jelajah", 14.2, 1852, .3}, {"Visual Studio Code", 6.1, 912, .8}, {"Nada", 3.8, 244, .1}, {"WinGo Files", 1.5, 79, .1}, {"Terminal", .3, 62, 0}, {"Baca", .1, 48, 0}, {"Desktop Window Manager", 2.4, 115, 0}, {"Windows Audio", .6, 28, 0}, {"WinGo Bar", .4, 31, 0}, {"System", .2, 89, 0}} {
			s.Tasks.Processes = append(s.Tasks.Processes, model.Process{Name: v.name, PID: uint32(1001 + i), Created: uint64(1 + i), Threads: 10, App: i < 6, CPU: v.cpu, CPUKnown: true, Memory: uint64(v.mem * float64(1<<20)), MemoryKnown: true, IO: v.io * 1e6, IOKnown: true})
		}
		if *screen == "tasks-roles" || *screen == "tasks-roles-menu" || *screen == "tasks-memory-detail" {
			s.Tasks.Processes = []model.Process{
				{Name: "WinGo.exe", InternalRole: "Task Manager", PID: 2001, Created: 21, Threads: 10, Memory: 96 << 20, MemoryKnown: true, App: true, CPU: 0.4, CPUKnown: true},
				{Name: "WinGo.exe", InternalRole: "Notes", PID: 2002, Created: 22, Threads: 8, Memory: 72 << 20, MemoryKnown: true, App: true, CPU: 0, CPUKnown: true},
				{Name: "WinGo.exe", InternalRole: "Files", PID: 2003, Created: 23, Threads: 8, Memory: 108 << 20, MemoryKnown: true, App: true, CPU: 0.4, CPUKnown: true},
				{Name: "WinGo.exe", PID: 2004, Created: 24, Threads: 5, Memory: 24 << 20, MemoryKnown: true, CPU: 0, CPUKnown: true},
			}
			s.TaskQuery = "WinGo"
			if *screen == "tasks-memory-detail" {
				s.TaskSelected = 2002
				s.TaskSelectedCreated = 22
				s.TaskMetric = "Memory"
				s.Tasks.Processes[1].WorkingSet = 104 << 20
				s.Tasks.Processes[1].PrivateCommit = 86 << 20
				s.Tasks.Processes[1].CommitAndWorkingSetKnown = true
				for i := 0; i < 30; i++ {
					s.TaskProcessHistory = append(s.TaskProcessHistory, model.TaskSample{Memory: float64(66+i%7) / 122.88, MemoryKnown: true, CPU: 0, CPUKnown: true})
				}
			}
			if *screen == "tasks-roles-menu" {
				s.Context("task:select:2001:21", 165, 350)
			}
		}
		if *screen == "tasks-tree" || *screen == "tasks-tree-collapsed" {
			s.TaskTree = true
			// Example hierarchy with independent process counters.
			s.Tasks.Processes = append(s.Tasks.Processes,
				model.Process{Name: "jelajah-renderer.exe", PID: 2001, ParentPID: 1001, Created: 21, Memory: 362 << 20, MemoryKnown: true, CPU: 3.9, CPUKnown: true},
				model.Process{Name: "jelajah-gpu.exe", PID: 2002, ParentPID: 1001, Created: 22, Memory: 172 << 20, MemoryKnown: true, CPU: 1.5, CPUKnown: true},
				model.Process{Name: "jelajah-utility.exe", PID: 2003, ParentPID: 2001, Created: 23, Memory: 42 << 20, MemoryKnown: true, CPU: .3, CPUKnown: true},
				model.Process{Name: "code-worker.exe", PID: 2004, ParentPID: 1002, Created: 24, Memory: 82 << 20, MemoryKnown: true, CPU: .9, CPUKnown: true})
			if *screen == "tasks-tree-collapsed" {
				s.TaskTreeCollapsed = map[string]bool{"1001:1": true}
			}
		}

		for i := 0; i < 60; i++ {
			v := s.Tasks.Sample()
			v.CPU = 29 + float64((i*i*13+i*31)%19)*.35
			v.Memory = 56 + float64((i%3)-1)*.3
			v.IO = 850000 + float64((i*i*7+i*11)%19)*35000
			s.TaskHistory = append(s.TaskHistory, v)
		}
		if *screen == "tasks-astra-counters" {
			s.Tasks.GPU = 12
			s.Tasks.GPUKnown = true
			s.Tasks.Network = 5e6
			s.Tasks.NetworkKnown = true
			s.Tasks.DiskBusy = 8
			s.Tasks.DiskBusyKnown = true
			for i := range s.Tasks.Processes {
				if i < 6 {
					s.Tasks.Processes[i].GPU = float64(6-i) * .5
					s.Tasks.Processes[i].GPUKnown = true
				}
			}
			for i := range s.TaskHistory {
				s.TaskHistory[i].GPU = 9 + float64(i*i%7)
				s.TaskHistory[i].GPUKnown = true
				s.TaskHistory[i].Network = 3.5e6 + float64(i*i%9)*180000
				s.TaskHistory[i].NetworkKnown = true
			}
		}
		if *screen == "tasks-astra-detail" || *screen == "tasks-detail-scroll" {
			if *screen == "tasks-detail-scroll" {
				s.TaskDetailScroll = 4
			}
			s.TaskSelected = 1001
			s.TaskSelectedCreated = 1
			for i := 0; i < 60; i++ {
				s.TaskProcessHistory = append(s.TaskProcessHistory, model.TaskSample{CPU: 13 + float64((i*i*5+i*9)%17)*.15, CPUKnown: true, Memory: 15, MemoryKnown: true, IO: 300000, IOKnown: true})
			}
		}
		if *screen == "tasks-astra-performance" {
			s.TaskTab = "Performance"
		}
		if *screen == "tasks-astra-startup" {
			s.TaskTab = "Startup apps"
			s.Tasks.Startup = []model.StartupEntry{{Name: "Example client", Source: "Current user Run", Command: "C:/Apps/Example.exe"}, {Name: "Example tray", Source: "Startup folder", Command: "C:/Startup/Example.lnk"}}
		}
	case "tasks":
		s.Window = "Tasks"
		s.TaskSort = "Memory"
		s.Tasks = model.ProcessSnapshot{Time: s.Now, MemoryTotal: 12 << 30, MemoryAvailable: 5 << 30, CPU: 17, CPUKnown: true, Processes: []model.Process{{Name: "Example Editor", PID: 1001, Memory: 256 << 20, MemoryKnown: true, CPU: 2.6, CPUKnown: true}, {Name: "Example Browser", PID: 1002, Memory: 180 << 20, MemoryKnown: true, CPU: 7.1, CPUKnown: true}, {Name: "Example Service", PID: 1003, Memory: 36 << 20, MemoryKnown: true, CPU: .3, CPUKnown: true}}}
	case "audio-demo":
		s.Panel = "Audio"
		s.Devices.AudioAvailable = true
		s.Devices.Volume = 68
		s.Devices.AudioDetails = model.AudioDetails{Available: true, Outputs: []model.OutputDevice{{Name: "Example speakers", ID: "speaker", Default: true, AllRolesDefault: true}, {Name: "Example headphones", ID: "headphones"}}, Sessions: []model.AudioSession{{ID: "session", Name: "Example player", Volume: 42}, {ID: "other", Name: "System sounds", Volume: 80}}}
	case "audio":
		s.Panel = "Audio"
	case "wifi-demo":
		s.Panel = "Wi-Fi"
		s.Devices.WiFiAvailable = true
		s.Devices.WiFiConnected = true
		s.Devices.Radios.WiFi = model.RadioState{Known: true, On: true, CanChange: true}
		s.Devices.Radios.Bluetooth = model.RadioState{Known: true, On: true, CanChange: true}
		s.Devices.WiFiNetworks = []model.WiFiNetwork{{ID: "1", Name: "Example home", RawSSID: "Example home", Adapter: "adapter", Profile: "Example home", BSS: 1, Saved: true, Connected: true, Quality: 90, Secured: true}, {ID: "2", Name: "Example office", RawSSID: "Example office", Adapter: "adapter", Profile: "Example office", BSS: 1, Saved: true, Connectable: true, Quality: 65, Secured: true}, {ID: "3", Name: "Example guest", RawSSID: "Example guest", Adapter: "adapter", BSS: 1, Quality: 40}}
	case "wifi":
		s.Panel = "Wi-Fi"
	case "bluetooth", "bluetooth-demo":
		s.Panel = "Bluetooth"
		if *screen == "bluetooth-demo" {
			s.Devices.Radios.Bluetooth = model.RadioState{Known: true, On: true, CanChange: true}
			s.Devices.BluetoothDevices = []model.BluetoothDevice{{Name: "Example headphones", Connected: true, Paired: true}, {Name: "Example keyboard", Paired: true}, {Name: "Example mouse", Paired: true}}
		}
	case "battery":
		s.Panel = "Battery saver"
		s.Devices.Available = true
		s.Devices.Battery = 82
		s.Devices.Power = model.PowerDetails{Chosen: model.PowerBalanced, Effective: model.PowerBalanced, CanChange: true}
	case "vpn":
		s.Panel = "VPN"
		s.Devices.VPN = model.VPNDetails{Profiles: []model.VPNProfile{{ID: "sample", Name: "Example Work VPN", State: "Not connected", CanConnect: true}}}
	case "accessibility", "accessibility-native-demo":
		s.Panel = "Accessibility"
		if *screen == "accessibility-native-demo" {
			s.NativeMode = true
			s.Devices.Accessibility = model.AccessibilityState{Narrator: model.AccessibilityFeature{Known: true}, Magnifier: model.AccessibilityFeature{Known: true}, Sticky: model.AccessibilityFeature{Known: true, On: true}, Filter: model.AccessibilityFeature{Known: true}}
		}
	case "edit":
		s.Panel = "Edit"
	case "empty":
		s.Window = "Files"
		s.Explorer.Jump(filepath.Join(root, "Documents"))
		s.Explorer.Go(filepath.Join(root, "Documents", "Archive"))
	}
	if *accent != "" {
		s.Accent = *accent
	} else {
		switch s.Window {
		case "Disk", "Tasks", "Notes", "Calc", "Archive", "Photos", "Photo", "Clipboard":
			s.Accent = "#4233a0"
		case "Capture":
			if s.Capture.Overlay || s.Capture.Toast {
				s.Accent = "#4233a0"
			}
		}
	}
	if s.Window == "Files" {
		s.Explorer.Tab().MixedSorting = true
	}
	switch *surface {
	case "window":
		s.Surface = model.SurfaceWindow
	case "dock":
		s.Surface = model.SurfaceDock
		s.Window = ""
	case "overlay-desktop", "overlay-composite":
		s.Surface = model.SurfaceDesktop
		s.Window = ""
		s.Explorer.ReadOnly = true
		if *screen == "overlay-return" {
			s.Context("desktop:background", 155, 130)
		}
		if *screen == "overlay-files" {
			dir := filepath.Join(root, "Desktop")
			must(os.Mkdir(filepath.Join(dir, "Design assets"), 0700))
			must(os.WriteFile(filepath.Join(dir, "Project notes.txt"), []byte("Sample local note"), 0600))
			data, err := os.ReadFile(filepath.Join("internal", "assets", "wallpaper.png"))
			must(err)
			must(os.WriteFile(filepath.Join(dir, "Reference.png"), data, 0600))
			contents := model.ReadListing(model.ListingRequest{Path: dir})
			s.SetDesktopFiles([]string{dir}, contents.Entries, false)
		}
	}
	e, err := ui.New()
	must(err)
	defer e.Close()
	if *motionDemo {
		s.Surface = model.SurfaceDock
		s.Window = ""
		s.Panel = ""
		var controller model.MotionController
		now := time.Unix(0, 0)
		for i, ms := range []int{0, 45, 90, 140, 180, 215, 260, 300} {
			when := now.Add(time.Duration(ms) * time.Millisecond)
			if ms < 180 {
				s.Panel = "Start"
			} else {
				s.Panel = ""
			}
			if i == 0 {
				controller.Sync(now, "", "", "", "", s.Dark, false)
			}
			s.Motion, _ = controller.Sync(when, s.Panel, "", "", s.DockMotionTarget(), s.Dark, false)
			f := e.Render(s, *w, *h, *scale)
			name := fmt.Sprintf("%s-%03d.png", *out, ms)
			file, err := os.Create(name)
			must(err)
			must(png.Encode(file, f.Image))
			file.Close()
		}
		return
	}
	f := e.Render(s, *w, *h, *scale)
	if *screen == "windowgroup-preview-fixture" || strings.HasPrefix(*screen, "brutal-") || strings.HasPrefix(*screen, "multi-") {
		// Compose the real independent dock render over the reference desktop,
		// preserving actual UI pixels; fixture thumbnails are rendered Files screens.
		base := model.New(root)
		base.Surface = model.SurfaceDesktop
		base.Dark = *dark
		base.Now = s.Now
		base.Explorer.ReadOnly = true
		desktop := e.Render(base, *w, *h, *scale)
		draw.Draw(desktop.Image, desktop.Image.Bounds(), f.Image, f.Image.Bounds().Min, draw.Over)
		f.Image = desktop.Image
	}
	if *surface == "overlay-composite" {
		// Render the two independent native Go layers. This is a work-area
		// fixture only, not evidence of real Windows Z-order/Explorer state.
		s.Surface = model.SurfaceDock
		s.Menu = model.ContextMenu{}
		s.Panel = ""
		dock := e.Render(s, *w, *h, *scale)
		draw.Draw(f.Image, f.Image.Bounds(), dock.Image, dock.Image.Bounds().Min, draw.Over)
		f.Hits = append(f.Hits, dock.Hits...)
	}
	file, err := os.Create(*out)
	must(err)
	defer file.Close()
	must(png.Encode(file, f.Image))
	fmt.Printf("%s: %dx%d, %d interactive targets\n", *screen, *w, *h, len(f.Hits))
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
