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

package itereither

import (
	"fmt"
	"slices"
	"sync/atomic"
	"testing"

	RA "github.com/IBM/fp-go/v2/array"
	ET "github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/IBM/fp-go/v2/iterator/iter"
	N "github.com/IBM/fp-go/v2/number"
	LN "github.com/IBM/fp-go/v2/optics/lens"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

// seqEq compares two SeqEither values by collecting them into slices.
func seqEq[A comparable]() EQ.Eq[SeqEither[string, A]] {
	inner := RA.Eq(ET.FromStrictEquals[string, A]())
	return EQ.FromEquals(func(x, y SeqEither[string, A]) bool {
		return inner.Equals(slices.Collect(x), slices.Collect(y))
	})
}

// counting wraps the given elements in a SeqEither that counts consumed elements.
func counting(n *atomic.Int32, es ...Either[string, int]) SeqEither[string, int] {
	return func(yield func(Either[string, int]) bool) {
		for _, e := range es {
			n.Add(1)
			if !yield(e) {
				return
			}
		}
	}
}

// mixed is a sequence with a Left in the middle.
func mixed() SeqEither[string, int] {
	return iter.From(ET.Right[string](1), ET.Left[int]("e"), ET.Right[string](3))
}

// expand is a Kleisli arrow that produces several elements, including a Left.
func expand(n int) SeqEither[string, int] {
	return iter.From(ET.Right[string](n), ET.Left[int](fmt.Sprintf("x%d", n)), ET.Right[string](n*10))
}

func halve(n int) SeqEither[string, int] {
	if n%2 == 0 {
		return Right[string](n / 2)
	}
	return iter.From(ET.Right[string](n), ET.Left[int]("odd"))
}

func sorted(es []Either[string, int]) []string {
	return slices.Sorted(slices.Values(RA.Map(func(e Either[string, int]) string { return fmt.Sprint(e) })(es)))
}

func TestMonadLaws_Success(t *testing.T) {
	laws := L.AssertLaws(t,
		seqEq[bool](),
		seqEq[int](),
		seqEq[string](),

		Of[string, bool],
		Of[string, int],
		Of[string, string],

		Of[string, func(bool) bool],
		Of[string, func(bool) int],
		Of[string, func(int) string],
		Of[string, func(func(bool) int) int],

		MonadMap[string, bool, bool],
		MonadMap[string, bool, int],
		MonadMap[string, bool, string],
		MonadMap[string, int, string],

		MonadMap[string, func(int) string, func(func(bool) int) func(bool) string],

		MonadChain[string, bool, bool],
		MonadChain[string, bool, int],
		MonadChain[string, bool, string],
		MonadChain[string, int, string],

		MonadAp[bool, string, bool],
		MonadAp[int, string, bool],
		MonadAp[string, string, int],
		MonadAp[string, string, bool],

		MonadAp[int, string, func(bool) int],
		MonadAp[func(bool) string, string, func(bool) int],

		func(b bool) int {
			if b {
				return 1
			}
			return 0
		},
		S.Format[int]("%d"),
	)

	assert.True(t, laws(true))
	assert.True(t, laws(false))
}

func TestMonadLaws_Integration(t *testing.T) {
	eq := seqEq[int]()
	variants := map[string]func(Kleisli[string, int, int]) Operator[string, int, int]{
		"Chain":    Chain[string, int, int],
		"ChainSeq": ChainSeq[string, int, int],
		"ChainPar": ChainPar[string, int, int],
	}

	for name, chain := range variants {
		t.Run(name+" left identity", func(t *testing.T) {
			for i := range 5 {
				assert.True(t, eq.Equals(chain(expand)(Of[string](i)), expand(i)))
			}
		})
		t.Run(name+" right identity", func(t *testing.T) {
			assert.True(t, eq.Equals(chain(Of[string, int])(mixed()), mixed()))
		})
		t.Run(name+" associativity", func(t *testing.T) {
			lhs := F.Pipe2(mixed(), chain(expand), chain(halve))
			rhs := chain(F.Flow2(expand, chain(halve)))(mixed())
			assert.True(t, eq.Equals(lhs, rhs))
		})
	}

	t.Run("functor identity and composition", func(t *testing.T) {
		assert.True(t, eq.Equals(Map[string](F.Identity[int])(mixed()), mixed()))
		assert.True(t, eq.Equals(
			F.Pipe2(mixed(), Map[string](N.Add(1)), Map[string](N.Mul(2))),
			Map[string](F.Flow2(N.Add(1), N.Mul(2)))(mixed()),
		))
	})

	t.Run("Map == Chain after Of", func(t *testing.T) {
		assert.True(t, eq.Equals(
			Map[string](N.Mul(2))(mixed()),
			Chain(F.Flow2(N.Mul(2), Of[string, int]))(mixed()),
		))
	})

	// Ap is the composition of the Seq and Either applicatives: every element of
	// fab is combined with every element of fa, so a Left function yields one Left
	// per value (unlike the Chain-derived Ap, which yields a single Left).
	t.Run("Ap is the composed applicative", func(t *testing.T) {
		fab := iter.From(ET.Right[string](N.Add(1)), ET.Left[func(int) int]("f"), ET.Right[string](N.Mul(2)))
		expected := iter.MonadChain(fab, func(ef Either[string, func(int) int]) Seq[Either[string, int]] {
			return iter.MonadMap(mixed(), F.Bind1st(ET.MonadAp[int, string, int], ef))
		})
		assert.Len(t, collectEithers(expected), 9)
		assert.True(t, eq.Equals(
			MonadChain(Of[string](N.Add(1)), F.Bind1st(MonadMap[string, int, int], mixed())),
			MonadAp(Of[string](N.Add(1)), mixed()),
		))
		assert.True(t, eq.Equals(MonadAp(fab, mixed()), expected))
		assert.True(t, eq.Equals(MonadApSeq(fab, mixed()), expected))
		assert.True(t, eq.Equals(MonadApPar(fab, mixed()), expected))
		assert.True(t, eq.Equals(Ap[int](mixed())(fab), expected))
		assert.True(t, eq.Equals(ApSeq[int](mixed())(fab), expected))
		assert.True(t, eq.Equals(ApPar[int](mixed())(fab), expected))
	})

	t.Run("MonadX equals X", func(t *testing.T) {
		assert.True(t, eq.Equals(MonadChain(mixed(), expand), Chain(expand)(mixed())))
		assert.True(t, eq.Equals(MonadChainSeq(mixed(), expand), ChainSeq(expand)(mixed())))
		assert.True(t, eq.Equals(MonadChainPar(mixed(), expand), ChainPar(expand)(mixed())))
		assert.Equal(t, sorted(collectEithers(MonadMergeMap(mixed(), expand))), sorted(collectEithers(MergeMap(expand)(mixed()))))
		assert.True(t, eq.Equals(MonadMapLeft(mixed(), S.Prepend("p")), MapLeft[int](S.Prepend("p"))(mixed())))
		assert.True(t, eq.Equals(MonadChainLeft(mixed(), expand2), ChainLeft(expand2)(mixed())))
		assert.True(t, eq.Equals(MonadChainFirstLeft(mixed(), expand2), ChainFirstLeft[int](expand2)(mixed())))
		assert.True(t, eq.Equals(MonadAlt(mixed(), F.Constant(mixed())), Alt(F.Constant(mixed()))(mixed())))
		assert.True(t, eq.Equals(MonadChainFirst(mixed(), expand), ChainFirst(expand)(mixed())))
		assert.True(t, eq.Equals(MonadFilter(mixed(), N.MoreThan(1)), Filter[string](N.MoreThan(1))(mixed())))
	})

	t.Run("MergeMap is a permutation of Chain", func(t *testing.T) {
		assert.Equal(t, sorted(collectEithers(Chain(expand)(mixed()))), sorted(collectEithers(MergeMap(expand)(mixed()))))
	})
}

// expand2 recovers each error into two elements.
func expand2(e string) SeqEither[string, int] {
	return iter.From(ET.Right[string](len(e)), ET.Left[int]("r"+e))
}

func TestLeftSemantics_Success(t *testing.T) {
	t.Run("Left replaces only its element in Map and Chain", func(t *testing.T) {
		assert.Equal(t,
			[]Either[string, int]{ET.Right[string](2), ET.Left[int]("e"), ET.Right[string](6)},
			collectEithers(Map[string](N.Mul(2))(mixed())))
		assert.Equal(t,
			[]Either[string, int]{
				ET.Right[string](1), ET.Left[int]("x1"), ET.Right[string](10),
				ET.Left[int]("e"),
				ET.Right[string](3), ET.Left[int]("x3"), ET.Right[string](30),
			},
			collectEithers(Chain(expand)(mixed())))
	})

	t.Run("ChainEitherK continues after a produced Left", func(t *testing.T) {
		assert.Equal(t,
			[]Either[string, int]{ET.Left[int]("odd"), ET.Left[int]("e"), ET.Left[int]("odd")},
			collectEithers(ChainEitherK(func(n int) Either[string, int] {
				return ET.FromPredicate(func(n int) bool { return n%2 == 0 }, F.Constant1[int]("odd"))(n)
			})(mixed())))
	})

	t.Run("TakeUntilLeft stops after the first Left", func(t *testing.T) {
		var n atomic.Int32
		assert.Equal(t,
			[]Either[string, int]{ET.Right[string](1), ET.Left[int]("e")},
			collectEithers(StopOnLeft(counting(&n, ET.Right[string](1), ET.Left[int]("e"), ET.Right[string](3)))))
		assert.Equal(t, int32(2), n.Load())
	})

	t.Run("Reduce and Collect stop consuming at the first Left", func(t *testing.T) {
		var n atomic.Int32
		src := counting(&n, ET.Right[string](1), ET.Left[int]("e"), ET.Right[string](3))
		assert.Equal(t, ET.Left[int]("e"), Reduce[string](sum, 0)(src)())
		assert.Equal(t, int32(2), n.Load())
		assert.Equal(t, ET.Left[[]int]("e"), Collect(src)())
		assert.Equal(t, int32(4), n.Load())
	})
}

func TestLaziness_Success(t *testing.T) {
	t.Run("operators do not consume at construction", func(t *testing.T) {
		var n atomic.Int32
		src := counting(&n, ET.Right[string](1), ET.Left[int]("e"), ET.Right[string](3))
		_ = Map[string](N.Mul(2))(src)
		_ = Chain(expand)(src)
		_ = ChainSeq(expand)(src)
		_ = ChainPar(expand)(src)
		_ = MergeMap(expand)(src)
		_ = Ap[int](src)(Of[string](N.Add(1)))
		_ = ChainLeft(expand2)(src)
		_ = TapLeft[int](expand2)(src)
		_ = OrElse(expand2)(src)
		_ = Alt(F.Constant(src))(src)
		_ = ChainFirst(expand)(src)
		_ = Filter[string](N.MoreThan(1))(src)
		_ = MapLeft[int](S.Prepend("p"))(src)
		_ = BiMap(S.Prepend("p"), N.Mul(2))(src)
		_ = GetOrElseOf[string](S.Size)(src)
		_ = Swap(src)
		_ = Reduce[string](sum, 0)(src)
		_ = Collect(src)
		_ = TakeUntilLeft(src)
		assert.Equal(t, int32(0), n.Load())
	})

	t.Run("FromIO and FromIOEither defer the effect", func(t *testing.T) {
		var n atomic.Int32
		s1 := FromIO[string](func() int { n.Add(1); return 1 })
		s2 := FromIOEither(func() Either[string, int] { n.Add(1); return ET.Right[string](2) })
		assert.Equal(t, int32(0), n.Load())
		assert.Equal(t, []Either[string, int]{ET.Right[string](1)}, collectEithers(s1))
		assert.Equal(t, []Either[string, int]{ET.Right[string](2)}, collectEithers(s2))
		assert.Equal(t, int32(2), n.Load())
	})

	t.Run("sequential operators respect early termination", func(t *testing.T) {
		ops := map[string]Operator[string, int, int]{
			"Map":          Map[string](N.Mul(2)),
			"ChainSeq":     ChainSeq(Of[string, int]),
			"ChainEitherK": ChainEitherK(ET.Of[string, int]),
			"MapLeft":      MapLeft[int](S.Prepend("p")),
			"Filter":       Filter[string](N.MoreThan(0)),
			"TapIOK":       TapIOK[string](func(n int) IO[int] { return func() int { return n } }),
		}
		for name, op := range ops {
			t.Run(name, func(t *testing.T) {
				var n atomic.Int32
				for range op(counting(&n, ET.Right[string](1), ET.Right[string](2), ET.Right[string](3))) {
					break
				}
				assert.Equal(t, int32(1), n.Load())
			})
		}
	})

	t.Run("concurrent operators stop on break", func(t *testing.T) {
		ops := map[string]Operator[string, int, int]{
			"Chain":     Chain(expand),
			"ChainPar":  ChainPar(expand),
			"ChainLeft": ChainLeft(expand2),
			"Ap":        F.Flow2(Map[string](N.Add[int]), Ap[int](mixed())),
		}
		for name, op := range ops {
			t.Run(name, func(t *testing.T) {
				var first Either[string, int]
				for e := range op(mixed()) {
					first = e
					break
				}
				assert.True(t, ET.IsRight(first))
			})
		}
	})
}

func TestLeftHandling_Success(t *testing.T) {
	t.Run("ChainLeft replaces each Left by the recovery sequence", func(t *testing.T) {
		assert.Equal(t,
			[]Either[string, int]{ET.Right[string](1), ET.Right[string](1), ET.Left[int]("re"), ET.Right[string](3)},
			collectEithers(ChainLeft(expand2)(mixed())))
	})

	t.Run("OrElse equals ChainLeft", func(t *testing.T) {
		assert.Equal(t, collectEithers(ChainLeft(expand2)(mixed())), collectEithers(OrElse(expand2)(mixed())))
	})

	t.Run("TapLeft keeps the original Left once per produced element", func(t *testing.T) {
		var calls atomic.Int32
		tap := TapLeft[int](func(e string) SeqEither[string, int] {
			calls.Add(1)
			return expand2(e)
		})
		assert.Equal(t,
			[]Either[string, int]{ET.Right[string](1), ET.Left[int]("e"), ET.Left[int]("e"), ET.Right[string](3)},
			collectEithers(tap(mixed())))
		assert.Equal(t, int32(1), calls.Load())
	})

	t.Run("TapLeft with an empty side effect drops the Left", func(t *testing.T) {
		assert.Equal(t,
			[]Either[string, int]{ET.Right[string](1), ET.Right[string](3)},
			collectEithers(MonadTapLeft(mixed(), F.Constant1[string](iter.Empty[Either[string, int]]()))))
	})

	t.Run("Alt evaluates the alternative lazily per Left", func(t *testing.T) {
		var calls atomic.Int32
		alt := Alt(func() SeqEither[string, int] {
			calls.Add(1)
			return Of[string](0)
		})
		res := alt(iter.From(ET.Left[int]("a"), ET.Right[string](1), ET.Left[int]("b")))
		assert.Equal(t, int32(0), calls.Load())
		assert.Equal(t, []Either[string, int]{ET.Right[string](0), ET.Right[string](1), ET.Right[string](0)}, collectEithers(res))
		assert.Equal(t, int32(2), calls.Load())
	})
}

func TestDerived_Success(t *testing.T) {
	type state struct {
		x int
		y int
	}
	setX := func(x int) func(state) state { return func(s state) state { s.x = x; return s } }
	setY := func(y int) func(state) state { return func(s state) state { s.y = y; return s } }

	t.Run("Bind and Let match manual equivalents", func(t *testing.T) {
		res := F.Pipe3(
			Do[string](state{}),
			Bind(setX, F.Constant1[state](iter.From(ET.Right[string](1), ET.Left[int]("e")))),
			Let[string](setY, func(s state) int { return s.x * 10 }),
			LetTo[string](setX, 5),
		)
		assert.Equal(t, []Either[string, state]{ET.Right[string](state{5, 10}), ET.Left[state]("e")}, collectEithers(res))

		res2 := F.Pipe2(
			mixed(),
			BindTo[string](func(x int) state { return state{x: x} }),
			ApS(setY, Of[string](7)),
		)
		assert.Equal(t, []Either[string, state]{ET.Right[string](state{1, 7}), ET.Left[state]("e"), ET.Right[string](state{3, 7})}, collectEithers(res2))
	})

	t.Run("lens variants match setter variants", func(t *testing.T) {
		lx := LN.MakeLens(func(s state) int { return s.x }, func(s state, x int) state { s.x = x; return s })
		res := F.Pipe4(
			Do[string](state{1, 0}),
			BindL(lx, F.Flow2(N.Add(1), Of[string, int])),
			LetL[string](lx, N.Mul(10)),
			ApSL(lx, Of[string](7)),
			LetToL[string](lx, 3),
		)
		assert.Equal(t, []Either[string, state]{ET.Right[string](state{3, 0})}, collectEithers(res))
		assert.Equal(t,
			[]Either[string, state]{ET.Right[string](state{20, 0})},
			collectEithers(F.Pipe2(Do[string](state{1, 0}), BindL(lx, F.Flow2(N.Add(1), Of[string, int])), LetL[string](lx, N.Mul(10)))))
	})

	t.Run("ApFirst and ApSecond choose correctly", func(t *testing.T) {
		assert.Equal(t, collectEithers(mixed()), collectEithers(ApFirst[int](Of[string]("b"))(mixed())))
		assert.Equal(t, []Either[string, string]{ET.Right[string]("b"), ET.Left[string]("e"), ET.Right[string]("b")}, collectEithers(ApSecond[int](Of[string]("b"))(mixed())))
	})

	t.Run("Traverse with Of equals Of", func(t *testing.T) {
		assert.Equal(t, collectEithers(Of[string]([]int{1, 2})), collectEithers(TraverseArray(Of[string, int])([]int{1, 2})))
		assert.Equal(t, collectEithers(Of[string]([]int{1, 2})), collectEithers(SequenceArray([]SeqEither[string, int]{Of[string](1), Of[string](2)})))
		assert.Equal(t, collectEithers(Of[string]([]int{0, 2})), collectEithers(TraverseArrayWithIndex(func(i, a int) SeqEither[string, int] { return Of[string](i * a) })([]int{1, 2})))
		assert.Equal(t, collectEithers(Of[string](map[string]int{"a": 1})), collectEithers(TraverseRecord[string](Of[string, int])(map[string]int{"a": 1})))
		assert.Equal(t, collectEithers(Of[string](map[string]int{"a": 1})), collectEithers(SequenceRecord(map[string]SeqEither[string, int]{"a": Of[string](1)})))
		assert.Equal(t, collectEithers(Of[string](map[string]string{"a": "a1"})), collectEithers(TraverseRecordWithIndex(func(k string, a int) SeqEither[string, string] { return Of[string](fmt.Sprintf("%s%d", k, a)) })(map[string]int{"a": 1})))
	})

	t.Run("monoid and semigroup", func(t *testing.T) {
		m := ApplicativeMonoid[string](N.MonoidSum[int]())
		assert.Equal(t, collectEithers(Of[string](3)), collectEithers(m.Concat(Of[string](1), Of[string](2))))
		assert.Equal(t, collectEithers(Of[string](1)), collectEithers(m.Concat(m.Empty(), Of[string](1))))
		sg := AltSemigroup[string, int]()
		assert.Equal(t, collectEithers(Of[string](1)), collectEithers(sg.Concat(Left[int]("e"), Of[string](1))))
	})

	t.Run("type class instances", func(t *testing.T) {
		mo := Monad[string, int, int]()
		assert.Equal(t, collectEithers(Of[string](2)), collectEithers(mo.Map(N.Mul(2))(mo.Of(1))))
		assert.Equal(t, collectEithers(Of[string](2)), collectEithers(mo.Chain(F.Flow2(N.Mul(2), Of[string, int]))(mo.Of(1))))
		assert.Equal(t, collectEithers(Of[string](2)), collectEithers(mo.Ap(Of[string](1))(Of[string](N.Mul(2)))))
		assert.Equal(t, collectEithers(Of[string](2)), collectEithers(Functor[string, int, int]().Map(N.Mul(2))(Of[string](1))))
		assert.Equal(t, collectEithers(Of[string](1)), collectEithers(Pointed[string, int]().Of(1)))
	})
}
