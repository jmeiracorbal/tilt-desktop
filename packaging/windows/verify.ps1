param(
    [Parameter(Mandatory=$true)][string]$Package
)
$ErrorActionPreference = 'Stop'
$msi = (Resolve-Path $Package).Path
$installed = Join-Path $env:ProgramFiles 'Tilt Desktop\TiltDesktop.exe'
$shortcut = Join-Path ([Environment]::GetFolderPath('CommonPrograms')) 'Tilt Desktop.lnk'
$work = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $work | Out-Null
function Invoke-Installer([string]$Action, [string]$Log) {
    $p = Start-Process -FilePath msiexec.exe -ArgumentList "$Action `"$msi`" /qn /norestart /l*v `"$Log`"" -Wait -PassThru
    if ($p.ExitCode -ne 0) {
        Get-Content -LiteralPath $Log -Tail 100
        throw "Windows Installer failed with exit code $($p.ExitCode)"
    }
}
try {
    if ((Test-Path $installed) -or (Test-Path $shortcut)) { throw 'Runner already contains Tilt Desktop' }
    Invoke-Installer '/i' "$work/install.log"
    if (!(Test-Path $installed -PathType Leaf) -or !(Test-Path $shortcut -PathType Leaf)) { throw 'Installed application or Start menu shortcut missing' }
    $appHash = (Get-FileHash -LiteralPath $installed -Algorithm SHA256).Hash
    $sourceHash = (Get-FileHash -LiteralPath "$PSScriptRoot/../../cmd/tilt-desktop/TiltDesktop.exe" -Algorithm SHA256).Hash
    if ($appHash -ne $sourceHash) { throw 'Installed executable differs from build' }
    Invoke-Installer '/x' "$work/remove.log"
    if ((Test-Path $installed) -or (Test-Path $shortcut)) { throw 'Application or shortcut remains after uninstall' }
} finally {
    Remove-Item -LiteralPath $work -Recurse -Force
}
