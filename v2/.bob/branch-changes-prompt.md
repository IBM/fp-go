You are working on fp-go/v2 (module `github.com/IBM/fp-go/v2`, working directory `/workspace/fp-go/v2`) on top of the branch `refactor/patterns-changes` (PR #314). This briefing documents everything the branch changed relative to `main` (merge-base `d38798a2`), why it changed, what it did to performance, and how to measure future work against the benchmark reference that the branch leaves behind. Read it before you change library code, and read the skills `fp-go-hot-path` and `fp-go-benchmark` in `.bob/skills/` before you touch a hot path or a benchmark. The rules derived from this work are in `AGENTS.md` ("Performance" and "Concurrency in Tests"). They are binding.

# Summary

- 159 commits on top of `d38798a2`, 918 files, +143 687 / −14 094 lines. Most of the added lines are tests: +71 000 lines in `*_test.go` and `*/testing`.
- Non-generated production code: 188 880 lines at `d38798a2`, 183 750 after the pattern overhaul, 192 733 at the end. The fast version is 2 % larger than `main` and 5 % larger than the overhaul.
- Public API: unchanged. `apidiff` against `d38798a2` reports no incompatible changes.
- Behaviour: unchanged. That covers laziness, evaluation order, short-circuiting, which `Left` wins, nil versus empty results, cancellation, resource release, and parallel `Ap`. One exception was restored rather than kept: the overhaul had moved `ma(r2)` in `readerioeither.SequenceReaderIO` out of the IO. That was reverted to the baseline behaviour.
- Speed: across the 425 `BenchmarkHot_*` benchmarks, the geometric mean of ns/op is 13.8× faster than the start of the zero-allocation phase and 15.4× faster than `main` on the same machine. Across all 1 116 comparable benchmarks it is 5.3× faster than `main`. These numbers come from `final.txt`. The new `reference.txt` measured 13× and 4.5× under some host load, with identical allocations.
- Allocations: 275 of the 425 hot benchmarks run at 0 allocs/op, up from 102. No hot benchmark allocates more than on `main`.
- Distance to plain Go: the library is now on average 1.05× its hand-written `BenchmarkNative_*` twin, and 356 of the 436 twinned hot benchmarks are within 1.5×.

# The five phases, what changed and why

## Phase A: point-free clean-ups (2026-12-01 to 12-15, 38 commits, `17a4a2e6`..`563923e4`)

Small refactors that express helpers through existing combinators (`F.Bind1st`, `F.Bind2nd`, `F.Curry2`, `Swap`, `Fold`). This phase also dropped no-op `//go:inline` directives in the IO/reader packages. The compiler ignores that directive; it is only a comment.

Why: to shrink the code and reuse patterns. Net −1 548 lines.

## Phase B: pattern overhaul (2026-12-16, 55 commits, prompt `.bob/overhaul-prompt.md`, up to `5466f5c1`)

The library was rebuilt bottom-up, layer by layer (foundations, `internal/` type classes and transformers, data types, single effects, stacked effects, `context`/`idiomatic`, consumers). The main changes:

- `MonadX` became a delegation to the curried `X`, and operations were derived from `Fold`/`Chain` and the type-class helpers in `internal/` (`functor`, `apply`, `chain`, `fromeither`, ...).
- Stacked effects were derived through the transformers `internal/readert`, `eithert`, `optiont` and `statet`. `readert.Alt` and `optiont.OrElse` were added.
- Specialisations now delegate to the general packages: `result` to `either`, `ioresult` to `ioeither`, `readerresult` to `readereither[R, error]`, `context/*` to the plain stacks.
- Most of `internal/common` (the Either helpers) was deleted and its code moved into the public packages.
- About 170 `laws_test.go` files and the law helpers in `*/testing` were added: functor, applicative, monad, alt, monoid, traversable, transformer morphism, optics, laziness and effect order.

Why: the goal was less code through reuse ("smaller, pattern-based code matters more than speed"). **That goal was wrong for a library that many projects depend on, and it has been withdrawn.** The law tests are the lasting value of this phase. They are what made the later performance work safe.

Result: at `5466f5c1` the benchmarks ran 2.4× slower than on `main` (geometric mean over 991 benchmarks), 451 benchmarks allocated more, and CI failed under `-race`. Examples: `either` MonadMap went from 1.1 ns/0 allocs to 97 ns/5 allocs, `option` Map ×5 from 0.24 ns to 1 381 ns/37 allocs, and `context/readerioresult` TailRec1000 from 0 to 6 008 allocs. The full comparison is in `.bob/bench/pr-head-vs-baseline.txt`.

## Phase C: allocation fix (40 commits, prompt `.bob/allocation-fix-prompt.md`, `f3331a3a`..`a4459944`)

- Measurement infrastructure was added: `.bob/bench/run.sh`, `hot_bench_test.go` in 23 (now 28) packages, and `baseline.txt` (`d38798a2`, windows, 16 threads).
- The races were fixed in the tests, not in the library (`87097c44`). Test fixtures recorded effects in plain slices from IO actions that run under the parallel `io.MonadAp`, the parallel `Eq` of the reader-IO stacks, or parallel traversals. Now they go through mutex-guarded `recordEffect`/`countEffect` helpers or atomics, and order assertions use `ApSeq`.
- Direct primitives were restored. `MonadX` is the implementation again and `X` is one closure that calls it. `readert` got its direct closures back with the baseline evaluation order, `TailRec` is a loop again, and `array` `Chain`/`Filter`/`Partition` run in a single pass. Field-level Either primitives went back into `internal/common`.
- Parallel `Ap` now uses one heap struct with a `sync.WaitGroup` instead of a channel (`40c600e7`). A buffered channel costs an extra allocation, and an unbuffered one leaks the goroutine if the other side panics.

Why: allocations on hot paths are paid by every consumer, millions of times per second. The rule became: reuse where it is free, and fewer allocations win where reuse costs one.

Result: no benchmark above the baseline any more, and the speed was roughly back to `main`.

## Phase D: zero allocations (26 commits, prompt `.bob/zero-alloc-prompt.md`, `3bed8de4`..`87506e34`)

- `start.txt` (`3bed8de4`) was recorded first. Then `BenchmarkNative_*` twins were added in `hot_native_bench_test.go` (28 packages) as the definition of the floor (`44c36467`).
- Derived operations were fused into one closure each, bottom-up through all layers (`io`, `ioeither`, `readerio`, `reader*`, `iooption`/`lazy`/`identity`, `state*`, the data types, the stacked effects, `context/*`, `idiomatic/*`). The closures call the primitives statically. Each fused body carries a `// fused: <what the derivation costs>` comment and is pinned to its old generic derivation by a `fused_laws_test.go` (28 packages).
- Literal constructors (`63fcb2c6`). `Of`/`Left`/`Right`/`Some`/`None` delegated through 1 to 3 generic layers, and each hop costs about 8 of the inline budget of 80. A user Kleisli arrow that returns `Of` in two branches therefore no longer inlined, and every `TailRec` step allocated. They are now one literal closure around the data constructor, pinned by `ctor_laws_test.go` (15 packages). This took `TailRec1000` in `io`, `ioeither`, `iooption`, `ioresult`, `reader`, `readeroption` and `context/readerresult` from 1 000 to 0 allocs.
- Capture the value, not the `Either` (`e8fd3577`). A smaller closure lets callers inline it.
- `internal/parallel` (`2a2728eb`, `7a6cc2e4`) is one shared parallel core for all parallel applicatives and traversals. It uses one result slot, one goroutine per value, and one shared method value with an atomic index counter instead of a closure per goroutine. The input order is kept and the leftmost failure wins.
- Cancellation-aware `context/*` operations (`edff43eb`) check `ctx.Err()` inline instead of wrapping every continuation in `WithContextK`.
- `circuitbreaker` (`19553e49`) uses `errors.AsType` on Go 1.26 and later, with a build-tagged `errors.As` fallback. With `errors.As`, the target escapes and costs one allocation per checked type.
- `number` (`f2d9a676`): stateless `Sum`/`Product` semigroups and monoids are small value types with methods instead of method values over `MakeSemigroup`. This made array Fold1000 2× faster.
- Collections: pre-sized results, a single pass, no `[][]B` plus `Flatten`, one shared buffer for `Partition`, and pre-sized maps in `record`/`option.TraverseRecord` (`e90af65e`, `0b2928e6`).
- `alloc_test.go` with `testing.AllocsPerRun` guards (31 packages, `//go:build !race`), so that CI catches regressions.
- The remaining allocations are classified in `.bob/bench/remaining-allocs.md`.

Why: the baseline is only the ceiling, and the target is the physical floor: zero allocations and plain-Go speed, without giving up the patterns. The derivation moves to compile time, where the compiler can inline static calls, instead of running as chains of function values at run time.

## Phase E: middle ground (2026-12-18, 34 commits from `95cfc613`, prompt `.bob/middle-ground-prompt.md`)

Phase D had made the library fast by fusing almost every operation into one hand-written closure: 530 `// fused`/`// direct` markers in 40 packages, 132 hand-written Either branches (`either.Unwrap` + `if either.IsLeft`) outside `either`, `internal/statet` used by no package, seven copies of the `ioref` lock sequence, and 11 000 lines of `fused_laws_test.go` that held the copies in place. Every copy was a place where a fix had to be repeated. Phase E introduced **two tiers**:

- **Tier 1, performance wins:** the data types, `io`, `reader`, the shared cores (`internal/common`, `internal/parallel`, `tailrec`, `number`, the loops of `array`, `record`, `iterator/iter`), and the **core set** of every other package (literal constructors, `MonadMap`, `MonadChain`, `MonadAp`, `TailRec`, the traverse loop). The fused code stays. A core primitive of a stack delegates one layer down instead of unrolling to the Either fields, unless that costs a measured allocation or a benchstat-significant slowdown; the measurement then goes into the `// fused:` comment.
- **Tier 2, reuse wins:** everything else is derived through the `internal/` transformers and type-class helpers, the package's own operations, or the layer below. Allocations are allowed up to `main`.

What changed:

- `internal/statet` was rewritten (direct calls, continuations built once, `ChainFirst`, `Asks`, `Local`, `Get`/`Gets`/`Modify`, `FromState`, `WithResource`, `Uncurry`) and is again the source of `state`, `stateio` and `statereaderioeither`; `context/statereaderioresult` reaches it through `statereaderioeither` and only keeps its own `ctx.Err()` core. `internal/readert` gained `Lift1`/`MonadLift2`/`Lift2`, `internal/array` `Clone`, `internal/record` `UnzipMap`/`FromArrays`. All have their own law tests.
- `ioref` has one locked read-modify-write core (`modify`), and the seven `Modify*` variants are built on it.
- The core primitives that unrolled through two or three layers delegate one layer down (33 sites in `.bob/bench/middle-ground-inventory.md`). Kept unrolled, with the measurement in the comment: `readerreaderioeither.MonadMap` (+29 % ns/op when delegated) and `MonadChain` (+1 alloc, ~30×), `context/readerreaderioresult.MonadChain`, `readeriooption.MonadChain` (+10 %), `statereaderioeither.MonadAp` (+50 % with `either.MonadChain`), and `context/statereaderioresult.MonadChain`/`MonadAp` (2× ns/op).
- The 313 Tier 2 sites of the inventory were replaced by their derivation, mostly by restoring the derivation of phase C or `main`. Their pins in `fused_laws_test.go` and their 0-alloc guards were deleted (11 073 → 7 746 and 5 518 → 4 370 lines); law and behavioural tests were kept.
- One Tier 1 fix that phase E itself needed: `context/readerioresult.withCancelCauseFunc`, part of the parallel `Ap`, had gone through Tier 2 helpers and cost 26 allocations per run; it is one direct closure again.

Result (`.bob/bench/middle-ground-report.md`): markers 530 → 194 (all Tier 1, no Tier 2 exception), hand-written Either branches outside `either` 132 → 17 (TailRec, traverse and unfold loops, and the measured unrolled cores above), production code of the stacks at or below `main` except for Tier 1 core code (`readeroption` +28, `statereaderioeither` +2). Tier 1 allocates exactly as in the zero-allocation reference. Tier 2 allocates more than there in 132 benchmarks, but in none more than on `main` (445 allocate fewer than on `main`, 0 more). Timing, in interleaved runs on one machine: Tier 1 core hot benchmarks geomean 0.999 against the phase D code, Tier 2 geomean 0.537 against `main`.

Gains per tier (`.bob/bench/tier-gains.md`): Tier 1 keeps the phase D speed and allocations (Hot/Native 1.19×, allocation sum −73 % against `main`) with unchanged code size. Tier 2 is 3 665 lines shorter than in phase D and 5 453 shorter than on `main`. In a three-way interleaved run its derived hot operations are about 62× slower than the fused phase D bodies (tens to hundreds of ns per run), but still 1.76× faster than `main`, none slower, and they keep half of the allocation reduction of phase D.

# Performance results

All numbers come from `.bob/bench/*.txt`: linux/amd64, AMD Ryzen 7 PRO 7840U, 4 vCPU WSL VM, Go 1.27.5, `run.sh` defaults (`-count 6 -benchtime 200ms`). Each value is the median of 6 runs.

| Comparison | Benchmarks | Geomean ns/op | Fewer allocs | More allocs | 0 allocs/op before → after |
|---|---|---|---|---|---|
| `main` → overhaul head (`pr-head-vs-baseline.txt`) | 991 all | 2.41× slower | 18 | 451 | 411 → 321 |
| `main` (local run) → final | 1 116 all | 5.3× faster | 469 | 2 (+1 to 6 B, goroutines) | 422 → 671 |
| `main` (local run) → final | 425 hot | 15.4× faster | 318 | 0 | 82 → 275 |
| start (`3bed8de4`) → final (`final-vs-start.txt`) | 425 hot | 13.8× faster | 297 | 0 | 102 → 275 |
| final hot / `Native` twin | 436 | 1.05× | | | 356 within 1.5× |

Of the 425 hot benchmarks, 94 got at least 100× faster than the start and 209 at least 10× faster. None got slower.

Geomean speedup of the hot benchmarks per package, from start to final:

| Package | ×faster | 0 allocs | Package | ×faster | 0 allocs |
|---|---|---|---|---|---|
| context/statereaderioresult | 386 | 7/11 | readerio | 10.6 | 27/44 |
| context/readerreaderioresult | 136 | 7/15 | stateio | 10.3 | 7/10 |
| context/readerresult | 116 | 12/15 | ioresult | 9.3 | 11/15 |
| statereaderioeither | 56 | 7/11 | readereither | 8.9 | 12/15 |
| readerreaderioeither | 28 | 7/15 | either | 7.3 | 9/13 |
| readerioresult | 27 | 7/15 | readeriooption | 5.5 | 10/17 |
| ioeither | 27 | 51/74 | lazy, array | 4.9 | 10/13, 6/19 |
| readerioeither | 25 | 7/15 | io | 3.7 | 12/16 |
| readeroption | 24 | 10/13 | identity, reader | 3.5 | 11/11, 10/13 |
| circuitbreaker | 23 | 2/2 | optics/lens | 3.2 | 6/7 |
| iooption | 20 | 10/14 | record, state | 1.9, 1.7 | 2/12, 10/11 |

Largest improvements (ns/op, start → final):

| Benchmark | Start | Final | Allocs |
|---|---|---|---|
| context/readerreaderioresult Hot_ChainFirst_Exec | 6 176 ns | 3.1 ns | 28 → 0 |
| context/statereaderioresult Hot_Of_Exec | 2 742 ns | 1.5 ns | 7 → 0 |
| context/readerreaderioresult Hot_Chain_Build | 5 580 ns | 3.4 ns | 21 → 0 |
| context/statereaderioresult Hot_Chain_Build | 7 709 ns | 5.3 ns | 28 → 0 |
| context/readerresult Hot_Pipeline_Build | 8 276 ns | 9.8 ns | 30 → 0 |
| readerio Hot_DoBindLet_Build | 882 ns | 1.5 ns | 29 → 0 |
| ioeither Hot_Bracket_Build | 468 ns | 1.1 ns | 13 → 0 |

## Where the library is still far from plain Go (open work)

| Gap to `Native` | Benchmarks | Cause |
|---|---|---|
| 50 to 264× | `TailRec1000_Exec` in `readerio`, `readerioeither`, `readerioresult`, `readeriooption`, `readerreaderioeither`, `context/readerreaderioresult` (1 001 to 2 002 allocs) | class 2: the benchmark's Kleisli arrow builds an `Of` closure per step that does not inline through two closure layers. The library itself allocates nothing per step. |
| 11 to 79× | `TailRec1000_Exec` in `readereither`, `ioeither`, `ioresult`, `readeroption`, `iooption`, `context/readerresult` (0 allocs) | an indirect call per step through the user's function value |
| 13 to 19× | `Pipeline_*`, `Left_Pipeline_*` in `statereaderioeither`, `readerreaderioeither` and their `context` variants (2 to 4 allocs) | class 3: Go does not inline inside closures of imported generic instantiations, so curried operands escape |
| 40× | `optics/lens` Hot_Compose_Build (3 allocs) | class 3 |
| 12× | `reader`/`lazy` Hot_Ap_Build (1 alloc) | class 3 |
| floor | every parallel `Ap` and traversal | class 4: one goroutine and one result slot, required by the documented parallel semantics |

Benchmarks that seem to allocate more than in `baseline.txt` are not regressions. They are not deterministic:

- `samples/presentation/benchmarks` `*_isPrime` draw their input from `rand.NewSource(time.Now().UnixNano())`. Two runs of the same code gave 539 and 1 028 allocs (`final.txt` versus `reference.txt`). Fixing the seed would make them usable, which is an open point for a maintainer.
- `logging` `BenchmarkLoggingCallbacks_Logging` writes into an unbounded `bytes.Buffer`, so B/op depends on `b.N` (105 to 124 B/op within one run). It is still 1 alloc.
- `iterator/iter` `ConcatAllPar*`, `ConcatBuf*`, `MergeAll*` vary by 1 to 8 B/op because of goroutine scheduling.
- `BenchmarkHeterogeneousHttpRequests` makes network calls.

`allocgate` ignores the first, second and fourth by default and gives B/op a tolerance of 5 % when a benchmark allocates at all. With these settings, the reference passes the gate against `baseline.txt` (`main`), `start.txt` and `final.txt`, and the overhaul head `pr-head.txt` fails it with 535 regressions.

# Benchmark reference for future assessments

`.bob/bench/reference.txt` is a full run of `sh .bob/bench/run.sh` of the code of `f38756bb`, with the three packages whose Tier 1 cores were restored afterwards re-run on `1002fb6a`, the end of phase E. It covers 60 packages and 1 563 benchmarks, 888 of them at 0 allocs/op and 213 of the 436 hot ones. Its environment is in `.bob/bench/README.md`. The previous reference, every operation fused, is kept as `reference-zero-alloc.txt`; the Tier 1 benchmarks allocate exactly as there.

- allocs/op and B/op do not depend on the machine. `sh .bob/bench/gate.sh new.txt` runs both gates: Tier 1 (selected by `tier1-regex.txt`) against `reference.txt`, and everything against `baseline.txt` (`main`). It exits 1 on any regression and ignores the non-deterministic benchmarks listed above.
- ns/op depends on the machine and the load. Re-run the reference commit (Tier 1) and `d38798a2` (Tier 2 ceiling) with `MODDIR` (see `.bob/bench/README.md`) and compare with `benchstat`. On a loaded host, alternate the two trees per repetition.
- The historic files stay where they are: `baseline.txt` (`main`), `pr-head.txt` (overhaul), `start.txt`, `native.txt` and `final.txt` (zero-alloc phase), `reference-zero-alloc.txt`, and the `*-vs-*.txt` comparisons.

# What every future change must keep

1. Public API identical (`apidiff`). Behaviour identical (laziness, order and phase, short-circuit, which `Left` wins, nil/empty, cancellation, resource release, parallel `Ap`).
2. Two tiers. Tier 1 (data types, `io`, `reader`, shared cores, and the core set of every package: constructors, `MonadMap`, `MonadChain`, `MonadAp`, `TailRec`, the traverse loop) is written directly; the curried form is one closure over the `Monad` form. Tier 2 (everything else) is derived through the `internal/` transformers and type-class helpers, the package's own operations, or the layer below. Do not fuse Tier 2 operations, and do not derive Tier 1 operations at run time.
3. A core primitive of a stack delegates one layer down. It is unrolled only with a measured reason in its `// fused:` comment. Every fused body is pinned in `fused_laws_test.go` or `ctor_laws_test.go`; do not "simplify" it into a derivation.
4. A closure shape that appears in two packages becomes a transformer in `internal/` with its own law tests.
5. Every 0-alloc Tier 1 hot path has an `AllocsPerRun` guard in `alloc_test.go`. Every hot benchmark family has a `Native` twin.
6. Test fixtures that record effects are race-safe, and order assertions use the sequential variants.
7. Two gates: Tier 1 allocations never exceed `reference.txt` and Tier 1 timings do not regress against a local run of the reference commit (benchstat p < 0.05); no benchmark allocates more than `baseline.txt` or runs slower than a local run of `main`.

The skills turn this into procedures: `.bob/skills/fp-go-hot-path/SKILL.md` for writing or changing library code, and `.bob/skills/fp-go-benchmark/SKILL.md` for measuring it.
