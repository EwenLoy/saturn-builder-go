param(
    [string]$Exe = "bin\Saturn Builder.exe",
    [string]$Out = "bin\shot.png",
    [int]$WaitSeconds = 8,
    [string]$Archive = ""
)

$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Drawing
Add-Type @"
using System;
using System.Runtime.InteropServices;
public class W {
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h, int x, int y, int w, int hh, bool repaint);
  [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int cmd);
  [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr h, IntPtr after, int x, int y, int w, int hh, uint flags);
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll")] public static extern bool BringWindowToTop(IntPtr h);
  public struct RECT { public int Left, Top, Right, Bottom; }
}
"@

# Делает окно верхним: без этого снимок ловит чужое окно.
function Show-Topmost([IntPtr]$handle) {
    $HWND_TOPMOST = [IntPtr]::new(-1)
    $SWP_NOMOVE = 0x0002
    $SWP_NOSIZE = 0x0001
    $SWP_SHOWWINDOW = 0x0040
    [void][W]::ShowWindow($handle, 9) # SW_RESTORE
    [void][W]::SetWindowPos($handle, $HWND_TOPMOST, 0, 0, 0, 0, $SWP_NOMOVE -bor $SWP_NOSIZE -bor $SWP_SHOWWINDOW)
    [void][W]::BringWindowToTop($handle)
    [void][W]::SetForegroundWindow($handle)
    Start-Sleep -Milliseconds 600
}

if ($Archive) {
    $proc = Start-Process -FilePath $Exe -ArgumentList "`"$Archive`"" -PassThru
} else {
    $proc = Start-Process -FilePath $Exe -PassThru
}
try {
    $handle = [IntPtr]::Zero
    for ($i = 0; $i -lt ($WaitSeconds * 4); $i++) {
        Start-Sleep -Milliseconds 250
        $proc.Refresh()
        if ($proc.MainWindowHandle -ne [IntPtr]::Zero) { $handle = $proc.MainWindowHandle; break }
    }
    if ($handle -eq [IntPtr]::Zero) { throw "window did not appear" }
    Start-Sleep -Seconds 2
    [void][W]::MoveWindow($handle, 120, 80, 1280, 900, $true)
    Show-Topmost $handle
    Start-Sleep -Milliseconds 700

    $rect = New-Object W+RECT
    for ($i = 0; $i -lt 40; $i++) {
        [void][W]::GetWindowRect($handle, [ref]$rect)
        if (($rect.Right - $rect.Left) -gt 600) { break }
        Start-Sleep -Milliseconds 250
    }
    [void][W]::GetWindowRect($handle, [ref]$rect)
    $width = $rect.Right - $rect.Left
    $height = $rect.Bottom - $rect.Top
    if ($width -le 0 -or $height -le 0) { throw "window has no size" }

    $bitmap = New-Object System.Drawing.Bitmap($width, $height)
    $graphics = [System.Drawing.Graphics]::FromImage($bitmap)
    $graphics.CopyFromScreen($rect.Left, $rect.Top, 0, 0, $bitmap.Size)
    $bitmap.Save((Join-Path (Get-Location) $Out), [System.Drawing.Imaging.ImageFormat]::Png)
    $graphics.Dispose()
    $bitmap.Dispose()
    Write-Host "saved $Out ($width x $height)"
}
finally {
    if (-not $proc.HasExited) { Stop-Process -Id $proc.Id -Force }
}
