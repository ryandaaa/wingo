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
    $p = Start-Process -FilePath (Join-Path $PWD 'dist/WinGo.exe') -ArgumentList "-$mode","-sandbox" -PassThru
    if (!$p.WaitForExit(30000)) { $p.Kill(); throw "Native $mode smoke timed out" }
    if ($p.ExitCode -ne 0) { throw "Native $mode smoke failed" }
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
