$ErrorActionPreference = 'Stop'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$Repo = 'Amarjyoti0Das/DlBits'
$InstallDir = if ($env:DLBITS_INSTALL_DIR) { $env:DLBITS_INSTALL_DIR } else { Join-Path $HOME '.local\bin' }

$OsArch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture
switch ($OsArch) {
  'X64' { $Arch = 'amd64' }
  default { throw "Unsupported architecture: $OsArch" }
}

if ($env:DLBITS_VERSION) {
  if ($env:DLBITS_VERSION -notmatch '^[0-9A-Za-z._+-]+$') {
    throw "Invalid DLBITS_VERSION: $($env:DLBITS_VERSION)"
  }
  $Tag = if ($env:DLBITS_VERSION.StartsWith('v')) { $env:DLBITS_VERSION } else { "v$($env:DLBITS_VERSION)" }
} else {
  $Release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers @{ 'User-Agent' = 'DlBits-Installer' }
  $Tag = $Release.tag_name
  if (-not $Tag) {
    throw 'Could not determine latest release tag from GitHub.'
  }
}

$Version = $Tag.TrimStart('v')
$Archive = "dlbits-tui_${Version}_windows_${Arch}.zip"
$BaseUrl = "https://github.com/$Repo/releases/download/$Tag"
$TempDir = Join-Path ([System.IO.Path]::GetTempPath()) ("dlbits-install-" + [System.Guid]::NewGuid().ToString('N'))

New-Item -ItemType Directory -Path $TempDir -Force | Out-Null
try {
  $ArchivePath = Join-Path $TempDir $Archive
  $ChecksumsPath = Join-Path $TempDir 'checksums.txt'

  Invoke-WebRequest -Uri "$BaseUrl/$Archive" -OutFile $ArchivePath -UseBasicParsing
  Invoke-WebRequest -Uri "$BaseUrl/checksums.txt" -OutFile $ChecksumsPath -UseBasicParsing

  $ExpectedLine = Get-Content -Path $ChecksumsPath | Where-Object { $_ -match "^[0-9a-fA-F]{64}\s+\*?$([regex]::Escape($Archive))$" } | Select-Object -First 1
  if (-not $ExpectedLine) {
    throw "Checksum entry for $Archive not found in checksums.txt."
  }
  $ExpectedHash = ($ExpectedLine -split '\s+')[0].ToLowerInvariant()
  $ActualHash = (Get-FileHash -Path $ArchivePath -Algorithm SHA256).Hash.ToLowerInvariant()
  if ($ActualHash -ne $ExpectedHash) {
    throw "Checksum verification failed for $Archive (expected $ExpectedHash, got $ActualHash)."
  }

  $ExtractDir = Join-Path $TempDir 'extract'
  Expand-Archive -Path $ArchivePath -DestinationPath $ExtractDir -Force

  New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
  Copy-Item -Path (Join-Path $ExtractDir 'dlbits.exe') -Destination (Join-Path $InstallDir 'dlbits.exe') -Force
  Copy-Item -Path (Join-Path $ExtractDir 'dlb.cmd') -Destination (Join-Path $InstallDir 'dlb.cmd') -Force

  try {
    $YtDlpPath = Join-Path $InstallDir 'yt-dlp.exe'
    Invoke-WebRequest -Uri 'https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe' -OutFile $YtDlpPath -UseBasicParsing
    Write-Host "Installed latest yt-dlp to $YtDlpPath"
  } catch {
    Write-Warning "Could not download latest yt-dlp: $($_.Exception.Message)"
  }

  Write-Host "Installed dlbits $Tag and dlb to $InstallDir"
  $PathEntries = $env:PATH -split ';' | ForEach-Object { $_.TrimEnd('\') }
  if ($PathEntries -notcontains $InstallDir.TrimEnd('\')) {
    Write-Warning "$InstallDir is not in your PATH. Add it to run dlbits and dlb from any terminal."
  }
} finally {
  if (Test-Path $TempDir) {
    Remove-Item -Path $TempDir -Recurse -Force
  }
}
