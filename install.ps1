# Installs threadman on Windows from a GitHub release.
#
#   irm https://raw.githubusercontent.com/zuhailkhan/threadman/master/install.ps1 | iex
#
# Environment:
#   THREADMAN_VERSION         release to install, e.g. v0.3.0 (default: the latest)
#   THREADMAN_INSTALL_DIR     where to put threadman.exe
#                             (default: %LOCALAPPDATA%\Programs\threadman)
#   THREADMAN_NO_MODIFY_PATH  set to 1 to leave your PATH alone
#
# Works in Windows PowerShell 5.1 and PowerShell 7. On Linux and macOS, use
# install.sh instead.

# Everything runs inside one script block, so a download that is cut off
# part-way does not parse and runs nothing, and its variables do not leak
# into the session that ran it.
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $repo = 'zuhailkhan/threadman'

    if ($env:OS -ne 'Windows_NT') {
        throw 'install.ps1 is for Windows. On Linux and macOS use install.sh.'
    }

    $version = $env:THREADMAN_VERSION
    if (-not $version) {
        # /releases/latest redirects to /releases/tag/<version>. Reading the
        # redirect avoids the GitHub API, which limits requests per address.
        $request = [Net.WebRequest]::Create("https://github.com/$repo/releases/latest")
        $request.Method = 'HEAD'
        $request.AllowAutoRedirect = $false
        $response = $request.GetResponse()
        $location = $response.Headers['Location']
        $response.Close()
        $version = ($location -split '/tag/')[-1]
        if ($version -notmatch '^v\d') { throw "Could not work out the latest release (got '$location')." }
    }

    # The only Windows build is amd64. Windows on ARM runs it under emulation.
    $name = "threadman_${version}_windows_amd64.exe"
    $base = "https://github.com/$repo/releases/download/$version"
    $dir = $env:THREADMAN_INSTALL_DIR
    if (-not $dir) { $dir = Join-Path $env:LOCALAPPDATA 'Programs\threadman' }

    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("threadman-install-" + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    try {
        Write-Host "Downloading threadman $version for windows/amd64"
        Invoke-WebRequest -UseBasicParsing -Uri "$base/$name" -OutFile (Join-Path $tmp $name)
        Invoke-WebRequest -UseBasicParsing -Uri "$base/checksums.txt" -OutFile (Join-Path $tmp 'checksums.txt')

        $want = $null
        foreach ($line in Get-Content (Join-Path $tmp 'checksums.txt')) {
            $parts = $line -split '\s+', 2
            if ($parts.Count -eq 2 -and $parts[1].Trim() -eq $name) { $want = $parts[0] }
        }
        if (-not $want) { throw "$name is not listed in checksums.txt." }
        $got = (Get-FileHash -Algorithm SHA256 (Join-Path $tmp $name)).Hash
        if ($got -ne $want) { throw "Checksum mismatch for ${name}: expected $want, got $got." }

        New-Item -ItemType Directory -Force -Path $dir | Out-Null
        $target = Join-Path $dir 'threadman.exe'
        # Windows won't overwrite a program that is running but will rename it,
        # so move the old one aside first. It is removed on the next install.
        $old = "$target.old"
        if (Test-Path $old) { Remove-Item -Force $old -ErrorAction SilentlyContinue }
        if (Test-Path $target) { Move-Item -Force $target $old }
        Move-Item -Force (Join-Path $tmp $name) $target
        if (Test-Path $old) { Remove-Item -Force $old -ErrorAction SilentlyContinue }
    }
    finally {
        Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
    }

    Write-Host "Installed $(& $target --version) to $target"

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $onPath = @($userPath -split ';' | Where-Object { $_ -and ($_.TrimEnd('\') -ieq $dir.TrimEnd('\')) }).Count -gt 0
    if ($onPath) { return }
    if ($env:THREADMAN_NO_MODIFY_PATH -eq '1') {
        Write-Host "$dir is not on your PATH. Add it to run threadman from anywhere."
        return
    }
    $newPath = if ($userPath) { $userPath.TrimEnd(';') + ';' + $dir } else { $dir }
    [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
    $env:Path = $env:Path.TrimEnd(';') + ';' + $dir
    Write-Host "Added $dir to your PATH. New terminals will find threadman; this one already does."
}
