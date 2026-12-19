# Reference screenshots of Windows 11's own apps (Settings, File Explorer) at
# 1366x768, light and dark, on a hosted Windows runner with a desktop session.
# Theme: HKCU AppsUseLightTheme (0 dark, 1 light), broadcast as
# WM_SETTINGCHANGE("ImmersiveColorSet"); each app is started again after the
# change. Capture: System.Drawing Graphics.CopyFromScreen over the window's
# DWM frame rectangle.
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing, System.Windows.Forms
Add-Type @"
using System;
using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Text;
public struct WINRECT { public int Left, Top, Right, Bottom; }
[StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)]
public struct DEVMODE {
  [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 32)] public string DeviceName;
  public ushort SpecVersion, DriverVersion, Size, DriverExtra;
  public uint Fields;
  public int PositionX, PositionY;
  public uint DisplayOrientation, DisplayFixedOutput;
  public short Color, Duplex, YResolution, TTOption, Collate;
  [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 32)] public string FormName;
  public ushort LogPixels;
  public uint BitsPerPel, PelsWidth, PelsHeight, DisplayFlags, DisplayFrequency;
  public uint ICMMethod, ICMIntent, MediaType, DitherType;
  public uint Reserved1, Reserved2, PanningWidth, PanningHeight;
}
public class RefWin {
  public delegate bool EnumProc(IntPtr h, IntPtr l);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern bool EnumDisplaySettings(string device, int modeNumber, ref DEVMODE mode);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern int ChangeDisplaySettings(ref DEVMODE mode, uint flags);
  [DllImport("user32.dll")] public static extern bool EnumWindows(EnumProc cb, IntPtr l);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
  [DllImport("user32.dll")] public static extern int GetClassName(IntPtr h, StringBuilder sb, int n);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out WINRECT r);
  [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr h, IntPtr after, int x, int y, int w, int hgt, uint flags);
  [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int cmd);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern IntPtr SendMessageTimeout(IntPtr h, uint msg, IntPtr w, string l, uint flags, uint timeout, out IntPtr result);
  [DllImport("dwmapi.dll")] public static extern int DwmGetWindowAttribute(IntPtr h, int attr, out WINRECT r, int size);
  public static IntPtr Find(string cls, string proc) {
    IntPtr found = IntPtr.Zero;
    EnumWindows(delegate(IntPtr h, IntPtr l) {
      if (!IsWindowVisible(h)) return true;
      uint pid; GetWindowThreadProcessId(h, out pid);
      string pname = "";
      try { pname = Process.GetProcessById((int)pid).ProcessName; } catch { return true; }
      if (cls.Length > 0) {
        StringBuilder sb = new StringBuilder(256);
        GetClassName(h, sb, 256);
        if (sb.ToString() != cls) return true;
      }
      if (proc.Length > 0 && !string.Equals(pname, proc, StringComparison.OrdinalIgnoreCase)) return true;
      found = h;
      return false;
    }, IntPtr.Zero);
    return found;
  }
}
"@

$base = if ($env:REF_OUT) { $env:REF_OUT } else { Join-Path (Get-Location) 'scripts/refs/out' }
$out = Join-Path $base 'windows'

function Set-Screen([uint32]$w, [uint32]$h) {
  $m = New-Object DEVMODE
  $m.Size = [uint16][System.Runtime.InteropServices.Marshal]::SizeOf([type][DEVMODE])
  if ([RefWin]::EnumDisplaySettings($null, -1, [ref]$m) -eq 0) { throw 'windows.ps1: EnumDisplaySettings failed' }
  $m.Fields = 0x80000 -bor 0x100000 # DM_PELSWIDTH | DM_PELSHEIGHT
  $m.PelsWidth = $w
  $m.PelsHeight = $h
  # Flags 0 changes only this session (no registry display configuration).
  $r = [RefWin]::ChangeDisplaySettings([ref]$m, 0)
  if ($r -ne 0) { throw "windows.ps1: ChangeDisplaySettings failed with $r" }
}

# Hosted Windows runners default to a 1024x768 display (actions/runner-images
# issue 2935); a 1366x768 window needs a wider screen.
# EnumDisplaySettings failed in run 50385858311, so a failed resize is not fatal:
# the window then gets the screen's own size, up to 1366x768.
try { Set-Screen 1920 1080 } catch { Write-Warning "$_; keeping the current display" }
$scr = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
$winW = [Math]::Min(1366, $scr.Width - 16); $winH = [Math]::Min(768, $scr.Height - 56)
Write-Host "windows.ps1: screen $($scr.Width)x$($scr.Height), window ${winW}x${winH}"

function Set-Theme([bool]$light) {
  $p = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize'
  if (-not (Test-Path $p)) { New-Item -Path $p -Force | Out-Null }
  Set-ItemProperty -Path $p -Name AppsUseLightTheme -Type DWord -Value ([int]$light)
  $res = [IntPtr]::Zero
  [RefWin]::SendMessageTimeout([IntPtr]0xffff, 0x001A, [IntPtr]::Zero, 'ImmersiveColorSet', 2, 2000, [ref]$res) | Out-Null
}

function Wait-Handle([scriptblock]$find) {
  $end = (Get-Date).AddSeconds(40)
  while ((Get-Date) -lt $end) {
    $h = & $find
    if ($h -ne [IntPtr]::Zero) { return $h }
    Start-Sleep -Milliseconds 500
  }
  throw 'windows.ps1: no window appeared'
}

function Place-Window([IntPtr]$h) {
  [RefWin]::ShowWindow($h, 9) | Out-Null # SW_RESTORE
  [RefWin]::ShowWindow($h, 5) | Out-Null # SW_SHOW
  # 0x0004 SWP_NOZORDER | 0x0010 SWP_NOACTIVATE | 0x0040 SWP_SHOWWINDOW
  [RefWin]::SetWindowPos($h, [IntPtr]::Zero, 8, 8, $winW, $winH, 0x0054) | Out-Null
  [RefWin]::SetForegroundWindow($h) | Out-Null
  Start-Sleep -Seconds 2
}

function Save-Window([IntPtr]$h, [string]$path) {
  $r = New-Object WINRECT
  $hr = [RefWin]::DwmGetWindowAttribute($h, 9, [ref]$r, 16)
  if ($hr -ne 0) { [RefWin]::GetWindowRect($h, [ref]$r) | Out-Null }
  $w = $r.Right - $r.Left
  $ht = $r.Bottom - $r.Top
  if ($w -le 0 -or $ht -le 0) { throw "windows.ps1: empty window rectangle for $path" }
  $bmp = New-Object System.Drawing.Bitmap $w, $ht
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.CopyFromScreen($r.Left, $r.Top, 0, 0, $bmp.Size)
  $g.Dispose()
  $bmp.Save($path, [System.Drawing.Imaging.ImageFormat]::Png)
  $bmp.Dispose()
  if (-not (Test-Path $path)) { throw "windows.ps1: no file at $path" }
}

foreach ($scheme in @('light', 'dark')) {
  $dir = Join-Path $out $scheme
  New-Item -ItemType Directory -Force -Path $dir | Out-Null
  Set-Theme ($scheme -eq 'light')
  Start-Sleep -Seconds 2

  # Settings: a UWP window is hosted by ApplicationFrameHost, so try the
  # SystemSettings process first and then the frame window.
  Stop-Process -Name SystemSettings -Force -ErrorAction SilentlyContinue
  Start-Process 'ms-settings:'
  $h = Wait-Handle {
    $x = [RefWin]::Find('', 'SystemSettings')
    if ($x -eq [IntPtr]::Zero) { $x = [RefWin]::Find('ApplicationFrameWindow', '') }
    $x
  }
  Place-Window $h
  Save-Window $h (Join-Path $dir 'Settings.png')
  Stop-Process -Name SystemSettings -Force -ErrorAction SilentlyContinue

  # File Explorer: restart the shell so the new window reads the new theme.
  Stop-Process -Name explorer -Force -ErrorAction SilentlyContinue
  Start-Sleep -Seconds 2
  Start-Process explorer.exe "$env:USERPROFILE"
  $h = Wait-Handle { [RefWin]::Find('CabinetWClass', 'explorer') }
  Place-Window $h
  Save-Window $h (Join-Path $dir 'FileExplorer.png')
  Stop-Process -Name explorer -Force -ErrorAction SilentlyContinue

  # Native control crops for the D5 specimen sheet (scripts/refs/win-controls/):
  # WPF's own controls with the .NET 9 Fluent theme in the same crop sizes as
  # app/specimen.ts, saved as $dir/native-<part>-<state>.png. Built by the ci
  # step "Build the Fluent native control app".
  $exe = Join-Path (Get-Location) 'scripts/refs/win-controls/bin/Release/net9.0-windows/win-controls.exe'
  & $exe -Scheme $scheme -Out $dir
  if ($LASTEXITCODE -ne 0) { throw "windows.ps1: win-controls failed for $scheme" }
}
Get-ChildItem -Recurse $out
