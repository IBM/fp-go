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

package readerreaderioresult

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readereither"
	RIOR "github.com/IBM/fp-go/v2/readerioresult"
	"github.com/IBM/fp-go/v2/result"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

type lawEnv struct {
	factor int
}

var (
	lawSample = lawEnv{factor: 3}
	lawErr    = errors.New("boom")
)

type lawRR[A any] = ReaderReaderIOResult[lawEnv, A]

func lawRun[A any](ma lawRR[A]) Result[A] {
	return ma(lawSample)(context.Background())()
}

func lawRunCancelled[A any](ma lawRR[A]) Result[A] {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ma(lawSample)(ctx)()
}

// lawCounting returns a computation that increments the counter every time its IO is run.
func lawCounting[A any](counter *int, res Result[A]) lawRR[A] {
	return func(lawEnv) ReaderIOResult[context.Context, A] {
		return func(context.Context) IOResult[A] {
			return func() Result[A] {
				countEffect(counter)
				return res
			}
		}
	}
}

// lawLogging returns a computation that records the evaluation of each of its layers.
func lawLogging[A any](log *[]string, name string, res Result[A]) lawRR[A] {
	return func(lawEnv) ReaderIOResult[context.Context, A] {
		recordEffect(log, name+":outer")
		return func(context.Context) IOResult[A] {
			recordEffect(log, name+":inner")
			return func() Result[A] {
				recordEffect(log, name+":io")
				return res
			}
		}
	}
}

func lawCountingIO[A any](counter *int, a A) IO[A] {
	return func() A {
		countEffect(counter)
		return a
	}
}

func lawAll[T any](as ...T) []T {
	return as
}

func TestLaws_Laziness(t *testing.T) {
	t.Run("combinators do not run effects at construction time", func(t *testing.T) {
		counter := 0
		ma := lawCounting(&counter, result.Of(1))
		kleisli := F.Constant1[int](lawCounting(&counter, result.Of(2)))

		chained := F.Pipe12(
			ma,
			Map[lawEnv](N.Add(1)),
			Chain(kleisli),
			ChainFirst(kleisli),
			Alt(F.Constant(lawCounting(&counter, result.Of(3)))),
			ChainEitherK[lawEnv](result.Of[int]),
			ChainFirstEitherK[lawEnv](result.Of[int]),
			ChainIOK[lawEnv](func(n int) IO[int] { return lawCountingIO(&counter, n) }),
			ChainFirstIOK[lawEnv](func(n int) IO[int] { return lawCountingIO(&counter, n) }),
			ChainIOEitherK[lawEnv](ioeither.Right[error, int]),
			ChainReaderIOK(func(n int) ReaderIO[lawEnv, int] {
				return func(o lawEnv) IO[int] { return lawCountingIO(&counter, n+o.factor) }
			}),
			Bind(F.Constant1[int](F.Identity[int]), kleisli),
			Tap(kleisli),
		)
		assert.Equal(t, 0, counter)

		assert.Equal(t, result.Of(5), lawRun(chained))
		assert.Equal(t, 8, counter)
		assert.Equal(t, result.Of(5), lawRun(chained))
		assert.Equal(t, 16, counter)
	})

	t.Run("applicative combinators do not run effects at construction time", func(t *testing.T) {
		counter := 0
		fab := lawCounting(&counter, result.Of(N.Add(1)))
		fa := lawCounting(&counter, result.Of(1))
		applied := lawAll(
			Ap[int](fa)(fab),
			MonadAp(fab, fa),
			MonadApSeq(fab, fa),
			MonadApPar(fab, fa),
			MonadFlap(fab, 1),
			Flap[lawEnv, int](1)(fab),
		)
		assert.Equal(t, 0, counter)
		for _, ma := range applied {
			assert.Equal(t, result.Of(2), lawRun(ma))
		}
		assert.Equal(t, 10, counter)
	})

	t.Run("TailRec evaluates no layer before the IO is run", func(t *testing.T) {
		var log []string
		step := func(n int) lawRR[Trampoline[int, int]] {
			if n <= 0 {
				return lawLogging(&log, "land", result.Of(tailrec.Land[int](n)))
			}
			return lawLogging(&log, "bounce", result.Of(tailrec.Bounce[int](n-1)))
		}
		run := TailRec(step)(1)(lawSample)(context.Background())
		assert.Empty(t, log)
		assert.Equal(t, result.Of(0), run())
		assert.Equal(t, []string{"bounce:outer", "bounce:inner", "bounce:io", "land:outer", "land:inner", "land:io"}, log)
	})
}

func TestLaws_EffectOrder(t *testing.T) {
	t.Run("MonadApSeq runs the function before the value", func(t *testing.T) {
		var log []string
		fab := lawLogging(&log, "fab", result.Of(N.Add(1)))
		fa := lawLogging(&log, "fa", result.Of(1))
		run := MonadApSeq(fab, fa)(lawSample)(context.Background())
		log = nil
		assert.Equal(t, result.Of(2), run())
		assert.Equal(t, []string{"fab:io", "fa:io"}, log)
	})

	t.Run("MonadAp reads fab first, Ap reads fa first", func(t *testing.T) {
		var log []string
		fab := lawLogging(&log, "fab", result.Of(N.Add(1)))
		fa := lawLogging(&log, "fa", result.Of(1))
		MonadApSeq(fab, fa)(lawSample)
		assert.Equal(t, []string{"fab:outer", "fa:outer"}, log)
		log = nil
		MonadAp(fab, fa)(lawSample)
		assert.Equal(t, []string{"fab:outer", "fa:outer"}, log)
		log = nil
		Ap[int](fa)(fab)(lawSample)
		assert.Equal(t, []string{"fa:outer", "fab:outer"}, log)
	})

	t.Run("ChainFirst runs both effects in order and keeps the first value", func(t *testing.T) {
		var log []string
		res := MonadChainFirst(
			lawLogging(&log, "first", result.Of(1)),
			F.Constant1[int](lawLogging(&log, "second", result.Of("x"))),
		)
		assert.Equal(t, result.Of(1), lawRun(res))
		assert.Equal(t, []string{"first:outer", "first:inner", "first:io", "second:outer", "second:inner", "second:io"}, log)
	})
}

func TestLaws_ShortCircuit(t *testing.T) {
	t.Run("right combinators skip a failure", func(t *testing.T) {
		counter := 0
		kleisli := func(n int) lawRR[int] { countEffect(&counter); return Of[lawEnv](n) }
		res := F.Pipe9(
			Left[lawEnv, int](lawErr),
			Map[lawEnv](func(n int) int { countEffect(&counter); return n }),
			Chain(kleisli),
			ChainFirst(kleisli),
			ChainIOK[lawEnv](func(n int) IO[int] { return lawCountingIO(&counter, n) }),
			ChainFirstIOK[lawEnv](func(n int) IO[int] { return lawCountingIO(&counter, n) }),
			ChainReaderK(func(n int) Reader[lawEnv, int] { countEffect(&counter); return reader.Of[lawEnv](n) }),
			ChainEitherK[lawEnv](func(n int) Result[int] { countEffect(&counter); return result.Of(n) }),
			Bind(F.Constant1[int](F.Identity[int]), kleisli),
			ApS(F.Constant1[int](F.Identity[int]), Of[lawEnv](1)),
		)
		assert.Equal(t, result.Left[int](lawErr), lawRun(res))
		assert.Equal(t, 0, counter)
	})

	t.Run("Ap with a failed function yields the failure", func(t *testing.T) {
		fab := Left[lawEnv, func(int) int](lawErr)
		for _, ma := range lawAll(
			Ap[int](Of[lawEnv](1))(fab),
			MonadAp(fab, Of[lawEnv](1)),
			MonadApSeq(fab, Of[lawEnv](1)),
			MonadApPar(fab, Of[lawEnv](1)),
		) {
			assert.Equal(t, result.Left[int](lawErr), lawRun(ma))
		}
	})
}

// TestLaws_Cancellation characterises which operations observe a cancelled context.
func TestLaws_Cancellation(t *testing.T) {
	t.Run("sequencing operations do not run their continuation", func(t *testing.T) {
		counter := 0
		one := Of[lawEnv](1)
		count := func(n int) lawRR[int] { return lawCounting(&counter, result.Of(n)) }
		countIO := func(n int) IO[int] { return lawCountingIO(&counter, n) }
		for name, ma := range map[string]lawRR[int]{
			"MonadChain":              MonadChain(one, count),
			"Chain":                   Chain(count)(one),
			"MonadChainFirst":         MonadChainFirst(one, count),
			"ChainFirst":              ChainFirst(count)(one),
			"Tap":                     Tap(count)(one),
			"MonadChainEitherK":       MonadChainEitherK(one, result.Of[int]),
			"ChainEitherK":            ChainEitherK[lawEnv](result.Of[int])(one),
			"ChainResultK":            ChainResultK[lawEnv](result.Of[int])(one),
			"MonadChainFirstEitherK":  MonadChainFirstEitherK(one, result.Of[int]),
			"ChainFirstEitherK":       ChainFirstEitherK[lawEnv](result.Of[int])(one),
			"MonadChainIOK":           MonadChainIOK(one, countIO),
			"ChainIOK":                ChainIOK[lawEnv](countIO)(one),
			"MonadChainFirstIOK":      MonadChainFirstIOK(one, countIO),
			"ChainFirstIOK":           ChainFirstIOK[lawEnv](countIO)(one),
			"MonadChainIOEitherK":     MonadChainIOEitherK(one, ioeither.Right[error, int]),
			"ChainIOEitherK":          ChainIOEitherK[lawEnv](ioeither.Right[error, int])(one),
			"MonadChainFirstIOEither": MonadChainFirstIOEitherK(one, ioeither.Right[error, int]),
			"ChainFirstIOEitherK":     ChainFirstIOEitherK[lawEnv](ioeither.Right[error, int])(one),
			"MonadChainReaderK":       MonadChainReaderK(one, reader.Of[lawEnv, int]),
			"ChainReaderK":            ChainReaderK(reader.Of[lawEnv, int])(one),
			"MonadChainFirstReaderK":  MonadChainFirstReaderK(one, reader.Of[lawEnv, int]),
			"ChainFirstReaderK":       ChainFirstReaderK(reader.Of[lawEnv, int])(one),
			"MonadChainReaderIOK":     MonadChainReaderIOK(one, F.Flow2(countIO, reader.Of[lawEnv, IO[int]])),
			"ChainReaderIOK":          ChainReaderIOK(F.Flow2(countIO, reader.Of[lawEnv, IO[int]]))(one),
			"ChainFirstReaderIOK":     ChainFirstReaderIOK(F.Flow2(countIO, reader.Of[lawEnv, IO[int]]))(one),
			"MonadChainReaderEitherK": MonadChainReaderEitherK(one, readereither.Of[lawEnv, error, int]),
			"ChainReaderEitherK":      ChainReaderEitherK(readereither.Of[lawEnv, error, int])(one),
			"ChainFirstReaderEitherK": ChainFirstReaderEitherK(readereither.Of[lawEnv, error, int])(one),
			"ChainOptionK":            ChainOptionK[lawEnv, int, int](F.Constant(lawErr))(option.Of[int])(one),
			"Bind":                    Bind(F.Constant1[int](F.Identity[int]), count)(one),
			"Flatten":                 Flatten(Of[lawEnv](count(1))),
			"Delay":                   Delay[lawEnv, int](time.Millisecond)(one),
			"MonadAp":                 MonadAp(Of[lawEnv](N.Add(1)), count(1)),
			"MonadApPar":              MonadApPar(Of[lawEnv](N.Add(1)), count(1)),
			"Ap":                      Ap[int](count(1))(Of[lawEnv](N.Add(1))),
		} {
			res := lawRunCancelled(ma)
			assert.True(t, result.IsLeft(res), name)
			assert.ErrorIs(t, result.MonadFold(res, F.Identity[error], F.Constant1[int, error](nil)), context.Canceled, name)
		}
		assert.Equal(t, 0, counter)
	})

	t.Run("pure and plain operations ignore cancellation", func(t *testing.T) {
		one := Of[lawEnv](1)
		inc := Of[lawEnv](N.Add(1))
		for name, ma := range map[string]lawRR[int]{
			"Of":          one,
			"Map":         Map[lawEnv](N.Add(1))(one),
			"MonadMap":    MonadMap(one, N.Add(1)),
			"MapTo":       MapTo[lawEnv, int](2)(one),
			"MonadMapTo":  MonadMapTo(one, 2),
			"MonadApSeq":  MonadApSeq(inc, one),
			"MonadFlap":   MonadFlap(Of[lawEnv](N.Add(1)), 1),
			"FlattenIO":   FlattenIO(Of[lawEnv](io.Of(1))),
			"FlattenIORe": FlattenIOResult(Of[lawEnv](ioeither.Right[error](1))),
			"Sequence":    Sequence(Of[lawEnv](Of[lawEnv](1)))(lawSample),
			"SequenceR":   SequenceReader(Of[lawEnv](reader.Of[lawEnv](1)))(lawSample),
			"Traverse":    Traverse[lawEnv](F.Constant1[int](one))(one)(lawSample),
			"TraverseR":   TraverseReader[lawEnv](F.Constant1[int](reader.Of[lawEnv](1)))(one)(lawSample),
		} {
			assert.True(t, result.IsRight(lawRunCancelled(ma)), name)
		}
		arr := TraverseArray(Of[lawEnv, int])([]int{1, 2})
		assert.Equal(t, result.Of([]int{1, 2}), lawRunCancelled(arr))
	})
}

func TestLaws_MonadMorphisms(t *testing.T) {
	g := func(n int) Result[string] { return result.Of(strconv.Itoa(n)) }

	t.Run("FromEither preserves Of and Chain", func(t *testing.T) {
		assert.Equal(t, lawRun(Of[lawEnv](1)), lawRun(FromEither[lawEnv](result.Of(1))))
		for _, ma := range lawAll(result.Of(2), result.Left[int](lawErr)) {
			left := FromEither[lawEnv](result.MonadChain(ma, g))
			right := MonadChain(FromEither[lawEnv](ma), F.Flow2(g, FromEither[lawEnv, string]))
			assert.Equal(t, lawRun(left), lawRun(right))
		}
	})

	t.Run("FromReader preserves Of and Chain", func(t *testing.T) {
		f := func(n int) Reader[lawEnv, string] {
			return func(o lawEnv) string { return strconv.Itoa(n * o.factor) }
		}
		ma := reader.Asks(func(o lawEnv) int { return o.factor })
		assert.Equal(t, lawRun(Of[lawEnv](1)), lawRun(FromReader(reader.Of[lawEnv](1))))
		left := FromReader(reader.MonadChain(ma, f))
		right := MonadChain(FromReader(ma), F.Flow2(f, FromReader[lawEnv, string]))
		assert.Equal(t, lawRun(left), lawRun(right))
	})

	t.Run("FromIO preserves Of and Chain", func(t *testing.T) {
		f := F.Flow2(strconv.Itoa, io.Of[string])
		assert.Equal(t, lawRun(Of[lawEnv](1)), lawRun(FromIO[lawEnv](io.Of(1))))
		assert.Equal(t,
			lawRun(FromIO[lawEnv](io.MonadChain(io.Of(2), f))),
			lawRun(MonadChain(FromIO[lawEnv](io.Of(2)), F.Flow2(f, FromIO[lawEnv, string]))),
		)
	})

	t.Run("FromReaderIOResult preserves Of and Chain", func(t *testing.T) {
		h := func(n int) ReaderIOResult[lawEnv, string] {
			return RIOR.Asks(func(o lawEnv) string { return strconv.Itoa(n * o.factor) })
		}
		ma := RIOR.Asks(func(o lawEnv) int { return o.factor })
		assert.Equal(t, lawRun(Of[lawEnv](1)), lawRun(FromReaderIOResult(RIOR.Of[lawEnv](1))))
		assert.Equal(t,
			lawRun(FromReaderIOResult(RIOR.MonadChain(ma, h))),
			lawRun(MonadChain(FromReaderIOResult(ma), F.Flow2(h, FromReaderIOResult[lawEnv, string]))),
		)
	})
}

func TestLaws_DerivedOps(t *testing.T) {
	type state struct {
		a int
		b string
	}
	setA := func(a int) func(state) state { return func(s state) state { s.a = a; return s } }
	setB := func(b string) func(state) state { return func(s state) state { s.b = b; return s } }

	t.Run("Map equals Chain composed with Of", func(t *testing.T) {
		for _, ma := range lawAll(Of[lawEnv](2), Left[lawEnv, int](lawErr)) {
			assert.Equal(t,
				lawRun(MonadMap(ma, strconv.Itoa)),
				lawRun(MonadChain(ma, F.Flow2(strconv.Itoa, Of[lawEnv, string]))),
			)
		}
	})

	t.Run("Ap is consistent with Chain", func(t *testing.T) {
		fab := Of[lawEnv](N.Add(1))
		fa := Asks(func(o lawEnv) int { return o.factor })
		viaChain := MonadChain(fab, func(f func(int) int) lawRR[int] { return MonadMap(fa, f) })
		for _, ma := range lawAll(MonadAp(fab, fa), MonadApSeq(fab, fa), MonadApPar(fab, fa), Ap[int](fa)(fab)) {
			assert.Equal(t, lawRun(viaChain), lawRun(ma))
		}
	})

	t.Run("Bind and Let match manual Chain/Map", func(t *testing.T) {
		f := func(s state) lawRR[int] {
			return Asks(func(o lawEnv) int { return o.factor + s.a })
		}
		start := Of[lawEnv](state{a: 1})
		manual := MonadChain(start, func(s state) lawRR[state] {
			return MonadMap(f(s), func(a int) state { return setA(a)(s) })
		})
		assert.Equal(t, lawRun(manual), lawRun(Bind(setA, f)(start)))
		assert.Equal(t, result.Of(state{a: 4}), lawRun(Bind(setA, f)(start)))
		g := func(s state) string { return strconv.Itoa(s.a) }
		assert.Equal(t,
			lawRun(MonadMap(start, func(s state) state { return setB(g(s))(s) })),
			lawRun(Let[lawEnv](setB, g)(start)),
		)
	})

	t.Run("ChainFirst variants keep the original value", func(t *testing.T) {
		one := Of[lawEnv](1)
		assert.Equal(t, result.Of(1), lawRun(MonadChainFirst(one, F.Constant1[int](Of[lawEnv]("x")))))
		assert.Equal(t, result.Left[int](lawErr), lawRun(MonadChainFirst(one, F.Constant1[int](Left[lawEnv, string](lawErr)))))
		assert.Equal(t, result.Of(1), lawRun(MonadChainFirstEitherK(one, F.Constant1[int](result.Of("x")))))
		assert.Equal(t, result.Left[int](lawErr), lawRun(MonadChainFirstIOEitherK(one, F.Constant1[int](ioeither.Left[string](lawErr)))))
		assert.Equal(t, result.Of(1), lawRun(MonadChainFirstIOK(one, F.Constant1[int](io.Of("x")))))
		assert.Equal(t, result.Of(1), lawRun(MonadChainFirstReaderK(one, F.Constant1[int](reader.Of[lawEnv]("x")))))
		assert.Equal(t, result.Of(1), lawRun(MonadChainFirstReaderIOK(one, F.Constant1[int](reader.Of[lawEnv](io.Of("x"))))))
		assert.Equal(t, result.Of(1), lawRun(MonadChainFirstReaderEitherK(one, F.Constant1[int](readereither.Of[lawEnv, error]("x")))))
	})

	t.Run("Monad and curried variants agree", func(t *testing.T) {
		ma := Asks(func(o lawEnv) int { return o.factor })
		k := func(n int) lawRR[string] { return Of[lawEnv](strconv.Itoa(n)) }
		assert.Equal(t, lawRun(Map[lawEnv](strconv.Itoa)(ma)), lawRun(MonadMap(ma, strconv.Itoa)))
		assert.Equal(t, lawRun(MapTo[lawEnv, int]("x")(ma)), lawRun(MonadMapTo(ma, "x")))
		assert.Equal(t, lawRun(Chain(k)(ma)), lawRun(MonadChain(ma, k)))
		assert.Equal(t, lawRun(ChainFirst(k)(ma)), lawRun(MonadTap(ma, k)))
		assert.Equal(t, lawRun(ChainEitherK[lawEnv](g2)(ma)), lawRun(MonadChainEitherK(ma, g2)))
		assert.Equal(t, lawRun(ChainFirstEitherK[lawEnv](g2)(ma)), lawRun(MonadChainFirstEitherK(ma, g2)))
		assert.Equal(t, lawRun(ChainIOK[lawEnv](io.Of[int])(ma)), lawRun(MonadChainIOK(ma, io.Of[int])))
		assert.Equal(t, lawRun(ChainReaderK(reader.Of[lawEnv, int])(ma)), lawRun(MonadChainReaderK(ma, reader.Of[lawEnv, int])))
	})

	t.Run("Alt is associative and picks the first success", func(t *testing.T) {
		a := Left[lawEnv, int](errors.New("a"))
		b := Left[lawEnv, int](lawErr)
		c := Right[lawEnv](2)
		left := MonadAlt(MonadAlt(a, F.Constant(b)), F.Constant(c))
		right := MonadAlt(a, func() lawRR[int] { return MonadAlt(b, F.Constant(c)) })
		assert.Equal(t, lawRun(left), lawRun(right))
		assert.Equal(t, result.Left[int](lawErr), lawRun(MonadAlt(a, F.Constant(b))))
		assert.Equal(t, result.Of(2), lawRun(Alt(F.Constant(b))(c)))
	})
}

func g2(n int) Result[int] { return result.Of(n * 2) }

func TestLaws_Monoid(t *testing.T) {
	sum := N.MonoidSum[int]()
	values := lawAll(
		Of[lawEnv](1),
		Asks(func(o lawEnv) int { return o.factor }),
		Left[lawEnv, int](lawErr),
	)
	monoids := map[string]Monoid[lawEnv, int]{
		"ApplicativeMonoid":    ApplicativeMonoid[lawEnv](sum),
		"ApplicativeMonoidSeq": ApplicativeMonoidSeq[lawEnv](sum),
		"ApplicativeMonoidPar": ApplicativeMonoidPar[lawEnv](sum),
		"AlternativeMonoid":    AlternativeMonoid[lawEnv](sum),
		"AltMonoid":            AltMonoid(F.Constant(Left[lawEnv, int](lawErr))),
	}
	for name, m := range monoids {
		t.Run(name+" is associative and has an identity", func(t *testing.T) {
			for _, a := range values[:2] {
				assert.Equal(t, lawRun(a), lawRun(m.Concat(m.Empty(), a)))
				assert.Equal(t, lawRun(a), lawRun(m.Concat(a, m.Empty())))
			}
			for _, a := range values {
				for _, b := range values {
					for _, c := range values {
						assert.Equal(t, lawRun(m.Concat(m.Concat(a, b), c)), lawRun(m.Concat(a, m.Concat(b, c))))
					}
				}
			}
		})
	}
}

// effectMu guards the effect logs and counters of the test fixtures, which may run
// concurrently under the parallel Ap, the parallel traversals or the parallel Eq.
var effectMu sync.Mutex

// recordEffect appends values to log, safe for concurrent use.
func recordEffect[T any](log *[]T, values ...T) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*log = append(*log, values...)
}

// countEffect increments counter, safe for concurrent use.
func countEffect[N ~int | ~int32 | ~int64 | ~uint32 | ~uint64](counter *N) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*counter++
}
