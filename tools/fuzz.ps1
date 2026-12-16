# Runs every fuzz target of this module, one after the other, each for the
# given time. Go fuzzes one target of one package at a time, and a target
# uses all cores, so there is nothing to gain from running them side by side.
#
#   tools\fuzz.ps1          every target for one minute
#   tools\fuzz.ps1 10s      every target for ten seconds
#
# A target that fails is named at the end and the script ends with status 1.
# What it found is in testdata\fuzz\<target>\ of its package, where every
# later "go test" runs it again.
param([string]$Duration = "1m")

Set-Location (Join-Path $PSScriptRoot "..")
$failed = @()
$count = 0
foreach ($pkg in (go list ./...)) {
    foreach ($match in (go test -list '^Fuzz' $pkg | Select-String -CaseSensitive '^Fuzz')) {
        $target = $match.Line.Trim()
        $count++
        Write-Host "== $pkg $target ($Duration)"
        go test -run '^$' -fuzz "^$target`$" -fuzztime $Duration $pkg
        if ($LASTEXITCODE -ne 0) { $failed += "${pkg}:$target" }
    }
}
if ($failed.Count -gt 0) {
    Write-Host "FAILED:"
    $failed | ForEach-Object { Write-Host "  $_" }
    exit 1
}
Write-Host "$count fuzz targets, no finding"
