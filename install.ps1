# One-step installer for Windows.
#   irm https://github.com/Aryan-mor/kino/releases/latest/download/install.ps1 -OutFile $env:TEMP\kino-install.ps1; & $env:TEMP\kino-install.ps1
# It downloads the latest build into %LOCALAPPDATA%\kino, makes it start at logon,
# and installs the desktop app, where the setup happens. Run it again to update; your settings and
# library are kept.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

# The desktop app sets JFTG_NO_APP when it installs the service itself. It opens this window, which
# would close before a person can read the error.
$fromApp = $env:JFTG_NO_APP -eq '1'
trap {
  Write-Host "Install failed: $_"
  if ($fromApp) { Read-Host 'Press Enter to close' | Out-Null }
  exit 1
}

# Save-Url downloads one file and draws a progress bar. Invoke-WebRequest's own bar
# makes the download very slow, so this reads the stream itself.
function Save-Url([string]$url, [string]$dest) {
  $req = [System.Net.HttpWebRequest]::Create($url)
  $req.UserAgent = 'kino'
  $req.AllowAutoRedirect = $true
  $res = $req.GetResponse()
  try {
    $total = $res.ContentLength
    $stream = $res.GetResponseStream()
    $output = [System.IO.File]::Create($dest)
    try {
      $buf = New-Object byte[] 65536
      $done = [int64]0
      $shown = -1
      while (($n = $stream.Read($buf, 0, $buf.Length)) -gt 0) {
        $output.Write($buf, 0, $n)
        $done += $n
        if ($total -gt 0) {
          $pct = [int](100 * $done / $total)
          if ($pct -ne $shown -and ($pct % 5 -eq 0 -or $pct -eq 100)) {
            $shown = $pct
            $filled = [int](28 * $pct / 100)
            $bar = ('#' * $filled).PadRight(28, '-')
            Write-Host -NoNewline ("`r[{0}] {1,3}%  Downloading" -f $bar, $pct)
          }
        }
      }
    } finally {
      $output.Close()
      $stream.Close()
    }
  } finally {
    $res.Close()
  }
}

$repo = 'Aryan-mor/kino'
$dir = Join-Path $env:LOCALAPPDATA 'kino'
$exe = Join-Path $dir 'kino.exe'
New-Item -ItemType Directory -Force $dir | Out-Null
# An existing settings file means this run is an update.
$updating = Test-Path (Join-Path $dir '.env')

# A later run with no channel set stays on the channel already installed.
$channelFile = Join-Path $dir 'channel'
$channel = $env:JFTG_CHANNEL
if (-not $channel -and (Test-Path $channelFile)) { $channel = (Get-Content $channelFile -Raw).Trim() }
if ($channel -ne 'nightly') { $channel = 'stable' }
Set-Content -Path $channelFile -Value $channel -Encoding ascii

Write-Host "Downloading kino ($channel)..."
# After "kino autostart" Windows runs kino outside this session, and only its task can stop it.
$running = Get-ScheduledTask -TaskName 'kino' -ErrorAction SilentlyContinue | Where-Object State -eq 'Running'
if ($running) {
  $running | Stop-ScheduledTask
  for ($i = 0; $i -lt 40 -and (Get-Process -Name 'kino' -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Milliseconds 250 }
}
Get-Process -Name 'kino' -ErrorAction SilentlyContinue | Stop-Process -Force
$zip = Join-Path $env:TEMP 'kino.zip'
if ($channel -eq 'nightly') {
  # The releases page, not the API. The API rate limit made this installer fail.
  $atom = Invoke-WebRequest -Headers @{ 'User-Agent' = 'kino' } -Uri "https://github.com/$repo/releases.atom" -UseBasicParsing
  $found = [regex]::Match($atom.Content, 'v\d+\.\d+\.\d+-nightly\.\d+')
  if (-not $found.Success) { throw 'No nightly release yet.' }
  $tag = $found.Value
  $release = "https://github.com/$repo/releases/download/$tag"
} else {
  $release = "https://github.com/$repo/releases/latest/download"
}
Save-Url "$release/kino-windows-amd64.zip" $zip
Write-Host ''
Expand-Archive $zip -DestinationPath $dir -Force
Remove-Item $zip

# Start at logon, from the install folder (the program keeps .env, data and library there).
# A task that already runs this program stays: "kino autostart" may have made it start with the computer.
$task = 'kino'
$existing = Get-ScheduledTask -TaskName $task -ErrorAction SilentlyContinue
if (-not $existing -or $existing.Actions[0].Execute -ne $exe) {
  $action = New-ScheduledTaskAction -Execute $exe -Argument 'serve' -WorkingDirectory $dir
  $trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
  $settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -MultipleInstances IgnoreNew -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)
  $settings.Hidden = $true
  try {
    Register-ScheduledTask -TaskName $task -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
  } catch {
    if (-not $existing) { throw }
    # An administrator made the task for a program in another folder. Only an administrator may change it.
    Write-Host "The start with Windows still belongs to $($existing.Actions[0].Execute)"
    Write-Host "To change it to this one, run: & '$exe' autostart"
  }
}

# Older versions opened the settings in the browser with this shortcut.
foreach ($folder in @([Environment]::GetFolderPath('Desktop'), [Environment]::GetFolderPath('Programs'))) {
  if ($folder) { Remove-Item (Join-Path $folder 'kino panel.url') -ErrorAction SilentlyContinue }
}

Write-Host 'Starting the service. It keeps running in the background.'
Start-Process -FilePath $exe -ArgumentList 'serve' -WorkingDirectory $dir -WindowStyle Hidden

if ($fromApp) {
  Write-Host 'Done. Go back to the Kino app.'
  exit 0
}

Write-Host 'Downloading the Kino app...'
$setup = Join-Path $env:TEMP 'kino-desktop-setup.exe'
try {
  Save-Url "$release/kino-desktop-windows-x64.exe" $setup
  Write-Host ''
  # The installer adds the shortcuts and opens the app.
  Start-Process -FilePath $setup
} catch {
  Write-Host ''
  Write-Host "The service is installed, but the app could not be installed: $($_.Exception.Message)"
  Write-Host "Get it from https://github.com/$repo/releases"
  exit 1
}
if ($updating) {
  Write-Host 'Update installed. The app opens in a moment.'
} else {
  Write-Host 'Done. The app opens in a moment and takes you through the setup.'
}
