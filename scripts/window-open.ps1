# Pictures of the opened window on Windows, and of a search typed in Persian. Part of window-open.sh.
param([string]$Out)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms, System.Drawing, Microsoft.VisualBasic
function Save-Screen([string]$Name) {
    $s = [Windows.Forms.SystemInformation]::VirtualScreen
    $b = New-Object Drawing.Bitmap $s.Width, $s.Height
    [Drawing.Graphics]::FromImage($b).CopyFromScreen($s.Location, [Drawing.Point]::Empty, $s.Size)
    $b.Save("$Out\$Name.png")
}
$window = Get-Process claude-switcher-window
$window | Format-List MainWindowTitle, Path, FileVersion, WorkingSet64
$runtime = ($window.Modules | Where-Object ModuleName -eq 'vcruntime140.dll').FileName
if ($runtime -notlike "$env:LOCALAPPDATA\*") { throw "It runs on the C runtime of this computer, not its own: $runtime" }
Save-Screen 'opened'
[Microsoft.VisualBasic.Interaction]::AppActivate($window.Id)
[Windows.Forms.SendKeys]::SendWait('^f')
Start-Sleep 1
[Windows.Forms.SendKeys]::SendWait(-join [char[]](0x62F, 0x633, 0x62A, 0x648, 0x631)) # "recipe"
Start-Sleep 1
Save-Screen 'typed'
