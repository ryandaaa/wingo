# Read-only checklist. This script never enables a Windows feature or changes shell/registry settings.
$ErrorActionPreference = 'Stop'
Write-Host 'WinGo production readiness (read-only)' -ForegroundColor Cyan
try {
  $os = Get-CimInstance -ClassName Win32_OperatingSystem -Property Caption,BuildNumber
  Write-Host ("Windows: {0}; build {1}" -f $os.Caption,$os.BuildNumber)
} catch { Write-Host 'Windows edition check unavailable' }
try {
  $key = Get-Item 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon'
  $value = $key.GetValue('Shell',$null,[Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
  Write-Host ("Winlogon shell: {0}" -f $(if ($value -eq 'explorer.exe') {'stock Explorer'} elseif ($null -eq $value) {'absent; verify before production'} else {'non-stock; do not overwrite'}))
  $auto = $key.GetValue('AutoRestartShell',$null)
  Write-Host ("AutoRestartShell: {0}" -f $(if ($null -eq $auto) {'absent'} else {$auto}))
} catch { Write-Host 'Winlogon read unavailable; do not install' }
try {
  $ns = 'root\standardcimv2\embedded'
  $cls = Get-CimClass -Namespace $ns -ClassName WESL_UserSetting
  if ($null -ne $cls) {
    Write-Host 'Shell Launcher WMI provider is available.'
    try {
      $enabled = Invoke-CimMethod -Namespace $ns -ClassName WESL_UserSetting -MethodName IsEnabled
      if ($enabled.ReturnValue -eq 0) { Write-Host ("Shell Launcher enabled: {0}" -f $enabled.Enabled) } else { Write-Host 'Shell Launcher status could not be read' }
    } catch { Write-Host 'Shell Launcher status requires permission or is unavailable' }
  }
} catch { Write-Host 'Shell Launcher provider not accessible. No feature was enabled.' }
Write-Host 'This check does not certify production safety and makes no system changes.'
