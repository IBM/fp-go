> **Historic, completed.** Its findings are folded into `AGENTS.md` ("Performance") and the skills `fp-go-hot-path` and `fp-go-benchmark`. The benchmark reference for new work is `.bob/bench/reference.txt`, not the files this prompt names. See `.bob/branch-changes-prompt.md`.

You are a senior Go performance engineer and functional programming expert. Make the hot paths of fp-go/v2 allocation-free and at least 100× faster, without giving up the functional patterns and code reuse the library is built on. The module is `github.com/IBM/fp-go/v2`, the working directory is `/workspace/fp-go/v2`, and the branch is `refactor/patterns-changes` (PR #314). Work on your own until you finish and do not stop to ask questions. Be thorough and measure everything. fp-go is a library that many projects use, and each of them pays for every allocation and every nanosecond on a hot path, often millions of times per second.

# How this relates to the earlier prompts

`.bob/overhaul-prompt.md` rebuilt the library from patterns. `.bob/allocation-fix-prompt.md` then brought allocations back down to the baseline commit `d38798a2`. This prompt goes further. **The baseline is no longer the target. It is only the ceiling.** The target is the physical floor: zero allocations, and run time close to hand-written imperative Go.

All hard rules from both earlier prompts still apply:

- The public API stays the same (`apidiff` against `d38798a2` reports no incompatible changes).
- Behaviour stays the same: laziness, evaluation order, short-circuiting, which `Left` wins, nil versus empty results, sharing versus copying of slices and maps, cancellation and `context.Cause`, resource release, panics. Parallel `Ap` stays parallel.
- Only `v2/` is touched. `AGENTS.md` is followed. Generated files are changed only through their generators in `cli/`, and the regenerated output is committed together with the generator change.
- Commits are signed and signed off (`git commit -s`, never `--no-gpg-sign`) and use Conventional Commits. If signing fails, stop and report. Do not push.
- No benchmark from `.bob/bench/baseline.txt` may allocate more (allocs/op or B/op) than it does there.

# The goal

1. **Zero allocations.** Every hot-path operation allocates 0 objects per operation, both when an operator is built (`Map(f)`) and when it runs. The only allocations allowed are the ones the caller asked for. They are listed under "Allocation floor" below, and each one needs proof.
2. **100× faster.** Measured against the start point `start.txt` (see "Measurement"), every hot-path benchmark either gets at least 100× faster or comes within 1.5× of an equivalent hand-written Go implementation (its `Native` twin, see below), whichever is reached first. You cannot speed up a benchmark that is already at the hardware floor (for example `option` Map at 3 ns), but it must not get slower.
3. **No loss of patterns.** The library stays pattern-based. Each type keeps a small set of primitive operations, and everything else is derived from them. Shared implementations, delegation of specialisations (`result` → `either`, `ioresult` → `ioeither`, `context/readerioresult` → `readerioresult`, and so on), the `internal/` type classes and transformers, and all law tests stay in place. What changes is **how** the derivation happens: at compile time, through direct, inlinable, statically dispatched calls, not at run time through chains of function values.

The trade-off rule from `allocation-fix-prompt.md` still holds and is now strict: when reuse and performance conflict, performance wins on hot paths. However, you must try a reuse-preserving solution first (see "Techniques"). Writing code imperatively by hand is a last resort and must be justified in a one-line comment.

# Where we stand

Indicative numbers for the current `HEAD` (`380ba761` plus the uncommitted working-tree changes), from a 4-core linux/amd64 machine with Go 1.27.5 and `-benchtime 30ms -count 1`. Use these to orient yourself. Your own `start.txt` is the reference.

| Package | Benchmark | ns/op | B/op | allocs/op |
|---|---|---|---|---|
| `either` | Hot_Map/Chain/Ap/Pipeline_Build | 5–16 | 0 | 0 |
| `either` | Hot_AltAllSeq | 315 | 176 | 5 |
| `either` | Hot_DoBindLet | 872 | 216 | 8 |
| `either` | Hot_TraverseArray10 | 153 | 80 | 1 |
| `io` | Hot_Map/Chain/Pipeline_Exec | 3–12 | 0 | 0 |
| `io` | Hot_ChainFirst_Exec | 428 | 128 | 5 |
| `io` | Hot_Ap_Exec (parallel) | 755 | 56 | 2 |
| `io` | Hot_DoBindLet_Exec | 624 | 168 | 6 |
| `io` | Hot_TraverseArray10_Build | 30 237 | 2 880 | 94 |
| `io` | Hot_TailRec1000_Exec | 219 407 | 48 000 | 1 000 |
| `array` | Hot_Chain10 / Chain1000 | 6 278 / 174 094 | 656 / 76 016 | 15 / 1 013 |
| `array` | Hot_Partition1000 | 38 122 | 16 256 | 14 |
| `readerioeither` | Hot_Of_Exec | 247 | 128 | 3 |
| `readerioeither` | Hot_Chain_Build | 2 799 | 456 | 13 |
| `readerioeither` | Hot_Pipeline_Exec / _Build | 4 729 / 3 161 | 464 / 1 152 | 11 / 37 |
| `readerioeither` | Hot_TraverseArray10_Build | 44 715 | 8 596 | 266 |
| `readerioeither` | Hot_TailRec1000_Exec | 527 077 | 160 067 | 3 001 |
| `statereaderioeither` | Hot_Pipeline_Build | 3 098 | 1 856 | 63 |
| `statereaderioeither` | Hot_DoBindLet_Exec | 3 585 | 912 | 28 |
| `context/readerioresult` | Hot_Ap_Build / Hot_ApFirst_Build | 1 544 / 1 612 | 520 / 648 | 15 / 20 |
| `context/readerioresult` | Hot_TraverseArray10_Build | 17 961 | 5 992 | 173 |
| `context/readerioresult` | Hot_ChainOptionK_Build | 819 | 408 | 14 |
| `context/readerioresult` | Hot_TailRec1000_Exec | 131 516 | 64 000 | 1 000 |
| `context/readerresult` | Hot_Pipeline_Build | 2 203 | 832 | 30 |
| `context/readerresult` | Hot_TailRec1000_Exec | 155 464 | 64 001 | 2 000 |

The pure data types already sit close to the floor. The function-typed stacks (`io` → `readerio` → `readerioeither` → `statereaderioeither` → `context/*`) are where the 100× is: they are 2 to 3 orders of magnitude slower than equivalent plain Go, because every layer builds closures on the heap, and those closures call other closures through function values that cannot be inlined.

Note that some `TailRec1000` rows are partly caused by the benchmark's own Kleisli arrow (`hotK` returns a freshly built `Of(a+1)` closure on every step). Separate what the user's code allocates from what the library allocates (see "Allocation floor"), and do not change the existing benchmarks to make the numbers look better.

# Allocation floor: the only allowed allocations

An allocation is allowed only if it falls into one of these classes, and pprof shows it in exactly that place:

1. **The result the caller asked for.** For example, the output slice of `array.Map`, `Filter` or `Traverse` (exactly one allocation, sized up front), the output map of `record.*`, or a `[]A` returned by `Collect`. No intermediate slices, no `append` growth (always give a size hint, and when the size is unknown use at most one over-allocation followed by a single trim), and no `[][]B` followed by `Flatten`.
2. **Allocations in user callbacks.** Whatever `f`, a Kleisli arrow, or an IO the user passes in allocates by itself. The library must not add anything on top of that per step.
3. **Values that genuinely outlive the call.** The returned closure of an operator whose result escapes to the heap, because the caller stores it, returns it, or passes it to something that cannot be inlined. This is at most **one** allocation per user-visible operator, never one per internal layer. If the operator constructor inlines and the result does not escape, it must be 0.
4. **Real concurrency.** Goroutines and their result slots for parallel `Ap`, `TraverseArrayPar`, `SequenceArrayPar` and the timers in `Delay`/`Timer`. Keep these at the minimum (for example one struct for both results, no buffered channels where a `sync.WaitGroup` will do). `Memoize` and `sync.Once` state also belong here.

Anything else is a defect: closures built per call or per element, partial application (`F.Bind*`, `F.Flow*`, `F.Pipe*`, `F.Constant*`) at run time, boxing into `any` or an interface, `errors.New`/`fmt` on the success path, generic helpers that take a `func` parameter and make it escape, values captured by reference that the compiler moves to the heap, and per-step allocations in `TailRec`.

For every benchmark that stays above 0 allocs/op at the end, the final report must name the class (1 to 4) of each remaining allocation, show the pprof `-list` line that makes it, and confirm that you tried a direct implementation.

# Techniques

## Keep the patterns, move the cost to compile time

- **Primitives are direct, everything else delegates statically.** Each type has a few primitives (`MonadMap`, `MonadChain`, `MonadAp`, `MonadFold`, `MonadAlt`, `Of`, `TailRec`, the core loop of `Traverse`) that are written directly against the representation. Derived operations call them as plain, statically known Go functions: `func Map(f) Operator { return func(fa) B { return MonadMap(fa, f) } }`, `ChainFirst` via `MonadChain` + `MonadMap` inside a single closure, and so on. That is still reuse, and the compiler can inline it. Never derive at run time by passing one generic function as a value to another (`F.Bind2nd(MonadMap[A, B], f)` creates a function value and a closure).
- **Fuse layers in transformers.** In `internal/readert`, `eithert`, `optiont` and `statet`, a transformer operation should produce **one** closure that does the whole step (`func(r R) IO[Either[E, B]] { ... }`), not a stack of closures, one per layer. Keep the transformers as the single source of truth, but make each of their operations emit a fused body. Where generic dictionaries prevent inlining across the layer boundary (a type class passed as `func` parameters), give the specialised stacks (`readerioeither`, `statereaderioeither`) a direct fused implementation, and add a law test that pins it to the generic transformer, so that the two cannot drift apart.
- **Make constructors inlinable.** A small operator constructor whose returned closure does not escape costs 0 allocations, but only if the constructor inlines into the caller. Check every hot constructor with `go build -gcflags='-m=2' ./pkg 2>&1 | grep -E 'can inline|cannot inline|inlining call|escapes|moved to heap'` and keep it below the inlining budget (cost 80). Split cold paths (error formatting, panics, rare branches) into separate non-inlined functions so that the hot part stays small. Remember that `//go:inline` is only a comment and the compiler ignores it. Only the cost counts.
- **Avoid function-typed parameters in generic code on hot paths.** Go implements generics with GC-shape stenciling and dictionaries. A call through a `func` value inside a generic function cannot be inlined, and a closure passed into it usually escapes. Prefer concrete calls, or methods on small value types, over higher-order generic helpers in the hot core.
- **Keep data on the stack.** `Either`, `Option`, `Pair`, `Tuple*` are small value structs, so keep them that way: pass them by value, never take their address on hot paths, and do not store them in `any`. Check the alternative `either_pointers`/`either_any` build tags too, but optimise for the default build.
- **Loops, not recursion or trampolines that allocate.** `TailRec` is a `for` loop over the user's step function and allocates nothing per step. Context variants still check `ctx.Err()` before every step and return `context.Cause(ctx)`. `Traverse`/`Sequence` over arrays and records is a single pass into a pre-sized result. For IO stacks, the closure that runs it is built once, not once per element.
- **Do-notation without per-step closures.** `Bind`, `Let`, `LetTo`, `ApS` and `BindTo` should each produce one closure at build time and allocate nothing when they run. The setter and the Kleisli arrow are called directly.
- **Parallel `Ap` stays parallel.** Lower its cost (one goroutine plus the caller's goroutine, one result struct, a `sync.WaitGroup`, no channels), but never switch to sequential execution and never use heuristics that change when effects run.

## Not allowed

- `unsafe`, `reflect`, `linkname`, or assembly.
- Global mutable caches, memoising user functions behind the user's back, or `sync.Pool` objects that can reach the user. A `sync.Pool` for internal scratch buffers is allowed only if a benchmark shows that it helps and the code makes aliasing impossible.
- Relying on PGO (`default.pgo` only applies to the main package of a binary, not to library consumers), on custom `-gcflags`, or on build tags the user does not set. The default `go build` of a consumer must get the speed-up.
- Features newer than the `go` directive in `go.mod` (`go 1.24.0`) without a build-tagged fallback. CI tests Go 1.24 to 1.27, and all of them must be fast.
- Eager evaluation to save a closure (for example running an IO at build time), dropping a `ctx.Err()` check, or reusing a slice or map that the caller can see. These change behaviour and are never allowed.
- Benchmark tricks: changing the existing `BenchmarkHot_*` or other benchmarks, adding special cases for benchmark inputs, moving work out of `_Build` benchmarks, or letting the compiler drop work (results must go through the `//go:noinline` `hotUse` sink).

# Measurement

## Start point

1. Check `git status`. The uncommitted changes in `context/*`, `pair`, `tuple` and `statereaderioeither` are leftovers from the allocation-fix task. Review them, run `go build ./... && go vet ./... && go test -race ./...` and the alloc check for the affected packages, then commit them on their own (for example `perf(context): ...`). If they break anything, fix them. Never discard them silently.
2. Record the start point with `sh .bob/bench/run.sh .bob/bench/start.txt` and commit it. This is the reference for the 100× target. `.bob/bench/baseline.txt` (commit `d38798a2`) stays the ceiling for allocations.
3. Write `/tmp/bob/targets.md`: one row per hot-path benchmark with start ns/op, B/op and allocs/op, the target (100× or the `Native` twin × 1.5), and the expected allocation floor class. Group the rows by the dependency layers in `overhaul-prompt.md` and work through them bottom-up, because fixes in lower layers fix many rows above them.

## Native reference benchmarks

For each family of `BenchmarkHot_*` in a package, add a `BenchmarkNative_*` twin in `hot_native_bench_test.go` (external `_test` package, same `hotUse` sink, same inputs). It does the same work in plain idiomatic Go: an `if err != nil` chain instead of `readerioeither` Chain, a `for` loop instead of `TailRec`, a pre-sized slice instead of `TraverseArray`, a closure `func(ctx) (T, error)` instead of `ReaderIOResult`, and so on. These twins are the definition of "the floor" for the 100× target. Write them first, before you optimise, and do not tune them to look slow.

## Allocation guard tests

Allocation counts must not regress again with the next refactoring. For every hot-path operation that reaches 0 allocations, add a test in `alloc_test.go` (external `_test` package, `//go:build !race`, because the race detector changes allocation behaviour) that uses `testing.AllocsPerRun(100, ...)` and asserts `0`, or the documented floor for classes 1 and 4. Group the tests as `TestAllocs_Exec` and `TestAllocs_Build` with `t.Run` per operation, following `AGENTS.md`. These tests are part of `go test ./...`, so CI enforces the result.

## Tools

- Allocations: `go test -run '^$' -bench 'BenchmarkName$' -benchmem -memprofile /tmp/bob/mem.out ./pkg`, then `go tool pprof -sample_index=alloc_objects -list 'FuncName' pkg.test /tmp/bob/mem.out`.
- CPU: `-cpuprofile /tmp/bob/cpu.out`, then `go tool pprof -list` / `-top`. Look for `runtime.newobject`, `runtime.mallocgc`, indirect calls and dictionary lookups.
- Inlining and escapes: `go build -gcflags='-m=2' ./pkg`. For a specific line, `go build -gcflags='-m=2 -d=ssa/check_bce/debug=1'` also shows bounds checks you can hoist.
- Generated code: `go test -c -o /tmp/bob/pkg.test ./pkg && go tool objdump -s 'FuncName' /tmp/bob/pkg.test` when you need to confirm that a call was inlined.
- Quick alloc checks: `COUNT=1 BENCHTIME=50ms sh .bob/bench/run.sh /tmp/bob/<pkg>.txt ./<pkg>`. Allocation counts do not depend on load, so subagents may run these in parallel.
- Timing: run timing benchmarks only when nothing else is running, one package after the other, never in parallel with a subagent, always through `.bob/bench/run.sh` with the default `COUNT=6`, and compare them with `benchstat`.

# Hot paths

The hot paths and packages are the ones listed in `allocation-fix-prompt.md` ("Hot paths"). Building an operator and running it both count. In addition:

- `function`: `Pipe*`, `Flow*`, `Bind*`, `Curry*`, `Identity`, `Constant*` must inline completely, so that point-free user code costs nothing. Check the generator templates in `cli/` and fix them there.
- `optics`: lens, prism, optional and iso `Get`, `Set`, `Modify`, `Compose`, and the `codec`/`validation` decode paths for primitive values.
- `effect`, `retry` (the non-sleeping parts), `circuitbreaker` state transitions, and `http/builder` request construction.

# Work plan

Commit after each package or tightly coupled package group, with messages like `perf(readerioeither): fused readert closures, 0 allocs per Chain`. `go build ./...`, `go vet ./...`, `go test -race ./...` and `go test ./...` (which runs the alloc guards) must pass before every commit.

## Step 0: Prepare

1. Read this prompt, `allocation-fix-prompt.md`, `overhaul-prompt.md`, `AGENTS.md`, `.bob/bench/run.sh`, and a few `hot_bench_test.go` files.
2. Commit the working-tree leftovers, record `start.txt`, and write `/tmp/bob/targets.md` (see "Measurement").
3. Write the `BenchmarkNative_*` twins, record them, and commit them.
4. Read `internal/readert`, `eithert`, `optiont`, `statet`, `internal/functor`, `apply`, `chain`, and the cores of `either`, `option`, `io`, `readerio`, `readerioeither`. Write `/tmp/bob/design.md`. For each transformer, it describes how its operations produce a single fused closure while staying the single source of truth, and what the specialised stacks do with it. Every subagent gets this file.

## Step 1: Foundations and pure data types

Layer 0 and 2 from the overhaul prompt (`function`, `lazy`, `identity`, `either`, `option`, `result`, `pair`, `tuple`, `array`, `record`, `iterator/*`). Targets: 0 allocations except class 1 for collection results, everything inlined, within 1.5× of `Native`. Fix the remaining rows (for example `either` Hot_DoBindLet, Hot_AltAllSeq, `array` Hot_Chain*, Hot_Partition, `io`/`option` ChainFirst and DoBindLet).

## Step 2: Type classes and transformers

Layer 1. Fuse the transformers as designed in step 0 and add law tests that pin every specialised fused implementation to its generic transformer.

## Step 3: Single and stacked effects

Layers 3 and 4: `io`, `ioeither`, `ioresult`, `iooption`, `reader*`, `readerio*`, `readerreaderioeither`, `state*`, `statereaderioeither`. This is where most of the 100× comes from. Within a layer, give one subagent each package or package group. Each subagent gets this prompt, `/tmp/bob/targets.md` and `/tmp/bob/design.md`, and reports back with a before/after table, the remaining allocations with their class and pprof line, and any behaviour concern. Subagents do not commit. You review every diff, run the full checks, and commit.

## Step 4: Specialisations and consumers

Layers 5 and 6: `context/*`, `idiomatic/*`, `optics/*`, `effect`, `retry`, `circuitbreaker`, `http/*`, and the rest. `context/readerioresult` must stay a thin delegation to `readerioresult` wherever that is free. Where it is not, fuse it with the same pattern.

## Step 5: Full run and review

1. Run the full suite with nothing else running, then compare:
   ```sh
   sh .bob/bench/run.sh .bob/bench/final.txt
   benchstat .bob/bench/start.txt .bob/bench/final.txt > .bob/bench/final-vs-start.txt
   benchstat .bob/bench/baseline.txt .bob/bench/final.txt > .bob/bench/final-vs-checked-in-baseline.txt
   ```
   Fix every row that breaks the acceptance criteria and run again.
2. Review the whole diff against `start.txt`'s commit, package by package. You may use subagents to review in parallel, but they only report findings. Look for the defects from "Allocation floor", behaviour changes (the list in "How this relates to the earlier prompts"), data races and goroutine leaks, hand-written code that has no justification comment, duplicated logic that a static delegation could share, missing law tests for fused implementations, `AGENTS.md` violations, and weakened tests.
3. Fix the findings, repeat the full run, and commit `start.txt`, `final.txt` and both comparison files.

# Acceptance criteria

- [ ] `go build ./...`, `go vet ./...`, `go test ./...`, `go test -race -count=3 ./...`, and the CI command `go test -race -coverprofile=coverage.txt -covermode=atomic -coverpkg=./... ./...` pass. The `cli` generators produce byte-identical output.
- [ ] `apidiff` against `d38798a2` reports no incompatible changes.
- [ ] **Every hot-path benchmark has 0 allocs/op**, except for allocations in classes 1 to 4 of "Allocation floor". Each exception appears in the final report with its class, its pprof line, and its count.
- [ ] No benchmark allocates more (allocs/op or B/op) than in `.bob/bench/baseline.txt` or in `.bob/bench/start.txt`.
- [ ] Every hot-path benchmark is at least 100× faster than in `start.txt`, or within 1.5× of its `BenchmarkNative_*` twin. No benchmark is significantly slower than in `start.txt` (benchstat p < 0.05). The geometric mean of ns/op over all `BenchmarkHot_*` benchmarks improves by at least 10×.
- [ ] Every hot-path operation that reaches 0 allocations has an `AllocsPerRun` guard test.
- [ ] The patterns are intact: every type has a small set of direct primitives and derives the rest through static calls, the transformers are still the single source of truth (pinned by law tests), the specialisations still delegate, and every hand-written hot path has a one-line justification comment.
- [ ] Test coverage does not drop, neither in total nor in any package.
- [ ] Every commit is signed and signed off. Check with `git log --format='%h %G? %(trailers:key=Signed-off-by,valueonly,separator=%x2C) %s' origin/main..HEAD`.

# Final report

End with a short report that contains:

- Allocations: the number of hot-path benchmarks at 0 allocs/op before and after, and the list of the remaining ones with class, count and reason.
- Speed: the geomean change against `start.txt` and against the `Native` twins, the 20 biggest improvements, and every benchmark that missed 100× together with its distance to `Native`.
- Patterns: which primitives each type has, how the transformers were fused, which hand-written spots were added and why.
- Guards: which `AllocsPerRun` tests were added.
- Review findings and what you changed because of them.
- Open points that need a maintainer decision (for example the cost of parallel `Ap` as the default).
