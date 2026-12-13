# Removes a threadman that install.ps1 installed, on Windows.
#
#   irm https://raw.githubusercontent.com/zuhailkhan/threadman/master/uninstall.ps1 | iex
#
# It takes threadman's hooks out of Claude Code, OpenCode and pi, deletes the
# program and takes its folder off your PATH. Your conversation database and
# settings are kept unless you ask for them to go.
#
# Environment:
#   THREADMAN_INSTALL_DIR  where threadman was installed
#                          (default: %LOCALAPPDATA%\Programs\threadman)
#   THREADMAN_PURGE        set to 1 to also delete the database, backups and settings
#
# Works in Windows PowerShell 5.1 and PowerShell 7. On Linux and macOS, use
# uninstall.sh instead.

# Everything runs inside one script block, so a download that is cut off
# part-way does not parse and runs nothing, and its variables do not leak
# into the session that ran it.
& {
    $ErrorActionPreference = 'Stop'

    if ($env:OS -ne 'Windows_NT') {
        throw 'uninstall.ps1 is for Windows. On Linux and macOS use uninstall.sh.'
    }

    $dir = $env:THREADMAN_INSTALL_DIR
    if (-not $dir) { $dir = Join-Path $env:LOCALAPPDATA 'Programs\threadman' }
    $exe = Join-Path $dir 'threadman.exe'
    $data = Join-Path $env:USERPROFILE '.local\share\threadman'
    $config = Join-Path $env:USERPROFILE '.config\threadman'

    if (-not (Test-Path $exe)) {
        $message = "threadman is not installed in $dir."
        $other = Get-Command threadman -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($other) {
            $message += " There is one at $($other.Source). If install.ps1 put it there, run this again with THREADMAN_INSTALL_DIR set to its folder. Otherwise remove it the way it was installed, after running: threadman setup-hooks --remove"
        }
        throw $message
    }

    # A native command that writes to stderr would stop the script under
    # 'Stop' in Windows PowerShell, so these two run with it relaxed.
    function Invoke-Threadman([string[]]$Arguments) {
        $ErrorActionPreference = 'Continue'
        $output = (& $exe @Arguments 2>&1 | Out-String).Trim()
        return @{ Ok = ($LASTEXITCODE -eq 0); Output = $output }
    }

    # The hooks go first, while there is still a threadman to remove them:
    # left in place, each tool would keep calling a command that is gone.
    $hooks = Invoke-Threadman 'setup-hooks', '--remove'
    if ($hooks.Ok) {
        Write-Host "Removed threadman's hooks from Claude Code, OpenCode and pi"
    }
    else {
        if ($hooks.Output -match 'unknown flag') {
            Write-Host "This version of threadman can't remove its own hooks."
        }
        else {
            Write-Host 'threadman could not remove its hooks:'
            $hooks.Output -split "`r?`n" | ForEach-Object { Write-Host "    $_" }
        }
        Write-Host "If you ran 'threadman setup-hooks', or turned on live updates in the app, remove them by hand:"
        Write-Host "  - the 'threadman ingest' entry under hooks > Stop in ~\.claude\settings.json"
        Write-Host "  - ~\.config\opencode\plugins\threadman.ts, and its line in ~\.config\opencode\opencode.json"
        Write-Host "  - ~\.pi\agent\extensions\threadman.ts"
    }

    $purge = $env:THREADMAN_PURGE -eq '1'
    if ($purge) {
        # Also takes an API key out of Windows Credential Manager, if one was stored.
        Invoke-Threadman 'llm', 'clear' | Out-Null
    }
    # Those were the last programs run. Don't leave a failed hook removal,
    # which has been reported above, as the caller's exit code.
    $global:LASTEXITCODE = 0

    try {
        Remove-Item -Force $exe
    }
    catch {
        throw "Could not delete $exe. If threadman is running, close it and run this again. ($($_.Exception.Message))"
    }
    Remove-Item -Force "$exe.old" -ErrorAction SilentlyContinue
    if (-not (Get-ChildItem -Force $dir)) { Remove-Item -Force $dir }
    Write-Host "Removed $exe"

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if ($userPath) {
        $wanted = $dir.TrimEnd('\')
        $kept = @($userPath -split ';' | Where-Object { $_ -and ($_.TrimEnd('\') -ine $wanted) })
        if ($kept.Count -ne @($userPath -split ';' | Where-Object { $_ }).Count) {
            [Environment]::SetEnvironmentVariable('Path', ($kept -join ';'), 'User')
            $env:Path = (@($env:Path -split ';' | Where-Object { $_ -and ($_.TrimEnd('\') -ine $wanted) }) -join ';')
            Write-Host "Took $dir off your PATH"
        }
    }

    if ($purge) {
        foreach ($folder in $data, $config) {
            if (Test-Path $folder) { Remove-Item -Recurse -Force $folder }
        }
        Write-Host 'Deleted the conversation database, backups and settings'
        return
    }

    $left = @($data, $config | Where-Object { Test-Path $_ })
    if ($left.Count -gt 0) {
        Write-Host ''
        Write-Host 'Kept your conversation database and settings:'
        $left | ForEach-Object { Write-Host "  $_" }
        Write-Host 'Delete those folders to remove them too. An API key you stored with threadman is'
        Write-Host 'still in Windows Credential Manager, under the name threadman.'
    }
}
