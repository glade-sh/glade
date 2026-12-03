param([Parameter(Mandatory)][string] $BinaryDirectory)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$suffix = [Guid]::NewGuid().ToString('N').Substring(0, 12)
$username = 'gladesmoke-' + $suffix.Substring(0, 8)
$directory = Join-Path $env:SystemDrive ('\glade-smoke-' + $suffix)
$machineUser = "$env:COMPUTERNAME\$username"
$password = ConvertTo-SecureString ('G1!' + [Guid]::NewGuid().ToString('N')) -AsPlainText -Force
$credential = [PSCredential]::new($machineUser, $password)
$user = $null
try {
  New-Item -ItemType Directory $directory | Out-Null
  $user = New-LocalUser -Name $username -Password $password -Description 'Disposable Glade Windows smoke account'
  $users = Get-LocalGroup -SID 'S-1-5-32-545'
  if (-not (Get-LocalGroupMember -Group $users | Where-Object { $_.SID -eq $user.SID })) {
    Add-LocalGroupMember -Group $users -Member $user
  }
  icacls.exe $directory /grant ("${machineUser}:(OI)(CI)M") | Out-Null
  Copy-Item (Join-Path $BinaryDirectory 'glade.exe') $directory
  Copy-Item (Join-Path $BinaryDirectory 'listener-owner.test.exe') $directory
  Copy-Item (Join-Path $PSScriptRoot 'listener-smoke.ps1') $directory
  $stdout = Join-Path $directory 'stdout.log'
  $stderr = Join-Path $directory 'stderr.log'
  $entrypoint = Join-Path $directory 'listener-smoke.ps1'
  $launch = @{
    FilePath = (Get-Process -Id $PID).Path
    Credential = $credential
    LoadUserProfile = $true
    WorkingDirectory = $directory
    ArgumentList = @('-NoProfile', '-NonInteractive', '-ExecutionPolicy', 'RemoteSigned', '-File', $entrypoint)
    RedirectStandardOutput = $stdout
    RedirectStandardError = $stderr
    Wait = $true
    PassThru = $true
  }
  $process = Start-Process @launch
  if (Test-Path $stdout) { Get-Content $stdout }
  if (Test-Path $stderr) { Get-Content $stderr }
  if ($process.ExitCode -ne 0) { throw "Standard-user native checks failed with exit code $($process.ExitCode)" }
} finally {
  if ($null -ne $user) {
    Remove-LocalUser -Name $username
  }
  if (Test-Path -LiteralPath $directory) {
    Remove-Item -LiteralPath $directory -Force -Recurse
  }
}
