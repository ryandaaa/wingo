# First-session checklist

This is an experimental shell. Use a disposable Windows x64 VM or a spare test session, back up important files, and save open work.

1. Build with the documented Go toolchain, run `go test ./...` and `scripts/check.ps1` on Windows.
2. Run the standalone preview, then `-files -sandbox`. Exercise navigation, keyboard focus, inline rename, copy/move, trash/undo and details using disposable sample files.
3. Run `-overlay` as a normal user. Verify Explorer remains active, app launching, tray recovery, quick settings, resizing and return to Windows. The overlay recovery test script does not stop Explorer.
4. Test built-in utilities individually, including Notes save/reopen, Calculator, Photos, Disk Usage, Task Manager and screenshot. Only explicitly activate hardware controls you intend to change.
5. For temporary shell experiments, first complete the safe overlay checks. Finish any Explorer transfers and test emergency recovery before relying on the shell.
6. In Mode Brutal, check top bar, app switch, minimized/maximized windows, desktop overview, tiling, screenshot, focus and file dialogs. Confirm Explorer and work area are restored on exit.
7. If using the separately guarded `-brutal-guarded` mode, verify the original AutoRestartShell setting and absence of a pending backup before and after. Use the supplied check/restore commands.
8. Measure idle resource usage separately from busy UI workloads following [the measurement guide](docs/PERFORMANCE-MEASUREMENT.md). A working-set sum is not unique physical RAM.

Current boundaries: physical Windows integration is partially tested; no permanent logon shell is installed. Do not use as an unattended replacement or at sign-in. See [shell readiness](docs/SHELL-READINESS.md) and [production gate](docs/PRODUCTION-GATE.md).

## CP154–160 staging acceptance (physical machine)

Use the latest CI-green staging package, not a build whose CI is still running. Test on an idle session; use disposable files for all operations. The order below is intentional.

| Check | Expected result |
| --- | --- |
| Start ordinary staging, then maximize two different apps | Top bar is visible at the screen edge; maximized app captions remain below it without a manual hide/show workaround. |
| Genuine fullscreen (browser and another app); exit fullscreen; press Win+F11 on the desktop | The bar hides only for genuine fullscreen or an allowed manual hide inside an app, reappears afterward, and does not strand the desktop without a bar. |
| Rapid Alt+Tab; app with an owned file/consent dialog; Dwindle | The selected app/dialog receives focus, no unexpected layout changes while a dialog is active, then tiling resumes. |
| Open Check-Screen-Share.html locally and choose a non-sensitive test window | The real browser picker is visible; capture stops immediately and sends nothing. A successful local run is not proof of Google Meet behavior. |
| Verified three-finger experiment only: swipe down twice; then Win+D | First swipe shows desktop; another downward swipe never restores windows. Win+D restores windows the shell minimized. Swipe up opens actual app overview. Four-finger takeover remains disabled, and native virtual desktops require Explorer. |
| Same-build Restart Staging Shell.cmd, with harmless apps open | The same app processes stay open, brief shell gap only; new bar/desktop are ready. A failed handoff must recover Windows. Only then use Staging-Incoming for a later version. |
| Optional separate experimental tray base (ordinary user) | A known app registers an actual icon; click/right-click and app exit/restart behave as supported. Record app name and behavior. No elevated apps, no claim of all legacy callbacks. |
| Files, disposable folder explicitly opted into edit | Copy SHA-256; preview and apply a batch rename; an existing destination must never be overwritten. Right drag to a child folder: cancel leaves items unchanged, then try Copy and Move. |
| Search, optional WSL/OneDrive | Search exclusion rules take effect after rebuild. Configured provider entries appear; clicking is read-only. No automatic provider startup or sync by WinGo. |
| Return to Windows | Original Explorer/work area restored; no pending recovery backup; verify Check WinGo settings.cmd. |

For a failure, record build checkpoint, exact action, observed result, and whether it reproduces after an idle wait. Avoid sending document contents or personal application titles. For performance use the [measurement guide](docs/PERFORMANCE-MEASUREMENT.md), measuring idle and representative workloads separately. Current staging is not a production login shell.

### CP163–165 follow-up (when the device is available)

- Set a custom ordinary app shortcut, reset that row and verify the effective key displayed. A conflict must not silently steal another binding. Win+R and the recovery chord remain protected in temporary mode.
- In staging, ask a harmless foreground-capable app to flash its own taskbar button while another app is foreground. If Windows delivers the shell hint, the top-bar attention indicator opens the window overview; selecting the requested window clears its hint on actual foreground change. No synthetic alert indicates success, and app progress bars remain unsupported.
- Connect a disposable/test Android phone (unlocked, USB file transfer enabled) or other WPD portable storage device, then open **Files → Portable devices**. Check the real device name, storage and folder metadata, navigation back/up, and disconnect/refresh. Browsing deliberately reads only names/type/size; it does not download media in the background, write, delete or enumerate contact/service stores. A discovery-capability fixture with no attached device is not hardware validation.

- Portable devices (CP167): on a connected and unlocked test phone, explicitly choose a known small ordinary file with a Copy to folder action and select a disposable local folder. Verify exact file bytes; repeat to the same destination (must not overwrite); disconnect/cancel during a larger copy (no final filename; incomplete operation). Unsupported identity/size rows remain metadata only. No write/delete on device. Do not claim success based on hosted synthetic stream fixtures.

- In Files, right-click a local folder (or the ordinary folder background), choose Open Command Prompt here and verify the prompt starts in the correct directory, including a folder name with spaces and &. No administrator prompt, no pre-run command, no menu in portable/network virtual locations or preview samples.

- In a disposable editable local folder, rename a test file, Ctrl+Z and confirm, then Ctrl+Y and confirm. Verify the original content and exact locations. Recreate the destination name before redo (must not overwrite); a new file mutation clears redo. No undo/redo action in read-only namespace.

- Desktop context menu: Save icon layout, drag two icons, Restore saved icon layout, Restore previous icon layout, then restart WinGo. Confirm positions survive, repeating restore does not erase previous layout, and files/shortcut targets are unchanged. Check new/removed icons and different display geometry (grid clamps/rearranges safely; exact cells may differ). No desktop icon group/fence feature.

- Desktop context menu → Icon size → Small/Medium/Large. Check labels, hit targets, group drag, marquee, recycle drop, restart persistence and top-bar inset. Medium is unchanged. On a small display, fewer icons can fit; original positions remain saved and are reflowed, no shortcuts are removed.

- Files → Network → an already accessible test server: select an ordinary share, right-click Pin folder, verify a readable Share (server) sidebar pin, then open explicitly. No server access merely from loading the pin, and no editing offered in the network root. Unpin and restart; verify no other pins/settings changed. Do not test hidden/admin shares or enter credentials in WinGo. Close old-version Files windows before changing pins during staging.

- CP173 Files keyboard menu: select a visible sample file or multiple files; press Shift+F10 (or Menu key), navigate Up/Down/Home/End through a long menu, then Escape (no selection/action change). Reopen and select Copy path, Enter once; verify exact clipboard text. Press Enter before navigating: no action. Hold Escape/Enter: no underlying app command. Check at 125% and 150% scale, and verify Shift+F10 does not invoke the file menu while editing a name/address/search field.

- CP174 Studio → Saved looks: save a light/static accent look in slot 1, switch to dark/Auto wallpaper and another taskbar color, save slot 2. Apply slot 1, then Previous look; verify native caption, desktop and top bar colors follow, current wallpaper and reduced-motion stay unchanged. Reopen Studio and verify slots; open two Studio windows and test stale Replace refusal. Check 125%/150% and small window scrolling.

- CP175 Files F11: from normal and maximized windows, enter/exits using F11, Escape when no editor/menu, and visible Exit fullscreen control; check original placement, topbar hide and return, Win+F11 remains topbar-only, scroll/selection and file operations unchanged. Close Files in fullscreen, reopen with normal geometry, and confirm recovery after changing resolution/display only if safe. Physical handoff, topbar and tiling still require laptop test.
