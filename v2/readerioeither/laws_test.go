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

package readerioeither

import (
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	R "github.com/IBM/fp-go/v2/reader"
	RE "github.com/IBM/fp-go/v2/readereither"
	RIO "github.com/IBM/fp-go/v2/readerio"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

const lawEnv = 7

// run executes a ReaderIOEither against the fixed law environment.
func run[A any](m ReaderIOEither[int, string, A]) Either[string, A] {
	return m(lawEnv)()
}

// samples returns Right, environment-dependent and Left inputs used by the law tests.
func samples() []ReaderIOEither[int, string, int] {
	return []ReaderIOEither[int, string, int]{
		Of[int, string](1),
		Ask[int, string](),
		Left[int, int]("e"),
	}
}

func half(n int) ReaderIOEither[int, string, int] {
	return F.Ternary(func(n int) bool { return n%2 == 0 }, F.Flow2(N.Div(2), Of[int, string, int]), F.Constant1[int](Left[int, int]("odd")))(n)
}

func addEnv(n int) ReaderIOEither[int, string, int] {
	return Asks[string](N.Add(n))
}

func TestMonadLaws_EdgeCases(t *testing.T) {
	for _, m := range samples() {
		// right identity
		assert.Equal(t, run(m), run(MonadChain(m, Of[int, string, int])))
		// associativity
		assert.Equal(t,
			run(MonadChain(MonadChain(m, addEnv), half)),
			run(MonadChain(m, func(a int) ReaderIOEither[int, string, int] { return MonadChain(addEnv(a), half) })),
		)
		// Map == Chain . Of
		assert.Equal(t, run(MonadMap(m, N.Mul(3))), run(MonadChain(m, F.Flow2(N.Mul(3), Of[int, string, int]))))
		// Ap consistent with Chain
		fab := MonadMap(m, N.Add[int])
		for _, fa := range samples() {
			assert.Equal(t,
				run(MonadAp(fab, fa)),
				run(MonadChain(fab, func(f func(int) int) ReaderIOEither[int, string, int] { return MonadMap(fa, f) })),
			)
			assert.Equal(t, run(MonadAp(fab, fa)), run(MonadApSeq(fab, fa)))
			assert.Equal(t, run(MonadAp(fab, fa)), run(MonadApPar(fab, fa)))
			assert.Equal(t, run(MonadAp(fab, fa)), run(Ap[int](fa)(fab)))
		}
	}
	// left identity
	for _, a := range []int{1, 2} {
		assert.Equal(t, run(half(a)), run(MonadChain(Of[int, string](a), half)))
	}
}

func TestMonadCurriedVariants_EdgeCases(t *testing.T) {
	for _, m := range samples() {
		assert.Equal(t, run(MonadMap(m, N.Add(1))), run(Map[int, string](N.Add(1))(m)))
		assert.Equal(t, run(MonadMapTo(m, "x")), run(MapTo[int, string, int]("x")(m)))
		assert.Equal(t, run(MonadChain(m, half)), run(Chain(half)(m)))
		assert.Equal(t, run(MonadChainFirst(m, half)), run(ChainFirst(half)(m)))
		assert.Equal(t, MonadBiMap(m, S.Size, strconv.Itoa)(lawEnv)(), BiMap[int](S.Size, strconv.Itoa)(m)(lawEnv)())
		assert.Equal(t, run(MonadMapLeft(m, S.Append("!"))), run(MapLeft[int, int](S.Append("!"))(m)))
		alt := lazy.Of(Of[int, string](9))
		assert.Equal(t, run(MonadAlt(m, alt)), run(Alt(alt)(m)))
		ek := func(n int) Either[string, string] { return E.Of[string](strconv.Itoa(n)) }
		assert.Equal(t, run(MonadChainEitherK(m, ek)), run(ChainEitherK[int](ek)(m)))
		assert.Equal(t, run(MonadChainFirstEitherK(m, ek)), run(ChainFirstEitherK[int](ek)(m)))
		iok := func(n int) IO[string] { return io.Of(strconv.Itoa(n)) }
		assert.Equal(t, run(MonadChainIOK(m, iok)), run(ChainIOK[int, string](iok)(m)))
		assert.Equal(t, run(MonadChainFirstIOK(m, iok)), run(ChainFirstIOK[int, string](iok)(m)))
		ioek := func(n int) IOEither[string, string] { return IOE.Of[string](strconv.Itoa(n)) }
		assert.Equal(t, run(MonadChainIOEitherK(m, ioek)), run(ChainIOEitherK[int](ioek)(m)))
		assert.Equal(t, run(MonadChainFirstIOEitherK(m, ioek)), run(ChainFirstIOEitherK[int](ioek)(m)))
		assert.Equal(t, run(MonadChainFirstIOEitherK(m, ioek)), run(MonadTapIOEitherK(m, ioek)))
		assert.Equal(t, run(MonadChainFirstIOEitherK(m, ioek)), run(TapIOEitherK[int](ioek)(m)))
		rk := func(n int) Reader[int, int] { return N.Add(n) }
		assert.Equal(t, run(MonadChainReaderK(m, rk)), run(ChainReaderK[string](rk)(m)))
		rek := func(n int) ReaderEither[int, string, int] { return RE.Asks[string](N.Add(n)) }
		assert.Equal(t, run(MonadChainReaderEitherK(m, rek)), run(ChainReaderEitherK(rek)(m)))
		lk := func(e string) ReaderIOEither[int, string, int] { return Of[int, string](len(e)) }
		assert.Equal(t, run(MonadChainLeft(m, lk)), run(ChainLeft(lk)(m)))
		assert.Equal(t, run(MonadChainLeft(m, lk)), run(OrElse(lk)(m)))
		assert.Equal(t, run(MonadChainFirstLeft(m, lk)), run(ChainFirstLeft[int](lk)(m)))
		assert.Equal(t, run(MonadChainFirstLeft(m, lk)), run(TapLeft[int](lk)(m)))
		fl := MonadMap(m, N.Add[int])
		assert.Equal(t, run(MonadFlap(fl, 5)), run(Flap[int, string, int](5)(fl)))
		onLeft := func(e string) ReaderIO[int, int] { return RIO.Of[int](len(e)) }
		assert.Equal(t, MonadFold(m, onLeft, RIO.Of[int, int])(lawEnv)(), Fold(onLeft, RIO.Of[int, int])(m)(lawEnv)())
	}
}

func TestDerivedOps_Success(t *testing.T) {
	t.Run("ChainFirst keeps the original value but propagates the second error", func(t *testing.T) {
		assert.Equal(t, E.Right[string](4), run(MonadChainFirst(Of[int, string](4), half)))
		assert.Equal(t, E.Left[int]("odd"), run(MonadChainFirst(Of[int, string](3), half)))
	})

	t.Run("Bind and Let match their manual equivalents", func(t *testing.T) {
		set := F.Curry2(func(b, a int) [2]int { return [2]int{a, b} })
		for _, m := range samples() {
			manual := MonadChain(m, func(a int) ReaderIOEither[int, string, [2]int] {
				return MonadMap(addEnv(a), func(b int) [2]int { return set(b)(a) })
			})
			assert.Equal(t, run(manual), run(Bind(set, addEnv)(m)))
			assert.Equal(t, run(MonadMap(m, func(a int) [2]int { return set(a * 2)(a) })), run(Let[int, string](set, N.Mul(2))(m)))
			assert.Equal(t, run(MonadMap(m, func(a int) [2]int { return set(5)(a) })), run(LetTo[int, string](set, 5)(m)))
			assert.Equal(t, run(MonadMap(m, func(a int) [2]int { return set(a)(0) })), run(BindTo[int, string](func(a int) [2]int { return set(a)(0) })(m)))
			assert.Equal(t, run(Bind(set, F.Constant1[int](Ask[int, string]()))(m)), run(ApS(set, Ask[int, string]())(m)))
		}
	})

	t.Run("Fold hits the right branch", func(t *testing.T) {
		fold := Fold(F.Flow2(S.Prepend("L:"), RIO.Of[int, string]), F.Flow2(strconv.Itoa, F.Flow2(S.Prepend("R:"), RIO.Of[int, string])))
		assert.Equal(t, "R:1", fold(Of[int, string](1))(lawEnv)())
		assert.Equal(t, "L:e", fold(Left[int, int]("e"))(lawEnv)())
		assert.Equal(t, 1, GetOrElse(F.Constant1[string](RIO.Of[int](0)))(Of[int, string](1))(lawEnv)())
		assert.Equal(t, 0, GetOrElse(F.Constant1[string](RIO.Of[int](0)))(Left[int, int]("e"))(lawEnv)())
	})
}

func TestLiftMorphisms_Success(t *testing.T) {
	iof := func(n int) IO[int] { return io.Of(n + 1) }
	rf := func(n int) Reader[int, int] { return N.Add(n) }
	riof := func(n int) ReaderIO[int, int] { return RIO.Asks(N.Mul(n)) }
	ef := func(n int) Either[string, int] {
		return F.Ternary(N.MoreThan(5), F.Constant1[int](E.Left[int]("big")), E.Of[string, int])(n)
	}
	ioef := F.Flow2(ef, IOE.FromEither[string, int])
	ref := F.Flow2(ef, RE.FromEither[int, string, int])

	for _, a := range []int{1, 6} {
		// preserve Of
		assert.Equal(t, run(Of[int, string](a)), run(FromIO[int, string](io.Of(a))))
		assert.Equal(t, run(Of[int, string](a)), run(FromReader[string](R.Of[int](a))))
		assert.Equal(t, run(Of[int, string](a)), run(FromReaderIO[string](RIO.Of[int](a))))
		assert.Equal(t, run(Of[int, string](a)), run(FromEither[int](E.Of[string](a))))
		assert.Equal(t, run(Of[int, string](a)), run(FromIOEither[int](IOE.Of[string](a))))
		assert.Equal(t, run(Of[int, string](a)), run(FromReaderEither(RE.Of[int, string](a))))

		// preserve Chain
		assert.Equal(t, run(FromIO[int, string](io.Chain(iof)(io.Of(a)))), run(MonadChain(FromIO[int, string](io.Of(a)), F.Flow2(iof, FromIO[int, string, int]))))
		assert.Equal(t, run(FromReader[string](R.Chain(rf)(R.Of[int](a)))), run(MonadChain(FromReader[string](R.Of[int](a)), F.Flow2(rf, FromReader[string, int, int]))))
		assert.Equal(t, run(FromReaderIO[string](RIO.Chain(riof)(RIO.Of[int](a)))), run(MonadChain(FromReaderIO[string](RIO.Of[int](a)), F.Flow2(riof, FromReaderIO[string, int, int]))))
		assert.Equal(t, run(FromEither[int](E.Chain(ef)(E.Of[string](a)))), run(MonadChain(FromEither[int](E.Of[string](a)), F.Flow2(ef, FromEither[int, string, int]))))
		assert.Equal(t, run(FromIOEither[int](IOE.Chain(ioef)(IOE.Of[string](a)))), run(MonadChain(FromIOEither[int](IOE.Of[string](a)), F.Flow2(ioef, FromIOEither[int, string, int]))))
		assert.Equal(t, run(FromReaderEither(RE.Chain(ref)(RE.Of[int, string](a)))), run(MonadChain(FromReaderEither(RE.Of[int, string](a)), F.Flow2(ref, FromReaderEither[int, string, int]))))
	}
}

func TestAltLaws_Success(t *testing.T) {
	zero := Left[int, int]("zero")
	m := AltMonoid(lazy.Of(zero))
	for _, a := range samples() {
		// identity
		assert.Equal(t, run(a), run(m.Concat(m.Empty(), a)))
		assert.Equal(t, F.Ternary(E.IsLeft[string, int], F.Constant1[Either[string, int]](run(zero)), F.Identity[Either[string, int]])(run(a)), run(m.Concat(a, m.Empty())))
		for _, b := range samples() {
			for _, c := range samples() {
				// associativity
				assert.Equal(t, run(m.Concat(m.Concat(a, b), c)), run(m.Concat(a, m.Concat(b, c))))
			}
		}
	}

	am := ApplicativeMonoid[int, string](N.MonoidSum[int]())
	for _, a := range samples() {
		assert.Equal(t, run(a), run(am.Concat(am.Empty(), a)))
		assert.Equal(t, run(a), run(am.Concat(a, am.Empty())))
		for _, b := range samples() {
			assert.Equal(t, run(am.Concat(a, b)), run(ApplicativeMonoidSeq[int, string](N.MonoidSum[int]()).Concat(a, b)))
			assert.Equal(t, run(am.Concat(a, b)), run(ApplicativeMonoidPar[int, string](N.MonoidSum[int]()).Concat(a, b)))
			for _, c := range samples() {
				assert.Equal(t, run(am.Concat(am.Concat(a, b), c)), run(am.Concat(a, am.Concat(b, c))))
			}
		}
	}
}

func TestTraversableLaws_Success(t *testing.T) {
	as := []int{1, 2, 3}
	assert.Equal(t, run(Of[int, string](as)), run(TraverseArray(Of[int, string, int])(as)))
	assert.Equal(t, run(Of[int, string](map[string]int{"a": 1})), run(TraverseRecord[string](Of[int, string, int])(map[string]int{"a": 1})))

	ms := samples()
	assert.Equal(t, run(SequenceArray(ms)), run(TraverseArray(F.Identity[ReaderIOEither[int, string, int]])(ms)))
	rec := map[string]ReaderIOEither[int, string, int]{"a": ms[0], "b": ms[1]}
	assert.Equal(t, run(SequenceRecord(rec)), run(TraverseRecord[string](F.Identity[ReaderIOEither[int, string, int]])(rec)))
	assert.Equal(t, E.Right[string](map[string]int{"a": 1, "b": lawEnv}), run(SequenceRecord(rec)))
	assert.Equal(t, E.Left[[]int]("e"), run(SequenceArray(ms)))
}

func TestLaziness_EdgeCases(t *testing.T) {
	t.Run("construction runs no effects and execution runs each effect exactly once", func(t *testing.T) {
		tr := &tracer{}
		m := F.Pipe3(
			probe(tr, "a", E.Right[string](1)),
			Chain(func(a int) ReaderIOEither[int, string, int] { return probe(tr, "b", E.Right[string](a+1)) }),
			ChainFirst(func(a int) ReaderIOEither[int, string, int] { return probe(tr, "c", E.Right[string](a)) }),
			Map[int, string](N.Mul(10)),
		)
		assert.Empty(t, tr.get())
		ioe := m(0)
		assert.Equal(t, []string{"a:r"}, tr.get())
		assert.Equal(t, E.Right[string](20), ioe())
		assert.Equal(t, []string{"a:r", "a:io", "b:r", "b:io", "c:r", "c:io"}, tr.get())
	})

	t.Run("Chain short-circuits on Left", func(t *testing.T) {
		tr := &tracer{}
		m := MonadChain(probe(tr, "a", E.Left[int]("e")), func(a int) ReaderIOEither[int, string, int] { return probe(tr, "b", E.Right[string](a)) })
		assert.Equal(t, E.Left[int]("e"), m(0)())
		assert.Equal(t, []string{"a:r", "a:io"}, tr.get())
	})

	t.Run("Ap runs both effects exactly once", func(t *testing.T) {
		for _, ap := range []func(ReaderIOEither[int, string, func(int) int], ReaderIOEither[int, string, int]) ReaderIOEither[int, string, int]{
			MonadAp[int, string, int, int], MonadApSeq[int, string, int, int], MonadApPar[int, string, int, int],
		} {
			tr := &tracer{}
			m := ap(probe(tr, "f", E.Right[string](N.Add(1))), probe(tr, "a", E.Right[string](1)))
			assert.Empty(t, tr.get())
			assert.Equal(t, E.Right[string](2), m(0)())
			assert.ElementsMatch(t, []string{"f:r", "f:io", "a:r", "a:io"}, tr.get())
		}
	})

	t.Run("ApSeq runs the function effect first", func(t *testing.T) {
		tr := &tracer{}
		assert.Equal(t, E.Right[string](2), MonadApSeq(probe(tr, "f", E.Right[string](N.Add(1))), probe(tr, "a", E.Right[string](1)))(0)())
		assert.Equal(t, []string{"f:r", "a:r", "f:io", "a:io"}, tr.get())
	})

	t.Run("Alt evaluates the alternative only on Left", func(t *testing.T) {
		tr := &tracer{}
		second := func() ReaderIOEither[int, string, int] { tr.add("second"); return Of[int, string](2) }
		assert.Equal(t, E.Right[string](1), MonadAlt(Of[int, string](1), second)(0)())
		assert.Empty(t, tr.get())
		assert.Equal(t, E.Right[string](2), MonadAlt(Left[int, int]("e"), second)(0)())
		assert.Equal(t, []string{"second"}, tr.get())
	})

	t.Run("Defer creates a fresh computation per execution, Memoize runs once", func(t *testing.T) {
		count := 0
		gen := func() ReaderIOEither[int, string, int] { countEffect(&count); return Of[int, string](count) }
		d := Defer(gen)
		assert.Equal(t, 0, count)
		assert.Equal(t, E.Right[string](1), d(0)())
		assert.Equal(t, E.Right[string](2), d(0)())

		runs := 0
		mem := Memoize(func(r int) IOEither[string, int] {
			return func() Either[string, int] { countEffect(&runs); return E.Right[string](r) }
		})
		assert.Equal(t, E.Right[string](1), mem(1)())
		assert.Equal(t, E.Right[string](1), mem(2)())
		assert.Equal(t, 1, runs)
	})
}

func TestEq_Success(t *testing.T) {
	eq := Eq[int](E.Eq(EQ.FromStrictEquals[string](), EQ.FromStrictEquals[int]()))(lawEnv)
	assert.True(t, eq.Equals(Ask[int, string](), Of[int, string](lawEnv)))
	assert.False(t, eq.Equals(Ask[int, string](), Left[int, int]("e")))
	assert.True(t, FromStrictEquals[int, string, int]()(lawEnv).Equals(Left[int, int]("e"), Left[int, int]("e")))
}
