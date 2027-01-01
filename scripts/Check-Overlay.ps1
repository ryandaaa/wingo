# Explicit opt-in Windows runtime check. It starts WinGo Overlay, waits for
# both surfaces, then terminates ONLY the supervisor started by this script to
# exercise failure recovery. It never stops Explorer or changes Windows settings.
param(
    [string]$Exe = (Join-Path $PSScriptRoot 'WinGo.exe'),
    [int]$Monitor = 0,
    [switch]$AllMonitors
)
$ErrorActionPreference = 'Stop'
$Exe = (Resolve-Path -LiteralPath $Exe).Path
if (-not ('WinGoOverlayCheck' -as [type])) {
    Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class WinGoOverlayCheck {
    [DllImport("user32.dll")] public static extern IntPtr GetShellWindow();
    [DllImport("user32.dll")] public static extern int GetSystemMetrics(int nIndex);
    [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr FindWindow(string className,string windowName);
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr hwnd,out uint pid);
    public static uint Pid(IntPtr hwnd) {uint p=0; if(hwnd!=IntPtr.Zero)GetWindowThreadProcessId(hwnd,out p);return p;}
}
'@
}
function Get-ShellIdentity {
    $shell=[WinGoOverlayCheck]::GetShellWindow()
    $tray=[WinGoOverlayCheck]::FindWindow('Shell_TrayWnd',$null)
    [pscustomobject]@{ Shell=$shell.ToInt64();Tray=$tray.ToInt64();ShellPid=[WinGoOverlayCheck]::Pid($shell);TrayPid=[WinGoOverlayCheck]::Pid($tray) }
}
$before=Get-ShellIdentity
if ($before.Shell -eq 0 -or $before.Tray -eq 0 -or $before.ShellPid -ne $before.TrayPid) {
    throw 'Stock Explorer desktop/taskbar is unavailable. No test was started.'
}
Write-Host 'Starting WinGo Overlay for a temporary recovery test. Explorer will remain running.'
$expected=1
$launch=@('-overlay','-monitor',"$Monitor")
if ($AllMonitors) {
    $expected=[WinGoOverlayCheck]::GetSystemMetrics(80)
    if($expected -lt 1 -or $expected -gt 4){throw 'All displays check requires 1-4 active monitors'}
    $launch=@('-overlay-all')
}
$guardian=Start-Process -FilePath $Exe -ArgumentList $launch -PassThru
$start=$guardian.StartTime
$children=@()
try {
    $deadline=(Get-Date).AddSeconds(25 * $expected)
    do {
        Start-Sleep -Milliseconds 400
        $guardian.Refresh()
        if ($guardian.HasExited) { throw 'Overlay supervisor exited before both surfaces were observed.' }
        $children=@(Get-CimInstance Win32_Process -Filter "ParentProcessId=$($guardian.Id)" | Where-Object {
            $_.ExecutablePath -and [string]::Equals($_.ExecutablePath,$Exe,[StringComparison]::OrdinalIgnoreCase) -and $_.CommandLine -match '-overlay-parent '
        })
        $dock=@($children | Where-Object { $_.CommandLine -match '(?i)\s-dock\s' })
        $desk=@($children | Where-Object { $_.CommandLine -match '(?i)\s-overlay-desktop\s' })
        if ($dock.Count -eq $expected -and $desk.Count -eq $expected) {break}
    } while ((Get-Date) -lt $deadline)
    if ($dock.Count -ne $expected -or $desk.Count -ne $expected) { throw 'Expected owned overlay processes not observed.' }
    Start-Sleep -Seconds 3
    $active=Get-ShellIdentity
    if ($active.Shell -ne $before.Shell -or $active.Tray -ne $before.Tray -or $active.ShellPid -ne $before.ShellPid) {throw 'Windows shell identity changed during test.'}
    Write-Host "PASS: $($expected*2) WinGo overlay processes observed; Explorer desktop and taskbar identity unchanged."
    # Only the supervisor object that this script started, with exact start identity.
    $guardian.Refresh()
    if (-not $guardian.HasExited -and $guardian.StartTime -eq $start) { $guardian.Kill(); $guardian.WaitForExit() }
    $deadline=(Get-Date).AddSeconds(7)
    do {
        Start-Sleep -Milliseconds 250
        $remaining=@($children | Where-Object {
            $p=Get-CimInstance Win32_Process -Filter "ProcessId=$($_.ProcessId)" -ErrorAction SilentlyContinue
            $p -and $p.CreationDate -eq $_.CreationDate -and $p.ExecutablePath -eq $_.ExecutablePath
        })
    } while ($remaining.Count -gt 0 -and (Get-Date) -lt $deadline)
    if ($remaining.Count -gt 0) {throw 'A WinGo overlay child did not exit after supervisor death. Use its Return to Windows control.'}
    $after=Get-ShellIdentity
    if ($after.Shell -ne $before.Shell -or $after.Tray -ne $before.Tray -or $after.ShellPid -ne $before.ShellPid) {throw 'Windows shell identity changed.'}
    Write-Host 'PASS: supervisor death closed all owned surfaces; same stock Windows shell is still running.'
} finally {
    $guardian.Refresh()
    if (-not $guardian.HasExited -and $guardian.StartTime -eq $start) {
        $guardian.Kill()
        $guardian.WaitForExit()
    }
}
