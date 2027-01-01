# Measure WinGo on Windows

This tool only reads process/system counters and creates local CSV and text reports. It never starts/stops WinGo, Explorer, or any other application; never changes system settings, registry, power plan or services; requires no admin account and uses no network. It records no file paths, usernames, window titles, app command lines, or process IDs.

## Quick comparison

Place `Measure-WinGo.exe` and `Measure WinGo.cmd` next to the actual `WinGo.exe` in an extracted preview folder. Use normal user rights, not administrator.

1. In restored stock Windows (no WinGo running), double click **Measure WinGo.cmd** and select **S**. Leave the laptop idle; the tool waits 30 seconds and measures 60 seconds.
2. Start WinGo's existing temporary Mode Brutal as usual, wait until Explorer is absent, then run the same command and choose **B**. Do not change other apps. Keep the same screen, DPI, brightness, wallpaper and plugged-in/power-plan condition.
3. Optional separate third run: in Overlay, choose **O**. Don't treat Overlay as a replacement comparison because Explorer still runs there.
4. Compare the two newly created folders `WinGo-measure-stock-...` and `WinGo-measure-brutal-...`; share only the reports you choose.

Each run writes `samples.csv` and `report.txt`. Repeat on the same hardware with a more rigorous 2-minute sample, three trials per mode:
 
    Measure-WinGo.exe -mode stock -duration 120 -reps 3
    Measure-WinGo.exe -mode brutal -duration 120 -reps 3

Optional flags `-warmup`, `-interval`, `-out`, and `-wingo` are available; `-wingo` is only needed if WinGo.exe is elsewhere or renamed. Repetitions are sequential and warm up afresh. For a separate activity trial, repeat the same actions at the same times (Start, app switching, Files navigation) in both modes. No automated input or window manipulation is performed.

## How to read the result

- **WinGo**: all same-session processes running the exact specified executable, including supervisor/watchdog/helper instances, not unrelated processes merely sharing its basename. **Explorer**: all same-session copies from Windows' own Explorer binary. Open File Explorer windows can affect its numbers, so keep them closed for idle runs.
- **DWM**, **StartMenuExperienceHost**, **ShellExperienceHost**, **SearchHost**, and **TextInputHost** are counted separately. They may remain present in both modes. They are not automatically attributed to WinGo.
- CPU is a delta in process user + kernel time divided by measured elapsed time and all active logical processors. On a 4-thread laptop, one completely occupied logical CPU is 25%. System CPU comes from GetSystemTimes (whole computer; on machines with more than 64 logical processors it represents the caller's processor group).
- Memory reports three distinct counters: private commit (PrivateUsage, the committed bytes; existing CSV column private_MiB), full working set (resident bytes including shared pages), and private working set (PrivateWorkingSetSize from documented PROCESS_MEMORY_COUNTERS_EX2 on supported Windows). The private working set is the closest of these to per-process resident RAM exclusive of shared pages. Do not sum full working sets as unique RAM. On older Windows or incomplete coverage the private-working-set field is blank, not a fallback estimate.
- All summaries are median / nearest-rank p95 / mean. Unknown measurements remain blank in CSV, not zero; report shows valid sample count. CPU delta is omitted when process identities churn or coverage is uncertain. A process born and ended between snapshots can be missed; samples are not tracing. The process count is verified processes. Unverified same-name candidates are recorded separately. No estimated CPU is substituted.
- Mode is a label you select, not automatic proof. Verify WinGo and Explorer process counts in the output. Exact matching avoids silently including another product with the same process name; installed app helpers with a different executable are not automatically attributed.
- This measures shell process cost, not FPS, input latency, boot speed or power consumption. Whole-system CPU includes background services and this tool. Do not infer the full shell's relative performance solely from process totals.

## Build

Windows x64 console executable from WinGo's pinned Go toolchain:

    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o dist/Measure-WinGo.exe ./cmd/measure-wingo

Portable aggregate statistics and process lifetime tests:

    go test ./cmd/measure-wingo

Copy `dist/Measure-WinGo.exe`, `scripts/Measure WinGo.cmd` and this guide into an extracted WinGo release. The command and reports are not part of WinGo's UI or recovery. The Windows build has been cross-compiled; live Windows counter collection hasn't yet been physically tested.
