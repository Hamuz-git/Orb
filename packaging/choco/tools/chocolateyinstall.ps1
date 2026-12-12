$ErrorActionPreference = 'Stop'

# Orb ships a single static orb.exe inside the release zip, so Chocolatey only
# has to unpack it and create a shim.
$toolsDir = Split-Path -Parent $MyInvocation.MyCommand.Definition

# Update these three values for every release (see checksums.txt in the release).
$version        = '1.0'
$checksum64     = 'C7DCBB0643C88B33B1DBEB78689C4CEA671214D327C28230C2A657A7F3A7FCFE'
$checksumArm64  = '5077FAACC1E65F38AC865E4905B76443893A9839E0941729C7D0A7C6B4947FDB'

$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64' -or $env:PROCESSOR_ARCHITEW6432 -eq 'ARM64') { 'arm64' } else { 'amd64' }

$packageArgs = @{
  packageName    = $env:ChocolateyPackageName
  unzipLocation  = $toolsDir
  url64bit       = "https://github.com/Hamuz-git/Orb/releases/download/v$version/orb_windows_$arch.zip"
  checksum64     = if ($arch -eq 'arm64') { $checksumArm64 } else { $checksum64 }
  checksumType64 = 'sha256'
}

Install-ChocolateyZipPackage @packageArgs

Install-BinFile -Name 'orb' -Path (Join-Path $toolsDir 'orb.exe')
