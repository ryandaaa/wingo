package main

import (
	"flag"
	"fmt"
	"github.com/ryandaaa/wingo/internal/model"
	"github.com/ryandaaa/wingo/internal/native"
	"os"
	"path/filepath"
)

func main() {
	if dir, interaction := os.Getenv("WINGO_SMOKE_DIR"), os.Getenv("WINGO_SMOKE_INTERACTION"); dir != "" || interaction != "" {
		if dir == "" || (interaction != "" && interaction != "1") || !validSmokeArgs(os.Args[1:], interaction == "1") {
			fmt.Fprintln(os.Stderr, "UI smoke requires an explicit disposable -sandbox surface; real files and shell modes are not allowed.")
			os.Exit(2)
		}
	}
	sevenZipWorker := flag.Bool("sevenzip-worker", false, "internal bounded 7z read-only worker")
	pdfWorker := flag.Bool("content-pdf-worker", false, "internal bounded PDF text match helper")
	dark := flag.Bool("dark", false, "start in dark mode")
	editRoot := flag.String("edit-root", "", "explicitly open a real folder for native editing (Files only)")
	browse := flag.String("browse", "", "open a real directory read-only; no file mutations")
	files := flag.Bool("files", false, "open an independent Files window, read-only home by default")
	studio := flag.Bool("studio", false, "open independent Studio")
	dock := flag.Bool("dock", false, "show an opt-in floating dock above the current Windows taskbar")
	overlayAll := flag.Bool("overlay-all", false, "opt-in safe overlay on all active displays, no Explorer changes")
	overlay := flag.Bool("overlay", false, "opt-in guarded desktop and dock alongside Explorer; never changes Windows logon shell")
	brutal := flag.Bool("brutal", false, "experimental temporary Explorer stop; requires explicit native confirmation and recovery watchdog")
	brutalAll := flag.Bool("brutal-all-guarded", false, "experimental separately confirmed all-display temporary shell (2-4 displays, no gestures)")
	brutalGuarded := flag.Bool("brutal-guarded", false, "experimental WinRust-style temporary AutoRestartShell lease with UAC and durable restore")
	stagingGuarded := flag.Bool("staging-guarded", false, "experimental single-display, side-by-side updatable temporary shell")
	stagingTrayGuarded := flag.Bool("staging-tray-guarded", false, "experimental staging with ordinary-user legacy notification icon host")
	stagingTrayProbe := flag.Bool("staging-tray-probe", false, "internal tray staging protocol compatibility probe")
	stagingTrayHost := flag.Bool("staging-tray-host", false, "internal supervised ordinary-user tray host process")
	stagingTrayActivated := flag.String("staging-tray-activated", "", "internal tray activation readiness event")
	stagingApply := flag.Bool("staging-apply", false, "explicitly apply checked hotfix from Staging-Incoming")
	stagingRestart := flag.Bool("staging-restart", false, "explicitly restart the same staging build to test handoff")
	stagingProbe := flag.Bool("staging-probe", false, "internal staging protocol compatibility probe")
	stagingSession := flag.String("staging-session", "", "internal staging session directory")
	stagingGenStop := flag.String("staging-generation-stop", "", "internal generation stop event")
	stagingReplacement := flag.Bool("staging-replacement", false, "internal replacement surface")
	stagingSHA := flag.String("staging-sha", "", "internal exact replacement SHA256")
	gestures := flag.Bool("gestures", false, "optional verified temporary three-finger gesture takeover")
	touchpadPreflight := flag.Bool("touchpad-preflight", false, "internal bounded read-only physical preflight")
	brutalTouchpadReady := flag.String("brutal-touchpad-ready", "", "internal gesture lease readiness event")
	brutalRegistryGuard := flag.Bool("brutal-registry-guard", false, "internal elevated fixed-setting recovery guard")
	checkDisplayTopology := flag.Bool("check-display-topology", false, "read-only display topology and work-area readiness")
	checkShellSettings := flag.Bool("check-shell-settings", false, "read-only check of AutoRestartShell and pending recovery backup")
	restoreShellSettings := flag.Bool("restore-shell-settings", false, "restore saved AutoRestartShell setting using administrator consent")
	touchpadCacheCheck := flag.Bool("touchpad-cache-check", false, "internal bounded read-only gesture cache verification")
	touchpadCacheRefresh := flag.Bool("touchpad-cache-refresh", false, "internal bounded refresh of verified gesture cache values")
	checkTouchpadSettings := flag.Bool("check-touchpad-settings", false, "read-only check of three-finger settings and recovery backup")
	restoreTouchpadSettings := flag.Bool("restore-touchpad-settings", false, "restore pending three-finger touchpad settings; no elevation")
	brutalWatch := flag.Bool("brutal-watch", false, "internal recovery watchdog")
	overlayBrutal := flag.Bool("overlay-brutal", false, "internal temporary shell child")
	brutalTopBarHidden := flag.String("brutal-topbar-hidden", "", "internal session top bar hide event")
	brutalArm := flag.String("brutal-arm", "", "internal recovery activation event")
	brutalTransition := flag.String("brutal-transition", "", "internal exact Explorer transition completion")
	brutalBeat := flag.String("brutal-beat", "", "internal dock heartbeat event")
	brutalRunReady := flag.String("brutal-run-ready", "", "internal Win+R readiness")
	brutalWorkArea := flag.String("brutal-workarea", "", "internal exact pre-stop original work area digest")
	brutalSurfaces := flag.String("brutal-surfaces", "", "internal exact shell surface process identities")
	brutalShellPID := flag.Uint("brutal-shell-pid", 0, "internal exact stock Explorer PID")
	brutalShellStarted := flag.Uint64("brutal-shell-started", 0, "internal stock Explorer creation identity")
	desktop := flag.Bool("overlay-desktop", false, "internal guarded overlay desktop child")
	parent := flag.Uint("overlay-parent", 0, "internal overlay supervisor PID")
	started := flag.Uint64("overlay-started", 0, "internal overlay supervisor creation identity")
	ready := flag.String("overlay-ready", "", "internal overlay readiness event")
	stop := flag.String("overlay-stop", "", "internal overlay stop event")
	filesView := flag.String("files-view", "", "open Files at pc or recycle")
	monitor := flag.Int("monitor", 0, "dock monitor index; 0 is primary")
	monitorDevice := flag.String("overlay-device", "", "internal exact selected monitor device")
	monitorMulti := flag.Bool("overlay-multi", false, "internal multiple display child")
	monitorPrimary := flag.Bool("overlay-primary", false, "internal primary display child")
	windowMonitor := flag.String("window-monitor-device", "", "preferred display for an independent WinGo app")
	clipboard := flag.Bool("clipboard", false, "open opt-in in-memory clipboard session utility")
	capture := flag.Bool("capture", false, "open independent capture utility")
	recordCapture := flag.Bool("record-capture", false, "legacy capture flag (screenshots only)")
	calc := flag.Bool("calc", false, "open independent WinGo Calculator")
	archives := flag.Bool("archives", false, "open independent archive browser")
	archive := flag.String("archive", "", "browse a supported archive")
	notes := flag.Bool("notes", false, "open independent WinGo Notes")
	note := flag.String("note", "", "open a text file in WinGo Notes")
	photos := flag.Bool("photos", false, "open the independent image viewer")
	photo := flag.String("photo", "", "open an image in the independent viewer")
	tasks := flag.Bool("tasks", false, "open independent read-only Task Manager")
	devices := flag.Bool("devices", false, "open read-only Device Manager")
	events := flag.Bool("events", false, "open local read-only Event Viewer")
	registryViewer := flag.Bool("registry", false, "open local read-only Registry Editor")
	disk := flag.Bool("disk", false, "open independent read-only Disk usage")
	sandbox := flag.Bool("sandbox", false, "use temporary sample files instead of the real home folder")
	flag.Parse()
	if *stagingTrayProbe {
		if len(os.Args) != 2 {
			os.Exit(2)
		}
		fmt.Println("WINGO_STAGING_TRAY_PROTOCOL=1")
		return
	}
	if *stagingTrayHost {
		if *stagingSession == "" || *ready == "" || *brutalArm == "" || *stagingTrayActivated == "" || len(os.Args) != 10 {
			os.Exit(2)
		}
		if err := native.RunLegacyTrayHost(*stagingSession, *ready, *brutalArm, *stagingTrayActivated); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *stagingTrayActivated != "" {
		os.Exit(2)
	}

	if *stagingProbe {
		if len(os.Args) != 2 {
			os.Exit(2)
		}
		fmt.Printf("WINGO_STAGING_PROTOCOL=%d\n", model.StagingProtocol)
		return
	}
	if *stagingApply || *stagingRestart {
		if len(os.Args) != 2 {
			os.Exit(2)
		}
		if e := native.ApplyStagingUpdate(*stagingRestart); e != nil {
			fmt.Fprintln(os.Stderr, e)
			native.ReportStartupError(e)
			os.Exit(1)
		}
		return
	}
	if *stagingSession != "" {
		if !*brutalWatch && !(*overlayBrutal && (*dock || *desktop) && !*monitorMulti && *stagingGenStop != "") {
			os.Exit(2)
		}
		if *brutalWatch && (*stagingGenStop != "" || *stagingReplacement || *stagingSHA != "") {
			os.Exit(2)
		}
	} else if *stagingGenStop != "" || *stagingReplacement || *stagingSHA != "" {
		os.Exit(2)
	}
	if *stagingReplacement != (*stagingSHA != "") {
		os.Exit(2)
	}

	if *checkDisplayTopology {
		if len(os.Args) != 2 || os.Args[1] != "-check-display-topology" {
			os.Exit(2)
		}
		if err := native.CheckBrutalDisplayTopology(); err != nil {
			native.ReportStartupError(err)
			os.Exit(1)
		}
		return
	}
	if *touchpadPreflight {
		if len(os.Args) != 2 || os.Args[1] != "-touchpad-preflight" {
			os.Exit(2)
		}
		if err := native.RunTouchpadPreflight(25); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *gestures && !(*brutal || *brutalGuarded || *stagingGuarded || *stagingTrayGuarded) {
		os.Exit(2)
	}
	if *brutalTouchpadReady != "" && !(*brutalWatch || (*overlayBrutal && *dock && !*monitorMulti)) {
		os.Exit(2)
	}
	if *touchpadCacheCheck || *touchpadCacheRefresh || *checkTouchpadSettings || *restoreTouchpadSettings {
		if len(os.Args) != 2 {
			os.Exit(2)
		}
		var err error
		switch os.Args[1] {
		case "-touchpad-cache-check":
			err = native.RunTouchpadCacheHelper(false)
		case "-touchpad-cache-refresh":
			err = native.RunTouchpadCacheHelper(true)
		case "-check-touchpad-settings":
			err = native.CheckTouchpadGestureSettings()
		case "-restore-touchpad-settings":
			err = native.RestoreTouchpadGestureSettings()
		default:
			os.Exit(2)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			if *checkTouchpadSettings || *restoreTouchpadSettings {
				native.ReportStartupError(err)
			}
			os.Exit(1)
		}
		return
	}
	if *recordCapture {
		*capture = true
	}
	if *sevenZipWorker {
		if len(os.Args) != 2 || model.RunSevenZipWorker(os.Stdin, os.Stdout) != nil {
			os.Exit(2)
		}
		return
	}
	if *pdfWorker {
		if len(os.Args) != 2 || model.RunPDFContentWorker(os.Stdin, os.Stdout) != nil {
			os.Exit(2)
		}
		return
	}
	// Internal registry operations allow only their exact mode/arguments.
	// The worker still verifies elevation, same-session normal parent identity,
	// recovery events, stock Explorer and a durable backup before any change.
	if *checkShellSettings {
		if len(os.Args) != 2 || os.Args[1] != "-check-shell-settings" {
			os.Exit(2)
		}
		if err := native.CheckBrutalRegistrySettings(); err != nil {
			native.ReportStartupError(err)
			os.Exit(1)
		}
		return
	}
	if *restoreShellSettings {
		if len(os.Args) != 2 || os.Args[1] != "-restore-shell-settings" {
			os.Exit(2)
		}
		if err := native.RestoreBrutalRegistrySettings(); err != nil {
			native.ReportStartupError(err)
			os.Exit(1)
		}
		return
	}
	if *brutalRegistryGuard {
		if len(os.Args) != 10 || os.Args[1] != "-brutal-registry-guard" ||
			os.Args[2] != "-overlay-parent" || os.Args[4] != "-overlay-started" ||
			os.Args[6] != "-overlay-ready" || os.Args[8] != "-overlay-stop" ||
			*parent == 0 || *parent > uint(^uint32(0)) || *started == 0 || *ready == "" || *stop == "" {
			os.Exit(2)
		}
		if err := native.RunBrutalRegistryGuard(uint32(*parent), *started, *ready, *stop); err != nil {
			native.ReportStartupError(err)
			os.Exit(1)
		}
		return
	}
	count := 0
	for _, v := range []bool{*files, *studio, *dock, *overlay, *overlayAll, *brutal, *brutalGuarded, *brutalAll, *stagingGuarded, *stagingTrayGuarded, *brutalWatch, *desktop, *tasks, *devices, *events, *registryViewer, *disk, *clipboard, *capture, *calc, *photos || *photo != "", *notes || *note != "", *archives || *archive != ""} {
		if v {
			count++
		}
	}
	if (*editRoot != "" && (!*files || *browse != "" || *sandbox)) || count > 1 || (*browse != "" && *sandbox) || (*browse != "" && (*studio || *tasks || *devices || *events || *registryViewer || *clipboard || *capture || *calc || *photos || *photo != "" || *notes || *note != "" || *archives || *archive != "")) {
		fmt.Fprintln(os.Stderr, "Choose one surface and either -browse or -sandbox.")
		os.Exit(2)
	}
	if *filesView != "" && (!*files || (*filesView != "pc" && *filesView != "recycle") || *editRoot != "" || *browse != "") {
		fmt.Fprintln(os.Stderr, "Invalid Files view")
		os.Exit(2)
	}
	if (*brutalSurfaces != "" || *brutalWorkArea != "") && !*brutalWatch {
		os.Exit(2)
	}
	if *brutalWatch {
		if *brutalSurfaces == "" || len(*brutalWorkArea) != 64 || *brutalTopBarHidden == "" || *monitorMulti || *monitorPrimary || *windowMonitor != "" || *monitorDevice == "" || count != 1 || *parent == 0 || *parent > uint(^uint32(0)) || *started == 0 || *ready == "" || *stop == "" || *brutalArm == "" || *brutalBeat == "" || *brutalTransition == "" || *brutalShellPID == 0 || *brutalShellPID > uint(^uint32(0)) || *brutalShellStarted == 0 || *browse != "" || *sandbox || *overlayBrutal || *brutalRunReady != "" {
			os.Exit(2)
		}
		if err := native.RunBrutalWatch(uint32(*parent), *started, *ready, *stop, *brutalArm, *brutalBeat, *brutalTransition, uint32(*brutalShellPID), *brutalShellStarted, *monitorDevice, *brutalTopBarHidden, *brutalTouchpadReady, *brutalSurfaces, *brutalWorkArea, *stagingSession); err != nil {
			// The supervisor captures the recovery worker's diagnostic. A
			// second blocking message box would delay the parent's recovery.
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *overlay || *overlayAll || *brutal || *brutalGuarded || *brutalAll || *stagingGuarded || *stagingTrayGuarded {
		if *brutalTopBarHidden != "" || *monitorMulti || *monitorPrimary || *windowMonitor != "" || *monitorDevice != "" || *overlayBrutal || *brutalArm != "" || *brutalBeat != "" || *brutalTransition != "" || *brutalRunReady != "" || *brutalShellPID != 0 || *brutalShellStarted != 0 {
			os.Exit(2)
		}
		if *parent != 0 || *started != 0 || *ready != "" || *stop != "" || *browse != "" || *sandbox {
			fmt.Fprintln(os.Stderr, "Overlay requires the unmodified, read-only Windows session")
			os.Exit(2)
		}
		var err error
		if *stagingTrayGuarded {
			if *monitor != 0 || *stagingSession != "" {
				os.Exit(2)
			}
			err = native.RunStagingTray(*dark, *gestures)
		} else if *stagingGuarded {
			if *monitor != 0 || *stagingSession != "" {
				os.Exit(2)
			}
			err = native.RunStaging(*dark, *gestures)
		} else if *brutalAll {
			if *monitor != 0 {
				os.Exit(2)
			}
			err = native.RunBrutalGuardedAll(*dark)
		} else if *gestures {
			err = native.RunBrutalWithGestures(*monitor, *dark, *brutalGuarded)
		} else if *brutalGuarded {
			err = native.RunBrutalGuarded(*monitor, *dark)
		} else if *brutal {
			err = native.RunBrutal(*monitor, *dark)
		} else if *overlayAll {
			err = native.RunOverlayAll(*dark)
		} else {
			err = native.RunOverlay(*monitor, *dark)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			native.ReportStartupError(err)
			os.Exit(1)
		}
		return
	}
	if *desktop || *parent != 0 || *started != 0 || *ready != "" || *stop != "" || *monitorDevice != "" || *monitorMulti || *monitorPrimary {
		if (*monitorPrimary && !*monitorMulti) || *windowMonitor != "" || (!*desktop && !*dock) || *monitorDevice == "" || len(*monitorDevice) > 32 || *parent == 0 || *parent > uint(^uint32(0)) || *started == 0 || *ready == "" || *stop == "" || *browse != "" || *sandbox {
			fmt.Fprintln(os.Stderr, "Overlay children require the verified supervisor")
			os.Exit(2)
		}
	}
	if *overlayBrutal {
		if *brutalTopBarHidden == "" || *parent == 0 || (!*desktop && !*dock) || *brutalArm == "" || *brutalBeat == "" || *brutalRunReady == "" || *brutalTransition != "" || *brutalShellPID != 0 || *brutalShellStarted != 0 {
			os.Exit(2)
		}
	} else if *brutalTopBarHidden != "" || *brutalArm != "" || *brutalBeat != "" || *brutalTransition != "" || *brutalRunReady != "" || *brutalShellPID != 0 || *brutalShellStarted != 0 {
		os.Exit(2)
	}
	if *windowMonitor != "" && (len(*windowMonitor) > 32 || count != 1 || *dock || *desktop || *clipboard || *capture) {
		os.Exit(2)
	}
	var root string
	var err error
	real := *editRoot != "" || *browse != "" || (!*sandbox && (*files || *dock || *desktop || *disk))
	if *editRoot != "" {
		root, err = filepath.Abs(*editRoot)
		if err == nil {
			root, err = filepath.EvalSymlinks(root)
		}
	} else if *browse != "" {
		root, err = filepath.Abs(*browse)
	} else if real {
		root, err = os.UserHomeDir()
	} else {
		root, err = model.SampleRoot()
	}
	if err == nil && real {
		var info os.FileInfo
		info, err = os.Stat(root)
		if err == nil && !info.IsDir() {
			err = fmt.Errorf("browse path is not a directory")
		}
	}
	if err == nil && *editRoot != "" {
		err = native.ValidateEditableRoot(root)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		native.ReportStartupError(err)
		os.Exit(1)
	}
	if !real {
		defer os.RemoveAll(root)
	}
	s := model.New(root)
	s.Explorer.ReadOnly = real
	s.Explorer.LiveEdit = *editRoot != ""
	if real {
		s.Explorer.Jump(root)
	}
	s.Dark = *dark
	s.StagingSession = *stagingSession
	s.StagingGenerationStop = *stagingGenStop
	s.StagingReplacement = *stagingReplacement
	s.StagingSHA = *stagingSHA
	s.OverlayParent = uint32(*parent)
	s.OverlayMonitorDevice = *monitorDevice
	s.OverlayMulti = *monitorMulti
	s.OverlayPrimary = *monitorPrimary
	s.WindowMonitorDevice = *windowMonitor
	s.OverlayStarted = *started
	s.OverlayReady = *ready
	s.OverlayStop = *stop
	s.OverlayBrutal = *overlayBrutal
	s.OverlayArm = *brutalArm
	s.OverlayBeat = *brutalBeat
	s.OverlayRunReady = *brutalRunReady
	s.OverlayTopBarHidden = *brutalTopBarHidden
	s.OverlayTouchpadReady = *brutalTouchpadReady
	switch {
	case *desktop:
		s.Surface = model.SurfaceDesktop
		s.DockMonitor = *monitor
	case *dock:
		s.Surface = model.SurfaceDock
		s.DockMonitor = *monitor
	case *files:
		s.Surface = model.SurfaceWindow
		s.Window = "Files"
		if *filesView == "pc" {
			if real {
				s.Explorer.ShowDrives()
			} else {
				s.Explorer.Jump(root)
			}
		}
		if *filesView == "recycle" {
			if real {
				s.Explorer.ShowNamespace(model.RecycleNamespace)
			} else {
				s.Explorer.Jump(filepath.Join(root, "Recycle Bin"))
			}
		}
	case *studio:
		s.Surface = model.SurfaceWindow
		s.Window = "Studio"
	case *archives || *archive != "":
		s.Surface = model.SurfaceWindow
		s.Window = "Archive"
		if *archive != "" {
			p, e := filepath.Abs(*archive)
			if e != nil {
				fmt.Fprintln(os.Stderr, e)
				os.Exit(1)
			}
			s.Archive.Path = p
		}
	case *notes || *note != "":
		s.Surface = model.SurfaceWindow
		s.Window = "Notes"
		s.Note = model.EmptyNote()
		if *note == "" {
			s.NoteSpace = model.NewNoteWorkspace()
		}
		if *note != "" {
			p, e := filepath.Abs(*note)
			if e == nil {
				s.Note, e = model.OpenNote(p)
			}
			if e != nil {
				s.Status = e.Error()
				s.Note = model.EmptyNote()
			}
		}
	case *photos || *photo != "":
		s.Surface = model.SurfaceWindow
		s.Window = "Photo"
		if *photo != "" {
			p, e := filepath.Abs(*photo)
			if e != nil {
				fmt.Fprintln(os.Stderr, e)
				os.Exit(1)
			}
			s.Photo.Path = p
		}
	case *clipboard:
		s.Surface = model.SurfaceWindow
		s.Window = "Clipboard"
	case *capture:
		s.Surface = model.SurfaceWindow
		s.Window = "Capture"
	case *calc:
		s.Surface = model.SurfaceWindow
		s.Window = "Calc"
		s.SetFocus("calc")
	case *registryViewer:
		s.Surface = model.SurfaceWindow
		s.Window = "Registry"
		s.Registry.Init()
	case *events:
		s.Surface = model.SurfaceWindow
		s.Window = "Events"
		s.EventLog.Channel = "System"
	case *devices:
		s.Surface = model.SurfaceWindow
		s.Window = "Devices"
	case *tasks:
		s.Surface = model.SurfaceWindow
		s.Window = "Tasks"
		s.TaskSort = "Memory"
	case *disk:
		s.Surface = model.SurfaceWindow
		s.Window = "Disk"
	case *browse != "":
		s.Window = "Files"
	}
	if err := native.Run(s); err != nil {
		fmt.Fprintln(os.Stderr, err)
		native.ReportStartupError(err)
		os.Exit(1)
	}
}
