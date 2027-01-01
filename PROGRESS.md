# Development checkpoints

The initial public source is an experimental Windows x64 snapshot. Public documentation describes the tested behavior without treating renderer fixtures as physical Windows screenshots.

- Preview 6: native Win32 shell modes, safe overlay, explicit temporary Mode Brutal, independent watchdog and recovery. GNOME-inspired thin top bar, Dwindle, Start and switcher, system controls, native apps.
- CP88: final UI baseline for daily testing, native Windows title bars, numbered vertical Files tabs, responsive columns, lower-case app branding, performance measurement tool and production readiness checklist.
- CP89: read-only ordered virtual desktop metadata, bare Win+Tab overview, real AppsFolder enumeration and validated UWP activation. Dormant third-party tray adapter; no live registration.
- CP90: packaged app icon retrieval from AppsFolder on the bounded asynchronous icon worker, with existing fallback.

Validation of CP90: 347 portable tests, Go vet, Windows x64 cross-build, Windows native test compilation, and Windows vet excluding the known native ABI pointer analyzer succeeded. Actual Windows behavior of CP89/90, real hardware performance, tray interop, precision touchpad gestures and production logon remain unverified/incomplete. Earlier Windows testing does not make this a production release.

[Measure WinGo](docs/PERFORMANCE-MEASUREMENT.md) | [Production gate](docs/PRODUCTION-GATE.md) | [Core parity status](PARITY.md)
