#!/bin/sh
# Copyright (c) 2023 - 2025 IBM Corp.
# All rights reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Runs the fp-go/v2 benchmarks with fixed settings, so that runs can be
# compared with benchstat.
#
# Usage:
#   sh .bob/bench/run.sh <output-file> [packages...]
#
# Environment:
#   MODDIR     module directory to benchmark (default: the v2 module that
#              contains this script). Point it at a checkout of the baseline
#              commit to benchmark the baseline with the same settings.
#   COUNT      repetitions per benchmark (default 6, benchstat needs >= 6)
#   BENCHTIME  -benchtime value (default 200ms)
#   BENCH      -bench regexp (default ".")
#
# Packages run one at a time (-p 1) so that benchmarks do not compete for
# CPUs. Only "Benchmark" result lines and the goos/goarch/pkg/cpu headers are
# written to the output file, which keeps it benchstat compatible.
set -eu

if [ $# -lt 1 ]; then
	echo "usage: $0 <output-file> [packages...]" >&2
	exit 2
fi

out=$1
shift
case "$out" in
/* | [A-Za-z]:*) ;;
*) out="$(pwd)/$out" ;;
esac

script_dir=$(cd "$(dirname "$0")" && pwd)
cd "${MODDIR:-$script_dir/../..}"

if [ $# -eq 0 ]; then
	set -- ./...
fi

go test -p 1 -run '^$' -bench "${BENCH:-.}" -benchmem \
	-count "${COUNT:-6}" -benchtime "${BENCHTIME:-200ms}" -timeout 180m "$@" |
	grep -E '^(goos|goarch|pkg|cpu):|^Benchmark.*ns/op|^(FAIL|panic|---)' >"$out"

if grep -qE '^(FAIL|panic)' "$out"; then
	echo "benchmark run failed, see $out" >&2
	exit 1
fi
