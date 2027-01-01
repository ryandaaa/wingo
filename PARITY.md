# WinRust reference — core parity status

WinGo is an independent native Go implementation, informed by the behavior of WinRust. Full parity is not claimed. The current scope is a useful personal desktop; broad plugin and utility coverage is secondary.

| Area | Implemented or in progress | Validation boundary |
| --- | --- | --- |
| Desktop shell | Thin bar, app launcher, search, app groups, recovery, theme | Earlier builds tested on Windows; latest changes need retest; multi-display Brutal unavailable |
| Windows management | MRU Alt+Tab, Dwindle, snap, workspace overview, verified adjacent workspace switches, own-app window memory | Native focus and virtual desktop creation/switching need validation |
| System controls | Brightness, sound, media, Wi-Fi, Bluetooth, calendar, notifications where supported | Per-device capabilities and permission limitations |
| Applications | Shortcuts and AppsFolder/UWP activation, bounded icon cache, explicit-app Recent/Frequent destinations | Packaged activation, shell document lists and icons unverified on physical Windows; exact pinned membership unavailable |
| Files | List/grid/columns, vertical tabs, scoped mutation, history, details, verified safe eject action | Windows drag/drop, shell dialogs, removable hardware and edge cases need physical QA |
| Built-ins | Notes, Photos, Calculator, Task Manager, Disk Usage, Archives, Capture, Clipboard and inspection tools | Earlier builds tested; full feature verification incomplete |
| Tray | Strict model and dormant owner-validated adapter | Live third-party registration/callbacks not enabled |
| Touchpad | Verified input decoder, diagnostic, experimental opt-in three-finger session with watchdog recovery | Physical recognition/cache suppression and restoration unverified; four-finger takeover disabled; ordinary modes unchanged |
| Production logon | Design/readiness gate only | No permanent shell registration or production installation |

See [production gate](docs/PRODUCTION-GATE.md) and [integration notes](docs/INTEGRATIONS.md). No numerical completion percentage is inferred from cross-compilation or screenshots.
