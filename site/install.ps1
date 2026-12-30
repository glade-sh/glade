# Glade installer for Windows. The Windows form of install.sh.
#
#   irm https://glade.sh/install.ps1 | iex
#
# Settings are environment variables, as for install.sh:
#   GLADE_VERSION              vX.Y.Z (default: latest)
#   GLADE_INSTALL_DIR          folder for glade.exe (default: %LOCALAPPDATA%\Programs\glade\bin)
#   GLADE_HOME                 folder for the packaged toolchain (default: %USERPROFILE%\.local\share\glade)
#   GLADE_DOWNLOAD_BASE        download host (default: https://downloads.glade.sh)
#   GLADE_GITHUB_TOKEN         token for the GitHub fallback (also GH_TOKEN, GITHUB_TOKEN)
#   GLADE_REQUIRE_PROVENANCE   1, true or yes: stop unless the GitHub CLI verifies the release
#   GLADE_NO_MODIFY_PATH       1: leave the user PATH as it is
#   GLADE_UNINSTALL            1: remove Glade (or run the saved script with -Uninstall)
#
# The installer writes down each file and folder it creates, in
# .glade-install-record beside them. Updates and uninstalls touch only those: a
# file only while it has the bytes that were installed, a folder only when it is
# empty. The PATH entry is removed only when the installer added it.

& {
    param([string[]]$Arguments)
    Set-StrictMode -Version 2.0
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'

    $repo = 'glade-sh/glade'
    $apiBase = "https://api.github.com/repos/$repo"
    $packaged = @('third_party', 'lwcruntime', 'editor')
    $recordName = '.glade-install-record'
    $recordHeader = 'glade-install-record 1'
    # A table, so that functions can set it without a variable in the caller's session.
    $state = @{ DownloadError = '' }

    function Stop-Install([string]$Message) { throw "glade install: $Message" }

    function Get-Setting([string]$Name, [string]$Default) {
        $value = [Environment]::GetEnvironmentVariable($Name)
        if ([string]::IsNullOrEmpty($value)) { return $Default }
        return $value
    }

    function Test-Entry([string]$Path) {
        return ([System.IO.File]::Exists($Path) -or [System.IO.Directory]::Exists($Path))
    }

    # True for a symbolic link, a junction or another reparse point.
    function Test-Link([string]$Path) {
        try { return (([int][System.IO.File]::GetAttributes($Path) -band [int][System.IO.FileAttributes]::ReparsePoint) -ne 0) }
        catch [System.IO.FileNotFoundException] { return $false }
        catch [System.IO.DirectoryNotFoundException] { return $false }
    }

    function New-Suffix { return [Guid]::NewGuid().ToString('N').Substring(0, 8) }

    # A new folder that only the current user can open, for a parent that others
    # can write to. It has its access list from the moment it exists.
    function New-PrivateFolder([string]$Parent) {
        $user = [System.Security.Principal.WindowsIdentity]::GetCurrent().User
        $security = New-Object System.Security.AccessControl.DirectorySecurity
        $security.SetOwner($user)
        $security.SetAccessRuleProtection($true, $false)
        $security.AddAccessRule((New-Object System.Security.AccessControl.FileSystemAccessRule($user, 'FullControl', 'ContainerInherit, ObjectInherit', 'None', 'Allow')))
        $folder = Join-Path $Parent ('glade-install-' + [Guid]::NewGuid().ToString('N'))
        if (Test-Entry $folder) { Stop-Install "$folder exists already" }
        [void][System.IO.Directory]::CreateDirectory($folder, $security)
        $found = [System.IO.Directory]::GetAccessControl($folder)
        $rules = @($found.GetAccessRules($true, $true, [System.Security.Principal.SecurityIdentifier]))
        if ($rules.Count -ne 1 -or $rules[0].IdentityReference -ne $user -or $found.GetOwner([System.Security.Principal.SecurityIdentifier]) -ne $user) {
            Stop-Install "$folder is not private to you"
        }
        return $folder
    }

    # $null passed to SetEnvironmentVariable is an empty string, which newer
    # PowerShell stores instead of removing the variable.
    function Set-ProcessVariable([string]$Name, $Value) {
        if ($null -eq $Value) { Remove-Item -LiteralPath "Env:$Name" -ErrorAction SilentlyContinue }
        else { [Environment]::SetEnvironmentVariable($Name, [string]$Value) }
    }

    function Write-Text([string]$Path, [string]$Text) {
        [System.IO.File]::WriteAllText($Path, $Text, (New-Object System.Text.UTF8Encoding($false)))
    }

    # Antivirus scanners hold new files open for a moment, so renames retry.
    function Move-Entry([string]$From, [string]$To) {
        for ($attempt = 1; ; $attempt++) {
            try {
                if ([System.IO.Directory]::Exists($From)) { [System.IO.Directory]::Move($From, $To) }
                else { [System.IO.File]::Move($From, $To) }
                return
            } catch {
                if ($attempt -ge 20) {
                    Stop-Install "could not move $From to $To. Close programs that use it, such as a running glade or VS Code, then retry. $($_.Exception.Message)"
                }
                Start-Sleep -Milliseconds 250
            }
        }
    }

    # Only for folders the installer made for itself: downloads and transactions.
    function Remove-Entry([string]$Path) {
        if ([System.IO.Directory]::Exists($Path)) {
            foreach ($file in [System.IO.Directory]::GetFiles($Path, '*', [System.IO.SearchOption]::AllDirectories)) {
                [System.IO.File]::SetAttributes($file, [System.IO.FileAttributes]::Normal)
            }
            [System.IO.Directory]::Delete($Path, $true)
        } elseif ([System.IO.File]::Exists($Path)) {
            [System.IO.File]::Delete($Path)
        }
    }

    # Windows cannot delete a program that is running, but it can rename it.
    # A renamed program is removed by the next install or uninstall.
    function Remove-Program([string]$Path) {
        if (-not [System.IO.File]::Exists($Path)) { return }
        try { [System.IO.File]::Delete($Path) }
        catch {
            $aside = Join-Path ([System.IO.Path]::GetDirectoryName($Path)) ('glade.exe.old-' + (New-Suffix))
            if ($Path -notlike '*glade.exe.old-*') { Move-Entry $Path $aside }
        }
    }

    function Remove-OldPrograms([string]$Folder) {
        if (-not [System.IO.Directory]::Exists($Folder)) { return }
        foreach ($old in [System.IO.Directory]::GetFiles($Folder, 'glade.exe.old-*')) {
            if ([System.IO.Path]::GetFileName($old) -notmatch '^glade\.exe\.old-[0-9a-f]{8}$') { continue }
            try { [System.IO.File]::Delete($old) } catch { }
        }
    }

    # --- locks. Byte 0 of .install.lock is the lock glade itself takes. ---

    # The marker is written into the lock file, so the file must be the lock and
    # nothing else: no link, no second name, and no content but the marker.
    function Open-Lock([string]$Path) {
        $refusal = "Nothing was changed. Move the file away or choose another folder, then retry."
        if ([System.IO.Directory]::Exists($Path) -or (Test-Link $Path)) { Stop-Install "the installation lock $Path is a folder or a link. $refusal" }
        $stream = New-Object System.IO.FileStream($Path, [System.IO.FileMode]::OpenOrCreate, [System.IO.FileAccess]::ReadWrite, [System.IO.FileShare]::ReadWrite)
        $usable = $false
        try {
            $waited = 0
            $locked = $false
            while (-not $locked) {
                try { $stream.Lock(0, 1); $locked = $true }
                catch [System.IO.IOException] {
                    if ($waited -eq 8) { Write-Host 'glade install: waiting for a running glade to finish with the toolchain' }
                    if ($waited -ge 2400) { Stop-Install "the installation lock $Path stayed busy. Close running glade programs and retry." }
                    Start-Sleep -Milliseconds 250
                    $waited++
                }
            }
            $links = [Glade.InstallNativeV1]::Links($stream.SafeFileHandle)
            if ($links -ne 1) { Stop-Install "the installation lock $Path has $links names (hard links), so its content may belong to another file. $refusal" }
            if ($stream.Length -gt 1) { Stop-Install "the installation lock $Path has content that is not Glade's. $refusal" }
            $usable = $true
        } finally {
            if (-not $usable) { $stream.Dispose() }
        }
        return $stream
    }

    function Close-Lock($Stream) {
        if ($null -eq $Stream) { return }
        try { $Stream.Unlock(0, 1) } catch { }
        $Stream.Dispose()
    }

    function Get-Marker($Stream) {
        $Stream.Position = 0
        $byte = $Stream.ReadByte()
        if ($byte -le 0) { return '' }
        return [string][char]$byte
    }

    function Set-Marker($Stream, [string]$Marker) {
        if ((Get-Marker $Stream) -ceq $Marker) { return }
        $Stream.SetLength(0)
        $Stream.Position = 0
        if ($Marker) { $Stream.WriteByte([byte][char]$Marker) }
        $Stream.Flush($true)
    }

    # --- records: what the installer wrote ---

    function New-Record { return @{ Files = @{}; Folders = @{}; PathAdded = $false } }

    function Get-ParentName([string]$Name) {
        $slash = $Name.LastIndexOf('/')
        if ($slash -lt 0) { return '' }
        return $Name.Substring(0, $slash)
    }

    # A name in a record or an archive must stay below the folder it is for.
    function Test-SafeName([string]$Name) {
        if (-not $Name -or $Name.Contains('\') -or $Name.Contains(':')) { return $false }
        foreach ($part in ($Name -split '/')) { if (-not $part -or $part -eq '.' -or $part -eq '..') { return $false } }
        return $true
    }

    # $Tops are the names a record may start with. No record is $null.
    function Read-Record([string]$Path, [string[]]$Tops) {
        if (-not (Test-Entry $Path)) { return $null }
        $refusal = "$Path is not a record of this installer. Nothing was changed. Move it away or choose another folder, then retry."
        if ([System.IO.Directory]::Exists($Path) -or (Test-Link $Path)) { Stop-Install $refusal }
        $lines = @([System.IO.File]::ReadAllLines($Path))
        if ($lines.Count -eq 0 -or $lines[0] -cne $recordHeader) { Stop-Install $refusal }
        $record = New-Record
        for ($i = 1; $i -lt $lines.Count; $i++) {
            $line = $lines[$i]
            if ($line -ceq '') { continue }
            if ($line -ceq 'path-added') { $record['PathAdded'] = $true; continue }
            if ($line -cmatch '^file ([0-9a-f]{64}) (.+)$') { $digest = $Matches[1]; $name = $Matches[2]; $record['Files'][$name] = $digest }
            elseif ($line -cmatch '^folder (.+)$') { $name = $Matches[1]; $record['Folders'][$name] = $true }
            else { Stop-Install $refusal }
            if (-not (Test-SafeName $name) -or $Tops -notcontains ($name -split '/')[0]) { Stop-Install $refusal }
        }
        return $record
    }

    function Write-Record([string]$Path, $Record) {
        $lines = New-Object System.Collections.Generic.List[string]
        $lines.Add($recordHeader)
        if ($Record['PathAdded']) { $lines.Add('path-added') }
        foreach ($name in @($Record['Folders'].Keys | Sort-Object)) { $lines.Add("folder $name") }
        foreach ($name in @($Record['Files'].Keys | Sort-Object)) { $lines.Add("file $($Record['Files'][$name]) $name") }
        # Written beside the old one first: a stop in between leaves a whole record.
        $new = "$Path.new"
        Write-Text $new (($lines -join "`n") + "`n")
        if ([System.IO.File]::Exists($Path)) { [System.IO.File]::Replace($new, $Path, [NullString]::Value) }
        else { [System.IO.File]::Move($new, $Path) }
    }

    # Removes what $Record lists below $Root, and nothing else. $Top limits it to
    # one of the folders in $Root. A folder that is a link now is not entered.
    function Remove-Owned([string]$Root, $Record, [string]$Top) {
        $folders = @($Record['Folders'].Keys | Where-Object { -not $Top -or ($_ -split '/')[0] -eq $Top } | Sort-Object { $_.Length })
        $skipped = @{}
        foreach ($folder in $folders) {
            if ($skipped.ContainsKey((Get-ParentName $folder)) -or (Test-Link (Join-Path $Root $folder.Replace('/', '\')))) { $skipped[$folder] = $true }
        }
        foreach ($name in @($Record['Files'].Keys)) {
            if ($Top -and ($name -split '/')[0] -ne $Top) { continue }
            if ($skipped.ContainsKey((Get-ParentName $name))) { continue }
            $path = Join-Path $Root $name.Replace('/', '\')
            if (-not [System.IO.File]::Exists($path) -or (Test-Link $path)) { continue }
            if ((Get-FileSha256 $path) -cne $Record['Files'][$name]) { continue }
            [System.IO.File]::SetAttributes($path, [System.IO.FileAttributes]::Normal)
            [System.IO.File]::Delete($path)
        }
        [array]::Reverse($folders)
        foreach ($folder in $folders) {
            $path = Join-Path $Root $folder.Replace('/', '\')
            if ($skipped.ContainsKey($folder) -or -not [System.IO.Directory]::Exists($path)) { continue }
            if ([System.IO.Directory]::GetFileSystemEntries($path).Length -eq 0) { [System.IO.Directory]::Delete($path, $false) }
        }
    }

    # Clears $Root\$Name for a move. What the installer did not write is kept in
    # a folder of its own in $Share.
    function Clear-Owned([string]$Root, [string]$Name, $Record, [string]$Share) {
        $path = Join-Path $Root $Name
        if ($null -ne $Record) { Remove-Owned $Root $Record $Name }
        if (-not (Test-Entry $path)) { return }
        $kept = Join-Path $Share ('kept-by-glade-install-' + (New-Suffix))
        [void][System.IO.Directory]::CreateDirectory($kept)
        Move-Entry $path (Join-Path $kept $Name)
        Write-Host "glade install: files in $Name that the installer did not write, or that changed since, are now in $(Join-Path $kept $Name)"
    }

    # --- transaction. The names match install.sh, which glade also looks for. ---

    # Undoes an installation that did not finish, or tidies up one that did.
    function Restore-Transaction([string]$Txn, [string]$Share, [string]$InstallDir) {
        if (-not [System.IO.Directory]::Exists($Txn)) { return }
        $dirFile = Join-Path $Txn 'install-dir'
        if (-not [System.IO.File]::Exists($dirFile)) {
            # It is the first file of a transaction, so without it the folder is empty.
            if ([System.IO.Directory]::GetFileSystemEntries($Txn).Length -ne 0) { Stop-Install "$Txn is not a transaction of this installer. Move it away, then retry." }
            [System.IO.Directory]::Delete($Txn, $false)
            return
        }
        $recorded = [System.IO.File]::ReadAllText($dirFile).TrimEnd("`r", "`n")
        if ($recorded -ne $InstallDir) {
            Stop-Install "recover the previous installation using its original executable directory: $recorded"
        }
        $id = [System.IO.Path]::GetFileName($Txn)
        $stage = Join-Path $InstallDir "$id.stage.exe"
        $backup = Join-Path $InstallDir "$id.backup"
        $exe = Join-Path $InstallDir 'glade.exe'
        $backupRoot = Join-Path $Txn 'backup'
        if ([System.IO.File]::Exists((Join-Path $Txn 'started'))) {
            $names = @([System.IO.File]::ReadAllLines((Join-Path $Txn 'names')) | Where-Object { $_ })
            foreach ($name in $names) { if ($packaged -notcontains $name) { Stop-Install "invalid recovery record in $Txn" } }
            if ([System.IO.File]::Exists((Join-Path $Txn 'committed'))) {
                $oldShare = Read-Record (Join-Path $Txn 'old-share-record') $packaged
                foreach ($name in $names) { Clear-Owned $backupRoot $name $oldShare $Share }
            } else {
                $newShare = Read-Record (Join-Path $Txn 'new-share-record') $packaged
                $newProgram = Read-Record (Join-Path $Txn 'new-program-record') @('glade.exe')
                foreach ($name in $names) {
                    $target = Join-Path $Share $name
                    $saved = Join-Path $backupRoot $name
                    if (Test-Entry $saved) {
                        Clear-Owned $Share $name $newShare $Share
                        Move-Entry $saved $target
                    } elseif (-not [System.IO.File]::Exists((Join-Path $Txn "had-$name"))) {
                        Remove-Owned $Share $newShare $name
                    }
                }
                if ([System.IO.File]::Exists($backup)) {
                    Remove-Program $exe
                    Move-Entry $backup $exe
                } elseif (-not [System.IO.File]::Exists((Join-Path $Txn 'had-binary')) -and [System.IO.File]::Exists($exe) -and
                    (Get-FileSha256 $exe) -ceq $newProgram['Files']['glade.exe']) {
                    Remove-Program $exe
                }
                foreach ($pair in @(@('old-share-record', $Share, $packaged), @('old-program-record', $InstallDir, @('glade.exe')))) {
                    $path = Join-Path $pair[1] $recordName
                    $old = Read-Record (Join-Path $Txn $pair[0]) $pair[2]
                    if ($null -ne $old) { Write-Record $path $old }
                    elseif ([System.IO.File]::Exists($path)) { [System.IO.File]::Delete($path) }
                }
            }
        }
        Remove-Program $stage
        Remove-Program $backup
        Remove-Entry $Txn
    }

    function Get-PendingTransactions([string]$Share) {
        if (-not [System.IO.Directory]::Exists($Share)) { return @() }
        return @([System.IO.Directory]::GetDirectories($Share, '.install-txn.*') | Where-Object { [System.IO.Path]::GetFileName($_) -match '^\.install-txn\.[0-9a-f]{8}$' })
    }

    function Restore-Pending([string]$Share, [string]$InstallDir, $Lock) {
        if ((Get-Marker $Lock) -eq 'P') { Stop-Install 'run glade toolchain status to recover the source toolchain' }
        foreach ($txn in @(Get-PendingTransactions $Share)) { Restore-Transaction $txn $Share $InstallDir }
        Set-Marker $Lock ''
        foreach ($stale in [System.IO.Directory]::GetDirectories($Share, '.toolchain-stage-*')) {
            # glade names its staging folders with digits. Others are not Glade's.
            if ([System.IO.Path]::GetFileName($stale) -notmatch '^\.toolchain-stage-[0-9]+$') { continue }
            if ([System.IO.File]::Exists((Join-Path $stale 'committed')) -or -not (Test-Entry (Join-Path $stale 'old'))) {
                Remove-Entry $stale
            } else {
                Set-Marker $Lock 'P'
                Stop-Install 'source staging has retained backups without a recovery marker'
            }
        }
    }

    function Assert-NotCheckout([string]$Share) {
        $folder = [System.IO.Path]::GetFullPath($Share)
        $linked = $false
        $module = $false
        while ($folder) {
            if ([System.IO.File]::Exists((Join-Path $folder 'go.mod'))) { $module = $true }
            if ([System.IO.Directory]::Exists($folder) -and ([System.IO.File]::GetAttributes($folder) -band [System.IO.FileAttributes]::ReparsePoint)) { $linked = $true }
            $folder = [System.IO.Path]::GetDirectoryName($folder)
        }
        if ([System.IO.File]::Exists((Join-Path $Share 'go.mod')) -or ($linked -and $module)) {
            Stop-Install 'selected toolchain directory is a source checkout; select a managed installation directory'
        }
    }

    # --- downloads ---

    function Save-Url([string]$Url, [string]$Out, [hashtable]$Headers = @{}, [int]$TimeoutSeconds = 120) {
        $request = [System.Net.WebRequest]::Create($Url)
        $request.Timeout = $TimeoutSeconds * 1000
        if ($request -is [System.Net.HttpWebRequest]) {
            $request.UserAgent = 'glade-install'
            foreach ($key in $Headers.Keys) {
                if ($key -eq 'Accept') { $request.Accept = $Headers[$key] } else { $request.Headers.Add($key, $Headers[$key]) }
            }
        }
        $response = $request.GetResponse()
        try {
            $source = $response.GetResponseStream()
            $target = [System.IO.File]::Create($Out)
            try { $source.CopyTo($target) } finally { $target.Dispose(); $source.Dispose() }
        } finally { $response.Close() }
    }

    function Try-SaveUrl([string]$Url, [string]$Out, [hashtable]$Headers = @{}, [int]$TimeoutSeconds = 120) {
        for ($attempt = 1; $attempt -le 3; $attempt++) {
            try { Save-Url $Url $Out $Headers $TimeoutSeconds; return $true }
            catch { $state['DownloadError'] = $_.Exception.Message; Start-Sleep -Seconds $attempt }
        }
        return $false
    }

    function Get-FileSha256([string]$Path) {
        # Get-FileHash is missing when Windows PowerShell is started from PowerShell 7.
        $algorithm = [System.Security.Cryptography.SHA256]::Create()
        $stream = [System.IO.File]::OpenRead($Path)
        try { return ([System.BitConverter]::ToString($algorithm.ComputeHash($stream)) -replace '-', '').ToLowerInvariant() }
        finally { $stream.Dispose(); $algorithm.Dispose() }
    }

    function Get-ReleaseDigest([string]$Sums, [string]$Archive) {
        $found = @()
        foreach ($line in [System.IO.File]::ReadAllLines($Sums)) {
            $fields = @($line -split '\s+' | Where-Object { $_ })
            if ($fields.Count -lt 2) { continue }
            $name = $fields[1] -replace '^\*', ''
            if ($name -ne $Archive -and $name -ne "./$Archive") { continue }
            if ($fields.Count -ne 2 -or $line -notmatch '^[0-9a-fA-F]{64} [ *]\S+$') { Stop-Install "expected exactly one valid checksum for $Archive" }
            $found += $fields[0].ToLowerInvariant()
        }
        if ($found.Count -ne 1) { Stop-Install "expected exactly one valid checksum for $Archive" }
        return $found[0]
    }

    function Invoke-Gh([string[]]$GhArguments) {
        # gh reads its settings and token from the environment, which this script
        # shares with the caller's session. Each value is put back after the call.
        $saved = @{}
        $settings = @(@('GH_HOST', 'github.com'), @('GH_TELEMETRY', 'false'), @('GH_NO_UPDATE_NOTIFIER', '1'))
        if ($token) { $settings += , @('GH_TOKEN', $token) }
        $previous = $ErrorActionPreference
        $ErrorActionPreference = 'Continue'
        try {
            foreach ($pair in $settings) {
                $saved[$pair[0]] = [Environment]::GetEnvironmentVariable($pair[0])
                Set-ProcessVariable $pair[0] $pair[1]
            }
            & gh @GhArguments 2>&1 | ForEach-Object { Write-Host "$_" }
            return $LASTEXITCODE
        } finally {
            $ErrorActionPreference = $previous
            foreach ($key in @($saved.Keys)) { Set-ProcessVariable $key $saved[$key] }
        }
    }

    # Runs a glade.exe that is not installed yet and returns its output. It sees
    # only $ToolchainHome: no other toolchain may make its check pass.
    function Invoke-Staged([string]$Program, [string]$ToolchainHome, [string[]]$ProgramArguments) {
        $saved = @{}
        $previous = $ErrorActionPreference
        $ErrorActionPreference = 'Continue'
        try {
            foreach ($pair in @(@('GLADE_HOME', $ToolchainHome), @('GLADE_ROOT', $null), @('XDG_DATA_HOME', (Join-Path $ToolchainHome 'none')), @('GLADE_ALLOW_PROJECT_TOOLCHAIN', $null))) {
                $saved[$pair[0]] = [Environment]::GetEnvironmentVariable($pair[0])
                Set-ProcessVariable $pair[0] $pair[1]
            }
            $output = (& $Program @ProgramArguments | Out-String)
            return @{ Code = $LASTEXITCODE; Output = $output.Trim() }
        } finally {
            $ErrorActionPreference = $previous
            foreach ($key in @($saved.Keys)) { Set-ProcessVariable $key $saved[$key] }
        }
    }

    # Public attestations by digest, one bundle per line, for gh --bundle.
    function Save-Attestations([string]$Digest, [string]$Predicate, [string]$Out, [hashtable]$Headers) {
        $response = "$Out.response"
        if (-not (Try-SaveUrl "$apiBase/attestations/sha256:${Digest}?predicate_type=$Predicate&per_page=100" $response $Headers)) { return $false }
        $lines = @()
        $entries = @((Get-Content -Raw -LiteralPath $response | ConvertFrom-Json).attestations)
        foreach ($entry in $entries) {
            if ($entry.PSObject.Properties['bundle'] -and $entry.bundle) {
                $lines += ($entry.bundle | ConvertTo-Json -Depth 64 -Compress)
            } elseif ($entry.PSObject.Properties['bundle_url'] -and "$($entry.bundle_url)".StartsWith('https://')) {
                if (-not (Try-SaveUrl $entry.bundle_url "$Out.part")) { return $false }
                $lines += (Get-Content -Raw -LiteralPath "$Out.part" | ConvertFrom-Json | ConvertTo-Json -Depth 64 -Compress)
            } else { return $false }
        }
        if ($lines.Count -eq 0) { return $false }
        Write-Text $Out (($lines -join "`n") + "`n")
        return $true
    }

    # --- user PATH ---

    # Adds $Folder in front of $Current, unless an entry already names it. Removes
    # the entry that was added. The rest of the value stays as it is.
    function Edit-PathValue([string]$Current, [string]$Folder, [bool]$Present) {
        $entries = @($Current -split ';')
        if ($Present) {
            foreach ($entry in $entries) {
                if ([Environment]::ExpandEnvironmentVariables($entry.Trim('"')).TrimEnd('\') -eq $Folder) { return $Current }
            }
            if ($Current) { return "$Folder;$Current" }
            return $Folder
        }
        $rest = New-Object System.Collections.Generic.List[string]
        $removed = $false
        foreach ($entry in $entries) {
            if (-not $removed -and $entry -eq $Folder) { $removed = $true } else { $rest.Add($entry) }
        }
        return ($rest -join ';')
    }

    # The registry value is edited directly so that %VARIABLES% in it stay.
    # Returns whether the value changed.
    function Set-UserPath([string]$Folder, [bool]$Present) {
        $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
        if ($null -eq $key) { return $false }
        try {
            $current = [string]$key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
            $kind = [Microsoft.Win32.RegistryValueKind]::ExpandString
            if (@($key.GetValueNames()) -contains 'Path') { $kind = $key.GetValueKind('Path') }
            $changed = Edit-PathValue $current $Folder $Present
            if ($changed -ceq $current) { return $false }
            $key.SetValue('Path', $changed, $kind)
        } finally { $key.Close() }
        # Setting any user variable tells running programs that the environment changed.
        [Environment]::SetEnvironmentVariable('GLADE_PATH_REFRESH', '1', 'User')
        [Environment]::SetEnvironmentVariable('GLADE_PATH_REFRESH', [NullString]::Value, 'User')
        return $true
    }

    # --- settings ---

    if ($env:OS -ne 'Windows_NT') { Stop-Install 'this script installs on Windows; use install.sh on macOS and Linux' }
    [System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor [System.Net.SecurityProtocolType]::Tls12
    Add-Type -AssemblyName System.IO.Compression
    Add-Type -AssemblyName System.IO.Compression.FileSystem

    # .NET has no call for the number of names (hard links) a file has.
    if (-not ('Glade.InstallNativeV1' -as [type])) {
        # Windows PowerShell writes the source to TEMP and cannot name a file there
        # when the path has letters outside the system code page, as in some user names.
        $temporary = @{ TEMP = $env:TEMP; TMP = $env:TMP }
        $private = ''
        try {
            if ($PSVersionTable.PSVersion.Major -lt 6 -and [System.IO.Path]::GetTempPath() -match '[^\x20-\x7e]') {
                $private = New-PrivateFolder (Join-Path $env:SystemRoot 'Temp')
                foreach ($name in @($temporary.Keys)) { Set-ProcessVariable $name $private }
            }
            Add-Type -IgnoreWarnings -TypeDefinition @'
using System.ComponentModel;
using System.Runtime.InteropServices;
using Microsoft.Win32.SafeHandles;
namespace Glade {
    public static class InstallNativeV1 {
        [StructLayout(LayoutKind.Sequential, Pack = 4)]
        public struct FileInformation {
            public uint Attributes;
            public long Created;
            public long Accessed;
            public long Written;
            public uint Volume;
            public uint SizeHigh;
            public uint SizeLow;
            public uint Links;
            public uint IndexHigh;
            public uint IndexLow;
        }
        [DllImport("kernel32.dll", SetLastError = true)]
        static extern bool GetFileInformationByHandle(SafeFileHandle handle, out FileInformation information);
        public static int Links(SafeFileHandle handle) {
            FileInformation information;
            if (!GetFileInformationByHandle(handle, out information)) { throw new Win32Exception(Marshal.GetLastWin32Error()); }
            return (int)information.Links;
        }
    }
}
'@
        } finally {
            foreach ($name in @($temporary.Keys)) { Set-ProcessVariable $name $temporary[$name] }
            if ($private) { try { Remove-Entry $private } catch { } }
        }
    }

    $uninstall = ($env:GLADE_UNINSTALL -eq '1') -or ($Arguments -contains '-Uninstall')
    $version = Get-Setting 'GLADE_VERSION' 'latest'
    $downloadBase = (Get-Setting 'GLADE_DOWNLOAD_BASE' 'https://downloads.glade.sh').TrimEnd('/')
    $token = Get-Setting 'GLADE_GITHUB_TOKEN' (Get-Setting 'GH_TOKEN' (Get-Setting 'GITHUB_TOKEN' ''))
    $provenanceSetting = Get-Setting 'GLADE_REQUIRE_PROVENANCE' ''
    if ($provenanceSetting -match '^(1|true|yes)$') { $strict = $true }
    elseif ($provenanceSetting -match '^(|0|false|no)$') { $strict = $false }
    else { Stop-Install 'invalid GLADE_REQUIRE_PROVENANCE value. Use 1, true, yes, 0, false, no, or leave it empty.' }

    $userHome = Get-Setting 'USERPROFILE' $HOME
    $installDir = Get-Setting 'GLADE_INSTALL_DIR' ''
    if (-not $installDir) {
        # Windows names no such folder for a profile that does not have it yet.
        $localData = [Environment]::GetFolderPath('LocalApplicationData')
        if (-not $localData) { $localData = Get-Setting 'LOCALAPPDATA' (Join-Path $userHome 'AppData\Local') }
        $installDir = Join-Path $localData 'Programs\glade\bin'
    }
    # The same default that glade.exe reads.
    $dataHome = Get-Setting 'XDG_DATA_HOME' (Join-Path $userHome '.local\share')
    $share = Get-Setting 'GLADE_HOME' (Join-Path $dataHome 'glade')
    $installDir = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($installDir).TrimEnd('\')
    $share = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($share).TrimEnd('\')
    Assert-NotCheckout $share

    $shareLock = $null
    $binaryLock = $null

    $shareRecordPath = Join-Path $share $recordName
    $programRecordPath = Join-Path $installDir $recordName

    if ($uninstall) {
        # Without a record or an unfinished installation nothing here is Glade's,
        # and not even a lock file is created.
        $pending = @(Get-PendingTransactions $share).Count -gt 0
        if (-not (Test-Entry $shareRecordPath) -and -not (Test-Entry $programRecordPath) -and -not $pending) {
            Write-Host "glade install: found no installation by this installer in $installDir and $share. Nothing was removed."
            Write-Host 'If you installed to other folders, set GLADE_INSTALL_DIR and GLADE_HOME to them and retry.'
            return
        }
        $kept = @()
        $pathAdded = $false
        try {
            if ($pending -or (Test-Entry $shareRecordPath)) { $shareLock = Open-Lock (Join-Path $share '.install.lock') }
            if ([System.IO.Directory]::Exists($installDir) -and ($pending -or (Test-Entry $programRecordPath))) { $binaryLock = Open-Lock (Join-Path $installDir '.glade-install.lock') }
            if ($shareLock) { Restore-Pending $share $installDir $shareLock }
            $shareRecord = Read-Record $shareRecordPath $packaged
            $programRecord = Read-Record $programRecordPath @('glade.exe')
            if ($null -ne $programRecord) {
                $pathAdded = $programRecord['PathAdded']
                $exe = Join-Path $installDir 'glade.exe'
                if ([System.IO.File]::Exists($exe)) {
                    if ((Get-FileSha256 $exe) -ceq $programRecord['Files']['glade.exe']) { Remove-Program $exe } else { $kept += $exe }
                }
                Remove-OldPrograms $installDir
            }
            if ($null -ne $shareRecord) {
                Remove-Owned $share $shareRecord ''
                foreach ($name in $packaged) {
                    if ($shareRecord['Folders'].ContainsKey($name) -and (Test-Entry (Join-Path $share $name))) { $kept += (Join-Path $share $name) }
                }
                [System.IO.File]::Delete($shareRecordPath)
            }
            if ($pathAdded -and $env:GLADE_NO_MODIFY_PATH -ne '1') { [void](Set-UserPath $installDir $false) }
            if ($null -ne $programRecord) { [System.IO.File]::Delete($programRecordPath) }
        } finally {
            Close-Lock $binaryLock
            Close-Lock $shareLock
        }
        Write-Host "glade removed from $installDir"
        foreach ($path in $kept) { Write-Host "Kept $path`: it has files that the installer did not write, or that changed since." }
        Write-Host "Downloaded add-ons, plugins and settings stay in $share. Delete that folder to remove them too."
        return
    }

    switch (Get-Setting 'PROCESSOR_ARCHITEW6432' $env:PROCESSOR_ARCHITECTURE) {
        'AMD64' { $arch = 'amd64' }
        'ARM64' { $arch = 'arm64' }
        default { Stop-Install "unsupported architecture: $_" }
    }
    $haveGh = [bool](Get-Command gh -CommandType Application -ErrorAction SilentlyContinue)
    if ($strict -and -not $haveGh) { Stop-Install 'GLADE_REQUIRE_PROVENANCE requires the GitHub CLI (gh); install gh and retry' }

    $tmp = Join-Path ([System.IO.Path]::GetTempPath()) ('glade-install-' + (New-Suffix))
    [void][System.IO.Directory]::CreateDirectory($tmp)
    $zip = $null
    $transaction = ''
    try {
        $headers = @{}
        if ($token) { $headers = @{ 'Authorization' = "Bearer $token"; 'X-GitHub-Api-Version' = '2022-11-28' } }

        # --- resolve and download: the download host first, then GitHub Releases ---
        $static = $false
        $manifest = Join-Path $tmp 'release-manifest.json'
        if (Try-SaveUrl "$downloadBase/$version/release-manifest.json" $manifest) {
            $data = Get-Content -Raw -LiteralPath $manifest | ConvertFrom-Json
            $identities = @(@('version', 'tagName') | Where-Object { $data.PSObject.Properties[$_] } | ForEach-Object { [string]$data.$_ } | Select-Object -Unique)
            if ($identities.Count -ne 1 -or $identities[0] -notmatch '^v[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.-]+)?(\+[A-Za-z0-9.-]+)?$') { Stop-Install 'release manifest has no version' }
            if ($version -ne 'latest' -and $identities[0] -cne $version) { Stop-Install 'release manifest version does not match requested version' }
            $resolved = $identities[0]
            # A release whose Windows check did not pass has no Windows archive.
            if ($data.PSObject.Properties['assets'] -and @($data.assets | Where-Object { $_.os -ceq 'windows' -and $_.arch -ceq $arch }).Count -eq 0) {
                Stop-Install "Glade $resolved has no Windows archive for $arch. Nothing was changed. Set GLADE_VERSION to a release that has one: https://github.com/$repo/releases"
            }
            $archive = "glade_${resolved}_windows_${arch}.zip"
            $archivePath = Join-Path $tmp $archive
            $sums = Join-Path $tmp 'SHA256SUMS.txt'
            $url = "$downloadBase/$resolved/$archive"
            Write-Host "glade install: downloading $url"
            $static = Try-SaveUrl $url $archivePath @{} 900
            if (-not $static) {
                $url = "$downloadBase/$archive"
                Write-Host "glade install: downloading $url"
                $static = Try-SaveUrl $url $archivePath @{} 900
            }
            if ($static) {
                $static = (Try-SaveUrl "$downloadBase/$resolved/SHA256SUMS.txt" $sums) -or (Try-SaveUrl "$downloadBase/SHA256SUMS.txt" $sums)
            }
            if ($static) { $version = $resolved }
        }
        if (-not $static) {
            Write-Host "glade install: $downloadBase unavailable ($($state['DownloadError'])); trying GitHub Releases"
            $release = Join-Path $tmp 'release.json'
            $ref = 'latest'
            if ($version -ne 'latest') { $ref = "tags/$version" }
            if (-not (Try-SaveUrl "$apiBase/releases/$ref" $release $headers)) { Stop-Install "could not resolve release $ref. $($state['DownloadError']) Check your network or proxy, then retry." }
            $data = Get-Content -Raw -LiteralPath $release | ConvertFrom-Json
            if ($version -eq 'latest') { $version = [string]$data.tag_name }
            if (-not $version) { Stop-Install 'latest release did not include a tag name' }
            $archive = "glade_${version}_windows_${arch}.zip"
            $archivePath = Join-Path $tmp $archive
            $sums = Join-Path $tmp 'SHA256SUMS.txt'
            $url = "https://github.com/$repo/releases/download/$version/$archive"
            Write-Host "glade install: downloading $url"
            foreach ($pair in @(@($archive, $archivePath), @('SHA256SUMS.txt', $sums))) {
                $asset = @($data.assets | Where-Object { $_.name -ceq $pair[0] })
                if ($asset.Count -ne 1) { Stop-Install "release asset not found: $($pair[0]). Not every release has a Windows archive. Nothing was changed." }
                $assetHeaders = $headers.Clone()
                $assetHeaders['Accept'] = 'application/octet-stream'
                if (-not (Try-SaveUrl $asset[0].url $pair[1] $assetHeaders 900)) { Stop-Install "could not download $($pair[0]). $($state['DownloadError'])" }
            }
        }

        $digest = Get-ReleaseDigest $sums $archive
        if ((Get-FileSha256 $archivePath) -cne $digest) { Stop-Install "checksum verification failed for $archive" }
        Write-Host "./${archive}: OK"

        # --- provenance ---
        if ($haveGh) {
            $releaseBundle = "$archivePath.sigstore.json"
            $haveBundle = $false
            if ($static) { $haveBundle = Try-SaveUrl "$url.sigstore.json" $releaseBundle }
            if (-not $haveBundle -and (-not $static -or $downloadBase -eq 'https://downloads.glade.sh')) {
                $haveBundle = Try-SaveUrl "https://github.com/$repo/releases/download/$version/$archive.sigstore.json" $releaseBundle
            }
            $signedIn = [bool]$token
            if (-not $signedIn) { $signedIn = ((Invoke-Gh @('auth', 'status', '--hostname', 'github.com')) -eq 0) }
            foreach ($kind in @('provenance', 'SBOM')) {
                $bundle = ''
                if ($kind -eq 'provenance' -and $haveBundle) { $bundle = $releaseBundle }
                elseif ($haveBundle -or -not $signedIn) {
                    $predicate = 'https%3A%2F%2Fslsa.dev%2Fprovenance%2Fv1'
                    if ($kind -eq 'SBOM') { $predicate = 'https%3A%2F%2Fcyclonedx.org%2Fbom' }
                    $out = Join-Path $tmp "$kind.jsonl"
                    if (Save-Attestations $digest $predicate $out @{ 'Accept' = 'application/vnd.github+json'; 'X-GitHub-Api-Version' = '2022-11-28' }) { $bundle = $out }
                    elseif (-not $signedIn) { Stop-Install "could not fetch public $kind attestations; try gh auth login and retry" }
                }
                $verify = @('attestation', 'verify', $archivePath)
                if ($bundle) { $verify += @('--bundle', $bundle) }
                $verify += @('-R', $repo, '--signer-workflow', "$repo/.github/workflows/release.yml", '--source-ref', "refs/tags/$version")
                if ($kind -eq 'SBOM') { $verify += @('--predicate-type', 'https://cyclonedx.org/bom') }
                if ((Invoke-Gh $verify) -ne 0) { Stop-Install "release $kind verification failed" }
            }
        } else {
            Write-Host 'glade install: SHA-256 checksum verified. The checksum guards against corrupted downloads. Provenance verification proves release origin and requires gh. Install gh and rerun, or see https://glade.sh/guide/security-trust#release-proof'
        }

        # --- check the archive before anything is replaced ---
        $zip = [System.IO.Compression.ZipFile]::OpenRead($archivePath)
        $assets = @{}
        $program = $null
        $payloadEntry = $null
        $longest = 0
        foreach ($entry in $zip.Entries) {
            $name = $entry.FullName
            if ($name.EndsWith('/')) { continue }
            if (-not (Test-SafeName $name)) { Stop-Install "unsafe archive member: $name" }
            if ($name -ceq 'glade.exe') { $program = $entry; continue }
            if ($name -ceq 'share/glade/PAYLOAD-SHA256SUMS.txt') { $payloadEntry = $entry; continue }
            if (-not $name.StartsWith('share/glade/')) { continue }
            $relative = $name.Substring('share/glade/'.Length)
            if (-not $relative.Contains('/')) { continue }
            if ($packaged -cnotcontains ($relative -split '/')[0]) { Stop-Install "unexpected asset directory: $(($relative -split '/')[0])" }
            if ($assets.ContainsKey($relative)) { Stop-Install "duplicate archive member: $name" }
            $assets[$relative] = $entry
            if ($relative.Length -gt $longest) { $longest = $relative.Length }
        }
        $incomplete = "$archive is incomplete. Nothing was changed."
        if ($null -eq $program) { Stop-Install "$incomplete It has no glade.exe." }
        if ($null -eq $payloadEntry) { Stop-Install "$incomplete It has no list of its toolchain files." }
        # The archive lists the digest of each toolchain file it was built with.
        $payloadPath = Join-Path $tmp 'payload-sums.txt'
        [System.IO.Compression.ZipFileExtensions]::ExtractToFile($payloadEntry, $payloadPath)
        $newShare = New-Record
        foreach ($line in [System.IO.File]::ReadAllLines($payloadPath)) {
            if ($line -ceq '') { continue }
            if ($line -cnotmatch '^([0-9a-f]{64}) [ *]share/glade/(.+)$') { Stop-Install "$incomplete Its list of toolchain files is not readable." }
            $digest = $Matches[1]
            $relative = $Matches[2]
            if (-not $relative.Contains('/')) { continue }
            if (-not $assets.ContainsKey($relative)) { Stop-Install "$incomplete It lacks $relative." }
            $newShare['Files'][$relative] = $digest
            $parent = Get-ParentName $relative
            while ($parent -and -not $newShare['Folders'].ContainsKey($parent)) { $newShare['Folders'][$parent] = $true; $parent = Get-ParentName $parent }
        }
        foreach ($relative in @($assets.Keys)) {
            if (-not $newShare['Files'].ContainsKey($relative)) { Stop-Install "$archive has a toolchain file that is not in its list: $relative. Nothing was changed." }
        }
        foreach ($name in @('third_party', 'lwcruntime')) {
            if (-not $newShare['Folders'].ContainsKey($name)) { Stop-Install "$incomplete It has no $name folder." }
        }
        # ".install-txn.xxxxxxxx\backup\" is the longest prefix a file gets.
        $needed = $share.Length + 1 + 29 + $longest
        if ($PSVersionTable.PSVersion.Major -lt 6 -and $needed -ge 260) {
            Stop-Install "the toolchain folder $share is too deep for Windows PowerShell ($needed characters, the limit is 259). Set GLADE_HOME to a shorter folder, or run this script in PowerShell 7."
        }

        [void][System.IO.Directory]::CreateDirectory($share)
        [void][System.IO.Directory]::CreateDirectory($installDir)
        $shareLock = Open-Lock (Join-Path $share '.install.lock')
        $binaryLock = Open-Lock (Join-Path $installDir '.glade-install.lock')
        Assert-NotCheckout $share
        Restore-Pending $share $installDir $shareLock

        # --- replace only what this installer wrote ---
        $exe = Join-Path $installDir 'glade.exe'
        $oldShare = Read-Record $shareRecordPath $packaged
        $oldProgram = Read-Record $programRecordPath @('glade.exe')
        $names = @($packaged | Where-Object { $newShare['Folders'].ContainsKey($_) -or ($null -ne $oldShare -and $oldShare['Folders'].ContainsKey($_)) })
        foreach ($name in $names) {
            if ((Test-Entry (Join-Path $share $name)) -and ($null -eq $oldShare -or -not $oldShare['Folders'].ContainsKey($name))) {
                Stop-Install "$(Join-Path $share $name) was there before and was not written by this installer. Nothing was changed. Move it away, or set GLADE_HOME to another folder."
            }
        }
        $hadBinary = Test-Entry $exe
        # glade update names the running program, which may come from an unpacked archive.
        if ($hadBinary -and (Get-Setting 'GLADE_UPDATE_EXECUTABLE' '') -ne $exe) {
            if ([System.IO.Directory]::Exists($exe) -or $null -eq $oldProgram -or (Get-FileSha256 $exe) -cne $oldProgram['Files']['glade.exe']) {
                Stop-Install "$exe was there before and was not written by this installer. Nothing was changed. Move it away, or set GLADE_INSTALL_DIR to another folder."
            }
        }
        Remove-OldPrograms $installDir

        $id = '.install-txn.' + (New-Suffix)
        $transaction = Join-Path $share $id
        $stageRoot = Join-Path $transaction 'stage'
        $backupRoot = Join-Path $transaction 'backup'
        [void][System.IO.Directory]::CreateDirectory($transaction)
        Write-Text (Join-Path $transaction 'install-dir') "$installDir`n"
        [void][System.IO.Directory]::CreateDirectory($stageRoot)
        [void][System.IO.Directory]::CreateDirectory($backupRoot)
        $binaryStage = Join-Path $installDir "$id.stage.exe"
        $binaryBackup = Join-Path $installDir "$id.backup"

        # --- the new version must be whole and must run before the old one moves ---
        foreach ($folder in @($newShare['Folders'].Keys)) { [void][System.IO.Directory]::CreateDirectory((Join-Path $stageRoot $folder.Replace('/', '\'))) }
        foreach ($relative in @($newShare['Files'].Keys)) {
            $target = Join-Path $stageRoot $relative.Replace('/', '\')
            [System.IO.Compression.ZipFileExtensions]::ExtractToFile($assets[$relative], $target)
            if ((Get-FileSha256 $target) -cne $newShare['Files'][$relative]) { Stop-Install "$archive has a damaged file: $relative. Nothing was changed." }
        }
        [System.IO.Compression.ZipFileExtensions]::ExtractToFile($program, $binaryStage)
        # The archive dates every file 1980. The program gets the install time.
        [System.IO.File]::SetLastWriteTimeUtc($binaryStage, [DateTime]::UtcNow)
        $check = Invoke-Staged $binaryStage $stageRoot @('version')
        if ($check['Code'] -ne 0 -or $check['Output'] -cne "glade $version") { Stop-Install "the new glade.exe did not report version $version. Nothing was changed." }
        $check = Invoke-Staged $binaryStage $stageRoot @('toolchain', 'status')
        if ($check['Code'] -ne 0) { Stop-Install "the new glade.exe cannot use the toolchain of its archive. Nothing was changed. $($check['Output'])" }

        $newProgram = New-Record
        $newProgram['Files']['glade.exe'] = Get-FileSha256 $binaryStage
        if ($null -ne $oldProgram) { $newProgram['PathAdded'] = $oldProgram['PathAdded'] }
        Write-Record (Join-Path $transaction 'new-share-record') $newShare
        Write-Record (Join-Path $transaction 'new-program-record') $newProgram
        if ($null -ne $oldShare) { Write-Record (Join-Path $transaction 'old-share-record') $oldShare }
        if ($null -ne $oldProgram) { Write-Record (Join-Path $transaction 'old-program-record') $oldProgram }
        Write-Text (Join-Path $transaction 'names') (($names | ForEach-Object { "$_`n" }) -join '')
        foreach ($name in $names) {
            if (Test-Entry (Join-Path $share $name)) { Write-Text (Join-Path $transaction "had-$name") '' }
        }
        if ($hadBinary) { Write-Text (Join-Path $transaction 'had-binary') '' }
        Write-Text (Join-Path $transaction 'started') ''
        Set-Marker $shareLock 'S'

        foreach ($name in $names) {
            $target = Join-Path $share $name
            if ([System.IO.File]::Exists((Join-Path $transaction "had-$name"))) { Move-Entry $target (Join-Path $backupRoot $name) }
            if ($newShare['Folders'].ContainsKey($name)) { Move-Entry (Join-Path $stageRoot $name) $target }
        }
        if ($hadBinary) { Move-Entry $exe $binaryBackup }
        Move-Entry $binaryStage $exe
        Write-Record $shareRecordPath $newShare
        Write-Record $programRecordPath $newProgram
        # The toolchain check would wait for the lock that is held here.
        $check = Invoke-Staged $exe $share @('version')
        if ($check['Code'] -ne 0 -or $check['Output'] -cne "glade $version") { Stop-Install 'the new glade.exe did not run from its folder. The previous installation is restored.' }
        Write-Text (Join-Path $transaction 'committed') ''
        Restore-Transaction $transaction $share $installDir
        $transaction = ''
        Set-Marker $shareLock ''
        Write-Host "glade LWC toolchain installed to $share"
        Write-Host "glade installed to $exe"
    } finally {
        if ($zip) { $zip.Dispose() }
        if ($transaction -and $shareLock) {
            try {
                Restore-Transaction $transaction $share $installDir
                Set-Marker $shareLock ''
            } catch {
                Write-Host "glade install: recovery remains pending in $transaction"
            }
        }
        Close-Lock $binaryLock
        Close-Lock $shareLock
        try { Remove-Entry $tmp } catch { }
    }

    & $exe version
    & $exe toolchain status
    $statusCode = $LASTEXITCODE

    $next = 'Next: open your Salesforce project folder and run: glade test'
    if ($env:GLADE_NO_MODIFY_PATH -ne '1') {
        $added = Set-UserPath $installDir $true
        if ($added) {
            # Only an entry that the installer added is removed by an uninstall.
            $binaryLock = Open-Lock (Join-Path $installDir '.glade-install.lock')
            try {
                $record = Read-Record $programRecordPath @('glade.exe')
                if ($null -ne $record) { $record['PathAdded'] = $true; Write-Record $programRecordPath $record }
            } finally { Close-Lock $binaryLock }
        }
        if (@($env:Path -split ';' | ForEach-Object { $_.TrimEnd('\') }) -notcontains $installDir) { $env:Path = "$installDir;$env:Path" }
        if ($added) {
            Write-Host "`nAdded $installDir to your PATH. Restart other terminals and VS Code to see it."
        }
    }
    $found = Get-Command glade -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($null -eq $found) {
        Write-Host "`nYour terminal cannot find glade yet. Add this folder to your PATH:`n  $installDir"
    } elseif ($found.Source -ne $exe) {
        Write-Host "`nYour terminal finds another glade first, at $($found.Source)."
    }
    if ($statusCode -ne 0) { Stop-Install 'glade was installed, but it cannot use its toolchain in this session. Check GLADE_HOME and GLADE_ROOT, then run: glade toolchain status' }
    if (-not $hadBinary) { Write-Host "`n$next" }
    $global:LASTEXITCODE = 0
} $args
