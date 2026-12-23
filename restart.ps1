# Stop the running server and start it again from this folder.
# Double-click restart.cmd, or:  powershell -File .\restart.ps1
# Add -Build to compile first:   powershell -File .\restart.ps1 -Build

param([switch]$Build)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

$exe = Join-Path $root 'bin\kino.exe'
if (-not (Test-Path $exe)) {
    $exe = Join-Path $root 'kino.exe'
}

if ($Build -or -not (Test-Path $exe)) {
    Write-Host "building $exe"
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
    if ($ldflags) {
        & go build -ldflags $ldflags -o $exe ./cmd/kino
    } else {
        & go build -o $exe ./cmd/kino
    }
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

# A copy without a command serves too. The other commands end by themselves.
function Get-RunningServer {
    Get-CimInstance Win32_Process -Filter "Name = 'kino.exe'" |
        Where-Object { $_.CommandLine -notmatch '\s(check|bench|autostart)(\s|$)' }
}

foreach ($server in Get-RunningServer) {
    Write-Host "stopping $($server.ProcessId)"
    $process = Get-Process -Id $server.ProcessId -ErrorAction SilentlyContinue
    if (-not $process) { continue }
    Stop-Process -InputObject $process -Force
    if (-not $process.WaitForExit(20000)) {
        throw "kino ($($server.ProcessId)) is still running. Close it, then run this again."
    }
}

Write-Host "starting $exe"
# The task keeps kino hidden and brings it back after a crash. Without one, kino makes it now.
$task = Get-ScheduledTask -TaskName 'kino' -ErrorAction SilentlyContinue
$started = $false
if ($task -and $task.Actions[0].Execute -eq $exe) {
    try { $task | Start-ScheduledTask; $started = $true } catch { Write-Host "the task did not start: $_" }
}
if (-not $started) {
    Start-Process -FilePath $exe -ArgumentList 'serve' -WorkingDirectory $root -WindowStyle Hidden
}

Start-Sleep -Seconds 5
if (-not (Get-RunningServer | Where-Object { $_.ExecutablePath -eq $exe })) {
    throw 'kino stopped at once. The reason is at the end of data\kino.log.'
}
Write-Host 'kino runs in the background. This window can be closed. Log: data\kino.log'
