# What the tiers gained

This compares the three states of the branch per tier: `main` (`d38798a2`), the end of phase D (zero allocations, everything fused, `87506e34`) and the end of phase E (middle ground, `HEAD`). The policy is in `AGENTS.md` ("Performance"). The detailed per-benchmark report of phase E is `middle-ground-report.md`.

## Method

- **Tiers.** A benchmark is Tier 1 if it matches `tier1-regex.txt`: the Tier 1 packages, plus the core-set `BenchmarkHot_*` (`Of`, `Map`, `Chain`, `Ap`, `TailRec`, `Pipeline`, traverse) of every other package. Everything else is Tier 2. `BenchmarkNative_*` twins are excluded, and so are the non-deterministic benchmarks that `allocgate` ignores.
- **Allocations** (allocs/op, B/op) are deterministic, so they come from three full runs of `run.sh` (median of 6 per benchmark):
  - `main`: `/tmp/bob/main-local.txt`.
  - phase D: `middle-start.txt` (= `48b3d5a8`, which has the same code as `87506e34`).
  - phase E: `middle-final.txt` (= `reference.txt`).
  - 1 115 benchmarks exist in all three: 669 in Tier 1 and 446 in Tier 2.
- **Timings** (ns/op) drift between full runs taken hours apart on this laptop. Two full runs of the same Tier 1 code differ by up to 3× in geomean, so ns/op are taken **only from interleaved runs**, where the trees alternate per repetition:
  - Tier 1: the interleaved run of the phase E report (196 core hot benchmarks, phase E against phase D).
  - Tier 2: a three-way interleaved run of 35 `BenchmarkHot_*` Tier 2 benchmarks of `ioeither`, `iooption`, `readerio`, `readerioeither`, `readerreaderioeither`, `state` and `statereaderioeither`. Settings: prebuilt test binaries, `-benchtime 20ms`, 6 repetitions, `main`/D/E alternating. Raw data: `tier2-interleaved-{main,phaseD,phaseE}.txt`.
- **Hot / Native ratio.** Each `BenchmarkHot_*` runs right after its plain-Go twin in the same run, so this ratio is robust against drift. It is the best single measure of how close an operation is to hand-written Go.

## Summary

| | Tier 1 (primitives and core sets) | Tier 2 (derived operations) |
|---|---|---|
| Policy | performance wins | reuse wins, allocations allowed up to `main` |
| ns/op, phase E vs phase D | geomean 0.999 (unchanged) | ~62× slower (geomean over 35 hot benchmarks, interleaved) |
| ns/op, phase E vs `main` | phase D speed kept (phase D: all hot benchmarks 15.4× faster than `main` in `branch-changes-prompt.md`) | 1.76× faster (geomean 0.568); 35 of 35 faster, none slower |
| allocs/op sum, `main` → D → E | 43 817 → 11 725 → 11 713 | 44 130 → 39 357 → 40 222 (all 446); 1 949 → 158 → 797 (122 hot) |
| benchmarks at 0 allocs, `main` → D → E | 322 → 445 → 445 | 102 → 233 → 142 |
| allocate more than `main` | 0 | 0 |
| allocate fewer than `main` | 229 | 216 (97 of the 122 hot) |
| Hot / Native geomean, `main` → D → E | 10.45× → 1.25× → 1.19× | 30.0× → 1.37× → 11.3× |
| Hot within 1.5× of Native, `main` → D → E | 86 → 222 → 258 of 314 | 16 → 77 → 34 of 122 |
| production lines, `main` → D → E | 41 127 → 39 916 → 39 916 | 98 459 → 96 671 → 93 006 |

In addition, the `internal/` transformers grew from 2 666 to 2 916 lines (+250). This is the code that the stacks no longer copy.

## Tier 1: performance kept, nothing given up

- **Allocations:** Tier 1 allocates exactly as in phase D. The only change is 2 fewer allocations, in the parallel `Ap` of `context/readerreaderioresult` (24/23 → 18/17). This is a phase E fix: its cancel hook had gone through Tier 2 helpers.
- **Against `main`:**
  - The allocation sum is down 73 % (43 817 → 11 713).
  - B/op is down 63 % (2.29 MB → 0.86 MB).
  - 123 more benchmarks run at 0 allocs.
- **Timing:**
  - Geomean 0.999 against the phase D code in interleaved runs.
  - The seven cores whose delegation measured slower stayed unrolled, with the measured cost in their comments (see the "Kept unrolled" section of the report).
  - Every other core now delegates one layer down instead of reaching through two or three layers to the Either fields. This cost nothing measurable.
- **Distance to plain Go improved slightly** (Hot/Native 1.25× → 1.19×, 222 → 258 within 1.5×). One plausible reason is that the delegating cores are smaller, so more of them inline.
- **Code:** Tier 1 packages are line-for-line unchanged against phase D.

## Tier 2: reuse back, still faster than `main`

What was gained:

- **Less code:**
  - Tier 2 production code is 3 665 lines shorter than in phase D and 5 453 lines shorter than on `main`.
  - Over the whole module, non-test production code changed by +1 513 / −4 896 lines.
  - Tests changed by +345 / −4 470 lines: `fused_laws_test.go` went from 11 073 to 7 746 lines and `alloc_test.go` from 5 518 to 4 370. Only pins of replaced copies and 0-alloc guards of Tier 2 operations were removed.
- **One implementation per pattern:**
  - Fused markers went from 536 to 208, and all remaining ones are Tier 1.
  - Hand-written Either branches outside `either` went from 132 to 17.
  - `internal/statet` is used again by 3 packages (0 in phase D), and through `statereaderioeither` by the fourth.
  - `ioref` has one locked read-modify-write body instead of seven.
  - The `internal/` helper users are back near `main` levels (`chain` 16 → 31, `fromio` 7 → 15, `fromreader` 7 → 14, `eithert` 4 → 7, `optiont` 2 → 5).
  - A fix in a transformer now reaches every stack that uses it.

What it cost, against phase D:

- About 62× ns/op on the 35 interleaved Tier 2 hot benchmarks. In absolute terms, a derived operation now costs 35 to 430 ns per run instead of 1 to 26 ns.
- 639 more allocations over the 122 Tier 2 hot benchmarks (158 → 797). 91 fewer of all Tier 2 benchmarks run at 0 allocs (233 → 142).
- The distance to plain Go went from 1.37× to 11.3×.

Why it is still a gain against `main`:

- Every derived operation sits on Tier 1 cores that are 10 to 100× faster than on `main`.
- The derivation itself is cheaper than phase B: `statet` and `readert` build their continuations once, and there are no `F.Flow`/`F.Bind` calls inside the returned closures.
- As a result, phase E keeps a median of 50 % of the allocation reduction that phase D achieved per Tier 2 hot benchmark.
- It is 1.76× faster than `main` in geomean, and none of the measured Tier 2 benchmarks is slower than `main`.

Interleaved Tier 2 `_Exec` benchmarks (median ns/op and allocs/op; `_Build` rows are in the raw files):

| package | benchmark | main ns | D ns | E ns | main allocs | D allocs | E allocs |
|---|---|---|---|---|---|---|---|
| ioeither | Hot_ChainFirst_Exec | 176.6 | 1.5 | 75.9 | 7 | 0 | 3 |
| ioeither | Hot_DoBindLet_Exec | 307.4 | 14.8 | 150.4 | 9 | 0 | 5 |
| iooption | Hot_ChainFirst_Exec | 140.0 | 1.7 | 92.9 | 6 | 0 | 4 |
| iooption | Hot_DoBindLet_Exec | 196.0 | 1.6 | 124.1 | 8 | 0 | 5 |
| readerio | Hot_ChainFirst_Exec | 308.0 | 1.6 | 194.3 | 15 | 0 | 8 |
| readerio | Hot_ChainIOK_Exec | 158.7 | 1.3 | 93.4 | 7 | 0 | 4 |
| readerio | Hot_DoBindLet_Exec | 372.4 | 1.5 | 210.9 | 18 | 0 | 9 |
| readerioeither | Hot_ChainFirst_Exec | 420.4 | 1.4 | 193.7 | 17 | 0 | 9 |
| readerioeither | Hot_DoBindLet_Exec | 517.6 | 10.5 | 431.6 | 18 | 0 | 16 |
| readerreaderioeither | Hot_ChainFirst_Exec | 746.2 | 1.4 | 345.4 | 28 | 0 | 16 |
| readerreaderioeither | Hot_DoBindLet_Exec | 829.5 | 11.7 | 325.0 | 33 | 0 | 13 |
| state | Hot_ChainFirst_Exec | 166.8 | 1.5 | 36.5 | 8 | 0 | 1 |
| state | Hot_DoBindLet_Exec | 222.6 | 1.3 | 117.5 | 10 | 0 | 5 |
| statereaderioeither | Hot_DoBindLet_Exec | 927.3 | 25.7 | 348.4 | 32 | 0 | 13 |

## Reading the trade-off

- **Tier 1 is a pure gain.** It keeps the phase D speed, keeps zero allocations, and is easier to maintain because the cores delegate one layer down.
- **Tier 2 trades about two orders of magnitude of micro-benchmark speed against phase D for a single implementation per pattern.** It does so without falling behind `main` anywhere.
  - The per-operation cost is in the tens to hundreds of nanoseconds. That matters only when a derived operation runs millions of times per second in user code.
  - The policy already has the escape hatch for that case: a Tier 2 operation that shows up in a profile can be kept fused as a documented `tier 2 exception`, with its measured cost.
  - Phase E did not need any.
- **Candidates for such an exception, if users report them:** `ChainFirst`/`Tap` and `Bind`/`Let` (do-notation). They are the most frequently used derived operations, and the largest gap to phase D in the table above is theirs.
