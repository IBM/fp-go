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

package readerioresult_test

import (
	"errors"
	"strconv"
	"sync"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioresult"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerio"
	RIOR "github.com/IBM/fp-go/v2/readerioresult"
	RIORT "github.com/IBM/fp-go/v2/readerioresult/testing"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

type lawsEnv struct{ Base int }

var (
	errLaws = errors.New("laws")
	envLaws = lawsEnv{Base: 10}
	eqi     = RIORT.Eq(EQ.FromStrictEquals[int](), envLaws)
	addInt  = N.MonoidSum[int]().Concat
)

// lawSamples returns a Right, an environment dependent Right and a Left computation.
func lawSamples() []RIOR.ReaderIOResult[lawsEnv, int] {
	return []RIOR.ReaderIOResult[lawsEnv, int]{
		RIOR.Of[lawsEnv](21),
		RIOR.Asks(func(e lawsEnv) int { return e.Base }),
		RIOR.Left[lawsEnv, int](errLaws),
	}
}

// counting returns a computation that appends name to log when it runs and succeeds with a.
func counting[A any](log *[]string, name string, a A) RIOR.ReaderIOResult[lawsEnv, A] {
	return func(lawsEnv) RIOR.IOResult[A] {
		return func() RIOR.Result[A] {
			recordEffect(log, name)
			return result.Of(a)
		}
	}
}

// failing returns a computation that appends name to log when it runs and fails.
func failing[A any](log *[]string, name string) RIOR.ReaderIOResult[lawsEnv, A] {
	return func(lawsEnv) RIOR.IOResult[A] {
		return func() RIOR.Result[A] {
			recordEffect(log, name)
			return result.Left[A](errLaws)
		}
	}
}

func run[A any](ma RIOR.ReaderIOResult[lawsEnv, A]) RIOR.Result[A] {
	return ma(envLaws)()
}

func TestMonadLaws_Success(t *testing.T) {
	t.Run("functor, apply, applicative, chain and monad laws", func(t *testing.T) {
		laws := RIORT.AssertLaws(t,
			EQ.FromStrictEquals[int](),
			EQ.FromStrictEquals[string](),
			EQ.FromStrictEquals[int](),
			strconv.Itoa,
			utils.StringLen,
			envLaws,
		)
		for i := range 5 {
			assert.True(t, laws(i))
		}
	})
}

func TestDerivedLaws_Success(t *testing.T) {
	k := F.Flow2(utils.Double, RIOR.Of[lawsEnv, int])
	h := func(a int) RIOR.ReaderIOResult[lawsEnv, int] {
		return RIOR.Asks(func(e lawsEnv) int { return a + e.Base })
	}

	t.Run("left identity", func(t *testing.T) {
		assert.True(t, eqi.Equals(RIOR.Chain(h)(RIOR.Of[lawsEnv](3)), h(3)))
	})

	t.Run("right identity", func(t *testing.T) {
		for _, s := range lawSamples() {
			assert.True(t, eqi.Equals(RIOR.Chain(RIOR.Of[lawsEnv, int])(s), s))
		}
	})

	t.Run("associativity", func(t *testing.T) {
		for _, s := range lawSamples() {
			assert.True(t, eqi.Equals(
				F.Pipe2(s, RIOR.Chain(k), RIOR.Chain(h)),
				RIOR.Chain(F.Flow2(k, RIOR.Chain(h)))(s),
			))
		}
	})

	t.Run("Map equals Chain of Of", func(t *testing.T) {
		for _, s := range lawSamples() {
			assert.True(t, eqi.Equals(RIOR.Map[lawsEnv](utils.Double)(s), RIOR.Chain(k)(s)))
		}
	})

	t.Run("Ap consistent with Chain", func(t *testing.T) {
		fabs := []RIOR.ReaderIOResult[lawsEnv, func(int) int]{
			RIOR.Of[lawsEnv](utils.Double),
			RIOR.Left[lawsEnv, func(int) int](errLaws),
		}
		for _, fab := range fabs {
			for _, s := range lawSamples() {
				viaChain := RIOR.Chain(func(f func(int) int) RIOR.ReaderIOResult[lawsEnv, int] {
					return RIOR.Map[lawsEnv](f)(s)
				})(fab)
				assert.True(t, eqi.Equals(RIOR.Ap[int](s)(fab), viaChain))
				assert.True(t, eqi.Equals(RIOR.MonadAp(fab, s), viaChain))
				assert.True(t, eqi.Equals(RIOR.MonadApSeq(fab, s), viaChain))
				assert.True(t, eqi.Equals(RIOR.MonadApPar(fab, s), viaChain))
			}
		}
	})

	t.Run("Flap equals Ap of Of", func(t *testing.T) {
		fab := RIOR.Of[lawsEnv](utils.Double)
		assert.True(t, eqi.Equals(RIOR.Flap[lawsEnv, int](3)(fab), RIOR.Ap[int](RIOR.Of[lawsEnv](3))(fab)))
	})

	t.Run("ChainFirst and Tap keep the original value", func(t *testing.T) {
		sk := F.Flow2(strconv.Itoa, RIOR.Of[lawsEnv, string])
		assert.Equal(t, result.Of(21), run(RIOR.ChainFirst(sk)(RIOR.Of[lawsEnv](21))))
		assert.Equal(t, result.Of(21), run(RIOR.Tap(sk)(RIOR.Of[lawsEnv](21))))
		assert.Equal(t, result.Left[int](errLaws), run(RIOR.ChainFirst(F.Constant1[int](RIOR.Left[lawsEnv, string](errLaws)))(RIOR.Of[lawsEnv](21))))
	})

	t.Run("Bind and Let match manual equivalents", func(t *testing.T) {
		setter := F.Curry2(func(b int, a int) int { return a*10 + b })
		for _, s := range lawSamples() {
			manual := RIOR.Chain(func(a int) RIOR.ReaderIOResult[lawsEnv, int] {
				return RIOR.Map[lawsEnv](F.Flip(setter)(a))(h(a))
			})(s)
			assert.True(t, eqi.Equals(RIOR.Bind(setter, h)(s), manual))
			assert.True(t, eqi.Equals(RIOR.Let[lawsEnv](setter, utils.Double)(s), RIOR.Map[lawsEnv](func(a int) int { return setter(utils.Double(a))(a) })(s)))
			assert.True(t, eqi.Equals(RIOR.LetTo[lawsEnv](setter, 7)(s), RIOR.Map[lawsEnv](setter(7))(s)))
		}
	})

	t.Run("Fold and GetOrElse hit the right branch", func(t *testing.T) {
		fold := RIOR.Fold(
			F.Constant1[error](readerio.Of[lawsEnv]("left")),
			F.Flow2(strconv.Itoa, readerio.Of[lawsEnv, string]),
		)
		assert.Equal(t, "1", fold(RIOR.Of[lawsEnv](1))(envLaws)())
		assert.Equal(t, "left", fold(RIOR.Left[lawsEnv, int](errLaws))(envLaws)())

		def := RIOR.GetOrElse(F.Constant1[error](readerio.Of[lawsEnv](-1)))
		assert.Equal(t, 1, def(RIOR.Of[lawsEnv](1))(envLaws)())
		assert.Equal(t, -1, def(RIOR.Left[lawsEnv, int](errLaws))(envLaws)())
	})

	t.Run("Alt is associative with Left as identity", func(t *testing.T) {
		alt := func(a, b RIOR.ReaderIOResult[lawsEnv, int]) RIOR.ReaderIOResult[lawsEnv, int] {
			return RIOR.MonadAlt(a, F.Constant(b))
		}
		zero := RIOR.Left[lawsEnv, int](errLaws)
		for _, a := range lawSamples() {
			for _, b := range lawSamples() {
				for _, c := range lawSamples() {
					assert.True(t, eqi.Equals(alt(alt(a, b), c), alt(a, alt(b, c))))
				}
			}
			assert.True(t, eqi.Equals(alt(zero, a), a))
		}
	})

	t.Run("ApplicativeMonoid is associative with Of(empty) as identity", func(t *testing.T) {
		for _, m := range []RIOR.Monoid[lawsEnv, int]{
			RIOR.ApplicativeMonoid[lawsEnv](N.MonoidSum[int]()),
			RIOR.ApplicativeMonoidSeq[lawsEnv](N.MonoidSum[int]()),
			RIOR.ApplicativeMonoidPar[lawsEnv](N.MonoidSum[int]()),
		} {
			for _, a := range lawSamples() {
				for _, b := range lawSamples() {
					for _, c := range lawSamples() {
						assert.True(t, eqi.Equals(m.Concat(m.Concat(a, b), c), m.Concat(a, m.Concat(b, c))))
					}
				}
				assert.True(t, eqi.Equals(m.Concat(m.Empty(), a), a))
				assert.True(t, eqi.Equals(m.Concat(a, m.Empty()), a))
			}
		}
	})
}

func TestTraversableLaws_Success(t *testing.T) {
	eqa := RIORT.Eq(EQ.FromEquals(func(a, b []int) bool { return assert.ObjectsAreEqual(a, b) }), envLaws)
	as := []int{1, 2, 3}

	t.Run("traverse with Of equals Of", func(t *testing.T) {
		assert.True(t, eqa.Equals(RIOR.TraverseArray(RIOR.Of[lawsEnv, int])(as), RIOR.Of[lawsEnv](as)))
	})

	t.Run("Sequence equals Traverse of Identity", func(t *testing.T) {
		mas := []RIOR.ReaderIOResult[lawsEnv, int]{RIOR.Of[lawsEnv](1), RIOR.Asks(func(e lawsEnv) int { return e.Base })}
		assert.True(t, eqa.Equals(RIOR.SequenceArray(mas), RIOR.TraverseArray(F.Identity[RIOR.ReaderIOResult[lawsEnv, int]])(mas)))
		mas = append(mas, RIOR.Left[lawsEnv, int](errLaws))
		assert.True(t, eqa.Equals(RIOR.SequenceArray(mas), RIOR.TraverseArray(F.Identity[RIOR.ReaderIOResult[lawsEnv, int]])(mas)))
	})

	t.Run("TraverseReduceArray equals reduce after TraverseArray", func(t *testing.T) {
		h := func(a int) RIOR.ReaderIOResult[lawsEnv, int] {
			return RIOR.Asks(func(e lawsEnv) int { return a + e.Base })
		}
		sum := func(bs []int) int { return addInt(addInt(bs[0], bs[1]), bs[2]) }
		assert.True(t, eqi.Equals(
			RIOR.TraverseReduceArray(h, addInt, 0)(as),
			RIOR.Map[lawsEnv](sum)(RIOR.TraverseArray(h)(as)),
		))
		assert.True(t, eqi.Equals(
			RIOR.TraverseReduceArrayM(h, N.MonoidSum[int]())(as),
			RIOR.MonadTraverseReduceArray(as, h, addInt, 0),
		))
	})
}

func TestMonadMorphisms_Success(t *testing.T) {
	k := F.Flow2(utils.Double, RIOR.Of[lawsEnv, int])

	t.Run("FromIO preserves Of and Chain", func(t *testing.T) {
		iok := F.Flow2(utils.Double, io.Of[int])
		assert.True(t, eqi.Equals(RIOR.FromIO[lawsEnv](io.Of(3)), RIOR.Of[lawsEnv](3)))
		assert.True(t, eqi.Equals(
			RIOR.FromIO[lawsEnv](io.Chain(iok)(io.Of(3))),
			RIOR.Chain(F.Flow2(iok, RIOR.FromIO[lawsEnv, int]))(RIOR.FromIO[lawsEnv](io.Of(3))),
		))
	})

	t.Run("FromReader preserves Of and Chain", func(t *testing.T) {
		rk := func(a int) reader.Reader[lawsEnv, int] { return func(e lawsEnv) int { return a + e.Base } }
		assert.True(t, eqi.Equals(RIOR.FromReader(reader.Of[lawsEnv](3)), RIOR.Of[lawsEnv](3)))
		assert.True(t, eqi.Equals(
			RIOR.FromReader(reader.Chain(rk)(reader.Of[lawsEnv](3))),
			RIOR.Chain(F.Flow2(rk, RIOR.FromReader[lawsEnv, int]))(RIOR.FromReader(reader.Of[lawsEnv](3))),
		))
	})

	t.Run("FromEither preserves Of and Chain", func(t *testing.T) {
		ek := F.Flow2(utils.Double, result.Of[int])
		for _, r := range []RIOR.Result[int]{result.Of(3), result.Left[int](errLaws)} {
			assert.True(t, eqi.Equals(
				RIOR.FromEither[lawsEnv](result.Chain(ek)(r)),
				RIOR.Chain(F.Flow2(ek, RIOR.FromEither[lawsEnv, int]))(RIOR.FromEither[lawsEnv](r)),
			))
		}
		assert.True(t, eqi.Equals(RIOR.FromEither[lawsEnv](result.Of(3)), RIOR.Of[lawsEnv](3)))
	})

	t.Run("FromIOResult preserves Of and Chain", func(t *testing.T) {
		iok := F.Flow2(utils.Double, ioresult.Of[int])
		assert.True(t, eqi.Equals(RIOR.FromIOResult[lawsEnv](ioresult.Of(3)), RIOR.Of[lawsEnv](3)))
		assert.True(t, eqi.Equals(
			RIOR.FromIOResult[lawsEnv](ioresult.Chain(iok)(ioresult.Of(3))),
			RIOR.Chain(F.Flow2(iok, RIOR.FromIOResult[lawsEnv, int]))(RIOR.FromIOResult[lawsEnv](ioresult.Of(3))),
		))
	})

	t.Run("Local preserves Of and Chain", func(t *testing.T) {
		local := RIOR.Local[int](func(e lawsEnv) lawsEnv { return lawsEnv{Base: e.Base + 1} })
		assert.True(t, eqi.Equals(local(RIOR.Of[lawsEnv](3)), RIOR.Of[lawsEnv](3)))
		for _, s := range lawSamples() {
			assert.True(t, eqi.Equals(local(RIOR.Chain(k)(s)), RIOR.Chain(F.Flow2(k, local))(local(s))))
		}
	})
}

func TestLaziness_EdgeCases(t *testing.T) {
	t.Run("construction does not run effects", func(t *testing.T) {
		var log []string
		fa := counting(&log, "fa", 1)
		k := func(a int) RIOR.ReaderIOResult[lawsEnv, int] { return counting(&log, "k", a) }
		_ = F.Pipe6(
			fa,
			RIOR.Map[lawsEnv](utils.Double),
			RIOR.Chain(k),
			RIOR.ChainFirst(k),
			RIOR.Alt(F.Constant(fa)),
			RIOR.ChainFirstIOK[lawsEnv](F.Flow2(utils.Double, io.Of[int])),
			RIOR.Delay[lawsEnv, int](0),
		)
		_ = RIOR.MonadAp(RIOR.Of[lawsEnv](utils.Double), fa)
		_ = RIOR.Bracket(fa, k, func(int, RIOR.Result[int]) RIOR.ReaderIOResult[lawsEnv, int] { return fa })
		_ = RIOR.WithResource[int](fa, k)(k)
		_ = RIOR.TraverseArray(k)([]int{1, 2, 3})
		_ = RIOR.ReduceArray[lawsEnv](addInt, 0)([]RIOR.ReaderIOResult[lawsEnv, int]{fa, fa})
		_ = RIOR.Memoize(fa)
		_ = RIOR.Defer(func() RIOR.ReaderIOResult[lawsEnv, int] { recordEffect(&log, "gen"); return fa })
		_ = RIOR.Bind(F.Curry2(func(b int, a int) int { return a + b }), k)(fa)
		assert.Empty(t, log)
	})

	t.Run("building the IO with an environment does not run effects", func(t *testing.T) {
		var log []string
		fa := counting(&log, "fa", 1)
		_ = RIOR.Chain(func(a int) RIOR.ReaderIOResult[lawsEnv, int] { return counting(&log, "k", a) })(fa)(envLaws)
		assert.Empty(t, log)
	})
}

func TestEffects_Integration(t *testing.T) {
	t.Run("effects run exactly once in sequence order", func(t *testing.T) {
		var log []string
		k := func(a int) RIOR.ReaderIOResult[lawsEnv, int] { return counting(&log, "k", a+1) }
		prog := F.Pipe2(counting(&log, "fa", 1), RIOR.Chain(k), RIOR.ChainFirst(k))
		assert.Equal(t, result.Of(2), run(prog))
		assert.Equal(t, []string{"fa", "k", "k"}, log)
	})

	t.Run("MonadApSeq runs the function before the value", func(t *testing.T) {
		var log []string
		fab := counting(&log, "fab", utils.Double)
		fa := counting(&log, "fa", 3)
		assert.Equal(t, result.Of(6), run(RIOR.MonadApSeq(fab, fa)))
		assert.Equal(t, []string{"fab", "fa"}, log)
	})

	t.Run("Memoize runs the effect once", func(t *testing.T) {
		var log []string
		m := RIOR.Memoize(counting(&log, "fa", 1))
		assert.Equal(t, result.Of(1), run(m))
		assert.Equal(t, result.Of(1), run(m))
		assert.Equal(t, []string{"fa"}, log)
	})

	t.Run("Defer calls the generator on every run", func(t *testing.T) {
		var log []string
		d := RIOR.Defer(func() RIOR.ReaderIOResult[lawsEnv, int] { recordEffect(&log, "gen"); return counting(&log, "fa", 1) })
		run(d)
		run(d)
		assert.Equal(t, []string{"gen", "fa", "gen", "fa"}, log)
	})

	t.Run("Bracket releases after use, also on failure", func(t *testing.T) {
		var log []string
		release := func(int, RIOR.Result[int]) RIOR.ReaderIOResult[lawsEnv, int] { return counting(&log, "release", 0) }
		assert.Equal(t, result.Of(1), run(RIOR.Bracket(counting(&log, "acquire", 1), RIOR.Of[lawsEnv, int], release)))
		assert.Equal(t, []string{"acquire", "release"}, log)

		log = nil
		use := func(int) RIOR.ReaderIOResult[lawsEnv, int] { return failing[int](&log, "use") }
		assert.Equal(t, result.Left[int](errLaws), run(RIOR.Bracket(counting(&log, "acquire", 1), use, release)))
		assert.Equal(t, []string{"acquire", "use", "release"}, log)
	})

	t.Run("ReduceArray runs every element once", func(t *testing.T) {
		var log []string
		mas := []RIOR.ReaderIOResult[lawsEnv, int]{counting(&log, "a", 1), counting(&log, "b", 2)}
		assert.Equal(t, result.Of(3), run(RIOR.ReduceArray[lawsEnv](addInt, 0)(mas)))
		assert.ElementsMatch(t, []string{"a", "b"}, log)
	})
}

func TestShortCircuit_Failure(t *testing.T) {
	t.Run("Left skips subsequent computations", func(t *testing.T) {
		var log []string
		k := func(a int) RIOR.ReaderIOResult[lawsEnv, int] { return counting(&log, "k", a) }
		res := F.Pipe4(
			failing[int](&log, "fa"),
			RIOR.Chain(k),
			RIOR.ChainFirst(k),
			RIOR.ChainIOK[lawsEnv](F.Flow2(utils.Double, io.Of[int])),
			RIOR.Bind(F.Curry2(func(b int, a int) int { return a + b }), k),
		)
		assert.Equal(t, result.Left[int](errLaws), run(res))
		assert.Equal(t, []string{"fa"}, log)
	})

	t.Run("Alt does not run the alternative on success", func(t *testing.T) {
		var log []string
		res := RIOR.Alt(func() RIOR.ReaderIOResult[lawsEnv, int] { return counting(&log, "alt", 2) })(counting(&log, "fa", 1))
		assert.Equal(t, result.Of(1), run(res))
		assert.Equal(t, []string{"fa"}, log)
	})

	t.Run("Alt runs the alternative on failure", func(t *testing.T) {
		var log []string
		res := RIOR.Alt(func() RIOR.ReaderIOResult[lawsEnv, int] { return counting(&log, "alt", 2) })(failing[int](&log, "fa"))
		assert.Equal(t, result.Of(2), run(res))
		assert.Equal(t, []string{"fa", "alt"}, log)
	})

	t.Run("FilterOrElse turns rejected values into errors", func(t *testing.T) {
		filter := RIOR.FilterOrElse[lawsEnv](N.MoreThan(0), F.Constant1[int](errLaws))
		assert.Equal(t, result.Of(1), run(filter(RIOR.Of[lawsEnv](1))))
		assert.Equal(t, result.Left[int](errLaws), run(filter(RIOR.Of[lawsEnv](-1))))
	})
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
