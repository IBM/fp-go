# fp-go/v2 benchmarks

Everything needed to measure fp-go/v2 performance reproducibly. Procedures: `.bob/skills/fp-go-benchmark/SKILL.md`. History and findings: `.bob/branch-changes-prompt.md`.

## Reference (use this for all future assessments)

`reference.txt` is a full run of `sh .bob/bench/run.sh` with the defaults (`-p 1 -count 6 -benchtime 200ms`) at the end of phase E (middle ground, `.bob/middle-ground-prompt.md`).

| | |
|---|---|
| Code | `1002fb6a` on `refactor/patterns-changes` (end of phase E): a full run of `f38756bb`, with `readerreaderioeither`, `statereaderioeither` and `readeriooption` re-run after their measured Tier 1 cores were restored (`c18048ef`..`30ff65be`). The reference itself is committed in the commit that last touched `reference.txt`. |
| Machine | linux/amd64, AMD Ryzen 7 PRO 7840U, 4 vCPU (WSL VM), GOMAXPROCS 4 |
| Go | go1.27.5 |
| Recorded | 2026-12-18, full run 22:12 to 23:10 UTC, nothing else running |
| Packages | 60 benchmark packages, 1 563 benchmarks (436 `BenchmarkHot_*`, 436 `BenchmarkNative_*`), 6 runs each |
| Summary | 888 benchmarks at 0 allocs/op (213 of the hot ones). Tier 1 (the 777 benchmarks selected by `tier1-regex.txt`) allocates exactly as in the zero-allocation reference (`reference-zero-alloc.txt`, 516 of them at 0 allocs). Tier 2 allocates more than there in 132 benchmarks, and in none more than on `main`: against a local run of `d38798a2`, 0 of 1 551 benchmarks allocate more and 445 allocate fewer. |
| Noise | Compare timings only against a local re-run, never against these absolute numbers. |

The reference has **two gates** (`AGENTS.md`, "Performance"); `gate.sh` runs both:

- **Gate 1, Tier 1:** the benchmarks matched by `tier1-regex.txt` (the Tier 1 packages, and the core-set `BenchmarkHot_*` of every other package) must not allocate more than `reference.txt`, and must not be slower (benchstat p < 0.05) than a local re-run of the reference commit.
- **Gate 2, all:** no benchmark may allocate more than `baseline.txt` (`main`), and none may be slower than a local run of `d38798a2`.

```sh
sh .bob/bench/gate.sh new.txt
```

- **Allocations** (allocs/op, B/op) do not depend on the machine or the load. Gate them directly with `gate.sh` (or `go run .bob/bench/allocgate/main.go [-only "$(cat .bob/bench/tier1-regex.txt)"] <old> new.txt`).
- **Timings** (ns/op) depend on the machine. Re-run the reference commit (Tier 1) and `d38798a2` (Tier 2) locally with `MODDIR=<worktree>/v2 sh .bob/bench/run.sh ...` and compare with `benchstat`. On a busy or thermally throttled host, alternate both trees per repetition; two full runs of the same Tier 1 code taken hours apart differed by 3× geomean on this laptop.
- **Not deterministic, and ignored by `allocgate`:** `BenchmarkHeterogeneousHttpRequests` (network calls), `samples/presentation/benchmarks` `*_isPrime` and `*_isEven` (time-seeded random data; allocs vary from 539 to 1 073 and from 7 to 9 between runs of the same code), and `logging` `BenchmarkLoggingCallbacks_Logging` (an unbounded `bytes.Buffer`, so B/op depends on `b.N`).

## Files

| File | Content |
|---|---|
| `run.sh` | fixed-settings runner, benchstat-compatible output (`MODDIR`, `COUNT`, `BENCHTIME`, `BENCH`) |
| `allocgate/main.go` | fails (exit 1) if any benchmark allocates more (allocs/op, or B/op beyond `-btol`) than in the old file |
| `gate.sh`, `tier1-regex.txt` | the two gates of the tier policy, and the `-only` regexp that selects Tier 1 |
| `reference.txt` | **current reference**, see above |
| `reference-zero-alloc.txt` | the previous reference: end of the zero-allocation phase (`87506e34`), every operation fused |
| `middle-ground-inventory.md`, `middle-ground-report.md` | phase E: classification of every fused marker, and the outcome |
| `tier-gains.md`, `tier2-interleaved-{main,phaseD,phaseE}.txt` | gains per tier, `main` vs phase D vs phase E, with a three-way interleaved Tier 2 timing run |
| `baseline.txt` | `main` (`d38798a2`) with the Hot benchmarks copied in; windows/amd64, 16 threads. Use only its allocations. |
| `pr-head.txt`, `pr-head-vs-baseline.txt` | after the pattern overhaul (`5466f5c1`): 2.4× slower, 451 benchmarks with more allocations |
| `final-vs-baseline.txt` | end of the allocation-fix phase compared with a local run of `main` |
| `start.txt` | start of the zero-allocation phase (`3bed8de4`) |
| `native.txt` | the `BenchmarkNative_*` twins (plain Go floor) |
| `final.txt`, `final-vs-start.txt`, `final-vs-checked-in-baseline.txt` | end of the zero-allocation phase (`7c93f8e8`) |
| `remaining-allocs.md` | class (1 to 4) and pprof line of every Tier 1 hot benchmark that still allocates |

## Benchmark families

- `BenchmarkHot_*` in `<pkg>/hot_bench_test.go` (and `hot_extra_bench_test.go`): `Of`, `Map`, `Chain`, `ChainFirst`, `Ap`, pipelines, `Left` short-circuit, Do-notation, `TraverseArray10`, `TailRec1000`, each as `_Exec` (built once) and `_Build` (built per iteration). External test packages, public API only, results go into the `//go:noinline` `hotUse` sink.
- `BenchmarkNative_*` in `<pkg>/hot_native_bench_test.go`: the same work in plain idiomatic Go. These twins define the floor.
- `AllocsPerRun` guards in `<pkg>/alloc_test.go` (`//go:build !race`) make the 0-alloc results part of `go test ./...`.
