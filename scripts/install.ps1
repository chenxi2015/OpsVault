# OpsVault One-Click Installation Script for Windows (PowerShell)
# Supports: Windows (amd64)
#
# Usage:
#   irm https://raw.githubusercontent.com/chenxi2015/opsvault/main/scripts/install.ps1 | iex
#   irm https://ghfast.top/https://raw.githubusercontent.com/chenxi2015/opsvault/main/scripts/install.ps1 | iex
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

# Built-in GitHub mirrors for mainland China acceleration (ordered by priority, empty string means direct GitHub)
$Proxies = @(
    "https://ghfast.top/",
    "https://mirror.ghproxy.com/",
    "https://ghproxy.net/",
    "https://hub.gitmirror.com/",
    ""
)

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
        [string]$DestPath
    )

    foreach ($proxy in $Proxies) {
        $targetUrl = "${proxy}${RawUrl}"
        try {
            Invoke-WebRequest -Uri $targetUrl -OutFile $DestPath -UseBasicParsing -TimeoutSec 120
            if ((Test-Path $DestPath) -and ((Get-Item $DestPath).Length -gt 0)) {
                return $true
            }
        } catch {
            if (Test-Path $DestPath) {
                Remove-Item -Path $DestPath -Force -ErrorAction SilentlyContinue
            }
        }
    }
    return $false
}

function Resolve-LatestVersion {
    param([string]$RequestedVersion)

    if ($RequestedVersion -and $RequestedVersion -ne "latest") {
        if (-not $RequestedVersion.StartsWith("v")) {
            return "v$RequestedVersion"
        }
        return $RequestedVersion
    }

    Write-Info "Resolving latest OpsVault release version..."

    # Strategy 1: Query GitHub Release API directly
    try {
        $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -TimeoutSec 8 -UseBasicParsing
        if ($release -and $release.tag_name) {
            return $release.tag_name
        }
    } catch {
        # Fallback to redirect inspection
    }

    # Strategy 2: Follow GitHub releases/latest redirect via direct or mirrors
    $redirectSearchList = @("") + $Proxies
    foreach ($proxy in $redirectSearchList) {
        $checkUrl = "${proxy}https://github.com/$Repo/releases/latest"
        try {
            $resp = Invoke-WebRequest -Uri $checkUrl -UseBasicParsing -TimeoutSec 8 -MaximumRedirection 5
            $finalUri = $resp.BaseResponse.ResponseUri.AbsoluteUri
            if ($finalUri -match "/releases/tag/([^/?#]+)") {
                return $Matches[1]
            }
        } catch {
            # Continue trying next proxy
        }
    }

    Write-Fail "Failed to resolve the latest version tag from GitHub. You can specify a version explicitly via: `$env:OPSVAULT_VERSION='v0.1.0'"
}

function Test-FileChecksum {
    param(
        [string]$FilePath,
        [string]$FileName,
        [string]$ChecksumsPath
    )

    if (-not (Test-Path $ChecksumsPath)) {
        return
    }

    $expectedHash = $null
    foreach ($line in (Get-Content -Path $ChecksumsPath)) {
        if ($line -match "^([a-fA-F0-9]{64})\s+\*?$([regex]::Escape($FileName))$") {
            $expectedHash = $Matches[1].ToLowerInvariant()
            break
        }
    }

    if (-not $expectedHash) {
        return
    }

    $actualHash = (Get-FileHash -Path $FilePath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actualHash -ne $expectedHash) {
        Write-Fail "SHA256 checksum mismatch for $FileName (expected $expectedHash, got $actualHash)"
    }
    Write-Ok "SHA256 checksum verified ($FileName)"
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
    $resolvedVersion = Resolve-LatestVersion -RequestedVersion $Version

    $targetName = "opsvault-windows-$arch"
    $archiveName = "$targetName-$resolvedVersion.zip"
    $standaloneName = "$targetName.exe"
    $baseDownloadUrl = "https://github.com/$Repo/releases/download/$resolvedVersion"

    Write-Info "Detected platform: windows/$arch"
    Write-Info "Target version:    $resolvedVersion"
    Write-Info "Install directory: $InstallDir"

    $tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("opsvault_install_" + [Guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null

    try {
        $checksumsPath = Join-Path $tmpDir "checksums.txt"
        Invoke-DownloadWithFallback -RawUrl "$baseDownloadUrl/checksums.txt" -DestPath $checksumsPath | Out-Null

        $binDir = Join-Path $InstallDir "bin"
        $configDir = Join-Path $InstallDir "configs"
        New-Item -ItemType Directory -Path $binDir -Force | Out-Null
        New-Item -ItemType Directory -Path $configDir -Force | Out-Null

        $binDest = Join-Path $binDir "opsvault.exe"
        $archivePath = Join-Path $tmpDir $archiveName

        Write-Info "Downloading $archiveName..."
        if (Invoke-DownloadWithFallback -RawUrl "$baseDownloadUrl/$archiveName" -DestPath $archivePath) {
            Test-FileChecksum -FilePath $archivePath -FileName $archiveName -ChecksumsPath $checksumsPath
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
            $ok = Invoke-DownloadWithFallback -RawUrl "$baseDownloadUrl/$standaloneName" -DestPath $standalonePath
            if (-not $ok) {
                Write-Fail "Failed to download OpsVault ($resolvedVersion) for windows/$arch"
            }
            Test-FileChecksum -FilePath $standalonePath -FileName $standaloneName -ChecksumsPath $checksumsPath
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
