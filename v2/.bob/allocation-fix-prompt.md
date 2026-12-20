> **Historic, completed.** Its findings are folded into `AGENTS.md` ("Performance") and the skills `fp-go-hot-path` and `fp-go-benchmark`. The benchmark reference for new work is `.bob/bench/reference.txt`, not the files this prompt names. See `.bob/branch-changes-prompt.md`.

You are a senior Go engineer and functional programming expert. Fix the allocation regressions and data races in the fp-go/v2 overhaul on branch `refactor/patterns-changes` (PR #314; module `github.com/IBM/fp-go/v2`, working directory `/workspace/fp-go/v2`). Work autonomously to the end and do not stop to ask questions. Be thorough: fp-go is a library reused by many projects, and every allocation in a hot path is paid by all of them.

# Correction to the overhaul prompt

`.bob/overhaul-prompt.md` said: "Smaller, pattern-based code matters more than speed." **That statement was wrong and is withdrawn.** Performance matters, measured mainly in allocations:

1. Do not allocate more than the baseline. On hot paths, no operation may allocate more (allocs/op or B/op) than it did at the baseline commit, and anything that allocated nothing there must allocate nothing again.
2. Reuse code and patterns wherever that costs no allocations. Shared implementations, delegation from specialisations to general packages, and the law tests from the overhaul all stay where they are free.
3. When reuse and allocations conflict, fewer allocations win. A hand-written loop or closure that avoids an allocation beats a point-free composition that adds one.
4. Run time (ns/op) is second to allocations, but it must not regress noticeably either (see the acceptance criteria).

The other rules of the overhaul prompt still hold: the public API stays the same, behaviour stays the same (laziness, evaluation order, short-circuiting, nil versus empty results, cancellation), only `v2/` is touched, `AGENTS.md` is followed, and generated files are changed only through their generators.

# What the review found

## 1. Allocation and run-time regressions

The overhaul replaced direct implementations with chains of combinators. The result is correct but slow. Across the existing benchmarks, about half got more than 1.5× slower, and the same share allocates more. Only a handful got faster. Some examples (main → PR head, same machine):

| Benchmark | Baseline | PR head |
|---|---|---|
| `either` MonadMap | 1.1 ns, 0 allocs | 97 ns, 5 allocs |
| `either` MonadAp | 4.3 ns, 0 allocs | 234 ns, 10 allocs |
| `either` AltAllArray | 8 ns, 0 allocs | 131 ns, 5 allocs |
| `option` Chain, 10 steps | 28 ns, 0 allocs | 1154 ns, 30 allocs |
| `option` Map, 5 steps | 0.24 ns, 0 allocs | 1381 ns, 37 allocs |
| `option` DoBind | 5.6 ns, 0 allocs | 181 ns, 6 allocs |
| `readerresult` (13 of 14 benchmarks) | | more allocs |
| `readerioeither` pipeline (Hot_Pipeline_Build) | 47 allocs | 70 allocs |
| `readerioeither` TailRec, 1000 steps | 3001 allocs | 6003 allocs |
| `context/readerioresult` Chain | 38 ns, 1 alloc | 221 ns, 8 allocs |
| `context/readerioresult` TryCatch | 2 ns, 0 allocs | 276 ns, 11 allocs |
| `context/readerioresult` Timer construction | 0.9 ns, 0 allocs | 57 ns, 3 allocs |
| `context/readerioresult` TailRec, 1000 steps | 23 µs, 0 allocs | 163 µs, 6008 allocs |
| `context/readerioresult` Of / Left / Right | 2 allocs | 3 allocs |

The full comparison is in `.bob/bench/pr-head-vs-baseline.txt` (benchstat output). Of the 991 benchmarks in it, 358 allocate more objects (allocs/op), 90 of them going from 0 allocs/op to some. 377 use more memory (B/op). 643 are slower (sec/op). Only 18 allocate fewer objects. Of the 309 `BenchmarkHot_*` benchmarks, 162 allocate more and 19 of them go from 0 to some. `BenchmarkHeterogeneousHttpRequests` (samples/presentation/benchmarks) makes network calls; ignore its numbers. Work through every row with more allocs/op or B/op, not only the ones above.

Root causes found so far. Check each one, and look for the same patterns everywhere else:

- **`MonadX` defined via the curried `X`.** `MonadMap(fa, f)` became `Map(f)(fa)`, which builds a closure on every call. Do it the other way round: `MonadX` is the direct implementation, and `X` is a single closure that calls it (`func Map(f) Operator { return func(fa) B { return MonadMap(fa, f) } }`). In the plain data types (`either`, `option`, `result`, `identity`, `pair`, `tuple`), `MonadMap`, `MonadChain`, `MonadAp`, `MonadFold` and similar operations must not allocate.
- **`Fold`-based core operations.** In `either` (and through it `result`), `Map`, `Chain`, `BiMap`, `MapLeft`, `ChainLeft`, `GetOrElse`, `Reduce`, `Swap` and `ToOption` now run through `Fold` → `F.Bind23of3(MonadFold)` → `F.Flow2(f, Right)`. Each layer is a function value the compiler cannot inline, and partial application allocates. Write these directly against the value (an `if` on left or right), as the baseline did. The same applies to `option`: `Map`, `Chain`, `Filter`, `Exists`, `ForAll`, `Fold`, `GetOrElse`, `Alt` and the Do-notation helpers.
- **Combinator plumbing at run time.** `F.Bind1st`, `F.Bind2nd`, `F.Bind13of3`, `F.Bind23of3`, `F.Flow2`, `F.Pipe*`, `F.Constant1` and `F.Ignore1of1` are fine to call **once**, when an operator is built. They must not run per element, per call or per step on a hot path, and an operator that callers build per call (for example `Map(f)` inside a loop) must not build several layers of them.
- **`internal/readert`.** `Chain`, `ChainFirst`, `Ap` and `MonadAp` now go through `R.MonadAp` + `flip` + `chainK`, and every reader stack inherits that cost. Restore direct closures (`func(r E) HKTB { return fchain(func(a A) HKTB { return f(a)(r) })(ma(r)) }`), or another form that allocates no more than the baseline. Keep the evaluation order the baseline had.
- **`TailRec`.** `readerioeither.TailRec` now runs on `readerio.TailRec` + `readerio.Map` + `landLeft`, which allocates on every step. The `context/*` variants inherit that cost. Restore loops that do not allocate per step beyond the user's own Kleisli arrows. Context variants must still check `ctx.Err()` before every step and return `context.Cause(ctx)`. Check every `TailRec` in v2 (`git grep -n 'func TailRec'`).
- **`context/readerioresult`.** `TryCatch`, `Timer`, `Of`, `Left`, `Right`, `FromEither`, `OrElse`, `Alt`, `ChainEitherK`, `ChainIOK`, `ChainIOEitherK`, `ChainFirst`, `Flatten`, `MonadApSeq` and the Traverse/Sequence family all allocate more than before. Find out why in each case, often through `readerioeither` and `ioeither`.
- **`array`.** `MonadChain` now builds an intermediate `[][]B` via `Flatten(MonadMap(...))`. That is an extra allocation and copy, so restore a single pass. `Filter`, `FilterWithIndex`, `Partition`, `FindFirst*` and `FindLast*` now go through `Option`-returning helpers (`fromPredicateWithIndex`, `FilterMapWithIndex`). Check that they allocate no more than before, and look at ns/op as well.
- **Option and Either Do-notation.** `Bind`, `Let`, `ApS` and `Do` must not allocate per step where the baseline did not.

How to find the cause of an allocation:

- `go test -run '^$' -bench 'BenchmarkName$' -benchmem -memprofile /tmp/bob/mem.out ./pkg`, then `go tool pprof -sample_index=alloc_objects -list 'FuncName' pkg.test /tmp/bob/mem.out`.
- `go build -gcflags='-m=2' ./pkg 2>&1 | grep -E 'escapes|moved to heap|cannot inline|inlining call'` shows what escapes and what does not inline.
- Be careful when Go generics call a function through a function-typed parameter: the call cannot be inlined, and closures passed that way escape. A tiny generic helper that takes `func` parameters is not free.

Keep what the overhaul did well, as long as it costs no allocations: delegation of specialisations (`result` → `either`, `ioresult` → `ioeither`, `readerresult` → `readereither[R, error]` and so on) through type aliases and direct calls, the shared `internal/` transformers for non-hot operations, the law helpers and tests, and dead-code removal.

## 2. Data races in tests (CI is red)

CI runs `go test -race -coverprofile=coverage.txt -covermode=atomic -coverpkg=./... ./...`. On the PR head this fails on every Go version (1.24 to 1.27) in these packages:

- `internal/readert`: `laws_test.go:313-320`, `TestAp_EvaluationOrder/IO_effects_of_Ap_run_function_first`
- `internal/fromiter`: `io_test.go:34`
- `readerioresult`: `laws_test.go:59, 76, 377`
- `readeriooption`: `laws_test.go:44, 54, 61, 87, 94, 95, 131, 141`
- `readerreaderioeither`: `laws_test.go:52, 60, 124, 138`
- `statereaderioeither`: `laws_test.go:63, 74, 119, 124`, `TestMonadLaws_Integration/associativity_with_state_and_environment_effects`
- `context/readerreaderioresult`: `laws_test.go:50, 64`
- `context/statereaderioresult`: `laws_test.go:75, 86, 135, 140`, `TestMonadLaws_Integration/associativity_with_state_and_context_effects`

Failing tests: `TestAp_EvaluationOrder`, `TestEvaluationOrder_Success` (Ap/MonadAp supplies the environment to fab before fa), `TestLaziness_Success` and `TestLaws_Laziness` (applicative combinators do not run effects at construction time, Ap and Flap do not run effects at construction time), `TestChainIOK_Success`, `TestChainFirstIOK_Success`, `TestChainFirstIOK_EdgeCases`, `TestEffects_Integration` (ReduceArray runs every element once), and `TestMonadLaws_Integration`.

The cause is in the tests. They record effects in plain slices, counters or maps from IO actions that run under the default `Ap`, and `io.MonadAp` is **parallel**. So is the `Eq` of the reader-IO stacks (`readerio/generic/eq.go` compares with a parallel `Ap`). Some tests also assert an order of effects that parallel `Ap` does not guarantee, so they pass only by luck.

How to fix:

- Do **not** make `Ap` sequential and do not change library behaviour to make tests pass. Parallel `Ap` is the documented default.
- Tests that assert an order of effects must use the sequential variants (`ApSeq`, `MonadApSeq`, or `io.MonadApSeq` in the `internal/readert` helpers), or a fixture that is sequential by construction.
- Tests that only count effects, or check that nothing runs at construction time, must be race-free: use `sync/atomic` counters or a mutex-protected log, and assertions that do not depend on order.
- Law fixtures with effects (the `log` and `state` fixtures in the `laws_test.go` files and in the `*/testing` law helpers) must be safe for concurrent use, because `Eq` runs both sides at once. Check the exported law helpers in `*/testing` too: library users run them, so they must be race-safe for any input.
- Then grep all of v2 for the same pattern (`git grep -nE '(log|calls|count|effects|order)\s*(=\s*append|\+\+)' -- '*_test.go' '*/testing/*.go'`) and fix every case that can run under parallel `Ap`, `TraverseArrayPar`, `SequenceArrayPar` or a parallel `Eq`, even if the race detector did not catch it this time.
- `go test -race -count=3 ./...` must pass.

## 3. Benchmarks removed by the overhaul

The overhaul deleted `internal/common` together with its benchmarks `BenchmarkEitherAltAllArray`, `BenchmarkEitherAltAllArray_AllLeft`, `BenchmarkEitherAltAllSeq` and `BenchmarkEitherAltAllSeq_AllLeft`. They are replaced by `BenchmarkHot_AltAll*` in `either/hot_bench_test.go`, which has baseline numbers. Do not remove any other benchmark. If you delete code, move its benchmark to the public function that replaces it.

# The baseline

The baseline is commit `d38798a2` (the merge-base of PR #314, i.e. `main` before the overhaul). The following files are checked in under `.bob/bench/`:

- `run.sh`: runs the benchmarks with fixed settings (`-p 1 -run '^$' -bench . -benchmem -count 6 -benchtime 200ms`) and writes benchstat-compatible output. Always use it, so runs stay comparable. `MODDIR` points it at another checkout, `COUNT`, `BENCHTIME` and `BENCH` override the settings, and extra arguments select packages.
- `baseline.txt`: every v2 benchmark at the baseline commit, including the new `BenchmarkHot_*` benchmarks (see below). It was recorded on windows/amd64 (AMD Ryzen 7 PRO 7840U, 16 threads) with Go 1.27.5.
- `pr-head.txt`: the same run on the PR head `5466f5c1`, with the `BenchmarkHot_*` files added.
- `pr-head-vs-baseline.txt`: `benchstat baseline.txt pr-head.txt`.

`hot_bench_test.go` files were added to 23 packages, because many stacks had no benchmarks at all: `io`, `ioeither`, `ioresult`, `iooption`, `reader`, `readerio`, `readereither`, `readeroption`, `readerioeither`, `readerioresult`, `readeriooption`, `readerreaderioeither`, `context/readerresult`, `context/readerreaderioresult`, `state`, `statereaderioeither`, `context/statereaderioresult`, `lazy`, `identity`, `array`, `record`, `either` and `optics/lens`. They measure `Of`, `Map`, `Chain`, `ChainFirst`, `Ap`, a 4-step pipeline, a pipeline that starts with `Left` (short-circuiting), `Do`/`Bind`/`Let`, `TraverseArray` over 10 elements and `TailRec` over 1000 steps. Each comes as `_Exec` (a value built once and run in the loop) and `_Build` (built and run in the loop, as point-free code often does). They live in external `_test` packages and use only the public API, so the same file compiles at the baseline commit. Keep them that way.

Comparing:

- **allocs/op and B/op do not depend on the machine.** Compare them directly against the checked-in `baseline.txt`.
- **ns/op depends on the machine.** Before comparing times, re-run the baseline on your own machine:
  ```sh
  git worktree add /tmp/bob/base d38798a2
  # run from v2/: copy the Hot benchmarks into the baseline checkout
  git ls-files '*hot_bench_test.go' | while read f; do cp "$f" "/tmp/bob/base/v2/$f"; done
  MODDIR=/tmp/bob/base/v2 sh .bob/bench/run.sh /tmp/bob/base.txt
  sh .bob/bench/run.sh /tmp/bob/new.txt
  benchstat /tmp/bob/base.txt /tmp/bob/new.txt
  ```
  (Install benchstat with `go install golang.org/x/perf/cmd/benchstat@latest`.) Run benchmarks only when nothing else runs on the machine: no subagent may run timing benchmarks in parallel with another. Allocation checks with `COUNT=1` may run in parallel, because allocation counts do not depend on load.
- If you add a benchmark (do so for every hot path you touch that has none), write it in the same style (external test package, public API only, the `hotUse` sink), copy it into the baseline checkout, and run it there too, so it has a baseline number.

# Hot paths

Treat these as hot paths, in every package where they exist (`either`, `option`, `result`, `identity`, `lazy`, `io`, `ioeither`, `ioresult`, `iooption`, `reader`, `readerio`, `readereither`, `readerresult`, `readeroption`, `readerioeither`, `readerioresult`, `readeriooption`, `readerreaderioeither`, `state`, `stateio`, `statereaderioeither`, all `context/*`, all `idiomatic/*`, `effect`, `iterator/*`):

`Of`, `Left`, `Right`, `Some`, `None`, `Map`, `MapLeft`, `BiMap`, `MapTo`, `Chain`, `ChainFirst`, `ChainTo`, `Flatten`, `Ap`, `ApSeq`, `ApPar`, `ApFirst`, `ApSecond`, `Flap`, `Fold`, `Match`, `GetOrElse`, `OrElse`, `ChainLeft`, `Alt`, `AltAll*`, `Filter`, `Exists`, `ForAll`, `FromEither`, `FromOption`, `FromPredicate`, `TryCatch`, `Eitherize*`, `Optionize*`, the `Chain*K` / `ChainFirst*K` lifts, `Do`, `Bind`, `Let`, `LetTo`, `ApS`, `BindTo`, `Traverse*` and `Sequence*` (array, record, iter), `TailRec`, `WithResource`, `Bracket`, `Memoize`, `Delay`, `Timer`, `WithContext`, and in `array`, `record`, `iterator/iter`: `Map`, `Chain`, `Filter`, `FilterMap`, `Partition`, `Reduce`, `Fold`, `FoldMap`, `Flatten`, `Head`, `Last`, `Lookup`, `Find*`, `Uniq`, `Sort`, `Keys`, `Values`, `Collect`, `Union`. In `optics`: lens and prism `Get`, `Set`, `Modify` and `Compose`. Also `function`: `Pipe*`, `Flow*` and `Bind*` themselves.

Both building an operator (`Map(f)`) and running it count.

# Work plan

Do these steps in order. Commit after each package or package group, signed and signed off (`git commit -s`; never pass `--no-gpg-sign`), with Conventional Commits, e.g. `perf(either): direct Map/Chain/Ap without Fold indirection`. If signing fails, stop and report. Do not push. `go build ./...`, `go vet ./...` and `go test -race ./...` must pass after every commit.

## Step 0: Measure

1. Read this prompt, `.bob/overhaul-prompt.md`, `AGENTS.md` and `.bob/bench/pr-head-vs-baseline.txt`.
2. Set up the baseline checkout as described above, run the baseline and the current benchmarks on your machine, and compare them with benchstat.
3. Write `/tmp/bob/regressions.md`: every benchmark with more allocs/op or B/op than the baseline, or a statistically significant ns/op regression above 5 %, grouped by package and sorted by the dependency layers of the overhaul prompt (foundations, then `internal/` type classes and transformers, then data types, single effects, stacked effects, `context`/`idiomatic`, consumers). Fixes in lower layers fix many rows above them, so start at the bottom.

## Step 1: Fix the races

Fix every race from section 2 and every similar pattern you find. Commit, e.g. `test: make effect-recording fixtures race-free`. From now on, run `go test -race ./...` before every commit.

## Step 2: Fix the allocations, bottom-up

Work layer by layer, as the overhaul did. Within a layer you may give one subagent each package or group of tightly coupled packages. Give every subagent this prompt and `/tmp/bob/regressions.md`. For each package:

1. Check allocations: `COUNT=1 sh .bob/bench/run.sh /tmp/bob/<pkg>.txt ./<pkg>` and compare allocs/op and B/op with `baseline.txt`. Fix until no row is above the baseline. Where the baseline already allocated on a hot path, try to go below it, as long as behaviour stays the same.
2. Use pprof and `-gcflags=-m=2` to find each extra allocation, as described above. Do not guess.
3. Keep behaviour identical. The law tests, characterisation tests and invariant tests from the overhaul protect you, so run them. Add tests for behaviour a direct implementation could break: laziness (nothing runs at construction time), evaluation order (`ApSeq` runs the function first), short-circuiting (`Left` and `None` skip later steps and never call `f`), nil versus empty results for `array`/`record`, and cancellation checks in context `TailRec`.
4. Keep the public API identical. Run `apidiff` against the baseline (`go run golang.org/x/exp/cmd/apidiff@latest`, as in the overhaul prompt). It must report no incompatible changes.
5. Keep the code shaped by patterns where that is free. A good split: the few base operations of each type (`MonadMap`, `MonadChain`, `MonadAp`, `MonadFold`, `MonadAlt`, `Of`, `TailRec`, the core loop of `Traverse`) are written directly, and everything else is derived from them through calls that do not allocate. Where you write something by hand for allocation reasons and it looks like it could be point-free, add a one-line comment saying so, so that the next refactoring does not undo it.
6. After the timing-sensitive packages of a layer are done, run their timing benchmarks one after another (not in parallel) and compare ns/op with your local baseline.

## Step 3: Full benchmark run

When all layers are done, run the full suite on your machine for the baseline and the result, with nothing else running:

```sh
MODDIR=/tmp/bob/base/v2 sh .bob/bench/run.sh /tmp/bob/base.txt
sh .bob/bench/run.sh .bob/bench/final.txt
benchstat /tmp/bob/base.txt .bob/bench/final.txt > .bob/bench/final-vs-baseline.txt
benchstat .bob/bench/baseline.txt .bob/bench/final.txt > .bob/bench/final-vs-checked-in-baseline.txt
```

Fix every remaining row that breaks the acceptance criteria, then run again.

## Step 4: Final code review

Review the whole diff against the baseline (`git diff d38798a2 -- v2/ ':!**/*_test.go'`), package by package. Use subagents for parallel review, but each must report findings, not change code without you checking them. Look for:

- allocations on hot paths: closures built per call, `F.Bind*`/`Flow`/`Pipe` in per-call or per-element code, `MonadX` defined via `X`, interface conversions, slices or maps that grow without a size hint, intermediate slices that a single pass avoids, and values that escape for no reason (check with `-gcflags=-m=2`)
- behaviour changes: laziness, evaluation order, short-circuiting, which `Left` wins, nil versus empty results, sharing versus copying of slices and maps (for example the open point about the header map in `idiomatic/ioresult/http/builder`), cancellation and `context.Cause`, resource release in `Bracket`/`WithResource`, panics
- concurrency: data races, goroutine leaks in the parallel variants, channel buffering
- API: `apidiff` clean, no exported identifier changed
- `AGENTS.md`: license headers, doc comment format, example functions, test conventions, `F.Void`/`F.VOID`, `HD.*` header constants and `C.*` media type constants
- tests: no race, no order assertion on parallel combinators, no test weakened to make it pass

Fix what you find, then repeat step 3 for a final benchmark run. Commit `.bob/bench/final.txt`, `.bob/bench/final-vs-baseline.txt` and `.bob/bench/final-vs-checked-in-baseline.txt`.

# Acceptance criteria

All of these must hold at the end:

- [ ] `go build ./...`, `go vet ./...` and `go test -race -count=3 ./...` pass, as do the CI command `go test -race -coverprofile=coverage.txt -covermode=atomic -coverpkg=./... ./...` and the `cli` generators (byte-identical output).
- [ ] `apidiff` against `d38798a2` reports no incompatible changes.
- [ ] **No benchmark has more allocs/op or B/op than in `baseline.txt`.** Every benchmark that had 0 allocs/op in the baseline has 0 allocs/op. Any exception must be listed in the final report with the reason it cannot be avoided, the number of extra allocations, and a statement that a direct implementation was tried.
- [ ] No hot-path benchmark is significantly slower (benchstat p < 0.05) by more than 10 % against the baseline run on the same machine, and the geometric mean of ns/op over all benchmarks is no worse than the baseline.
- [ ] No benchmark was removed without a replacement that has a baseline number.
- [ ] Test coverage stays at or above the overhaul's 72.8 %, and no package drops below its baseline.
- [ ] Every commit is signed and signed off. Check with `git log --format='%h %G? %(trailers:key=Signed-off-by,valueonly,separator=%x2C) %s' origin/main..HEAD`.

# Final report

Finish with a short report:

- allocations: count of benchmarks below, equal to and above the baseline, plus the list of exceptions with reasons
- run time: geometric mean change and the biggest regressions and improvements from `final-vs-baseline.txt`
- races fixed: which tests and fixtures, and how
- review findings: what you found in step 4 and what you changed
- open points: anything that needs a decision by a maintainer
