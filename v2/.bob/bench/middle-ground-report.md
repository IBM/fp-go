# Phase E report: middle ground

Prompt: `.bob/middle-ground-prompt.md` (historic). Inventory: `middle-ground-inventory.md`. Commits `95cfc613`..HEAD on `refactor/patterns-changes`, one package or transformer per commit, all signed and signed off.

## Result against the acceptance criteria

| Criterion | Result |
|---|---|
| Tier 1 allocations vs `reference-zero-alloc.txt` (gate 1, 777 benchmarks) | 0 allocate more, 2 fewer (`context/readerreaderioresult` Ap 24/23 → 18/17) |
| Tier 1 ns/op vs a local run of the reference commit | geomean 0.999 over the 196 core hot benchmarks (`Of`, `Map`, `Chain`, `Ap`, `TailRec`, core-only `Pipeline`) of the stacks, interleaved runs against `48b3d5a8` (Tier 1 code identical to `87506e34`). Two items reached p < 0.05 in one run: `ioeither` `Hot_Pipeline_Exec` +8 % (p = 0.029; `Of`/`Map`/`Chain` byte-identical to the reference, so code layout or noise) and `readerreaderioeither` `Hot_Ap_Exec` +15 %, which an isolated A/B of the delegated against the unrolled `MonadAp` (count 15) shows as +0.1 % (p = 0.345). The three cores whose delegation was measurably slower stay unrolled (see "Kept unrolled") |
| All benchmarks, allocations vs `baseline.txt` (gate 2, 979 comparable) | 0 allocate more, 341 fewer |
| All benchmarks, allocations vs a local run of `main` (1 551) | 0 allocate more, 445 fewer |
| Tier 2 ns/op vs a local run of `main` | geomean 0.537 over 145 benchmarks of `idiomatic/ioresult`, `idiomatic/readerioresult`, `logging`, `readerioresult` and `context/statereaderioresult`, interleaved runs against `d38798a2`. The only slowdown is `idiomatic/readerioresult` `ExecuteApSeq_RightRight` +18 %, whose code (`MonadApSeq`, `Right`) is identical on `main`, `87506e34` and here: a code-layout effect of phase D, not of a derivation. The Tier 2 hot benchmarks of the other stacks run faster than on `main` and allocate less (last column of the regression table) |
| Behaviour | `go build`, `go vet`, `go test ./...` and `go test -race ./...` pass; every pin of a replaced fused body was run green against its derivation before it was deleted |
| Public API | `apidiff -incompatible` against `d38798a2`: no incompatible changes |
| `// fused`/`// direct` outside Tier 1 | 0 Tier 2 markers; no `tier 2 exception` was needed |
| `if either.IsLeft(` outside `either`, `internal/common`, `internal/parallel`, the `ioeither` core | 12 sites, all Tier 1: the `TailRec` loops of `readereither`, `readerioeither`, `readerreaderioeither`, `context/readerreaderioresult`; the `iterator/itereither` loop (as on `main`); and the measured unrolled cores `readerreaderioeither.MonadChain`, `context/readerreaderioresult.MonadChain`, `statereaderioeither.MonadAp` (2), `context/statereaderioresult.MonadChain`/`MonadAp` (3) (see "Kept unrolled") |
| `internal/statet` used by the four state packages | `state`, `stateio`, `statereaderioeither` import it directly; `context/statereaderioresult` uses it through `statereaderioeither` (`FromState`, `Asks`, `Local`, the `From*` and `Chain*K` families), its own code is only the `ctx.Err()`-checking core |
| `ioref` has one locking read-modify-write body | yes: `modify`; `Write` (constructor-like) and `Read` (read lock) are the only other lock sites |
| Production lines of Tier 2 packages at or below `main` | all but five, see "Lines of code" |

## Lines of code

Non-test, non-generated production lines (`*_test.go`, `*/testing` and files with `// Code generated` excluded), per package where any of the three differs. "start" is `87506e34` (end of phase D).

| package | main `d38798a2` | start `87506e34` | final | final − main |
|---|---|---|---|---|
| `array/generic` | 1123 | 1250 | 1250 | +127 |
| `assert` | 2410 | 2374 | 2374 | -36 |
| `bounded` | 211 | 203 | 203 | -8 |
| `circuitbreaker` | 2025 | 2032 | 2032 | +7 |
| `cli` | 6468 | 3274 | 3274 | -3194 |
| `cli/templates` | 15 | 32 | 32 | +17 |
| `clock/testclock` | 174 | 161 | 161 | -13 |
| `constant` | 329 | 326 | 326 | -3 |
| `context/readerio` | 1990 | 1983 | 1980 | -10 |
| `context/readerioresult` | 6336 | 6305 | 6308 | -28 |
| `context/readerioresult/file` | 610 | 607 | 607 | -3 |
| `context/readerreaderioresult` | 4323 | 4564 | 4249 | -74 |
| `context/readerresult` | 4311 | 4409 | 4309 | -2 |
| `context/statereaderioresult` | 1706 | 1800 | 1696 | -10 |
| `di` | 789 | 771 | 771 | -18 |
| `either` | 3988 | 4156 | 4156 | +168 |
| `either/exec` | 50 | 43 | 43 | -7 |
| `either/http` | 72 | 75 | 72 | +0 |
| `errors` | 216 | 217 | 216 | +0 |
| `http/builder` | 474 | 473 | 473 | -1 |
| `identity` | 545 | 534 | 534 | -11 |
| `idiomatic/context/readerresult` | 3509 | 3512 | 3511 | +2 |
| `idiomatic/ioresult` | 2103 | 2406 | 2052 | -51 |
| `idiomatic/ioresult/exec` | 215 | 207 | 207 | -8 |
| `idiomatic/ioresult/file` | 234 | 231 | 231 | -3 |
| `idiomatic/ioresult/http` | 155 | 135 | 135 | -20 |
| `idiomatic/option` | 1819 | 1836 | 1836 | +17 |
| `idiomatic/option/number` | 45 | 44 | 44 | -1 |
| `idiomatic/readerioresult` | 2066 | 1941 | 1662 | -404 |
| `idiomatic/readerresult` | 2743 | 2957 | 2731 | -12 |
| `idiomatic/result` | 2463 | 2244 | 2244 | -219 |
| `idiomatic/result/exec` | 49 | 42 | 42 | -7 |
| `internal/alt` | 42 | 78 | 78 | +36 |
| `internal/apply` | 231 | 211 | 211 | -20 |
| `internal/array` | 723 | 723 | 734 | +11 |
| `internal/chain` | 204 | 215 | 215 | +11 |
| `internal/common` | 8107 | 6354 | 6354 | -1753 |
| `internal/exec` | 46 | 51 | 51 | +5 |
| `internal/filterable` | 15 | 32 | 32 | +17 |
| `internal/fromoption` | 126 | 79 | 79 | -47 |
| `internal/functor` | 155 | 163 | 163 | +8 |
| `internal/optiont` | 150 | 172 | 172 | +22 |
| `internal/parallel` | 0 | 237 | 237 | +237 |
| `internal/pointed` | 41 | 42 | 42 | +1 |
| `internal/readert` | 265 | 343 | 378 | +113 |
| `internal/record` | 173 | 173 | 232 | +59 |
| `internal/statet` | 198 | 209 | 354 | +156 |
| `internal/traversable` | 173 | 94 | 94 | -79 |
| `internal/witherable` | 58 | 81 | 81 | +23 |
| `io` | 2523 | 2574 | 2574 | +51 |
| `io/generic` | 365 | 378 | 378 | +13 |
| `ioeither` | 2316 | 2575 | 2208 | -108 |
| `ioeither/exec` | 36 | 27 | 27 | -9 |
| `ioeither/file` | 502 | 500 | 500 | -2 |
| `ioeither/generic` | 459 | 471 | 456 | -3 |
| `ioeither/http` | 152 | 142 | 142 | -10 |
| `iooption` | 1041 | 1091 | 987 | -54 |
| `iooption/generic` | 261 | 260 | 260 | -1 |
| `ioref` | 787 | 809 | 777 | -10 |
| `ioresult` | 1683 | 1445 | 1445 | -238 |
| `ioresult/file` | 528 | 509 | 509 | -19 |
| `ioresult/http` | 87 | 76 | 76 | -11 |
| `ioresult/http/builder` | 55 | 54 | 54 | -1 |
| `iterator/iter` | 5195 | 5215 | 5215 | +20 |
| `iterator/itereither` | 2510 | 2512 | 2512 | +2 |
| `json` | 380 | 377 | 377 | -3 |
| `lazy` | 1261 | 1263 | 1263 | +2 |
| `logging` | 233 | 232 | 231 | -2 |
| `number` | 676 | 702 | 702 | +26 |
| `optics/codec` | 4089 | 4072 | 4072 | -17 |
| `optics/codec/validation` | 1942 | 1923 | 1923 | -19 |
| `optics/iso` | 1806 | 1780 | 1780 | -26 |
| `optics/lens/array/generic` | 39 | 40 | 39 | +0 |
| `optics/lens/generic` | 40 | 32 | 32 | -8 |
| `optics/lens/iso` | 424 | 418 | 418 | -6 |
| `optics/lens/option` | 826 | 814 | 814 | -12 |
| `optics/lens/record/generic` | 52 | 42 | 42 | -10 |
| `optics/optional/record/generic` | 38 | 28 | 28 | -10 |
| `optics/prism` | 2653 | 2503 | 2502 | -151 |
| `optics/traversal/array/generic` | 120 | 118 | 118 | -2 |
| `optics/traversal/generic` | 684 | 681 | 681 | -3 |
| `optics/traversal/record/generic` | 34 | 30 | 30 | -4 |
| `optics/traversal/result` | 48 | 45 | 45 | -3 |
| `option` | 2909 | 2995 | 2995 | +86 |
| `pair` | 2039 | 1993 | 1993 | -46 |
| `pair/generic` | 71 | 67 | 67 | -4 |
| `reader` | 2538 | 2588 | 2588 | +50 |
| `reader/generic` | 536 | 532 | 532 | -4 |
| `readereither` | 1765 | 1891 | 1725 | -40 |
| `readereither/generic` | 710 | 700 | 700 | -10 |
| `readerio` | 3178 | 3226 | 3082 | -96 |
| `readerio/generic` | 425 | 416 | 416 | -9 |
| `readerioeither` | 4363 | 4638 | 4190 | -173 |
| `readerioeither/generic` | 1037 | 1016 | 1016 | -21 |
| `readeriooption` | 1682 | 1795 | 1671 | -11 |
| `readerioresult` | 4454 | 4412 | 4412 | -42 |
| `readeroption` | 1830 | 1966 | 1858 | +28 |
| `readerreaderioeither` | 2923 | 3339 | 2821 | -102 |
| `readerresult` | 3427 | 3123 | 3121 | -306 |
| `record/generic` | 1149 | 1197 | 1197 | +48 |
| `reflect` | 195 | 186 | 186 | -9 |
| `result` | 3890 | 3855 | 3855 | -35 |
| `retry` | 382 | 381 | 381 | -1 |
| `retry/generic` | 229 | 221 | 221 | -8 |
| `state` | 1216 | 1225 | 1214 | -2 |
| `stateio` | 1124 | 1121 | 1093 | -31 |
| `statereaderioeither` | 1094 | 1308 | 1096 | +2 |
| `tailrec` | 599 | 622 | 622 | +23 |
| `tuple` | 303 | 301 | 301 | -2 |

Total over these packages: 189 549 (main), 186 616 (start), 183 201 (final).

Tier 2 packages above `main`, with the reason:

- `readeroption` +28: the Tier 1 `SequenceArray`/`TraverseArray` loop (applies every reader also after a `None`, as the `Ap` fold of `main` did) and the literal constructors.
- `statereaderioeither` +2: the Tier 1 `MonadAp`, kept with field-level branches because `either.MonadChain`/`MonadMap` measured +50 % ns/op (see "Kept unrolled"); all its Tier 2 operations are derived through `internal/statet`.
- `circuitbreaker` +7: the build-tagged `errors.AsType` fallback of phase D (`as_go1_26.go`/`as_pre_go1_26.go`); the excess is their two license headers.
- `idiomatic/context/readerresult` +2: one doc comment on the `Predicate` alias and the marker comment of the Tier 1 `TailRec` loop.
- `iterator/itereither` +2 (Tier 1 loop package): the `Seq` iteration core; its Tier 2 `Alt` was restored to `main`.

The `internal/` transformers grew on purpose (`statet` +156, `readert` +113, `record` +59, `array` +11): that is the code the stacks no longer copy.

Tests: `fused_laws_test.go` 11 073 → 7 746 lines, `alloc_test.go` 5 518 → 4 370 lines. Only pins of replaced fused bodies and 0-alloc guards of Tier 2 operations were removed; no behavioural or law test was removed.

## Fused markers and hand-written Either branches

`grep -rn --include='*.go' --exclude='*_test.go' -E '// (fused|direct)' .`, per package (the counts include 14 prose matches such as "directly" in `internal/common`, `optics/iso`, `cli` and `tailrec`, before and after):

| package | start | final |
|---|---|---|
| `array/generic` | 9 | 9 |
| `circuitbreaker` | 1 | 0 |
| `cli` | 1 | 1 |
| `context/readerio` | 3 | 0 |
| `context/readerioresult` | 4 | 4 |
| `context/readerreaderioresult` | 23 | 8 |
| `context/readerresult` | 10 | 6 |
| `context/statereaderioresult` | 7 | 2 |
| `either` | 9 | 9 |
| `errors` | 1 | 0 |
| `identity` | 8 | 8 |
| `idiomatic/context/readerresult` | 2 | 1 |
| `idiomatic/ioresult` | 28 | 5 |
| `idiomatic/option` | 5 | 5 |
| `idiomatic/readerioresult` | 32 | 5 |
| `idiomatic/readerresult` | 28 | 3 |
| `idiomatic/result` | 4 | 4 |
| `internal/common` | 11 | 11 |
| `internal/readert` | 1 | 1 |
| `io` | 16 | 16 |
| `ioeither` | 43 | 10 |
| `ioeither/generic` | 2 | 0 |
| `iooption` | 19 | 9 |
| `ioref` | 6 | 0 |
| `ioresult` | 4 | 4 |
| `lazy` | 2 | 2 |
| `logging` | 1 | 0 |
| `number` | 4 | 4 |
| `optics/iso` | 3 | 3 |
| `optics/lens/array/generic` | 1 | 0 |
| `optics/prism` | 2 | 1 |
| `option` | 14 | 14 |
| `pair` | 2 | 2 |
| `reader` | 6 | 6 |
| `readereither` | 20 | 5 |
| `readerio` | 18 | 2 |
| `readerioeither` | 45 | 5 |
| `readeriooption` | 19 | 4 |
| `readerioresult` | 3 | 3 |
| `readeroption` | 13 | 6 |
| `readerreaderioeither` | 54 | 7 |
| `readerresult` | 5 | 3 |
| `record/generic` | 5 | 5 |
| `result` | 2 | 2 |
| `state` | 7 | 2 |
| `stateio` | 8 | 4 |
| `statereaderioeither` | 24 | 6 |
| `tailrec` | 1 | 1 |
| total | 536 | 208 |

Every remaining marker belongs to a Tier 1 package or to the core set of a Tier 2 package.

`if either.IsLeft(` in non-test code outside `either` (4 doc-comment matches in `ioeither/logging.go` not counted):

| package | start | final |
|---|---|---|
| `context/readerreaderioresult` | 22 | 2 |
| `context/statereaderioresult` | 9 | 3 |
| `internal/parallel` | 1 | 1 |
| `ioeither` | 31 | 4 |
| `iterator/itereither` | 1 | 1 |
| `readereither` | 1 | 1 |
| `readerioeither` | 28 | 1 |
| `readerreaderioeither` | 27 | 2 |
| `statereaderioeither` | 12 | 2 |
| total | 132 | 17 |

## New and repaired transformers and their users

| transformer | added or changed | law tests | users |
|---|---|---|---|
| `internal/statet` | rewritten with direct calls and continuations built once; `ChainFirst`/`MonadChainFirst`, `Asks`, `Local`, `Get`/`Gets`/`Modify`, `FromState`, `WithResource`, `Uncurry` | `derived_laws_test.go` | `state`, `stateio`, `statereaderioeither`; `context/statereaderioresult` through `statereaderioeither` (before: none) |
| `internal/readert` | `Lift1`, `MonadLift2`, `Lift2` (an operation of the inner monad applied under the reader); `MonadMap`/`Map` built on them | `lift_test.go` | every package that uses `readert.Map`/`MonadMap` (13 packages import `readert`) |
| `internal/array` | `Clone` (the snapshot of the traverse build step) | `array_test.go` | the traverse wrappers of the IO stacks |
| `internal/record` | `UnzipMap`, `UnzipMapWithIndex`, `FromArrays` (the record traverse build step) | `unzip_test.go` | the record traverse wrappers |
| `ioref.modify` | the single locked read-modify-write | `ioref` tests and laws | `ModifyWithResult` wraps it; `Modify`, `ModifyIOK` and `ModifyIOKWithResult` are `ModifyWithResult` with the function (and its IO) applied inside the lock; `ModifyReaderIOK` and `ModifyReaderIOKWithResult` go through `modifyReader`, which applies `r` and calls `modify` |

Users of the shared `internal/` helpers, packages outside `internal/` that import them (main / start / final):

| helper | main | start | final |
|---|---|---|---|
| `internal/readert` | 15 | 12 | 13 |
| `internal/eithert` | 9 | 4 | 7 |
| `internal/optiont` | 5 | 2 | 5 |
| `internal/statet` | 3 | 0 | 3 |
| `internal/chain` | 36 | 16 | 31 |
| `internal/functor` | 59 | 47 | 56 |
| `internal/apply` | 39 | 31 | 38 |
| `internal/fromeither` | 12 | 6 | 11 |
| `internal/fromio` | 15 | 7 | 15 |
| `internal/fromioeither` | 6 | 3 | 6 |
| `internal/fromreader` | 15 | 7 | 14 |
| `internal/fromoption` | 3 | 3 | 3 |
| `internal/bracket` | 8 | 6 | 8 |

The packages that use `chain`, `functor` or `apply` on `main` but not any more are the Tier 1 packages `either`, `identity`, `io`, `option` and `reader` (direct since phase D), and `readerresult`, which delegates to `readereither`.

## Kept unrolled (Tier 1, measured)

Core primitives that delegate one layer down, except:

| primitive | measured cost of delegating |
|---|---|
| `readerreaderioeither.MonadMap` | +29 % ns/op on `Hot_Map_Exec` (1.29 → 1.67 ns, benchstat p = 0.002, interleaved runs) |
| `readeriooption.MonadChain` | +10 % ns/op on `Hot_Chain_Build`, +3 % on `Hot_Pipeline_Exec` (benchstat p < 0.05, interleaved runs) |
| `statereaderioeither.MonadAp` | through `readerioeither`: 2 allocs per run, 3 per build; with `either.MonadChain`/`MonadMap` instead of the field-level branches: +50 % ns/op on `Hot_Ap_Exec` (7.1 → 10.7 ns) and +23 % on `_Build` (p = 0.002) |
| `readerreaderioeither.MonadChain` | +1 alloc (32 B) and ~30× ns/op on `Hot_Chain_Exec` |
| `context/readerreaderioresult.MonadChain` | same delegation and cost as `readerreaderioeither.MonadChain`, plus the `ctx.Err()` checks |
| `context/statereaderioresult.MonadChain` | 2× ns/op on `Hot_Chain_Exec`/`_Build` (6.9 → 13.7 ns, p = 0.002) |
| `context/statereaderioresult.MonadAp` | 2.2× ns/op on `Hot_Ap_Exec` (10.5 → 23.2 ns, p = 0.002) |
| `context/readerioresult.withCancelCauseFunc` (cancel hook of the parallel `Ap`) | through the Tier 2 `ioeither.ChainFirstIOK`: `context/readerreaderioresult` `Hot_Ap_Exec` 23 → 49 allocs |

## Tier 2 exceptions

None. Every Tier 2 operation is derived; none had to stay fused to meet the `main` ceiling.

## Tier 2 regressions against the zero-allocation reference

Expected by the policy and not blocking: 132 benchmarks allocate more than in `reference-zero-alloc.txt`. None allocates more than on `main` (last column, `baseline.txt`; "-" where `main` has no such benchmark). ns/op are medians of `reference-zero-alloc.txt` and the new `reference.txt`, two full runs on the same machine at different times, so read them as orders of magnitude.

| package | benchmark | ns/op ref → final | allocs/op ref → final | B/op ref → final | allocs/op main |
|---|---|---|---|---|---|
| context/readerio | Bracket | 0.2 → 222.3 | 0 → 11 | 0 → 360 | 17 |
| context/readerio | WithResource | 61.4 → 223.4 | 3 → 11 | 96 → 360 | 17 |
| context/readerioresult | Ask | 0.9 → 43.2 | 0 → 3 | 0 → 64 | 3 |
| context/readerioresult | Bind_Right | 24.2 → 104.8 | 1 → 6 | 48 → 160 | 6 |
| context/readerioresult | Bracket | 213.8 → 604.5 | 10 → 28 | 288 → 888 | 30 |
| context/readerioresult | ExecutePipeline_Complex_Right | 148.6 → 179.4 | 7 → 8 | 224 → 256 | 12 |
| context/readerioresult | ExecuteWithResource_ErrorInBody | 173.5 → 542.5 | 8 → 26 | 248 → 808 | 33 |
| context/readerioresult | ExecuteWithResource_Success | 168.1 → 478.2 | 8 → 22 | 232 → 680 | 33 |
| context/readerioresult | Flatten_Left | 15.6 → 29.7 | 1 → 2 | 24 → 48 | 7 |
| context/readerioresult | Flatten_Right | 15.7 → 29.5 | 1 → 2 | 24 → 48 | 7 |
| context/readerioresult | FromIO | 31.4 → 47.9 | 2 → 3 | 48 → 72 | 3 |
| context/readerioresult | Let_Right | 0.9 → 70.6 | 0 → 4 | 0 → 112 | 5 |
| context/readerioresult | Memoize | 41.6 → 69.7 | 2 → 4 | 80 → 128 | 4 |
| context/readerreaderioresult | Hot_ChainFirst_Exec | 3.3 → 274.8 | 0 → 12 | 0 → 376 | 33 |
| context/readerreaderioresult | Hot_DoBindLet_Exec | 9.3 → 316.8 | 0 → 13 | 0 → 432 | 37 |
| context/readerresult | Hot_ChainFirst_Exec | 2.2 → 88.6 | 0 → 4 | 0 → 120 | 13 |
| context/readerresult | Hot_DoBindLet_Exec | 9.5 → 236.2 | 0 → 7 | 0 → 192 | 11 |
| context/statereaderioresult | Hot_DoBindLet_Exec | 27.4 → 359.4 | 0 → 13 | 0 → 448 | 34 |
| di | MakeMultiToken | 2091.5 → 2160.5 | 65 → 79 | 1984 → 2336 | 112 |
| di | MakeToken | 861.4 → 875.2 | 30 → 37 | 917 → 1093 | 53 |
| effect | AltMonoid_Concat | 157.8 → 461.9 | 7 → 16 | 240 → 496 | 19 |
| effect | AlternativeMonoid_Concat | 2055.0 → 2522.0 | 34 → 37 | 1136 → 1248 | 92 |
| effect | ChainIOResultK | 0.7 → 209.9 | 0 → 7 | 0 → 296 | 20 |
| idiomatic/ioresult | ApFirst | 0.2 → 114.2 | 0 → 6 | 0 → 160 | 8 |
| idiomatic/ioresult | ApSecond | 0.2 → 134.8 | 0 → 7 | 0 → 184 | 9 |
| idiomatic/ioresult | Bind | 0.5 → 110.6 | 0 → 6 | 0 → 160 | 7 |
| idiomatic/ioresult | BindAllocations/Bind | 0.2 → 290.2 | 0 → 11 | 0 → 288 | 13 |
| idiomatic/ioresult | ChainFirst | 0.2 → 71.4 | 0 → 4 | 0 → 104 | 5 |
| idiomatic/ioresult | ChainIOK | 0.3 → 71.7 | 0 → 4 | 0 → 104 | 5 |
| idiomatic/ioresult | Fold | 0.3 → 91.4 | 0 → 4 | 0 → 128 | 4 |
| idiomatic/ioresult | MonadApFirst | 0.5 → 52.3 | 0 → 3 | 0 → 80 | 3 |
| idiomatic/ioresult | MonadApSecond | 0.2 → 85.4 | 0 → 4 | 0 → 104 | 4 |
| idiomatic/readerioresult | Ask | 0.9 → 43.4 | 0 → 3 | 0 → 64 | 3 |
| idiomatic/readerioresult | Asks | 0.9 → 31.6 | 0 → 2 | 0 → 48 | 2 |
| idiomatic/readerioresult | ExecuteLocal | 1.9 → 22.3 | 0 → 1 | 0 → 24 | 1 |
| idiomatic/readerioresult | Flatten_Left | 20.4 → 30.1 | 1 → 2 | 24 → 48 | 2 |
| idiomatic/readerioresult | Flatten_Right | 19.5 → 31.7 | 1 → 2 | 24 → 48 | 2 |
| idiomatic/readerresult | DoNotation | 42.7 → 690.2 | 2 → 34 | 40 → 960 | 40 |
| idiomatic/readerresult | RealWorldPipeline | 33.0 → 603.0 | 2 → 25 | 32 → 672 | 30 |
| idiomatic/readerresult | SequenceT2 | 0.2 → 135.1 | 0 → 7 | 0 → 184 | 9 |
| idiomatic/readerresult | SequenceT4 | 0.2 → 277.1 | 0 → 13 | 0 → 392 | 17 |
| ioeither | Hot_Alt_Build | 1.2 → 209.2 | 0 → 8 | 0 → 208 | - |
| ioeither | Hot_ApFirst_Build | 573.0 → 828.4 | 3 → 11 | 104 → 312 | - |
| ioeither | Hot_ApS_Build | 780.7 → 853.6 | 3 → 12 | 104 → 400 | - |
| ioeither | Hot_ApSecond_Build | 581.1 → 832.9 | 3 → 11 | 104 → 312 | - |
| ioeither | Hot_BiMap_Build | 1.2 → 19.8 | 0 → 1 | 0 → 32 | - |
| ioeither | Hot_Bracket_Build | 1.2 → 269.4 | 0 → 13 | 0 → 400 | - |
| ioeither | Hot_ChainEitherK_Build | 1.4 → 127.0 | 0 → 6 | 0 → 176 | - |
| ioeither | Hot_ChainFirstEitherK_Build | 1.2 → 362.5 | 0 → 11 | 0 → 304 | - |
| ioeither | Hot_ChainFirstIOK_Build | 2.3 → 259.1 | 0 → 13 | 0 → 328 | - |
| ioeither | Hot_ChainFirstLeft_Build | 1.3 → 287.8 | 0 → 14 | 0 → 408 | - |
| ioeither | Hot_ChainFirst_Build | 1.2 → 148.7 | 0 → 7 | 0 → 184 | - |
| ioeither | Hot_ChainFirst_Exec | 1.2 → 67.9 | 0 → 3 | 0 → 80 | 7 |
| ioeither | Hot_ChainIOK_Build | 1.9 → 155.6 | 0 → 8 | 0 → 200 | - |
| ioeither | Hot_ChainLeft_Build | 1.2 → 133.8 | 0 → 7 | 0 → 184 | - |
| ioeither | Hot_ChainOptionK_Build | 5.3 → 288.0 | 0 → 14 | 0 → 384 | - |
| ioeither | Hot_ChainTo_Build | 17.5 → 34.3 | 1 → 2 | 24 → 48 | - |
| ioeither | Hot_DoBindLet_Build | 19.1 → 296.6 | 0 → 13 | 0 → 400 | - |
| ioeither | Hot_DoBindLet_Exec | 12.9 → 137.8 | 0 → 5 | 0 → 144 | 9 |
| ioeither | Hot_Flap_Build | 3.5 → 18.2 | 0 → 1 | 0 → 24 | - |
| ioeither | Hot_FromIO_Build | 1.5 → 56.7 | 0 → 3 | 0 → 72 | - |
| ioeither | Hot_FromOption_Build | 1.3 → 87.3 | 0 → 4 | 0 → 120 | - |
| ioeither | Hot_GetOrElse_Build | 1.3 → 141.9 | 0 → 7 | 0 → 184 | - |
| ioeither | Hot_MapLeft_Build | 1.3 → 84.8 | 0 → 4 | 0 → 112 | - |
| ioeither | Hot_MapTo_Build | 1.2 → 17.5 | 0 → 1 | 0 → 24 | - |
| ioeither | Hot_MonadAlt_Build | 1.2 → 156.1 | 0 → 8 | 0 → 208 | - |
| ioeither | Hot_MonadApFirst_Build | 577.7 → 752.6 | 3 → 8 | 104 → 232 | - |
| ioeither | Hot_MonadApSecond_Build | 600.4 → 754.7 | 3 → 8 | 104 → 232 | - |
| ioeither | Hot_MonadChainEitherK_Build | 2.7 → 119.6 | 0 → 5 | 0 → 152 | - |
| ioeither | Hot_MonadChainFirstEitherK_Build | 1.2 → 200.2 | 0 → 9 | 0 → 256 | - |
| ioeither | Hot_MonadChainFirstIOK_Build | 1.7 → 203.1 | 0 → 11 | 0 → 280 | - |
| ioeither | Hot_MonadChainFirst_Build | 1.2 → 144.4 | 0 → 7 | 0 → 184 | - |
| ioeither | Hot_MonadChainIOK_Build | 1.4 → 139.4 | 0 → 7 | 0 → 176 | - |
| ioeither | Hot_MonadChainLeft_Build | 1.3 → 134.4 | 0 → 7 | 0 → 184 | - |
| ioeither | Hot_OrElse_Build | 1.3 → 144.1 | 0 → 7 | 0 → 184 | - |
| ioeither | Hot_Swap_Build | 1.2 → 105.6 | 0 → 6 | 0 → 144 | - |
| ioeither | Hot_TraverseRecord3_Build | 2123.0 → 2505.0 | 8 → 14 | 304 → 712 | - |
| ioeither | Hot_TraverseRecordSeq3_Build | 208.8 → 455.6 | 4 → 12 | 120 → 576 | - |
| ioeither | Hot_TraverseRecordWithIndex3_Build | 1930.5 → 2369.5 | 8 → 14 | 304 → 712 | - |
| ioeither | Hot_WithResource_Build | 17.9 → 344.7 | 1 → 16 | 24 → 488 | - |
| iooption | Hot_ChainFirst_Exec | 1.2 → 81.8 | 0 → 4 | 0 → 104 | 6 |
| iooption | Hot_DoBindLet_Exec | 1.2 → 107.2 | 0 → 5 | 0 → 144 | 8 |
| ioref | Hot_Modify_Build | 9.7 → 24.7 | 0 → 1 | 0 → 24 | - |
| ioresult | Bind | 0.2 → 101.2 | 0 → 6 | 0 → 160 | 11 |
| ioresult | Hot_ChainFirst_Exec | 1.2 → 66.2 | 0 → 3 | 0 → 80 | 7 |
| ioresult | Hot_DoBindLet_Exec | 14.5 → 129.6 | 0 → 5 | 0 → 144 | 9 |
| optics/codec/validate | FromReaderResult_Success | 55.8 → 63.7 | 1 → 2 | 64 → 88 | 2 |
| optics/codec/validate | FromReaderResult_WithContext | 54.1 → 64.5 | 1 → 2 | 64 → 88 | 2 |
| readereither | Hot_DoBindLet_Exec | 10.1 → 237.6 | 0 → 6 | 0 → 168 | 10 |
| readerio | Hot_ApFirst_Build | 503.9 → 1026.5 | 4 → 19 | 104 → 504 | - |
| readerio | Hot_ApS_Build | 523.2 → 849.0 | 4 → 16 | 104 → 464 | - |
| readerio | Hot_ApSecond_Build | 492.2 → 1027.0 | 4 → 19 | 104 → 504 | - |
| readerio | Hot_Ask_Exec | 1.1 → 22.4 | 0 → 1 | 0 → 24 | - |
| readerio | Hot_Asks_Build | 1.1 → 53.2 | 0 → 3 | 0 → 72 | - |
| readerio | Hot_ChainFirstIOK_Build | 1.2 → 256.8 | 0 → 13 | 0 → 360 | - |
| readerio | Hot_ChainFirstReaderK_Build | 1.2 → 316.9 | 0 → 17 | 0 → 448 | - |
| readerio | Hot_ChainFirst_Build | 1.3 → 248.1 | 0 → 13 | 0 → 360 | - |
| readerio | Hot_ChainFirst_Exec | 1.2 → 164.8 | 0 → 8 | 0 → 232 | 15 |
| readerio | Hot_ChainIOK_Build | 1.2 → 150.4 | 0 → 8 | 0 → 224 | - |
| readerio | Hot_ChainIOK_Exec | 1.1 → 83.8 | 0 → 4 | 0 → 120 | - |
| readerio | Hot_ChainReaderK_Build | 1.2 → 198.6 | 0 → 11 | 0 → 288 | - |
| readerio | Hot_Delay_Build | 2.5 → 17.6 | 0 → 1 | 0 → 24 | - |
| readerio | Hot_DoBindLet_Build | 1.5 → 329.1 | 0 → 17 | 0 → 504 | - |
| readerio | Hot_DoBindLet_Exec | 1.3 → 187.9 | 0 → 9 | 0 → 280 | 18 |
| readerio | Hot_Flap_Build | 1.1 → 18.6 | 0 → 1 | 0 → 24 | - |
| readerio | Hot_Flatten_Build | 17.9 → 29.0 | 1 → 2 | 24 → 40 | - |
| readerio | Hot_MapTo_Build | 1.2 → 16.7 | 0 → 1 | 0 → 24 | - |
| readerio | Hot_Memoize_Build | 60.9 → 65.4 | 3 → 4 | 72 → 72 | - |
| readerio | Hot_MonadChainFirst_Build | 1.2 → 217.1 | 0 → 11 | 0 → 312 | - |
| readerio | Hot_WithResource_Build | 19.1 → 458.7 | 1 → 23 | 24 → 704 | - |
| readerioeither | Hot_ChainFirst_Exec | 1.1 → 173.2 | 0 → 9 | 0 → 248 | 17 |
| readerioeither | Hot_DoBindLet_Exec | 8.8 → 384.1 | 0 → 16 | 0 → 448 | 18 |
| readeriooption | Hot_Alt_Build | 1.1 → 187.8 | 0 → 10 | 0 → 288 | - |
| readeriooption | Hot_Alt_Exec | 1.1 → 84.8 | 0 → 4 | 0 → 128 | - |
| readeriooption | Hot_ChainOptionK_Build | 1.2 → 159.4 | 0 → 8 | 0 → 240 | - |
| readeriooption | Hot_ChainOptionK_Exec | 1.1 → 92.8 | 0 → 4 | 0 → 136 | - |
| readeriooption | Hot_DoBindLet_Exec | 1.4 → 186.0 | 0 → 9 | 0 → 280 | 19 |
| readerioresult | Hot_ChainFirst_Exec | 1.9 → 185.9 | 0 → 9 | 0 → 248 | 17 |
| readerioresult | Hot_DoBindLet_Exec | 11.1 → 439.8 | 0 → 16 | 0 → 448 | 18 |
| readeroption | Hot_DoBindLet_Exec | 1.6 → 128.9 | 0 → 6 | 0 → 168 | 9 |
| readerreaderioeither | Hot_ChainFirst_Exec | 1.4 → 296.2 | 0 → 16 | 0 → 432 | 28 |
| readerreaderioeither | Hot_DoBindLet_Exec | 12.7 → 305.6 | 0 → 13 | 0 → 416 | 33 |
| readerresult | DoNotation | 83.9 → 1146.5 | 2 → 43 | 40 → 1200 | 53 |
| readerresult | RealWorldPipeline | 143.5 → 769.4 | 4 → 33 | 80 → 880 | 43 |
| state | Hot_ChainFirst_Exec | 1.6 → 31.1 | 0 → 1 | 0 → 24 | 8 |
| state | Hot_DoBindLet_Exec | 1.3 → 104.5 | 0 → 5 | 0 → 144 | 10 |
| stateio | Hot_DoBindLet_Exec | 1.8 → 191.9 | 0 → 9 | 0 → 288 | - |
| statereaderioeither | Hot_DoBindLet_Exec | 20.0 → 318.8 | 0 → 13 | 0 → 448 | 32 |
| statereaderioeither | MonadChainEitherK | 10.5 → 241.1 | 0 → 10 | 0 → 312 | - |
| statereaderioeither | MonadChainIOEitherK | 11.0 → 332.4 | 0 → 14 | 0 → 408 | - |
| statereaderioeither | MonadChainReaderIOEitherK | 10.5 → 316.1 | 0 → 14 | 0 → 408 | - |
| statereaderioeither | WithResource | 60.4 → 555.6 | 3 → 26 | 80 → 816 | - |
