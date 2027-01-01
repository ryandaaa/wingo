//go:build windows

package native

import (
	"context"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/ui"
	"golang.org/x/sys/windows"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var user32 = windows.NewLazySystemDLL("user32.dll")
var gdi32 = windows.NewLazySystemDLL("gdi32.dll")
var kernel32 = windows.NewLazySystemDLL("kernel32.dll")
var (
	pRegister       = user32.NewProc("RegisterClassExW")
	pCreate         = user32.NewProc("CreateWindowExW")
	pDef            = user32.NewProc("DefWindowProcW")
	pShow           = user32.NewProc("ShowWindow")
	pUpdate         = user32.NewProc("UpdateWindow")
	pGetMessage     = user32.NewProc("GetMessageW")
	pTranslate      = user32.NewProc("TranslateMessage")
	pDispatch       = user32.NewProc("DispatchMessageW")
	pQuit           = user32.NewProc("PostQuitMessage")
	pBegin          = user32.NewProc("BeginPaint")
	pEnd            = user32.NewProc("EndPaint")
	pClient         = user32.NewProc("GetClientRect")
	pInvalidate     = user32.NewProc("InvalidateRect")
	pLoadCursor     = user32.NewProc("LoadCursorW")
	pLoadIcon       = user32.NewProc("LoadIconW")
	pDPI            = user32.NewProc("GetDpiForWindow")
	pDPIAwareness   = user32.NewProc("SetProcessDpiAwarenessContext")
	pSetWindowPos   = user32.NewProc("SetWindowPos")
	pStretch        = gdi32.NewProc("StretchDIBits")
	pSetTimer       = user32.NewProc("SetTimer")
	pKillTimer      = user32.NewProc("KillTimer")
	pGetKey         = user32.NewProc("GetKeyState")
	pScreenToClient = user32.NewProc("ScreenToClient")
	pSysMetric      = user32.NewProc("GetSystemMetrics")
	pGetPower       = kernel32.NewProc("GetSystemPowerStatus")
	pModule         = kernel32.NewProc("GetModuleHandleW")
)

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }
type msg struct {
	HWND           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}
type paint struct {
	HDC                uintptr
	Erase              int32
	Paint              rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type wndClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Class                        *uint16
	IconSmall                          uintptr
}
type bitmapHeader struct {
	Size                        uint32
	Width, Height               int32
	Planes, Bits                uint16
	Compression, ImageSize      uint32
	XPels, YPels                int32
	ColorsUsed, ColorsImportant uint32
}
type powerStatus struct {
	AC, BatteryFlag, Percent, SystemStatus byte
	BatteryLife, FullLife                  uint32
}

type host struct {
	filesFull                                            *filesFullSnapshot
	filesFullRecoveryPending                             bool
	filesFullBusy                                        bool
	sidebarDrag                                          sidebarDrag
	powerBefore                                          model.PowerMode
	liveJob                                              *liveFileProgress
	liveUndo                                             *liveUndoRecord
	liveFileBusy                                         bool
	liveFileResult                                       chan liveFileResult
	liveCut                                              []string
	liveCutSeq                                           uintptr
	mediaResults                                         chan model.MediaSession
	mediaLastRead                                        time.Time
	mediaBusy                                            bool
	mediaQueued                                          *mediaPending
	radioResults                                         chan model.RadioDetails
	radioLastRead                                        time.Time
	vpnResult                                            chan vpnResult
	powerResult                                          chan model.PowerDetails
	motionTick                                           bool
	motion                                               model.MotionController
	motionTimer, mouseTracked                            bool
	dockHideMotion                                       model.DockHideMotion
	dockHideInterval                                     uintptr
	dockHideLastTick                                     time.Time
	pressed                                              string
	leftButtonDown                                       bool
	middlePressed                                        string
	focusBeforeDock                                      uintptr
	clipListening                                        bool
	clipSeq                                              uintptr
	clipGeneration                                       uint64
	clipBusy, clipPending                                bool
	clipResults                                          chan clipLoad
	clipTargetHWND, clipFocusHWND                        uintptr
	clipTargetIdentity                                   model.WindowIdentity
	clipTargetTitle                                      string
	captureMonitors                                      []monitorChoice
	captureChoice                                        string
	captureDragging                                      bool
	captureAnchor                                        image.Point
	captureOriginal                                      image.Rectangle
	captureHandle                                        string
	captureFullStyle                                     uintptr
	recordCtl                                            *recordControl
	recordDestination                                    string
	recordNormalStyle                                    uintptr
	recordNormalRect                                     rect
	recordHUD                                            bool
	recordMutex, recordStopEvent                         windows.Handle
	captureFullRect                                      rect
	captureArea                                          rect
	captureConfirm                                       bool
	captureDirectStart                                   bool
	captureChildPID                                      uint32
	captureChildIdentity                                 windowProcessIdentity
	captureToastDeadline                                 time.Time
	captureToastDuration                                 time.Duration
	captureToastLast                                     time.Time
	captureToastBusy                                     bool
	note                                                 noteEditor
	notes                                                noteWorkspaceHost
	snapTarget, snapUndo                                 snapWindow
	tile                                                 tileRuntime
	tileDrag                                             tileDragState
	packCancel                                           context.CancelFunc
	packResults                                          chan packResult
	archiveGeneration                                    uint64
	archiveResults                                       chan archiveLoad
	archiveCancel                                        context.CancelFunc
	archiveExport                                        archiveExportHost
	wallpaperGeneration                                  uint64
	wallpaperBusy                                        bool
	wallpaperPending                                     *wallpaperRequest
	wallpaperResults                                     chan wallpaperResult
	photoGeneration                                      uint64
	photoPending                                         string
	photoBusy                                            bool
	photoResult                                          chan photoLoad
	photoFolderResult                                    chan photoFolderLoad
	photoFolderCancel                                    context.CancelFunc
	photoCopyBusy                                        bool
	photoCopyResult                                      chan photoClipboardResult
	photoPan                                             photoPan
	photoThumbBusy                                       bool
	photoThumbResult                                     chan photoThumbnail
	photoFullStyle                                       uintptr
	photoFullRect                                        rect
	dockMonitor                                          monitorChoice
	overlayShellPID                                      uint32
	overlayShellStarted                                  uint64
	brutalBeat, brutalRunReady                           windows.Handle
	touchpadRuntime                                      *dockTouchpadRuntime
	brutalWinR, brutalArmSeen, brutalNeedsRunHook        bool
	brutalDesktopReady                                   bool
	showDesktopSaved                                     []model.ShowDesktopRecord
	showDesktopAt                                        time.Time
	attentionMessage                                     uint32
	batteryNotice                                        model.BatteryNotice
	brutalHook                                           *brutalRunHook
	desktopFileResults                                   chan desktopFilesResult
	switcherOrigin                                       string
	switcherHistory                                      model.SwitcherHistory
	runCycle                                             model.RunPathCycle
	runCompletionPending                                 *runCompletionRequest
	runCompletionResults                                 chan runCompletionResult
	runCompletionBusy, runCompletionLimited              bool
	ejectGeneration                                      uint64
	ejectScanBusy, ejectRequestBusy                      bool
	ejectScanResults                                     chan ejectScanResult
	ejectResults                                         chan string
	ejectCandidates                                      map[string]model.EjectCandidate
	startFocusAcquiring                                  bool
	panelScrollDrag                                      panelScrollDrag
	pixelScroll                                          pixelScrollJob
	noteBodyScroll                                       noteBodyScrollJob
	panelScrollUntil                                     time.Time
	connectivityPanel                                    string
	connectivityLast                                     time.Time
	switchFocus                                          focusTransfer
	toastClock                                           model.ToastClock
	toastTimer                                           bool
	mediaIndicatorUntil                                  time.Time
	desktopRecycleResult                                 chan desktopRecycleResult
	desktopFilesBusy                                     bool
	desktopFilesAt                                       time.Time
	brightnessPending                                    *int
	slider                                               sliderDrag
	audioSwitchResults                                   chan audioSwitchResult
	audioDetailsBusy                                     bool
	audioDetailsResult                                   chan model.AudioDetails
	driveResults                                         chan drivesResult
	accessResult                                         chan model.AccessibilityState
	accessLast                                           time.Time
	notices                                              notificationHost
	namespaceResults                                     chan namespaceResult
	portableScanBusy                                     bool
	portableFileRoutes                                   map[string]portableRoute
	portableCopyBusy                                     bool
	portableRoutes                                       map[string]portableRoute
	restoreResults                                       chan restoreResult
	recycleEntries                                       map[string]recycleNativeItem
	recycleScanBusy, networkScanBusy, recycleRestoreBusy bool
	trayIcon                                             uintptr
	trayRegistered, userHidden                           bool
	desktopDismissMessage                                uint32
	trayRestartMessage                                   uint32
	shortcutResults                                      chan []model.ShortcutIdentity
	shortcuts                                            []model.ShortcutIdentity
	windowIDs                                            map[uintptr]identityCacheEntry
	windowRefs                                           []model.WindowRef
	globalWindowRefs                                     []model.WindowRef
	globalWindows                                        []windowApp
	globalDiscovery                                      bool
	windowDiscovery                                      windowDiscovery
	legacyTrayDock                                       legacyTrayDock
	fullscreenGate                                       model.FullscreenGate
	fullscreenForegroundHWND                             uintptr
	fullscreenSampleHWND                                 uintptr
	fullscreenSamplePID                                  uint32
	fullscreenSampleKey                                  string
	lastStagingBarState                                  string
	topBarMaximizeAttempts                               map[uintptr]topBarMaximizeAttempt
	minimizedArrangeBusy                                 atomic.Bool
	minimizedSweep                                       model.MinimizedSweep
	minimizedSweepTimer                                  bool
	windowRefreshTimer                                   bool
	iconLoader                                           appIconLoader
	installedAppsResults                                 chan []model.App
	packageLaunchResults                                 chan packageLaunchResult
	preferencesLoaded, prefsEdited                       bool
	drag                                                 dragState
	fileExportActive                                     bool
	prefStamp                                            preferenceStamp
	looksStamp                                           preferenceStamp
	looksKnown                                           bool
	desktopCheckpointStamp                               preferenceStamp
	desktopCheckpointKnown                               bool
	layer                                                layeredPresenter
	layerError                                           error
	liveThumbClass                                       bool
	liveThumbs                                           map[string]*liveThumb
	layerRendering, layerHidden                          bool
	diskResult                                           chan model.DiskReport
	diskCancel                                           context.CancelFunc
	gridWheelPath                                        string
	gridWheelColumns, gridWheelRemainder                 int
	folderFindRun                                        *folderFindJob
	folderFindCache                                      *folderFindCache
	folderFindResults                                    chan folderFindResult
	checksumResults                                      chan checksumReply
	checksumCancel                                       context.CancelFunc
	checksumDiscard                                      bool
	rightFileDrag                                        rightFileDrag
	menuConsumedKey                                      uintptr
	rightDropPlan                                        model.RightFileDrop
	indexResult                                          chan indexBuildResult
	indexRun                                             *indexJob
	indexWanted                                          model.IndexQueryKey
	indexQueryRun                                        *indexQueryJob
	indexQueryResults                                    chan indexQueryResult
	indexQueryDue, indexQueryTimer                       bool
	emojiTarget                                          emojiTarget
	workspaceBusy                                        bool
	workspaceClosePlan                                   model.WorkspaceRegistry
	jumpBusy                                             bool
	jumpResults                                          chan jumpResult
	workspaceResults                                     chan workspaceJobResult
	inventoryBusy                                        bool
	registryBusy                                         bool
	registryProgress                                     atomic.Pointer[readingProgress]
	registryResults                                      chan registryJobResult
	eventBusy                                            bool
	eventCancel                                          context.CancelFunc
	eventProgress                                        atomic.Pointer[readingProgress]
	eventResults                                         chan eventJobResult
	inventoryProgress                                    atomic.Int32
	inventoryResults                                     chan model.InventorySnapshot
	tasksBusy                                            bool
	taskPDH                                              taskCounterSampler
	shortcutRegs                                         map[int]hotkeyChoice
	tasksResult                                          chan model.ProcessSnapshot
	taskBootResult                                       chan model.BootHistory
	taskBootCancel                                       context.CancelFunc
	taskBootProgress                                     atomic.Int32
	animationStart                                       time.Time
	animationFor                                         time.Duration
	importBusy                                           bool
	importResult                                         chan importResult
	btBusy                                               bool
	btResult                                             chan btResult
	brightBusy                                           bool
	brightResult                                         chan brightnessResult
	eventHooks                                           []uintptr
	baseApps                                             []model.App
	wifiFullPending, wifiScanPending                     bool
	thumbJobs                                            chan model.ThumbRequest
	thumbResults                                         chan model.ThumbResult
	thumbBacklog                                         []model.ThumbRequest
	typeIconJobs                                         chan string
	typeIconResults                                      chan model.TypeIconResult
	typeIconBacklog                                      []string
	listingResults                                       chan model.ListingResult
	listingJobs                                          chan model.ListingRequest
	listingBacklog                                       []model.ListingRequest
	wifiChangeResults                                    chan wifiChangeResult
	wifiResult                                           chan wifiResult
	wifiBusy                                             bool
	recentResults                                        chan recentResult
	recentLast                                           time.Time
	recentBusy, recentWasVisible                         bool
	configPath                                           string
	windowMemoryPath                                     string
	windowMemory                                         model.WindowMemory
	windowMemoryRestoring                                bool
	audio                                                audioDevice
	smoke                                                *smokeRun
	backend                                              string
	d2d                                                  d2dPresenter
	windows                                              []windowApp
	engine                                               *ui.Engine
	state                                                *model.State
	frame                                                ui.Frame
	pixels                                               []byte
	dirty                                                bool
	high                                                 uint16
	hwnd                                                 uintptr
	dockDropObject                                       uintptr
}

var current *host

func Run(s *model.State) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	guard, err := openOverlayChildGuard(s)
	if err != nil {
		return err
	}
	var chosen monitorChoice
	if s.IndependentDock() || s.IndependentDesktop() {
		var err error
		if s.OverlayMonitorDevice != "" {
			chosen, err = monitorByDevice(s.OverlayMonitorDevice)
		} else {
			chosen, err = selectMonitor(s.DockMonitor)
		}
		if err != nil {
			return err
		}
		if os.Getenv("WINGO_SMOKE_DIR") == "" {
			var m windows.Handle
			var err error
			if s.IndependentDesktop() {
				m, err = overlayMutex("Desktop", chosen.Device)
			} else {
				m, err = dockMutex(chosen.Device)
			}
			if err != nil {
				return err
			}
			defer windows.CloseHandle(m)
		}
	}
	e, err := ui.New()
	if err != nil {
		return err
	}
	defer e.Close()
	h := &host{engine: e, state: s, dirty: true, dockMonitor: chosen}
	if s.StagingSession != "" && s.IndependentDock() {
		st, e := readStagingSession(s.StagingSession)
		if e != nil {
			return e
		}
		if st.TrayCompat {
			h.legacyTrayDock.session = &st
			h.state.LegacyTrayEnabled = true
		}
	}
	if s.StagingReplacement {
		st, e := readStagingSession(s.StagingSession)
		if e != nil {
			return e
		}
		h.overlayShellPID, h.overlayShellStarted = st.ShellPID, st.ShellStarted
	}
	if s.Window == "Clipboard" && s.IndependentWindow() {
		h.rememberClipTarget()
	}
	current = h
	defer h.d2d.close()
	defer h.taskPDH.close()
	defer h.layer.close()
	shell := !s.IndependentWindow() && !s.IndependentDesktop()
	if shell || s.Window == "Studio" {
		h.audio.init()
		defer h.audio.close()
	}
	defer func() { current = nil }()
	if pDPIAwareness.Find() == nil {
		pDPIAwareness.Call(^uintptr(3))
	}
	class, _ := windows.UTF16PtrFromString("WinGoStandalonePreview")
	name := "WinGo Bloom — standalone preview"
	if s.IndependentWindow() {
		name = model.InternalAppTitle(s.WindowApp())
	} else if s.IndependentDock() {
		name = "WinGo Bloom dock"
	} else if s.IndependentDesktop() {
		name = "WinGo Bloom desktop"
	}
	title, _ := windows.UTF16PtrFromString(name)
	instance, _, _ := pModule.Call(0)
	cursor, _, _ := pLoadCursor.Call(0, 32512)
	icon, _, _ := pLoadIcon.Call(instance, 2)
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), Style: 11, Proc: syscall.NewCallback(wndProc), Instance: instance, Cursor: cursor, Icon: icon, IconSmall: icon, Class: class}
	if atom, _, err := pRegister.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 {
		return fmt.Errorf("RegisterClassExW: %w", err)
	}
	sw, _, _ := pSysMetric.Call(0)
	sh, _, _ := pSysMetric.Call(1)
	width, height := min(1382, int(sw)-40), min(810, int(sh)-100)
	if width < 500 {
		width = 500
	}
	if height < 380 {
		height = 380
	}
	style, exstyle := uintptr(0x00CF0000), uintptr(0)
	x, y := uintptr(0x80000000), uintptr(0x80000000)
	if s.Window == "Notes" {
		style |= 0x02000000
	}
	if s.IndependentDock() {
		area := chosen.Info.Work
		style = 0x80000000
		exstyle = 0x00080000 | 0x00000080 | 0x00000008
		x, y = uintptr(int64(area.L)), uintptr(int64(area.T))
		width, height = int(area.R-area.L), int(area.B-area.T)
	} else if s.IndependentDesktop() {
		area := chosen.Info.Work
		style = 0x80000000
		exstyle = 0x00000080 | 0x08000000 // TOOLWINDOW | NOACTIVATE
		x, y = uintptr(int64(area.L)), uintptr(int64(area.T))
		width, height = int(area.R-area.L), int(area.B-area.T)
	} else if s.IndependentWindow() {
		width = min(width, 1200)
		height = min(height, 760)
		if s.Window == "Calc" {
			width = min(width, 954)
			height = min(height, 688)
		}
		if s.WindowMonitorDevice != "" && s.Window != "Clipboard" && s.Window != "Capture" {
			if target, e := monitorByDevice(s.WindowMonitorDevice); e == nil {
				area := target.Info.Work
				aw, ah := int(area.R-area.L), int(area.B-area.T)
				if aw > 80 && ah > 80 {
					width = min(width, aw-32)
					height = min(height, ah-32)
					x = uintptr(int64(area.L) + int64((aw-width)/2))
					y = uintptr(int64(area.T) + int64((ah-height)/2))
				}
			}
		}
		if s.Window == "Capture" {
			exstyle |= 0x80
		}
		if s.Window == "Clipboard" {
			style = 0x80000000
			exstyle = 0x80 | 0x08
			area, err := workArea(h.clipTargetHWND)
			if err == nil {
				dpi := uintptr(96)
				if h.clipTargetHWND != 0 && pDPI.Find() == nil {
					if d, _, _ := pDPI.Call(h.clipTargetHWND); d > 0 {
						dpi = d
					}
				}
				width = min(int(412*dpi/96), int(area.R-area.L)-10)
				height = min(int(570*dpi/96), int(area.B-area.T)-20)
				x = uintptr(int64(area.L) + int64(max(10, min(int(area.R-area.L)*53/100, int(area.R-area.L)-width-10))))
				y = uintptr(int64(area.T) + int64(max(10, (int(area.B-area.T)-height)/2)))
			} else {
				width, height = 412, 570
			}
		}

	}
	hwnd, _, err := pCreate.Call(exstyle, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), style, x, y, uintptr(width), uintptr(height), 0, 0, instance, 0)
	runtime.KeepAlive(wc)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW: %w", err)
	}
	h.hwnd = hwnd
	h.registerDesktopDismiss()
	if s.Window == "Clipboard" && s.IndependentWindow() {
		h.roundOwnPopup(27)
	}
	guard.arm(hwnd)
	h.syncMotion()
	if s.IndependentDock() && (!s.OverlayMulti || s.OverlayPrimary) && os.Getenv("WINGO_SMOKE_DIR") == "" {
		h.initTray(icon)
		if !h.trayRegistered && !s.StagingReplacement {
			pDestroyWindow.Call(hwnd)
			return fmt.Errorf("WinGo dock could not register its Windows tray recovery icon. Windows shell is unchanged; try normal preview instead.")
		}
		defer h.removeTray()
	}
	if (shell || s.Window == "Studio") && os.Getenv("WINGO_SMOKE_DIR") == "" {
		h.refreshDevice()
	}
	if d := os.Getenv("WINGO_SMOKE_DIR"); d != "" {
		if err := os.MkdirAll(d, 0700); err != nil {
			pDestroyWindow.Call(hwnd)
			return err
		}
		h.smoke = &smokeRun{dir: d, screens: smokeScenes(s)}
		if os.Getenv("WINGO_SMOKE_INTERACTION") == "1" {
			h.smoke.interaction = &interactionSmoke{}
			pSetTimer.Call(hwnd, 1, 40, 0)
		} else {
			h.state.ReducedMotion = true
			pSetTimer.Call(hwnd, 1, 150, 0)
		}
	} else {
		h.state.NativeMode = true
		if s.IndependentDock() || (s.IndependentWindow() && s.Window == "Files") {
			if !h.installDockDrop() {
				pDragAccept.Call(hwnd, 1)
			}
		} else if !s.IndependentDesktop() {
			pDragAccept.Call(hwnd, 1)
		}
		if shell || s.Window == "Files" {
			h.state.Explorer.Async = true
			h.startListingWorkers()
			h.startThumbnailWorker()
			h.startTypeIconWorker()
			h.initPlaces()
		}
		if s.IndependentDesktop() {
			h.initPlaces()
			s.Explorer.Async = true
			h.startTypeIconWorker()
			h.requestDesktopFiles(true)
		}
		if shell {
			h.initApps()
			h.requestInstalledApps()
		}
		if dir, err := os.UserConfigDir(); err == nil {
			h.configPath = filepath.Join(dir, "WinGo", "settings.json")
			if p, err := model.LoadPreferences(h.configPath); err == nil {
				h.preferencesLoaded = true
				h.state.ApplyPreferences(p)
				h.prefStamp, _ = preferenceFileStamp(h.configPath)
				h.wallpaperReload()
			}
			if s.DesktopLayer() {
				h.readDesktopCheckpoint(false)
			}
		}
		if shell {
			h.refreshWindows()
			if s.IndependentDock() {
				// Prewarm cached network and known-device identity without
				// discovery so the first Quick Settings render has names.
				h.requestWiFi(true)
				h.requestBluetooth()
			}
			h.hookEvents()
			defer h.unhookEvents()
			pSetTimer.Call(hwnd, 1, 10000, 0)
		}
		pSetTimer.Call(hwnd, 5, 750, 0)
		h.recentTick()
		if s.Window == "Files" && s.Explorer.ReadOnly {
			if s.Explorer.Tab().Special == "Drives" {
				h.requestDrives()
			}
			h.ensureNamespace()
		}
		if s.Window == "Archive" && s.Archive.Path != "" {
			h.archiveRequest(s.Archive.Path)
		}
		if s.Window == "Studio" {
			h.requestBrightness(nil)
		}
		if s.Window == "Photo" && s.Photo.Path != "" {
			h.requestPhoto(s.Photo.Path)
		}
		if s.Window == "Registry" {
			h.requestRegistry()
		}
		if s.Window == "Events" {
			h.requestEvents()
		}
		if s.Window == "Devices" {
			h.requestDeviceInventory()
		}
		if s.Window == "Tasks" {
			h.requestTasks()
			pSetTimer.Call(hwnd, 4, 2000, 0)
		}
	}
	if s.Window == "Notes" && h.smoke == nil {
		if s.NoteSpace.Active {
			defer h.closeNoteWorkspace()
			if err := h.startNoteWorkspace(); err != nil {
				pDestroyWindow.Call(hwnd)
				return err
			}
		} else {
			if e := h.createNoteEditor(); e != nil {
				pDestroyWindow.Call(hwnd)
				return e
			}
			defer h.closeNoteEditor()
		}
	}
	if s.Window == "Capture" {
		h.initCapture()
	}
	if s.IndependentDock() && h.smoke == nil {
		if e := h.brutalPreflight(); e != nil {
			pDestroyWindow.Call(hwnd)
			return e
		}
		defer h.brutalCleanup()
		defer h.restoreShowDesktop()
		h.initTiling()
		defer h.stopTiling()
		defer h.disableShortcuts()
		// Independent cursor polling cannot steal clicks from applications.
		h.startDockAutoHide()
	}
	h.dirty = true
	showWindowCommand := h.restoreOwnWindowGeometry()
	h.applyCaption()
	if s.IndependentDock() {
		h.renderDock()
		if h.layerError != nil {
			return h.layerError
		}
		if !h.layerHidden {
			pShow.Call(hwnd, 4)
		}
	} else if s.IndependentDesktop() {
		if err := h.alignOverlayDesktop(); err != nil {
			pDestroyWindow.Call(hwnd)
			return err
		}
		pUpdate.Call(hwnd)
	} else if !(s.Window == "Capture" && s.IndependentWindow() && s.NativeMode && h.smoke == nil) {
		pShow.Call(hwnd, showWindowCommand)
		pUpdate.Call(hwnd)
		h.observeOwnWindowGeometry(false)
	}
	if s.Window == "Capture" && s.IndependentWindow() && s.NativeMode && h.smoke == nil {
		h.captureDirectStart = true
		h.captureOnCurrentMonitor()
		h.captureAction("capture:take")
	}
	if err := guard.markReady(); err != nil {
		pDestroyWindow.Call(hwnd)
		return err
	}
	var m msg
	for {
		r, _, err := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) == -1 {
			return fmt.Errorf("GetMessageW: %w", err)
		}
		if r == 0 {
			break
		}
		if h.filesContextKey(m) || h.filesFullscreenKey(m) || h.libraryKey(m) || h.noteKey(m) {
			continue
		}
		pTranslate.Call(uintptr(unsafe.Pointer(&m)))
		pDispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
	if h.layerError != nil {
		return h.layerError
	}
	if h.smoke != nil {
		return h.smoke.err
	}
	return nil
}
func (h *host) refreshDevice() {
	h.refreshBatteryStatus()
	priorAudio := h.state.Devices.AudioAvailable
	h.state.Devices.Volume, h.state.Devices.Muted, h.state.Devices.AudioAvailable = h.audio.read()
	if priorAudio != h.state.Devices.AudioAvailable {
		h.refreshBrutalShortcutMask()
	}
	if h.slider.Active {
		h.setSliderPreview(h.slider.Value)
	}
	if h.smoke == nil {
		if h.hwnd != 0 && h.state.NativeMode && !h.state.IndependentWindow() {
			h.requestWiFi(false)
		}
	}
}
func (h *host) redraw(hwnd uintptr) {
	h.watchLegacyTray()
	h.syncStatusToast()
	h.syncQuickConnectivity(false)
	h.recentTick()
	h.ensureNamespace()
	h.ensureNotifications()
	h.ensureIndexWork()
	h.ensureFolderFind()
	h.ensureNoteFind()
	h.syncMotion()
	if h.state.IndependentDock() && h.hwnd != 0 {
		h.renderDock()
		return
	}
	h.dirty = true
	pInvalidate.Call(hwnd, 0, 0)
}
func (h *host) paint(hwnd uintptr) {
	var ps paint
	hdc, _, _ := pBegin.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	defer pEnd.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	var r rect
	pClient.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	w, ht := int(r.R-r.L), int(r.B-r.T)
	if w <= 0 || ht <= 0 {
		return
	}
	dpi := uintptr(96)
	if pDPI.Find() == nil {
		if d, _, _ := pDPI.Call(hwnd); d != 0 {
			dpi = d
		}
	}
	if h.state.NoteSpace.Active && h.smoke == nil {
		p := ui.NotesPalette(h.state.Dark)
		l := ui.NoteWorkspaceFindLayout(float64(w)/(float64(dpi)/96), float64(ht)/(float64(dpi)/96), h.state.NoteSpace.FindOpen)
		if h.state.Panel == "Notes sidebar" && l.Sidebar.W > 0 {
			// A compact list becomes the regular sidebar after resizing.
			// Restore the actual native editor, not its fixture fallback.
			h.state.Panel = ""
			h.dirty = true
		}
		if h.state.Panel == "Notes format" || h.state.Panel == "Notes sidebar" || h.state.NoteSpace.ImageExpanded {
			h.layoutLibraryEditors(model.Rect{}, model.Rect{}, p.Ink, p.Paper)
		} else {
			if len(h.state.NoteSpace.ImagePreviews) > 0 {
				l.Body, _ = ui.NoteImageStrip(l.Body)
			}
			h.layoutLibraryEditors(l.Title, l.Body, p.Ink, p.Paper)
		}
	}
	changed := h.dirty || h.frame.Image == nil || h.frame.Image.Bounds().Dx() != w || h.frame.Image.Bounds().Dy() != ht
	if changed {
		h.frame = h.engine.RenderReusable(h.state, w, ht, float64(dpi)/96, h.frame.Image)
		h.pixels = bgra(h.frame.Image, h.pixels)
		h.dirty = false
		h.dispatchListings()
		h.dispatchThumbnails()
		h.dispatchTypeIcons()
	}
	if h.d2d.present(hdc, w, ht, h.pixels, changed) {
		h.backend = "Direct2D"
		return
	}
	h.backend = "GDI"
	bi := bitmapHeader{Size: 40, Width: int32(w), Height: -int32(ht), Planes: 1, Bits: 32}
	pStretch.Call(hdc, 0, 0, uintptr(w), uintptr(ht), 0, 0, uintptr(w), uintptr(ht), uintptr(unsafe.Pointer(&h.pixels[0])), uintptr(unsafe.Pointer(&bi)), 0, 0x00CC0020)
	runtime.KeepAlive(h.pixels)
}

// Read-only worker progress is tied to the requested channel/key.
type readingProgress struct {
	Key   string
	Count int
}
