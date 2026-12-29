param([string]$Version='2.0.0')
$ErrorActionPreference='Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)
if($Version -notmatch '^\d+\.\d+\.\d+$'){throw 'Expected version x.y.z'}
$zip="Harbor-$Version-windows-amd64.zip"
$files=@('release/Harbor.exe','README.md','LICENSE','THIRD_PARTY_NOTICES.md','CHANGELOG.md','licenses','docs')
Compress-Archive -LiteralPath $files -DestinationPath "release/$zip" -CompressionLevel Optimal -Force
$items=@('Harbor.exe',$zip)
$items | ForEach-Object {
    $hash=(Get-FileHash -Algorithm SHA256 -LiteralPath "release/$_").Hash.ToLower()
    "$hash  $_"
} | Set-Content release/SHA256SUMS.txt -Encoding ascii
Get-Content release/SHA256SUMS.txt
