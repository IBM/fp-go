---
name: fp-go-hot-path
description: Use when writing, refactoring, or reviewing fp-go/v2 library code (Map, Chain, Ap, Of, Bind, Traverse, TailRec, transformers, any monad or reader/IO stack), or when asked to make it more point-free, reuse patterns, reduce code, or make it faster or allocation-free. Covers how to keep patterns without paying for them at run time.
---

# fp-go hot-path implementation

fp-go is a library on the hot path of many projects. An allocation or an indirect call in `Map` is paid millions of times per second. The branch `refactor/patterns-changes` learned this the hard way. A point-free overhaul made the library 2.4× slower and added allocations to 451 benchmarks. Two follow-up phases then made it 15× faster than before the overhaul, at 0 allocs on 275 of 425 hot benchmarks. The full history is in `.bob/branch-changes-prompt.md`. Follow these rules the first time.

## 1. The shape every type follows

1. **Primitives are direct.** `MonadMap`, `MonadChain`, `MonadAp`, `MonadFold`, `MonadAlt`, `Of`/`Left`/`Right`/`Some`/`None`, `TailRec` and the core loop of `Traverse` are written against the representation: an `if` on the Either fields, a closure `func() B { return f(fa()) }`, or a `for` loop.
2. **The curried form is one closure over the Monad form:**
   ```go
   func Map[A, B any](f func(A) B) Operator[A, B] {
       return func(fa IO[A]) IO[B] { return MonadMap(fa, f) }
   }
   ```
   Never do it the other way round. `MonadMap(fa, f) = Map(f)(fa)` builds a closure on every call.
3. **Derived operations are one fused closure** that calls the primitives statically: `ChainFirst`, `ApFirst`/`ApSecond`, `Flap`, `Bind`/`Let`/`ApS`/`BindTo`, `Fold`, `GetOrElse`, `Alt`, `Chain*K`, `Bracket`/`WithResource`, and so on. Write the comment `// fused: <what the generic derivation costs>` above the body, for example `// fused: chain.MonadChainFirst builds a Map closure per run`.
4. **Pin every fused body** to the generic derivation it replaces in `<pkg>/fused_laws_test.go` (constructors in `ctor_laws_test.go`). Compare the results and the order of effects for success and failure inputs, and for reader stacks also the phase (build, environment, run). Look at `io/fused_laws_test.go` and `readerioeither/fused_laws_test.go` for the pattern. The `internal/` type classes and transformers stay the single source of truth through these pins.
5. **Specialisations delegate**: `result` to `either`, `ioresult` to `ioeither`, `readerresult` to `readereither[R, error]`, and `context/*` to the plain stack. Use type aliases and direct calls. Fuse in the specialisation only if delegation costs something (for example the `ctx.Err()` checks in `context/*`).

## 2. Never on a hot path

- Run-time derivation through function values: `F.Bind1st`/`Bind2nd`/`Bind*of*`, `F.Flow*`, `F.Pipe*`, `F.Constant*`, `F.Ignore*`, `F.Flip`, or passing `MonadMap[A, B]` as a value. Each one builds a closure and blocks inlining. They are fine in user code, examples and tests, and in cold paths.
- Generic type-class helpers that take `func` parameters (`functor.Map(fmap, ...)`, `chain.ChainFirst(...)`, `readert.*`, `eithert.*`). In GC-shape stenciled generics, a call through a `func` parameter does not inline, and closures passed to it escape.
- `X` defined as `Fold(...)`, for example `Map` through `Fold` through `F.Bind23of3(MonadFold)`. Read the fields directly instead.
- Delegation chains in constructors. Every hop costs about 8 of the inline budget of 80. `Of` must be one literal closure, for example `return func(r R) IOEither[E, A] { return func() Either[E, A] { return either.Right[E](a) } }`. Otherwise a user Kleisli arrow that returns `Of` stops inlining and every `TailRec` step allocates. Capture the value, not a precomputed `Either`.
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

1. Read the package's `alloc_test.go`, `fused_laws_test.go` and `hot_bench_test.go` first. They define what must stay true.
2. Before refactoring behaviour that no test covers, add characterisation tests.
3. Implement following sections 1 to 4.
4. Check inlining and escapes. A hot constructor must say `can inline` and its returned closure must not escape needlessly:
   ```sh
   go build -gcflags='-m=2' ./<pkg> 2>&1 | grep -E 'can inline|cannot inline|inlining call|escapes|moved to heap'
   ```
5. For each new 0-alloc operation, add an `AllocsPerRun` guard to `alloc_test.go`: external `_test` package, `//go:build !race`, `TestAllocs_Exec`/`TestAllocs_Build` with `t.Run` per operation, asserting `0` or the documented floor with a comment naming the class.
6. For a new hot operation, add a `BenchmarkHot_*` in `hot_bench_test.go` and a `BenchmarkNative_*` twin in `hot_native_bench_test.go` that does the same work in plain Go.
7. Measure with the `fp-go-benchmark` skill and gate allocations against `.bob/bench/reference.txt`.
8. Run `go build ./... && go vet ./... && go test ./... && go test -race ./...`.
9. Only if you had to write a hot path imperatively although it could be point-free, add a one-line reason, so that the next refactoring does not undo it.

## 6. Allowed allocations (anything else is a defect)

1. The result the caller asked for: one pre-sized slice or map.
2. Allocations made by user callbacks or Kleisli arrows.
3. At most one closure per user-visible operator that genuinely escapes. Note that Go does not inline inside closures of imported generic instantiations, so some curried operands escape.
4. Real concurrency: goroutines, one result slot, timers, and `sync.Once` for `Memoize`.

Name the class in a comment of the guard test. The current list of exceptions is `.bob/bench/remaining-allocs.md`.
