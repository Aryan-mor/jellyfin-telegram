# Replace the installed program with this folder's build.
# Settings, data and library in %LOCALAPPDATA%\kino stay.
#   pnpm run install:dev

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

$dir = Join-Path $env:LOCALAPPDATA 'kino'
$installed = Join-Path $dir 'kino.exe'
$built = Join-Path $root 'bin\kino.exe'
New-Item -ItemType Directory -Force (Split-Path $built) | Out-Null
New-Item -ItemType Directory -Force $dir | Out-Null

$ldflags = @()
$local = Join-Path $root '.build.local'
if (Test-Path $local) {
    $vars = @{}
    foreach ($line in Get-Content $local) {
        if ($line -match '^\s*#' -or $line -notmatch '=') { continue }
        $key, $value = $line.Split('=', 2)
        $vars[$key.Trim()] = $value.Trim()
    }
    $pkg = 'github.com/Aryan-mor/kino/internal/config'
    if ($vars.DefaultAPIID -and $vars.DefaultAPIHash) {
        $ldflags = "-X ${pkg}.DefaultAPIID=$($vars.DefaultAPIID) -X ${pkg}.DefaultAPIHash=$($vars.DefaultAPIHash)"
    }
}

Write-Host "building $built"
if ($ldflags) {
    & go build -ldflags $ldflags -o $built ./cmd/kino
} else {
    & go build -o $built ./cmd/kino
}
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "stopping the installed copy"
# After "kino autostart" Windows runs kino outside this session, and only its task can stop it.
$running = Get-ScheduledTask -TaskName 'kino' -ErrorAction SilentlyContinue | Where-Object State -eq 'Running'
if ($running) {
    $running | Stop-ScheduledTask
    for ($i = 0; $i -lt 40 -and (Get-Process -Name 'kino' -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Milliseconds 250 }
}
Get-Process -Name 'kino' -ErrorAction SilentlyContinue | Stop-Process -Force
$deadline = (Get-Date).AddSeconds(20)
do {
    $busy = Get-NetTCPConnection -LocalPort 8097 -State Listen -ErrorAction SilentlyContinue
    if (-not $busy) { break }
    Start-Sleep -Milliseconds 400
} while ((Get-Date) -lt $deadline)
if (Get-NetTCPConnection -LocalPort 8097 -State Listen -ErrorAction SilentlyContinue) {
    throw 'Port 8097 is still in use. Stop whatever is listening there, then run this again.'
}

Copy-Item -Force $built $installed

# A task that already runs this program stays: "kino autostart" may have made it start with the computer.
$task = 'kino'
$existing = Get-ScheduledTask -TaskName $task -ErrorAction SilentlyContinue
if (-not $existing -or $existing.Actions[0].Execute -ne $installed) {
    $action = New-ScheduledTaskAction -Execute $installed -Argument 'serve' -WorkingDirectory $dir
    $trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
    $settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -MultipleInstances IgnoreNew -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)
    $settings.Hidden = $true
    try {
        Register-ScheduledTask -TaskName $task -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
    } catch {
        if (-not $existing) { throw }
        # An administrator made the task for a program in another folder. Only an administrator may change it.
        Write-Host "The start with Windows still belongs to $($existing.Actions[0].Execute)"
        Write-Host "To change it to this one, run: & '$installed' autostart"
    }
}

Write-Host "starting $installed"
Start-Process -FilePath $installed -ArgumentList 'serve' -WorkingDirectory $dir -WindowStyle Hidden
Write-Host 'Installed. Settings were kept.'
Write-Host 'Settings: open the Kino app, or run: pnpm desktop:dev'
