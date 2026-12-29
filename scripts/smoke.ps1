param([string]$Exe='release/Harbor.exe')
$ErrorActionPreference='Stop'
Set-Location (Split-Path -Parent $PSScriptRoot)
$Exe=(Resolve-Path $Exe).Path
if (Get-Process -Name Harbor -ErrorAction Ignore) {throw 'Close Harbor before testing.'}
Write-Output "SHA256: $((Get-FileHash -LiteralPath $Exe).Hash)"
$p=Start-Process -FilePath $Exe -WindowStyle Hidden -PassThru
try {
    Start-Sleep -Seconds 3
    if($p.HasExited){throw "Desktop exited early ($($p.ExitCode))"}
    $other=Start-Process -FilePath $Exe -WindowStyle Hidden -PassThru
    if(!$other.WaitForExit(4500) -or $other.ExitCode -ne 0){throw 'Duplicate launch error'}
    # The native title changes after the web UI renders its initial state.
    for($i=0;$i -lt 80;$i++){
        $p.Refresh()
        if($p.MainWindowHandle -and $p.MainWindowTitle -match 'Harbor 2\.0$'){break}
        Start-Sleep -Milliseconds 150
    }
    if(!$p.MainWindowHandle -or !$p.Responding -or $p.MainWindowTitle -notmatch 'Harbor 2\.0$'){throw 'UI not ready'}
    Write-Output "PASS WebView2 ready, title=$($p.MainWindowTitle) responding=$($p.Responding) duplicate=$($other.ExitCode)"
} finally {
    if(!$p.HasExited) { [void]$p.CloseMainWindow() }
}
if(!$p.WaitForExit(5000) -or $p.ExitCode -ne 0){throw 'Normal exit failed'}
Write-Output "PASS normal exit=$($p.ExitCode)"
