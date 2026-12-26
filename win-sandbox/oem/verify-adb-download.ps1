param(
  [string]$AppDir = 'C:\AutoADBTest',
  [string]$ShareOut = 'Z:\verify-output',
  [string]$VerifyDir = 'C:\RootlessTuneVerifyDownload'
)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes

New-Item -ItemType Directory -Force -Path $VerifyDir | Out-Null
New-Item -ItemType Directory -Force -Path $ShareOut | Out-Null
Remove-Item -Force -ErrorAction SilentlyContinue (Join-Path $VerifyDir 'verify-adb.log')

Add-Type @"
using System;
using System.Text;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text.RegularExpressions;
using System.Threading;

public static class Win32 {
  public delegate bool EnumWindowsProc(IntPtr hWnd, IntPtr lParam);
  [DllImport("kernel32.dll")] public static extern IntPtr GetConsoleWindow();
  [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr hWnd, int nCmdShow);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr hWnd, uint Msg, IntPtr wParam, IntPtr lParam);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern IntPtr FindWindow(string lpClassName, string lpWindowName);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetWindowText(IntPtr hWnd, StringBuilder lpString, int nMaxCount);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetWindowTextLength(IntPtr hWnd);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetClassName(IntPtr hWnd, StringBuilder lpClassName, int nMaxCount);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern IntPtr SendMessage(IntPtr hWnd, uint Msg, IntPtr wParam, StringBuilder lParam);
  [DllImport("user32.dll")] static extern bool EnumChildWindows(IntPtr hWndParent, EnumWindowsProc lpEnumFunc, IntPtr lParam);
  [DllImport("user32.dll")] static extern bool EnumWindows(EnumWindowsProc lpEnumFunc, IntPtr lParam);

  public static IntPtr WaitWindow(string title, int timeoutMs) {
    int end = Environment.TickCount + timeoutMs;
    while (Environment.TickCount < end) {
      IntPtr h = FindWindow(null, title);
      if (h != IntPtr.Zero) return h;
      Thread.Sleep(200);
    }
    return IntPtr.Zero;
  }
  public static string WindowTitle(IntPtr hWnd) {
    int len = GetWindowTextLength(hWnd);
    var sb = new StringBuilder(len + 2);
    GetWindowText(hWnd, sb, sb.Capacity);
    return sb.ToString();
  }
  public static string ClassName(IntPtr hWnd) {
    var sb = new StringBuilder(256);
    GetClassName(hWnd, sb, sb.Capacity);
    return sb.ToString();
  }
  public static string EditText(IntPtr hWnd) {
    int len = (int)SendMessage(hWnd, 0x000E, IntPtr.Zero, null);
    var sb = new StringBuilder(len + 2);
    SendMessage(hWnd, 0x000D, (IntPtr)sb.Capacity, sb);
    return sb.ToString();
  }
  public static string[] EditTexts(IntPtr parent) {
    var list = new List<string>();
    EnumChildWindows(parent, delegate(IntPtr h, IntPtr l) {
      if (ClassName(h) == "Edit") {
        string t = EditText(h);
        if (t.Length > 0) list.Add(t);
      }
      return true;
    }, IntPtr.Zero);
    return list.ToArray();
  }
  public static string[] ChildButtonTexts(IntPtr parent) {
    var list = new List<string>();
    EnumChildWindows(parent, delegate(IntPtr h, IntPtr l) {
      if (ClassName(h) == "Button") list.Add(WindowTitle(h));
      return true;
    }, IntPtr.Zero);
    return list.ToArray();
  }
  public static IntPtr FindChildButton(IntPtr parent, string pattern) {
    IntPtr found = IntPtr.Zero;
    EnumChildWindows(parent, delegate(IntPtr h, IntPtr l) {
      if (ClassName(h) == "Button") {
        string t = WindowTitle(h);
        if (Regex.IsMatch(t, pattern, RegexOptions.IgnoreCase)) {
          found = h;
          return false;
        }
      }
      return true;
    }, IntPtr.Zero);
    return found;
  }
  public static string[] TopWindowTitles() {
    var list = new List<string>();
    EnumWindows(delegate(IntPtr h, IntPtr l) {
      string t = WindowTitle(h);
      if (t.Length > 0) list.Add(t);
      return true;
    }, IntPtr.Zero);
    return list.ToArray();
  }
  public static void Click(IntPtr hWnd) {
    PostMessage(hWnd, 0x00F5, IntPtr.Zero, IntPtr.Zero);
  }
}
"@
[Win32]::ShowWindow([Win32]::GetConsoleWindow(), 0) | Out-Null

$logPath = Join-Path $VerifyDir 'verify-adb.log'
function Log([string]$m) {
  $line = (Get-Date).ToString('yyyy-MM-dd HH:mm:ss') + ' ' + $m
  Add-Content -Path $logPath -Value $line -Encoding UTF8
}
function Screenshot([string]$name) {
  try {
    $bounds = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
    $bmp = New-Object System.Drawing.Bitmap $bounds.Width, $bounds.Height
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    $g.CopyFromScreen($bounds.Location, [System.Drawing.Point]::Empty, $bounds.Size)
    $path = Join-Path $VerifyDir $name
    $bmp.Save($path, [System.Drawing.Imaging.ImageFormat]::Png)
    $g.Dispose()
    $bmp.Dispose()
    Copy-Item -Path $path -Destination (Join-Path $ShareOut $name) -Force
    Log "screenshot $name"
  } catch {
    Log "screenshot failed: $($_.Exception.Message)"
  }
}
function Find-Window([string]$nameLike, [int]$timeoutSec = 60) {
  $root = [System.Windows.Automation.AutomationElement]::RootElement
  $cond = New-Object System.Windows.Automation.PropertyCondition(
    [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
    [System.Windows.Automation.ControlType]::Window)
  $deadline = (Get-Date).AddSeconds($timeoutSec)
  while ((Get-Date) -lt $deadline) {
    try {
      foreach ($w in $root.FindAll([System.Windows.Automation.TreeScope]::Children, $cond)) {
        try { if ($w.Current.Name -like $nameLike) { return $w } } catch {}
      }
    } catch {}
    Start-Sleep -Milliseconds 300
  }
  return $null
}
function Click-DialogButton([IntPtr]$dlg, [string]$pattern) {
  Start-Sleep -Milliseconds 400
  $btn = [Win32]::FindChildButton($dlg, $pattern)
  if ($btn -eq [IntPtr]::Zero) {
    $names = [Win32]::ChildButtonTexts($dlg)
    throw ("button '" + $pattern + "' not found (buttons: " + ($names -join ', ') + ")")
  }
  Log ("click dialog button '" + [Win32]::WindowTitle($btn) + "'")
  [Win32]::Click($btn)
  Start-Sleep -Milliseconds 400
}
$script:fails = 0
function Check([string]$name, [bool]$cond) {
  if ($cond) { Log "PASS $name" } else { $script:fails++; Log "FAIL $name" }
}
function Copy-Artifact([string]$src, [string]$name) {
  if (Test-Path $src) {
    Copy-Item $src (Join-Path $ShareOut $name) -Force
    Log "copied $name"
  } else {
    Log "artifact missing: $src"
  }
}

try {
  Log '=== RootlessTune adb auto-download verification start ==='
  $cacheRoot = Join-Path $env:LOCALAPPDATA 'RootlessTune'
  $appData = Join-Path $env:APPDATA 'RootlessTune'
  if (Test-Path $cacheRoot) { Remove-Item -Recurse -Force $cacheRoot }
  if (Test-Path $appData) { Remove-Item -Recurse -Force $appData }
  $adbPath = Join-Path $cacheRoot 'platform-tools\adb.exe'
  Check 'adb cache is empty before test' (-not (Test-Path $adbPath))
  $exeDirAdb = Join-Path $AppDir 'adb.exe'
  Check 'no adb next to app exe' (-not (Test-Path $exeDirAdb))

  $originalPath = $env:PATH
  $env:PATH = "$env:SystemRoot\System32;$env:SystemRoot;$env:SystemRoot\System32\WindowsPowerShell\v1.0"
  try {
    $found = Get-Command adb.exe -ErrorAction SilentlyContinue
    Check 'adb not on sanitized PATH' ($null -eq $found)
    $appExe = Join-Path $AppDir 'RootlessTune.exe'
    $proc = Start-Process -FilePath $appExe -WorkingDirectory $AppDir -PassThru
  } finally {
    $env:PATH = $originalPath
  }
  Log ("started RootlessTune pid=" + $proc.Id)
  $main = Find-Window 'RootlessTune*' 90
  Check 'main window appears' ($null -ne $main)
  if ($null -eq $main) { throw 'main window not found' }
  $mainHwnd = [IntPtr]$main.Current.NativeWindowHandle

  $prompt = [Win32]::WaitWindow('需要 ADB', 30000)
  Check 'missing-adb prompt dialog appears' ($prompt -ne [IntPtr]::Zero)
  if ($prompt -eq [IntPtr]::Zero) {
    throw ('missing-adb prompt not found; top windows: ' + ([Win32]::TopWindowTitles() -join ' | '))
  }
  Screenshot '08_adb_prompt.png'
  Click-DialogButton $prompt '^&?(是|Yes)'
  Log 'clicked Yes on adb download prompt'

  $deadline = (Get-Date).AddSeconds(240)
  $exported = $false
  while ((Get-Date) -lt $deadline) {
    if ((Test-Path $adbPath) -and (Test-Path (Join-Path (Join-Path $cacheRoot 'platform-tools') 'AdbWinApi.dll'))) {
      $exported = $true
      break
    }
    Start-Sleep -Milliseconds 500
  }
  Log ("download extraction finished=" + $exported)
  Check 'adb.exe downloaded to cache dir' (Test-Path $adbPath)
  $ptDir = Join-Path $cacheRoot 'platform-tools'
  $files = @()
  if (Test-Path $ptDir) { $files = Get-ChildItem -Path $ptDir -File | Select-Object -ExpandProperty Name }
  $files | Out-File -FilePath (Join-Path $ShareOut 'adb-downloaded-files.txt') -Encoding UTF8
  Log ('downloaded files: ' + ($files -join ', '))
  Check 'AdbWinApi.dll extracted' (Test-Path (Join-Path $ptDir 'AdbWinApi.dll'))
  Check 'AdbWinUsbApi.dll extracted' (Test-Path (Join-Path $ptDir 'AdbWinUsbApi.dll'))
  if (Test-Path $adbPath) {
    $size = (Get-Item $adbPath).Length
    Check 'downloaded adb.exe is plausible size' ($size -gt 1MB)
    Log ("adb.exe size=" + $size)
  }
  $deadline = (Get-Date).AddSeconds(180)
  $detectDone = $false
  while ((Get-Date) -lt $deadline) {
    if (Test-Path $adbPath) {
      $edits = ([Win32]::EditTexts($mainHwnd)) -join "`n"
      if ($edits -like '*检测设备失败*' -and $edits -like '*未检测到可用设备*') {
        $detectDone = $true
        break
      }
    }
    Start-Sleep -Milliseconds 500
  }
  $edits = ([Win32]::EditTexts($mainHwnd)) -join "`n"
  Log ("AFTER-DOWNLOAD EDITS:`n" + $edits)
  Check 'app log shows device detection after adb ready' $detectDone
  Check 'post-download status shows no device' ($edits -like '*未检测到可用设备*' -or $edits -like '*未检测到手机*')
  Screenshot '09_adb_downloaded.png'

  if (Test-Path $adbPath) {
    try {
      $ver = & $adbPath version 2>&1 | Out-String
      Log ("ADB VERSION:`n" + $ver)
      $ver | Out-File -FilePath (Join-Path $ShareOut 'adb-version.txt') -Encoding UTF8
      Check 'downloaded adb runs and prints version' ($ver -match 'Android Debug Bridge version')
    } catch {
      Check 'downloaded adb runs and prints version' $false
      Log ("adb version error: " + $_.Exception.Message)
    }
  }

  try { Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue } catch {}
  Log 'app process stopped'
}
catch {
  $script:fails++
  Log ("ERROR: " + $_.Exception.Message)
  try { Screenshot '99_adb_error.png' } catch {}
}
finally {
  $result = 'FAIL'
  if ($script:fails -eq 0) { $result = 'PASS' }
  $summary = @()
  $summary += ("RESULT: " + $result)
  $summary += ("FAILURES: " + $script:fails)
  $summary += ("TIME: " + (Get-Date).ToString('yyyy-MM-dd HH:mm:ss'))
  $summary | Add-Content -Path $logPath -Encoding UTF8
  Copy-Item $logPath (Join-Path $ShareOut 'verify-adb.log') -Force -ErrorAction SilentlyContinue
  $summary | Out-File -FilePath (Join-Path $ShareOut 'verify-adb-summary.txt') -Encoding UTF8
  $summary | Out-File -FilePath (Join-Path $VerifyDir 'verify-adb-summary.txt') -Encoding UTF8
}
