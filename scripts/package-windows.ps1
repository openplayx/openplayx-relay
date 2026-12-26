# Native Windows builder. Requires Go and Inno Setup 6.3+; no admin rights.
param([string]$OutputDir = '', [string[]]$Architectures = @('amd64','arm64'))
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
if (-not $OutputDir) { $OutputDir = Join-Path $root 'dist' }
New-Item -ItemType Directory -Force $OutputDir | Out-Null
$OutputDir = (Resolve-Path $OutputDir).Path
$version = if ($env:VERSION) { $env:VERSION } else { (Get-Content (Join-Path $root 'VERSION') -Raw).Trim() }
$sha = if ($env:OPX_SOURCE_SHA) { $env:OPX_SOURCE_SHA } else { (& git -C $root rev-parse HEAD).Trim() }
$short = $sha.Substring(0,10)
$isccCommand = Get-Command iscc -ErrorAction SilentlyContinue
$iscc = if ($isccCommand) { $isccCommand.Source } else {
  @("${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe", "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe") | Where-Object { Test-Path $_ } | Select-Object -First 1
}
if (-not $iscc) { throw 'Inno Setup 6.3+ is required (ISCC.exe).' }
$work = Join-Path ([IO.Path]::GetTempPath()) ('opx-relay-package-'+[guid]::NewGuid().ToString('N'))
$saved = @{}
foreach ($key in 'GOOS','GOARCH','CGO_ENABLED') { $saved[$key] = [Environment]::GetEnvironmentVariable($key,'Process') }
$artifacts = @()
New-Item -ItemType Directory $work | Out-Null
Push-Location $root
try {
 if ($env:PROCESSOR_ARCHITECTURE -eq 'AMD64') {
  $env:GOOS='windows'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'
  & go test -tags http2legacy -run '^(TestEndToEnd|TestDesktop.*)$' ./...
  if ($LASTEXITCODE -ne 0) { throw 'Windows transport and desktop acceptance checks failed' }
 }
 foreach ($architecture in $Architectures) {
  if ($architecture -notin 'amd64','arm64') { throw "Unsupported Windows architecture: $architecture" }
  $stage = Join-Path $work $architecture
  New-Item -ItemType Directory $stage | Out-Null
  $env:GOOS='windows'; $env:GOARCH=$architecture; $env:CGO_ENABLED='0'
  & go build -tags http2legacy -trimpath -ldflags "-s -w -X main.version=$version" -o (Join-Path $stage 'openplayx-relay.exe') ./cmd/openplayx-relay
  if ($LASTEXITCODE -ne 0) { throw 'Core build failed' }
  & go build -tags http2legacy -trimpath -ldflags '-s -w -H=windowsgui' -o (Join-Path $stage 'OpenPlayX Relay.exe') ./cmd/desktop-launcher
  if ($LASTEXITCODE -ne 0) { throw 'Desktop launcher build failed' }
  if ($architecture -eq 'amd64' -and $env:PROCESSOR_ARCHITECTURE -eq 'AMD64') {
   & (Join-Path $stage 'openplayx-relay.exe') version
   if ($LASTEXITCODE -ne 0) { throw 'Windows native smoke check failed' }
  }
  Copy-Item (Join-Path $root 'deploy\desktop\app_icon.ico') $stage
  foreach ($file in 'COPYING','README.md') { Copy-Item (Join-Path $root $file) $stage }
  [IO.File]::WriteAllText((Join-Path $stage 'SOURCE.txt'), "OpenPlayX Relay $version`nSource: https://github.com/openplayx/openplayx-relay @ $sha`nLicense: GPL-3.0-or-later (COPYING)`n", (New-Object Text.UTF8Encoding $false))
  $base="openplayx-relay-$version-windows-$architecture-$short"
  & $iscc "/DAppVersion=$version" "/DArchitecture=$architecture" "/DSourceDir=$stage" "/DOutputDir=$OutputDir" "/DOutputBaseFilename=$base" "/DSetupIconFile=$(Join-Path $stage 'app_icon.ico')" (Join-Path $root 'deploy\desktop\windows.iss')
  if ($LASTEXITCODE -ne 0) { throw 'Installer compilation failed' }
  $installer=Join-Path $OutputDir "$base.exe"
  if (-not (Test-Path $installer)) { throw 'Installer missing' }
  $artifacts += $installer
  $portable=Join-Path $OutputDir "$base.zip"
  Compress-Archive -Path (Join-Path $stage '*') -DestinationPath $portable -Force
  $artifacts += $portable
 }
 $sums = foreach ($artifact in $artifacts) { (Get-FileHash $artifact -Algorithm SHA256).Hash.ToLowerInvariant()+'  '+[IO.Path]::GetFileName($artifact) }
 [IO.File]::WriteAllText((Join-Path $OutputDir 'SHA256SUMS'), ($sums -join "`n")+"`n", (New-Object Text.UTF8Encoding $false))
} finally {
 Pop-Location
 foreach ($key in $saved.Keys) { [Environment]::SetEnvironmentVariable($key,$saved[$key],'Process') }
 Remove-Item $work -Recurse -Force
}
