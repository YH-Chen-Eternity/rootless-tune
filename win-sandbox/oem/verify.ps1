
param(
  [string]$AppDir = 'C:\OEM',
  [string]$ShareOut = 'Z:\verify-output',
  [string]$VerifyDir = 'C:\RootlessTuneVerify'
)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes

New-Item -ItemType Directory -Force -Path $VerifyDir | Out-Null
New-Item -ItemType Directory -Force -Path $ShareOut | Out-Null
Remove-Item -Force -ErrorAction SilentlyContinue (Join-Path $VerifyDir 'state.json'), (Join-Path $VerifyDir 'adb.log'), (Join-Path $VerifyDir 'verify.log')

Add-Type @"
using System;
using System.Runtime.InteropServices;
public static class Native {
  [DllImport("kernel32.dll")] public static extern IntPtr GetConsoleWindow();
  [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr hWnd, int nCmdShow);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr hWnd, uint Msg, IntPtr wParam, IntPtr lParam);
}
"@
[Native]::ShowWindow([Native]::GetConsoleWindow(), 0) | Out-Null

$logPath = Join-Path $VerifyDir 'verify.log'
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
function Get-TopWindows() {
  $root = [System.Windows.Automation.AutomationElement]::RootElement
  $cond = New-Object System.Windows.Automation.PropertyCondition(
    [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
    [System.Windows.Automation.ControlType]::Window)
  return $root.FindAll([System.Windows.Automation.TreeScope]::Children, $cond)
}
function Find-Window([string]$nameLike, [int]$timeoutSec = 60) {
  $deadline = (Get-Date).AddSeconds($timeoutSec)
  while ((Get-Date) -lt $deadline) {
    try {
      foreach ($w in Get-TopWindows) {
        try {
          if ($w.Current.Name -like $nameLike) { return $w }
        } catch {}
      }
    } catch {}
    Start-Sleep -Milliseconds 300
  }
  return $null
}
function Find-Buttons($win) {
  $cond = New-Object System.Windows.Automation.PropertyCondition(
    [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
    [System.Windows.Automation.ControlType]::Button)
  return $win.FindAll([System.Windows.Automation.TreeScope]::Descendants, $cond)
}
function Find-Button($win, [string]$namePattern, [int]$timeoutSec = 30, [bool]$needEnabled = $false) {
  $deadline = (Get-Date).AddSeconds($timeoutSec)
  while ((Get-Date) -lt $deadline) {
    try {
      foreach ($b in Find-Buttons $win) {
        try {
          if ($b.Current.Name -like $namePattern) {
            if (-not $needEnabled -or $b.Current.IsEnabled) { return $b }
          }
        } catch {}
      }
    } catch {}
    Start-Sleep -Milliseconds 200
  }
  return $null
}
function Click($el) {
  if ($null -eq $el) { throw 'click target is null' }
  $h = [IntPtr]$el.Current.NativeWindowHandle
  Log ("click '" + $el.Current.Name + "' hwnd=" + $h)
  [Native]::PostMessage($h, 0x00F5, [IntPtr]::Zero, [IntPtr]::Zero) | Out-Null
}
function Click-Dialog([string]$title, [string]$pattern, [int]$timeoutSec = 60) {
  $dlg = Find-Window $title $timeoutSec
  if ($null -eq $dlg) { throw ("dialog '" + $title + "' not found") }
  Start-Sleep -Milliseconds 500
  $btn = Find-Button $dlg $pattern 10 $false
  if ($null -eq $btn) {
    $names = @()
    foreach ($b in Find-Buttons $dlg) { $names += $b.Current.Name }
    throw ("button '" + $pattern + "' not found in dialog '" + $title + "' (buttons: " + ($names -join ', ') + ")")
  }
  Click $btn
  Start-Sleep -Milliseconds 400
}
function Get-Edits($win) {
  $cond = New-Object System.Windows.Automation.PropertyCondition(
    [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
    [System.Windows.Automation.ControlType]::Edit)
  $edits = $win.FindAll([System.Windows.Automation.TreeScope]::Descendants, $cond)
  $out = @()
  foreach ($e in $edits) {
    try {
      $vp = $e.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern)
      $out += $vp.Current.Value
    } catch {}
  }
  return $out
}
function Get-Setting($state, [string]$key) {
  $p = $state.settings.PSObject.Properties[$key]
  if ($null -eq $p) { return $null }
  return $p.Value
}
function Copy-Artifact([string]$src, [string]$name) {
  if (Test-Path $src) {
    Copy-Item $src (Join-Path $VerifyDir $name) -Force
    Copy-Item $src (Join-Path $ShareOut $name) -Force
    Log "copied $name"
  } else {
    Log "artifact missing: $src"
  }
}
$script:fails = 0
function Check([string]$name, [bool]$cond) {
  if ($cond) { Log "PASS $name" } else { $script:fails++; Log "FAIL $name" }
}

try {
  Log '=== RootlessTune Windows sandbox verification start ==='
  Start-Sleep -Seconds 5
  $appData = Join-Path $env:APPDATA 'RootlessTune'
  if (Test-Path $appData) { Remove-Item -Recurse -Force $appData }
  $appExe = Join-Path $AppDir 'RootlessTune.exe'
  $proc = Start-Process -FilePath $appExe -WorkingDirectory $AppDir -PassThru
  Log ("started RootlessTune pid=" + $proc.Id)
  $main = Find-Window 'RootlessTune*' 90
  Check 'main window appears' ($null -ne $main)
  if ($null -eq $main) { throw 'main window not found' }
  Start-Sleep -Seconds 2
  $optBtn = Find-Button $main '*一键优化*' 60 $true
  Check 'optimize button enabled (device detected)' ($null -ne $optBtn)
  if ($null -eq $optBtn) { throw 'optimize button not enabled' }
  Start-Sleep -Seconds 1
  Screenshot '01_preview.png'
  $edits = (Get-Edits $main) -join "`n"
  Log ("PREVIEW EDITS:`n" + $edits)
  Check 'preview lists com.miui.analytics' ($edits -like '*com.miui.analytics*')
  Check 'preview lists com.mobiletools.systemhelper' ($edits -like '*com.mobiletools.systemhelper*')
  Check 'preview lists com.miui.systemAdSolution' ($edits -like '*com.miui.systemAdSolution*')
  Start-Sleep -Milliseconds 500
  Copy-Artifact (Join-Path $VerifyDir 'state.json') 'state-before.json'

  Click $optBtn
  $confirm = Find-Window '确认优化' 20
  Check 'confirm optimize dialog appears' ($null -ne $confirm)
  Screenshot '02_confirm.png'
  Click-Dialog '确认优化' '*是*' 20
  $done = Find-Window '优化完成' 120
  Check 'optimize completion dialog appears' ($null -ne $done)
  Screenshot '03_optimized_dialog.png'
  Copy-Artifact (Join-Path $VerifyDir 'state.json') 'state-after-optimize.json'
  Copy-Artifact (Join-Path $appData 'last-snapshot.json') 'snapshot-after-optimize.json'
  Click-Dialog '优化完成' '*确定*' 20
  Start-Sleep -Seconds 1
  Screenshot '04_optimized_result.png'
  $editsAfter = (Get-Edits $main) -join "`n"
  Log ("AFTER-OPTIMIZE EDITS:`n" + $editsAfter)
  Check 'result log shows 已卸载' ($editsAfter -like '*已卸载*')
  Check 'result log shows 已停用' ($editsAfter -like '*已停用*')
  Check 'result log shows 释放' ($editsAfter -like '*释放*')

  $restoreBtn = Find-Button $main '*还原上次优化*' 20 $true
  Check 'restore button enabled after optimize' ($null -ne $restoreBtn)
  if ($null -eq $restoreBtn) { throw 'restore button not enabled' }
  Click $restoreBtn
  $confirm2 = Find-Window '还原上次优化' 20
  Check 'restore confirm dialog appears' ($null -ne $confirm2)
  Screenshot '05_restore_confirm.png'
  Click-Dialog '还原上次优化' '*是*' 20
  $restored = Find-Window '还原完成' 120
  Check 'restore completion dialog appears' ($null -ne $restored)
  Screenshot '06_restore_dialog.png'
  Copy-Artifact (Join-Path $VerifyDir 'state.json') 'state-after-restore.json'
  Click-Dialog '还原完成' '*确定*' 20
  Start-Sleep -Seconds 1
  Screenshot '07_restored_result.png'
  $editsRestored = (Get-Edits $main) -join "`n"
  Log ("AFTER-RESTORE EDITS:`n" + $editsRestored)

  $before = Get-Content (Join-Path $VerifyDir 'state-before.json') -Raw -Encoding UTF8 | ConvertFrom-Json
  $after = Get-Content (Join-Path $VerifyDir 'state-after-optimize.json') -Raw -Encoding UTF8 | ConvertFrom-Json
  $restoredState = Get-Content (Join-Path $VerifyDir 'state-after-restore.json') -Raw -Encoding UTF8 | ConvertFrom-Json

  foreach ($pkg in @('com.miui.analytics','com.mobiletools.systemhelper','com.xiaomi.registration','com.miui.systemAdSolution')) {
    Check ("optimize removed " + $pkg) (-not ($after.installed -contains $pkg))
  }
  Check 'fashiongallery kept but disabled (fallback)' (($after.installed -contains 'com.mfashiongallery.emag') -and ($after.disabled -contains 'com.mfashiongallery.emag'))
  Check 'unrelated oppo package untouched' ($after.installed -contains 'com.oppo.ctautoregist')
  Check 'protected powerkeeper untouched' ($after.installed -contains 'com.miui.powerkeeper')
  Check 'user app untouched' ($after.installed -contains 'com.tencent.mm')
  Check 'setting window_animation_scale=0.5' ((Get-Setting $after 'global/window_animation_scale') -eq '0.5')
  Check 'setting transition_animation_scale=0.5' ((Get-Setting $after 'global/transition_animation_scale') -eq '0.5')
  Check 'setting animator_duration_scale=0.5' ((Get-Setting $after 'global/animator_duration_scale') -eq '0.5')
  Check 'setting wifi_scan_always_enabled=0' ((Get-Setting $after 'global/wifi_scan_always_enabled') -eq '0')
  Check 'setting upload_log_pref=0' ((Get-Setting $after 'secure/upload_log_pref') -eq '0')
  Check 'setting send_action_app_error=0' ((Get-Setting $after 'global/send_action_app_error') -eq '0')
  Check 'cache trimmed by 10GB' ([int64]$after.dfAvailableKB -eq ([int64]$before.dfAvailableKB + 10 * 1024 * 1024))

  $sameInstalled = -not (Compare-Object ($before.installed | Sort-Object) ($restoredState.installed | Sort-Object))
  Check 'restore installed packages' $sameInstalled
  $sameDisabled = -not (Compare-Object ($before.disabled | Sort-Object) ($restoredState.disabled | Sort-Object))
  Check 'restore disabled packages' $sameDisabled
  $settingsSame = $true
  foreach ($prop in $before.settings.PSObject.Properties) {
    if ((Get-Setting $restoredState $prop.Name) -ne $prop.Value) { $settingsSame = $false }
  }
  Check 'restore all settings' $settingsSame
  Check 'snapshot file exists' (Test-Path (Join-Path $appData 'last-snapshot.json'))
  $adbLog = Get-Content (Join-Path $VerifyDir 'adb.log') -Raw
  Check 'adb log contains dexopt' ($adbLog -like '*bg-dexopt-job*')
  Check 'adb log contains trim-caches' ($adbLog -like '*trim-caches*')
  Check 'adb log contains install-existing' ($adbLog -like '*install-existing*')

  try { Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue } catch {}
  Log 'app process stopped'
}
catch {
  $script:fails++
  Log ("ERROR: " + $_.Exception.Message)
  try { Screenshot '99_error.png' } catch {}
}
finally {
  $result = 'FAIL'
  if ($script:fails -eq 0) { $result = 'PASS' }
  $summary = @()
  $summary += ("RESULT: " + $result)
  $summary += ("FAILURES: " + $script:fails)
  $summary += ("TIME: " + (Get-Date).ToString('yyyy-MM-dd HH:mm:ss'))
  $summary | Add-Content -Path (Join-Path $VerifyDir 'verify.log') -Encoding UTF8
  Copy-Item (Join-Path $VerifyDir 'verify.log') (Join-Path $ShareOut 'verify.log') -Force -ErrorAction SilentlyContinue
  Copy-Item (Join-Path $VerifyDir 'adb.log') (Join-Path $ShareOut 'adb.log') -Force -ErrorAction SilentlyContinue
  Copy-Item (Join-Path $VerifyDir 'state.json') (Join-Path $ShareOut 'state-final.json') -Force -ErrorAction SilentlyContinue
  $summary | Out-File -FilePath (Join-Path $ShareOut 'verify-summary.txt') -Encoding UTF8
  $summary | Out-File -FilePath (Join-Path $VerifyDir 'verify-summary.txt') -Encoding UTF8
}
