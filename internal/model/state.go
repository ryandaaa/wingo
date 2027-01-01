package model

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type App struct{ Name, Icon, Color, Path, AUMID string }

var DefaultApps = []App{
	{"Files", "folder-open", "#f2bd56", "", ""}, {"Jelajah", "globe", "#89c5ee", "", ""}, {"Nada", "music-2", "#ff8a73", "", ""}, {"Baca", "book-open", "#a7dcc0", "", ""}, {"Tonton", "play", "#d7c6ff", "", ""}, {"Windows Settings", "settings", "#d6f977", "", ""}, {"Terminal", "terminal", "#185243", "", ""}, {"Photos", "image", "#89c5ee", "", ""}, {"Calendar", "calendar-days", "#89c5ee", "", ""}, {"Calculator", "calculator", "#185243", "", ""}, {"Notes", "notebook-pen", "#d7c6ff", "", ""}, {"7-Zip", "file-archive", "#f2bd56", "", ""}, {"Screenshot", "monitor", "#a7dcc0", "", ""}, {"Clipboard", "clipboard", "#d7c6ff", "", ""}, {"Studio", "shapes", "#d7c6ff", "", ""}, {"Task Manager", "monitor", "#a7dcc0", "", ""}, {"Device Manager", "monitor", "#d7c6ff", "", ""}, {"Event Viewer", "activity", "#d7c6ff", "", ""}, {"Registry Editor", "layers", "#d7c6ff", "", ""}, {"Disk usage", "monitor", "#d7c6ff", "", ""},
}

type WiFiNetwork struct {
	Name, ID, Adapter, AdapterName, Profile, RawSSID string
	BSS                                              uint32
	Connectable                                      bool
	Quality                                          uint32
	Connected, Secured, Saved                        bool
}
type BluetoothDevice struct {
	Name              string
	Connected, Paired bool
}
type DeviceState struct {
	Accessibility                             AccessibilityState
	Media                                     MediaSession
	Radios                                    RadioDetails
	VPN                                       VPNDetails
	Power                                     PowerDetails
	AudioDetails                              AudioDetails
	AudioChanging                             bool
	AudioTarget                               string
	BluetoothDevices                          []BluetoothDevice
	BluetoothStatus                           string
	Brightness                                int
	BrightnessAvailable                       bool
	BrightnessChanging, BrightnessUnconfirmed bool
	BrightnessTarget                          int
	WiFiAvailable, WiFiConnected              bool
	WiFiNetworks                              []WiFiNetwork
	WiFiStatus                                string
	WiFiChanging                              bool
	WiFiTarget                                string
	Volume                                    int
	AudioAvailable, Muted                     bool
	Battery                                   int
	BatterySaver                              bool
	Charging                                  bool
	Available                                 bool
}
type State struct {
	FilesFullscreen                                                                                           bool
	LegacyTrayEnabled                                                                                         bool
	LegacyTrayItems                                                                                           []LegacyTrayItem
	LegacyTrayScroll                                                                                          int
	RenameTarget                                                                                              string
	BatchRename                                                                                               BatchRenameDraft
	FilesSidebarWidth                                                                                         float64
	FilesSidebarHidden                                                                                        bool
	FilesTabRailMode                                                                                          string
	FilesSidebarScroll, FilesDetailScroll                                                                     int
	FolderPins, SessionFolderPins                                                                             []string
	DesktopPositions                                                                                          map[string]DesktopCell
	AppearanceLooks                                                                                           AppearanceLooks
	LooksStatus                                                                                               string
	LooksUnavailable                                                                                          bool
	DesktopLayoutSaved, DesktopLayoutPrevious                                                                 bool
	DesktopIconSize                                                                                           string
	DesktopFiles                                                                                              []DesktopFile
	DesktopSelected                                                                                           string
	DesktopSelection                                                                                          []string
	DesktopMarquee                                                                                            DesktopMarquee
	DesktopDragGroup                                                                                          map[string]DesktopPoint
	DesktopFilesLimited                                                                                       bool
	DesktopIconsHidden                                                                                        bool
	DesktopDrag                                                                                               DesktopMove
	MediaIndicator                                                                                            string
	MediaIndicatorValue                                                                                       int
	MediaIndicatorMuted                                                                                       bool
	DesktopRecycleHover                                                                                       bool
	SwitcherWindows                                                                                           []WindowRef
	SwitcherIndex                                                                                             int
	PreviewPositions                                                                                          map[string]DesktopPoint
	Photo                                                                                                     Photo
	Capture                                                                                                   Capture
	ClipHistory                                                                                               ClipHistory
	Note                                                                                                      Note
	NoteSpace                                                                                                 NoteWorkspace
	Archive                                                                                                   Archive
	SnapTitle                                                                                                 string
	SnapUndo                                                                                                  bool
	DragSnapEnabled                                                                                           bool
	DragSnapPreview                                                                                           Rect
	DragSnapChoice                                                                                            string
	RunInput                                                                                                  string
	RunRevision                                                                                               uint64
	RunHistory                                                                                                []string
	RunCursor                                                                                                 int
	RunStatus                                                                                                 string
	ShortcutsEnabled                                                                                          bool
	ShortcutBindings                                                                                          []ShortcutBinding
	ShortcutOverrides                                                                                         map[string]ShortcutChord
	ShortcutScroll                                                                                            int
	ShortcutEdit, ShortcutMessage                                                                             string
	TilingActive                                                                                              bool
	TilingConfig                                                                                              TileConfig
	TilingWindows                                                                                             []TileWindow
	TilingStatus                                                                                              string
	TilingScroll                                                                                              int
	Workspaces                                                                                                WorkspaceSnapshot
	WorkspaceLoading, WorkspaceClosing                                                                        bool
	WorkspaceSelected, WorkspaceTarget, WorkspaceStatus                                                       string
	WorkspaceScroll                                                                                           int
	WorkspaceWindowScroll                                                                                     int
	WorkspaceMoveMode                                                                                         bool
	Packing                                                                                                   bool
	PreviewMax                                                                                                bool
	CalcInput, CalcResult, CalcError                                                                          string
	CalcRadians, CalcScientific, CalcConverter, CalcProgrammer, CalcHideHistory, CalcHasMemory, CalcEvaluated bool
	CalcMemory                                                                                                float64
	CalcUnits                                                                                                 CalcUnitState
	CalcProg                                                                                                  ProgrammerState
	CalcHistoryScroll                                                                                         int
	CalcHistory                                                                                               []Calculation
	DockMonitor                                                                                               int
	OverlayMonitorDevice                                                                                      string
	OverlayMulti, OverlayPrimary                                                                              bool
	WindowMonitorDevice                                                                                       string
	StagingSession, StagingGenerationStop, StagingSHA                                                         string
	StagingReplacement                                                                                        bool
	OverlayParent                                                                                             uint32
	OverlayStarted                                                                                            uint64
	OverlayReady, OverlayStop                                                                                 string
	OverlayBrutal, BrutalActive, BrutalStartKey                                                               bool
	DesktopShown                                                                                              bool
	TopBarManuallyHidden, TopBarFullscreenHidden                                                              bool
	OverlayArm, OverlayBeat, OverlayRunReady                                                                  string
	OverlayTopBarHidden                                                                                       string
	OverlayTouchpadReady                                                                                      string
	QuickTiles                                                                                                []string
	Places                                                                                                    []Place
	Drives                                                                                                    []Drive
	DrivesLoading                                                                                             bool
	DrivesLoaded                                                                                              bool
	DrivesError                                                                                               string
	GroupName                                                                                                 string
	GroupSelection                                                                                            string
	GroupPreview                                                                                              bool
	GroupPreviewUnavailable                                                                                   map[string]bool
	GroupPreviewFixtures                                                                                      map[string]image.Image
	JumpApp                                                                                                   string
	JumpList                                                                                                  JumpSnapshot
	JumpLoading                                                                                               bool
	JumpScroll                                                                                                int
	Emoji                                                                                                     EmojiState
	WindowAttention                                                                                           map[string]bool
	WindowGroups                                                                                              map[string][]WindowRef
	Drag                                                                                                      DragIndicator
	Surface                                                                                                   Surface
	Disk                                                                                                      DiskReport
	DiskQuery, DiskOrigin, DiskSelected                                                                       string
	DiskAllocated, DiskPathMode, DiskByName, DiskReverse                                                      bool
	DiskLoading, DiskCancelRequested                                                                          bool
	DiskScroll, StudioScroll                                                                                  int
	StudioPage, WallpaperPath, WallpaperLoadedPath, WallpaperStatus, WallpaperPendingName                     string
	WallpaperImage                                                                                            image.Image
	WallpaperLoading                                                                                          bool
	searchQueryCache                                                                                          string
	searchIndexTime                                                                                           time.Time
	searchCache                                                                                               []App
	Index                                                                                                     FileIndex
	IndexLoading                                                                                              bool
	IndexCancelRequested                                                                                      bool
	IndexRevision                                                                                             uint64
	IndexProgress                                                                                             IndexProgress
	IndexStatus                                                                                               string
	ContentStatus                                                                                             ContentProgress
	ContentStatusKey                                                                                          IndexQueryKey
	IndexGlobal, IndexRefreshing                                                                              bool
	searchRevisionCache                                                                                       uint64
	Inventory                                                                                                 InventoryState
	EventLog                                                                                                  EventState
	Registry                                                                                                  RegistryState
	Tasks                                                                                                     ProcessSnapshot
	TaskQuery, TaskSort, TaskTab, TaskMetric                                                                  string
	TaskBootView                                                                                              bool
	TaskBootSampleScroll, TaskBootImpactScroll                                                                int
	TaskBoot                                                                                                  BootHistory
	TaskHistory                                                                                               []TaskSample
	TaskProcessHistory                                                                                        []TaskSample
	TaskPaused, TaskCompare, TaskAppsCollapsed, TaskBackgroundCollapsed                                       bool
	TaskTree                                                                                                  bool
	TaskTreeCollapsed                                                                                         map[string]bool
	TaskSelected                                                                                              uint32
	TaskSelectedCreated                                                                                       uint64
	TaskScroll, TaskDetailScroll                                                                              int
	Animation                                                                                                 float64
	Motion                                                                                                    MotionVisual
	SliderPreview                                                                                             SliderPreview
	AnimAction                                                                                                string
	Foreground                                                                                                string
	PanelScroll                                                                                               int
	PanelScrollIndicator                                                                                      bool
	ToastFraction                                                                                             float64
	ToastTimed                                                                                                bool
	SearchCursor, SearchCursorQuery                                                                           string
	searchRowsQuery                                                                                           string
	searchRowsApps, searchRowsFiles                                                                           []App
	searchRowsCache                                                                                           []SearchRow
	Recent                                                                                                    []string
	RecentMeta                                                                                                map[string]RecentFile
	RecentManaged, RecentAllowed, RecentLoading                                                               bool
	NativeMode                                                                                                bool
	Menu                                                                                                      ContextMenu
	DockPinned                                                                                                []string
	DockDropTarget                                                                                            string
	DockAlwaysVisible                                                                                         bool
	DockHideProgress                                                                                          float64
	FilesDropTarget                                                                                           string
	FilesRightDrag                                                                                            bool
	Edit                                                                                                      Edit
	NativeIcons                                                                                               map[string]image.Image
	Running                                                                                                   map[string]bool
	Dark, ReducedMotion                                                                                       bool
	Accent, Tone, AccentMode, WallpaperAccent                                                                 string
	Panel, Window, Focus, Query, Status                                                                       string
	Apps                                                                                                      []App
	AppsLoading                                                                                               bool
	Pinned, DockApps                                                                                          []string
	Explorer                                                                                                  Explorer
	Hover, Selected                                                                                           string
	Devices                                                                                                   DeviceState
	Now                                                                                                       time.Time
	Month                                                                                                     time.Time
	FocusUntil                                                                                                time.Time
	Inbox                                                                                                     Inbox
	InboxCalendar                                                                                             bool
	WindowsInbox                                                                                              WindowsInbox
	FileJob                                                                                                   FileJobView
	FileChecksumActive                                                                                        bool
	FolderFind                                                                                                FolderFindView
}

func New(root string) *State {
	now := time.Now()
	s := &State{CalcHideHistory: true, QuickTiles: append([]string(nil), DefaultQuickTiles...), Animation: 1, Accent: "#185243", Tone: "Tray", Apps: append([]App(nil), DefaultApps...), DockApps: []string{"Files", "Jelajah", "Nada", "Baca", "Tonton", "Studio"}, Explorer: NewExplorer(root), Now: now, Month: time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())}
	s.Pinned = []string{"Files", "Jelajah", "Nada", "Baca", "Tonton", "Settings", "Terminal", "Photos", "Calendar", "Calculator", "Notes", "Studio"}
	s.DockPinned = append([]string(nil), s.DockApps...)
	return s
}
func (s *State) App(name string) App {
	for _, a := range s.Apps {
		if a.Name == name {
			return a
		}
	}
	for _, a := range s.Apps {
		if strings.EqualFold(a.Name, name) {
			return a
		}
	}
	return App{Name: name, Icon: "file", Color: "#a7dcc0"}
}
func (s *State) Act(a string) {
	if a != "focus:address" && a != "submit" {
		s.DismissFilesAddressEdit()
	}
	if s.TaskTreeAction(a) {
		return
	}
	kind, arg, _ := strings.Cut(a, ":")
	if s.Explorer.FindLocked && (kind == "fileop" || kind == "newfolder" || kind == "select" || kind == "detail") {
		return
	}
	switch kind {
	case "topbar":
		if arg == "calendar" {
			if s.Panel == "Inbox" && s.InboxCalendar {
				s.Panel = ""
				s.Focus = ""
			} else {
				s.Panel = "Inbox"
				s.InboxCalendar = true
				s.PanelScroll = 0
				s.Focus = ""
			}
		} else if arg == "active" && s.Foreground != "" {
			group := s.WindowGroups[s.Foreground]
			if len(group) > 0 {
				if s.Panel == "Windows" && s.GroupName == s.Foreground {
					s.Panel = ""
				} else {
					s.Panel = "Windows"
					s.GroupName = s.Foreground
					s.GroupSelection = group[0].ActionID()
					s.GroupPreview = true
					s.GroupPreviewUnavailable = nil
					s.PanelScroll = 0
				}
				s.Focus = ""
			}
		}
	case "panel":
		s.ResetSearchCursor()
		s.PanelScrollIndicator = false
		if s.Panel == arg && arg == "Inbox" && s.InboxCalendar && s.UsesTopBar() {
			s.InboxCalendar = false
			s.PanelScroll = 0
			s.Focus = ""
		} else if s.Panel == arg {
			s.Panel = ""
			s.Focus = ""
		} else {
			s.Panel = arg
			if arg == "Inbox" {
				s.InboxCalendar = false
			}
			s.PanelScroll = 0
			s.Query = ""
			if arg == "Run" {
				s.SetFocus("run")
			} else if s.IsSearchPanel() {
				s.SetFocus("search")
			} else {
				s.Focus = ""
			}
		}
	case "app":
		s.Panel = ""
		s.Focus = ""
		switch arg {
		case "Photos":
			s.Window = "Photo"
		case "Calculator":
			s.Window = "Calc"
			s.SetFocus("calc")
		case "Files":
			s.Window = "Files"
		case "Disk usage":
			s.Window = "Disk"
		case "Device Manager":
			s.Window = "Devices"
		case "Registry Editor":
			s.Window = "Registry"
			s.Registry.Init()
		case "Event Viewer":
			s.Window = "Events"
			s.EventLog.Channel = "System"
		case "Task Manager":
			s.Window = "Tasks"
			s.TaskSort = "Memory"
		case "Studio":
			s.Window = "Studio"
		case "Windows Settings", "Settings":
			s.Status = "Open Windows Settings on native Windows"
		case "Calendar":
			s.Panel = "Inbox"
			s.InboxCalendar = true
			s.PanelScroll = 0
		default:
			s.Status = arg + " is not connected in preview"
		}
	case "qa":
		if path, ok := strings.CutPrefix(arg, "jump:"); ok && Inside(s.Explorer.Root, path) {
			s.Act("jump:" + path)
		}
	case "sandbox":
		if arg == "network" && !s.Explorer.ReadOnly {
			s.Status = "Open Files Read-only to browse your actual network"
		}
	case "window":
		s.Window = arg
		s.Panel = ""
		s.Focus = ""
	case "preview-max":
		s.PreviewMax = !s.PreviewMax
	case "preview-min":
		s.Window = ""
		s.Panel = ""
		s.Focus = ""
	case "close":
		s.Window = ""
		s.Panel = ""
		s.Focus = ""
	case "gallery":
		s.Explorer.ShowGallery(arg)
		s.Window = "Files"
		s.Panel = ""
		s.Focus = ""
	case "jump":
		s.Window = "Files"
		s.Panel = ""
		s.Explorer.Jump(arg)
		s.Focus = ""
	case "go":
		s.Window = "Files"
		s.Panel = ""
		s.Explorer.Go(arg)
		s.Focus = ""
	case "task-sort":
		s.TaskSort = arg
		s.TaskScroll = 0
	case "namespace":
		if s.Explorer.ShowNamespace(arg) {
			s.Window = "Files"
			s.Panel = ""
			s.Focus = ""
		}
	case "namespace-select":
		if _, ok := s.Explorer.NamespaceEntry(arg); ok {
			s.Explorer.Select(arg)
		}
	case "thispc":
		s.Window = "Files"
		s.Explorer.ShowDrives()
		s.Panel = ""
		s.Focus = ""
	case "refresh":
		s.Explorer.InvalidateListings()
		s.InvalidateIndex()
	case "back":
		s.Explorer.Back()
		s.Focus = ""
	case "forward":
		s.Explorer.Forward()
		s.Focus = ""
	case "up":
		s.Explorer.Up()
		s.Focus = ""
	case "newtab":
		s.Explorer.NewTab()
		s.Focus = ""
	case "reopentab":
		if s.Explorer.ReopenClosedTab() {
			s.Focus = ""
			s.Panel = ""
		}
	case "tab":
		i, _ := strconv.Atoi(arg)
		s.Explorer.SelectTab(i)
		s.Panel = ""
		s.Focus = ""
	case "untab":
		i, _ := strconv.Atoi(arg)
		s.Explorer.CloseTab(i)
		s.Focus = ""
	case "view":
		s.Explorer.Tab().View = View(arg)
		s.Panel = ""
	case "tabs":
		if arg == "expand" || arg == "collapse" {
			if arg == "expand" {
				s.FilesTabRailMode = "expanded"
			} else {
				s.FilesTabRailMode = "compact"
			}
			s.Panel = ""
			s.Focus = ""
		}
	case "sidebar":
		if arg == "toggle" {
			s.FilesSidebarHidden = !s.FilesSidebarHidden
			s.Panel = ""
			s.Focus = ""
		}
	case "studio":
		if arg == "top" {
			s.StudioPage = ""
			s.StudioScroll = 0
		} else if arg == "wallpaper" {
			s.StudioPage = "Wallpaper"
			s.StudioScroll = 0
		} else if arg == "looks" {
			s.StudioPage = "Looks"
			s.StudioScroll = 0
		}
	case "sort":
		if arg == "" {
			if s.Panel == "Sort" {
				s.Panel = ""
			} else {
				s.Panel = "Sort"
			}
		} else {
			s.Explorer.SortBy(arg)
			s.Panel = ""
		}
	case "select":
		s.FilesDetailScroll = 0
		if s.Focus == "rename" && arg != s.RenameTarget {
			s.SetFocus("")
		}
		s.Explorer.Select(arg)
	case "recent":
		if path, ok := strings.CutPrefix(arg, "details:"); ok {
			s.ReviewRecentDetails(path)
		}
	case "detail":
		s.FilesDetailScroll = 0
		s.Panel = ""
		s.Focus = ""
		if arg == "close" {
			s.Explorer.CloseDetails()
		} else {
			s.Explorer.ToggleDetails()
		}
	case "quick-toggle":
		s.ToggleQuickTile(arg)
	case "quick-move":
		s.MoveQuickTile(arg)
	case "theme":
		s.Dark = !s.Dark
	case "motion":
		s.ReducedMotion = !s.ReducedMotion
	case "dock-autohide":
		s.DockAlwaysVisible = !s.DockAlwaysVisible
	case "accent":
		s.SetAccent(arg)
	case "tone":
		s.Tone = arg
	case "focus":
		if arg == "task" && s.Window == "Tasks" {
			s.TaskSelected = 0
			s.TaskSelectedCreated = 0
			s.TaskDetailScroll = 0
		}
		if arg == "address" {
			s.FocusAddress()
		} else {
			s.SetFocus(arg)
		}
	case "calc":
		s.CalcKey(arg)
	case "submit":
		s.Enter()
	case "fileop":
		var err error
		switch arg {
		case "copy":
			err = s.Explorer.Copy(false)
		case "cut":
			err = s.Explorer.Copy(true)
		case "paste":
			err = s.Explorer.Paste()
		case "delete":
			err = s.Explorer.Recycle()
		case "restore":
			err = s.Explorer.Restore()
		case "undo":
			err = s.Explorer.UndoMove()
		case "rename":
			if len(s.Explorer.SelectedPaths()) > 1 {
				s.Status = "Rename one item at a time"
				return
			}
			if s.Explorer.Tab().Current.Selected == "" {
				s.Status = "Select an item"
				return
			}
			s.BeginInlineRename(s.Explorer.Tab().Current.Selected)
			return
		}
		if err != nil {
			s.Status = err.Error()
		} else {
			s.Status = ""
			s.Explorer.InvalidateListings()
			if !s.Explorer.ReadOnly {
				s.InvalidateIndex()
			}
		}
	case "pending":
		s.Status = arg + " not implemented in preview"
	case "newfolder":
		if !s.Explorer.CanEdit() || s.Explorer.ReadOnly || s.Explorer.Tab().Current.Path == "" || s.Explorer.Tab().Special != "" {
			s.Status = "Open an editable folder first"
			return
		}
		parent := s.Explorer.Tab().Current.Path
		if !Inside(s.Explorer.Root, parent) {
			s.Status = "Open an editable folder first"
			return
		}
		name, err := NextFolderName(parent)
		if err == nil {
			err = s.Explorer.NewFolder(name)
		}
		if err != nil {
			s.Status = err.Error()
			return
		}
		s.Explorer.InvalidateListings()
		s.InvalidateIndex()
		s.BeginInlineRename(filepath.Join(parent, name))
	case "clear":
		if arg == "file" {
			s.Explorer.Tab().Query = ""
			s.Explorer.Tab().Current.Scroll = 0
			s.Explorer.Select("")
			s.FilesDetailScroll = 0
			s.SetFocus("file")
		} else {
			s.Query = ""
			s.ResetSearchCursor()
			s.SetFocus("search")
		}
	case "month":
		n, _ := strconv.Atoi(arg)
		s.Month = s.Month.AddDate(0, n, 0)
	case "inbox-calendar":
		s.InboxCalendar = !s.InboxCalendar
		s.PanelScroll = 0
	case "notice":
		if arg == "clear" {
			s.Inbox.Clear()
			s.PanelScroll = 0
		} else if id, err := strconv.ParseUint(arg, 10, 64); err == nil {
			s.Inbox.Remove(id)
		}
	case "timer":
		if s.FocusUntil.After(s.Now) {
			s.FocusUntil = time.Time{}
		} else {
			s.FocusUntil = s.Now.Add(25 * time.Minute)
		}
	case "show-details":
		s.Explorer.OpenDetails()
	case "dockpin":
		found := false
		for i, n := range s.DockPinned {
			if n == arg {
				s.DockPinned = append(s.DockPinned[:i], s.DockPinned[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			s.DockPinned = append(s.DockPinned, arg)
		}
		s.DockApps = append([]string(nil), s.DockPinned...)
	case "pin":
		found := false
		for i, n := range s.Pinned {
			if n == arg {
				s.Pinned = append(s.Pinned[:i], s.Pinned[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			s.Pinned = append(s.Pinned, arg)
		}
	case "toast":
		if arg == "dismiss" {
			s.Status = ""
		}
	case "dismiss":
		if s.Panel == "Batch rename" {
			s.CloseBatchRename()
		}
		s.Panel = ""
		s.Focus = ""
		s.Status = ""
	}
}
func (s *State) Enter() {
	if s.Focus == "notes-find" {
		return
	}
	if s.Focus == "calc-programmer" {
		s.ProgrammerKey("prog:key:eq")
		return
	}
	if s.Focus == "calc-unit" {
		return
	}
	if s.Focus == "calc" {
		s.EvaluateCalc()
		return
	}
	if s.Focus == "address" {
		if err := s.Explorer.NavigateAddress(s.Query); err != nil {
			s.Status = err.Error()
		} else {
			s.Focus = ""
			s.Query = ""
			s.Status = ""
		}
		return
	}
	if s.Focus == "rename" {
		if !s.InlineRenameValid() {
			s.SetFocus("")
			return
		}
		if err := s.Explorer.Rename(s.Query); err != nil {
			s.Status = err.Error()
		} else {
			s.Status = "Renamed"
			s.Explorer.InvalidateListings()
			if !s.Explorer.ReadOnly {
				s.InvalidateIndex()
			}
			s.Focus = ""
			s.Query = ""
		}
	} else if s.Focus == "folder" {
		if err := s.Explorer.NewFolder(s.Query); err != nil {
			s.Status = err.Error()
		} else {
			s.Status = "Folder created"
			s.Explorer.InvalidateListings()
			if !s.Explorer.ReadOnly {
				s.InvalidateIndex()
			}
			s.Focus = ""
			s.Query = ""
		}
	}
}
func (s *State) Search() []App {
	if IsContentSearch(s.Query) {
		return nil
	}
	return rankedAppSearch(s.Apps, s.Query)
}
func SampleRoot() (string, error) {
	root, err := os.MkdirTemp("", "WinGo-Preview-")
	if err != nil {
		return "", err
	}
	for _, p := range []string{"Desktop", "Downloads", "Documents/Archive", "Documents/Design", "Documents/Research", "Documents/WinGo/Design", "Pictures", "Music", "Videos", "Recycle Bin"} {
		if err = os.MkdirAll(filepath.Join(root, filepath.FromSlash(p)), 0700); err != nil {
			return "", err
		}
	}
	for _, p := range []string{"Documents/README.md", "Documents/Sprint notes.txt", "Documents/WinGo/README.md", "Documents/WinGo/Design/Palette.txt", "Downloads/Notes.txt"} {
		if err = os.WriteFile(filepath.Join(root, filepath.FromSlash(p)), []byte("WinGo preview sample, safe to edit.\n"), 0600); err != nil {
			return "", err
		}
	}
	return root, nil
}

func (s *State) OpenRecent(p string) {
	s.RecordRecent(p, time.Now(), 0, false)
}
func (s *State) SearchFiles() []App {
	q := strings.TrimSpace(s.Query)
	if q == "" {
		return nil
	}
	if s.NativeMode && s.Explorer.Async {
		k, ok := s.CurrentIndexQuery()
		if !ok || !s.HasIndexQuery(k) {
			return nil
		}
		return s.searchCache
	}
	// Offline renderer and portable sandbox only. Actual Windows search
	// never builds/scans synchronously in the render path.
	if s.Index.Finished.IsZero() {
		if s.Explorer.ReadOnly || s.IndexLoading {
			return nil
		}
		s.Index = BuildIndex(context.Background(), s.Explorer.Root, 3000)
	}
	k, ok := s.CurrentIndexQuery()
	if !ok {
		return nil
	}
	if !s.HasIndexQuery(k) {
		if IsContentSearch(q) {
			// Render fixtures can supply results directly; never read arbitrary files while painting.
			s.ApplyIndexQuery(k, nil)
		} else {
			s.ApplyIndexQuery(k, s.Index.Query(q, 64))
		}
	}
	return s.searchCache
}
