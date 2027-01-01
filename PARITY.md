# WinRust reference — core parity status

WinGo is an independent native Go implementation, informed by the behavior of WinRust. Full parity is not claimed. The current target is functional 1:1 coverage of the reference desktop workflows while retaining WinGo’s own visual identity. Explicitly excluded utilities and system/security changes are listed below; implementation and physical acceptance remain separate.

| Area | Implemented or in progress | Validation boundary |
| --- | --- | --- |
| Desktop shell | Thin bar, app launcher, search, app groups, recovery, theme | Earlier builds tested on Windows; latest changes need retest; single-display Brutal verifies topology, work area and recovery; separate guarded 2–4 display experiment requires physical validation |
| Windows management | MRU Alt+Tab, Dwindle, snap, workspace overview, verified adjacent workspace switches, own-app window memory | Native focus and virtual desktop creation/switching need validation |
| System controls | Brightness, sound, media, Wi-Fi, Bluetooth, calendar, notifications where supported | Per-device capabilities and permission limitations |
| Applications | Shortcuts and AppsFolder/UWP activation, bounded icon cache, explicit-app Recent/Frequent destinations | Packaged activation, shell document lists and icons unverified on physical Windows; exact pinned membership unavailable |
| Files | List/grid/columns, vertical tabs, scoped mutation, history, details, verified safe eject action | Windows drag/drop, shell dialogs, removable hardware and edge cases need physical QA |
| Built-ins | Notes, Photos (native TIFF/ICO and optional installed HEIF codecs), Calculator (standard, scientific, offline converter and exact programmer modes), Task Manager, Disk Usage, Capture, Clipboard and inspection tools | Earlier builds tested; full feature verification incomplete |
| Tray | CP151 opt-in medium-user host and overflow | Native protocol fixtures pass; third-party apps and ordinary-user physical test pending |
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
callbacks (legacy sender identity cannot be proved; target identity is checked); physical three-finger operation and
recovery plus verified four-finger mapping; actual per-app jump-list
availability and reliable pinned membership; physical multi-display temporary
shell coordination (separate guarded experimental mode; no default activation); and real laptop regression/performance tests. Production
logon registration is a later, separately guarded stage, not a preview
requirement or a completed feature.

## CP152 audit — functional parity, not a visual clone

Reference snapshot: [WinRust f05846e](https://github.com/HuhDept/WinRust/tree/f05846e71c33d0cd3b50700245cf0372109b9af3), especially its component README and native window-management implementation. This is a pinned, reproducible comparison, not a percentage estimate. "Implemented" means source exists; "fixture" means a controlled test, not laptop acceptance.

| Reference capability | WinGo state / next acceptance criterion |
| --- | --- |
| Tray / overflow | CP151 optional ordinary-user host and real bitmap grid, native parser and pipe fixtures green. Requires actual registration, callback (left/right/double click) and recovery tests. No claim of authenticated legacy sender, elevated app compatibility, balloon or taskband parity. |
| App switching / dialogs | MRU, thumbnail switching, explicit foreground selection. CP152 preserves real same-process owned popups and pauses automatic window layout while a modal is open. Test native file pickers, browser sharing consent and app dialogs; never emulate or bypass consent. |
| Window operations / layouts | Dwindle, close/minimize/maximize/restore, reversible placement journal. CP153 adds explicit always-on-top/unpin with readback and no geometry/activation change. Remaining: missing keyboard/layout presets, window movement and independent workspace recovery. |
| Virtual desktops | OS-backed controls in supported overlay; no fake workspace state under Explorer-free mode. CP157 uses actual app cards in the temporary shell while native Windows desktops are unavailable. WinRust reference itself documents Explorer as a prerequisite for virtual-desktop switching (plugins/topbar/src/run/desktops.rs). CP160 distinguishes a one-way three-finger swipe down (never restores windows) from Win+D toggle, preserving exact earlier minimized identities while incorporating reopened/new windows. Physical gestures remain a boundary. |
| Search / Run | App/file/content search, settings/commands, calculator, Run history and bounded Tab completion. CP159 exposes the existing exclusion file from Search and applies it to local as well as global indexing and name results. Large-volume latency remains a physical comparison. |
| Top bar / notifications | Native utility controls, clock, grouped windows, recent/frequent destinations. CP164 adds optional documented shell-window flash hints for verified ordinary app HWNDs; cosmetic only, no sender-authentication claim, no callbacks or automatic foreground activation. Actual delivery requires physical retest. Remaining: third-party taskbar progress, exact taskbar pin membership and native notification parity. Microsoft documents [ITaskbarList3](https://learn.microsoft.com/en-us/windows/win32/api/shobjidl_core/nn-shobjidl_core-itaskbarlist3) for applications publishing to the system taskbar, not a supported replacement receiver. [IApplicationDocumentLists](https://learn.microsoft.com/en-us/windows/win32/api/shobjidl_core/nn-shobjidl_core-iapplicationdocumentlists) explicitly cannot enumerate pinned destinations, custom categories or tasks. Do not label Recent/Frequent as pinned or fabricate progress. |
| Files / desktop | Columns, vertical tabs, selection/copy/move, drag/drop and recycle, safe eject, navigation. CP154 provides cancellable streaming SHA-256 copy for ordinary local files with stale-selection and clipboard protection. CP155 adds an explicit numbered batch-rename preview for 2–128 ordinary files inside an opted-in editable folder; no replacement, pinned handles, preflight and best-effort reverse rollback. CP156 discovers configured WSL and OneDrive locations without starting distributions, syncing content, or scanning at shell startup; only an explicit click opens read-only browsing. Existing network namespace has server/share discovery. CP158 adds explicit right-button drop Copy/Move menu inside an editable Files folder; no mutation on release. CP165 adds explicit portable-device discovery and bounded read-only storage/folder metadata through the public Windows Portable Devices COM API. Object routes remain opaque and are checked after connection; no read/write fallback, contacts or device mutation. CP167 adds explicit single-file copy-out to a selected ordinary local folder, only for persistent identity, original valid name and known size up to 8 GiB. Exact byte count, cancellation between provider calls, pinned destination, non-replacing publish, and partial cleanup are covered by native synthetic fixtures. Physical MTP browsing/transfer and WSL/OneDrive connections remain unverified. CP168 adds explicit ordinary-user Command Prompt handoff for a selected/current local folder (fixed system executable, separate working directory, /D, no elevation or command interpolation). CP169 adds one-step Ctrl+Y redo for a successfully verified single same-volume move/rename undo (same identity and no replacement, explicit confirmation, history invalidated by new operations). CP170 adds explicit save/restore of visible desktop icon cells and a separate before-restore layout, persisted with bounded companion and existing preferences lock. Restore does not change any real files or shortcut targets and preserves unrelated preference edits; old utility windows cannot erase the saved companion. CP171 adds explicit small/medium/large desktop icon and label sizing, consistent grid/selection/drag hit geometry, and a persisted desktop-only option; medium keeps the existing visuals. CP172 adds explicit pins for an observed ordinary UNC share root, inert local metadata until explicit open, browse-only access, canonical deduplication; hidden/admin shares, unobserved paths, nested paths and sandbox access are not supported. Physical SMB discovery/open is unverified. Physical desktop/resolution testing remains required. Audit richer rename rules, external right-button OLE and full shell context menus. |
| Task manager / disk | Process tree, performance, startup, disk-usage map. Compare actual counters and scan footprint on same hardware; destructive cleanup/quarantine is not part of current staging. |
| Settings / shortcuts | Studio, system utilities and Windows Settings entry points. CP163 adds per-action default restore with conflict rollback, prohibits reserved recovery/shell chords in custom assignments, and retains actual registration readback. Accessibility, richer presets and per-display behavior still require audit; retain stock dialogs as needed. |
| Updates / recovery | CP148+ verified-build, side-by-side handoff with pinned watchdog; CP151 adds separately versioned tray protocol. Actual ordinary-user cutover and fail-open recovery remain required. No background SYSTEM updater or permanent shell registration. |
| Other built-ins | Notes, Calculator, Photos, screenshot, clipboard; Nada/Tonton and 7-Zip Portable are intentional equivalents. Do not add a second audio/video player, archive engine or recording feature. |

The previously stated scope boundary still applies to system/security changes: do not change Defender exclusions, disable services, delete bundled Windows components, or register a permanent login shell as part of this parity audit. Any eventual expansion needs a reversible design and separately authorized transition. The user's 1:1 request means functional coverage is the goal; unimplemented or physically unverified features stay explicitly marked until evidence exists.

CP155 first Windows CI rejected the prior Win32 rename primitive with invalid parameter. CP157 uses native [FILE_RENAME_INFORMATION](https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/ntifs/ns-ntifs-_file_rename_information) simple-name semantics for same-parent renames and handle-relative semantics for verified cross-parent restore. The synthetic batch rollback, Recycle restore and single-item undo fixtures are all required by CI before release.
