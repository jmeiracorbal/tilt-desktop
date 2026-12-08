param(
    [Parameter(Mandatory=$true)][string]$Output
)
$ErrorActionPreference = 'Stop'
$version = '0.0.1'
if ($env:GITHUB_REF_TYPE -eq 'tag') {
    if ($env:GITHUB_REF_NAME -notmatch '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$') {
        throw 'Invalid release tag'
    }
    $version = "$($Matches[1]).$($Matches[2]).$($Matches[3])"
    if ([long]$Matches[1] -gt 255 -or [long]$Matches[2] -gt 255 -or [long]$Matches[3] -gt 65535) {
        throw 'Version exceeds Windows Installer limits'
    }
}
$repo = (Resolve-Path "$PSScriptRoot/../..").Path
$exe = (Resolve-Path "$repo/cmd/tilt-desktop/TiltDesktop.exe").Path
$destination = [IO.Path]::GetFullPath($Output)
$work = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $work | Out-Null
try {
    dotnet tool install --tool-path "$work/tools" wix --version 5.0.2
    if ($LASTEXITCODE -ne 0) { throw 'WiX installation failed' }
    $wix = "$work/tools/wix.exe"
    Push-Location $work
    try {
        & $wix extension add WixToolset.UI.wixext/5.0.2
        if ($LASTEXITCODE -ne 0) { throw 'WiX UI extension installation failed' }
        & $wix build -arch x64 -ext WixToolset.UI.wixext -d "Version=$version" -d "Executable=$exe" -out $destination -pdbtype none "$PSScriptRoot/installer.wxs" "$PSScriptRoot/ui.wxs"
        if ($LASTEXITCODE -ne 0) { throw 'MSI build failed' }
    } finally { Pop-Location }
    if (!(Test-Path -LiteralPath $destination -PathType Leaf)) { throw 'MSI missing' }
} finally {
    Remove-Item -LiteralPath $work -Recurse -Force
}
