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
