param([string]$FrpcPath, [switch]$SkipTests)
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)
$env:GOOS='windows'
$env:GOARCH='amd64'
$env:CGO_ENABLED='0'
function RunGo {
    & go @args
    if ($LASTEXITCODE) { throw "go $args : $LASTEXITCODE" }
}
function Verify([string]$File, [string]$Digest) {
    if ((Get-FileHash -LiteralPath $File -Algorithm SHA256).Hash -ne $Digest) {
        throw "SHA-256 mismatch: $File"
    }
}
New-Item -ItemType Directory -Force -Path 'release', '.local/tools' | Out-Null
if (!$FrpcPath) {
    $package = 'frp_0.61.1_windows_amd64'
    $zip = ".local/tools/$package.zip"
    if (!(Test-Path $zip)) {
        Invoke-WebRequest "https://github.com/fatedier/frp/releases/download/v0.61.1/$package.zip" -OutFile "$zip.part"
        Move-Item -LiteralPath "$zip.part" -Destination $zip
    }
    Verify $zip 'E0094CD0BAF03D5FF9CE9739199406871AD8788CF51E766F00AD3A9E7A836F3A'
    Expand-Archive -LiteralPath $zip -DestinationPath '.local/tools' -Force
    $FrpcPath = ".local/tools/$package/frpc.exe"
}
Verify $FrpcPath 'D9A8CF8BC61BD5C8D57A2A4801316A18291F76D45DC5FD8AAF425BD91B57159D'
$inFile = [IO.File]::OpenRead((Resolve-Path $FrpcPath).Path)
$outFile = [IO.File]::Create("$PWD/assets/components/frpc.exe.gz")
$gz = [IO.Compression.GZipStream]::new($outFile, [IO.Compression.CompressionLevel]::Optimal)
try { $inFile.CopyTo($gz) } finally { $gz.Dispose(); $inFile.Dispose(); $outFile.Dispose() }
RunGo mod verify
RunGo run ./cmd/resources
if (!$SkipTests) {
    RunGo vet ./...
    RunGo test -count=1 ./...
}
RunGo build -trimpath -buildvcs=false '-ldflags=-s -w -H=windowsgui' -o release/Harbor.exe .
$sha = (Get-FileHash release/Harbor.exe).Hash.ToLower()
"$sha  Harbor.exe" | Set-Content release/SHA256SUMS.txt -Encoding ascii
Get-Item release/Harbor.exe | Select-Object Name,Length
Write-Output "SHA-256: $sha"
