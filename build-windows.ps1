param(
  [string]$Configuration = "production"
)

$ErrorActionPreference = 'Stop'

function Reset-DirectoryContents {
  param(
    [Parameter(Mandatory = $true)]
    [string]$Path,
    [string[]]$Keep = @()
  )

  if (-not (Test-Path -LiteralPath $Path)) {
    New-Item -ItemType Directory -Path $Path -Force | Out-Null
    return
  }

  Get-ChildItem -LiteralPath $Path -Force |
    Where-Object { $Keep -notcontains $_.Name } |
    Remove-Item -Recurse -Force
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '.')).Path
$frontendDir = Join-Path $repoRoot 'frontend'
$backendDir = Join-Path $repoRoot 'backend'
$releaseDir = Join-Path $repoRoot 'release'
$releaseFrontendDir = Join-Path $releaseDir 'frontend-dist'
$staticDir = Join-Path $backendDir 'internal\webui\static'
$frontendDistDir = Join-Path $frontendDir 'dist\hardware-monitor'
$frontendBrowserDir = Join-Path $frontendDistDir 'browser'
$exePath = Join-Path $releaseDir 'check-hardware-windows.exe'

if (-not (Test-Path -LiteralPath (Join-Path $frontendDir 'node_modules'))) {
  Push-Location $frontendDir
  try {
    npm ci
  } finally {
    Pop-Location
  }
}

Push-Location $frontendDir
try {
  npm run build -- --configuration $Configuration
} finally {
  Pop-Location
}

if (-not (Test-Path -LiteralPath $frontendDistDir)) {
  throw "Frontend build output was not found at $frontendDistDir"
}

if (-not (Test-Path -LiteralPath $frontendBrowserDir)) {
  throw "Angular browser output was not found at $frontendBrowserDir"
}

Reset-DirectoryContents -Path $releaseDir
Reset-DirectoryContents -Path $releaseFrontendDir
Reset-DirectoryContents -Path $staticDir -Keep @('.gitignore', 'index.html')

Get-ChildItem -LiteralPath $frontendBrowserDir -Force |
  Copy-Item -Destination $releaseFrontendDir -Recurse -Force

Get-ChildItem -LiteralPath $frontendBrowserDir -Force |
  Copy-Item -Destination $staticDir -Recurse -Force

$licenseFile = Join-Path $frontendDistDir '3rdpartylicenses.txt'
if (Test-Path -LiteralPath $licenseFile) {
  Copy-Item -LiteralPath $licenseFile -Destination (Join-Path $releaseFrontendDir '3rdpartylicenses.txt') -Force
}

Push-Location $backendDir
try {
  go build -trimpath -ldflags '-s -w' -o $exePath ./cmd/server
} finally {
  Pop-Location
}

Write-Host "Built Windows executable: $exePath"
Write-Host "Frontend assets copied to: $releaseFrontendDir"
