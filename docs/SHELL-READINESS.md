# Shell modes and safe recovery

WinGo has three deliberately separate modes:

- Standalone preview: real renderer, sample data where appropriate, no replacement of Explorer.
- Normal overlay: supervised desktop surface and Windows notification-area recovery icon; Explorer and its taskbar stay active. No persistent shell changes.
- Experimental Mode Brutal: explicitly confirmed, temporary replacement of the verified current-session stock Explorer shell. Independent recovery watchdog, exact identities of both surfaces and hotkeys must be ready before stopping Explorer. On return, the watchdog requests a coordinated stop and waits a bounded time for both owned surfaces to exit; if either exit is unconfirmed it fails open and restores Windows anyway. No permanent logon shell registration. Ordinary temporary Brutal requires exactly one verified primary display and readable scale/work area. A separate experimental -brutal-all-guarded mode requires two to four verified displays and individual readiness, heartbeat and exit proof from every owned surface. It is not included in the daily-driver trial and has not been physically validated. Supervisor and watchdog must independently agree on the original work-area snapshot; the mode returns to Windows if display identity, bounds, scale or the reserved top-bar area cannot be verified. Ordinary Overlay supports multiple displays.

The guarded variant requests UAC exclusively for a temporary, exact AutoRestartShell setting lease with protected backup and recovery. If the guard cannot verify the original value or the target shell, it aborts. Do not run WinGo elevated; the separate guard handles its own consent.

**Before trying Brutal:** use a disposable VM or test account, save work, finish active Explorer transfers and test regular Overlay. Run Check WinGo display.cmd for a read-only display/work-area preflight; it neither alters display configuration nor certifies recovery.

**Return to Windows:**
- Win+R, type `explorer.exe`, Enter.
- Select Return to Windows from the top bar, or Ctrl+Alt+R / Ctrl+Alt+Shift+F12.
- If the UI is unavailable, Ctrl+Shift+Esc → Run new task → `explorer.exe`.
- The explicit recovery scripts can check and restore the guarded registry lease when needed. Do not remove the recovery folder before verifying restoration.

Earlier physical Windows testing demonstrated temporary shell startup, top bar and Dwindle behavior; it does not verify all latest changes, every Windows version or recovery failure case. Production requires controlled logon/startup/recovery validation; see [production gate](PRODUCTION-GATE.md).
