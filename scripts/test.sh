#!/bin/bash
# Checks everything: gofmt, vet, the packages' tests, and the window's in small groups, a few
# at a time. Those keep all they draw in memory, so they aren't run all at once.
#
#   scripts/test.sh          all of it, in about a minute
#   scripts/test.sh Kit      only the window's tests with a name that matches, and the packages
#
# It needs a display. GROUPS_AT_ONCE says how many groups run at a time, 4 if nothing is said.
set -u
cd "$(dirname "$0")/.." || exit 1
export GOWORK=off
pattern=${1:-.}
at_once=${GROUPS_AT_ONCE:-4}
groups=24
work=$(mktemp -d) || exit 1
trap 'rm -rf "$work"' EXIT
failed=0

unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
	echo "not formatted:"
	echo "$unformatted"
	failed=1
fi
go vet ./... || exit 1
go test -c -o "$work/window.test" . || exit 1
"$work/window.test" -test.list "$pattern" | grep '^Test' > "$work/names"
if [ ! -s "$work/names" ]; then
	echo "no test of the window matches $pattern"
	exit 1
fi
split -n "r/$groups" -d -a 2 "$work/names" "$work/group."
find "$work" -name 'group.*' -empty -delete

window=$(go list .)
go list ./... | grep -vx "$window" | xargs go test > "$work/packages" 2>&1 &
packages=$!

run_group() {
	timeout 300 "$work/window.test" -test.run "^($(paste -sd'|' "$1"))\$" > "$1.log" 2>&1 && touch "$1.ok"
}
export -f run_group
export work
find "$work" -name 'group.??' | sort | xargs -P "$at_once" -I{} bash -c 'run_group {}'
wait "$packages" || failed=1

for group in "$work"/group.??; do
	[ -e "$group.ok" ] && continue
	failed=1
	echo "--- a group of the window's tests failed:"
	grep -E -A12 '^\s*--- FAIL|^panic' "$group.log" || tail -n 20 "$group.log"
done
grep -v -e '^ok' -e 'no test files' "$work/packages"
echo "window: $(wc -l < "$work/names") tests, $(find "$work" -name '*.ok' | wc -l) of $(find "$work" -name 'group.??' | wc -l) groups passed"
echo "packages: $(grep -c '^ok' "$work/packages") passed"
if [ "$failed" -ne 0 ]; then
	echo "FAILED"
	exit 1
fi
echo "all passed"
