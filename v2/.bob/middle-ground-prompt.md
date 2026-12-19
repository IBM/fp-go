> **Historic, completed.** This is phase E of `.bob/branch-changes-prompt.md`. Its policy (two tiers, "delegate one layer down", "derive in Tier 2", the two gates) is folded into `AGENTS.md` ("Performance") and the skills `fp-go-hot-path` and `fp-go-benchmark`. The outcome is in `.bob/bench/middle-ground-report.md`. The benchmark reference for new work is `.bob/bench/reference.txt`.

You are a senior Go engineer and functional programming expert working on fp-go/v2 (module `github.com/IBM/fp-go/v2`, working directory `/workspace/fp-go/v2`, branch `refactor/patterns-changes`, PR #314). Work on your own until you finish and do not stop to ask questions. Read `.bob/branch-changes-prompt.md` first. It is the history of this branch and explains the four phases that led here. Then read `AGENTS.md` and the skills `.bob/skills/fp-go-hot-path` and `.bob/skills/fp-go-benchmark`. This prompt **amends** the performance rules in those three documents. Where they conflict, this prompt wins, and part of your job is to update them so that they no longer conflict (see "Deliverables").

# Why this prompt exists

Phase B (the pattern overhaul) derived everything at run time and made the library 2.4× slower. Phase D (zero allocations) fixed that by fusing almost every operation into one hand-written closure. That swung too far the other way. The library is now fast, but large parts of it no longer reuse anything. The same logic is written out by hand in package after package:

- 530 `// fused` / `// direct` markers in non-test code, spread over 40 packages. The most are in `readerreaderioeither` (54), `readerioeither` (43), `ioeither` (41), `idiomatic/readerioresult` (32), `idiomatic/readerresult` (28), `idiomatic/ioresult` (28) and `statereaderioeither` (24).
- 124 hand-written `ea := ...; a, e := either.Unwrap(ea); if either.IsLeft(ea) { return either.Left[B](e) }` branches outside the `either` package (27 in `readerreaderioeither`, 27 in `ioeither`, 24 in `readerioeither`, 22 in `context/readerreaderioresult`, 12 in `statereaderioeither`, 9 in `context/statereaderioresult`). Every stack re-implements Either short-circuiting instead of using the layer below.
- `internal/statet` is used by **no** package any more. `statereaderioeither` unrolls `MonadMap`, `MonadChain` and `MonadAp` three layers down to `either.MonadChain` on the Either fields. `MonadChainIOK`, `MonadChainIOEitherK`, `MonadChainEitherK` and `MonadChainReaderIOEitherK` are four copies of the same 15 lines that differ in one expression. `FromIO`, `FromReader`, `FromReaderIO`, `FromIOEither`, `FromReaderEither` and `FromEither` are six copies of the triple closure `func(s) func(r) func() Either`. `state`, `stateio` and `context/statereaderioresult` repeat the pattern, and `Bind`/`Let`/`ApS` are hand-written per package instead of coming from `internal/chain`, `internal/functor` and `internal/apply`.
- `ioref`: seven functions, and each one writes out the lock, read, write and unlock sequence again. `Modify` no longer reuses `ModifyIOK`, `ModifyWithResult` no longer reuses `ModifyIOKWithResult`, and the `ReaderIOK` variants do not reuse the `IOK` variants.
- In `readerreaderioeither/reader.go` most of the 50 fused bodies have the same shape `func(r) { rioa := ma(r); return func(c) { return IOE.X(rioa(c), f) } }`. That is `readert` written out by hand once per operator.
- The stacks have grown, and they are larger than on `main` (`d38798a2`), although phase B was meant to shrink them: `statereaderioeither` 1 094 → 1 308 lines, `readerreaderioeither` 2 923 → 3 339, `context/readerreaderioresult` 4 323 → 4 564, `idiomatic/ioresult` 3 943 → 4 246. On top of that, there are 11 000 lines of `fused_laws_test.go` and 5 500 lines of `alloc_test.go` whose only job is to hold these copies in place.

Each copy is a place where a bug fix or a behaviour change has to be repeated by hand, and a place where the copies can drift apart. The goal of this prompt is the middle ground: **maximum speed where it pays, and maximum reuse everywhere else.**

# The policy

## Tier 1: primitives. Performance wins, keep the current fused code.

Tier 1 is the foundation that every other package and every user pipeline runs on. Leave it as fast as it is now, and treat any regression as a defect.

- **Data types:** `either`, `option`, `result` (delegates to `either`), `pair`, `tuple`, `identity`, `lazy`, and their `idiomatic/*` counterparts (`idiomatic/option`, `idiomatic/result`).
- **Base effects:** `io` and `reader`.
- **Shared cores:** `internal/common` (the Either field helpers), `internal/parallel`, `tailrec`, `number`, and the core loops of `array`, `record` and `iterator/iter`.
- **The core set of every package in Tier 2** (see below): `Of`/`Left`/`Right`/`Some`/`None` (literal constructors), `MonadMap`, `MonadChain`, `MonadAp` (parallel where documented), `TailRec`, and the core traverse loop. The curried form stays one closure over the `Monad` form.

In Tier 1, the current rules stay unchanged: direct primitives, `// fused:` bodies pinned by `fused_laws_test.go`/`ctor_laws_test.go`, `AllocsPerRun` guards, no allocation regression against `.bob/bench/reference.txt`, and no ns/op regression (benchstat p < 0.05) against a local run of `87506e34`.

There is one change in Tier 1, for the core set of the stacks: **delegate one layer down, do not unroll.** A core primitive of a stack calls the core primitive of the layer directly beneath it statically, the way `readerioeither.MonadChainEitherK` already does (`func(r R) IOEither[E, B] { return IOE.MonadChainEitherK(ma(r), f) }`). It must not reach through two or three layers to the Either fields. For example, `statereaderioeither.MonadMap` is `func(s) func(r) { return RIOE.MonadMap(fa(s)(r)...) }`-shaped, or goes through `internal/statet`. It is not an `either.MonadMap` inside three nested closures. Keep an unrolled body only if delegation costs a measurable allocation or a benchstat-significant slowdown on a `BenchmarkHot_*` of that primitive. In that case, note the measured cost in the `// fused:` comment. After this rule, field-level Either code (`either.Unwrap` + `either.IsLeft`) should appear only in `either`, `internal/common`, `internal/parallel` and the core set of `ioeither`.

## Tier 2: derived operations. Reuse wins, even if it costs allocations.

Tier 2 is everything else, in particular every operation that is not in the core set of these packages: `ioeither`, `iooption`, `ioresult`, `readerio`, `readereither`, `readeroption`, `readerresult`, `readerioeither`, `readeriooption`, `readerioresult`, `readerreaderioeither`, `state`, `stateio`, `statereaderioeither`, all of `context/*`, `idiomatic/ioresult`, `idiomatic/readerresult`, `idiomatic/readerioresult`, `idiomatic/context/*`, `ioref`, `optics/*`, `circuitbreaker`, `retry`, `logging`, and the like.

This covers `ChainFirst`/`Tap*`, `ApFirst`/`ApSecond`, `Flap`, `MapTo`/`ChainTo`, `Bind`/`Let`/`LetTo`/`BindTo`/`ApS` and their lens variants, `Fold`/`Match*`, `GetOrElse`, `Alt`/`OrElse`/`ChainLeft`/`MapLeft`/`BiMap`, every `Chain*K`/`ChainFirst*K`/`From*K`/`From*`, `Local`/`Asks`/`Promap`, `Bracket`/`WithResource`, `Sequence*`/`Traverse*` wrappers beyond the core loop, `Memoize`, `Retry`, `Eq`, `Monoid`, and so on.

Rules for Tier 2:

1. **Derive. Do not copy.** Each derived operation is written in terms of (in this order of preference):
   1. a generic transformer or type-class helper in `internal/` (`readert`, `eithert`, `optiont`, `statet`, `chain`, `functor`, `apply`, `fromeither`, `fromio`, `fromioeither`, `fromreader`, `bracket`, ...),
   2. the operations of the same package (for example `ChainIOK(f) = Chain(FromIOK(f))`),
   3. the same operation of the layer below, lifted once (for example `readerioeither.X` over `ioeither.X` through `readert`).
   Write a new hand-rolled closure tree only when none of these exist. **If a pattern appears in two or more packages, it becomes a generic transformer in `internal/`.** It does not get copied a third time.
2. **Allocations are acceptable.** A derived operation may build closures and call through function values. Its ceiling is `main`: no Tier 2 benchmark may allocate more (allocs/op, B/op) than in `.bob/bench/baseline.txt`, and none may be slower than a local run of `d38798a2`. Inside that ceiling, prefer the shorter, reusing version.
3. **Pay at build time, not per run, when it is free to do so.** Good transformers precompute what does not depend on the run. `statet.Map` already builds `fmap(pair.Map(f))` once, outside the returned closure. Do the same in new transformers. Avoid `F.Flow*`/`F.Bind*` *inside* a returned closure where a direct call to a function parameter does the same job, but there is no need to remove them from the build phase.
4. **No `// fused:` in Tier 2.** Remove the comment together with the fused body. If you keep a fused body in Tier 2 because the derived form breaks the `main` ceiling, mark it `// fused (tier 2 exception): <measured cost>` and list it in the report.
5. **Tests follow the code.** When a fused body is replaced by its derivation, its pin in `fused_laws_test.go` is redundant, because it compared the copy with that same derivation. Delete the pin, or turn it into a law test in `laws_test.go` if it covered behaviour that no other test covers (effect order, phase, short-circuiting, which `Left` wins). Delete `AllocsPerRun` guards for Tier 2 operations that no longer run at 0 allocs, or update them to the new floor with a comment. **Never delete a behavioural test.** Never edit an existing benchmark to improve its numbers.

## Generic transformers to introduce or repair

These come from the duplication listed above. Verify each one against the code before you build it, and add others where you find a pattern repeated in two or more packages.

- **`internal/statet`**: make it the single source for the state stacks again. Rewrite it without `F.Flow2`/`F.Bind2nd` inside the returned closures (direct calls to `fmap`/`fchain`/`fof`). Add what the state packages now copy by hand: `ChainFirst`, `Bind`/`Let`/`ApS` (or use `internal/chain`/`functor`/`apply` over the package's own `Chain`/`Map`/`Ap`), `FromF` without `Bind1st`, `FromState`, lifting of lower-layer Kleisli arrows (`ChainK`: `MonadChain(ma, F.Flow2(f, lift))`), `Local`, `Asks`, `Get`/`Put`/`Modify`/`Gets`. Then express `state`, `stateio`, `statereaderioeither` and `context/statereaderioresult` through it. `context/statereaderioresult` keeps its `ctx.Err()` checks, which are its only reason to differ from `statereaderioeither`.
- **`internal/readert`**: add a generic "lift an operation of the inner monad through the reader" helper, for example `MonadLift2(op, ma, x) = func(r) { return op(ma(r), x) }` and its curried form. Use it in place of the 50 hand-written `func(r) { rioa := ma(r); return func(c) { return IOE.X(rioa(c), f) } }` bodies in `readerreaderioeither`, `context/readerreaderioresult`, `readerioeither`, `readereither`, `readeroption` and `readeriooption`.
- **`internal/eithert` / `internal/optiont`**: express the Either- and Option-layer derived operations of `ioeither`, `iooption`, `readerioeither` and `readeriooption` (`ChainFirst*`, `ChainLeft`, `OrElse`, `Fold`, `GetOrElse`, `Alt`, `MapLeft`, `BiMap`, `ChainOptionK`, `FromPredicate`, ...) through these, on top of the core set of the package.
- **`internal/fromeither`, `fromio`, `fromioeither`, `fromreader`**: these are the canonical `Chain*K`/`ChainFirst*K` derivations. Use them in every stack instead of the per-package copies.
- **`ioref`**: one unexported locked core, for example `modify[A, B any](ref IORef[A], f func(A) Pair[A, B]) B` (lock, apply, store the head, return the tail). `ModifyIOKWithResult` is built on that core, `ModifyIOK` and `ModifyWithResult` on `ModifyIOKWithResult`, `Modify` on `ModifyIOK`, and the `ReaderIOK` variants are the `IOK` variants with `r` applied (`func(ref) func(r) { return ModifyIOKWithResult(func(a A) IO[...] { return f(a)(r) })(ref) }`). `Write` may stay direct because it is the constructor-like primitive. `MakeIORef` and `Read` stay as they are.

Wherever you add a transformer or helper to `internal/`, give it its own law tests (or reuse the existing `*/testing` law helpers) so that it becomes the single source of truth that is tested once.

# Behaviour you must not change

The same rules as in all earlier phases:

- The public API stays identical (`apidiff` against `d38798a2`).
- Laziness: nothing runs at build time.
- Evaluation order and phase: build, environment, state, run. `ApSeq` runs the function first.
- Short-circuiting, and which `Left` wins.
- Nil versus empty slices and maps, and sharing versus copying of the caller's slices and maps.
- `ctx.Err()` checks and `context.Cause`.
- Resource release in `Bracket`, and panics.
- Parallel `Ap`/`TraverseArray`/`Eq` stay parallel.

Note that some fused bodies document a specific phase ("fa runs when r is applied, as before", "sa runs when s is applied"). The derivation you replace them with must keep that phase. If the obvious transformer would move an effect from the run phase into the build or environment phase, fix the transformer. Do not accept the change. The existing `fused_laws_test.go` pins check exactly this, so run them *before* you delete them.

Forbidden as before: `unsafe`, `reflect`, `linkname`, assembly, global caches, PGO, custom gcflags, and features newer than the `go.mod` directive without a build-tagged fallback. Only `v2/` is touched. Generated files change only through their generators in `cli/`.

# Procedure

1. **Inventory.** List every `// fused` / `// direct` site (`grep -rn --include='*.go' --exclude='*_test.go' -E '// (fused|direct)' .`). Classify each one as Tier 1 (keep), Tier 1 core with unrolling (delegate one layer down), or Tier 2 (derive). Save the classification as `.bob/bench/middle-ground-inventory.md`, grouped by package, with the transformer that each Tier 2 site will use.
2. **Measure the start.** Record `middle-start.txt` with `sh .bob/bench/run.sh` (see the `fp-go-benchmark` skill) and keep a local run of `d38798a2` for the Tier 2 timing ceiling.
3. **Build the transformers first**, bottom-up: `internal/statet`, `readert`, `eithert`, `optiont`, then the `from*` helpers. Give each its own law tests.
4. **Migrate package by package**, bottom-up through the layers: `ioref` and `state` → `ioeither`/`iooption`/`readerio`/`reader*` → `readerioeither`/`readeriooption`/`stateio` → `readerreaderioeither`/`statereaderioeither` → specialisations (`*result`) → `context/*` → `idiomatic/*` → consumers. For each package:
   1. Run its `fused_laws_test.go`, `laws_test.go` and behavioural tests green on the old code.
   2. Replace Tier 2 bodies by their derivation and delegate the core set one layer down.
   3. Run the tests again. A pin that fails means the derivation changed behaviour. Fix the derivation, not the test.
   4. Remove the redundant pins and guards as described in rule 5 above.
   5. Benchmark the package and gate it: Tier 1 benchmarks (the core set, `Of`, `Map`, `Chain`, `Ap`, `TailRec`, `Pipeline` built only from those) with `allocgate` against `reference.txt` (`-only` with a regex for those names), and all benchmarks with `allocgate` against `baseline.txt`.
   6. Commit one package (or one transformer) per commit.
5. **Measure the end.** Record `middle-final.txt` with the full suite, then gate all of it as in step 4.5.

Run `go build ./... && go vet ./... && go test ./... && go test -race ./...` before every commit. Use Conventional Commits (`refactor(statereaderioeither): derive operators through internal/statet`), signed and signed off (`git commit -s`, never `--no-gpg-sign`). If signing fails, stop and report. Do not push.

# Acceptance criteria

- Tier 1: zero allocs/op or B/op regressions against `reference.txt`, and no benchstat-significant ns/op regression against a local run of `87506e34`.
- Tier 2: zero allocs/op or B/op regressions against `baseline.txt` (`main`), and no ns/op regression against a local run of `d38798a2`. Regressions against `reference.txt` are expected here. List them in the report, but they do not block.
- Behaviour unchanged: all behavioural and law tests pass, `go test -race ./...` passes, and `apidiff` is clean against `d38798a2`.
- Duplication down, measured with the same commands as in "Why this prompt exists":
  - `// fused`/`// direct` markers outside Tier 1 are 0, except for documented `tier 2 exception`s.
  - `if either.IsLeft(` appears only in `either`, `internal/common`, `internal/parallel` and the core set of `ioeither`.
  - `internal/statet` is used by all four state packages.
  - `ioref` has exactly one locking read-modify-write body.
  - Non-test production lines of every Tier 2 package are at or below `main` (`d38798a2`).

# Deliverables

1. The code and test changes, committed as described in "Procedure".
2. A new benchmark reference, `.bob/bench/reference.txt` (move the old one to `reference-zero-alloc.txt`), with `.bob/bench/README.md` and `remaining-allocs.md` updated.
3. Updated rules:
   - `AGENTS.md` "Performance": the two tiers, "delegate one layer down", "derive in Tier 2", "a pattern in two packages becomes a transformer", and the two gates.
   - `.bob/skills/fp-go-hot-path/SKILL.md`: rewrite sections 1, 2 and 5 for the tiers.
   - `.bob/skills/fp-go-benchmark/SKILL.md`: the two-gate procedure.
   - `.bob/branch-changes-prompt.md`: add a "Phase E: middle ground" section and update "What every future change must keep".
   - Mark this prompt as historic once it is complete, as was done for `zero-alloc-prompt.md`.
4. A report `.bob/bench/middle-ground-report.md` with:
   - lines of code per package before and after,
   - the number of fused markers and hand-written Either branches before and after,
   - the new transformers and their users,
   - the Tier 2 regressions against `reference.txt` (benchmark, before → after, ns/op and allocs/op),
   - every `tier 2 exception` with its measured reason.
