#!/bin/sh
# Runs every fuzz target of this module, one after the other, each for the
# given time. Go fuzzes one target of one package at a time, and a target
# uses all cores, so there is nothing to gain from running them side by side.
#
#   tools/fuzz.sh              every target for one minute
#   tools/fuzz.sh 10s          every target for ten seconds
#   tools/fuzz.sh 10m -keep    and keep what the runs collect in the repository
#
# A target that fails is named at the end and the script ends with status 1.
# What it found is in testdata/fuzz/<target>/ of its package, where every
# later "go test" runs it again.
#
# The inputs that reach new code are kept by Go in its build cache, on this
# computer only (go env GOCACHE, removed by "go clean -fuzzcache"). With
# -keep they are written to testdata/fuzz/<target>/ instead and read from
# there: commit them, and a run on any computer goes on from them. They are
# never thinned out, and every "go test" runs each of them, so keep them
# now and then, not always. -keep uses -test.fuzzcachedir, a flag of the
# test binary that Go documents as meant for the go command.
cd "$(dirname "$0")/.." || exit 1
duration=1m
keep=""
for arg in "$@"; do
	case "$arg" in
	-keep | --keep) keep="-test.fuzzcachedir=testdata/fuzz" ;;
	*) duration=$arg ;;
	esac
done
failed=""
count=0
# $keep stands behind the package: go test hands a flag it does not know, and
# all that follows it, to the test binary
for pkg in $(go list ./...); do
	for target in $(go test -list '^Fuzz' "$pkg" | grep '^Fuzz'); do
		count=$((count + 1))
		echo "== $pkg $target ($duration)"
		go test -run '^$' -fuzz "^$target\$" -fuzztime "$duration" "$pkg" $keep || failed="$failed $pkg:$target"
	done
done
if [ -n "$keep" ]; then
	echo "what the runs collected is in testdata/fuzz of the packages: commit it to keep it"
fi
if [ -n "$failed" ]; then
	echo "FAILED:"
	for f in $failed; do echo "  $f"; done
	exit 1
fi
echo "$count fuzz targets, no finding"
