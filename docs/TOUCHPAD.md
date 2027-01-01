# Precision touchpad integration (in progress)

Desired shell gestures: three-finger horizontal app switching, three-finger up workspace overview, three-finger down show desktop, four-finger horizontal workspace switching. Ordinary preview modes do not enable these gestures. An optional experimental three-finger mode is described below; four-finger takeover remains disabled.

The dormant implementation separates the layers:
- A pure explicit-plan contact gesture state machine, with physical millimetre thresholds, stable contact identities, conservative release/cancellation, and no actions when its plan is disabled.
- Bounded Windows AMD64 Raw Input/HID packet and device descriptor validation for the digitizer/touchpad collection only.
- Native HID input capability and contact-field decoding, with physical-unit conversion, confidence and genuine tip state, and complete same-scan hybrid/parallel frame assembly. Reject incomplete/unknown reports and never infer a release from missing data.

Hardware validation is still required. Windows' TouchpadGesturesController routes global swipes to controllers in the foreground process, not a background shell. Raw Input lets a shell observe appropriate HID reports, but observation alone does not prevent the OS's own gesture handler from firing as well. WinRust's temporary three-finger settings lease is a behavioral reference, not a universal supported contract. Four-finger settings and shell integration need further build-specific validation.

Before activating anything: explicit opt-in, identify supported Windows/device, verify the exact gesture mapping, preserve original value existence/type/data in a durable protected recovery record, verify the OS handler's state, and restore only verified session-owned changes on exit/crash. If validation fails do not capture or act on input. Ordinary shell modes do not register for raw input or activate gesture actions. The separate, explicitly run diagnostic below observes the precision touchpad only for a bounded time; it does not change settings, dispatch gestures, or stop Explorer. No contact positions, report data or device identifiers are persisted. Two-finger gestures remain untouched.

References:
- [Microsoft: TouchpadGesturesController](https://learn.microsoft.com/en-us/windows/win32/input-precisiontouchpad/touchpadgesturescontroller)
- [Microsoft: Raw Input Overview](https://learn.microsoft.com/en-us/windows/win32/inputdev/about-raw-input)
- [Microsoft: Windows Precision Touchpad Collection](https://learn.microsoft.com/en-us/windows-hardware/design/component-guidelines/touchpad-windows-precision-touchpad-collection)
- [Microsoft: Report level usages and hybrid reporting](https://learn.microsoft.com/en-us/windows-hardware/design/component-guidelines/touchpad-buttons-report-level-usages)
- [Microsoft: HID value capability arrays](https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/hidpi/ns-hidpi-_hidp_value_caps)

## Optional physical diagnostic

Build (or use the CI artifact) and run as a normal Windows user from PowerShell:

```powershell
go build -buildvcs=false -trimpath -ldflags "-s -w" -o Check-WinGo-Touchpad.exe ./cmd/check-touchpad
.\Check-WinGo-Touchpad.exe -seconds 20
```

While it observes, repeat three-finger left/right/up/down and four-finger left/right, lifting all fingers between swipes. Standard Windows gestures remain enabled, so they may act as usual. This separate process registers only the Digitizer/Touchpad collection and unregisters on exit; it counts recognized events without performing them. The report has only aggregate counts and descriptor success, no contact position, device identifier, keyboard/mouse, personal filename, or persisted log. Run outside a RAM benchmark. A zero count cannot establish lack of hardware support.

## Recovery foundation

A separate, fixed-scope three-finger session lease is used only by the experimental opt-in mode. It snapshots the original five per-user DWORD values, including absent values, in a durable recovery record before writing, verifies the journal, applies only the supported custom/no-action settings, checks each write, and restores after complete or partial transactions. If the user changes a setting externally, recovery preserves that different value rather than blindly overwriting it. Recovery retains the record if verification fails.

The cache interface is private and used only for the known Windows 11 build 26100 mapping documented as a tested reference in WinRust; any other build or cache mismatch refuses takeover. A bounded same-executable helper checks the cache before the lease, refreshes/verifies it after, and is terminated on timeout, so private COM cannot hold the registry owner's recovery loop indefinitely. The helper cannot write registry settings. Actual cache behavior on the physical machine is not yet proven. Four-finger and two-finger settings are not modified.

The standalone modes `-check-touchpad-settings` and `-restore-touchpad-settings` query or restore an existing exact journal as the normal user. Recovery is not an installer or permanent setting change. Experimental shell activation requires an explicitly opted-in verified session and independent recovery watchdog, plus a physical raw-input diagnostic.

For the strict preflight run, use `-require-three` with the updated diagnostic. It reports failure unless left/right/up/down are recognized from one verified device, and both horizontal gestures end in a valid release. Canceled or invalid input cannot satisfy the release requirement; evidence resets on device change. This verifies input recognition only, not the Windows settings cache or actual shell action. No four-finger setting is leased, and ordinary shell startup remains unchanged.

Recovery is two-phase: registry values are restored first, then the Windows touchpad cache is refreshed and verified. If Explorer is missing, cache verification fails or the values change in the meantime, the recovery record remains. Restart Explorer if necessary, then run Restore WinGo gestures.cmd again. A new lease refuses to start while that record is pending. This prevents a misleading "recovered" state when only the registry, not the live session, was restored.


## Experimental three-finger mode (CP113)

On an AMD64 Windows 11 build 26100, the separate `WinGo.exe -brutal-guarded -gestures` launch path adds three-finger gestures to temporary Mode Brutal. Do not use it for a RAM benchmark or normal daily use until it passes physical testing. Save work and close Explorer file operations first.

After separate consent, the read-only 25-second test requires all four three-finger swipe directions and valid horizontal release from a single verified device. If this fails, the session does not change settings or stop Explorer. The Dock must register the precision-touchpad-only Raw Input collection before the independent watchdog attempts a temporary settings lease. The watchdog validates the known cache mapping, journals the original values and verifies the applied no-action mapping. Only after a successful transition to Brutal and a live lease may the Dock dispatch the three-finger actions.

- Left/right: step the existing window switcher; valid release commits.
- Up: workspace overview.
- Down: show desktop.
- Two- and four-finger settings and actions are unchanged.

Device removal/change, repeated invalid input, or loss of the independent lease cancels the experimental session. Recovery revokes dispatch, restores the original registry values before Explorer recovery, and confirms the live cache afterward before clearing the journal. A failed verification retains the backup. If necessary, return to Windows and run `Restore WinGo gestures.cmd` as the normal user. Ordinary Mode Brutal and Overlay do not run this path. Windows CI tests the dispatch gate with disposable events; it neither activates actual HID input nor changes Windows settings. Physical cache suppression, gesture delivery without duplicates, and restoration remain unverified.
