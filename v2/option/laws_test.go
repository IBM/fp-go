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

package option_test

import (
	"slices"
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	OT "github.com/IBM/fp-go/v2/option/testing"
	SG "github.com/IBM/fp-go/v2/semigroup/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

var (
	someAndNone = []O.Option[int]{O.Some(1), O.Some(2), O.None[int](), O.Some(-3)}
	ab          = strconv.Itoa
	bc          = S.Size
	afb         = F.Flow2(ab, O.FromPredicate(S.IsNonEmpty))
	bfc         = F.Flow2(bc, O.FromPredicate(N.MoreThan(1)))
)

func TestMonadLaws_Success(t *testing.T) {
	laws := OT.AssertLaws(t, EQ.FromStrictEquals[int](), EQ.FromStrictEquals[string](), EQ.FromStrictEquals[int](), ab, bc)
	for i := range 5 {
		assert.True(t, laws(i*7-10))
	}
}

func TestFunctorLaws_EdgeCases(t *testing.T) {
	for _, fa := range someAndNone {
		assert.Equal(t, fa, O.MonadMap(fa, F.Identity[int]), "identity")
		assert.Equal(t, O.MonadMap(fa, F.Flow2(ab, bc)), O.MonadMap(O.MonadMap(fa, ab), bc), "composition")
		assert.Equal(t, O.Map(F.Flow2(ab, bc))(fa), F.Pipe2(fa, O.Map(ab), O.Map(bc)), "curried composition")
	}
}

func TestMonadLaws_EdgeCases(t *testing.T) {
	for _, fa := range someAndNone {
		assert.Equal(t, fa, O.MonadChain(fa, O.Of[int]), "right identity")
		assert.Equal(t,
			O.MonadChain(O.MonadChain(fa, afb), bfc),
			O.MonadChain(fa, F.Flow2(afb, O.Chain(bfc))),
			"associativity")
		assert.Equal(t, O.MonadMap(fa, ab), O.MonadChain(fa, F.Flow2(ab, O.Of[string])), "Map == Chain . Of")
		assert.Equal(t, O.MonadAp(O.Of(ab), fa), O.MonadChain(O.Of(ab), F.Bind1st(O.MonadMap[int, string], fa)), "Ap consistent with Chain")
	}
	for i := range 3 {
		assert.Equal(t, afb(i), O.MonadChain(O.Of(i), afb), "left identity")
	}
}

func TestApplicativeLaws_EdgeCases(t *testing.T) {
	fabs := []O.Option[func(int) int]{O.Some(N.Add(1)), O.None[func(int) int]()}
	fbcs := []O.Option[func(int) int]{O.Some(N.Mul(2)), O.None[func(int) int]()}
	compose := F.Curry2(func(g, f func(int) int) func(int) int { return F.Flow2(f, g) })
	for _, fa := range someAndNone {
		assert.Equal(t, fa, O.MonadAp(O.Of(F.Identity[int]), fa), "identity")
		for _, fab := range fabs {
			for _, fbc := range fbcs {
				assert.Equal(t,
					O.MonadAp(fbc, O.MonadAp(fab, fa)),
					O.MonadAp(O.MonadAp(O.MonadMap(fbc, compose), fab), fa),
					"composition")
			}
		}
	}
	for _, fab := range fabs {
		assert.Equal(t,
			O.MonadAp(fab, O.Of(3)),
			O.MonadAp(O.Of(func(f func(int) int) int { return f(3) }), fab),
			"interchange")
	}
	assert.Equal(t, O.Of(ab(5)), O.MonadAp(O.Of(ab), O.Of(5)), "homomorphism")
}

func TestAltLaws_EdgeCases(t *testing.T) {
	alt := func(x, y O.Option[int]) O.Option[int] { return O.MonadAlt(x, F.Constant(y)) }
	for _, x := range someAndNone {
		assert.Equal(t, x, alt(O.None[int](), x), "left identity")
		assert.Equal(t, x, alt(x, O.None[int]()), "right identity")
		for _, y := range someAndNone {
			for _, z := range someAndNone {
				assert.Equal(t, alt(alt(x, y), z), alt(x, alt(y, z)), "associativity")
			}
			assert.Equal(t, O.MonadMap(alt(x, y), ab), O.MonadAlt(O.MonadMap(x, ab), F.Constant(O.MonadMap(y, ab))), "distributivity")
		}
	}
}

func TestMonoidLaws_Success(t *testing.T) {
	data := someAndNone
	assert.True(t, MT.AssertLaws(t, O.AltMonoid[int]())(data))
	assert.True(t, MT.AssertLaws(t, O.FirstMonoid[int]())(data))
	assert.True(t, MT.AssertLaws(t, O.LastMonoid[int]())(data))
	assert.True(t, MT.AssertLaws(t, O.Monoid[int]()(N.SemigroupSum[int]()))(data))
	assert.True(t, MT.AssertLaws(t, O.ApplicativeMonoid(N.MonoidSum[int]()))(data))
	// AlternativeMonoid falls back to the other side on None, so its Some(0) identity only holds for Some values
	assert.True(t, MT.AssertLaws(t, O.AlternativeMonoid(N.MonoidSum[int]()))([]O.Option[int]{O.Some(1), O.Some(2), O.Some(-3)}))
	assert.True(t, SG.AssertAssociativity(t, O.AlternativeMonoid(N.MonoidSum[int]()))(data))
	assert.Equal(t, O.Some(0), O.AlternativeMonoid(N.MonoidSum[int]()).Concat(O.None[int](), O.Some(0)))
}

func TestMonoid_Integration(t *testing.T) {
	none := O.None[int]()
	t.Run("FirstMonoid equals AltMonoid", func(t *testing.T) {
		for _, x := range someAndNone {
			for _, y := range someAndNone {
				assert.Equal(t, O.AltMonoid[int]().Concat(x, y), O.FirstMonoid[int]().Concat(x, y))
				assert.Equal(t, O.FirstMonoid[int]().Concat(y, x), O.LastMonoid[int]().Concat(x, y))
			}
		}
	})
	t.Run("Semigroup combines Some values and keeps the other side for None", func(t *testing.T) {
		sg := O.Semigroup[int]()(N.SemigroupSum[int]())
		assert.Equal(t, O.Some(3), sg.Concat(O.Some(1), O.Some(2)))
		assert.Equal(t, O.Some(1), sg.Concat(O.Some(1), none))
		assert.Equal(t, O.Some(2), sg.Concat(none, O.Some(2)))
		assert.Equal(t, none, sg.Concat(none, none))
	})
	t.Run("ApplySemigroup is None when any side is None", func(t *testing.T) {
		sg := O.ApplySemigroup(N.SemigroupSum[int]())
		assert.Equal(t, O.Some(3), sg.Concat(O.Some(1), O.Some(2)))
		assert.Equal(t, none, sg.Concat(O.Some(1), none))
		assert.Equal(t, none, sg.Concat(none, O.Some(2)))
	})
	t.Run("empty elements", func(t *testing.T) {
		assert.Equal(t, none, O.FirstMonoid[int]().Empty())
		assert.Equal(t, none, O.LastMonoid[int]().Empty())
		assert.Equal(t, none, O.AltMonoid[int]().Empty())
		assert.Equal(t, O.Some(0), O.ApplicativeMonoid(N.MonoidSum[int]()).Empty())
	})
}

func TestTraversableLaws_Success(t *testing.T) {
	arrays := [][]int{nil, {1}, {1, 2, 3}}
	for _, as := range arrays {
		assert.Equal(t, O.Of(as), O.TraverseArray(O.Of[int])(as), "traverse with Of == Of")
		assert.Equal(t, O.Of(as), O.TraverseArrayWithIndex(F.Ignore1of2[int](O.Of[int]))(as))
		oas := O.TraverseArray(O.Of[int])(as)
		assert.Equal(t, O.TraverseArray(O.Of[int])(as), O.MonadChain(oas, O.TraverseArray(O.Of[int])))
	}
	t.Run("Sequence == Traverse(Identity) on arrays", func(t *testing.T) {
		for _, oas := range [][]O.Option[int]{nil, {O.Some(1), O.Some(2)}, {O.Some(1), O.None[int]()}} {
			assert.Equal(t, O.TraverseArray(F.Identity[O.Option[int]])(oas), O.SequenceArray(oas))
		}
	})
	t.Run("Sequence == Traverse(Identity) on records", func(t *testing.T) {
		for _, oas := range []map[string]O.Option[int]{{}, {"a": O.Some(1)}, {"a": O.Some(1), "b": O.None[int]()}} {
			assert.Equal(t, O.TraverseRecord[string](F.Identity[O.Option[int]])(oas), O.SequenceRecord(oas))
		}
		m := map[string]int{"a": 1, "b": 2}
		assert.Equal(t, O.Of(m), O.TraverseRecord[string](O.Of[int])(m))
	})
	t.Run("Sequence == Traverse(Identity) on iterators", func(t *testing.T) {
		seq := slices.Values([]O.Option[int]{O.Some(1), O.Some(2)})
		got := O.MonadMap(O.SequenceIter(seq), slices.Collect[int])
		want := O.MonadMap(O.TraverseIter(F.Identity[O.Option[int]])(seq), slices.Collect[int])
		assert.Equal(t, want, got)
		assert.Equal(t, O.Some([]int{1, 2}), got)
	})
	t.Run("Option as traversable over Option", func(t *testing.T) {
		seq := O.Sequence[int, O.Option[int]](O.Of[O.Option[int]], O.Map[int, O.Option[int]])
		trav := O.Traverse[int, int](O.Of[O.Option[int]], O.Map[int, O.Option[int]])
		travNested := O.Traverse[O.Option[int], int](O.Of[O.Option[int]], O.Map[int, O.Option[int]])
		for _, fa := range someAndNone {
			assert.Equal(t, O.Of(fa), trav(O.Of[int])(fa), "traverse with Of == Of")
			nested := O.MonadMap(fa, O.Of[int])
			assert.Equal(t, travNested(F.Identity[O.Option[int]])(nested), seq(nested))
		}
		assert.Equal(t, O.None[O.Option[int]](), seq(O.Some(O.None[int]())))
		assert.Equal(t, O.Some(O.None[int]()), seq(O.None[O.Option[int]]()))
	})
}

func TestTraverse_Failure(t *testing.T) {
	t.Run("array traversal short-circuits on the first None", func(t *testing.T) {
		calls := 0
		f := func(i int) O.Option[int] {
			calls++
			return O.FromPredicate(N.MoreThan(0))(i)
		}
		assert.Equal(t, O.None[[]int](), O.TraverseArray(f)([]int{1, -1, 3, 4}))
		assert.Equal(t, 2, calls)
	})
	t.Run("empty array yields Some(nil)", func(t *testing.T) {
		assert.Nil(t, O.MonadGetOrElse(O.TraverseArray(O.Of[int])([]int{}), F.Constant([]int{1})))
		assert.Nil(t, O.MonadGetOrElse(O.SequenceArray([]O.Option[int]{}), F.Constant([]int{1})))
	})
	t.Run("record traversal is None if any value is None", func(t *testing.T) {
		assert.Equal(t, O.None[map[string]int](), O.TraverseRecord[string](O.FromPredicate(N.MoreThan(0)))(map[string]int{"a": 1, "b": -1}))
	})
}

func TestTraverse_Integration(t *testing.T) {
	t.Run("indexed traversal passes indices", func(t *testing.T) {
		f := func(i int, s string) O.Option[string] { return O.Some(strconv.Itoa(i) + s) }
		assert.Equal(t, O.Some([]string{"0a", "1b"}), O.TraverseArrayWithIndex(f)([]string{"a", "b"}))
		g := func(k string, v int) O.Option[string] { return O.Some(k + strconv.Itoa(v)) }
		assert.Equal(t, O.Some(map[string]string{"a": "a1"}), O.TraverseRecordWithIndex(g)(map[string]int{"a": 1}))
	})
	t.Run("traversable instances behave like the traversals", func(t *testing.T) {
		f := O.FromPredicate(N.MoreThan(0))
		assert.Equal(t, O.TraverseArray(f)([]int{1, 2}), O.TraversableArray[int, int]()(f)([]int{1, 2}))
		assert.Equal(t, O.TraverseRecord[string](f)(map[string]int{"a": 1}), O.TraversableRecord[string, int, int]()(f)(map[string]int{"a": 1}))
	})
	t.Run("TraverseArrayG with custom slice types", func(t *testing.T) {
		type ints []int
		assert.Equal(t, O.Some(ints{2, 4}), O.TraverseArrayG[[]int, ints](F.Flow2(N.Mul(2), O.Of[int]))([]int{1, 2}))
		assert.Equal(t, O.Some(ints{1, 2}), O.SequenceArrayG[ints]([]O.Option[int]{O.Some(1), O.Some(2)}))
	})
	t.Run("TraverseArrayI uses a comma-ok function", func(t *testing.T) {
		f := func(s string) (int, bool) { n, err := strconv.Atoi(s); return n, err == nil }
		assert.Equal(t, O.Some([]int{1, 2}), O.TraverseArrayI(f)([]string{"1", "2"}))
		assert.Equal(t, O.None[[]int](), O.TraverseArrayI(f)([]string{"1", "x"}))
	})
}
