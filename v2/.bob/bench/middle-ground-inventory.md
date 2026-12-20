# Middle-ground inventory

Every `// fused` / `// direct` marker in non-test code at the start of phase E (`95cfc613`), found with

    grep -rn --include='*.go' --exclude='*_test.go' -E '// (fused|direct)' .

and classified by the tier policy of `.bob/middle-ground-prompt.md`:

- **T1**: Tier 1 package (data types, `io`, `reader`, shared cores, collection loops). Keep the fused body and its pin.
- **T1-core**: the core set (`Of`/`Left`/`Right`/`Some`/`None`, `MonadMap`, `MonadChain`, `MonadAp`, `TailRec`, core traverse loop, and their curried forms) of a Tier 2 package. Keep it fast.
- **T1-core, delegate one layer down**: a core primitive of a state or reader-reader stack that unrolls through two or three layers to the Either fields. It calls the core primitive of the layer directly beneath it instead.
- **T2**: derived operation. Replace by its derivation through the listed transformer and remove the marker.

The "Function" column names the enclosing function (or the next function, for a marker above a declaration).


## array/generic

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `array/generic/array.go:225` | `Filter` | T1 | - | fused: calls pred directly instead of through an index-ignoring adapter |
| `array/generic/array.go:279` | `MonadPartition` | T1 | - | fused: one buffer of len(as) holds both sides (matches from the front, the others from the back) |
| `array/generic/array.go:350` | `MonadPartitionWithIndex` | T1 | - | fused: one buffer of len(as) holds both sides (matches from the front, the others from the back) |
| `array/generic/array.go:412` | `MonadChain` | T1 | - | fused: the first chunk of inner results is held in a stack buffer, so the |
| `array/generic/array.go:532` | `foldMap` | T1 | - | fused: direct loop calling the monoid, no method value or reducer closure |
| `array/generic/array.go:554` | `FoldMapWithIndex` | T1 | - | fused: direct loop calling the monoid, no method value or reducer closure |
| `array/generic/array.go:567` | `fold` | T1 | - | fused: direct loop calling the monoid, no method value |
| `array/generic/sort.go:46` | `Sort` | T1 | - | fused: compares the elements directly, no identity key extraction |
| `array/generic/uniq.go:16` | `uniq` | T1 | - | fused: one pass with a fresh lookup per call instead of a predicate closure plus filter |

## circuitbreaker

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `circuitbreaker/error.go:185` | `shouldOpenCircuit` | T2 | package operations | direct asType chain: a point-free classifier list allocates dozens of closures per error |

## cli

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `cli/lens.go:1029` | `generateLensHelpers` | T2 | package operations | directory so that cross-file references are resolved when checking |

## context/readerio

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `context/readerio/profunctor.go:151` | `LocalIOK` | T2 | readert / reader.Local | direct closure: Flow2(f, io.Map(runCancel(r))) builds three closures per call |
| `context/readerio/reader.go:685` | `Local` | T2 | readert / reader.Local | direct closure: a runCancel helper adds a closure per call |
| `context/readerio/reader.go:749` | `WithTimeout` | T2 | package operations | direct closure: a shared withCancel helper captures an extra function value |

## context/readerioresult

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `context/readerioresult/reader.go:81` | `Left` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `context/readerioresult/reader.go:96` | `Right` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `context/readerioresult/reader.go:230` | `Of` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `context/readerioresult/reader.go:815` | `Timer` | T2 | package operations | direct closure: Delay(delay)(FromReader(clock.Now)) allocates three closures per call |

## context/readerreaderioresult

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `context/readerreaderioresult/bind.go:111` | `Bind` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind composes Chain, Map and a setter closure per run; like Chain, f(s1)(r) |
| `context/readerreaderioresult/reader.go:122` | `MonadChain` | T1-core, delegate one layer down | - | fused: readert.MonadChain over RIOE.MonadChain builds a Kleisli closure per environment and |
| `context/readerreaderioresult/reader.go:155` | `MonadChainFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: chain.MonadChainFirst over MonadChain and MonadMap builds a Map and a constant |
| `context/readerreaderioresult/reader.go:210` | `MonadChainEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainEitherK lifts every result through FromEither and MonadChain, |
| `context/readerreaderioresult/reader.go:261` | `MonadChainFirstEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainFirstEitherK lifts through FromEither and maps back, several |
| `context/readerreaderioresult/reader.go:344` | `MonadChainReaderK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK lifts every result through FromReader and MonadChain, |
| `context/readerreaderioresult/reader.go:378` | `MonadChainFirstReaderK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK lifts through FromReader and MonadChainFirst, |
| `context/readerreaderioresult/reader.go:429` | `MonadChainReaderIOK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK lifts every result through FromReaderIO and MonadChain, |
| `context/readerreaderioresult/reader.go:468` | `MonadChainFirstReaderIOK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK lifts through FromReaderIO and MonadChainFirst, |
| `context/readerreaderioresult/reader.go:524` | `MonadChainReaderEitherK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK lifts every result through FromReaderEither and |
| `context/readerreaderioresult/reader.go:559` | `MonadChainFirstReaderEitherK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK lifts through FromReaderEither and |
| `context/readerreaderioresult/reader.go:639` | `MonadChainIOEitherK` | T2 | internal/fromioeither | fused: fromioeither.MonadChainIOEitherK lifts every result through FromIOEither and |
| `context/readerreaderioresult/reader.go:679` | `MonadChainFirstIOEitherK` | T2 | internal/fromioeither | fused: fromioeither.MonadChainFirstIOEitherK lifts through FromIOEither and maps back, |
| `context/readerreaderioresult/reader.go:790` | `MonadChainIOK` | T2 | internal/fromio | fused: fromio.MonadChainIOK lifts every result through FromIO and MonadChain, several |
| `context/readerreaderioresult/reader.go:829` | `MonadChainFirstIOK` | T2 | internal/fromio | fused: fromio.MonadChainFirstIOK lifts through FromIO and maps back, several closures |
| `context/readerreaderioresult/reader.go:884` | `ChainOptionK` | T2 | internal/fromeither | fused: fromeither.ChainOptionK composes FromOptionK, Bind1st and Bind2nd, several closures |
| `context/readerreaderioresult/reader.go:911` | `MonadAp` | T1-core, delegate one layer down | - | fused: readert.MonadAp calls RIOE.MonadAp through a function value; fab and fa get the |
| `context/readerreaderioresult/reader.go:930` | `MonadApPar` | T1-core, delegate one layer down | - | fused: see MonadAp |
| `context/readerreaderioresult/reader.go:941` | `Ap` | T1-core, delegate one layer down | - | fused: readert.Ap over RIOE.Ap builds a Bind2nd closure per outer environment; like |
| `context/readerreaderioresult/reader.go:984` | `Right` | T1-core, delegate one layer down | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `context/readerreaderioresult/reader.go:997` | `Left` | T1-core, delegate one layer down | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `context/readerreaderioresult/reader.go:1010` | `Of` | T1-core, delegate one layer down | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `context/readerreaderioresult/rec.go:55` | `TailRec` | T1-core, delegate one layer down | - | fused: RRIOE.TailRec over reader.Map(RIOE.WithContext) builds a Map closure and the two |

## context/readerresult

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `context/readerresult/array.go:51` | `sequenceArrayWithContext` | T1-core | - | fused: readereither.TraverseArray(WithContextK(f)) without one WithContext wrapper closure per eleme |
| `context/readerresult/bind.go:102` | `Bind` | T2 | internal/chain, internal/functor, internal/apply | fused: readereither.Bind(setter, WithContextK(f)) without the WithContext wrapper closure per step |
| `context/readerresult/reader.go:59` | `FromIO` | T2 | internal/fromio | direct closure: FromIOResult(ioresult.FromIO(t)) builds two closures |
| `context/readerresult/reader.go:169` | `Left` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `context/readerresult/reader.go:192` | `Right` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `context/readerresult/reader.go:274` | `MonadChain` | T1-core | - | fused: readereither.MonadChain(ma, WithContextK(f)) without the WithContext wrapper closure per step |
| `context/readerresult/reader.go:336` | `Of` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `context/readerresult/reader.go:484` | `OrElse` | T2 | internal/eithert | fused: readereither.OrElse(WithContextK(onLeft)) without the WithContext wrapper closure per step |
| `context/readerresult/reader.go:1023` | `MonadChainFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: readereither.MonadChainFirst(ma, WithContextK(f)) without the WithContext wrapper closure per |
| `context/readerresult/rec.go:81` | `TailRec` | T1-core | - | direct loop: readereither.TailRec(WithContextK(f)) wraps every step in Flow2 and WithContext |

## context/statereaderioresult

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `context/statereaderioresult/bind.go:73` | `Bind` | T2 | internal/statet | fused: chain.Bind over Chain and Map builds a Map stage per run; unlike |
| `context/statereaderioresult/bind.go:176` | `ApS` | T2 | internal/statet | fused: apply.ApS over Ap and Map builds a Map stage per run; unlike |
| `context/statereaderioresult/left.go:71` | `MonadChainLeft` | T2 | internal/statet | fused: readert.MonadChain over RIOR.MonadChainLeft and withContextK builds closures per run |
| `context/statereaderioresult/left.go:164` | `MonadMapLeft` | T2 | internal/statet | fused: readert.MonadMap takes RIORES.MonadMapLeft as a function value, which does not inline |
| `context/statereaderioresult/left.go:220` | `MonadChainFirstLeft` | T2 | internal/statet | fused: readert.MonadChainFirst over RIOR.MonadChainFirstLeft and withContextK builds closures per ru |
| `context/statereaderioresult/state.go:118` | `MonadChain` | T1-core, delegate one layer down | - | fused: statet.MonadChain over RIORES.MonadChain builds closures per run; unlike |
| `context/statereaderioresult/state.go:191` | `MonadAp` | T1-core, delegate one layer down | - | fused: statet.MonadAp over RIORES.MonadChain builds closures per run; unlike |

## either

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `either/alt.go:74` | `AltAllArray` | T1 | - | direct loop: going through slices.Values and AltAllSeq allocates per call |
| `either/alt.go:75` | `AltAllArray` | T1 | - | fused: one closure (no Constant1 branch), so a call through the returned |
| `either/alt.go:145` | `AltAllSeq` | T1 | - | fused: one closure (no Constant1 branch), so a call through the returned |
| `either/array.go:115` | `SequenceArrayG` | T1 | - | fused: one pass into a pre-sized slice without an Identity Kleisli closure; |
| `either/bind.go:61` | `Bind` | T1 | - | fused: chain.Bind composes Chain, Map and a flipped setter closure per run |
| `either/bind.go:97` | `Let` | T1 | - | fused: functor.Let composes Map with a setter closure |
| `either/bind.go:169` | `ApS` | T1 | - | fused: apply.ApS composes Ap and Map with a flipped setter closure; |
| `either/either.go:363` | `TryCatchError` | T1 | - | fused: no onThrow indirection, so Eitherize* bodies stay tiny |
| `either/either.go:625` | `ToType` | T1 | - | direct type assertion: the InstanceOf/Fold pipeline allocates closures per call |

## errors

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `errors/messages.go:60` | `OnSome` | T2 | package operations | direct closures: slices.Concat allocates an extra slice per call |

## identity

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `identity/bind.go:35` | `Bind` | T1 | - | fused: chain.Bind builds Flip, Flow2 and Pipe closures per call |
| `identity/bind.go:49` | `Let` | T1 | - | fused: functor.Let goes through Map as a function value |
| `identity/bind.go:84` | `ApS` | T1 | - | fused: apply.ApS builds Flip, Flow2 and Ap closures per call |
| `identity/identity.go:41` | `Ap` | T1 | - | fused: function.Bind2nd goes through MonadAp as a function value |
| `identity/identity.go:125` | `MonadChainFirst` | T1 | - | fused: chain.MonadChainFirst builds a Kleisli and a Constant1 closure |
| `identity/identity.go:135` | `ChainFirst` | T1 | - | fused: chain.ChainFirst builds a Kleisli and a Constant1 closure per call |
| `identity/identity.go:147` | `MonadFlap` | T1 | - | fused: functor.MonadFlap builds a flap closure |
| `identity/identity.go:159` | `Flap` | T1 | - | fused: functor.Flap goes through Map as a function value |

## idiomatic/context/readerresult

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `idiomatic/context/readerresult/reader.go:627` | `Local` | T2 | readert / reader.Local | direct closure: wrapping in WithContext allocates an extra closure per call |
| `idiomatic/context/readerresult/rec.go:100` | `TailRec` | T1-core | - | direct loop: delegating to context/readerresult.TailRec converts every step and allocates per step |

## idiomatic/ioresult

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `idiomatic/ioresult/ap.go:26` | `MonadApFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: apply.MonadApFirst builds a Map closure and a curried Constant1 per run; |
| `idiomatic/ioresult/ap.go:53` | `MonadApSecond` | T2 | internal/chain, internal/apply, internal/functor | fused: see MonadApFirst |
| `idiomatic/ioresult/bind.go:47` | `monadBind` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind composes Chain, Map and a flipped setter closure per run |
| `idiomatic/ioresult/bind.go:76` | `monadLet` | T2 | internal/chain, internal/functor, internal/apply | fused: functor.Let composes Map with a setter closure |
| `idiomatic/ioresult/bind.go:121` | `monadApS` | T2 | internal/chain, internal/functor, internal/apply | fused: apply.ApS composes Ap and Map with a flipped setter closure; like the |
| `idiomatic/ioresult/bind.go:156` | `monadBindL` | T2 | internal/chain, internal/functor, internal/apply | fused: Bind over F.Flow2(lens.Get, f) adds a composed closure per operator and the Bind closures per |
| `idiomatic/ioresult/bind.go:183` | `monadLetL` | T2 | internal/chain, internal/functor, internal/apply | fused: Let over F.Flow2(lens.Get, f) adds a composed closure and a setter closure per operator |
| `idiomatic/ioresult/bracket.go:27` | `Bracket` | T2 | internal/bracket / package Chain | direct closure: the MonadChain/foldK composition allocates per run |
| `idiomatic/ioresult/ioeither.go:50` | `Of` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `idiomatic/ioresult/ioeither.go:61` | `MonadOf` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `idiomatic/ioresult/ioeither.go:137` | `MonadChainIOK` | T2 | internal/fromio | fused: fromio.MonadChainIOK composes f with FromIO per run |
| `idiomatic/ioresult/ioeither.go:206` | `MonadMapTo` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadMap with function.Constant1 costs a second closure |
| `idiomatic/ioresult/ioeither.go:339` | `MonadApPar` | T1-core | - | fused: one heap slot for the goroutine instead of three captured variables; |
| `idiomatic/ioresult/ioeither.go:398` | `Flatten` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadChain with function.Identity costs an instantiated generic function value |
| `idiomatic/ioresult/ioeither.go:419` | `Memoize` | T2 | package operations | fused: the once and the result in one heap object instead of three captured variables and a callback |
| `idiomatic/ioresult/ioeither.go:499` | `MonadChainTo` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadChain with function.Constant1 costs a second closure |
| `idiomatic/ioresult/ioeither.go:522` | `MonadChainFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: chain.MonadChainFirst builds a Map and a Constant1 closure per run |
| `idiomatic/ioresult/ioeither.go:617` | `MonadChainFirstIOK` | T2 | internal/fromio | fused: fromio.MonadChainFirstIOK builds Flow2, Map and Constant1 closures per run |
| `idiomatic/ioresult/ioeither.go:706` | `WithResource` | T2 | internal/bracket / package Chain | direct closure: Bind13of3(Bracket) allocates per run |
| `idiomatic/ioresult/ioeither.go:729` | `FromImpure` | T2 | package operations | fused: io.FromImpure plus FromIO costs two closures |
| `idiomatic/ioresult/ioeither.go:769` | `MonadFlap` | T2 | internal/functor | fused: functor.MonadFlap builds a second closure |
| `idiomatic/ioresult/monoid.go:43` | `ApplicativeMonoidSeq` | T2 | internal/apply monoid | fused: monoid.ApplicativeMonoid builds Map, Ap and curried Concat closures per concat; |
| `idiomatic/ioresult/monoid.go:67` | `ApplicativeMonoidPar` | T2 | internal/apply monoid | fused: monoid.ApplicativeMonoid builds Map, Ap and curried Concat closures per concat; |
| `idiomatic/ioresult/semigroup.go:31` | `AltSemigroup` | T2 | internal/eithert | fused: semigroup.AltSemigroup builds a lazy closure and an Alt operator per concat |
| `idiomatic/ioresult/traverse.go:286` | `sequenceArrayPar` | T1-core | - | fused: the Ap fold costs a Map and an Ap closure, a goroutine slot and append growth per element |
| `idiomatic/ioresult/traverse.go:301` | `sequenceArraySeq` | T1-core | - | fused: the ApSeq fold costs a Map and an Ap closure and append growth per element |
| `idiomatic/ioresult/traverse.go:366` | `sequenceRecordPar` | T1-core | - | fused: the Ap fold costs a Map and an Ap closure and a goroutine slot per entry |
| `idiomatic/ioresult/traverse.go:388` | `sequenceRecordSeq` | T1-core | - | fused: the ApSeq fold costs a Map and an Ap closure per entry |

## idiomatic/option

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `idiomatic/option/bind.go:274` | `BindL` | T1 | - | fused: one closure instead of Bind over a getter closure |
| `idiomatic/option/bind.go:324` | `LetL` | T1 | - | fused: Lens.Modify instead of Let over the curried setter and Flow2(lens.Get, f) |
| `idiomatic/option/option.go:69` | `FromZero` | T1 | - | fused: one static closure instead of FromPredicate over predicate.IsZero |
| `idiomatic/option/option.go:87` | `FromNonZero` | T1 | - | fused: one static closure instead of FromPredicate over predicate.IsNonZero |
| `idiomatic/option/option.go:109` | `FromEq` | T1 | - | fused: one closure per value instead of Flow2 over predicate.IsEqual and FromPredicate |

## idiomatic/readerioresult

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `idiomatic/readerioresult/flip.go:77` | `Sequence` | T1-core | - | fused: readert.Sequence builds an identity.Ap and an ioresult.Chain closure per run; |
| `idiomatic/readerioresult/flip.go:138` | `SequenceReader` | T2 | internal/fromreader, readert.Lift | fused: readert.SequenceReader builds an identity.Ap and an ioresult.Map closure per run |
| `idiomatic/readerioresult/flip.go:212` | `Traverse` | T1-core | - | fused: readert.Traverse composes Flow3, Bind and identity.Ap closures per run; |
| `idiomatic/readerioresult/flip.go:287` | `TraverseReader` | T2 | internal/fromreader, readert.Lift | fused: readert.TraverseReader composes Flow3, Bind and identity.Ap closures per run |
| `idiomatic/readerioresult/left.go:41` | `MonadChainLeft` | T2 | internal/eithert | fused: readert.MonadChain builds a closure capturing r per reader application; |
| `idiomatic/readerioresult/left.go:123` | `MonadMapLeft` | T2 | internal/eithert | fused: readert.MonadMap goes through reader.MonadMap and a Bind2nd closure |
| `idiomatic/readerioresult/left.go:186` | `MonadChainFirstLeft` | T2 | internal/eithert | fused: readert.MonadChainFirst builds a closure capturing r per reader application |
| `idiomatic/readerioresult/profunctor.go:44` | `ProMap` | T2 | readert / reader.Local | fused: reader.ProMap with ioresult.Map costs Bind13of3, Flow3 and Bind2nd closures; |
| `idiomatic/readerioresult/reader.go:163` | `RightReaderIO` | T2 | internal/fromreader, readert.Lift | fused: function.Flow2 calls ioresult.FromIO through a function value |
| `idiomatic/readerioresult/reader.go:191` | `MonadMap` | T1-core | - | fused: function.Flow2 with ioresult.Map costs a Bind2nd and a Flow2 closure; |
| `idiomatic/readerioresult/reader.go:235` | `MonadMapTo` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadMap with function.Constant1 costs a second closure |
| `idiomatic/readerioresult/reader.go:258` | `MonadChain` | T1-core | - | fused: ioresult.Chain costs a Bind2nd closure and a closure capturing r per |
| `idiomatic/readerioresult/reader.go:275` | `MonadChainFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: chain.MonadChainFirst builds a Map and a Constant1 closure per run |
| `idiomatic/readerioresult/reader.go:303` | `MonadChainEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainEitherK composes f with FromEither per run |
| `idiomatic/readerioresult/reader.go:332` | `MonadChainFirstEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainFirstEitherK builds Flow2, Chain and Map closures per run |
| `idiomatic/readerioresult/reader.go:375` | `MonadChainReaderK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK builds a FromReader closure per run; |
| `idiomatic/readerioresult/reader.go:402` | `MonadChainFirstReaderK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK builds FromReader and Map closures per run |
| `idiomatic/readerioresult/reader.go:439` | `MonadChainReaderIOK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK builds a FromReaderIO closure per run; |
| `idiomatic/readerioresult/reader.go:463` | `MonadChainFirstReaderIOK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK builds FromReaderIO and Map closures per run |
| `idiomatic/readerioresult/reader.go:500` | `MonadChainIOK` | T2 | internal/fromio | fused: fromio.MonadChainIOK composes f with FromIO per run |
| `idiomatic/readerioresult/reader.go:529` | `MonadChainFirstIOK` | T2 | internal/fromio | fused: fromio.MonadChainFirstIOK builds Flow2, FromIO and Map closures per run |
| `idiomatic/readerioresult/reader.go:629` | `Right` | T1-core | - | fused: reader.Of(ioresult.Right(a)) as literals; the IO is built once and shared by every run |
| `idiomatic/readerioresult/reader.go:638` | `Left` | T1-core | - | fused: reader.Of(ioresult.Left[A](e)) as literals; the IO is built once and shared by every run |
| `idiomatic/readerioresult/reader.go:649` | `Of` | T1-core | - | fused: reader.Of(ioresult.Right(a)) as literals; the IO is built once and shared by every run |
| `idiomatic/readerioresult/reader.go:657` | `Flatten` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadChain with function.Identity calls an instantiated generic function value |
| `idiomatic/readerioresult/reader.go:674` | `FromEither` | T2 | internal/fromeither | fused: unwrapping eagerly captures the value and the error instead of the wider Either |
| `idiomatic/readerioresult/reader.go:683` | `RightReader` | T2 | internal/fromreader, readert.Lift | fused: function.Flow2 calls ioresult.Right through a function value; |
| `idiomatic/readerioresult/reader.go:693` | `LeftReader` | T2 | internal/fromreader, readert.Lift | fused: function.Flow2 calls ioresult.Left through a function value; |
| `idiomatic/readerioresult/reader.go:715` | `Ask` | T2 | internal/fromreader, readert.Lift | fused: fromreader.Ask wraps reader.Ask with FromReader at run time; this literal captures nothing |
| `idiomatic/readerioresult/reader.go:734` | `MonadFlap` | T2 | internal/functor | fused: functor.MonadFlap builds a flap closure and passes MonadMap as a function value |
| `idiomatic/readerioresult/reader.go:764` | `Local` | T2 | readert / reader.Local | fused: reader.Local goes through Bind1st and Flow2 as function values |
| `idiomatic/readerioresult/reader.go:892` | `ReadIOResult` | T2 | package operations | fused: function.Flow2 of ioresult.Chain and Read builds a Bind2nd closure per call |

## idiomatic/readerresult

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `idiomatic/readerresult/array.go:124` | `sequenceArray` | T1-core | - | fused: the Ap fold costs a Map and an Ap closure and append growth per element |
| `idiomatic/readerresult/bind.go:96` | `Bind` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind builds Flip, Flow2 and Map closures per run |
| `idiomatic/readerresult/bind.go:119` | `Let` | T2 | internal/chain, internal/functor, internal/apply | fused: functor.Let passes Map as a function value and adds a closure layer |
| `idiomatic/readerresult/bind.go:198` | `ApS` | T2 | internal/chain, internal/functor, internal/apply | fused: apply.ApS builds Flip, Flow2, Map and Ap closures; ma runs first and |
| `idiomatic/readerresult/bind.go:402` | `BindReaderK` | T2 | internal/chain, internal/functor, internal/apply | fused: fromreader.BindReaderK composes f with FromReader and goes through chain.Bind |
| `idiomatic/readerresult/bind.go:419` | `BindEitherK` | T2 | internal/chain, internal/functor, internal/apply | fused: fromeither.BindEitherK composes f with FromEither and goes through chain.Bind |
| `idiomatic/readerresult/bind.go:473` | `BindResultK` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind builds Flip, Flow2 and Map closures and a FromResult closure per run |
| `idiomatic/readerresult/bind.go:522` | `BindToReader` | T2 | internal/chain, internal/functor, internal/apply | fused: function.Flow2 of FromReader and BindTo costs a FromReader and a Map closure per call |
| `idiomatic/readerresult/bind.go:535` | `BindToEither` | T2 | internal/chain, internal/functor, internal/apply | fused: function.Flow2 of FromEither and BindTo costs a FromEither and a Map closure per call |
| `idiomatic/readerresult/bind.go:579` | `BindToResult` | T2 | internal/chain, internal/functor, internal/apply | fused: BindTo over FromResult costs a FromResult and a Map closure per call |
| `idiomatic/readerresult/bind.go:636` | `ApReaderS` | T2 | internal/chain, internal/functor, internal/apply | fused: ApS over FromReader costs an extra FromReader closure |
| `idiomatic/readerresult/bind.go:653` | `ApResultS` | T2 | internal/chain, internal/functor, internal/apply | fused: ApS over FromResult costs an extra FromResult closure per call |
| `idiomatic/readerresult/bind.go:714` | `ApEitherS` | T2 | internal/chain, internal/functor, internal/apply | fused: ApS over FromEither costs an extra FromEither closure |
| `idiomatic/readerresult/bracket.go:29` | `Bracket` | T2 | internal/bracket / package Chain | direct closure: the result.Chain/ChainTo form allocates per call |
| `idiomatic/readerresult/bracket.go:55` | `WithResource` | T2 | internal/bracket / package Chain | direct closure: the F.Bind13of3(Bracket) form allocates per call |
| `idiomatic/readerresult/left.go:44` | `MonadChainFirstLeft` | T2 | internal/eithert | direct closure: delegating to result.ChainFirstLeft allocates per call |
| `idiomatic/readerresult/profunctor.go:46` | `ProMap` | T2 | readert / reader.Local | direct closure: delegating to result.Map allocates per call |
| `idiomatic/readerresult/reader.go:34` | `FromEither` | T2 | internal/fromeither | fused: unwrapping eagerly captures the value and the error instead of the wider Result |
| `idiomatic/readerresult/reader.go:121` | `MonadMap` | T1-core | - | direct closure: delegating to result.Map allocates per call |
| `idiomatic/readerresult/reader.go:139` | `Map` | T1-core | - | direct closure: delegating to result.Map allocates per call |
| `idiomatic/readerresult/reader.go:293` | `GetOrElse` | T2 | internal/eithert | fused: Fold with reader.Of builds a constant reader per successful run |
| `idiomatic/readerresult/reader.go:365` | `Ask` | T2 | internal/fromreader, readert.Lift | fused: fromreader.Ask wraps reader.Ask with FromReader at run time; this literal captures nothing |
| `idiomatic/readerresult/reader.go:482` | `Flatten` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadChain with function.Identity calls an instantiated generic function value |
| `idiomatic/readerresult/reader.go:571` | `MonadFlap` | T2 | internal/functor | fused: functor.MonadFlap builds a flap closure and passes MonadMap as a function value |
| `idiomatic/readerresult/sequence.go:38` | `SequenceT1` | T2 | package operations | fused: apply.SequenceT1 passes Map and the tuple constructor as function values |
| `idiomatic/readerresult/sequence.go:63` | `SequenceT2` | T2 | package operations | fused: apply.SequenceT2 builds curried Map and Ap closures; the readers run |
| `idiomatic/readerresult/sequence.go:94` | `SequenceT3` | T2 | package operations | fused: apply.SequenceT3 builds curried Map and Ap closures; the readers run |
| `idiomatic/readerresult/sequence.go:127` | `SequenceT4` | T2 | package operations | fused: apply.SequenceT4 builds curried Map and Ap closures; the readers run |

## idiomatic/result

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `idiomatic/result/catch.go:49` | `CatchAs` | T1 | - | fused: one closure instead of OrElse over catch.OnMatchI and catch.ErrorAs |
| `idiomatic/result/catch.go:82` | `CatchIs` | T1 | - | fused: one closure instead of OrElse over catch.OnMatchI and catch.ErrorIs |
| `idiomatic/result/catch.go:118` | `MapErrorAs` | T1 | - | fused: one closure instead of MapLeft over catch.MapAs |
| `idiomatic/result/catch.go:157` | `TapErrorAs` | T1 | - | fused: one closure instead of TapLeft over catch.OnMatchI and catch.ErrorAs |

## internal/common

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `internal/common/either_core.go:113` | `EitherMonadMap` | T1 | - | direct implementations behind either.MonadMap, either.MonadChain and so on. |
| `internal/common/iso.go:356` | `IsoTo` | T1 | - | direction of conversion is important. |
| `internal/common/iso.go:387` | `IsoFrom` | T1 | - | direction of conversion is important. |
| `internal/common/iso_format.go:24` | `String` | T1 | - | directly on Iso[S, A]. Because Go instantiates a separate copy of every |
| `internal/common/iso_go1_27.go:54` | `ComposeLens` | T1 | - | direction and then the inner lens's Get. |
| `internal/common/lens.go:952` | `lensComposeLens` | T1 | - | fused: one record of the operands shared by method values, no |
| `internal/common/lens.go:1304` | `Modify` | T1 | - | fused: uncurried setter, no endomorphism per update |
| `internal/common/lens_format.go:24` | `String` | T1 | - | directly on Lens[S, A]. Because Go instantiates a separate copy of every |
| `internal/common/optional_format.go:24` | `String` | T1 | - | directly on Optional[S, A]. Because Go instantiates a separate copy of every |
| `internal/common/prism_format.go:24` | `String` | T1 | - | directly on Prism[S, A]. Because Go instantiates a separate copy of every |
| `internal/common/prism_traversal.go:60` | `PrismAsTraversal` | T1 | - | directly with prisms rather than converting them to traversals. |

## internal/readert

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `internal/readert/reader.go:185` | `Alt` | T1 | - | direct closure instead of F.Bind13of3, which builds an extra closure per call |

## io

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `io/bind.go:63` | `Bind` | T1 | - | fused: chain.Bind composes Chain, Map and a setter closure per run |
| `io/bind.go:87` | `Let` | T1 | - | fused: functor.Let composes Map with a setter closure |
| `io/bind.go:144` | `ApS` | T1 | - | fused: apply.ApS composes Ap and Map with a flipped setter closure; |
| `io/io.go:44` | `Of` | T1 | - | fused: F.Constant as a literal, one call level less keeps Kleisli arrows that return Of inlinable |
| `io/io.go:69` | `MonadOf` | T1 | - | fused: F.Constant as a literal, one call level less keeps Kleisli arrows that return Of inlinable |
| `io/io.go:113` | `MonadMapTo` | T1 | - | fused: MonadMap with F.Constant1 costs a second closure |
| `io/io.go:153` | `MonadApSeq` | T1 | - | fused: MonadChain with F.Bind1st(MonadMap) builds two closures per run |
| `io/io.go:163` | `MonadApPar` | T1 | - | fused: one goroutine and one result slot (parallel.Run) instead of a channel per run |
| `io/io.go:238` | `MonadChainFirst` | T1 | - | fused: chain.MonadChainFirst builds a Map closure per run |
| `io/io.go:268` | `MonadApFirst` | T1 | - | fused: apply.MonadApFirst builds a Map and a curried closure per run; |
| `io/io.go:292` | `MonadApSecond` | T1 | - | fused: see MonadApFirst |
| `io/io.go:314` | `MonadChainTo` | T1 | - | fused: MonadChain with F.Constant1 costs a second closure |
| `io/io.go:362` | `MonadFlap` | T1 | - | fused: functor.MonadFlap builds a second closure |
| `io/rand.go:30` | `IntN` | T1 | - | direct closure: MonadMap(Of(n), rand.IntN) allocates two closures |
| `io/traverse.go:211` | `sequenceArray` | T1 | - | fused: the Ap fold costs a Map and an Ap closure, a goroutine slot and append growth per element |
| `io/traverse.go:219` | `sequenceArraySeq` | T1 | - | fused: the ApSeq fold costs a Map and an Ap closure and append growth per element |

## ioeither

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `ioeither/ap.go:25` | `MonadApFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: apply.MonadApFirst builds a Map and a curried closure per run; |
| `ioeither/ap.go:52` | `MonadApSecond` | T2 | internal/chain, internal/apply, internal/functor | fused: see MonadApFirst |
| `ioeither/bind.go:82` | `Bind` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind composes Chain, Map and a setter closure per run |
| `ioeither/bind.go:105` | `Let` | T2 | internal/chain, internal/functor, internal/apply | fused: functor.Let composes Map with a setter closure |
| `ioeither/bind.go:170` | `ApS` | T2 | internal/chain, internal/functor, internal/apply | fused: apply.ApS composes Ap and Map with a flipped setter closure; |
| `ioeither/ioeither.go:47` | `Left` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `ioeither/ioeither.go:53` | `Right` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `ioeither/ioeither.go:60` | `Of` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `ioeither/ioeither.go:66` | `MonadOf` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `ioeither/ioeither.go:72` | `LeftIO` | T2 | internal/fromio | fused: eithert.LeftF passes an instantiated generic function value to io.MonadMap |
| `ioeither/ioeither.go:80` | `RightIO` | T2 | internal/fromio | fused: eithert.RightF passes an instantiated generic function value to io.MonadMap |
| `ioeither/ioeither.go:92` | `FromOption` | T2 | internal/fromeither | fused: fromeither.FromOption composes with F.Flow2; the option is |
| `ioeither/ioeither.go:112` | `monadChainOptionK` | T2 | internal/fromeither | fused: fromeither.ChainOptionK layers F.Flow2, F.Bind1st and F.Bind2nd closures |
| `ioeither/ioeither.go:120` | `MonadChainIOK` | T2 | internal/fromio | fused: fromio.MonadChainIOK composes f with FromIO per run |
| `ioeither/ioeither.go:153` | `MonadMap` | T1-core | - | direct closure: the eithert/io composition allocates per call and per run |
| `ioeither/ioeither.go:168` | `MonadMapTo` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadMap with F.Constant1 costs a second closure |
| `ioeither/ioeither.go:183` | `MonadChain` | T1-core | - | direct closure: the eithert/io composition allocates per call and per run |
| `ioeither/ioeither.go:202` | `MonadChainEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainEitherK composes f with FromEither per run |
| `ioeither/ioeither.go:230` | `MonadApPar` | T1-core | - | fused: eithert.MonadAp over io.MonadApPar adds a Map closure and a curried |
| `ioeither/ioeither.go:247` | `MonadApSeq` | T1-core | - | fused: eithert.MonadAp over io.MonadApSeq adds a Map closure and a curried |
| `ioeither/ioeither.go:264` | `Flatten` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadChain with function.Identity costs an instantiated generic function value |
| `ioeither/ioeither.go:292` | `Memoize` | T2 | package operations | fused: same sync.Once scheme as io.Memoize, small enough to inline, with |
| `ioeither/ioeither.go:309` | `MonadMapLeft` | T2 | internal/eithert | fused: eithert.MonadMapLeft goes through functor.MonadMap and io.MonadMap |
| `ioeither/ioeither.go:324` | `MonadBiMap` | T2 | internal/eithert | fused: eithert.MonadBiMap builds an either.BiMap closure |
| `ioeither/ioeither.go:346` | `GetOrElse` | T2 | internal/eithert | direct closure: the eithert/io composition allocates per call and per run |
| `ioeither/ioeither.go:361` | `GetOrElseOf` | T2 | internal/eithert | fused: eithert.GetOrElseOf composes onLeft with io.Of and binds io.MonadChain |
| `ioeither/ioeither.go:376` | `MonadChainTo` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadChain with F.Constant1 costs a second closure |
| `ioeither/ioeither.go:406` | `MonadChainFirst` | T2 | internal/chain, internal/apply, internal/functor | direct closure: chain.MonadChainFirst allocates per run |
| `ioeither/ioeither.go:441` | `MonadChainFirstEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainFirstEitherK builds Flow2, Chain and Map closures per run |
| `ioeither/ioeither.go:456` | `MonadChainFirstIOK` | T2 | internal/fromio | fused: fromio.MonadChainFirstIOK builds Flow2, Chain and Map closures per run |
| `ioeither/ioeither.go:496` | `MonadFold` | T2 | internal/eithert | direct closure: the eithert/io composition allocates per call and per run |
| `ioeither/ioeither.go:525` | `Swap` | T2 | internal/eithert | fused: MonadFold over Right and Left passes instantiated generic function values |
| `ioeither/ioeither.go:543` | `MonadAlt` | T2 | internal/eithert | direct closure: the eithert/io composition allocates per call and per run |
| `ioeither/ioeither.go:562` | `MonadFlap` | T2 | internal/functor | fused: functor.MonadFlap builds a second closure |
| `ioeither/ioeither.go:577` | `ToIOOption` | T2 | internal/eithert | fused: G.ToIOOption passes an instantiated generic function value to io.MonadMap |
| `ioeither/ioeither.go:622` | `MonadChainLeft` | T2 | internal/eithert | direct closure: the eithert/io composition allocates per call and per run |
| `ioeither/ioeither.go:696` | `MonadChainFirstLeft` | T2 | internal/eithert | fused: eithert.MonadChainFirstLeft builds Fold, Flow2 and Constant1 closures per run; |
| `ioeither/traverse.go:197` | `sequenceArrayPar` | T1-core | - | fused: the Ap fold costs a Map and an Ap closure, a goroutine slot and append growth per element |
| `ioeither/traverse.go:206` | `sequenceArraySeq` | T1-core | - | fused: the ApSeq fold costs a Map and an Ap closure and append growth per element |
| `ioeither/traverse.go:284` | `sequenceRecordPar` | T1-core | - | fused: the Ap fold costs a Map and an Ap closure, a goroutine slot and map growth per entry |
| `ioeither/traverse.go:298` | `sequenceRecordSeq` | T1-core | - | fused: the ApSeq fold costs a Map and an Ap closure and map growth per entry |

## ioeither/generic

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `ioeither/generic/ioeither.go:264` | `Delay` | T2 | package operations | direct closure: delegating to IO.Delay allocates more per call |
| `ioeither/generic/ioeither.go:277` | `After` | T2 | package operations | direct closure: delegating to IO.After allocates more per call |

## iooption

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `iooption/array.go:77` | `sequenceArray` | T1-core | - | fused: io.TraverseArray followed by io.Map(option.SequenceArray) costs an extra |
| `iooption/bind.go:77` | `Bind` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind builds a Map and a setter closure per run |
| `iooption/bind.go:98` | `Let` | T2 | internal/chain, internal/functor, internal/apply | fused: functor.Let builds a Map over a composed closure |
| `iooption/bind.go:168` | `ApS` | T2 | internal/chain, internal/functor, internal/apply | fused: apply.ApS maps to a curried setter and runs Ap on top, two closures per run |
| `iooption/iooption.go:29` | `Of` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `iooption/iooption.go:34` | `Some` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `iooption/iooption.go:39` | `None` | T1-core | - | fused: optiont.None goes through the io.Of dictionary |
| `iooption/iooption.go:44` | `MonadOf` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `iooption/iooption.go:53` | `ChainOptionK` | T2 | internal/fromeither | fused: optiont.ChainOptionK builds a Fold and a Flow2 closure and an io.Of per run |
| `iooption/iooption.go:66` | `MonadChainIOK` | T2 | internal/fromio | fused: fromio.MonadChainIOK composes FromIO with f, one closure per run |
| `iooption/iooption.go:83` | `FromIO` | T2 | internal/fromio | fused: optiont.OfF goes through the io.MonadMap dictionary |
| `iooption/iooption.go:88` | `MonadMap` | T1-core | - | fused: optiont.MonadMap builds an option.Map closure on top of io.MonadMap |
| `iooption/iooption.go:99` | `MonadChain` | T1-core | - | fused: optiont.MonadChain builds a Fold closure and an io.Of per None |
| `iooption/iooption.go:117` | `MonadAp` | T1-core | - | fused: optiont.MonadAp maps mab to a curried option.Ap first, one extra closure per run |
| `iooption/iooption.go:131` | `ApSeq` | T1-core | - | fused: optiont.Ap over io.ApSeq maps mab to a curried option.Ap, one extra closure per run |
| `iooption/iooption.go:174` | `Fold` | T2 | internal/optiont | fused: optiont.MatchE builds an option.Fold closure on top of io.Chain |
| `iooption/iooption.go:202` | `MonadAlt` | T2 | internal/optiont | fused: optiont.MonadAlt builds a Fold, a Flow2 and an io.Of closure per run |
| `iooption/iooption.go:220` | `MonadChainFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: chain.MonadChainFirst builds a MonadMap and a constant closure per run |
| `iooption/iooption.go:243` | `MonadChainFirstIOK` | T2 | internal/fromio | fused: fromio.MonadChainFirstIOK builds FromIO, MonadMap and constant closures per run |

## ioref

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `ioref/ioref.go:81` | `Write` | T2 | package operations | direct closure: Modify(Constant1(a)) allocates per call |
| `ioref/ioref.go:156` | `Modify` | T2 | package operations | fused: ModifyIOK(Flow2(f, io.Of)) builds an io.Of closure per run |
| `ioref/ioref.go:208` | `ModifyIOK` | T2 | package operations | fused: deriving it from ModifyIOKWithResult allocates per call |
| `ioref/ioref.go:258` | `ModifyReaderIOK` | T2 | internal/fromreader, readert.Lift | fused: deriving it from ModifyReaderIOKWithResult allocates per call |
| `ioref/ioref.go:301` | `ModifyWithResult` | T2 | package operations | fused: ModifyIOKWithResult(Flow2(f, io.Of)) builds an io.Of closure per run |
| `ioref/ioref.go:417` | `ModifyReaderIOKWithResult` | T2 | package operations | fused: deriving it from ModifyIOKWithResult allocates per call |

## ioresult

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `ioresult/ioeither.go:36` | `Left` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `ioresult/ioeither.go:41` | `Right` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `ioresult/ioeither.go:46` | `Of` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `ioresult/ioeither.go:51` | `MonadOf` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |

## lazy

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `lazy/lazy.go:34` | `Of` | T1 | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `lazy/lazy.go:64` | `MonadOf` | T1 | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |

## logging

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `logging/logger.go:64` | `LoggingCallbacks` | T2 | package operations | direct cases: delegating to LoggingCallbacks(...) again allocates the variadic slice |

## number

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `number/monoid.go:24` | `MonoidSum` | T1 | - | direct: one method call per Concat instead of a method value over SemigroupSum |
| `number/monoid.go:30` | `MonoidProduct` | T1 | - | direct: one method call per Concat instead of a method value over SemigroupProduct |
| `number/semigroup.go:49` | `SemigroupSum` | T1 | - | direct: one method call per Concat instead of a Concat closure over Sum |
| `number/semigroup.go:82` | `SemigroupProduct` | T1 | - | direct: one method call per Concat instead of a Concat closure over Prod |

## optics/iso

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `optics/iso/iso.go:235` | `To` | T2 | package operations | direction of conversion is important. |
| `optics/iso/iso.go:266` | `From` | T2 | package operations | direction of conversion is important. |
| `optics/iso/types.go:31` | `|` | T2 | package operations | directly. |

## optics/lens/array/generic

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `optics/lens/array/generic/head.go:29` | `AtHead` | T2 | package operations | direct setter: the curried Fold/UpdateAt/GetOrElse form allocates several closures per Set |

## optics/prism

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `optics/prism/prisms.go:218` | `ParseDate` | T2 | package operations | direct closure over getFromEither: currying time.Parse adds a layer per call |
| `optics/prism/traversal.go:60` | `AsTraversal` | T2 | package operations | directly with prisms rather than converting them to traversals. |

## option

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `option/array.go:109` | `SequenceArrayG` | T1 | - | fused: one pass into a pre-sized slice without an Identity Kleisli closure; |
| `option/bind.go:55` | `Bind` | T1 | - | fused: chain.Bind composes Chain, Map and a flipped setter closure per run |
| `option/bind.go:85` | `Let` | T1 | - | fused: functor.Let composes Map with a setter closure |
| `option/bind.go:145` | `ApS` | T1 | - | fused: apply.ApS composes Ap and Map with a flipped setter closure |
| `option/option.go:35` | `FromPredicate` | T1 | - | fused: direct closure instead of F.Bind2nd over a helper |
| `option/option.go:167` | `Ap` | T1 | - | fused: one closure (no Constant1 branch), so calls through the operator inline |
| `option/option.go:285` | `Fold` | T1 | - | fused: common.OptionFold builds the operator with F.Bind23of3 |
| `option/option.go:301` | `MonadGetOrElse` | T1 | - | fused: no Fold with an Identity callback |
| `option/option.go:333` | `MonadChain` | T1 | - | fused: no Fold with a None callback |
| `option/option.go:376` | `ChainTo` | T1 | - | fused: one closure (no Constant1 branch), so calls through the operator inline |
| `option/option.go:393` | `MonadChainFirst` | T1 | - | fused: chain.MonadChainFirst composes MonadChain and MonadMap with a closure per run |
| `option/option.go:428` | `Flatten` | T1 | - | fused: no MonadChain with an Identity callback |
| `option/option.go:445` | `MonadAlt` | T1 | - | fused: no Fold with an Of callback |
| `option/record.go:24` | `traverseRecordWithIndex` | T1 | - | fused: internal/record.TraverseWithIndex folds Of, Map and Ap, a curried |

## pair

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `pair/pair.go:297` | `MonadChainHead` | T1 | - | direct: the Swap/MonadChainTail/Flow2 composition builds a closure per call |
| `pair/pair.go:575` | `Merge` | T1 | - | fused: Paired(Uncurry2(Flip(f))) builds three closures |

## reader

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `reader/array.go:412` | `sequenceArray` | T1 | - | fused: the Ap fold costs a Map and an Ap closure and append growth per element |
| `reader/bind.go:86` | `Bind` | T1 | - | fused: chain.Bind composes Chain, Map and a setter closure per run |
| `reader/bind.go:119` | `Let` | T1 | - | fused: functor.Let composes Map with a setter closure |
| `reader/bind.go:199` | `ApS` | T1 | - | fused: apply.ApS composes Ap and Map with a flipped setter closure; |
| `reader/reader.go:265` | `Of` | T1 | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `reader/reader.go:597` | `MonadFlap` | T1 | - | fused: functor.MonadFlap builds a second closure |

## readereither

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `readereither/array.go:145` | `sequenceArray` | T1-core | - | fused: the Ap fold costs a Map and an Ap closure and append growth per element |
| `readereither/bind.go:91` | `Bind` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind composes Chain, Map and a setter closure per run |
| `readereither/bind.go:158` | `Let` | T2 | internal/chain, internal/functor, internal/apply | fused: functor.Let composes Map with a setter closure |
| `readereither/bind.go:231` | `ApS` | T2 | internal/chain, internal/functor, internal/apply | fused: apply.ApS composes Ap and Map with a flipped setter closure; |
| `readereither/reader.go:69` | `Left` | T1-core | - | fused: capture only l, not the wider Either, so an escaping closure stays small |
| `readereither/reader.go:74` | `Right` | T1-core | - | fused: capture only r, not the wider Either, so an escaping closure stays small |
| `readereither/reader.go:128` | `MonadChain` | T1-core | - | fused: either.MonadChain would need a closure over the environment per run |
| `readereither/reader.go:146` | `MonadChainReaderK` | T2 | internal/fromreader, readert.Lift | fused: FromReader would build a closure per run |
| `readereither/reader.go:164` | `Of` | T1-core | - | fused: capture only a, not the wider Either, so an escaping closure stays small |
| `readereither/reader.go:175` | `Ap` | T1-core | - | fused: readert.Ap applies fa to the environment before fab, kept here |
| `readereither/reader.go:189` | `Fold` | T2 | internal/eithert | fused: eithert.MatchE builds an either.Fold closure and a reader.Chain |
| `readereither/reader.go:198` | `GetOrElse` | T2 | internal/eithert | fused: eithert.GetOrElse builds an either.Fold closure and a reader.Of per value |
| `readereither/reader.go:212` | `OrLeft` | T2 | internal/fromeither | fused: eithert.OrLeft builds an either.Fold closure and reader.Map/Of per value |
| `readereither/reader.go:234` | `MonadChainEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainEitherK lifts every result with FromEither |
| `readereither/reader.go:337` | `MonadFlap` | T2 | internal/functor | fused: functor.MonadFlap builds a second closure |
| `readereither/reader.go:429` | `MonadChainLeft` | T2 | internal/eithert | fused: either.Fold builds two closures per run |
| `readereither/reader.go:516` | `MonadChainFirstLeft` | T2 | internal/eithert | fused: eithert.MonadChainFirstLeft builds Fold, Map and Of closures per run |
| `readereither/reader.go:581` | `MonadAlt` | T2 | internal/eithert | fused: eithert.MonadAlt builds an either.Fold closure and a reader.Of per value |
| `readereither/reader.go:597` | `MonadChainFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: either.MonadChainFirst would need a closure over the environment per run |
| `readereither/reader.go:620` | `MonadChainFirstEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainFirstEitherK builds a Map and a FromEither per run |

## readerio

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `readerio/ap.go:24` | `MonadApFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: apply.MonadApFirst builds a Map and a curried closure per run; |
| `readerio/ap.go:40` | `MonadApSecond` | T2 | internal/chain, internal/apply, internal/functor | fused: see MonadApFirst |
| `readerio/array.go:146` | `sequenceArray` | T1-core | - | fused: the Ap fold costs a Map and an Ap closure, a goroutine slot and append growth per element |
| `readerio/bind.go:90` | `Bind` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind composes Chain, Map and a setter closure per run |
| `readerio/bind.go:107` | `Let` | T2 | internal/chain, internal/functor, internal/apply | fused: functor.Let composes Map with a setter closure |
| `readerio/bind.go:179` | `ApS` | T2 | internal/chain, internal/functor, internal/apply | fused: apply.ApS composes Ap and Map with a flipped setter closure; |
| `readerio/reader.go:230` | `MonadMapTo` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadMap with reader.Of costs a second closure |
| `readerio/reader.go:325` | `MonadChain` | T1-core | - | direct closure: delegating through readert/generic layers allocates when instantiated from other gen |
| `readerio/reader.go:358` | `MonadChainFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: chain.MonadChainFirst builds a Map closure per run |
| `readerio/reader.go:715` | `MonadChainIOK` | T2 | internal/fromio | direct closure: the fromio composition allocates an extra layer per call |
| `readerio/reader.go:747` | `MonadChainFirstIOK` | T2 | internal/fromio | direct closure: the fromio composition allocates an extra layer per call |
| `readerio/reader.go:961` | `Flatten` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadChain with function.Identity calls the identity through a function value |
| `readerio/reader.go:990` | `MonadFlap` | T2 | internal/functor | fused: functor.MonadFlap builds a second closure |
| `readerio/reader.go:1048` | `MonadChainReaderK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK builds a FromReader closure per run |
| `readerio/reader.go:1108` | `MonadChainFirstReaderK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK builds a FromReader closure per run |
| `readerio/reader.go:1292` | `Delay` | T2 | package operations | fused: reader.Map with io.Delay costs an operator closure and an indirect call |

## readerioeither

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `readerioeither/bind.go:98` | `Bind` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind composes Chain, Map and a setter closure per run |
| `readerioeither/bind.go:126` | `Let` | T2 | internal/chain, internal/functor, internal/apply | fused: functor.Let composes Map with a setter closure |
| `readerioeither/bind.go:238` | `ApS` | T2 | internal/chain, internal/functor, internal/apply | fused: apply.ApS composes Ap and Map with a flipped setter closure; |
| `readerioeither/flip.go:85` | `SequenceReaderIO` | T2 | internal/fromreader, readert.Lift | direct closures: readert.SequenceReader with ioeither.ChainIOK builds several operators per call; |
| `readerioeither/flip.go:115` | `SequenceReaderEither` | T2 | internal/fromreader, readert.Lift | direct closures: readert.SequenceReader with ioeither.ChainEitherK builds several operators per call |
| `readerioeither/reader.go:105` | `MonadMap` | T1-core | - | fused: fa is applied to the environment eagerly, like eithert.MonadMap over |
| `readerioeither/reader.go:128` | `MonadMapTo` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadMap with function.Constant1 costs a second closure |
| `readerioeither/reader.go:148` | `MonadChain` | T1-core | - | fused: IOE.MonadChain would need a closure capturing r per reader application; |
| `readerioeither/reader.go:168` | `MonadChainFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: chain.MonadChainFirst builds a Map closure per run |
| `readerioeither/reader.go:217` | `MonadChainEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainEitherK composes f with FromEither per run |
| `readerioeither/reader.go:238` | `MonadChainFirstEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainFirstEitherK builds Flow2, Chain and Map closures per run |
| `readerioeither/reader.go:308` | `MonadChainReaderK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK builds a FromReader closure per run; |
| `readerioeither/reader.go:355` | `MonadChainFirstReaderK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK builds FromReader and Map closures per run |
| `readerioeither/reader.go:448` | `MonadChainReaderIOK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK builds a FromReaderIO closure per run; |
| `readerioeither/reader.go:509` | `MonadChainFirstReaderIOK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK builds FromReaderIO and Map closures per run |
| `readerioeither/reader.go:617` | `MonadChainReaderEitherK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK builds a FromReaderEither closure per run; |
| `readerioeither/reader.go:663` | `MonadChainFirstReaderEitherK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK builds FromReaderEither and Map closures per run |
| `readerioeither/reader.go:768` | `monadChainReaderOptionK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.ChainReaderK over FromReaderOption builds Flow2 closures per run; |
| `readerioeither/reader.go:816` | `monadChainFirstReaderOptionK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.ChainFirstReaderK over FromReaderOption builds Flow2 and Map closures per run |
| `readerioeither/reader.go:863` | `MonadChainIOEitherK` | T2 | internal/fromioeither | fused: fromioeither.MonadChainIOEitherK composes f with FromIOEither per run |
| `readerioeither/reader.go:885` | `MonadChainFirstIOEitherK` | T2 | internal/fromioeither | fused: fromioeither.MonadChainFirstIOEitherK builds Flow2, Chain and Map closures per run |
| `readerioeither/reader.go:1005` | `MonadChainIOK` | T2 | internal/fromio | fused: fromio.MonadChainIOK composes f with FromIO per run |
| `readerioeither/reader.go:1026` | `MonadChainFirstIOK` | T2 | internal/fromio | fused: fromio.MonadChainFirstIOK builds Flow2, Chain and Map closures per run |
| `readerioeither/reader.go:1103` | `monadChainOptionK` | T2 | internal/fromeither | fused: fromeither.ChainOptionK layers F.Flow2, F.Bind1st and F.Bind2nd closures |
| `readerioeither/reader.go:1200` | `Right` | T1-core | - | fused: FromEither with the Either built inside the IO keeps the inline |
| `readerioeither/reader.go:1211` | `Left` | T1-core | - | fused: as in Right |
| `readerioeither/reader.go:1226` | `Of` | T1-core | - | fused: as in Right |
| `readerioeither/reader.go:1235` | `Flatten` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadChain with function.Identity calls the identity through a function value |
| `readerioeither/reader.go:1258` | `FlattenIO` | T2 | internal/fromio | fused: MonadChainIOK with function.Identity calls the identity through a function value |
| `readerioeither/reader.go:1300` | `FromEither` | T2 | internal/fromeither | fused: nested literal closures inline at the call site, so the IO does |
| `readerioeither/reader.go:1387` | `FromOption` | T2 | internal/fromeither | fused: fromeither.FromOption composes with F.Flow2; the option is |
| `readerioeither/reader.go:1415` | `MonadFold` | T2 | internal/eithert | fused: eithert.FoldE over readerio.MonadChain builds an either.Fold closure; |
| `readerioeither/reader.go:1441` | `monadGetOrElse` | T2 | internal/eithert | fused: eithert.GetOrElse binds readerio.MonadChain and readerio.Of through an either.Fold closure |
| `readerioeither/reader.go:1467` | `monadOrLeft` | T2 | internal/fromeither | fused: eithert.OrLeft builds Fold, Flow2 and Bind2nd closures |
| `readerioeither/reader.go:1487` | `MonadBiMap` | T2 | internal/eithert | fused: eithert.MonadBiMap builds an either.BiMap closure |
| `readerioeither/reader.go:1534` | `MonadAlt` | T2 | internal/eithert | fused: eithert.MonadAlt builds Fold, Ignore1of1 and Flow2 closures; |
| `readerioeither/reader.go:1572` | `MonadFlap` | T2 | internal/functor | fused: functor.MonadFlap builds a second closure |
| `readerioeither/reader.go:1762` | `MonadChainLeft` | T2 | internal/eithert | fused: readert.MonadChain over IOE.MonadChainLeft builds a closure capturing r per reader applicatio |
| `readerioeither/reader.go:1839` | `MonadChainFirstLeft` | T2 | internal/eithert | fused: eithert.MonadChainFirstLeft builds Fold, Flow2 and Constant1 closures per run; |
| `readerioeither/reader.go:1880` | `ChainFirstLeftIOK` | T2 | internal/fromio | fused: ChainFirstLeft over function.Flow2(f, FromIO) builds a FromIO reader per run |
| `readerioeither/reader.go:1905` | `Delay` | T2 | package operations | fused: function.Bind2nd over function.Flow2 and io.Delay costs two closures and indirect calls; |
| `readerioeither/rec.go:231` | `TailRec` | T1-core | - | direct loop: delegating to readerio.TailRec with a Map per step allocates per step |
| `readerioeither/traverse.go:271` | `sequenceArray` | T1-core | - | fused: the Ap fold costs a Map and an Ap closure, a goroutine slot and append growth per element |

## readeriooption

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `readeriooption/array.go:99` | `sequenceArray` | T1-core | - | fused: the Ap fold costs a Map and an Ap closure and a goroutine slot per element |
| `readeriooption/bind.go:91` | `Bind` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind composes Chain, Map and a setter closure per run; |
| `readeriooption/bind.go:116` | `Let` | T2 | internal/chain, internal/functor, internal/apply | fused: functor.Let composes Map with a setter closure |
| `readeriooption/bind.go:191` | `ApS` | T2 | internal/chain, internal/functor, internal/apply | fused: apply.ApS composes Ap and Map with a flipped setter closure; fs gets the |
| `readeriooption/reader.go:32` | `FromOption` | T2 | internal/fromeither | fused: nested literal closures inline at the call site, so Some/None/Of do not escape |
| `readeriooption/reader.go:43` | `Some` | T1-core | - | fused: FromOption(O.Some(r)) with the option built inside the IO, which |
| `readeriooption/reader.go:63` | `SomeReader` | T2 | package operations | fused: function.Flow2 calls iooption.Some through a function value; r is applied with the environmen |
| `readeriooption/reader.go:79` | `MonadMap` | T1-core | - | direct closure: the transformer form (optiont + readerio) allocates more per call |
| `readeriooption/reader.go:116` | `MonadChain` | T1-core | - | direct closure: the transformer form (optiont + readerio) allocates more per call |
| `readeriooption/reader.go:155` | `Of` | T1-core | - | fused: same body as Some, one inline level less |
| `readeriooption/reader.go:180` | `MonadAp` | T1-core | - | fused: io.MonadAp over a mapped fab costs an extra closure per run; fab gets the |
| `readeriooption/reader.go:226` | `Fold` | T2 | internal/optiont | fused: optiont.MatchE builds an option.Fold and a lazy closure on top of reader.Chain |
| `readeriooption/reader.go:253` | `MonadFold` | T2 | internal/optiont | fused: optiont.MonadMatchE builds an option.Fold and a lazy closure on top of readerio.MonadChain |
| `readeriooption/reader.go:276` | `GetOrElse` | T2 | internal/optiont | fused: optiont.GetOrElse builds an option.Fold, a lazy and a reader.Of closure per run |
| `readeriooption/reader.go:298` | `Ask` | T2 | internal/fromreader, readert.Lift | fused: fromreader.Ask goes through FromReader with function.Identity |
| `readeriooption/reader.go:330` | `MonadChainOptionK` | T2 | internal/fromeither | direct closure: the fromoption form lifts every result through FromOption and allocates per call |
| `readeriooption/reader.go:370` | `Flatten` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadChain with function.Identity calls the identity through a function value |
| `readeriooption/reader.go:423` | `MonadFlap` | T2 | internal/functor | fused: functor.MonadFlap builds a second closure on top of MonadMap |
| `readeriooption/reader.go:454` | `MonadAlt` | T2 | internal/optiont | direct closure: the transformer form (optiont + readerio) allocates more per call |

## readerioresult

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `readerioresult/reader.go:625` | `Right` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `readerioresult/reader.go:635` | `Left` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `readerioresult/reader.go:654` | `Of` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |

## readeroption

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `readeroption/array.go:127` | `sequenceArray` | T1-core | - | fused: the Ap fold costs a Map and an Ap closure and append growth per element |
| `readeroption/bind.go:90` | `Bind` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind composes Chain, Map and a setter closure per run |
| `readeroption/bind.go:111` | `Let` | T2 | internal/chain, internal/functor, internal/apply | fused: functor.Let composes Map with a setter closure |
| `readeroption/bind.go:183` | `ApS` | T2 | internal/chain, internal/functor, internal/apply | fused: apply.ApS composes Ap and Map with a flipped setter closure; |
| `readeroption/reader.go:39` | `Some` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `readeroption/reader.go:104` | `MonadChain` | T1-core | - | fused: option.MonadChain would need a closure over the environment per run |
| `readeroption/reader.go:141` | `Of` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `readeroption/reader.go:155` | `None` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `readeroption/reader.go:175` | `Ap` | T1-core | - | fused: readert.Ap applies fa to the environment before fab, kept here |
| `readeroption/reader.go:233` | `MonadFold` | T2 | internal/optiont | fused: optiont.MonadMatchE builds an option.Fold closure and a reader.Chain |
| `readeroption/reader.go:253` | `GetOrElse` | T2 | internal/optiont | fused: optiont.GetOrElse builds an option.Fold closure and a reader.Of per value |
| `readeroption/reader.go:450` | `MonadFlap` | T2 | internal/functor | fused: functor.MonadFlap builds a second closure |
| `readeroption/reader.go:482` | `MonadAlt` | T2 | internal/optiont | fused: optiont.MonadAlt builds an option.Fold closure and a reader.Of per value |

## readerreaderioeither

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `readerreaderioeither/bind.go:107` | `Bind` | T2 | internal/chain, internal/functor, internal/apply | fused: chain.Bind composes Chain, Map and a setter closure per run; |
| `readerreaderioeither/bind.go:151` | `Let` | T2 | internal/chain, internal/functor, internal/apply | fused: functor.Let composes Map with a setter closure |
| `readerreaderioeither/bind.go:223` | `ApS` | T2 | internal/chain, internal/functor, internal/apply | fused: apply.ApS composes Ap and Map with a flipped setter closure; like Ap, fa gets the |
| `readerreaderioeither/flip.go:183` | `SequenceReaderIO` | T2 | internal/fromreader, readert.Lift | direct closures: readert.SequenceReader with ChainIOK allocates more per run |
| `readerreaderioeither/reader.go:46` | `FromReaderIOEither` | T2 | internal/fromreader, readert.Lift | fused: reader.MonadMap with RIOE.FromIOEither calls the lift through a function value; |
| `readerreaderioeither/reader.go:67` | `RightReaderIO` | T2 | internal/fromreader, readert.Lift | fused: reader.MonadMap with RIOE.RightIO calls the lift through a function value; |
| `readerreaderioeither/reader.go:81` | `LeftReaderIO` | T2 | internal/fromreader, readert.Lift | fused: reader.MonadMap with RIOE.LeftIO calls the lift through a function value; |
| `readerreaderioeither/reader.go:96` | `MonadMap` | T1-core, delegate one layer down | - | fused: reader.MonadMap with RIOE.Map builds an operator closure per call; |
| `readerreaderioeither/reader.go:123` | `MonadMapTo` | T2 | internal/chain, internal/apply, internal/functor | fused: reader.MonadMap with RIOE.MapTo builds an operator closure per call |
| `readerreaderioeither/reader.go:146` | `MonadChain` | T1-core, delegate one layer down | - | fused: readert.MonadChain over RIOE.MonadChain builds a Kleisli closure per environment |
| `readerreaderioeither/reader.go:170` | `MonadChainFirst` | T2 | internal/chain, internal/apply, internal/functor | fused: readert.MonadChainFirst over RIOE.MonadChainFirst builds a Kleisli, a Map and a |
| `readerreaderioeither/reader.go:204` | `MonadChainEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainEitherK lifts every result through FromEither, three closures per run |
| `readerreaderioeither/reader.go:227` | `MonadChainFirstEitherK` | T2 | internal/fromeither | fused: fromeither.MonadChainFirstEitherK lifts through FromEither and maps back, several closures pe |
| `readerreaderioeither/reader.go:264` | `MonadChainReaderK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK lifts every result through FromReader, several closures per run; |
| `readerreaderioeither/reader.go:296` | `MonadChainFirstReaderK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK lifts through FromReader and ChainFirst, several closures p |
| `readerreaderioeither/reader.go:341` | `MonadChainReaderIOK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK lifts every result through FromReaderIO, several closures per ru |
| `readerreaderioeither/reader.go:373` | `MonadChainFirstReaderIOK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK lifts through FromReaderIO and ChainFirst, several closures |
| `readerreaderioeither/reader.go:418` | `MonadChainReaderEitherK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainReaderK lifts every result through FromReaderEither, several closures pe |
| `readerreaderioeither/reader.go:449` | `ChainReaderIOEitherK` | T2 | internal/fromioeither | fused: fromreader.ChainReaderK lifts every result through FromReaderIOEither, several closures per r |
| `readerreaderioeither/reader.go:472` | `MonadChainFirstReaderEitherK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.MonadChainFirstReaderK lifts through FromReaderEither and ChainFirst, several clos |
| `readerreaderioeither/reader.go:521` | `ChainReaderOptionK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.ChainReaderK lifts every result through FromReaderOption, several closures per run |
| `readerreaderioeither/reader.go:546` | `ChainFirstReaderOptionK` | T2 | internal/fromreader, readert.Lift | fused: fromreader.ChainFirstReaderK lifts through FromReaderOption and ChainFirst, several closures  |
| `readerreaderioeither/reader.go:581` | `MonadChainIOEitherK` | T2 | internal/fromioeither | fused: fromioeither.MonadChainIOEitherK lifts every result through FromIOEither, several closures pe |
| `readerreaderioeither/reader.go:613` | `MonadChainFirstIOEitherK` | T2 | internal/fromioeither | fused: fromioeither.MonadChainFirstIOEitherK lifts through FromIOEither and maps back, several closu |
| `readerreaderioeither/reader.go:664` | `MonadChainIOK` | T2 | internal/fromio | fused: fromio.MonadChainIOK lifts every result through FromIO, several closures per run |
| `readerreaderioeither/reader.go:687` | `MonadChainFirstIOK` | T2 | internal/fromio | fused: fromio.MonadChainFirstIOK lifts through FromIO and maps back, several closures per run |
| `readerreaderioeither/reader.go:725` | `ChainOptionK` | T2 | internal/fromeither | fused: fromeither.ChainOptionK composes FromOptionK, Bind1st and Bind2nd, several closures per run; |
| `readerreaderioeither/reader.go:751` | `MonadAp` | T1-core, delegate one layer down | - | fused: readert.MonadAp over RIOE.MonadAp maps fab to a curried either.Ap first, several closures per |
| `readerreaderioeither/reader.go:766` | `MonadApSeq` | T1-core, delegate one layer down | - | fused: see MonadAp; the effects run sequentially, fab first |
| `readerreaderioeither/reader.go:779` | `MonadApPar` | T1-core, delegate one layer down | - | fused: see MonadAp |
| `readerreaderioeither/reader.go:793` | `Ap` | T1-core, delegate one layer down | - | fused: readert.Ap over RIOE.Ap maps fab to a curried either.Ap first, several closures per run; |
| `readerreaderioeither/reader.go:838` | `Right` | T1-core, delegate one layer down | - | fused: reader.Of over RIOE.Right goes through the readerio.Of dictionary; |
| `readerreaderioeither/reader.go:851` | `Left` | T1-core, delegate one layer down | - | fused: reader.Of over RIOE.Left goes through the readerio.Of dictionary; |
| `readerreaderioeither/reader.go:865` | `Of` | T1-core, delegate one layer down | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `readerreaderioeither/reader.go:877` | `Flatten` | T2 | internal/chain, internal/apply, internal/functor | fused: MonadChain with F.Identity calls the identity through a function value |
| `readerreaderioeither/reader.go:903` | `FlattenIO` | T2 | internal/fromio | fused: MonadChainIOK with F.Identity calls the identity through a function value |
| `readerreaderioeither/reader.go:930` | `FlattenIOEither` | T2 | internal/fromioeither | fused: MonadChainIOEitherK with F.Identity calls the identity through a function value |
| `readerreaderioeither/reader.go:951` | `FromEither` | T2 | internal/fromeither | fused: reader.Of over RIOE.FromEither goes through the readerio.Of dictionary |
| `readerreaderioeither/reader.go:963` | `RightReader` | T2 | internal/fromreader, readert.Lift | fused: reader.MonadMap with RIOE.Right calls the lift through a function value; |
| `readerreaderioeither/reader.go:977` | `LeftReader` | T2 | internal/fromreader, readert.Lift | fused: reader.MonadMap with RIOE.Left calls the lift through a function value; |
| `readerreaderioeither/reader.go:998` | `RightIO` | T2 | internal/fromio | fused: reader.Of over RIOE.RightIO goes through function.Pipe2 |
| `readerreaderioeither/reader.go:1010` | `LeftIO` | T2 | internal/fromio | fused: reader.Of over RIOE.LeftIO goes through function.Pipe2 |
| `readerreaderioeither/reader.go:1040` | `FromReaderEither` | T2 | internal/fromreader, readert.Lift | fused: reader.MonadMap with RIOE.FromEither calls the lift through a function value; |
| `readerreaderioeither/reader.go:1054` | `Ask` | T2 | internal/fromreader, readert.Lift | fused: fromreader.Ask goes through FromReader with function.Identity |
| `readerreaderioeither/reader.go:1074` | `FromOption` | T2 | internal/fromeither | fused: fromeither.FromOption composes with F.Flow2; the option is converted |
| `readerreaderioeither/reader.go:1086` | `FromPredicate` | T2 | internal/fromeither | fused: fromeither.FromPredicate composes with F.Flow2; pred and onFalse are called |
| `readerreaderioeither/reader.go:1097` | `MonadAlt` | T2 | internal/eithert | fused: readert.MonadAlt over RIOE.MonadAlt builds a lazy closure per environment and an Either |
| `readerreaderioeither/reader.go:1127` | `MonadFlap` | T2 | internal/functor | fused: functor.MonadFlap builds a second closure on top of MonadMap |
| `readerreaderioeither/reader.go:1150` | `MonadMapLeft` | T2 | internal/eithert | fused: reader.MonadMap with RIOE.MapLeft builds an operator closure per call |
| `readerreaderioeither/reader.go:1206` | `MonadChainLeft` | T2 | internal/eithert | fused: readert.MonadChain over RIOE.MonadChainLeft builds a Kleisli closure per environment; |
| `readerreaderioeither/reader.go:1358` | `MonadChainFirstLeft` | T2 | internal/eithert | fused: readert.MonadChainFirst over RIOE.MonadChainFirstLeft builds a Kleisli, a Map and a |
| `readerreaderioeither/reader.go:1568` | `MonadChainFirstLeftIOK` | T2 | internal/fromio | fused: MonadChainFirstLeft with F.Flow2(f, FromIO) builds a FromIO closure per run |
| `readerreaderioeither/rec.go:52` | `TailRec` | T1-core, delegate one layer down | - | direct loop: the point-free form via readerioeither.TailRec allocates per call and step |
| `readerreaderioeither/traverse.go:34` | `sequenceArray` | T1-core, delegate one layer down | - | fused: the Ap fold costs a Map and an Ap closure per element and environment, and a |

## readerresult

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `readerresult/bind.go:44` | `Do` | T2 | internal/chain, internal/functor, internal/apply | direct call into generic: going through readereither.Do exceeds the inline budget and allocates |
| `readerresult/reader.go:75` | `FromIdiomatic` | T2 | package operations | direct closure: delegating to readereither.Curry0 adds a layer per call |
| `readerresult/reader.go:148` | `Left` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `readerresult/reader.go:160` | `Right` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `readerresult/reader.go:286` | `Of` | T1-core | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |

## record/generic

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `record/generic/record.go:68` | `KeysOrd` | T1 | - | fused: sorts the keys directly instead of sorted entries plus a projection |
| `record/generic/record.go:119` | `reduceOrdValues` | T1 | - | fused: calls f directly instead of through a key-ignoring adapter |
| `record/generic/record.go:540` | `filterMapWithIndex` | T1 | - | fused: one loop, no fold closures per entry; the result size is unknown, |
| `record/generic/record.go:552` | `filterMap` | T1 | - | fused: one loop, calls f without a key-ignoring adapter; size hint as in filterMapWithIndex |
| `record/generic/record.go:651` | `Fold` | T1 | - | fused: direct loop calling the monoid, no method value |

## result

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `result/either.go:683` | `InstanceOf` | T1 | - | direct type assertion: delegating to ToType allocates a closure per call |
| `result/left.go:41` | `MonadChainFirstLeft` | T1 | - | direct: the eithert/identity composition allocates per call |

## state

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `state/bind.go:102` | `Bind` | T2 | internal/statet | fused: C.Bind via Chain and Map allocates per run |
| `state/bind.go:151` | `Let` | T2 | internal/statet | fused: F.Let via Map allocates more |
| `state/bind.go:275` | `ApS` | T2 | internal/statet | fused: A.ApS via Ap and Map allocates per run |
| `state/state.go:100` | `Of` | T1-core, delegate one layer down | - | fused: pair.FromTail goes through F.Bind2nd |
| `state/state.go:119` | `MonadMap` | T1-core, delegate one layer down | - | fused: the point-free reader.MonadMap(fa, pair.Map(f)) allocates more |
| `state/state.go:244` | `MonadChainFirst` | T2 | internal/statet | fused: chain.MonadChainFirst allocates per run |
| `state/state.go:329` | `MonadFlap` | T2 | internal/statet | fused: functor.MonadFlap goes through MonadMap with a second closure |

## stateio

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `stateio/bind.go:68` | `Bind` | T2 | internal/statet | fused: chain.Bind composes Chain, Map and a setter closure per run |
| `stateio/bind.go:104` | `Let` | T2 | internal/statet | fused: functor.Let composes Map with a setter closure |
| `stateio/bind.go:173` | `ApS` | T2 | internal/statet | fused: apply.ApS composes Ap and Map with a flipped setter closure; |
| `stateio/state.go:35` | `Of` | T1-core, delegate one layer down | - | fused: statet.Of goes through Flow2 and Bind2nd |
| `stateio/state.go:52` | `MonadMap` | T1-core, delegate one layer down | - | fused: statet.MonadMap goes through io.MonadMap and pair.Map closures |
| `stateio/state.go:88` | `MonadChain` | T1-core, delegate one layer down | - | fused: statet.MonadChain goes through io.MonadChain and a continuation closure |
| `stateio/state.go:142` | `MonadAp` | T1-core, delegate one layer down | - | fused: statet.MonadAp builds an io.MonadMap and a pair.Map closure per run; |
| `stateio/state.go:171` | `FromIO` | T2 | internal/statet | fused: statet.FromF builds an io.MonadMap and a Bind1st closure per run |

## statereaderioeither

| Site | Function | Tier | Transformer | Marker |
|---|---|---|---|---|
| `statereaderioeither/bind.go:69` | `Bind` | T2 | internal/statet | fused: chain.Bind composes Chain, Map and a setter closure per run |
| `statereaderioeither/bind.go:114` | `Let` | T2 | internal/statet | fused: functor.Let composes Map with a setter closure |
| `statereaderioeither/bind.go:181` | `ApS` | T2 | internal/statet | fused: apply.ApS composes Ap and Map with a flipped setter closure; |
| `statereaderioeither/resource.go:24` | `uncurryState` | T2 | internal/statet | direct closure: the point-free form (pair.Merge + F.Bind2nd + Flow3) allocates per call |
| `statereaderioeither/state.go:35` | `Left` | T1-core, delegate one layer down | - | fused: the Left is shared by every run, as readerioeither.Left built once |
| `statereaderioeither/state.go:50` | `Right` | T1-core, delegate one layer down | - | fused: statet.Of goes through Flow2, Bind2nd and readerioeither.Of |
| `statereaderioeither/state.go:69` | `Of` | T1-core, delegate one layer down | - | fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inli |
| `statereaderioeither/state.go:91` | `MonadMap` | T1-core, delegate one layer down | - | fused: statet.MonadMap goes through readerioeither.MonadMap and pair.Map closures |
| `statereaderioeither/state.go:131` | `MonadChain` | T1-core, delegate one layer down | - | fused: statet.MonadChain goes through readerioeither.MonadChain and a continuation closure |
| `statereaderioeither/state.go:195` | `MonadAp` | T1-core, delegate one layer down | - | fused: statet.MonadAp builds a readerioeither.MonadMap and a pair.Map closure per run; |
| `statereaderioeither/state.go:234` | `FromReaderIOEither` | T2 | internal/statet | fused: statet.FromF builds a readerioeither.MonadMap and a Bind1st closure per run |
| `statereaderioeither/state.go:248` | `FromReaderEither` | T2 | internal/statet | fused: FromReaderIOEither of readerioeither.FromReaderEither adds a Flow2 and a map per run; |
| `statereaderioeither/state.go:263` | `FromIOEither` | T2 | internal/statet | fused: FromReaderIOEither of readerioeither.FromIOEither adds a map closure per run |
| `statereaderioeither/state.go:276` | `FromState` | T2 | internal/statet | fused: statet.FromState composes sa with readerioeither.Of; sa runs when s is applied, as before |
| `statereaderioeither/state.go:290` | `FromIO` | T2 | internal/statet | fused: FromReaderIOEither of readerioeither.FromIO adds a map closure per run |
| `statereaderioeither/state.go:303` | `FromReader` | T2 | internal/statet | fused: FromReaderIOEither of readerioeither.FromReader adds a Flow2 and a map per run; |
| `statereaderioeither/state.go:318` | `FromReaderIO` | T2 | internal/statet | fused: FromReaderIOEither of readerioeither.FromReaderIO adds two map closures per run; |
| `statereaderioeither/state.go:337` | `FromEither` | T2 | internal/statet | fused: MonadFold into Left or Right is too large to inline, so its closures escape |
| `statereaderioeither/state.go:369` | `Local` | T2 | internal/statet | fused: Flow2 with readerioeither.Local builds two closures per run; |
| `statereaderioeither/state.go:394` | `Asks` | T2 | internal/statet | direct closures: Flow2(Flip(f), reader.Flatten) allocates two closures per run |
| `statereaderioeither/state.go:446` | `MonadChainReaderIOEitherK` | T2 | internal/statet | fused: MonadChain with FromReaderIOEitherK lifts the result of f per run |
| `statereaderioeither/state.go:472` | `MonadChainIOEitherK` | T2 | internal/statet | fused: MonadChain with FromIOEitherK lifts the result of f per run |
| `statereaderioeither/state.go:499` | `MonadChainIOK` | T2 | internal/statet | fused: MonadChain with FromIOK lifts the result of f per run |
| `statereaderioeither/state.go:525` | `MonadChainEitherK` | T2 | internal/statet | fused: MonadChain with FromEitherK lifts the result of f per run |

## Totals

- T1: 98
- T1-core: 85
- T1-core, delegate one layer down: 33
- T2: 313
