$ErrorActionPreference = 'Stop'
$toolsDir = Split-Path -Parent $MyInvocation.MyCommand.Definition

$packageArgs = @{
  packageName    = $env:ChocolateyPackageName
  unzipLocation  = $toolsDir
  url64bit       = '__URL64__'
  checksum64     = '__SHA64__'
  checksumType64 = 'sha256'
}

Install-ChocolateyZipPackage @packageArgs
