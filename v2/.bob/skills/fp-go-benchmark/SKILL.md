---
name: fp-go-benchmark
description: Use when benchmarking fp-go/v2, checking for allocation or performance regressions, comparing against the benchmark reference/baseline, profiling allocations (pprof, -gcflags=-m), adding BenchmarkHot_/BenchmarkNative_ benchmarks or AllocsPerRun guards, or recording a new benchmark reference.
---

# fp-go benchmarking and regression gating

Benchmarks are run from `v2/` with fixed settings so that runs stay comparable. Background and history: `.bob/branch-changes-prompt.md` and `.bob/bench/README.md`.

## Files

- `.bob/bench/run.sh <out> [pkgs...]` runs with `-p 1 -run '^$' -bench . -benchmem -count 6 -benchtime 200ms` and keeps only benchstat-compatible lines. Environment: `MODDIR` (another checkout), `COUNT`, `BENCHTIME`, `BENCH`.
- `.bob/bench/reference.txt` is **the reference for all future work**: a full run at the end of phase E (middle ground). Its environment is in `README.md`. Tier 1 numbers in it equal the zero-allocation reference; Tier 2 numbers are the derived (reusing) operations.
- `.bob/bench/baseline.txt` is `main` (`d38798a2`). It is the **ceiling for Tier 2**: no benchmark may allocate more than there.
- `.bob/bench/tier1-regex.txt` is the `-only` regexp that selects the Tier 1 benchmarks (the Tier 1 packages, and the core-set `BenchmarkHot_*` of every other package).
- `.bob/bench/gate.sh new.txt` runs both allocation gates (see "The two gates").
- `.bob/bench/allocgate/main.go` fails if any benchmark has more allocs/op or more B/op than the old file.
- The historic files are `reference-zero-alloc.txt` (end of phase D, `87506e34`), `pr-head.txt`, `start.txt`, `native.txt`, `final.txt`, the `*-vs-*.txt` comparisons, and `remaining-allocs.md` (why the non-zero hot benchmarks still allocate).

## The two gates

The performance policy has two tiers (`AGENTS.md`, "Performance"), and each tier has its own gate. Both must pass.

| | Tier 1 (primitives and core set) | Tier 2 (derived operations) |
|---|---|---|
| allocs/op, B/op | not above `reference.txt`, selected with `-only "$(cat .bob/bench/tier1-regex.txt)"` | not above `baseline.txt` (`main`) |
| ns/op | no benchstat-significant slowdown against a local run of the reference commit | not slower than a local run of `main` (`d38798a2`) |

Tier 2 benchmarks may allocate more than `reference.txt`, as long as they stay at or below `main`. Inside that ceiling, the shorter, reusing version wins. Report such regressions, but they do not block. A Tier 2 benchmark that has to stay fused to meet the ceiling is a `// fused (tier 2 exception): <measured cost>` and goes into the report.

## Rules

- **allocs/op and B/op do not depend on the machine.** Compare them directly against `reference.txt`. They also do not depend on load, so quick alloc checks with `COUNT=1` may run in parallel with other work.
- **ns/op depends on the machine and the load.** Never compare your timings with numbers recorded on another machine. Re-run the reference commit locally (step 4). Run timing benchmarks only when nothing else runs (no subagents, no builds), one package after the other, with `COUNT=6`, and compare with `benchstat`.
- Never change existing benchmarks to make numbers look better, never special-case benchmark inputs, and always send results through the `//go:noinline` `hotUse` sink. Never delete a benchmark without a replacement that has a reference number.
- Some benchmarks are not deterministic, and `allocgate` ignores them by default (`-ignore`): `BenchmarkHeterogeneousHttpRequests` (network), `samples/presentation` `*_isPrime` (time-seeded random data, ±25 % allocs between runs) and `BenchmarkLoggingCallbacks_Logging` (growth of an unbounded buffer depends on `b.N`). Do not draw conclusions from their numbers.
- A slow package run is noise until proven otherwise. A full run takes about an hour, and the host load changes in that time (WSL, VMs, laptops). Before you report a timing regression, re-run the package alone and compare with `benchstat`.

## Procedure

1. **Quick allocation check of the packages you touched (both gates):**
   ```sh
   COUNT=1 BENCHTIME=50ms sh .bob/bench/run.sh /tmp/bob/new.txt ./<pkg> ./<pkg2>
   sh .bob/bench/gate.sh /tmp/bob/new.txt
   ```
   If it exits 1, the WORSE lines are regressions. Fix them; do not accept them. A WORSE line in gate 1 means a Tier 1 primitive got slower: usually a core primitive now calls a Tier 2 helper, or delegation one layer down costs an allocation (then keep the unrolled body and write the measured cost into its `// fused:` comment). A WORSE line in gate 2 means a derivation is more expensive than `main`: pick a cheaper transformer or precompute at build time; only as a last resort keep a `tier 2 exception`.
   Benchmark a snapshot (`MODDIR=<copy>`) if you keep editing while the run is in progress.
2. **Find the cause of an allocation.** Do not guess:
   ```sh
   go test -run '^$' -bench 'BenchmarkHot_X$' -benchmem -memprofile /tmp/bob/mem.out -o /tmp/bob/pkg.test ./<pkg>
   go tool pprof -sample_index=alloc_objects -list 'FuncName' /tmp/bob/pkg.test /tmp/bob/mem.out
   go build -gcflags='-m=2' ./<pkg> 2>&1 | grep -E 'can inline|cannot inline|inlining call|escapes|moved to heap'
   ```
   For CPU problems, use `-cpuprofile` and `pprof -top`/`-list`, and look for `runtime.mallocgc`, indirect calls and dictionary lookups. To confirm that a call was inlined, use `go tool objdump -s 'FuncName' /tmp/bob/pkg.test`.
3. **Guard what you fixed.** Add an `AllocsPerRun` test in `<pkg>/alloc_test.go`. See the `fp-go-hot-path` skill, step 5.
4. **Timing comparison on your machine** (with nothing else running), once per tier:
   ```sh
   REF=$(git log -1 --format=%h -- .bob/bench/reference.txt)
   git worktree add /tmp/bob/ref "$REF"
   git worktree add /tmp/bob/main d38798a2
   cp <pkg>/*_bench_test.go /tmp/bob/main/v2/<pkg>/   # main has no Hot benchmarks
   MODDIR=/tmp/bob/ref/v2  sh .bob/bench/run.sh /tmp/bob/ref.txt  ./<pkg>
   MODDIR=/tmp/bob/main/v2 sh .bob/bench/run.sh /tmp/bob/main.txt ./<pkg>
   sh .bob/bench/run.sh /tmp/bob/new.txt ./<pkg>
   benchstat /tmp/bob/ref.txt  /tmp/bob/new.txt   # read the Tier 1 rows (tier1-regex.txt)
   benchstat /tmp/bob/main.txt /tmp/bob/new.txt   # all rows: the main ceiling
   git worktree remove /tmp/bob/ref; git worktree remove /tmp/bob/main
   ```
   If you added benchmarks, copy the new `*_bench_test.go` files into the worktrees first, so that they get reference numbers. Acceptance: Tier 1 has no significant slowdown (p < 0.05) above 10 % against the reference commit; no benchmark is significantly slower than `main`.
5. **Full gate before a PR:**
   ```sh
   sh .bob/bench/run.sh /tmp/bob/full.txt
   sh .bob/bench/gate.sh /tmp/bob/full.txt
   ```
6. **Recording a new reference.** Do this only when a maintainer asks, or at the end of a performance task whose gains have been reviewed.
   1. Run a full `run.sh` on a quiet machine into `.bob/bench/reference.txt` (about 1 hour on 4 vCPU). Do nothing else in the meantime.
   2. Gate it: `gate.sh <new reference>` must pass; `allocgate -only "$(cat .bob/bench/tier1-regex.txt)" <old reference> <new reference>` must pass; a self-gate must report 0 changes. Tier 2 differences against the old reference must be listed in the commit message or report.
   3. Check the run for noise. Compare the geomean ns/op per package against the previous full run of the same code (`benchstat`, or the per-package ratio). Re-run every package that is more than 1.2× off with no code change to explain it. If the re-run agrees with the earlier run, replace that package's block in the reference with the re-run. Allocations stay identical; only timings change.
   4. Update the environment, the code commit, any re-run packages and the summary in `.bob/bench/README.md`. Commit the reference and the README together, signed and signed off.

## Report

When you finish performance work, report: the summary lines of both gates, `benchstat` geomean of Tier 1 against the reference and of everything against `main`, every Tier 1 benchmark that is still above 0 allocs together with its class (see `remaining-allocs.md`), every `tier 2 exception` with its measured cost, and the distance to the `BenchmarkNative_*` twin for the Tier 1 benchmarks you changed.
