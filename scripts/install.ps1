# OpsVault One-Click Installation Script for Windows (PowerShell)
# Supports: Windows (amd64)
#
# Use the mirror-aware command in README.md. Update the SHA256 in both
# READMEs when changing this script.
#
# Environment Variables:
#   $env:OPSVAULT_VERSION      Target release tag (e.g. v0.1.0, default: latest)
#   $env:OPSVAULT_INSTALL_DIR  Root directory for OpsVault (default: $env:USERPROFILE\.opsvault)

$ErrorActionPreference = "Stop"

# Ensure TLS 1.2+ for older Windows PowerShell 5.1 hosts
try {
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12 -bor [Net.SecurityProtocolType]::Tls13
} catch {
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
}

$Repo = "chenxi2015/opsvault"
$Version = if ($env:OPSVAULT_VERSION) { $env:OPSVAULT_VERSION } else { "latest" }
$InstallDir = if ($env:OPSVAULT_INSTALL_DIR) { $env:OPSVAULT_INSTALL_DIR } else { Join-Path $env:USERPROFILE ".opsvault" }

# Use the same download sources as install.sh.
$Proxies = @("", "https://gh-proxy.com/", "https://gh-proxy.org/", "https://ghproxy.com/")

function Write-Info($Message)  { Write-Host "==> " -ForegroundColor Blue -NoNewline; Write-Host $Message }
function Write-Ok($Message)    { Write-Host "✓ " -ForegroundColor Green -NoNewline; Write-Host $Message }
function Write-Warn($Message)  { Write-Host "! " -ForegroundColor Yellow -NoNewline; Write-Host $Message }
function Write-Fail($Message)  { Write-Host "✗ Error: " -ForegroundColor Red -NoNewline; Write-Host $Message; throw $Message }

function Get-TargetArch {
    $arch = $env:PROCESSOR_ARCHITECTURE
    if ([Environment]::Is64BitOperatingSystem -and ($arch -eq "AMD64" -or $env:PROCESSOR_ARCHITEW6432 -eq "AMD64")) {
        return "amd64"
    }
    Write-Fail "Unsupported Windows architecture: $arch (currently only windows/amd64 is supported)"
}

function Invoke-DownloadWithFallback {
    param(
        [string]$RawUrl,
        [string]$DestPath,
        [string]$ExpectedHash,
        [string]$ManifestPattern
    )

    $timeout = if ($ManifestPattern) { 15 } else { 120 }
    foreach ($proxy in $Proxies) {
        $targetUrl = "${proxy}${RawUrl}"
        try {
            Invoke-WebRequest -Uri $targetUrl -OutFile $DestPath -UseBasicParsing -TimeoutSec $timeout
            if ($ManifestPattern) {
                if (Select-String -LiteralPath $DestPath -Pattern $ManifestPattern -Quiet) {
                    return $true
                }
            } elseif ($ExpectedHash -and (Get-FileHash -LiteralPath $DestPath -Algorithm SHA256).Hash -eq $ExpectedHash) {
                Write-Ok "SHA256 checksum verified"
                return $true
            }
            Write-Warn "Validation failed for $targetUrl"
        } catch {
            Write-Warn "Download failed for $targetUrl"
        }
        Remove-Item -LiteralPath $DestPath -Force -ErrorAction SilentlyContinue
    }
    return $false
}

function Get-ReleaseAsset {
    param([string]$BaseUrl, [string]$Name, [string]$Directory)

    foreach ($line in (Get-Content -LiteralPath (Join-Path $Directory "checksums.txt"))) {
        if ($line -match "^([a-fA-F0-9]{64})\s+\*?$([regex]::Escape($Name))$") {
            return Invoke-DownloadWithFallback -RawUrl "$BaseUrl/$Name" -DestPath (Join-Path $Directory $Name) -ExpectedHash $Matches[1]
        }
    }
    return $false
}

function Add-ToUserPath {
    param([string]$BinDir)

    $currentUserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $segments = @()
    if ($currentUserPath) {
        $segments = $currentUserPath.Split(";") | Where-Object { $_ -ne "" }
    }

    $normalizedTarget = $BinDir.TrimEnd("\")
    $exists = $false
    foreach ($seg in $segments) {
        if ($seg.TrimEnd("\").Equals($normalizedTarget, [System.StringComparison]::OrdinalIgnoreCase)) {
            $exists = $true
            break
        }
    }

    if (-not $exists) {
        $newPath = if ($currentUserPath) { "$currentUserPath;$BinDir" } else { $BinDir }
        [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
        Write-Ok "Added $BinDir to User PATH"
    } else {
        Write-Ok "$BinDir is already in User PATH"
    }

    if (-not ($env:Path.Split(";") | Where-Object { $_.TrimEnd("\").Equals($normalizedTarget, [System.StringComparison]::OrdinalIgnoreCase) })) {
        $env:Path = "$env:Path;$BinDir"
    }
}

function Install-OpsVault {
    $arch = Get-TargetArch
    $targetName = "opsvault-windows-$arch"
    $standaloneName = "$targetName.exe"
    $releases = "https://github.com/$Repo/releases"
    $tagPattern = 'v[0-9]+\.[0-9]+\.[0-9]+[a-zA-Z0-9.+_-]*'
    if ($Version -eq "latest") {
        $manifestUrl = "$releases/latest/download/checksums.txt"
        $pattern = "^[a-fA-F0-9]{64}\s+\*?$targetName-($tagPattern)\.zip$"
    } else {
        $resolvedVersion = $Version -replace '^v?', 'v'
        if ($resolvedVersion -notmatch "^$tagPattern$") { Write-Fail "Invalid version: $Version" }
        $manifestUrl = "$releases/download/$resolvedVersion/checksums.txt"
        $pattern = "^[a-fA-F0-9]{64}\s+\*?$targetName(-$([regex]::Escape($resolvedVersion))\.zip|\.exe)$"
    }

    $tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("opsvault_install_" + [Guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null

    try {
        $checksumsPath = Join-Path $tmpDir "checksums.txt"
        if (-not (Invoke-DownloadWithFallback -RawUrl $manifestUrl -DestPath $checksumsPath -ManifestPattern $pattern)) {
            Write-Fail "No valid checksums.txt for $targetName ($Version) from GitHub or any mirror."
        }
        if ($Version -eq "latest") {
            $entry = Select-String -LiteralPath $checksumsPath -Pattern $pattern | Select-Object -First 1
            $resolvedVersion = $entry.Matches[0].Groups[1].Value
        }
        $archiveName = "$targetName-$resolvedVersion.zip"
        $baseDownloadUrl = "$releases/download/$resolvedVersion"
        Write-Info "Detected platform: windows/$arch"
        Write-Info "Target version:    $resolvedVersion"
        Write-Info "Install directory: $InstallDir"

        $binDir = Join-Path $InstallDir "bin"
        $configDir = Join-Path $InstallDir "configs"
        New-Item -ItemType Directory -Path $binDir -Force | Out-Null
        New-Item -ItemType Directory -Path $configDir -Force | Out-Null

        $binDest = Join-Path $binDir "opsvault.exe"
        $archivePath = Join-Path $tmpDir $archiveName

        Write-Info "Downloading $archiveName..."
        if (Get-ReleaseAsset -BaseUrl $baseDownloadUrl -Name $archiveName -Directory $tmpDir) {
            $extractDir = Join-Path $tmpDir "extracted"
            Expand-Archive -Path $archivePath -DestinationPath $extractDir -Force

            $extractedExe = Join-Path (Join-Path $extractDir $targetName) "opsvault.exe"
            if (-not (Test-Path $extractedExe)) {
                $found = Get-ChildItem -Path $extractDir -Filter "opsvault.exe" -Recurse | Select-Object -First 1
                if ($found) { $extractedExe = $found.FullName }
            }
            if (-not (Test-Path $extractedExe)) {
                Write-Fail "opsvault.exe not found inside $archiveName"
            }
            Copy-Item -Path $extractedExe -Destination $binDest -Force
        } else {
            Write-Info "Archive not found, falling back to standalone binary $standaloneName..."
            $standalonePath = Join-Path $tmpDir $standaloneName
            $ok = Get-ReleaseAsset -BaseUrl $baseDownloadUrl -Name $standaloneName -Directory $tmpDir
            if (-not $ok) {
                Write-Fail "Failed to download OpsVault ($resolvedVersion) for windows/$arch"
            }
            Copy-Item -Path $standalonePath -Destination $binDest -Force
        }

        Write-Ok "Installed binary to $binDest"
        Add-ToUserPath -BinDir $binDir

        Write-Info "Initializing configuration files in $configDir..."
        & $binDest init --config-only --config-dir $configDir

        Write-Host ""
        Write-Host "============================================================" -ForegroundColor Green
        Write-Host "  OpsVault $resolvedVersion installed successfully!" -ForegroundColor Green
        Write-Host "============================================================" -ForegroundColor Green
        Write-Host "  Binary Path:   $binDest"
        Write-Host "  Config File:   $(Join-Path $configDir 'default.yaml')"
        Write-Host "  Ansible File:  $(Join-Path $configDir 'ansible.yaml')"
        Write-Host ""
        Write-Host "  Quick Start:" -ForegroundColor Cyan
        Write-Host "    opsvault version                # Verify version & platform"
        Write-Host "    opsvault init --config-only     # Export default YAML configs anytime"
        Write-Host "    opsvault init                   # Interactive middleware installation"
        Write-Host "    opsvault tui                    # Launch interactive TUI console"
        Write-Host "    opsvault upgrade                # Self-upgrade to latest release"
        Write-Host ""
    } finally {
        if (Test-Path $tmpDir) {
            Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
}

Install-OpsVault
