param(
    [string]$Version = '0.1.0',
    [int]$BuildNumber = 2
)

$ErrorActionPreference = 'Stop'
$repositoryRoot = Split-Path -Parent $PSScriptRoot
$releaseDirectory = Join-Path $repositoryRoot 'releases'
$sourceApk = Join-Path $repositoryRoot 'build\app\outputs\flutter-apk\app-release.apk'
$releaseName = "GBackUp-v$Version-build$BuildNumber.apk"
$releasePath = Join-Path $releaseDirectory $releaseName

Push-Location $repositoryRoot
try {
    & flutter build apk --release "--build-name=$Version" "--build-number=$BuildNumber"
    if ($LASTEXITCODE -ne 0) {
        throw "Flutter release build failed with exit code $LASTEXITCODE."
    }
    if (-not (Test-Path -LiteralPath $sourceApk -PathType Leaf)) {
        throw "Flutter build did not produce the expected APK: $sourceApk"
    }

    New-Item -ItemType Directory -Path $releaseDirectory -Force | Out-Null
    Copy-Item -LiteralPath $sourceApk -Destination $releasePath -Force

    $artifacts = @(
        Get-ChildItem -LiteralPath $releaseDirectory -Filter 'GBackUp-v*-build*.apk' -File |
            Sort-Object LastWriteTime -Descending
    )
    for ($index = 3; $index -lt $artifacts.Count; $index++) {
        Remove-Item -LiteralPath $artifacts[$index].FullName
    }

    Write-Output "Demo APK saved to $releasePath"
}
finally {
    Pop-Location
}
