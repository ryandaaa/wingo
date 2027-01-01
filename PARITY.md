# WinRust reference — core parity status

WinGo is an independent native Go implementation, informed by the behavior of WinRust. Full parity is not claimed. The current scope is a useful personal desktop; broad plugin and utility coverage is secondary.

| Area | Implemented or in progress | Validation boundary |
| --- | --- | --- |
| Desktop shell | Thin bar, app launcher, search, app groups, recovery, theme | Earlier builds tested on Windows; latest changes need retest; single-display Brutal verifies topology, work area and recovery; separate guarded 2–4 display experiment requires physical validation |
| Windows management | MRU Alt+Tab, Dwindle, snap, workspace overview, verified adjacent workspace switches, own-app window memory | Native focus and virtual desktop creation/switching need validation |
| System controls | Brightness, sound, media, Wi-Fi, Bluetooth, calendar, notifications where supported | Per-device capabilities and permission limitations |
| Applications | Shortcuts and AppsFolder/UWP activation, bounded icon cache, explicit-app Recent/Frequent destinations | Packaged activation, shell document lists and icons unverified on physical Windows; exact pinned membership unavailable |
| Files | List/grid/columns, vertical tabs, scoped mutation, history, details, verified safe eject action | Windows drag/drop, shell dialogs, removable hardware and edge cases need physical QA |
| Built-ins | Notes, Photos (native TIFF/ICO and optional installed HEIF codecs), Calculator (standard, scientific, offline converter and exact programmer modes), Task Manager, Disk Usage, Capture, Clipboard and inspection tools | Earlier builds tested; full feature verification incomplete |
| Tray | Strict model and dormant owner-validated adapter | Live third-party registration/callbacks not enabled |
| Touchpad | Verified input decoder, diagnostic, experimental opt-in three-finger session with watchdog recovery | Physical recognition/cache suppression and restoration unverified; four-finger takeover disabled; ordinary modes unchanged |
| Production logon | Design/readiness gate only | No permanent shell registration or production installation |

See [production gate](docs/PRODUCTION-GATE.md) and [integration notes](docs/INTEGRATIONS.md). No numerical completion percentage is inferred from cross-compilation or screenshots.


## Scope boundary

The active target is the desktop shell itself: desktop, top bar, input,
window management, Files, search, quick settings, recovery and eventual
production readiness. Task Manager and the existing Notes, Calculator and Photos can improve when needed.
Local audio and video playback belong to the separate Nada and Tonton apps;
WinGo retains system media-session controls in Quick Settings, not a player. Archive management uses the separately bundled 7-Zip Portable application, not a new WinGo Archives window. Existing utilities
remain available and receive defect fixes, but this pass does not expand
screen recording/advanced capture, advanced archive formats/encryption,
disk cleanup, registry/event/device/disk management, weather/GPU widgets,
desktop fences, plugins, debloat or deep system/security tuning. This avoids
rebuilding separate general-purpose tools instead of finishing the shell.

Remaining blockers are explicit: real third-party tray registration and
callbacks with verified sender identity; physical three-finger operation and
recovery plus verified four-finger mapping; actual per-app jump-list
availability and reliable pinned membership; physical multi-display temporary
shell coordination (separate guarded experimental mode; no default activation); and real laptop regression/performance tests. Production
logon registration is a later, separately guarded stage, not a preview
requirement or a completed feature.
