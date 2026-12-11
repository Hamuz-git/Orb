# Installs Orb on Windows: downloads the right zip, checks its checksum and puts it in %LOCALAPPDATA%\Orb\bin.
$ErrorActionPreference = "Stop"

$repo = "Hamuz-git/Orb"
$binDir = Join-Path $env:LOCALAPPDATA "Orb\bin"

$arch = "amd64"
if ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq "Arm64") {
    $arch = "arm64"
}
$file = "orb_windows_$arch.zip"
$base = "https://github.com/$repo/releases/latest/download"
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("orb-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $tmp | Out-Null

try {
    Write-Host "Downloading $file..."
    Invoke-WebRequest "$base/$file" -OutFile (Join-Path $tmp $file)
    Invoke-WebRequest "$base/checksums.txt" -OutFile (Join-Path $tmp "checksums.txt")

    Write-Host "Verifying the checksum..."
    $line = Get-Content (Join-Path $tmp "checksums.txt") |
        Where-Object { $_ -match (" " + [regex]::Escape($file) + "$") } |
        Select-Object -First 1
    if (-not $line) { throw "No checksum found for $file" }
    $expected = ($line -split "\s+")[0]
    $actual = (Get-FileHash (Join-Path $tmp $file) -Algorithm SHA256).Hash.ToLower()
    if ($expected -ne $actual) { throw "The checksum does not match: nothing was installed." }

    Expand-Archive (Join-Path $tmp $file) -DestinationPath $tmp -Force
    New-Item -ItemType Directory -Path $binDir -Force | Out-Null
    Copy-Item (Join-Path $tmp "orb.exe") (Join-Path $binDir "orb.exe") -Force
    Write-Host "Orb installed in $binDir"

    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($userPath -notlike "*$binDir*") {
        [Environment]::SetEnvironmentVariable("Path", "$userPath;$binDir", "User")
        Write-Host "Added $binDir to your PATH. Open a new terminal to use orb."
    }
}
finally {
    Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue
}
