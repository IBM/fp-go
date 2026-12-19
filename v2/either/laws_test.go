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

package either_test

import (
	"slices"
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	ET "github.com/IBM/fp-go/v2/either/testing"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	ST "github.com/IBM/fp-go/v2/semigroup/testing"
	S "github.com/IBM/fp-go/v2/string"
	T "github.com/IBM/fp-go/v2/tuple"
	"github.com/stretchr/testify/assert"
)

type (
	lawEither = E.Either[string, int]
)

var (
	eqInt    = E.FromStrictEquals[string, int]()
	eqString = E.FromStrictEquals[string, string]()

	lawData = []lawEither{
		E.Left[int]("a"),
		E.Right[string](0),
		E.Left[int]("b"),
		E.Right[string](1),
		E.Right[string](-7),
	}

	// half fails for odd numbers, so chains can produce a Left
	half = func(n int) lawEither {
		if n%2 != 0 {
			return E.Left[int]("odd " + strconv.Itoa(n))
		}
		return E.Right[string](n / 2)
	}
	positive = func(n int) lawEither {
		if n <= 0 {
			return E.Left[int]("not positive")
		}
		return E.Right[string](n)
	}
)

func TestMonadLaws_Success(t *testing.T) {
	t.Run("either/testing monad laws", func(t *testing.T) {
		laws := ET.AssertLaws(t,
			EQ.FromStrictEquals[string](),
			EQ.FromStrictEquals[int](),
			EQ.FromStrictEquals[string](),
			EQ.FromStrictEquals[bool](),
			strconv.Itoa,
			S.IsNonEmpty,
		)
		for i := range 5 {
			assert.True(t, laws(i-2))
		}
	})

	t.Run("functor identity and composition", func(t *testing.T) {
		f := N.Mul(3)
		g := N.Add(1)
		for _, fa := range lawData {
			assert.True(t, eqInt.Equals(fa, E.Map[string](F.Identity[int])(fa)))
			assert.True(t, eqInt.Equals(
				E.Map[string](F.Flow2(f, g))(fa),
				F.Pipe2(fa, E.Map[string](f), E.Map[string](g)),
			))
		}
	})

	t.Run("left and right identity", func(t *testing.T) {
		for i := range 6 {
			assert.True(t, eqInt.Equals(half(i), E.Chain(half)(E.Of[string](i))))
		}
		for _, fa := range lawData {
			assert.True(t, eqInt.Equals(fa, E.Chain(E.Of[string, int])(fa)))
		}
	})

	t.Run("chain associativity", func(t *testing.T) {
		for _, fa := range lawData {
			assert.True(t, eqInt.Equals(
				F.Pipe2(fa, E.Chain(half), E.Chain(positive)),
				E.Chain(F.Flow2(half, E.Chain(positive)))(fa),
			))
		}
	})

	t.Run("map is chain of of", func(t *testing.T) {
		f := N.Mul(5)
		for _, fa := range lawData {
			assert.True(t, eqInt.Equals(E.Map[string](f)(fa), E.Chain(F.Flow2(f, E.Of[string, int]))(fa)))
		}
	})

	t.Run("ap is consistent with chain", func(t *testing.T) {
		fabs := []E.Either[string, func(int) int]{
			E.Left[func(int) int]("fab"),
			E.Right[string](N.Mul(2)),
		}
		for _, fab := range fabs {
			for _, fa := range lawData {
				expected := E.MonadChain(fab, func(f func(int) int) lawEither {
					return E.MonadMap(fa, f)
				})
				assert.True(t, eqInt.Equals(expected, E.MonadAp(fab, fa)))
				assert.True(t, eqInt.Equals(expected, E.Ap[int](fa)(fab)))
			}
		}
	})

	t.Run("applicative homomorphism and interchange", func(t *testing.T) {
		f := N.Mul(7)
		for i := range 4 {
			assert.True(t, eqInt.Equals(E.Of[string](f(i)), E.MonadAp(E.Of[string](f), E.Of[string](i))))
			fab := E.Of[string](f)
			assert.True(t, eqInt.Equals(
				E.MonadAp(fab, E.Of[string](i)),
				E.MonadAp(E.Of[string](func(g func(int) int) int { return g(i) }), fab),
			))
		}
	})
}

func TestMonadLaws_Failure(t *testing.T) {
	t.Run("ap returns the first Left", func(t *testing.T) {
		assert.Equal(t, E.Left[int]("fab"), E.MonadAp(E.Left[func(int) int]("fab"), E.Left[int]("fa")))
		assert.Equal(t, E.Left[int]("fa"), E.MonadAp(E.Right[string](N.Mul(2)), E.Left[int]("fa")))
	})
}

func TestAltLaws_Success(t *testing.T) {
	t.Run("alt associativity", func(t *testing.T) {
		for _, a := range lawData {
			for _, b := range lawData {
				for _, c := range lawData {
					assert.True(t, eqInt.Equals(
						E.MonadAlt(E.MonadAlt(a, F.Constant(b)), F.Constant(c)),
						E.MonadAlt(a, F.Constant(E.MonadAlt(b, F.Constant(c)))),
					))
					assert.True(t, eqInt.Equals(
						F.Pipe2(a, E.Alt(F.Constant(b)), E.Alt(F.Constant(c))),
						E.MonadAlt(a, F.Constant(E.MonadAlt(b, F.Constant(c)))),
					))
				}
			}
		}
	})

	t.Run("alt distributes over map", func(t *testing.T) {
		f := N.Add(10)
		for _, a := range lawData {
			for _, b := range lawData {
				assert.True(t, eqInt.Equals(
					E.Map[string](f)(E.MonadAlt(a, F.Constant(b))),
					E.MonadAlt(E.Map[string](f)(a), F.Constant(E.Map[string](f)(b))),
				))
			}
		}
	})

	t.Run("alt does not evaluate the alternative for Right", func(t *testing.T) {
		called := false
		that := func() lawEither {
			called = true
			return E.Right[string](0)
		}
		assert.Equal(t, E.Right[string](1), E.MonadAlt(E.Right[string](1), that))
		assert.Equal(t, E.Right[string](1), E.Alt(that)(E.Right[string](1)))
		assert.Equal(t, E.Right[string](1), E.AltW[string](that)(E.Right[string](1)))
		assert.False(t, called)
	})
}

func TestSemigroupMonoidLaws_Success(t *testing.T) {
	zero := F.Constant(E.Left[int]("zero"))
	// identity of the alt based monoids only holds up to the choice of the Left value
	rightData := []lawEither{E.Right[string](0), E.Right[string](1), E.Right[string](-7)}

	t.Run("alt semigroup", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, E.AltSemigroup[string, int]())(lawData))
	})

	t.Run("apply semigroup", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, E.ApplySemigroup[string](N.SemigroupSum[int]()))(lawData))
	})

	t.Run("applicative monoid", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, E.ApplicativeMonoid[string](N.MonoidSum[int]()))(lawData))
	})

	t.Run("first and last monoid", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, E.FirstMonoid(zero))(lawData))
		assert.True(t, ST.AssertLaws(t, E.LastMonoid(zero))(lawData))
		assert.True(t, MT.AssertLaws(t, E.FirstMonoid(zero))(rightData))
		assert.True(t, MT.AssertLaws(t, E.LastMonoid(zero))(rightData))
	})

	t.Run("alt monoid", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, E.AltMonoid(zero))(lawData))
		assert.True(t, MT.AssertLaws(t, E.AltMonoid(zero))(rightData))
	})

	t.Run("alternative monoid", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, E.AlternativeMonoid[string](N.MonoidSum[int]()))(lawData))
	})
}

func TestTraverseLaws_Success(t *testing.T) {
	arrays := [][]int{nil, {1}, {1, 2, 3}, {0, -1, 4}}

	t.Run("array traverse with of is of", func(t *testing.T) {
		for _, as := range arrays {
			assert.Equal(t, E.Of[string](as), E.TraverseArray(E.Of[string, int])(as))
			assert.Equal(t, E.Of[string](as), E.TraverseArrayWithIndex(F.Ignore1of2[int](E.Of[string, int]))(as))
			assert.Equal(t, E.Of[string](as), E.TraversableArray[string, int, int]()(E.Of[string, int])(as))
		}
	})

	t.Run("array sequence is traverse identity", func(t *testing.T) {
		for _, as := range arrays {
			for _, f := range []func(int) lawEither{half, positive} {
				eas := make([]lawEither, len(as))
				for i, a := range as {
					eas[i] = f(a)
				}
				assert.Equal(t, E.TraverseArray(f)(as), E.SequenceArray(eas))
				assert.Equal(t, E.TraverseArray(F.Identity[lawEither])(eas), E.SequenceArray(eas))
			}
		}
	})

	t.Run("record traverse with of is of", func(t *testing.T) {
		r := map[string]int{"a": 1, "b": 2}
		assert.Equal(t, E.Of[string](r), E.TraverseRecord[string](E.Of[string, int])(r))
		assert.Equal(t, E.Of[string](r), E.TraverseRecordWithIndex(F.Ignore1of2[string](E.Of[string, int]))(r))
		assert.Equal(t, E.Of[string](r), E.TraversableRecord[string, string, int, int]()(E.Of[string, int])(r))
	})

	t.Run("record sequence is traverse identity", func(t *testing.T) {
		for _, r := range []map[string]int{{}, {"a": 2, "b": 4}, {"a": 1}} {
			er := make(map[string]lawEither, len(r))
			for k, v := range r {
				er[k] = half(v)
			}
			assert.Equal(t, E.TraverseRecord[string](half)(r), E.SequenceRecord(er))
			assert.Equal(t, E.TraverseRecord[string](F.Identity[lawEither])(er), E.SequenceRecord(er))
		}
	})

	t.Run("seq traverse with of is of", func(t *testing.T) {
		res := E.TraverseSeq(E.Of[string, int])(slices.Values([]int{1, 2, 3}))
		assert.Equal(t, E.Of[string]([]int{1, 2, 3}), E.Map[string](slices.Collect[int])(res))
		seqRes := E.SequenceSeq(slices.Values([]lawEither{E.Right[string](1), E.Right[string](2)}))
		assert.Equal(t, E.Of[string]([]int{1, 2}), E.Map[string](slices.Collect[int])(seqRes))
	})

	t.Run("tuple traverse with of is of", func(t *testing.T) {
		tup := T.MakeTuple2(1, "x")
		assert.Equal(t, E.Of[string](tup), E.TraverseTuple2(E.Of[string, int], E.Of[string, string])(tup))
		assert.Equal(t, E.Of[string](tup), E.SequenceTuple2(T.MakeTuple2(E.Of[string](1), E.Of[string]("x"))))
		assert.Equal(t, E.Of[string](tup), E.SequenceT2(E.Of[string](1), E.Of[string]("x")))
	})

	t.Run("either traverse with option of is option of", func(t *testing.T) {
		trav := E.Traverse[int](O.Of[lawEither], O.Map[int, lawEither])
		seq := E.Sequence(O.Of[lawEither], O.Map[int, lawEither])
		for _, fa := range lawData {
			assert.Equal(t, O.Of(fa), trav(O.Of[int])(fa))
			assert.Equal(t, trav(O.Of[int])(fa), seq(E.Map[string](O.Of[int])(fa)))
		}
	})
}

func TestTraverseLaws_Failure(t *testing.T) {
	t.Run("array traverse stops at first Left", func(t *testing.T) {
		calls := 0
		f := func(n int) lawEither {
			calls++
			return half(n)
		}
		assert.Equal(t, E.Left[[]int]("odd 3"), E.TraverseArray(f)([]int{2, 3, 4, 5}))
		assert.Equal(t, 2, calls)
	})

	t.Run("seq traverse stops at first Left", func(t *testing.T) {
		calls := 0
		f := func(n int) lawEither {
			calls++
			return half(n)
		}
		res := E.TraverseSeq(f)(slices.Values([]int{2, 3, 4, 5}))
		assert.True(t, E.IsLeft(res))
		assert.Equal(t, 2, calls)
	})

	t.Run("tuple sequence returns first Left", func(t *testing.T) {
		assert.Equal(t, E.Left[T.Tuple2[int, string]]("a"), E.SequenceT2(E.Left[int]("a"), E.Left[string]("b")))
	})
}

func TestDerivedOps_Success(t *testing.T) {
	t.Run("chain first keeps the original value", func(t *testing.T) {
		for _, fa := range lawData {
			expected := E.MonadChain(fa, func(a int) lawEither { return E.MonadMap(half(a), F.Constant1[int](a)) })
			assert.Equal(t, expected, E.ChainFirst(half)(fa))
			assert.Equal(t, expected, E.MonadChainFirst(fa, half))
		}
	})

	t.Run("bind let and aps match manual equivalents", func(t *testing.T) {
		type state struct{ x, y int }
		setX := func(x int) func(state) state { return func(s state) state { s.x = x; return s } }
		setY := func(y int) func(state) state { return func(s state) state { s.y = y; return s } }
		for _, fa := range lawData {
			start := E.MonadMap(fa, func(x int) state { return state{x: x} })
			manual := E.MonadChain(start, func(s state) E.Either[string, state] {
				return E.MonadMap(half(s.x), func(y int) state { return state{s.x, y} })
			})
			assert.Equal(t, manual, E.Bind(setY, func(s state) lawEither { return half(s.x) })(start))
			assert.Equal(t, E.MonadMap(start, func(s state) state { return state{s.x, s.x + 1} }),
				E.Let[string](setY, func(s state) int { return s.x + 1 })(start))
			assert.Equal(t, E.MonadMap(start, func(s state) state { return state{s.x, 9} }),
				E.LetTo[string](setY, 9)(start))
			assert.Equal(t, start, E.BindTo[string](func(x int) state { return state{x: x} })(fa))
			for _, fb := range lawData {
				manualAp := E.MonadChain(start, func(s state) E.Either[string, state] {
					return E.MonadMap(fb, func(y int) state { return state{s.x, y} })
				})
				assert.Equal(t, manualAp, E.ApS(setY, fb)(start))
			}
		}
		assert.Equal(t, E.Right[string](state{1, 2}), F.Pipe2(
			E.Do[string](state{}),
			E.Bind(setX, F.Constant1[state](E.Right[string](1))),
			E.Bind(setY, func(s state) lawEither { return E.Right[string](s.x + 1) }),
		))
	})

	t.Run("fold hits the right branch", func(t *testing.T) {
		fold := E.Fold(S.Format[string]("left %s"), S.Format[int]("right %d"))
		assert.Equal(t, "left a", fold(E.Left[int]("a")))
		assert.Equal(t, "right 1", fold(E.Of[string](1)))
		assert.Equal(t, "right 1", E.MonadFold(E.Of[string](1), S.Format[string]("left %s"), S.Format[int]("right %d")))
	})

	t.Run("flap applies the value", func(t *testing.T) {
		assert.Equal(t, E.Right[string](6), E.Flap[string, int](3)(E.Right[string](N.Mul(2))))
		assert.Equal(t, E.Left[int]("e"), E.MonadFlap(E.Left[func(int) int]("e"), 3))
	})

	t.Run("bimap maplefts and swap", func(t *testing.T) {
		assert.Equal(t, E.Right[int]("1"), E.BiMap(S.Size, strconv.Itoa)(E.Right[string](1)))
		assert.Equal(t, E.Left[string](2), E.BiMap(S.Size, strconv.Itoa)(E.Left[int]("ab")))
		assert.Equal(t, E.Left[int](2), E.MapLeft[int](S.Size)(E.Left[int]("ab")))
		assert.Equal(t, E.Left[string](1), E.Swap(E.Right[string](1)))
		assert.Equal(t, E.Right[int]("a"), E.Swap(E.Left[int]("a")))
	})

	t.Run("map to and chain to", func(t *testing.T) {
		assert.Equal(t, E.Right[string]("x"), E.MapTo[string, int]("x")(E.Right[string](1)))
		assert.Equal(t, E.Left[string]("e"), E.MapTo[string, int]("x")(E.Left[int]("e")))
		assert.Equal(t, E.Right[string]("x"), E.ChainTo[int](E.Right[string]("x"))(E.Left[int]("e")))
	})

	t.Run("option conversions", func(t *testing.T) {
		onNone := F.Constant("none")
		assert.Equal(t, E.Right[string](1), E.FromOption[int](onNone)(O.Some(1)))
		assert.Equal(t, E.Left[int]("none"), E.FromOption[int](onNone)(O.None[int]()))
		assert.Equal(t, O.Some(1), E.ToOption(E.Right[string](1)))
		assert.Equal(t, O.None[int](), E.ToOption(E.Left[int]("e")))
		assert.Equal(t, E.Right[string](2), E.ChainOptionK[int, int](onNone)(O.Some[int])(E.Right[string](2)))
		assert.Equal(t, E.Left[int]("none"), E.MonadChainOptionK(onNone, E.Right[string](2), F.Constant1[int](O.None[int]())))
	})
}

func TestDerivedOps_Failure(t *testing.T) {
	t.Run("Left short-circuits and f is not called", func(t *testing.T) {
		called := 0
		f := func(n int) int { called++; return n }
		k := func(n int) lawEither { called++; return E.Right[string](n) }
		l := E.Left[int]("e")

		assert.Equal(t, l, E.Map[string](f)(l))
		assert.Equal(t, l, E.MonadMap(l, f))
		assert.Equal(t, l, E.Chain(k)(l))
		assert.Equal(t, l, E.MonadChain(l, k))
		assert.Equal(t, l, E.ChainFirst(k)(l))
		assert.Equal(t, l, E.MonadChainFirst(l, k))
		assert.Equal(t, l, E.Bind(func(int) func(int) int { return f }, k)(l))
		assert.Equal(t, l, E.Let[string](func(int) func(int) int { return f }, f)(l))
		assert.Equal(t, l, E.FilterOrElse(func(int) bool { called++; return true }, func(int) string { return "" })(l))
		assert.Equal(t, E.Left[string]("e"), E.MonadBiMap(l, F.Identity[string], strconv.Itoa))
		assert.Equal(t, E.Left[int]("e"), E.MonadExtend(l, func(lawEither) int { called++; return 0 }))
		assert.Equal(t, 0, called)
	})

	t.Run("chain first propagates the Left of f", func(t *testing.T) {
		assert.Equal(t, E.Left[int]("odd 3"), E.ChainFirst(half)(E.Right[string](3)))
	})
}
