param(
    [switch]$NativeFiles,
    [switch]$NativeDevices
)
if ($NativeFiles) { $env:WINGO_TEST_NATIVE_FILES = '1' }
if ($NativeDevices) { $env:WINGO_TEST_NATIVE_DEVICES = '1' }
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)
go test ./...
if ($LASTEXITCODE -ne 0) { throw 'Go tests failed' }
New-Item -ItemType Directory -Force dist | Out-Null
go build -buildvcs=false -trimpath -ldflags '-s -w -H windowsgui' -o dist/WinGo.exe ./cmd/wingo
if ($LASTEXITCODE -ne 0) { throw 'Build failed' }
# Build only; a physical touchpad and an explicit human test are required.
go build -buildvcs=false -trimpath -ldflags '-s -w' -o dist/Check-WinGo-Touchpad.exe ./cmd/check-touchpad
if ($LASTEXITCODE -ne 0) { throw 'Touchpad diagnostic build failed' }
# Package the exact benchmark built by this Windows CI run.
go build -buildvcs=false -trimpath -ldflags '-s -w' -o dist/Measure-WinGo.exe ./cmd/measure-wingo
if ($LASTEXITCODE -ne 0) { throw 'Performance diagnostic build failed' }
if ($env:GITHUB_ACTIONS -eq 'true') {
    $stageProbeOut=Join-Path $PWD 'dist/staging-probe.txt'
    $stageProbeProcess=Start-Process -FilePath (Join-Path $PWD 'dist/WinGo.exe') -ArgumentList '-staging-probe' -PassThru -RedirectStandardOutput $stageProbeOut
    if (!$stageProbeProcess.WaitForExit(5000) -or $stageProbeProcess.ExitCode -ne 0 -or (Get-Content $stageProbeOut -Raw).Trim() -ne 'WINGO_STAGING_PROTOCOL=1') { throw 'Staging probe failed' }
    $trayProbeOut=Join-Path $PWD 'dist/staging-tray-probe.txt'
    $trayProbeProcess=Start-Process -FilePath (Join-Path $PWD 'dist/WinGo.exe') -ArgumentList '-staging-tray-probe' -PassThru -RedirectStandardOutput $trayProbeOut
    if (!$trayProbeProcess.WaitForExit(5000) -or $trayProbeProcess.ExitCode -ne 0 -or (Get-Content $trayProbeOut -Raw).Trim() -ne 'WINGO_STAGING_TRAY_PROTOCOL=1') { throw 'Staging tray probe failed' }
    go test -v -count=1 -timeout 20s ./internal/native -run '^TestLegacyTray(NativeCopyDataFixture|PipeKernelIdentityFixture|SnapshotValidatesBoundedBitmapAndHost)$'
    if ($LASTEXITCODE -ne 0) { throw 'Tray transport fixture failed' }
    $previousNativeFiles = $env:WINGO_TEST_NATIVE_FILES
    $env:WINGO_TEST_NATIVE_FILES = '1'
    try {
        go test -v -count=1 -timeout 25s ./internal/native -run '^Test(RecycleRestoreHandleSandbox|LiveUndoTemporaryRename|LiveUndoTemporaryMoveRedo|BatchRenameNativePreviewNoOverwriteAndRollback|PortableCopyNativeNoOverwriteAndPartialCleanup)$'
        if ($LASTEXITCODE -ne 0) { throw 'Native non-replacement rename fixture failed' }
    } finally {
        $env:WINGO_TEST_NATIVE_FILES = $previousNativeFiles
    }

    $captionOut=Join-Path $PWD 'dist/caption-diagnostic-smoke.txt'
    & (Join-Path $PSScriptRoot 'Check-Caption.ps1') -SampleCount 1 -IntervalMs 0 -OutputFile $captionOut
    if (!(Test-Path $captionOut) -or @(Get-Content $captionOut).Count -lt 2) { throw 'Caption diagnostic smoke failed' }
    $measurementOut = Join-Path $PWD 'dist/measure-smoke'
    New-Item -ItemType Directory -Force $measurementOut | Out-Null
    & (Join-Path $PWD 'dist/Measure-WinGo.exe') -mode stock -warmup 0 -duration 1 -interval 1 -reps 1 -wingo (Join-Path $PWD 'dist/WinGo.exe') -out $measurementOut
    if ($LASTEXITCODE -ne 0) { throw 'Measurement smoke failed' }
    $measureDir = @(Get-ChildItem -Directory $measurementOut)
    if ($measureDir.Count -ne 1) { throw 'Measurement smoke missing report directory' }
    $rows = @(Import-Csv (Join-Path $measureDir[0].FullName 'samples.csv'))
    if ($rows.Count -ne 8 -or !($rows[0].PSObject.Properties.Name -contains 'private_working_set_MiB') -or !(Test-Path (Join-Path $measureDir[0].FullName 'report.txt'))) {
        throw 'Measurement smoke CSV or report invalid'
    }
    go test -v -count=1 -timeout 20s ./internal/native -run '^TestFilesFullscreenNativeRoundTrip$'
    if ($LASTEXITCODE -ne 0) { throw 'Files fullscreen geometry round trip failed' }
    # Read-only storage mapping; no eject/removal test is run on CI disks.
    go test -v ./internal/native -run '^TestReadOnlyRemovableInventoryNative$'
    if ($LASTEXITCODE -ne 0) { throw 'Read-only storage mapping smoke failed' }
    go test -v -count=1 -timeout 50s ./internal/native -run '^TestNativeStagingOrdinaryTokenFixture$'
    if ($LASTEXITCODE -ne 0) { throw 'Staging ordinary-token fixture failed' }
    go test -v -count=1 -timeout 25s ./internal/native -run '^TestNativeShellSurface(ExitBarrier|VerifiesDisposableChild)$'
    if ($LASTEXITCODE -ne 0) { throw 'Owned surface exit barrier verification failed' }
}

foreach ($backend in @('auto','gdi')) {
    $env:WINGO_SMOKE_DIR = (Join-Path $PWD "dist/smoke-$backend")
    if ($backend -eq 'gdi') { $env:WINGO_GDI = '1' } else { Remove-Item Env:WINGO_GDI -ErrorAction SilentlyContinue }
    $p = Start-Process -FilePath (Join-Path $PWD 'dist/WinGo.exe') -ArgumentList '-sandbox' -PassThru
    if (!$p.WaitForExit(30000)) { $p.Kill(); throw "Native smoke timed out: $backend" }
    if ($p.ExitCode -ne 0) { throw "Native smoke failed: $backend" }
    $result = Get-Content (Join-Path $env:WINGO_SMOKE_DIR 'smoke.json') | ConvertFrom-Json
    if ($result.Count -ne 8) { throw 'Missing render states' }
    if ($result | Where-Object { $_.Targets -lt 10 -or $_.Width -lt 300 }) { throw 'Invalid scene' }
    $result | Format-Table
}
Remove-Item Env:WINGO_GDI,Env:WINGO_SMOKE_DIR -ErrorAction SilentlyContinue
foreach ($mode in @('files','studio','dock','calc','photos','notes','archives','capture','clipboard')) {
    $env:WINGO_SMOKE_DIR = (Join-Path $PWD "dist/smoke-$mode")
    $errLog = Join-Path $PWD "dist/smoke-$mode-stderr.txt"
    $outLog = Join-Path $PWD "dist/smoke-$mode-stdout.txt"
    $p = Start-Process -FilePath (Join-Path $PWD 'dist/WinGo.exe') -ArgumentList "-$mode","-sandbox" -RedirectStandardError $errLog -RedirectStandardOutput $outLog -PassThru
    if (!$p.WaitForExit(30000)) { $p.Kill(); throw "Native $mode smoke timed out" }
    if ($p.ExitCode -ne 0) { Get-Content $errLog,$outLog -ErrorAction SilentlyContinue; throw "Native $mode smoke failed (exit $($p.ExitCode))" }
    $result = @(Get-Content (Join-Path $env:WINGO_SMOKE_DIR 'smoke.json') | ConvertFrom-Json)
    if ($result.Count -lt 1) { throw "Missing $mode output" }
    if ($mode -eq 'dock' -and ($result | Where-Object { $_.Backend -ne 'Layered Win32' -or !$_.TransparentHitsOK })) {
        throw 'Dock layered-window alpha/hit test failed'
    }
    $result | Format-Table
}
Remove-Item Env:WINGO_SMOKE_DIR -ErrorAction SilentlyContinue


# Optional native HWND interaction smoke. No real device/clipboard mutation.
$env:WINGO_SMOKE_INTERACTION = '1'
foreach ($mode in @('dock','files','preview')) {
    $env:WINGO_SMOKE_DIR = (Join-Path $PWD "dist/interaction-$mode")
    $args = @("-sandbox")
    if ($mode -ne 'preview') { $args = @("-$mode","-sandbox") }
    $p = Start-Process -FilePath (Join-Path $PWD 'dist/WinGo.exe') -ArgumentList $args -PassThru
    if (!$p.WaitForExit(45000)) { $p.Kill(); throw "Native $mode interaction timed out" }
    $report = Join-Path $env:WINGO_SMOKE_DIR 'interaction.json'
    if (!(Test-Path $report)) { throw "Native $mode interaction report missing (exit $($p.ExitCode))" }
    $result = @(Get-Content $report | ConvertFrom-Json)
    $result | Format-Table
    if ($p.ExitCode -ne 0 -or $result.Count -lt 3 -or ($result | Where-Object { !$_.Passed })) { throw "Native $mode interaction assertions failed (exit $($p.ExitCode))" }
}
Remove-Item Env:WINGO_SMOKE_DIR,Env:WINGO_SMOKE_INTERACTION -ErrorAction SilentlyContinue

Remove-Item Env:WINGO_TEST_NATIVE_FILES,Env:WINGO_TEST_NATIVE_DEVICES -ErrorAction SilentlyContinue
