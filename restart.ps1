# Stop the dev service and start it again. It lives in .dev, with its own settings, data and port,
# so the installed Kino (%LOCALAPPDATA%\kino, port 8099) keeps running and stays as it is.
# Double-click restart.cmd, or:  powershell -File .\restart.ps1
# Add -Build to compile first:   powershell -File .\restart.ps1 -Build
# Add -Stop to only stop it:     powershell -File .\restart.ps1 -Stop

param([switch]$Build, [switch]$Stop)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

$dir = Join-Path $root '.dev'
# Not kino.exe: the installer and the updater of the installed Kino stop every process with that name.
$exe = Join-Path $dir 'kino-dev.exe'
$settingsFile = Join-Path $dir '.env'

function Get-DevServer {
    Get-Process -Name 'kino-dev' -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe }
}

function Stop-DevServer {
    foreach ($server in Get-DevServer) {
        Write-Host "stopping $($server.Id)"
        Stop-Process -InputObject $server -Force
        if (-not $server.WaitForExit(20000)) {
            throw "kino-dev ($($server.Id)) is still running. Close it, then run this again."
        }
    }
}

if ($Stop) {
    Stop-DevServer
    return
}

New-Item -ItemType Directory -Force $dir | Out-Null
if (-not (Test-Path $settingsFile)) {
    # Loopback only, so TVs and phones keep finding the installed Kino. Use 0.0.0.0:8100 to test with them.
    Set-Content -Path $settingsFile -Encoding ascii -Value 'GATEWAY_LISTEN=127.0.0.1:8100', 'KINO_AUTOSTART=false'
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

Stop-DevServer
Write-Host "starting $exe"
Start-Process -FilePath $exe -ArgumentList 'serve' -WorkingDirectory $dir -WindowStyle Hidden

Start-Sleep -Seconds 5
if (-not (Get-DevServer)) {
    throw 'kino-dev stopped at once. The reason is at the end of .dev\data\kino.log.'
}
Write-Host 'The dev service runs in the background. This window can be closed. Log: .dev\data\kino.log'
