# fp-go/v2 benchmarks

Everything needed to measure fp-go/v2 performance reproducibly. Procedures: `.bob/skills/fp-go-benchmark/SKILL.md`. History and findings: `.bob/branch-changes-prompt.md`.

## Reference (use this for all future assessments)

`reference.txt` is a full run of `sh .bob/bench/run.sh .bob/bench/reference.txt` with the defaults (`-p 1 -count 6 -benchtime 200ms`).

| | |
|---|---|
| Code | `87506e34` (end of the zero-allocation work on `refactor/patterns-changes`). The reference itself is committed in the commit that last touched `reference.txt`. |
| Machine | linux/amd64, AMD Ryzen 7 PRO 7840U, 4 vCPU (WSL VM), GOMAXPROCS 4 |
| Go | go1.27.5 |
| Recorded | 2026-12-18, full run 13:49 to 14:46 UTC. The blocks of `di`, `effect`, `optics/prism`, `readereither`, `readerio`, `readerioeither`, `readeriooption`, `readerreaderioeither` and `readerresult` were re-run at 14:56 to 15:31, because host load had slowed them 1.5 to 4.3× (no code change). Allocations are identical in both runs. |
| Packages | 60 benchmark packages, 1 563 benchmarks (436 `BenchmarkHot_*`, 436 `BenchmarkNative_*`), 6 runs each |
| Summary | 981 benchmarks at 0 allocs/op (284 of the hot ones). Against `main` (local run of `d38798a2`): 4.5× faster geomean over 1 116 benchmarks, 13× over 425 hot ones, 470 allocate fewer, 0 hot ones allocate more. Hot is 1.09× its native twin on average (353 of 436 within 1.5×). |
| Noise | The host (WSL) carried background load. Timings are about 1.16× slower geomean than the interleaved `final.txt` of the same code. Compare timings only against a local re-run, never against these absolute numbers. |

- **Allocations** (allocs/op, B/op) do not depend on the machine or the load. Gate against `reference.txt` directly:
  `go run .bob/bench/allocgate/main.go .bob/bench/reference.txt new.txt`
- **Timings** (ns/op) depend on the machine. Re-run the reference commit locally with `MODDIR=<worktree>/v2 sh .bob/bench/run.sh ...` and compare with `benchstat`.
- **Not deterministic, and ignored by `allocgate`:** `BenchmarkHeterogeneousHttpRequests` (network calls), `samples/presentation/benchmarks` `*_isPrime` (time-seeded random data; allocs vary from 539 to 1 073 between runs of the same code), and `logging` `BenchmarkLoggingCallbacks_Logging` (an unbounded `bytes.Buffer`, so B/op depends on `b.N`).

## Files

| File | Content |
|---|---|
| `run.sh` | fixed-settings runner, benchstat-compatible output (`MODDIR`, `COUNT`, `BENCHTIME`, `BENCH`) |
| `allocgate/main.go` | fails (exit 1) if any benchmark allocates more (allocs/op, or B/op beyond `-btol`) than in the old file |
| `reference.txt` | **current reference**, see above |
| `baseline.txt` | `main` (`d38798a2`) with the Hot benchmarks copied in; windows/amd64, 16 threads. Use only its allocations. |
| `pr-head.txt`, `pr-head-vs-baseline.txt` | after the pattern overhaul (`5466f5c1`): 2.4× slower, 451 benchmarks with more allocations |
| `final-vs-baseline.txt` | end of the allocation-fix phase compared with a local run of `main` |
| `start.txt` | start of the zero-allocation phase (`3bed8de4`) |
| `native.txt` | the `BenchmarkNative_*` twins (plain Go floor) |
| `final.txt`, `final-vs-start.txt`, `final-vs-checked-in-baseline.txt` | end of the zero-allocation phase (`7c93f8e8`) |
| `remaining-allocs.md` | class (1 to 4) and pprof line of every hot benchmark that still allocates |

## Benchmark families

- `BenchmarkHot_*` in `<pkg>/hot_bench_test.go` (and `hot_extra_bench_test.go`): `Of`, `Map`, `Chain`, `ChainFirst`, `Ap`, pipelines, `Left` short-circuit, Do-notation, `TraverseArray10`, `TailRec1000`, each as `_Exec` (built once) and `_Build` (built per iteration). External test packages, public API only, results go into the `//go:noinline` `hotUse` sink.
- `BenchmarkNative_*` in `<pkg>/hot_native_bench_test.go`: the same work in plain idiomatic Go. These twins define the floor.
- `AllocsPerRun` guards in `<pkg>/alloc_test.go` (`//go:build !race`) make the 0-alloc results part of `go test ./...`.
