$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $resource = 'version_windows_amd64.syso'
    & windres.exe -F pe-x86-64 -i version.rc -O coff -o $resource
    if ($LASTEXITCODE) { throw 'Failed to compile version information' }
    go build -trimpath -ldflags="-H windowsgui -s -w" -o EdgeHider.exe .
    if ($LASTEXITCODE) { throw 'Windows build failed' }
    $info = (Get-Item EdgeHider.exe).VersionInfo
    if ($info.ProductName -cne 'EdgeHider' -or $info.ProductVersion -ne '1.2.1.0' -or
        $info.FileVersion -ne $info.ProductVersion -or $info.OriginalFilename -cne 'EdgeHider.exe') {
        throw 'Invalid EdgeHider version resource'
    }
} finally {
    Remove-Item -LiteralPath $resource -ErrorAction SilentlyContinue
    Pop-Location
}
