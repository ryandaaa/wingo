# Opt-in fixture-only WinGo interaction smoke. Close existing WinGo windows first.
# No Explorer termination, device setting, real-file action, clipboard write,
# global input injection, or preference changes. The test opens sample windows.
param([switch]$Render)
$ErrorActionPreference = 'Stop'
$exe = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot 'WinGo.exe')).Path
$expected = ((Get-Content -LiteralPath (Join-Path $PSScriptRoot 'SHA256SUMS.txt') -TotalCount 1) -split '\s+')[0]
$actual = (Get-FileHash -LiteralPath $exe -Algorithm SHA256).Hash.ToLowerInvariant()
if ($actual -ne $expected) { throw 'WinGo.exe checksum mismatch. Extract a fresh ZIP.' }
if (Get-Process -Name 'WinGo' -ErrorAction SilentlyContinue) {
    throw 'Close all WinGo windows / Return to Windows before this check.'
}
$folder = Join-Path ([IO.Path]::GetTempPath()) ('WinGo-UI-' + [Guid]::NewGuid().ToString('N'))
[void](New-Item -ItemType Directory -Path $folder)
Write-Host "Local results: $folder"
Write-Host 'Sample UI windows will open and close. Please do not interact with them.'
$results = @()
function Invoke-Fixture([string]$Name, [string]$Flags, [bool]$Interaction, [int]$ExpectedScreens) {
    $dir = Join-Path $folder $Name
    [void](New-Item -ItemType Directory -Path $dir)
    $start = New-Object System.Diagnostics.ProcessStartInfo
    $start.FileName = $exe
    $start.WorkingDirectory = $PSScriptRoot
    $start.Arguments = ("-sandbox " + $Flags).Trim()
    $start.UseShellExecute = $false
    $start.EnvironmentVariables['WINGO_SMOKE_DIR'] = $dir
    $start.EnvironmentVariables.Remove('WINGO_GDI')
    $start.EnvironmentVariables.Remove('WINGO_SMOKE_INTERACTION')
    if ($Interaction) { $start.EnvironmentVariables['WINGO_SMOKE_INTERACTION'] = '1' }
    $p = [System.Diagnostics.Process]::Start($start)
    if ($null -eq $p) { throw "$Name process was not created." }
    try {
        if (!$p.WaitForExit(60000)) {
            # Only the exact Process handle created by this invocation.
            if (!$p.HasExited) { $p.Kill(); $p.WaitForExit() }
            throw "$Name timed out"
        }
        $file = if ($Interaction) { 'interaction.json' } else { 'smoke.json' }
        $path = Join-Path $dir $file
        if (!(Test-Path -LiteralPath $path -PathType Leaf)) { throw "$Name did not produce a result (exit $($p.ExitCode))." }
        $rows = @(Get-Content -LiteralPath $path -Raw | ConvertFrom-Json)
        if ($Interaction) {
            $failed = @($rows | Where-Object { $_.Passed -ne $true -or !$_.Check })
            if ($rows.Count -lt 3 -or $failed.Count -gt 0 -or $p.ExitCode -ne 0) {
                throw "$Name failed. See $path"
            }
        } else {
            $bad = @($rows | Where-Object { $_.Width -lt 300 -or $_.Height -lt 200 -or $_.Targets -lt 1 -or !$_.Backend })
            if ($rows.Count -ne $ExpectedScreens -or $bad.Count -gt 0 -or $p.ExitCode -ne 0) {
                throw "$Name failed. See $path"
            }
            $pngs = @(Get-ChildItem -LiteralPath $dir -Filter '*.png' -File)
            if ($pngs.Count -ne $ExpectedScreens) { throw "$Name has missing renders." }
            if ($Name -eq 'render-dock' -and @($rows | Where-Object { $_.Backend -ne 'Layered Win32' -or $_.TransparentHitsOK -ne $true }).Count -gt 0) {
                throw 'Dock alpha hit test failed.'
            }
        }
        Write-Host "PASS $Name ($($rows.Count) checks)"
        [pscustomobject]@{Name=$Name;Passed=$true;Count=$rows.Count;Result=$file}
    } finally { $p.Dispose() }
}
try {
    foreach ($case in @(@('desktop',''),@('files','-files'),@('dock','-dock'))) {
        $results += Invoke-Fixture "interaction-$($case[0])" $case[1] $true 0
    }
    if ($Render) {
        foreach ($case in @(@('preview','',8),@('dock','-dock',5),@('files','-files',3),@('studio','-studio',1),@('tasks','-tasks',1),@('notes','-notes',1),@('calc','-calc',1),@('photos','-photos',1))) {
            $results += Invoke-Fixture "render-$($case[0])" $case[1] $false $case[2]
        }
    }
    Write-Host 'PASS: WinGo fixture window interaction checks. Real hardware and files still need manual testing.'
} catch {
    $results += [pscustomobject]@{Name='failed';Passed=$false;Error=$_.Exception.Message}
    throw
} finally {
    ConvertTo-Json -InputObject @($results) -Depth 5 | Set-Content -LiteralPath (Join-Path $folder 'summary.json') -Encoding UTF8
    Write-Host "Report: $folder\summary.json"
}
