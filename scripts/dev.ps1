# Open Kino Dev: build and start the dev service, then open the app with the green icon.
#   pnpm dev
# Add -Shortcut to put "Kino Dev" on the desktop instead: pnpm dev:shortcut

param([switch]$Shortcut)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot

if ($Shortcut) {
    $file = Join-Path ([Environment]::GetFolderPath('Desktop')) 'Kino Dev.lnk'
    $link = (New-Object -ComObject WScript.Shell).CreateShortcut($file)
    $link.TargetPath = Join-Path $PSHOME 'powershell.exe'
    $link.Arguments = "-NoProfile -ExecutionPolicy Bypass -File `"$PSCommandPath`""
    $link.WorkingDirectory = $root
    $link.IconLocation = Join-Path $root 'desktop\build\icon-dev.ico'
    $link.WindowStyle = 7 # minimized
    $link.Save()
    Write-Host "made $file"
    return
}

try {
    & (Join-Path $root 'restart.ps1') -Build
    if ($LASTEXITCODE) { throw 'the dev service was not built' }
    & pnpm --dir (Join-Path $root 'desktop') dev
    if ($LASTEXITCODE) { throw 'the dev app stopped with an error' }
} catch {
    Write-Host "Kino Dev did not start: $_"
    Read-Host 'Press Enter to close' | Out-Null
    exit 1
}
