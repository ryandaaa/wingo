# Precision touchpad integration (in progress)

Desired shell gestures: three-finger horizontal app switching, three-finger up workspace overview, three-finger down show desktop, four-finger horizontal workspace switching. These are not enabled in the preview.

The dormant implementation separates the layers:
- A pure explicit-plan contact gesture state machine, with physical millimetre thresholds, stable contact identities, conservative release/cancellation, and no actions when its plan is disabled.
- Bounded Windows AMD64 Raw Input/HID packet and device descriptor validation for the digitizer/touchpad collection only.
- Native HID input capability and contact-field decoding, with physical-unit conversion, confidence and genuine tip state, and complete same-scan hybrid/parallel frame assembly. Reject incomplete/unknown reports and never infer a release from missing data.

Hardware validation is still required. Windows' TouchpadGesturesController routes global swipes to controllers in the foreground process, not a background shell. Raw Input lets a shell observe appropriate HID reports, but observation alone does not prevent the OS's own gesture handler from firing as well. WinRust's temporary three-finger settings lease is a behavioral reference, not a universal supported contract. Four-finger settings and shell integration need further build-specific validation.

Before activating anything: explicit opt-in, identify supported Windows/device, verify the exact gesture mapping, preserve original value existence/type/data in a durable protected recovery record, verify the OS handler's state, and restore only verified session-owned changes on exit/crash. If validation fails do not capture or act on input. The shell does not register for raw input or activate gesture actions in these checkpoints. The separate, explicitly run diagnostic below observes the precision touchpad only for a bounded time; it does not change settings, dispatch gestures, or stop Explorer. No contact positions, report data or device identifiers are persisted. Two-finger gestures remain untouched.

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

A separate, fixed-scope three-finger session lease has been implemented but is not enabled by the shell. It snapshots the original five per-user DWORD values, including absent values, in a durable recovery record before writing, verifies the journal, applies only the supported custom/no-action settings, checks each write, and restores after complete or partial transactions. If the user changes a setting externally, recovery preserves that different value rather than blindly overwriting it. Recovery retains the record if verification fails.

The cache interface is private and used only for the known Windows 11 build 26100 mapping documented as a tested reference in WinRust; any other build or cache mismatch refuses takeover. A bounded same-executable helper checks the cache before the lease, refreshes/verifies it after, and is terminated on timeout, so private COM cannot hold the registry owner's recovery loop indefinitely. The helper cannot write registry settings. Actual cache behavior on the physical machine is not yet proven. Four-finger and two-finger settings are not modified.

The standalone modes `-check-touchpad-settings` and `-restore-touchpad-settings` query or restore an existing exact journal as the normal user. Recovery is not an installer or permanent setting change. Future shell activation requires an explicitly opted-in verified session and independent recovery watchdog, plus a physical raw-input diagnostic.

For the strict preflight run, use `-require-three` with the updated diagnostic. It reports failure unless left/right/up/down are recognized from one verified device, and both horizontal gestures end in a valid release. Canceled or invalid input cannot satisfy the release requirement; evidence resets on device change. This verifies input recognition only, not the Windows settings cache or actual shell action. No four-finger setting is leased, and ordinary shell startup remains unchanged.

Recovery is two-phase: registry values are restored first, then the Windows touchpad cache is refreshed and verified. If Explorer is missing, cache verification fails or the values change in the meantime, the recovery record remains. Restart Explorer if necessary, then run Restore WinGo gestures.cmd again. A new lease refuses to start while that record is pending. This prevents a misleading "recovered" state when only the registry, not the live session, was restored.
