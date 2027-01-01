# Read-only, local diagnostic. No window titles, full executable paths or
# clipboard text are collected. Run and reproduce the caption for 8 seconds.
param([ValidateRange(1,64)][int]$SampleCount=32,[ValidateRange(0,1000)][int]$IntervalMs=250,[string]$OutputFile=(Join-Path $PSScriptRoot 'caption-diagnostic.txt'))
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
using System.Text;
public static class WinGoCaptionCheck {
 [StructLayout(LayoutKind.Sequential)] public struct Rect {public int left,top,right,bottom;}
 public delegate bool EnumProc(IntPtr h, IntPtr data);
 [DllImport("user32.dll")] public static extern bool EnumWindows(EnumProc f,IntPtr data);
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h,out Rect r);
 [StructLayout(LayoutKind.Sequential)] public struct Point { public int x,y; }
 [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr h,out Rect r);
 [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr h,ref Point p);
 [DllImport("user32.dll")] public static extern bool IsZoomed(IntPtr h);
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 public static Rect Client(IntPtr h){Rect r; if(!GetClientRect(h,out r))return r;var a=new Point{x=r.left,y=r.top};var b=new Point{x=r.right,y=r.bottom};ClientToScreen(h,ref a);ClientToScreen(h,ref b);return new Rect{left=a.x,top=a.y,right=b.x,bottom=b.y};}
 [DllImport("user32.dll")] public static extern bool IsIconic(IntPtr h);
 [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
 [DllImport("user32.dll")] public static extern IntPtr GetWindow(IntPtr h,uint command);
 [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetClassName(IntPtr h,StringBuilder s,int n);
 [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h,out uint pid);
 [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
 [DllImport("dwmapi.dll")] public static extern int DwmGetWindowAttribute(IntPtr h,uint attribute,out Rect r,int size);
 public static Rect Bounds(IntPtr h) {Rect r;GetWindowRect(h,out r);return r;}
 public static Rect Frame(IntPtr h) {Rect r;if(DwmGetWindowAttribute(h,9,out r,16)!=0)return Bounds(h);return r;}
 public static string Class(IntPtr h) {var s=new StringBuilder(256);GetClassName(h,s,s.Capacity);return s.ToString();}
 public static uint Pid(IntPtr h){uint p;GetWindowThreadProcessId(h,out p);return p;}
 public static IntPtr[] Windows(){var a=new System.Collections.Generic.List<IntPtr>();EnumProc f=(h,d)=>{a.Add(h);return a.Count<4096;};EnumWindows(f,IntPtr.Zero);return a.ToArray();}
}
'@
[void][WinGoCaptionCheck]::SetProcessDPIAware()
$displays = @([System.Windows.Forms.Screen]::AllScreens | ForEach-Object {$_.Bounds})
function AtBottom($r) {
    $w=$r.right-$r.left; $h=$r.bottom-$r.top
    if($w -lt 12 -or $w -gt 640 -or $h -lt 6 -or $h -gt 160){return $false}
    foreach($s in $displays) {
        if($r.left -lt $s.Right -and $r.right -gt $s.Left -and $r.bottom -gt ($s.Bottom-165) -and $r.top -lt $s.Bottom){return $true}
    }
    return $false
}
$dest=$OutputFile
"WinGo window geometry diagnostic (no titles or full paths); $(Get-Date -Format o)" | Set-Content -Encoding UTF8 $dest
# Optional staging bar decision, read-only. Do not print session paths.
try {
    $marker=Join-Path $PSScriptRoot 'WinGo-Staging-Session.json'
    if(Test-Path $marker) {
        $session=Get-Content -Raw $marker | ConvertFrom-Json
        $bar=Join-Path $session.dir 'topbar-state.json'
        if(Test-Path $bar) {"Staging bar state: $(Get-Content -Raw $bar)" | Add-Content -Encoding UTF8 $dest}
    }
} catch {}

Write-Host "Reproduce the black caption now (8 seconds)."
1..$SampleCount | ForEach-Object {
    $stamp=Get-Date -Format 'HH:mm:ss.fff'
    $fg=[WinGoCaptionCheck]::GetForegroundWindow()
    if($fg -ne [IntPtr]::Zero){
        $fp=[WinGoCaptionCheck]::Pid($fg)
        $name=(Get-Process -Id $fp -ErrorAction SilentlyContinue).ProcessName
        $r=[WinGoCaptionCheck]::Bounds($fg)
        $f=[WinGoCaptionCheck]::Frame($fg)
        $c=[WinGoCaptionCheck]::Client($fg)
        $zoom=[WinGoCaptionCheck]::IsZoomed($fg)
        "$stamp foreground exe=$name zoomed=$zoom rect=$($r.left),$($r.top),$($r.right),$($r.bottom) frame=$($f.left),$($f.top),$($f.right),$($f.bottom) client=$($c.left),$($c.top),$($c.right),$($c.bottom)" | Add-Content -Encoding UTF8 $dest
    }
    $found=0
    foreach($hwnd in [WinGoCaptionCheck]::Windows()) {
        if(-not [WinGoCaptionCheck]::IsWindowVisible($hwnd)){continue}
        $r=[WinGoCaptionCheck]::Bounds($hwnd)
        $f=[WinGoCaptionCheck]::Frame($hwnd)
        if(-not ((AtBottom $r) -or (AtBottom $f))){continue}
        $procId=[WinGoCaptionCheck]::Pid($hwnd)
        $name=(Get-Process -Id $procId -ErrorAction SilentlyContinue).ProcessName
        $cls=[WinGoCaptionCheck]::Class($hwnd)
        $iconic=[WinGoCaptionCheck]::IsIconic($hwnd)
        $owned=([WinGoCaptionCheck]::GetWindow($hwnd,4) -ne [IntPtr]::Zero)
        "$stamp pid=$procId exe=$name class=$cls iconic=$iconic owned=$owned rect=$($r.left),$($r.top),$($r.right),$($r.bottom) frame=$($f.left),$($f.top),$($f.right),$($f.bottom)" | Add-Content -Encoding UTF8 $dest
        $found++
    }
    if($found -eq 0){"$stamp no matching visible caption-sized windows" | Add-Content -Encoding UTF8 $dest}
    Start-Sleep -Milliseconds $IntervalMs
}
Write-Host "Saved: $dest"
