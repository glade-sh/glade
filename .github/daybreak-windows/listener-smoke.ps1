$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = [Security.Principal.WindowsPrincipal]::new($identity)
if ($principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
  throw 'Listener test must run without administrator membership'
}

# The runner's inherited TEMP/TMP point into the administrator's profile.
$env:USERPROFILE = [Environment]::GetFolderPath('UserProfile')
$env:LOCALAPPDATA = [Environment]::GetFolderPath('LocalApplicationData')
$env:APPDATA = [Environment]::GetFolderPath('ApplicationData')
$env:TEMP = Join-Path $PSScriptRoot 'temp'
$env:TMP = $env:TEMP
New-Item -ItemType Directory -Force $env:TEMP | Out-Null

& (Join-Path $PSScriptRoot 'listener-owner.test.exe') '-test.v'
$glade = Join-Path $PSScriptRoot 'glade.exe'
$project = Join-Path $PSScriptRoot 'project'
New-Item -ItemType Directory (Join-Path $project 'force-app') -Force | Out-Null
'{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}' |
  Set-Content -LiteralPath (Join-Path $project 'sfdx-project.json') -Encoding utf8NoBOM
Remove-Item Env:GLADE_SERVER_CAPABILITY -ErrorAction SilentlyContinue
Remove-Item Env:GLADE_SERVER_CAPABILITY_ADDR -ErrorAction SilentlyContinue

function Test-Listener([int] $Attempt, [string] $PriorCapability) {
  $log = Join-Path $PSScriptRoot "server-$Attempt.out"
  $errorLog = Join-Path $PSScriptRoot "server-$Attempt.err"
  $launch = @{
    FilePath = $glade
    ArgumentList = @('server', '--addr', '127.0.0.1:0', '--project', $project)
    WorkingDirectory = $project
    RedirectStandardOutput = $log
    RedirectStandardError = $errorLog
    PassThru = $true
  }
  $server = Start-Process @launch
  $credentialFile = $null
  try {
    for ($i = 0; $i -lt 120; $i++) {
      $server.Refresh()
      if ($server.HasExited) {
        Get-Content $errorLog | ForEach-Object { Write-Host $_ }
        throw "Listener exited before readiness with code $($server.ExitCode)"
      }
      $readyLine = Select-String -LiteralPath $log -Pattern '^Owner credentials  (.+)$' -ErrorAction SilentlyContinue | Select-Object -First 1
      if ($null -ne $readyLine) {
        $credentialFile = $readyLine.Matches[0].Groups[1].Value
        break
      }
      Start-Sleep -Milliseconds 250
    }
    if (-not $credentialFile) { throw 'Listener did not publish an owner credential record' }
    $record = Get-Content -LiteralPath $credentialFile -Raw | ConvertFrom-Json
    if ($record.origin -cnotmatch '^http://127\.0\.0\.1:[0-9]+$') { throw 'Expected a bound IPv4 loopback origin' }
    if ($record.capability -cnotmatch '^[A-Za-z0-9_-]{43}$') { throw 'Expected a generated owner capability' }
    if ($record.capability -ceq $PriorCapability) { throw 'Listener restart reused its capability' }
    $request = @{
      Uri = $record.origin + '/services/data'
      NoProxy = $true
      MaximumRedirection = 0
      TimeoutSec = 8
      SkipHttpErrorCheck = $true
    }
    $plain = Invoke-WebRequest @request
    if ($plain.StatusCode -ne 401) { throw "Unauthenticated request returned $($plain.StatusCode)" }
    $authenticated = Invoke-WebRequest @request -Headers @{ 'X-Glade-Capability' = $record.capability }
    if ($authenticated.StatusCode -ne 200 -or $authenticated.Content -notmatch 'v65\.0') {
      throw "Owner capability request returned $($authenticated.StatusCode)"
    }
    Write-Host "Standard-user private listener start $Attempt authenticated successfully."
    return [string] $record.capability
  } finally {
    Stop-Process -Id $server.Id -ErrorAction SilentlyContinue
    $server.WaitForExit()
    if ($credentialFile -and (Test-Path -LiteralPath $credentialFile)) {
      Remove-Item -LiteralPath $credentialFile -Force
    }
  }
}

$first = Test-Listener -Attempt 1 -PriorCapability ''
$null = Test-Listener -Attempt 2 -PriorCapability $first
