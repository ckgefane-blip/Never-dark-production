[CmdletBinding()]
param(
    [string]$AndroidHome = $env:ANDROID_HOME,
    [string]$AndroidNdkHome = $env:ANDROID_NDK_HOME,
    [int]$AndroidApi = 24,
    [string]$Targets = "android/arm64,android/arm"
)

$ErrorActionPreference = "Stop"

# Reproducibly builds app/android/app/libs/transport_manager.aar and
# app/android/app/src/debug/libs/transport_manager.aar from transport-manager/.

$RepoRoot = Resolve-Path (Join-Path $PSScriptRoot "..")
$TmDir = Join-Path $RepoRoot "transport-manager"
$ReleaseDir = Join-Path $RepoRoot "app\android\app\libs"
$DebugDir = Join-Path $RepoRoot "app\android\app\src\debug\libs"

if (-not $AndroidHome -and $env:ANDROID_SDK_ROOT) { $AndroidHome = $env:ANDROID_SDK_ROOT }
if (-not $AndroidHome) { throw "ANDROID_HOME (or ANDROID_SDK_ROOT) must be set." }
if (-not $AndroidNdkHome) {
    $Candidate = Join-Path $AndroidHome "ndk\28.2.13676358"
    if (Test-Path $Candidate) { $AndroidNdkHome = $Candidate }
    else { throw "ANDROID_NDK_HOME must be set." }
}

$env:ANDROID_HOME = $AndroidHome
$env:ANDROID_NDK_HOME = $AndroidNdkHome

if (-not (Get-Command gomobile -ErrorAction SilentlyContinue)) {
    throw "gomobile not found in PATH. Install with: go install golang.org/x/mobile/cmd/gomobile@latest && gomobile init"
}

New-Item -ItemType Directory -Force -Path $ReleaseDir, $DebugDir | Out-Null
$ReleaseAar = Join-Path $ReleaseDir "transport_manager.aar"
$DebugAar = Join-Path $DebugDir "transport_manager.aar"

Write-Host "Building transport_manager.aar ($Targets, androidapi=$AndroidApi)..."
Write-Host "  ANDROID_HOME=$AndroidHome"
Write-Host "  ANDROID_NDK_HOME=$AndroidNdkHome"

Push-Location $TmDir
try {
    & gomobile bind -v "-target=$Targets" "-androidapi=$AndroidApi" -o $ReleaseAar .
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Pop-Location
}

Copy-Item -Force $ReleaseAar $DebugAar
Get-FileHash -Algorithm SHA256 $ReleaseAar, $DebugAar | Format-Table -AutoSize
Write-Host "Done."
