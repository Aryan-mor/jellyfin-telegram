# Runs inside kino, which sets $exe, $arguments, $dir, $user and $boot in front of it.
$ErrorActionPreference = 'Stop'
$name = 'kino'
if (-not $boot -and (Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue)) {
    'kept'
    exit 0
}

$action = New-ScheduledTaskAction -Execute $exe -Argument $arguments -WorkingDirectory $dir
$settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -MultipleInstances IgnoreNew -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)
$settings.Hidden = $true
$logon = New-ScheduledTaskTrigger -AtLogOn -User $user
if (-not $boot) {
    $principal = New-ScheduledTaskPrincipal -UserId $user -LogonType Interactive -RunLevel Limited
    Register-ScheduledTask -TaskName $name -Action $action -Trigger $logon -Settings $settings -Principal $principal | Out-Null
    'made'
    exit 0
}

# S4U runs as this user before anybody signs in, and needs no saved password.
$principal = New-ScheduledTaskPrincipal -UserId $user -LogonType S4U -RunLevel Limited
$startup = New-ScheduledTaskTrigger -AtStartup
$startup.Delay = 'PT30S' # the network is not up at once
Register-ScheduledTask -TaskName $name -Action $action -Trigger @($startup, $logon) -Settings $settings -Principal $principal -Force | Out-Null

# An administrator made the task. Its user may still see, start and stop it.
$service = New-Object -ComObject Schedule.Service
$service.Connect()
$sid = (New-Object Security.Principal.NTAccount($user)).Translate([Security.Principal.SecurityIdentifier]).Value
$service.GetFolder('\').GetTask($name).SetSecurityDescriptor("D:(A;;FA;;;SY)(A;;FA;;;BA)(A;;GRGX;;;$sid)", 0)
'made'
