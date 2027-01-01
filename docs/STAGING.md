# WinGo temporary staging
Staging is a single-display guarded temporary session, not a production login shell. The original normal-user executable remains the stable supervisor and recovery watcher; the existing elevated worker manages only the previously consented exact AutoRestartShell lease. No logon shell, service, startup or account registration changes.

## Starting
Return to Windows once from an older preview and verify recovery. Close existing WinGo windows. Extract the staging package into the existing portable folder, preserving recovery scripts and 7-Zip Portable. Launch Start WinGo Staging.cmd (or the separately verified experimental three-finger launcher). Normal Explorer and exact recovery readiness are required before the initial temporary stop.

## Hot updates
Do not overwrite the root WinGo.exe during staging. For a subsequent compatible hotfix: extract its WinGo.exe and SHA256SUMS.txt into Staging-Incoming in the same folder; run Apply Staging Update.cmd deliberately. The candidate is checked, copied to an immutable hash-named sibling executable, rehashed and probed for a matching staging protocol. No automatic download. The pinned supervisor and independent watchdog remain alive. The watchdog acknowledges the next exact generation, only that generation stop event retires the old dock/desktop, and successor process identities and readiness are verified before commit. Ordinary utility windows and external apps survive. There can be a brief gap without desktop/top bar.
Use Restart Staging Shell.cmd to test a same-build handoff before relying on hot updates. Reveal the top bar with Win+F11 before handoff. A failed or timed-out transaction invokes the existing fail-open Windows recovery; it does not repeatedly stop Explorer or automatically retry an uncertain executable.

## Limits
Single display only; no permanent login-shell registration. Supervisor/recovery protocol upgrades, non-executable companion changes, and unverified newer protocol versions still require a deliberate full restart. Versioned executable files are left intact rather than deleted while utilities might still use them. Native unit/fixture tests cannot establish physical desktop handoff under the actual laptop's shell restrictions. Run an explicit guarded physical test and keep emergency recovery.
Third-party native system tray and virtual desktop control without Explorer remain unproven. Screen sharing uses the browser's native consent picker; Check-Screen-Share.html is a local, user-controlled test that immediately stops all capture tracks and sends nothing.
