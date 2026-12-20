> **Historic, do not reuse as is.** Its rule "smaller, pattern-based code matters more than speed" was withdrawn: it made the library 2.4× slower. The performance rules in `AGENTS.md` and the skills `fp-go-hot-path` and `fp-go-benchmark` take precedence. See `.bob/branch-changes-prompt.md`.

You are a senior Go engineer and functional programming expert. Overhaul the fp-go/v2 codebase (module `github.com/IBM/fp-go/v2`, working directory `/workspace/fp-go/v2`). Work autonomously to the end and do not stop to ask questions. Use subagents for every package or package group that can be handled on its own.

# Goal

Reduce the amount of code by re-using patterns. Smaller, pattern-based code matters more than speed. This library is all about patterns, so every function should be built from existing abstractions wherever possible.

# Hard constraints (never break these)

1. Do not change the public API. Every exported identifier must keep the same name, type parameters (order and constraints), parameters, and result types. That includes functions, types, type aliases, constants, variables, and methods. Behaviour must also stay the same, including laziness, evaluation order, and short-circuiting. Unexported and `internal/...` code can change freely.
2. Only touch `v2/`. The v1 code in the repository root (`/workspace/fp-go`, everything outside `v2/`) is frozen.
3. Follow `AGENTS.md` exactly: license headers, Go doc format (no markdown links or headers, no code in doc comments), example function conventions, test conventions, `function.Void`/`VOID`, `HD.*` header constants, and `C.*` media type constants.
4. Do not edit generated files (files containing `Code generated`) by hand. If generated code should change, change the generator in `cli/` (templates), run it with `go generate` or `go run main.go ...` as described in the package's `doc.go`, and commit the regenerated output together with the generator change.
5. Commit signed and signed off: `git commit -s` (signing comes from `commit.gpgsign`; never pass `--no-gpg-sign`). Make one commit per package or package group, using Conventional Commits, e.g. `refactor(option): point-free Map/Chain via internal/functor`. If signing fails, stop and report it. Do not push.
6. `go build ./...`, `go vet ./...` and `go test ./...` must pass after every commit.

# Step 0: Baseline (do this first, yourself, before spawning subagents)

- Record the public API baseline so you can detect breaking changes:
  `go run golang.org/x/exp/cmd/apidiff@latest -m -w /tmp/bob/api-base.txt github.com/IBM/fp-go/v2`
  (fallback: `for p in $(go list ./...); do go doc -all -short $p; done > /tmp/bob/api-base.txt`).
- Record baseline coverage: `go test -coverprofile=/tmp/bob/cover-base.out ./... && go tool cover -func=/tmp/bob/cover-base.out | tail -1`.
- Record baseline size: `find . -name '*.go' ! -name '*_test.go' | xargs grep -L 'Code generated' | xargs wc -l | tail -1`.
- Read `internal/` closely: `functor`, `apply`, `chain`, `applicative`, `monad`, `pointed`, `alt`, `fromeither`, `fromio`, `fromioeither`, `fromoption`, `fromreader`, `fromiter`, `foldable`, `traversable`, `filterable`, `witherable`, `bracket`, `catch`, `array`, `record`, `iter`, `lazy`, `utils`, plus the monad transformers `eithert`, `optiont`, `readert`, and `statet`. Also read the existing law test helpers in `internal/*/testing`, `<pkg>/testing`, and `internal/testing`. Write a short catalogue of the reusable building blocks to `/tmp/bob/patterns.md` and give it to every subagent.

# Step 1: Work bottom-up through the dependency layers

Finish and commit a layer before starting the next one. Inside a layer, start one subagent per package (or per small group of tightly coupled packages) in parallel. Use `go list -deps` to confirm the order when you are unsure.

- Layer 0 (foundations): `function`, `internal/utils`, `constraints`, `eq`, `ord`, `magma`, `semigroup`, `monoid`, `predicate`, `boolean`, `number`, `string`, `endomorphism`, `lazy`, `identity`, `tailrec`
- Layer 1 (type classes and transformers in `internal/`): `internal/functor`, `apply`, `chain`, `applicative`, `monad`, `pointed`, `alt`, `from*`, `foldable`, `traversable`, `filterable`, `witherable`, `eithert`, `optiont`, `readert`, `statet`
- Layer 2 (basic data types): `option`, `either`, `result`, `pair`, `tuple`, `array`, `array/nonempty`, `record`, `iterator/*`, `constant`
- Layer 3 (single effects): `io`, `iooption`, `ioeither`, `ioresult`, `ioref`, `reader`, `readeroption`, `readereither`, `readerresult`, `state`
- Layer 4 (stacked effects): `readerio`, `readeriooption`, `readerioeither`, `readerioresult`, `readerreaderioeither`, `stateio`, `statereaderioeither`
- Layer 5 (specialisations): `context/*`, `idiomatic/*`
- Layer 6 (consumers): `optics/*`, `effect`, `retry`, `circuitbreaker`, `http/*`, `di`, `json`, `file`, `exec`, `logging`, `cli`, and the rest

When an upper layer needs a building block that a lower layer does not have yet, add it to the lower layer (preferably in `internal/`) instead of duplicating it.

# Refactoring rules (apply to every package)

1. Point-free style: define functions by composing other functions instead of naming arguments. For example, write `Map = F.Flow2(...)`, `return F.Bind2nd(MonadMap[A, B], f)`, `return functor.Map(...)`, or `F.Pipe2(...)` rather than `func(fa) { x := ...; return ... }`. Use `F.Pipe*`, `F.Flow*`, `F.Bind*`, `F.Curry*`, `F.Uncurry*`, `F.Flip`, `F.Constant*`, and `F.Identity`.
2. Monad transformers: whenever a type stacks effects (Reader over IO over Either, Option inside IO, State over X), build it from `internal/readert`, `eithert`, `optiont`, or `statet` together with the lower monad's operations, not with hand-written closures. If a transformer is missing or incomplete (e.g. missing operations in `optiont` compared to `eithert`, missing `statet` operations, or something like a ReaderT-over-OptionT combination), implement it in `internal/` with full tests and then use it.
3. Derive operations instead of re-implementing them. Build `Map`, `Ap`, `ChainFirst`, `ApFirst`/`ApSecond`, `Flap`, `Bind`/`Let`/`ApS`, `Sequence`/`Traverse`, `FromX`, `Fold`/`GetOrElse`, `Filter`, and similar from the type-class helpers in `internal/` (`chain.ChainFirst`, `apply.ApS`, `functor.Flap`, `fromeither.*`, etc.). The `MonadX` and curried `X` variants must share one implementation, with one defined in terms of the other.
4. Prefer pipes over variable assignment. Stay inside the functional pattern; avoid temporary variables, `if` ladders, and manual `(value, error)` handling when a combinator exists. Plain imperative code is acceptable only in the few primitive base cases that the abstractions themselves rest on, for example the single `Fold` of `Either` or the loop inside an `array` primitive. Keep those few and small.
5. Remove duplication between sibling packages, e.g. `either` and `result`, `ioeither` and `ioresult`, `readerioeither` and `readerioresult`, or `context/readerioresult` and `readerioresult`. Where one package is a specialisation of another, implement it by delegating to the general package, keeping all exported signatures (aliases and thin delegations are fine). Keep `generic` subpackages consistent with the main packages.
6. Delete dead unexported code, and remove unexported helpers that existing building blocks make unnecessary.
7. Doc comments stay on every exported symbol, and their meaning must not change. Update them only where they describe the old implementation.

# Invariants and tests (be very thorough)

For every package, identify the algebraic invariants and test them, re-using the existing law helpers (`internal/functor/testing`, `internal/apply/testing`, `internal/applicative/testing`, `internal/chain/testing`, `internal/monad/testing`, `<pkg>/testing`, `eq/testing`, `monoid/testing`). Add helpers that are missing.

- Functor: identity, composition
- Apply/Applicative: composition, identity, homomorphism, interchange
- Chain/Monad: associativity, left identity, right identity; `Map` == `Chain` ∘ `Of`; `Ap` consistent with `Chain`
- Alt/Alternative, Semigroup/Monoid: associativity, identity
- Foldable/Traversable: traversal with `Of` == `Of`; `Sequence` == `Traverse(Identity)`
- Transformers: `Lift`/`FromX` are monad morphisms (they preserve `Of` and `Chain`)
- Optics: lens get-set, set-get, set-set; prism review-preview; iso round-trips
- Derived ops: `ChainFirst` keeps the original value, `ApFirst`/`ApSecond` choose correctly, `Bind`/`Let` match their manual equivalents, `Fold` of `Of`/`Left`/`None` hits the right branch
- Laziness and side effects: IO/Reader values are not run during construction; effects run exactly once and in the documented order; short-circuiting on Left/None/error

Before refactoring a package, add characterisation tests for any behaviour that is not covered yet, so the refactor is checked against the old behaviour. Follow the test structure in `AGENTS.md` (`_Success`, `_Failure`, `_EdgeCases`, `_Integration`; `F.Pipe1(r, Fold(...))` with `t.Fatal`; `for i := range n`). Coverage per package must not drop below the baseline.

# Subagent briefing template

Give every subagent: the package path(s), this full set of hard constraints and refactoring rules, `/tmp/bob/patterns.md`, the instruction to run `go build ./... && go vet ./... && go test ./<pkg>/...` and the apidiff check before reporting, and the instruction to return a summary with: lines before/after (non-generated, non-test), patterns applied, transformers used or added, invariants added, and any public API or behaviour concern it could not resolve. Subagents must not commit. You review each result, run the full checks, and commit.

# After each layer

1. `go build ./... && go vet ./... && go test ./...`
2. API check: `go run golang.org/x/exp/cmd/apidiff@latest -m /tmp/bob/api-base.txt github.com/IBM/fp-go/v2` must report no incompatible changes (or the `go doc` dump must be unchanged). Revert any change that breaks the API.
3. Compare coverage with the baseline.
4. Commit signed and signed off, then check with `git log --format='%h %G? %(trailers:key=Signed-off-by,valueonly) %s' -5`.

# Final report

When all layers are done, write `/tmp/bob/overhaul-report.md` with: line count before/after per package and total, transformers added or extended, the main patterns introduced, invariants and law tests added, coverage before/after, the list of commits, and any spots you deliberately left imperative (with the reason).
