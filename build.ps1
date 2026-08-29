# Build script — run from the project root
$ErrorActionPreference = "Stop"
$BIN = "dist"
New-Item -ItemType Directory -Force -Path $BIN | Out-Null

$targets = @(
    @{ OS = "windows"; ARCH = "amd64"; EXT = ".exe" }
    @{ OS = "windows"; ARCH = "386";   EXT = ".exe" }
    @{ OS = "linux";   ARCH = "amd64"; EXT = "" }
    @{ OS = "linux";   ARCH = "arm64"; EXT = "" }
    @{ OS = "linux";   ARCH = "386";   EXT = "" }
    @{ OS = "linux";   ARCH = "arm";   EXT = "" }
)

foreach ($t in $targets) {
    $env:GOOS   = $t.OS
    $env:GOARCH = $t.ARCH
    $out = "$BIN/tg-mtproxy_$($t.OS)_$($t.ARCH)$($t.EXT)"
    Write-Host "Building $out ..."
    go build -ldflags="-s -w" -o $out .
}

$env:GOOS   = ""
$env:GOARCH = ""
Write-Host "`nDone. Binaries are in ./$BIN/"
