#Requires -Version 5.1
Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$Cwd = Get-Location
$Dist = Join-Path $Cwd "dist"
$Repo = "nagare-agent/nagare"
$Asset = "nagare-windows-amd64.zip"

$InstallRoot = Join-Path $env:LOCALAPPDATA "Programs\Nagare"
$Bin = Join-Path $InstallRoot "bin"
$Share = Join-Path $InstallRoot "resources"

function Add-ToUserPath {
    param([Parameter(Mandatory = $true)][string]$Dir)

    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $entries = @()
    if (-not [string]::IsNullOrWhiteSpace($userPath)) {
        $entries = $userPath -split ";" | Where-Object { -not [string]::IsNullOrWhiteSpace($_) }
    }

    $normalized = $Dir.TrimEnd("\")
    $exists = $entries | Where-Object { $_.TrimEnd("\") -ieq $normalized }
    if (-not $exists) {
        $newPath = ($entries + $normalized) -join ";"
        [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
        Write-Host "Added $normalized to your User PATH (restart your terminal to pick it up)."
    }

    if (($env:Path -split ";") -notcontains $normalized) {
        $env:Path = "$normalized;$env:Path"
    }
}

function Install-Local {
    param([Parameter(Mandatory = $true)][string]$DistDir)

    Write-Host "Installing Nagare"

    New-Item -ItemType Directory -Force -Path $Bin, $Share | Out-Null

    $coreSrc = Join-Path $DistDir "nagare-core.exe"
    $cliSrc = Join-Path $DistDir "nagare.exe"

    if (-not (Test-Path $coreSrc) -or -not (Test-Path $cliSrc)) {
        throw "Missing nagare-core.exe or nagare.exe in $DistDir"
    }

    Copy-Item -Force -Path $coreSrc -Destination (Join-Path $Bin "nagare-core.exe")
    Copy-Item -Force -Path $cliSrc -Destination (Join-Path $Bin "nagare.exe")

    $resourcesSrc = Join-Path $DistDir "resources"
    if (Test-Path $resourcesSrc) {
        Copy-Item -Force -Recurse -Path (Join-Path $resourcesSrc "*") -Destination $Share
    }

    $desktopSrc = $null
    foreach ($candidate in @("nagare-desktop.exe", "nagare-desktop-app.exe")) {
        $path = Join-Path $DistDir $candidate
        if (Test-Path $path) {
            $desktopSrc = $path
            break
        }
    }

    if ($null -ne $desktopSrc) {
        $desktopDest = Join-Path $Bin "nagare-desktop.exe"
        Copy-Item -Force -Path $desktopSrc -Destination $desktopDest

        $desktopDir = [Environment]::GetFolderPath("Desktop")
        if (-not [string]::IsNullOrWhiteSpace($desktopDir) -and (Test-Path $desktopDir)) {
            $shortcutPath = Join-Path $desktopDir "Nagare.lnk"
            $shell = New-Object -ComObject WScript.Shell
            $shortcut = $shell.CreateShortcut($shortcutPath)
            $shortcut.TargetPath = $desktopDest
            $shortcut.WorkingDirectory = $Bin
            $shortcut.Description = "Nagare Desktop Application"
            $shortcut.Save()
        }
    }

    Add-ToUserPath -Dir $Bin
    Write-Host "DONE (installed to $Bin)"
}

function Install-FromGitHub {
    if ($env:OS -ne "Windows_NT") {
        throw "Unsupported OS: this script is for Windows"
    }

    # PROCESSOR_ARCHITECTURE exists on every Windows PowerShell, unlike
    # RuntimeInformation.OSArchitecture (absent on older .NET Framework).
    $arch = if (-not [string]::IsNullOrWhiteSpace($env:PROCESSOR_ARCHITEW6432)) {
        $env:PROCESSOR_ARCHITEW6432
    } else {
        $env:PROCESSOR_ARCHITECTURE
    }
    if ($arch -ne "AMD64") {
        throw "Unsupported architecture: $arch (supported: AMD64)"
    }

    $version = if ([string]::IsNullOrWhiteSpace($env:NAGARE_VERSION)) {
        "latest"
    } else {
        $env:NAGARE_VERSION
    }

    $url = if ($version -eq "latest") {
        "https://github.com/$Repo/releases/latest/download/$Asset"
    } else {
        "https://github.com/$Repo/releases/download/$version/$Asset"
    }

    $tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("nagare-install-" + [guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory -Force -Path $tmpDir | Out-Null

    try {
        $zipPath = Join-Path $tmpDir $Asset
        $extractDir = Join-Path $tmpDir "extracted"
        Write-Host "Downloading $url ..."
        Invoke-WebRequest -Uri $url -OutFile $zipPath -UseBasicParsing
        Expand-Archive -Path $zipPath -DestinationPath $extractDir -Force
        Install-Local -DistDir $extractDir
    } finally {
        if (Test-Path $tmpDir) {
            Remove-Item -Recurse -Force -Path $tmpDir
        }
    }
}

$localCore = Join-Path $Dist "nagare-core.exe"
$localCli = Join-Path $Dist "nagare.exe"
if ((Test-Path $Dist) -and (Test-Path $localCore) -and (Test-Path $localCli)) {
    Install-Local -DistDir $Dist
    exit 0
}

Install-FromGitHub
