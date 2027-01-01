# Development checkpoints

The initial public source is an experimental Windows x64 snapshot. Public documentation describes the tested behavior without treating renderer fixtures as physical Windows screenshots.

- Preview 6: native Win32 shell modes, safe overlay, explicit temporary Mode Brutal, independent watchdog and recovery. GNOME-inspired thin top bar, Dwindle, Start and switcher, system controls, native apps.
- CP88: final UI baseline for daily testing, native Windows title bars, numbered vertical Files tabs, responsive columns, lower-case app branding, performance measurement tool and production readiness checklist.
- CP89: read-only ordered virtual desktop metadata, bare Win+Tab overview, real AppsFolder enumeration and validated UWP activation. Dormant third-party tray adapter; no live registration.
- CP90: packaged app icon retrieval from AppsFolder on the bounded asynchronous icon worker, with existing fallback.

Validation of CP90: 347 portable tests, Go vet, Windows x64 cross-build, Windows native test compilation, and Windows vet excluding the known native ABI pointer analyzer succeeded. Actual Windows behavior of CP89/90, real hardware performance, tray interop, precision touchpad gestures and production logon remain unverified/incomplete. Earlier Windows testing does not make this a production release.

[Measure WinGo](docs/PERFORMANCE-MEASUREMENT.md) | [Production gate](docs/PRODUCTION-GATE.md) | [Core parity status](PARITY.md)

- CP91 compatibility fix: the first Windows CI exposed nine tests failing when the temporary workspace uses a DOS short path such as RUNNER~1. Preview file transactions now preserve root-relative path spelling while validating the canonical target; scoped edit planning and Shell handoff recognize verified long/short aliases without allowing linked-parent escapes or treating unrelated hardlinks as aliases. Added regression tests for genuine DOS aliases (when supported) and linked-parent refusal. Portable tests, vet, Windows model/native test cross-compilation, Windows vet (native ABI pointer analyzer excluded) and Windows x64 GUI build passed locally. Actual Windows-run result is pending.
- CP92 native smoke correction: CP91's actual Windows run passed every Go package, Direct2D/GDI preview smoke, app surfaces and dock interaction; Files interaction attempted sidebar resize before the expand animation settled. The smoke now asserts both completed transitions with a bounded wait, then exercises the real resize grip. It still fails if animation never settles or location/grip/resize behavior is wrong; no assertion removed. Failure reports now print even if the process exits nonzero. Windows x64 build and native test cross-compilation pass locally; new native run pending.
