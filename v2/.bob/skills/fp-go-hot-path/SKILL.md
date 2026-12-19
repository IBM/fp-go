---
name: fp-go-hot-path
description: Use when writing, refactoring, or reviewing fp-go/v2 library code (Map, Chain, Ap, Of, Bind, Traverse, TailRec, transformers, any monad or reader/IO stack), or when asked to make it more point-free, reuse patterns, reduce code, or make it faster or allocation-free. Covers how to keep patterns without paying for them at run time.
---

# fp-go hot-path implementation

fp-go is a library on the hot path of many projects. An allocation or an indirect call in `Map` is paid millions of times per second. But every hand-written copy of a derived operation is also a place where a fix has to be repeated. The branch `refactor/patterns-changes` learned both lessons: a point-free overhaul made the library 2.4× slower (phase B), and fusing every operation made it fast but copied the same logic into 40 packages (phase D). Phase E settled on two tiers: maximum speed in Tier 1, maximum reuse in Tier 2. The full history is in `.bob/branch-changes-prompt.md`. Follow these rules the first time.

## 1. The two tiers

**Tier 1, performance wins.** The data types (`either`, `option`, `result`, `pair`, `tuple`, `identity`, `lazy`, `idiomatic/option`, `idiomatic/result`), the base effects `io` and `reader`, the shared cores (`internal/common`, `internal/parallel`, `tailrec`, `number`, the core loops of `array`, `record`, `iterator/iter`), and the **core set** of every other package: `Of`/`Left`/`Right`/`Some`/`None`, `MonadMap`, `MonadChain`, `MonadAp` (parallel where documented), `TailRec`, the core traverse loop, and their curried forms.

1. **Primitives are direct.** In the Tier 1 packages, the core set is written against the representation: an `if` on the Either fields, a closure `func() B { return f(fa()) }`, or a `for` loop.
2. **In a stack, delegate one layer down.** The core primitive of a stack calls the core primitive of the layer directly beneath it statically, for example `func(r R) IOEither[E, B] { return IOE.MonadMap(fa(r), f) }`. Never reach through two or three layers to the Either fields. Keep an unrolled body only when delegation costs a measured allocation or a benchstat-significant slowdown on a `BenchmarkHot_*` of that primitive, and write the measurement into the comment, for example `// fused: delegating to readerioeither.MonadChain costs 1 alloc per build (BenchmarkHot_Chain_Build)`. Where you unroll, prefer `either.MonadChain`/`either.MonadMap` over field-level `either.Unwrap` + `either.IsLeft`, unless that is measurably slower too.
3. **The curried form is one closure over the Monad form:**
   ```go
   func Map[A, B any](f func(A) B) Operator[A, B] {
       return func(fa IO[A]) IO[B] { return MonadMap(fa, f) }
   }
   ```
   Never do it the other way round. `MonadMap(fa, f) = Map(f)(fa)` builds a closure on every call.
4. **Constructors are one literal closure** (inline budget 80, every delegation hop costs about 8). `Of` is `return func(r R) IOEither[E, A] { return func() Either[E, A] { return either.Right[E](a) } }`. Otherwise a user Kleisli arrow that returns `Of` stops inlining and every `TailRec` step allocates. Capture the value, not a precomputed `Either`.
5. **Pin every fused body** to the generic derivation it replaces in `<pkg>/fused_laws_test.go` (constructors in `ctor_laws_test.go`): results and the order of effects for success and failure inputs, and for reader stacks also the phase (build, environment, run).

**Tier 2, reuse wins.** Everything else: `ChainFirst`/`Tap*`, `ApFirst`/`ApSecond`, `Flap`, `MapTo`/`ChainTo`, `Bind`/`Let`/`LetTo`/`BindTo`/`ApS` and their lens variants, `Fold`/`Match*`, `GetOrElse`, `Alt`/`OrElse`/`ChainLeft`/`MapLeft`/`BiMap`, every `Chain*K`/`ChainFirst*K`/`From*K`/`From*`, `Local`/`Asks`/`Promap`, `Bracket`/`WithResource`, traverse wrappers beyond the core loop, `Memoize`, `Retry`, `Eq`, `Monoid`, and the packages `ioref`, `optics/*`, `circuitbreaker`, `retry`, `logging`.

1. **Derive, do not copy.** In this order of preference: a generic transformer or type-class helper in `internal/` (`readert`, `eithert`, `optiont`, `statet`, `chain`, `functor`, `apply`, `fromeither`, `fromio`, `fromioeither`, `fromreader`, `bracket`, ...); the operations of the same package (`ChainIOK(f) = Chain(FromIOK(f))`); the same operation of the layer below, lifted once (`readert.Lift1`, `MonadLift2`, `Lift2`). Write a new closure tree only when none of these exist.
2. **A pattern in two packages becomes a transformer** in `internal/`, with its own law tests. It is not copied a third time.
3. **Allocations are acceptable** up to the ceiling of `main`: no Tier 2 benchmark may allocate more than `.bob/bench/baseline.txt` or run slower than a local run of `d38798a2`. Inside that ceiling, prefer the shorter, reusing version.
4. **Pay at build time, not per run.** A transformer precomputes what does not depend on the run (`statet.Map` builds `fmap(pair.Map(f))` once, outside the returned closure). Avoid `F.Flow*`/`F.Bind*` inside a returned closure where a direct call to a function parameter does the same job; in the build phase they are fine.
5. **No `// fused:` in Tier 2.** A fused body that has to stay because its derivation breaks the `main` ceiling is marked `// fused (tier 2 exception): <measured cost>` and listed in the phase report.
6. **Specialisations delegate**: `result` to `either`, `ioresult` to `ioeither`, `readerresult` to `readereither[R, error]`, and `context/*` to the plain stack. The `ctx.Err()` checks of `context/*` are the only reason for a context package to differ from its plain stack.

## 2. Never in Tier 1

- Run-time derivation through function values: `F.Bind1st`/`Bind2nd`/`Bind*of*`, `F.Flow*`, `F.Pipe*`, `F.Constant*`, `F.Ignore*`, `F.Flip`, or passing `MonadMap[A, B]` as a value. Each one builds a closure and blocks inlining. They are fine in Tier 2, user code, examples, tests and cold paths.
- Generic type-class helpers that take `func` parameters (`functor.Map(fmap, ...)`, `chain.ChainFirst(...)`, `readert.*`, `eithert.*`) in the core set. In GC-shape stenciled generics, a call through a `func` parameter does not inline, and closures passed to it escape. In Tier 2 they are the preferred implementation.
- A Tier 1 primitive that calls a Tier 2 operation. Tier 2 operations allocate; when the parallel `Ap` of `context/readerioresult` went through `ioeither.ChainFirstIOK`, `Hot_Ap_Exec` went from 23 to 49 allocs.
- `X` defined as `Fold(...)`, for example `Map` through `Fold` through `F.Bind23of3(MonadFold)`.
- Recursion or trampolines that allocate per step. `TailRec` is a `for` loop, and context variants check `ctx.Err()` before every step and return `context.Cause(ctx)`.
- Collections: `append` without a size hint, intermediate `[][]B` plus `Flatten`, Option-returning helpers per element, or a closure per element. Use one pre-sized result. When the size is unknown, over-allocate once and trim once.
- Boxing in `any` or an interface, `errors.New`/`fmt` on the success path, `errors.As` (the target escapes; use `errors.AsType` behind `//go:build go1.26` with an `errors.As` fallback).
- Method values over generic structs (`c.get`, `MakeSemigroup(sum)`). Use small value types with methods, or a closure.
- `//go:inline`: the compiler ignores it, and it does not make anything inline. Only the inline cost counts.

## 3. Parallelism (behaviour, not an optimisation knob)

- `Ap`, `MonadAp`, `ApPar`, `TraverseArray`/`TraverseRecord` of the IO stacks and the `Eq` of the reader-IO stacks are **parallel**. Never make them sequential, and never add heuristics that change when effects run.
- Use `internal/parallel` (`Run`, `Sequence`, `SequenceEither`, `SequenceOption`): one heap result slot with a `sync.WaitGroup` (no channels, because a buffered channel costs an extra allocation and an unbuffered one leaks on panic), one goroutine per element started from a shared method value with an atomic index, input order kept, leftmost failure wins.

## 4. Behaviour you must not change

Laziness (nothing runs at build time), evaluation order (`ApSeq` runs the function first), short-circuiting (`Left`/`None` never call `f`), which `Left` wins, nil versus empty slices and maps, sharing versus copying of the caller's slices and maps, `ctx.Err()` checks and `context.Cause`, resource release in `Bracket`, panics, and the public API (`apidiff` against `d38798a2`). Never evaluate eagerly to save a closure. Forbidden tools: `unsafe`, `reflect`, `linkname`, assembly, global caches, PGO, custom gcflags, and features newer than `go 1.24.0` without a build-tagged fallback.

## 5. Procedure for a change

1. Decide the tier of every function you touch (section 1). When in doubt, it is Tier 2.
2. Read the package's `alloc_test.go`, `fused_laws_test.go`, `laws_test.go` and `hot_bench_test.go` first. They define what must stay true. Run them green on the old code.
3. Before refactoring behaviour that no test covers, add characterisation tests (effect order, phase, short-circuiting, which `Left` wins).
4. Tier 2: look for an existing transformer or helper in `internal/` before writing a closure. If the shape you need already exists in another package, move it into `internal/` with law tests and use it from both.
5. Tier 1: implement following sections 1 to 4, delegating one layer down. Check inlining and escapes; a hot constructor must say `can inline` and its returned closure must not escape needlessly:
   ```sh
   go build -gcflags='-m=2' ./<pkg> 2>&1 | grep -E 'can inline|cannot inline|inlining call|escapes|moved to heap'
   ```
   For each new 0-alloc Tier 1 operation, add an `AllocsPerRun` guard to `alloc_test.go` (external `_test` package, `//go:build !race`, `TestAllocs_Exec`/`TestAllocs_Build`, `t.Run` per operation, asserting `0` or the documented floor with a comment naming the class), and a `BenchmarkHot_*` with a `BenchmarkNative_*` twin.
6. When you replace a fused Tier 2 body by its derivation: run its pin first, then delete the pin (or keep it in `laws_test.go` if it covers effect order, phase or short-circuiting that no other test covers), and delete or update the `AllocsPerRun` guards that no longer hold. Never delete a behavioural test.
7. Gate with the `fp-go-benchmark` skill: Tier 1 against `.bob/bench/reference.txt`, everything against `.bob/bench/baseline.txt`.
8. Run `go build ./... && go vet ./... && go test ./... && go test -race ./...`.

## 6. Allowed allocations in Tier 1 (anything else is a defect)

These classes apply to the Tier 1 primitives and core sets. Tier 2 operations may allocate whatever their derivation costs, as long as they stay at or below `main` (`baseline.txt`, gate 2 of the `fp-go-benchmark` skill).

1. The result the caller asked for: one pre-sized slice or map.
2. Allocations made by user callbacks or Kleisli arrows.
3. At most one closure per user-visible operator that genuinely escapes. Note that Go does not inline inside closures of imported generic instantiations, so some curried operands escape.
4. Real concurrency: goroutines, one result slot, timers, and `sync.Once` for `Memoize`.

Name the class in a comment of the guard test. The current list of exceptions is `.bob/bench/remaining-allocs.md`.
