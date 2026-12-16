# Runs every fuzz target of this module, one after the other, each for the
# given time. Go fuzzes one target of one package at a time, and a target
# uses all cores, so there is nothing to gain from running them side by side.
#
#   tools\fuzz.ps1              every target for one minute
#   tools\fuzz.ps1 10s          every target for ten seconds
#   tools\fuzz.ps1 10m -Keep    and keep what the runs collect in the repository
#
# A target that fails is named at the end and the script ends with status 1.
# What it found is in testdata\fuzz\<target>\ of its package, where every
# later "go test" runs it again.
#
# The inputs that reach new code are kept by Go in its build cache, on this
# computer only (go env GOCACHE, removed by "go clean -fuzzcache"). With
# -Keep they are written to testdata\fuzz\<target>\ instead and read from
# there: commit them, and a run on any computer goes on from them. They are
# never thinned out, and every "go test" runs each of them, so keep them
# now and then, not always. -Keep uses -test.fuzzcachedir, a flag of the
# test binary that Go documents as meant for the go command.
param([string]$Duration = "1m", [switch]$Keep)

Set-Location (Join-Path $PSScriptRoot "..")
# as one string: PowerShell would cut a bare -test.fuzzcachedir=... at its period
# and behind the package: go test hands a flag it does not know, and all that
# follows it, to the test binary
$extra = @()
if ($Keep) { $extra += "-test.fuzzcachedir=testdata/fuzz" }
$failed = @()
$count = 0
foreach ($pkg in (go list ./...)) {
    foreach ($match in (go test -list '^Fuzz' $pkg | Select-String -CaseSensitive '^Fuzz')) {
        $target = $match.Line.Trim()
        $count++
        Write-Host "== $pkg $target ($Duration)"
        go test -run '^$' -fuzz "^$target`$" -fuzztime $Duration $pkg @extra
        if ($LASTEXITCODE -ne 0) { $failed += "${pkg}:$target" }
    }
}
if ($Keep) {
    Write-Host "what the runs collected is in testdata\fuzz of the packages: commit it to keep it"
}
if ($failed.Count -gt 0) {
    Write-Host "FAILED:"
    $failed | ForEach-Object { Write-Host "  $_" }
    exit 1
}
Write-Host "$count fuzz targets, no finding"
