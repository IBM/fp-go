#!/bin/sh
# The two allocation gates of the two-tier performance policy (AGENTS.md, "Performance").
#
# usage: sh .bob/bench/gate.sh new.txt
#
#   Gate 1 (Tier 1): the primitives and the core set of every package must not
#           allocate more than reference.txt.
#   Gate 2 (all):    no benchmark may allocate more than main (baseline.txt).
#
# Exit status 1 if either gate reports a WORSE line. Timings are not gated here;
# compare them with benchstat against local runs (see the fp-go-benchmark skill).
new=${1:?usage: gate.sh new.txt}
dir=$(dirname "$0")
T1=$(cat "$dir/tier1-regex.txt")
ok=0
echo "--- gate 1: Tier 1 vs reference.txt"
go run "$dir/allocgate/main.go" -only "$T1" "$dir/reference.txt" "$new" || ok=1
echo "--- gate 2: all vs baseline.txt (main)"
go run "$dir/allocgate/main.go" "$dir/baseline.txt" "$new" || ok=1
exit $ok
