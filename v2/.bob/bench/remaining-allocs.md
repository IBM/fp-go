# Remaining allocations of BenchmarkHot_* (final.txt)

Phase E (middle ground) note: the classes below are binding only for **Tier 1** (the primitives and the core set, `tier1-regex.txt`). Tier 1 allocations are unchanged in the current `reference.txt`, except that `context/readerreaderioresult` `Ap_Build`/`Ap_Exec` dropped from 24/23 to 18/17 allocs (616/592 B/op). Tier 2 operations (ChainFirst, Bind/Let, Bracket, the Chain*K families, ...) are derived again and allocate what their derivation costs, at most as much as on `main`; rows of Tier 2 benchmarks in the table show the zero-allocation numbers, the current ones are in `reference.txt`. The 132 Tier 2 benchmarks that allocate more than in the zero-allocation reference are listed in `middle-ground-report.md`.

Classes as in .bob/zero-alloc-prompt.md "Allocation floor". Representative pprof
(-sample_index=alloc_objects -list) lines per class:

- class 1/4, readerioeither TraverseArray10_Exec: internal/parallel/sequence.go:119 `st := &seqEitherState[E, B]{fs: fs, out: make([]B, len(fs)), left: len(fs)}`, :121 `run := st.run`, plus one goroutine per element
- class 2, readerioeither TailRec1000_Exec and TraverseArray: readerioeither/reader.go:1228 `return func() Either[E, A] { return either.Right[E](a) }` (Of, called by the benchmark Kleisli hotK/hotCountdown on every step)
- class 3, readerioeither Pipeline_Exec: readerioeither/reader.go:109 `return func() Either[E, B] {` (the IO that m(r) returns to the caller) and :1228 (Of)
- class 3, ioeither ChainTo/ApSeq/WithResource_Build: ioeither/ioeither.go:60 (the Of operand captured by the curried operator; -m: "flow: {heap} <- fb ... call parameter at ioeither.go:389")
- class 4, ioeither Ap_Exec: internal/parallel/parallel.go:50 `p := new(result[B])`, :52 `go p.run(second)`

| package | benchmark | start allocs | final allocs | final B/op | class |
|---|---|---|---|---|---|
| array | Chain10 | 15 | 11 | 320 | 1 (result collection or formatted error the caller asked for) |
| array | Chain1000 | 1013 | 1001 | 32384 | 1 (result collection or formatted error the caller asked for) |
| array | Filter1000 | 1 | 1 | 8192 | 1 (result collection or formatted error the caller asked for) |
| array | FilterMap1000 | 1 | 1 | 8192 | 1 (result collection or formatted error the caller asked for) |
| array | Flatten | 1 | 1 | 384 | 1 (result collection or formatted error the caller asked for) |
| array | Map10 | 1 | 1 | 80 | 1 (result collection or formatted error the caller asked for) |
| array | Map1000 | 1 | 1 | 8192 | 1 (result collection or formatted error the caller asked for) |
| array | Map_Build | 1 | 1 | 80 | 1 (result collection or formatted error the caller asked for) |
| array | Partition1000 | 14 | 1 | 8192 | 1 (result collection or formatted error the caller asked for) |
| array | Pipeline1000 | 5 | 2 | 16384 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| array | Sort1000 | 3 | 1 | 8192 | 1 (result collection or formatted error the caller asked for) |
| array | TraverseOption10 | 1 | 1 | 80 | 1 (result) + 2 (user Kleisli) |
| array | Uniq1000 | 7 | 4 | 8520 | 1 (result collection or formatted error the caller asked for) |
| context/readerreaderioresult | Ap_Build | 55 | 18 | 616 | 4 (parallel Ap: goroutine + one result slot) |
| context/readerreaderioresult | Ap_Exec | 48 | 17 | 592 | 4 (parallel Ap: goroutine + one result slot) |
| context/readerreaderioresult | Left_Pipeline_Exec | 31 | 4 | 128 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| context/readerreaderioresult | Pipeline_Build | 59 | 4 | 112 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| context/readerreaderioresult | Pipeline_Exec | 37 | 4 | 112 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| context/readerreaderioresult | TailRec1000_Exec | 7009 | 2002 | 96096 | 2 (user Kleisli builds Of per step) |
| context/readerreaderioresult | TraverseArray10_Build | 282 | 38 | 1272 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| context/readerreaderioresult | TraverseArray10_Exec | 196 | 27 | 952 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| context/readerresult | Ap_Build | 3 | 1 | 24 | 3 (curried operand escapes from the closure of an imported generic instantiation) |
| context/readerresult | TraverseArray10_Build | 108 | 12 | 400 | 1 (result) + 2 (user Kleisli) |
| context/readerresult | TraverseArray10_Exec | 15 | 1 | 80 | 1 (result) + 2 (user Kleisli) |
| context/statereaderioresult | Ap_Build | 36 | 1 | 24 | 4 (parallel Ap: goroutine + one result slot) |
| context/statereaderioresult | Left_Pipeline_Exec | 15 | 2 | 64 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| context/statereaderioresult | Pipeline_Build | 71 | 4 | 128 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| context/statereaderioresult | Pipeline_Exec | 29 | 4 | 128 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| either | AltAllSeq | 5 | 3 | 72 | 2 (the caller's iter.Seq from slices.Values; the native twin allocates 5) |
| either | AltAllSeq_AllLeft | 5 | 3 | 72 | 2 (the caller's iter.Seq from slices.Values; the native twin allocates 5) |
| either | SequenceArray10 | 1 | 1 | 80 | 1 (result) + 2 (user Kleisli) |
| either | TraverseArray10 | 1 | 1 | 80 | 1 (result) + 2 (user Kleisli) |
| errors | OnSome_Args | 2 | 2 | 48 | 1 (result collection or formatted error the caller asked for) |
| errors | OnSome_NoArgs | 2 | 2 | 40 | 1 (result collection or formatted error the caller asked for) |
| io | Ap_Build | 3 | 3 | 80 | 4 (parallel Ap: goroutine + one result slot) |
| io | Ap_Exec | 2 | 2 | 56 | 4 (parallel Ap: goroutine + one result slot) |
| io | TraverseArray10_Build | 94 | 14 | 504 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| io | TraverseArray10_Exec | 35 | 3 | 184 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| ioeither | ApFirst_Build | 20 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| ioeither | ApPar_Build | 15 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| ioeither | ApS_Build | 21 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| ioeither | ApSecond_Build | 20 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| ioeither | ApSeq_Build | 16 | 1 | 24 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| ioeither | Ap_Build | 15 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| ioeither | Ap_Exec | 4 | 2 | 80 | 4 (parallel Ap: goroutine + one result slot) |
| ioeither | ChainTo_Build | 3 | 1 | 24 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| ioeither | Memoize_Build | 2 | 1 | 48 | 4 (sync.Once state) |
| ioeither | MonadApFirst_Build | 13 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| ioeither | MonadApPar_Build | 10 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| ioeither | MonadApSecond_Build | 13 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| ioeither | MonadAp_Build | 10 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| ioeither | SequenceArray10_Build | 164 | 4 | 296 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| ioeither | TraverseArray10_Build | 173 | 14 | 536 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| ioeither | TraverseArray10_Exec | 55 | 3 | 216 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| ioeither | TraverseArrayPar10_Build | 173 | 14 | 536 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| ioeither | TraverseArraySeq10_Build | 183 | 12 | 400 | 1 (result) + 2 (user Kleisli) |
| ioeither | TraverseArrayWithIndex10_Build | 173 | 14 | 536 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| ioeither | TraverseRecord3_Build | 62 | 8 | 304 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| ioeither | TraverseRecordSeq3_Build | 65 | 4 | 120 | 1 (result) + 2 (user Kleisli) |
| ioeither | TraverseRecordWithIndex3_Build | 62 | 8 | 304 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| ioeither | WithResource_Build | 16 | 1 | 24 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| iooption | Ap_Build | 15 | 3 | 88 | 4 (parallel Ap: goroutine + one result slot) |
| iooption | Ap_Exec | 4 | 2 | 64 | 4 (parallel Ap: goroutine + one result slot) |
| iooption | TraverseArray10_Build | 100 | 14 | 520 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| iooption | TraverseArray10_Exec | 36 | 3 | 200 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| ioref | ModifyIOK_Exec | 1 | 1 | 24 | 2 (user IO Kleisli closure per run) |
| ioref | ModifyReaderIOK_Exec | 2 | 2 | 40 | 2 (user IO Kleisli closure per run) |
| ioresult | Ap_Build | 15 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| ioresult | Ap_Exec | 4 | 2 | 80 | 4 (parallel Ap: goroutine + one result slot) |
| ioresult | TraverseArray10_Build | 173 | 14 | 536 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| ioresult | TraverseArray10_Exec | 55 | 3 | 216 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| lazy | Ap_Build | 8 | 1 | 24 | 3 (curried operand escapes from the closure of an imported generic instantiation) |
| lazy | TraverseArray10_Build | 94 | 14 | 504 | 1 (result) + 2 (user Kleisli) |
| lazy | TraverseArray10_Exec | 35 | 3 | 184 | 1 (result) + 2 (user Kleisli) |
| optics/lens | Compose_Build | 5 | 3 | 128 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| option | SequenceArray10 | - | 1 | 80 | 1 (result) + 2 (user Kleisli) |
| option | TraverseArray10 | - | 1 | 80 | 1 (result) + 2 (user Kleisli) |
| reader | Ap_Build | 1 | 1 | 24 | 3 (curried operand escapes from the closure of an imported generic instantiation) |
| reader | TraverseArray10_Build | 74 | 12 | 400 | 1 (result) + 2 (user Kleisli) |
| reader | TraverseArray10_Exec | 15 | 1 | 80 | 1 (result) + 2 (user Kleisli) |
| readereither | Ap_Build | 3 | 1 | 24 | 3 (curried operand escapes from the closure of an imported generic instantiation) |
| readereither | TraverseArray10_Build | 96 | 12 | 400 | 1 (result) + 2 (user Kleisli) |
| readereither | TraverseArray10_Exec | 15 | 1 | 80 | 1 (result) + 2 (user Kleisli) |
| readerio | ApFirst_Build | 22 | 4 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| readerio | ApS_Build | 23 | 4 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| readerio | ApSecond_Build | 22 | 4 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| readerio | Ap_Build | 5 | 4 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| readerio | Ap_Exec | 3 | 3 | 80 | 4 (parallel Ap: goroutine + one result slot) |
| readerio | Flatten_Build | 3 | 1 | 24 | 3 (the inner Of operand escapes, as in the native twin: 1 alloc) |
| readerio | Memoize_Build | 5 | 3 | 72 | 4 (sync.Once state) |
| readerio | MonadApPar_Build | 3 | 3 | 80 | 4 (parallel Ap: goroutine + one result slot) |
| readerio | MonadAp_Build | 3 | 3 | 80 | 4 (parallel Ap: goroutine + one result slot) |
| readerio | Pipeline_Build | 20 | 2 | 56 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerio | Pipeline_Exec | 7 | 2 | 56 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerio | SequenceArray10_Exec | 66 | 15 | 552 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| readerio | TailRec1000_Exec | 3001 | 1001 | 48048 | 2 (user Kleisli builds Of per step) |
| readerio | TraverseArray10_Build | 148 | 25 | 824 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| readerio | TraverseArray10_Exec | 66 | 14 | 504 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| readerio | TraverseArrayWithIndex10_Build | 148 | 25 | 824 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| readerio | WithResource_Build | 27 | 1 | 24 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerioeither | Ap_Build | 19 | 4 | 128 | 4 (parallel Ap: goroutine + one result slot) |
| readerioeither | Ap_Exec | 7 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| readerioeither | Left_Pipeline_Exec | 11 | 2 | 64 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerioeither | Pipeline_Build | 37 | 2 | 56 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerioeither | Pipeline_Exec | 11 | 2 | 56 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerioeither | TailRec1000_Exec | 3001 | 1001 | 48048 | 2 (user Kleisli builds Of per step) |
| readerioeither | TraverseArray10_Build | 266 | 25 | 856 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| readerioeither | TraverseArray10_Exec | 86 | 14 | 536 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| readeriooption | Ap_Build | 6 | 4 | 112 | 4 (parallel Ap: goroutine + one result slot) |
| readeriooption | Ap_Exec | 3 | 3 | 88 | 4 (parallel Ap: goroutine + one result slot) |
| readeriooption | Pipeline_Build | 6 | 2 | 56 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readeriooption | Pipeline_Exec | 5 | 2 | 56 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readeriooption | TailRec1000_Exec | 2000 | 1001 | 48048 | 2 (user Kleisli builds Of per step) |
| readeriooption | TraverseArray10_Build | 134 | 25 | 840 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| readeriooption | TraverseArray10_Exec | 75 | 14 | 520 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| readerioresult | Ap_Build | 19 | 4 | 128 | 4 (parallel Ap: goroutine + one result slot) |
| readerioresult | Ap_Exec | 7 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| readerioresult | Left_Pipeline_Exec | 11 | 2 | 64 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerioresult | Pipeline_Build | 37 | 2 | 56 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerioresult | Pipeline_Exec | 11 | 2 | 56 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerioresult | TailRec1000_Exec | 3001 | 1001 | 48048 | 2 (user Kleisli builds Of per step) |
| readerioresult | TraverseArray10_Build | 266 | 25 | 856 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| readerioresult | TraverseArray10_Exec | 86 | 14 | 536 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| readeroption | Ap_Build | 3 | 1 | 24 | 3 (curried operand escapes from the closure of an imported generic instantiation) |
| readeroption | TraverseArray10_Build | 96 | 12 | 400 | 1 (result) + 2 (user Kleisli) |
| readeroption | TraverseArray10_Exec | 15 | 1 | 80 | 1 (result) + 2 (user Kleisli) |
| readerreaderioeither | Ap_Build | 22 | 4 | 128 | 4 (parallel Ap: goroutine + one result slot) |
| readerreaderioeither | Ap_Exec | 15 | 3 | 104 | 4 (parallel Ap: goroutine + one result slot) |
| readerreaderioeither | Left_Pipeline_Exec | 27 | 4 | 128 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerreaderioeither | Pipeline_Build | 51 | 4 | 112 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerreaderioeither | Pipeline_Exec | 29 | 4 | 112 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| readerreaderioeither | TailRec1000_Exec | 4004 | 2002 | 96096 | 2 (user Kleisli builds Of per step) |
| readerreaderioeither | TraverseArray10_Build | 282 | 38 | 1272 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| readerreaderioeither | TraverseArray10_Exec | 196 | 27 | 952 | 1 (result) + 2 (user Kleisli) + 4 (goroutines, one state struct) |
| record | Collect1000 | 1 | 1 | 8192 | 1 (result collection or formatted error the caller asked for) |
| record | FilterMap1000 | 17 | 4 | 27352 | 1 (result collection or formatted error the caller asked for) |
| record | Keys1000 | 1 | 1 | 16384 | 1 (result collection or formatted error the caller asked for) |
| record | KeysOrd1000 | 5 | 1 | 16384 | 1 (result collection or formatted error the caller asked for) |
| record | Map10 | 4 | 4 | 504 | 1 (result collection or formatted error the caller asked for) |
| record | Map1000 | 6 | 6 | 54656 | 1 (result collection or formatted error the caller asked for) |
| record | ReduceOrd1000 | 4 | 1 | 24576 | 1 (result collection or formatted error the caller asked for) |
| record | TraverseOption10 | 46 | 4 | 504 | 1 (result) + 2 (user Kleisli) |
| record | Union | 6 | 6 | 54656 | 1 (result collection or formatted error the caller asked for) |
| record | Values1000 | 1 | 1 | 8192 | 1 (result collection or formatted error the caller asked for) |
| state | Ap_Build | 2 | 1 | 24 | 3 (curried operand escapes from the closure of an imported generic instantiation) |
| stateio | Ap_Build | 2 | 1 | 24 | 4 (parallel Ap: goroutine + one result slot) |
| stateio | Pipeline_Build | 18 | 2 | 64 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| stateio | Pipeline_Exec | 6 | 2 | 64 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| statereaderioeither | Ap_Build | 32 | 1 | 24 | 4 (parallel Ap: goroutine + one result slot) |
| statereaderioeither | Left_Pipeline_Exec | 15 | 2 | 64 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| statereaderioeither | Pipeline_Build | 63 | 4 | 128 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
| statereaderioeither | Pipeline_Exec | 25 | 4 | 128 | 3 (returned/curried closure escapes: no inlining inside closures of imported generic instantiations) |
