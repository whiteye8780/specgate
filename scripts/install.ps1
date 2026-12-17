$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

# Ensure TLS 1.2+ on Windows PowerShell 5.1
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

$Repo = if ($env:SPECGATE_REPO) { $env:SPECGATE_REPO } else { 'whiteye8780/specgate' }
$Version = if ($env:SPECGATE_VERSION) { $env:SPECGATE_VERSION } else { 'latest' }
$DefaultInstallDir = Join-Path $env:LOCALAPPDATA 'Programs\SpecGate\bin'
$InstallDir = if ($env:SPECGATE_INSTALL_DIR) { $env:SPECGATE_INSTALL_DIR } else { $DefaultInstallDir }

function Get-SpecGateArch {
    try {
        $arch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()
    }
    catch {
        $arch = $env:PROCESSOR_ARCHITECTURE
    }

    switch -Regex ($arch) {
        '^(X64|AMD64)$' { return 'amd64' }
        '^(Arm64|ARM64)$' { return 'arm64' }
        default { throw "Unsupported architecture: $arch" }
    }
}

function Resolve-SpecGateVersion {
    param(
        [string]$Repository,
        [string]$RequestedVersion
    )

    if ($RequestedVersion -ne 'latest') {
        return $RequestedVersion
    }

    $apiUrl = "https://api.github.com/repos/$Repository/releases/latest"
    $release = Invoke-RestMethod -Uri $apiUrl -Headers @{ 'User-Agent' = 'specgate-installer' }
    if (-not $release.tag_name) {
        throw "Failed to resolve latest release tag from $apiUrl"
    }
    return [string]$release.tag_name
}

$Arch = Get-SpecGateArch
$Tag = Resolve-SpecGateVersion -Repository $Repo -RequestedVersion $Version
$Archive = "specgate_${Tag}_windows_${Arch}.zip"
$BaseUrl = "https://github.com/$Repo/releases/download/$Tag"
$ArchiveUrl = "$BaseUrl/$Archive"
$ChecksumsUrl = "$BaseUrl/checksums.txt"

$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("specgate-install-" + [System.Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $TmpDir -Force | Out-Null

try {
    $ArchivePath = Join-Path $TmpDir $Archive
    $ChecksumsPath = Join-Path $TmpDir 'checksums.txt'
    $ExtractDir = Join-Path $TmpDir 'extract'

    Write-Host "Downloading SpecGate $Tag (windows/$Arch)..."
    Invoke-WebRequest -Uri $ArchiveUrl -OutFile $ArchivePath -UseBasicParsing
    Invoke-WebRequest -Uri $ChecksumsUrl -OutFile $ChecksumsPath -UseBasicParsing

    $ExpectedHash = $null
    foreach ($line in Get-Content -Path $ChecksumsPath) {
        if ($line -match '^\s*([0-9a-fA-F]{64})\s+\.?/?(.+?)\s*$') {
            if ($Matches[2] -eq $Archive) {
                $ExpectedHash = $Matches[1].ToLowerInvariant()
                break
            }
        }
    }
    if (-not $ExpectedHash) {
        throw "Checksum not found for $Archive in checksums.txt"
    }

    $ActualHash = (Get-FileHash -Path $ArchivePath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($ActualHash -ne $ExpectedHash) {
        throw "Checksum mismatch for $Archive (expected $ExpectedHash, got $ActualHash)"
    }

    Expand-Archive -Path $ArchivePath -DestinationPath $ExtractDir -Force

    $BinSrc = Join-Path (Join-Path $ExtractDir "specgate_${Tag}_windows_${Arch}") 'specgate.exe'
    if (-not (Test-Path -Path $BinSrc)) {
        $BinSrc = Join-Path $ExtractDir 'specgate.exe'
    }
    if (-not (Test-Path -Path $BinSrc)) {
        throw "specgate.exe not found in extracted archive $Archive"
    }

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    $DestPath = Join-Path $InstallDir 'specgate.exe'
    Copy-Item -Path $BinSrc -Destination $DestPath -Force

    Write-Host "Installed: $DestPath"
    $PathEntries = ($env:PATH -split ';') | ForEach-Object { $_.TrimEnd('\') }
    $NormalizedInstallDir = $InstallDir.TrimEnd('\')
    if ($PathEntries -notcontains $NormalizedInstallDir) {
        Write-Host "Add $InstallDir to your PATH:"
        Write-Host "  `$env:PATH = `"$InstallDir;`$env:PATH`""
    }
}
finally {
    if (Test-Path -Path $TmpDir) {
        Remove-Item -Path $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}
