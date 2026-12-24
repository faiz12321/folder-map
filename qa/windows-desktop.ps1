param(
  [Parameter(Mandatory=$true)][string]$Exe,
  [Parameter(Mandatory=$true)][string]$Evidence
)
$ErrorActionPreference = 'Stop'
if (-not [Environment]::UserInteractive) { throw 'The runner has no interactive desktop; GUI evidence unavailable.' }
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes,System.Drawing,System.Windows.Forms
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class NativeQA {
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h,uint msg,IntPtr w,IntPtr l);
  [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h,int x,int y,int w,int height,bool repaint);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern uint GetDpiForWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
}
'@
$ae = [System.Windows.Automation.AutomationElement]
$tree = [System.Windows.Automation.TreeScope]
$name = $ae::NameProperty
$automationId = $ae::AutomationIdProperty
function Wait-For([scriptblock]$Block,[string]$Item,[int]$Seconds=12) {
  $deadline = [datetime]::UtcNow.AddSeconds($Seconds)
  do {
    $r = & $Block
    if ($null -ne $r -and $r -ne $false) { return $r }
    Start-Sleep -Milliseconds 150
  } while ([datetime]::UtcNow -lt $deadline)
  throw "Not verified on the real desktop: $Item"
}
function Find-One($Root,$Property,[string]$Value) {
  $c = [System.Windows.Automation.PropertyCondition]::new($Property,$Value)
  return $Root.FindFirst($tree::Descendants,$c)
}
function Click-Control($Element) {
  if ($Element.Current.NativeWindowHandle -eq 0) {
    $Element.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
  } else {
    if (-not [NativeQA]::PostMessage([IntPtr]$Element.Current.NativeWindowHandle,0x00F5,[IntPtr]::Zero,[IntPtr]::Zero)) { throw 'Native button did not receive click.' }
  }
}
function Click-Main([string]$Id,[string]$Label) {
  $el = Wait-For { Find-One $window $automationId $Id } $Label
  if ($el.Current.IsOffscreen -or -not $el.Current.IsEnabled) { throw "$Label is not visible and enabled." }
  Click-Control $el
}
function Set-Text($Element,[string]$Text) {
  $pattern = $Element.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern)
  if ($pattern.Current.IsReadOnly) { throw 'Native edit control is read-only.' }
  $pattern.SetValue($Text)
}
function Fill-NativeDialog([string]$Title,[string]$Path,[string]$Button) {
  $dlg = Wait-For { Find-One ([System.Windows.Automation.AutomationElement]::RootElement) $name $Title } "$Title dialog"
  $edit = Wait-For {
    $item = Find-One $dlg $automationId '1148'
    if ($null -ne $item) {
      $pat = $null
      if ($item.TryGetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern,[ref]$pat)) { return $item }
    }
    $ct = [System.Windows.Automation.PropertyCondition]::new($ae::ControlTypeProperty,[System.Windows.Automation.ControlType]::Edit)
    foreach ($el in $dlg.FindAll($tree::Descendants,$ct)) {
      if (!$el.Current.IsOffscreen -and $el.Current.Name -match '^File name:?$|^Folder:?$') { return $el }
    }
  } "editable path in $Title"
  Set-Text $edit $Path
  $action = Wait-For { Find-One $dlg $name $Button } "$Button in $Title"
  Click-Control $action
}
function Save-Visible([string]$Path) {
  if ([NativeQA]::GetForegroundWindow() -ne $app.MainWindowHandle) { throw 'Folder Map was not the foreground window for screenshot.' }
  $box = $window.Current.BoundingRectangle
  if ($box.Width -le 0 -or $box.Height -le 0) { throw 'No actual window bounds.' }
  $bitmap = [Drawing.Bitmap]::new([int]$box.Width,[int]$box.Height)
  try {
    $graphics = [Drawing.Graphics]::FromImage($bitmap)
    try { $graphics.CopyFromScreen([int]$box.X,[int]$box.Y,0,0,$bitmap.Size) } finally {$graphics.Dispose()}
    $bitmap.Save($Path,[Drawing.Imaging.ImageFormat]::Png)
  } finally {$bitmap.Dispose()}
}

$fixture = Join-Path $env:RUNNER_TEMP ('foldermap-qa-' + [Guid]::NewGuid().ToString('n'))
New-Item -ItemType Directory -Path $fixture -ErrorAction Stop | Out-Null
New-Item -ItemType Directory -Path "$fixture\Suppliers\Kitchen" -Force | Out-Null
$notes = Join-Path $fixture ('Suppliers\Kitchen\Cabinet quote-' + [char]0x00E9 + '.txt')
'FOLDERMAP_SYNTHETIC_NOTEPAD_MARKER' | Set-Content -LiteralPath $notes -Encoding utf8
'OTHER_SYNTHETIC_FILE_BODY' | Set-Content -LiteralPath "$fixture\brief.txt" -Encoding utf8
$guide = Join-Path $env:RUNNER_TEMP ('Saved guide-' + [Guid]::NewGuid().ToString('n') + '.html')
$app = Start-Process -FilePath $Exe -PassThru
try {
  $null = Wait-For { $app.Refresh(); if ($app.HasExited) { throw 'Exact extracted EXE exited.' }; if ($app.MainWindowHandle -ne [IntPtr]::Zero) { $true } } 'main window'
  $window = $ae::FromHandle($app.MainWindowHandle)
  if ($window.Current.Name -ne 'Folder Map') { throw 'Unexpected main window title.' }
  if (-not [NativeQA]::SetForegroundWindow($app.MainWindowHandle)) { throw 'Could not activate exact extracted app.' }
  Click-Main '100' 'Choose folder'
  Fill-NativeDialog 'Choose a local folder' $fixture 'Select Folder'
  $null = Wait-For { $control=Find-One $window $automationId '101';if ($control -and $control.Current.IsEnabled) {$true} } 'selected folder'
  Click-Main '101' 'Explore'
  $null = Wait-For { $control=Find-One $window $automationId '102';if ($control -and $control.Current.IsEnabled) {$true} } 'scan finished'
  Set-Text (Find-One $window $automationId '103') 'suppliers/kitchen/cabinet quote'
  Click-Main '105' 'Show matches'
  $hit = Wait-For { Find-One $window $automationId '140' } 'matched original row'
  if ($hit.Current.Name -notlike 'Cabinet quote-*') { throw "Wrong filename selected: $($hit.Current.Name)" }
  Click-Control $hit
  $open = Wait-For { $o=Find-One $window $automationId '106';if ($o -and !$o.Current.IsOffscreen -and $o.Current.IsEnabled){$o} } 'Open original became available'
  [NativeQA]::GetDpiForWindow($app.MainWindowHandle) | Out-File (Join-Path $Evidence 'actual-window-dpi.txt')
  Save-Visible (Join-Path $Evidence 'folder-map-selected.png')
  Click-Control $open
  $note = Wait-For {
    Get-Process notepad -ErrorAction SilentlyContinue | Where-Object {$_.MainWindowTitle -like '*Cabinet quote-*'} | Select-Object -First 1
  } 'real Notepad window'
  $note.MainWindowTitle | Out-File (Join-Path $Evidence 'native-notepad-title.txt')
  $noteWindow=$ae::FromHandle($note.MainWindowHandle)
  $editType=[System.Windows.Automation.PropertyCondition]::new($ae::ControlTypeProperty,[System.Windows.Automation.ControlType]::Document)
  $document = $noteWindow.FindFirst($tree::Descendants,$editType)
  if ($null -eq $document) {
    $editType=[System.Windows.Automation.PropertyCondition]::new($ae::ControlTypeProperty,[System.Windows.Automation.ControlType]::Edit)
    $document = $noteWindow.FindFirst($tree::Descendants,$editType)
  }
  if ($null -eq $document) { throw 'Notepad content control not verified.' }
  $pattern=$null
  if ($document.TryGetCurrentPattern([System.Windows.Automation.TextPattern]::Pattern,[ref]$pattern)) { $actual=$pattern.DocumentRange.GetText(-1) }
  elseif ($document.TryGetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern,[ref]$pattern)) { $actual=$pattern.Current.Value }
  else { throw 'Notepad did not expose its content; no opening pass asserted.' }
  if ($actual -notmatch 'FOLDERMAP_SYNTHETIC_NOTEPAD_MARKER') { throw 'The expected fictional marker was not visible in Notepad.' }
  'PASS: native Notepad window contained the unique fixture marker.' | Out-File (Join-Path $Evidence 'native-original-open.txt')
  $null = [NativeQA]::SetForegroundWindow($app.MainWindowHandle)
  Click-Main '102' 'Save guide'
  Fill-NativeDialog 'Save folder guide' $guide 'Save'
  $null = Wait-For { Test-Path -LiteralPath $guide } 'native Save created the guide'
  $doc = Get-Content -LiteralPath $guide -Raw
  if ($doc -notmatch 'Cabinet quote-' -or $doc -match 'FOLDERMAP_SYNTHETIC_NOTEPAD_MARKER|OTHER_SYNTHETIC_FILE_BODY') { throw 'Saved guide did not preserve names only.' }
  Copy-Item -LiteralPath $guide -Destination (Join-Path $Evidence 'saved-fictional-guide.html')
  'PASS: real native folder choice, search, original open in Notepad, and native Save on the packaged Windows executable.'
} finally {
  if (-not $app.HasExited) { $null = $app.CloseMainWindow(); if (!$app.WaitForExit(5000)) { $app.Kill() } }
}
