param(
    [string]$Version = "latest",
    [string]$Repo = "jntm7/pitterm",
    [string]$InstallDir = "$HOME\.local\bin"
)

$ErrorActionPreference = "Stop"

function Get-ArchPart {
    switch ($env:PROCESSOR_ARCHITECTURE.ToLower()) {
        "amd64" { return "amd64" }
        "arm64" { return "arm64" }
        default { throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)" }
    }
}

if (-not ($IsWindows -or $PSVersionTable.PSEdition -eq "Desktop")) {
    throw "This installer script is for Windows PowerShell/pwsh."
}

$assetName = "pitterm_windows_$(Get-ArchPart).zip"

if ($Version -eq "latest") {
    $baseUrl = "https://github.com/$Repo/releases/latest/download"
} else {
    $baseUrl = "https://github.com/$Repo/releases/download/$Version"
}

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

$tmpRoot = Join-Path ([System.IO.Path]::GetTempPath()) ("pitterm-install-" + [guid]::NewGuid().ToString("N"))
$zipPath = Join-Path $tmpRoot $assetName
$extractPath = Join-Path $tmpRoot "extract"

New-Item -ItemType Directory -Force -Path $tmpRoot | Out-Null
New-Item -ItemType Directory -Force -Path $extractPath | Out-Null

try {
    Write-Host "Downloading $assetName ($Version)..."
    try {
        Invoke-WebRequest -Uri "$baseUrl/$assetName" -OutFile $zipPath
    }
    catch {
        throw "Failed downloading $assetName from $baseUrl. Ensure the release exists and has this asset."
    }

    $checksumsPath = Join-Path $tmpRoot "checksums.txt"
    $haveChecksums = $true
    try {
        Invoke-WebRequest -Uri "$baseUrl/checksums.txt" -OutFile $checksumsPath
    }
    catch {
        $haveChecksums = $false
    }

    if ($haveChecksums) {
        $line = Get-Content $checksumsPath | Where-Object { $_ -match "\s$([regex]::Escape($assetName))$" } | Select-Object -First 1
        if ($line) {
            $expected = ($line -split "\s+")[0]
            $actual = (Get-FileHash -Path $zipPath -Algorithm SHA256).Hash
            if ($expected -ine $actual) {
                throw "Checksum mismatch for $assetName."
            }
        }
    }

    Expand-Archive -Path $zipPath -DestinationPath $extractPath -Force

    $binary = Join-Path $extractPath "pitterm.exe"
    if (-not (Test-Path $binary)) {
        throw "Could not locate pitterm.exe in extracted archive."
    }

    $destPath = Join-Path $InstallDir "pitterm.exe"
    Copy-Item -Path $binary -Destination $destPath -Force

    Write-Host "Installed pitterm to $destPath"
    Write-Host "Run: pitterm"
}
finally {
    if (Test-Path $tmpRoot) {
        Remove-Item -Path $tmpRoot -Recurse -Force
    }
}
