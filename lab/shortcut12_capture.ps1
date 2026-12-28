param([Parameter(Mandatory=$true)][long]$Hwnd,[Parameter(Mandatory=$true)][string]$Out)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Drawing
Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class Lab12Capture {
 [StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left,Top,Right,Bottom; }
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr hwnd,out RECT rect);
 [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hwnd);
 [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr hwnd,IntPtr dc,uint flags);
 [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hwnd);
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
}
'@
$handle=[IntPtr]$Hwnd
$rect=New-Object Lab12Capture+RECT
if (!( [Lab12Capture]::IsWindowVisible($handle)) -or !( [Lab12Capture]::GetWindowRect($handle,[ref]$rect))) { throw 'Native window unavailable' }
$width=$rect.Right-$rect.Left; $height=$rect.Bottom-$rect.Top
if ($width -lt 300 -or $height -lt 200) { throw 'Invalid native window bounds' }
function Test-Content([System.Drawing.Bitmap]$bitmap){
 $colors=[System.Collections.Generic.HashSet[int]]::new()
 for($y=[int]($bitmap.Height*0.2);$y -lt $bitmap.Height*0.85;$y+=9){
  for($x=[int]($bitmap.Width*0.15);$x -lt $bitmap.Width*0.85;$x+=9){[void]$colors.Add($bitmap.GetPixel($x,$y).ToArgb())}
 }
 return ($colors.Count -gt 35)
}
$bitmap=New-Object System.Drawing.Bitmap($width,$height)
$g=[System.Drawing.Graphics]::FromImage($bitmap)
try {
 $dc=$g.GetHdc()
 try { $printed=[Lab12Capture]::PrintWindow($handle,$dc,2) } finally { $g.ReleaseHdc($dc) }
 if (!$printed -or !(Test-Content $bitmap)){
  [void][Lab12Capture]::SetForegroundWindow($handle)
  Start-Sleep -Milliseconds 500
  if ([Lab12Capture]::GetForegroundWindow() -ne $handle) { throw 'Native screenshot missing rendered pixels and foreground not verified' }
  $g.CopyFromScreen($rect.Left,$rect.Top,0,0,$bitmap.Size)
  if (!(Test-Content $bitmap)) { throw 'Native screenshot missing rendered pixels' }
 }
 $bitmap.Save($Out,[System.Drawing.Imaging.ImageFormat]::Png)
} finally { $g.Dispose();$bitmap.Dispose() }
