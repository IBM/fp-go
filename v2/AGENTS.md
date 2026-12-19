# Agent Guidelines for fp-go/v2

This document provides guidelines for AI agents working on the fp-go/v2 project.

**Scope:** All changes go into `v2` only. The v1 code in the repository root (everything outside `v2/`) is frozen and must not be modified, even when a change to v2 would also apply to it.

## Table of Contents

- [Documentation Standards](#documentation-standards)
  - [Go Doc Comments](#go-doc-comments)
  - [File Headers](#file-headers)
- [Testing Standards](#testing-standards)
  - [Test Structure](#test-structure)
  - [Test Coverage](#test-coverage)
  - [Example Test Pattern](#example-test-pattern)
  - [Concurrency in Tests](#concurrency-in-tests)
- [Performance](#performance)
- [Code Style](#code-style)
  - [Functional Patterns](#functional-patterns)
  - [Error Handling](#error-handling)
  - [HTTP Header Names](#http-header-names)
  - [HTTP Media Types](#http-media-types)
- [Commits and Pull Requests](#commits-and-pull-requests)
- [Checklist for New Code](#checklist-for-new-code)

## Documentation Standards

### Go Doc Comments

1. **Use Standard Go Doc Format**
   - Do NOT use markdown-style links like `[text](url)`
   - Do NOT use markdown-style headers like `# Section` or `## Subsection`
   - Use simple type references: `ReaderResult`, `Validate[I, A]`, `validation.Success`
   - Go's documentation system will automatically create links
   - Use plain text with blank lines to separate sections

2. **Structure**
   ```go
   // FunctionName does something useful.
   //
   // Longer description explaining the purpose and behavior.
   //
   // Type Parameters:
   //   - T: Description of type parameter
   //
   // Parameters:
   //   - param: Description of parameter
   //
   // Returns:
   //   - ReturnType: Description of return value
   //
   // See Also:
   //   - RelatedFunction: Brief description
   func FunctionName[T any](param T) ReturnType {
   ```

3. **Code Examples**
   - Do NOT include code examples in function documentation strings
   - Instead, create `ExampleXXX` functions following Go's example function conventions
   - Example functions should be placed in `*_test.go` files
   - Use the naming pattern `Example<FunctionName>` or `Example<FunctionName>_<scenario>`
   - Example functions must include `// Output:` comments to be recognized by `go test`
   - Example function code should follow these guidelines:
     - Use idiomatic Go patterns
     - Prefer `result.Eitherize1(strconv.Atoi)` over manual error handling
     - Prefer `strconv.Itoa` over `func(x int) string { return fmt.Sprintf("%d", x) }`
     - Prefer direct function references such as `strconv.Itoa` over redundant wrappers like `func(x int) string { return strconv.Itoa(x) }`
     - Prefer reusable combinators over ad-hoc closures when an equivalent helper exists
     - Prefer `F.Flow2(option.Predicate(N.MoreThan(0)), option.Map(N.Mul(2)))` over `func(x int) Option[int] { if x > 0 { return Some(x * 2) }; return None[int]() }` in non-idiomatic option examples
     - Prefer `S.Format[T]("...")` over `func(x T) string { return fmt.Sprintf("...", x) }`, matching the type parameter to the formatted value
     - Show realistic, runnable examples
   - Example:
     ```go
     // ExampleFunctionName demonstrates basic usage.
     func ExampleFunctionName() {
         result := FunctionName(42)
         fmt.Println(result)
         // Output: 42
     }
     ```

4. **Pipe and Flow in Example Functions**

   In the non-idiomatic `option` (and similar) packages, operators have the shape
   `func(T) U`, so `F.Pipe1` works and is preferred over direct nesting:

   ```go
   // Preferred
   result := F.Pipe1(Some(42), Map(strconv.Itoa))

   // Avoid
   result := Map(strconv.Itoa)(Some(42))
   ```

   In the **idiomatic** option package, operators have the shape `func(A, bool) (B, bool)`
   (an `Operator[A, B]`). These take two arguments, so `F.Pipe1` cannot be used.
   Instead, build the pipeline with `F.FlowN` and apply it to the initial tuple via
   Go's multi-return spreading:

   ```go
   // Preferred — Flow composes Operators; the tuple (S, bool) is spread into the call
   result, ok := F.Flow3(
       Bind(setX, func(s State) (int, bool) { return Some(10) }),
       Bind(setY, func(s State) (int, bool) { return Some(20) }),
       Map(computeSum),
   )(Do(State{}))

   // Avoid — F.Pipe3 requires a single first argument; Do returns (S, bool) — two values
   result := F.Pipe3(Do(State{}), Bind(...), Bind(...), Map(...))
   ```

5. **Default / fallback values in Example Functions**

   Use `lazy.Of(value)` instead of an inline zero-returning closure wherever a
   `func() T` is needed for a default:

   ```go
   // Preferred
   GetOrElse(lazy.Of(0))(opt)

   // Avoid
   GetOrElse(func() int { return 0 })(opt)
   ```

6. **Array Initialization in Example Functions**

   In example functions, prefer `A.From` over array literal syntax to avoid
   duplicating type parameters:

   ```go
   // Preferred — type is inferred from elements
   options := A.From(
       Some(1),
       None[int](),
       Some(3),
   )

   // Avoid — duplicates the type parameter
   options := []Option[int]{
       Some(1),
       None[int](),
       Some(3),
   }
   ```

   This applies to all monadic types: `Option[T]`, `Either[E, A]`, `Result[A]`, `Validation[E, A]`.

   **Note**: In test code within packages that would create circular dependencies with
   the `array` package (e.g., `option` package tests), continue using array literal syntax.
   Only example functions should use `A.From`.

### File Headers

Always include the Apache 2.0 license header:

```go
// Copyright (c) 2023 - 2025 IBM Corp.
// All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
```

## Testing Standards

### Test Structure

1. **Organize Tests by Category**
   ```go
   func TestFunctionName_Success(t *testing.T) {
       t.Run("specific success case", func(t *testing.T) {
           // test code
       })
   }
   
   func TestFunctionName_Failure(t *testing.T) {
       t.Run("specific failure case", func(t *testing.T) {
           // test code
       })
   }
   
   func TestFunctionName_EdgeCases(t *testing.T) {
       // edge case tests
   }
   
   func TestFunctionName_Integration(t *testing.T) {
       // integration tests
   }
   ```

2. **Use Direct Assertions**
   - Prefer: `assert.Equal(t, validation.Success(expected), actual)`
   - Avoid: Verbose `either.MonadFold` patterns unless necessary
   - Exception: When you need to verify pointer is not nil or extract specific fields

3. **Use Idiomatic Patterns**
   - Use `result.Eitherize1` for converting `(T, error)` functions
   - Use `result.Of` for success values
   - Use `result.Left` for error values

4. **Folding Either/Result Values in Tests**
   - Use `F.Pipe1(result, Fold(onLeft, onRight))` — avoid the `_ = Fold(...)(result)` discard pattern
   - Use `slices.Collect[T]` instead of a manual `for n := range seq { collected = append(...) }` loop
   - Use `t.Fatal` in the unexpected branch to combine the `IsLeft`/`IsRight` check with value extraction:
     ```go
     // Good: single fold combines assertion and extraction
     collected := F.Pipe1(result, Fold(
         func(e error) []int { t.Fatal(e); return nil },
         slices.Collect[int],
     ))

     // Avoid: separate IsRight check + manual loop
     assert.True(t, IsRight(result))
     var collected []int
     _ = MonadFold(result,
         func(e error) []int { return nil },
         func(seq iter.Seq[int]) []int {
             for n := range seq { collected = append(collected, n) }
             return collected
         },
     )
     ```
   - Use `F.Identity[error]` as the Left branch when extracting an error value:
     ```go
     err := F.Pipe1(result, Fold(
         F.Identity[error],
         func(_ iter.Seq[int]) error { t.Fatal("expected Left but got Right"); return nil },
     ))
     ```
   - Extract repeated fold patterns as local helper closures within the test function:
     ```go
     collectInts := func(r Result[iter.Seq[int]]) []int {
         return F.Pipe1(r, Fold(
             func(e error) []int { t.Fatal(e); return nil },
             slices.Collect[int],
         ))
     }
     ```

5. **Other Test Style Details**
   - Use `for i := range 10` instead of `for i := 0; i < 10; i++`
   - Chain curried calls directly: `TraverseSeq(parse)(input)` — no need for an intermediate `traverseFn` variable
   - Use direct slice literals (`[]string{"a", "b"}`) for plain types in tests
   - For monadic types in tests, use array literals if importing `array` would create a circular dependency

### Test Coverage

Include tests for:
- **Success cases**: Normal operation with various input types
- **Failure cases**: Error handling and error preservation
- **Edge cases**: Nil, empty, zero values, boundary conditions
- **Integration**: Composition with other functions
- **Type safety**: Verify type parameters work correctly
- **Benchmarks**: Performance-critical paths

### Example Test Pattern

```go
func TestFromReaderResult_Success(t *testing.T) {
    t.Run("converts successful ReaderResult", func(t *testing.T) {
        // Arrange
        parseIntRR := result.Eitherize1(strconv.Atoi)
        validator := FromReaderResult[string, int](parseIntRR)
        
        // Act
        result := validator("42")(nil)
        
        // Assert
        assert.Equal(t, validation.Success(42), result)
    })
}
```

### Concurrency in Tests

`Ap`, `MonadAp`, `ApPar`, the IO-stack `TraverseArray`/`TraverseRecord`, `iter.Chain` and the `Eq` of the reader-IO stacks run their effects **in parallel**. That is documented library behaviour. Never make the library sequential to make a test pass.

- Fixtures that record effects (logs, counters, maps), including the exported law helpers in `*/testing`, must be race-safe. Use a mutex-guarded helper or `sync/atomic`, never a plain `append` or `++`.
- Tests that assert an order of effects must use the sequential variants (`ApSeq`, `MonadApSeq`, `TraverseArraySeq`).
- CI runs `go test -race`. Run `go test -race ./...` before every commit.

## Performance

fp-go sits on the hot path of many projects, so every allocation and every indirect call in `Map`/`Chain`/`Of` is paid by all of them. At the same time, every hand-written copy of a derived operation is a place where a fix has to be repeated and where copies drift apart. The library therefore has **two tiers**: maximum speed where it pays, maximum reuse everywhere else. A point-free rewrite of everything once made the library 2.4× slower (phase B), and fusing everything made it fast but copied the same logic into 40 packages (phase D). The history is in `.bob/branch-changes-prompt.md`, the procedures are in the skills `.bob/skills/fp-go-hot-path` and `.bob/skills/fp-go-benchmark`.

**Tier 1 (performance wins):** the data types `either`, `option`, `result`, `pair`, `tuple`, `identity`, `lazy` and their `idiomatic/*` counterparts, the base effects `io` and `reader`, the shared cores `internal/common`, `internal/parallel`, `tailrec`, `number` and the core loops of `array`, `record` and `iterator/iter`, and the **core set** of every other package: the literal constructors `Of`/`Left`/`Right`/`Some`/`None`, `MonadMap`, `MonadChain`, `MonadAp` (parallel where documented), `TailRec` and the core traverse loop, with their curried forms.

**Tier 2 (reuse wins):** everything else, for example `ChainFirst`/`Tap*`, `ApFirst`/`ApSecond`, `Flap`, `MapTo`/`ChainTo`, `Bind`/`Let`/`ApS`, `Fold`/`GetOrElse`/`Alt`/`OrElse`/`MapLeft`/`BiMap`, every `Chain*K`/`From*`, `Local`/`Asks`, `Bracket`/`WithResource`, traverse wrappers, `Memoize`, `Eq`, `Monoid`, and the packages `ioref`, `optics/*`, `circuitbreaker`, `retry`, `logging`.

1. **Tier 1: direct primitives.** The core set is written against the representation. The curried `X` is one closure that calls `MonadX`, never the other way round. Constructors are one literal closure (inline budget 80). Fused bodies carry `// fused: <cost of the generic derivation>` and are pinned by `fused_laws_test.go`/`ctor_laws_test.go`.
2. **Tier 1: delegate one layer down, do not unroll.** A core primitive of a stack calls the core primitive of the layer directly beneath it statically, for example `func(r R) IOEither[E, B] { return IOE.MonadChainEitherK(ma(r), f) }`. It does not reach through two or three layers to the Either fields. Keep an unrolled body only if delegation costs a measured allocation or a benchstat-significant slowdown on a `BenchmarkHot_*` of that primitive, and write the measurement into the `// fused:` comment.
3. **Tier 2: derive, do not copy.** A derived operation is written, in this order of preference, through a generic transformer or type-class helper in `internal/` (`readert`, `eithert`, `optiont`, `statet`, `chain`, `functor`, `apply`, `fromeither`, `fromio`, `fromioeither`, `fromreader`, `bracket`, ...), through the operations of the same package (`ChainIOK(f) = Chain(FromIOK(f))`), or through the same operation of the layer below, lifted once. Allocations are acceptable within the `main` ceiling (rule 6). Precompute what does not depend on the run at build time, and avoid `F.Flow*`/`F.Bind*` inside a returned closure when a direct call does the same. There is no `// fused:` in Tier 2; a fused body that has to stay because the derivation breaks the ceiling is marked `// fused (tier 2 exception): <measured cost>`.
4. **A pattern in two packages becomes a transformer.** If the same closure shape appears in two or more packages, it goes into `internal/` with its own law tests. It is not copied a third time.
5. **Guard and benchmark.** Every 0-alloc Tier 1 hot path has a `testing.AllocsPerRun` guard in `alloc_test.go` (external test package, `//go:build !race`) and a `BenchmarkHot_*` in `hot_bench_test.go` with a plain-Go `BenchmarkNative_*` twin. Tier 2 operations do not need 0-alloc guards; never delete a behavioural test, and never edit an existing benchmark to improve its numbers.
6. **Two gates.** Tier 1 benchmarks (the core set, and the `Pipeline` benchmarks built only from it) must not allocate more than `.bob/bench/reference.txt` and must not be slower (benchstat p < 0.05) than a local run of the reference commit. Every benchmark, including Tier 2, must not allocate more than `.bob/bench/baseline.txt` (`main`, `d38798a2`) and must not be slower than a local run of `d38798a2`. Check both allocation gates with `sh .bob/bench/gate.sh new.txt` (Tier 1 is selected by `.bob/bench/tier1-regex.txt`); compare timings with `benchstat`, never across machines.
7. **Inlining is a budget, not a directive.** `//go:inline` is ignored by the compiler. Check hot constructors with `go build -gcflags='-m=2'` and keep them under the cost of 80.
8. **Not allowed:** `unsafe`, `reflect`, `linkname`, assembly, global caches, PGO or custom build flags, eager evaluation to save a closure, sequential `Ap`, and Go features newer than the `go.mod` directive without a build-tagged fallback.

## Code Style

### Functional Patterns

These patterns apply to user-facing code, examples and tests. For library hot paths, [Performance](#performance) takes precedence.

1. **Prefer Composition**
   ```go
   validator := F.Pipe1(
       FromReaderResult[string, int](parseIntRR),
       Chain(validatePositive),
   )
   ```

2. **Use Type-Safe Helpers**
   - `result.Eitherize1` for `func(T) (R, error)`
   - `result.Of` for wrapping success values
   - `result.Left` for wrapping errors

3. **Avoid Verbose Patterns**
   - Don't manually handle `(value, error)` tuples when helpers exist
   - Don't use `either.MonadFold` in tests unless necessary

4. **Use Void Type for Unit Values**
   - Use `function.Void` (or `F.Void`) instead of `struct{}`
   - Use `function.VOID` (or `F.VOID`) instead of `struct{}{}`
   - Example: `Empty[F.Void, F.Void, any](lazy.Of(pair.MakePair(F.VOID, F.VOID)))`

### Error Handling

1. **In Production Code**
   - Use `validation.Success` for successful validations
   - Use `validation.FailureWithMessage` for simple failures
   - Use `validation.FailureWithError` to preserve error causes

2. **In Tests**
   - Verify error messages and causes
   - Check error context is preserved
   - Test error accumulation when applicable

### HTTP Header Names

1. **Always use lower case header names**
   - HTTP/2 ([RFC 9113, Section 8.2.2](https://www.rfc-editor.org/rfc/rfc9113#section-8.2.2)) and HTTP/3 ([RFC 9114, Section 4.2](https://www.rfc-editor.org/rfc/rfc9114#section-4.2)) require field names to be lower case
   - Header name constants must be lower case: `ContentType = "content-type"`, not `"Content-Type"`
   - Reference the RFCs in the doc comment of header name constants

2. **Use the header name constants from `http/headers`**
   - In production code, unit tests, examples, doc comments and Markdown docs, write `HD.ContentType`, `HD.Accept`, `HD.Authorization`, ... (import `HD "github.com/IBM/fp-go/v2/http/headers"`) instead of string literals such as `"Content-Type"`
   - If a header you need is missing, add it to `http/headers/headers.go` (lower case, documented) rather than using a literal
   - Literals are only acceptable for custom test headers (e.g. `"X-Custom"`) or tests that specifically verify case-insensitive lookup

3. **Access headers in a case-insensitive way**
   - Use `http.Header.Get`/`Set`/`Values` or the lenses in `http/headers` (`AtValue`, `AtValues`), which canonicalize the key
   - Do NOT index an `http.Header` map directly (e.g. `h[name]` or `record.Lookup(name)`), since Go stores keys in canonical MIME form

### HTTP Media Types

1. **Use the media type constants from `http/content`**
   - In production code, unit tests, examples, doc comments and Markdown docs, write `C.JSON`, `C.TextPlain`, `C.FormEncoded`, `C.MultipartFormData`, ... (import `C "github.com/IBM/fp-go/v2/http/content"`) instead of string literals such as `"application/json"`
   - If a media type you need is missing, add it to `http/content/content.go` with a doc comment that references its defining RFC or specification, and add it to `allMediaTypes` in `content_test.go`
   - The constants are bare media types without parameters; append parameters explicitly (e.g. `mime.FormatMediaType(C.JSON, map[string]string{"charset": "utf-8"})`)
   - Literals are only acceptable for values with parameters that are themselves under test (e.g. inputs to `ParseMediaType`) and in prose that describes raw values

## Commits and Pull Requests

1. **Always sign commits and sign them off**
   - Every commit that goes into a pull request needs both:
     - a cryptographic signature, so GitHub shows it as "Verified"
     - a `Signed-off-by:` trailer (Developer Certificate of Origin), which the DCO check on pull requests requires
   - Commit with `git commit -s`. Rely on the configured signing setup (`commit.gpgsign=true`); do NOT pass `--no-gpg-sign` or `-c commit.gpgsign=false`. If signing is not configured, pass `-S` as well
   - This also applies to commits that git rewrites: use `git rebase --signoff`, `git cherry-pick -s` and `git commit --amend -s`
   - Before pushing, check with `git log --format='%h %G? %(trailers:key=Signed-off-by,valueonly,separator=%x2C) %s' origin/main..HEAD`; every commit must show `G` and a sign-off that matches the commit author
   - If signing fails, stop and report it instead of committing unsigned

## Checklist for New Code

- [ ] Apache 2.0 license header included
- [ ] Go doc comments use standard format (no markdown links)
- [ ] No code examples in function documentation strings
- [ ] Example functions created for all public functions (following `ExampleXXX` naming)
- [ ] Example functions are idiomatic and concise
- [ ] Example functions use `F.Pipe1`/`F.FlowN` for sequencing (see §4 above)
- [ ] Default values in example functions use `lazy.Of(value)`, not `func() T { return value }`
- [ ] Array initializations in example functions use `A.From` for monadic types (see §6 above)
- [ ] Example functions include `// Output:` comments
- [ ] Tests cover success, failure, edge cases, and integration
- [ ] Tests use direct assertions where possible
- [ ] Benchmarks included for performance-critical code (`BenchmarkHot_*` with a `BenchmarkNative_*` twin)
- [ ] Tier 1 (core set): direct primitives that delegate one layer down; unrolled bodies only with a measured `// fused:` reason, pinned by `fused_laws_test.go`
- [ ] Tier 2 (derived): written through `internal/` transformers, the package's own operations or the layer below; no `// fused:` copies
- [ ] 0-alloc Tier 1 hot paths have `AllocsPerRun` guards in `alloc_test.go`
- [ ] Tier 1: no allocs/op or B/op regression against `.bob/bench/reference.txt`; all benchmarks: none against `.bob/bench/baseline.txt` (`allocgate`)
- [ ] Effect-recording test fixtures are race-safe; `go test -race ./...` passes
- [ ] All tests pass
- [ ] Code uses functional composition patterns
- [ ] Error handling preserves context and causes
- [ ] HTTP header name constants are lower case (HTTP/2 and HTTP/3 requirement) and used instead of string literals
- [ ] HTTP media types use the constants from `http/content` instead of string literals
- [ ] All commits in the pull request are signed and signed off (`Signed-off-by:`)