#!/bin/sh
# Runs every fuzz target of this module, one after the other, each for the
# given time. Go fuzzes one target of one package at a time, and a target
# uses all cores, so there is nothing to gain from running them side by side.
#
#   tools/fuzz.sh          every target for one minute
#   tools/fuzz.sh 10s      every target for ten seconds
#
# A target that fails is named at the end and the script ends with status 1.
# What it found is in testdata/fuzz/<target>/ of its package, where every
# later "go test" runs it again.
cd "$(dirname "$0")/.." || exit 1
duration=${1:-1m}
failed=""
count=0
for pkg in $(go list ./...); do
	for target in $(go test -list '^Fuzz' "$pkg" | grep '^Fuzz'); do
		count=$((count + 1))
		echo "== $pkg $target ($duration)"
		go test -run '^$' -fuzz "^$target\$" -fuzztime "$duration" "$pkg" || failed="$failed $pkg:$target"
	done
done
if [ -n "$failed" ]; then
	echo "FAILED:"
	for f in $failed; do echo "  $f"; done
	exit 1
fi
echo "$count fuzz targets, no finding"
