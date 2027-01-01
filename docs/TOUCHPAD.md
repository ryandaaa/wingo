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
