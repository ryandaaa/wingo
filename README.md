<p align="center">
  <img src="resources/wingo.png" alt="WinGo icon" width="82">
</p>

<h1 align="center">WinGo Bloom</h1>
<h3 align="center">A quieter, more expressive Windows desktop.</h3>

<p align="center">
  A native Windows shell experiment written in Go. Built for daily use, with its own visual language and a healthy respect for the operating system underneath.
</p>

<p align="center">
  <b>Go / Win32</b> &nbsp; · &nbsp; <b>Windows x64</b> &nbsp; · &nbsp; <b>Experimental preview</b>
</p>

<p align="center">
  <a href="#the-desktop">Explore the desktop</a> &nbsp; / &nbsp;
  <a href="#built-in-apps">Built-in apps</a> &nbsp; / &nbsp;
  <a href="#try-it">Try it</a> &nbsp; / &nbsp;
  <a href="#development">Development</a>
</p>

![WinGo Bloom desktop with the thin top bar and an open app launcher, dark theme](docs/showcase/shell.png)

<sub>Rendered by WinGo's actual Go UI, with sample data. All images in this README are reproducible renderer fixtures, not mockups or captures from a physical Windows session.</sub>

---

## The desktop

Windows is a good foundation. The desktop experience does not have to look or behave the way it always has.

WinGo is a personal experiment in designing that experience differently: not another icon pack and not an Electron app pretending to be a shell. The goal is a coherent workspace that feels calm at rest and responsive when it matters.

- **A thin top bar** in temporary shell mode: active application on the left, time and calendar in the center, system controls on the right.
- **Immediate navigation:** app launcher, keyboard-driven search, local file search, app groups and a compact window switcher.
- **Work the way you want:** Dwindle tiling, window arrangement, an actual open-window overview and configurable shortcuts. Native virtual desktops require Explorer; temporary-shell mode does not fabricate additional desktops. Physical gesture support is still being validated.
- **Quick settings:** brightness, audio, network, Bluetooth, battery, media and supported system controls. When Windows denies access or does not support a feature, WinGo should say so.
- **A consistent visual system:** Bloom colors, Onest typography, Lucide icons, light and dark appearances, configurable accents, and a reduced-motion option.

### File navigation, rethought

![Files with vertical tabs and three equally sized folder columns](docs/showcase/files.png)

**files.** is built around the way folders actually nest. One folder occupies the available workspace; two share it equally; three form a Miller-column view. Deeper navigation brings the newest columns into view rather than squeezing everything into unreadable strips.

Vertical tabs can collapse into numbered slots. A separate navigation sidebar can be resized or hidden, while file details remain available without breaking the browsing flow. Grid, list and detailed table views are also supported.

Real folders open read-only by default. A disposable sandbox gives you a place to test the editor, copy/move operations, inline rename and keyboard navigation before enabling scoped changes to real data.

Scoped native editing adds a numbered batch-rename preview with non-replacing file-handle operations and copy/move selection on an internal right-button drag. Streaming SHA-256 copy is also available for ordinary local files in read-only browsing. Configured OneDrive and WSL locations appear only when Windows reports their registration; they are opened on request, without a startup scan. Portable-device browsing uses the Windows WPD API for explicit storage metadata navigation. Supported files with a known identity, valid original name and size can be explicitly copied out to a selected local folder without overwriting existing files. Physical MTP devices are still unverified; device writes and recursive transfers are not supported.

![Files batch rename preview with four selected sample photos](docs/showcase/batch-rename.png)

---

## Built-in apps

Utility apps should feel like they belong to the same desktop, not a collection of unrelated dialogs.

### notes.

![Notes library in dark mode with a rich-text editor and pinned notes](docs/showcase/notes.png)

A local-first note library for the things you want to get out of your head. Find, pin, edit and recover notes; format text directly in the editor and see the real save status.

### disk usage.

![Disk usage with an expressive treemap and sortable folder sizes](docs/showcase/disk-usage.png)

A readable view of what is occupying a volume or folder. The treemap, ranked contents and logical/allocated views put the structure of disk usage front and center. Native scans are read-only and disclose partial or unavailable results rather than pretending every file was accessible.

### Make it yours

| **studio.** | **calculator.** |
| :--- | :--- |
| ![Studio appearance settings in dark mode](docs/showcase/studio.png) | ![Calculator showing a percentage calculation](docs/showcase/calculator.png) |
| A practical place to tune appearance, wallpaper, accents, motion and shell behavior. | Standard, scientific, offline unit conversion and exact programmer calculations. |

Other included tools are intentionally modest:

| Tool | What it does |
| :--- | :--- |
| **photos.** | A local image viewer with zoom, pan, rotation, neighboring images and gallery views. |
| **7-Zip Portable** | The original portable 7-Zip application handles archive browsing and extraction. ZIP creation remains available from Files. |
| **screenshot.** | Capture a region, window or screen; copy or save the result. Screen recording is deliberately left to dedicated tools. |
| **clipboard.** | An optional, current-session text history that can be stopped and cleared. |
| **task manager.** | Inspect processes and resource statistics; selected actions require confirmation. |
| **registry editor.**, **event viewer.**, **device manager.** | Bounded system inspection utilities and Windows fallback controls. |

This is a personal desktop, not a mission to replace every popular utility. The shell and ordinary daily workflows come first; features that are better served by mature standalone apps can wait.

---

## Try it

**WinGo is an experimental Windows x64 preview, not a production or permanent logon-shell replacement.** Earlier builds have been tested during real Windows sessions. The current source also includes newer paths and changes that still need on-device testing. See the [production gate](docs/PRODUCTION-GATE.md) for the current validation boundary.

### 1. Start with the safe modes

Build the executable using the instructions below, then run it as a normal Windows user:

```powershell
.\WinGo.exe                 # Standalone preview with sample files
.\WinGo.exe -files -sandbox # Editable disposable Files sandbox
.\WinGo.exe -files          # Read-only home folder
.\WinGo.exe -overlay        # Safe desktop overlay; Explorer remains active
```

No installer, startup entry, permanent shell change or elevation is needed for these modes. Close WinGo normally or choose **Return to Windows**. Test with disposable files, and remember that an explicitly clicked native device control may change a real Windows setting.

### 2. Try an individual app

```powershell
.\WinGo.exe -studio
.\WinGo.exe -notes
.\WinGo.exe -photos
.\WinGo.exe -calc
.\WinGo.exe -disk
.\WinGo.exe -tasks
.\7-ZipPortable\7-ZipPortable.exe # included in complete preview package
.\WinGo.exe -capture
.\WinGo.exe -clipboard
```

7-Zip Portable is separately distributed, not a WinGo reimplementation. Prepare it with [scripts/bundle-7zip.py](scripts/bundle-7zip.py) and the pinned PortableApps installer; the package keeps its licenses and source links. WinGo does not install 7-Zip or change file associations. The PortableApps launcher restores its temporary registry preferences after normal exit.

Browse a selected folder in read-only mode:

```powershell
.\WinGo.exe -files -browse "C:\Example"
```

For native file edits, use **Edit folder…** in an eligible folder and review the confirmation. The scoped edit mode is not a security sandbox and should not be used with critical files before verification.

### 3. Temporary shell mode (advanced)

> **Warning:** Mode Brutal experimentally replaces the current-session Explorer desktop and taskbar. Do not test it first on a session with important work or active Explorer file transfers. Prefer a disposable VM or idle test session.

```powershell
.\WinGo.exe -brutal
```

The launch requires an explicit native confirmation and checks for recovery readiness. The newer staging option supports deliberate side-by-side updates and preserves a pinned recovery watcher.

~~~powershell
.\WinGo.exe -staging-guarded       # Experimental single-display staging
.\WinGo.exe -staging-tray-guarded  # Separate opt-in ordinary-user tray host
~~~

The optional tray accepts a bounded subset of the legacy Windows notification-icon protocol; it does not bypass elevation boundaries or promise compatibility with all applications. See [staging instructions](docs/STAGING.md) before enabling it. Real tray callbacks and hot-update handoff are still awaiting ordinary-user physical tests.

The separate guarded variant (`-brutal-guarded`) also requests UAC for a temporary AutoRestartShell setting lease with a durable recovery record. It does not install WinGo as the Windows logon shell.

To return to Windows:

- **Win + R** → type `explorer.exe` → Enter.
- Use the top-bar **Return to Windows** action or **Ctrl + Alt + Shift + F12**.
- If the shell is unavailable, press **Ctrl + Shift + Esc**, choose **Run new task**, then enter `explorer.exe`.

Read the [first-session checklist](PREVIEW-CHECKLIST.md), [shell readiness notes](docs/SHELL-READINESS.md) and [production gate](docs/PRODUCTION-GATE.md) before testing. Verify Explorer and the original work area return; the guarded variant also requires confirming the original registry value was restored.

---

## Development

WinGo uses Go with direct Win32 integration. Its own renderer draws the interface and delivers it to Windows via Direct2D presentation, with a GDI fallback. There is no Electron, WebView or Rust runtime in the application.

### Build from source

Requires Go 1.24.1 or later (the module pins Go 1.24.4 as its preferred toolchain).

On Windows:

```powershell
go test ./...
go build -buildvcs=false -trimpath -ldflags "-s -w -H windowsgui" -o WinGo.exe ./cmd/wingo
.\WinGo.exe
```

Cross-build from Linux:

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o WinGo.exe ./cmd/wingo
```

The Windows resource object is bundled. For a native smoke run on Windows, see [scripts/check.ps1](scripts/check.ps1); opt-in device and filesystem tests are documented there and in the checklist.

### Source map

| Path | Responsibility |
| :--- | :--- |
| [cmd/wingo](cmd/wingo) | Native entry point and independent app modes |
| [cmd/render](cmd/render) | Host-independent renderer and visual fixtures |
| [internal/model](internal/model) | State, layouts, navigation, identity checks and portable logic |
| [internal/ui](internal/ui) | The shared visual system, controls, hit targets and interactions |
| [internal/native](internal/native) | Win32 host, system integrations, presentation and recovery |
| [internal/assets](internal/assets) | Bundled typography, icons and wallpaper |
| [scripts](scripts) | Packaging, diagnostics and Windows smoke checks |

### Reproduce the UI

The same renderer that paints the Windows interface runs without a Windows desktop. Each showcase image above can be reproduced with the following commands from the repository root:

```sh
go run -buildvcs=false ./cmd/render -screen brutal-start -dark -width 1600 -height 900 -out docs/showcase/shell.png
go run -buildvcs=false ./cmd/render -screen explorer-tab-hover -surface window -width 1184 -height 640 -out docs/showcase/files.png
go run -buildvcs=false ./cmd/render -screen notes-library -surface window -dark -width 1184 -height 800 -out docs/showcase/notes.png
go run -buildvcs=false ./cmd/render -screen disk-astra -surface window -width 1184 -height 750 -out docs/showcase/disk-usage.png
go run -buildvcs=false ./cmd/render -screen studio -surface window -dark -width 1184 -height 750 -out docs/showcase/studio.png
go run -buildvcs=false ./cmd/render -screen calc -surface window -width 850 -height 680 -out docs/showcase/calculator.png
```

Renderer output is evidence of the actual UI layout and appearance, not proof of Win32 focus, hardware integration, recovery or performance. Those require a physical Windows session.

### Where things stand

- [Production gate](docs/PRODUCTION-GATE.md): native validation and the remaining daily-driver work.
- [Parity ledger](PARITY.md): reference features and implementation notes, not a claim of full parity.
- [Integration notes](docs/INTEGRATIONS.md): Windows capabilities, permission boundaries and limitations.
- [Design notes](docs/DESIGN.md): the thinking behind Bloom.
- [Development log](PROGRESS.md): implementation history and regression evidence.

## Acknowledgments

WinGo's initial behavioral reference was [WinRust](https://github.com/HuhDept/WinRust) at commit `e3dcee67585c18c41f69d87b74db1c279312090d`. This is an independently implemented Go application; WinRust's upstream Rust code is not built or bundled.

WinGo’s own source is publicly viewable; a separate project-level license has not yet been selected. Bundled third-party components retain their respective licenses.

The visual system uses [Onest](https://onest.md/) and [Lucide](https://lucide.dev/). See [licenses](licenses/) and [third-party notices](docs/licenses.txt) for upstream terms. The FreeType Go optimization is documented in [third_party/freetype/WINGO-PATCH.md](third_party/freetype/WINGO-PATCH.md).

<p align="center"><b>For a desktop that feels like home.</b></p>
