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

package record

import (
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	FT "github.com/IBM/fp-go/v2/internal/functor/testing"
	"github.com/IBM/fp-go/v2/internal/utils"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	P "github.com/IBM/fp-go/v2/pair"
	SG "github.com/IBM/fp-go/v2/semigroup"
	ST "github.com/IBM/fp-go/v2/semigroup/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

// recordFunctor is the Functor instance of Record used by the law helpers.
type recordFunctor[K comparable, A, B any] struct{}

func (recordFunctor[K, A, B]) Map(f func(A) B) func(Record[K, A]) Record[K, B] {
	return Map[K](f)
}

// lawSamples are the non-nil sample records used by the law tests.
func lawSamples() []Record[string, int] {
	return []Record[string, int]{
		{},
		{"a": 1},
		{"a": 2, "b": 3},
		{"b": 4, "c": 5},
		{"a": 6, "c": 7, "d": 8},
	}
}

func TestFunctorLaws_Success(t *testing.T) {
	eqi := FromStrictEquals[string, int]()
	laws := FT.FunctorAssertLaws(t,
		eqi,
		eqi,
		recordFunctor[string, int, int]{},
		recordFunctor[string, int, string]{},
		recordFunctor[string, int, int]{},
		recordFunctor[string, string, int]{},
		strconv.Itoa,
		utils.StringLen,
	)
	for _, r := range lawSamples() {
		assert.True(t, laws(r))
	}
	assert.True(t, laws(nil))
}

func TestMapVariants_Integration(t *testing.T) {
	deref := func(v *int) int { return *v + 1 }
	for _, r := range lawSamples() {
		expected := Map[string](N.Inc[int])(r)
		assert.Equal(t, expected, MonadMap(r, N.Inc[int]))
		assert.Equal(t, expected, MapWithIndex(F.Ignore1of2[string](N.Inc[int]))(r))
		assert.Equal(t, expected, MonadMapWithIndex(r, F.Ignore1of2[string](N.Inc[int])))
		assert.Equal(t, expected, MapRef[string](deref)(r))
		assert.Equal(t, expected, MonadMapRef(r, deref))
		assert.Equal(t, expected, MapRefWithIndex(F.Ignore1of2[string](deref))(r))
		assert.Equal(t, expected, MonadMapRefWithIndex(r, F.Ignore1of2[string](deref)))
		assert.Equal(t, expected, Clone[string](N.Inc[int])(r))
		assert.Equal(t, r, Copy(r))
		assert.Equal(t, expected, MonadFlap(Map[string](F.Flow2(N.Inc[int], F.Constant1[int, int]))(r), 0))
		assert.Equal(t, expected, Flap[int, string](0)(Map[string](F.Flow2(N.Inc[int], F.Constant1[int, int]))(r)))
	}
}

func TestTraverseLaws_Success(t *testing.T) {
	traverseO := Traverse[int, string](O.Of[Record[string, int]], O.Map[Record[string, int], func(int) Record[string, int]], O.Ap[Record[string, int], int], O.Of[int])
	traverseE := Traverse[int, string](E.Of[string, Record[string, int]], E.Map[string, Record[string, int], func(int) Record[string, int]], E.Ap[Record[string, int], string, int], E.Of[string, int])

	t.Run("traverse with Of is Of", func(t *testing.T) {
		for _, r := range lawSamples() {
			assert.Equal(t, O.Of(r), traverseO(r))
			assert.Equal(t, E.Of[string](r), traverseE(r))
		}
		// nil traverses to a non-nil empty map
		assert.Equal(t, O.Of(Record[string, int]{}), traverseO(nil))
	})

	t.Run("Sequence is Traverse with Identity", func(t *testing.T) {
		for _, r := range lawSamples() {
			ro := Map[string](O.FromPredicate(N.MoreThan(1)))(r)
			assert.Equal(t,
				Traverse[O.Option[int], string](O.Of[Record[string, int]], O.Map[Record[string, int], func(int) Record[string, int]], O.Ap[Record[string, int], int], F.Identity[O.Option[int]])(ro),
				Sequence(O.Of[Record[string, int]], O.Map[Record[string, int], func(int) Record[string, int]], O.Ap[Record[string, int], int], ro))
			re := Map[string](E.FromPredicate(N.MoreThan(1), strconv.Itoa))(r)
			assert.Equal(t,
				Traverse[E.Either[string, int], string](E.Of[string, Record[string, int]], E.Map[string, Record[string, int], func(int) Record[string, int]], E.Ap[Record[string, int], string, int], F.Identity[E.Either[string, int]])(re),
				Sequence(E.Of[string, Record[string, int]], E.Map[string, Record[string, int], func(int) Record[string, int]], E.Ap[Record[string, int], string, int], re))
		}
	})

	t.Run("TraverseWithIndex ignoring the key is Traverse", func(t *testing.T) {
		f := O.FromPredicate(N.MoreThan(1))
		for _, r := range lawSamples() {
			assert.Equal(t,
				Traverse[int, string](O.Of[Record[string, int]], O.Map[Record[string, int], func(int) Record[string, int]], O.Ap[Record[string, int], int], f)(r),
				TraverseWithIndex(O.Of[Record[string, int]], O.Map[Record[string, int], func(int) Record[string, int]], O.Ap[Record[string, int], int], F.Ignore1of2[string](f))(r))
			assert.Equal(t,
				Traverse[int, string](O.Of[Record[string, int]], O.Map[Record[string, int], func(int) Record[string, int]], O.Ap[Record[string, int], int], f)(r),
				MakeTraversable[int, string](O.Of[Record[string, int]], O.Map[Record[string, int], func(int) Record[string, int]], O.Ap[Record[string, int], int])(f)(r))
		}
	})
}

func TestTraverse_Failure(t *testing.T) {
	r := Record[string, int]{"a": 1, "b": 2}
	assert.Equal(t, O.None[Record[string, int]](),
		Traverse[int, string](O.Of[Record[string, int]], O.Map[Record[string, int], func(int) Record[string, int]], O.Ap[Record[string, int], int], O.FromPredicate(N.MoreThan(1)))(r))
	assert.Equal(t, E.Left[Record[string, int]]("1"),
		Traverse[int, string](E.Of[string, Record[string, int]], E.Map[string, Record[string, int], func(int) Record[string, int]], E.Ap[Record[string, int], string, int], E.FromPredicate(N.MoreThan(1), strconv.Itoa))(r))
}

func TestFoldLaws_Success(t *testing.T) {
	m := N.MonoidSum[int]()
	for _, r := range lawSamples() {
		reduced := Reduce[string](func(acc int, v int) int { return m.Concat(acc, v*2) }, m.Empty())(r)
		assert.Equal(t, reduced, FoldMap[string, int](m)(N.Mul(2))(r))
		assert.Equal(t, reduced, FoldMapWithIndex[string, int](m)(F.Ignore1of2[string](N.Mul(2)))(r))
		assert.Equal(t, reduced, FoldMapOrd[int, int](S.Ord)(m)(N.Mul(2))(r))
		assert.Equal(t, reduced, FoldMapOrdWithIndex[string, int, int](S.Ord)(m)(F.Ignore1of2[string](N.Mul(2)))(r))
		assert.Equal(t, reduced, ReduceWithIndex(F.Ignore1of3[string](func(acc int, v int) int { return acc + v*2 }), 0)(r))
		assert.Equal(t, reduced, ReduceRef[string](func(acc int, v *int) int { return acc + *v*2 }, 0)(r))
		assert.Equal(t, reduced, ReduceRefWithIndex(F.Ignore1of3[string](func(acc int, v *int) int { return acc + *v*2 }), 0)(r))
		assert.Equal(t, reduced, ReduceOrd[int, int](S.Ord)(func(acc int, v int) int { return acc + v*2 }, 0)(r))
		assert.Equal(t, FoldMap[string, int](m)(F.Identity[int])(r), Fold[string](m)(r))
		assert.Equal(t, Fold[string](m)(r), FoldOrd[int](S.Ord)(m)(r))
	}
}

func TestChainLaws_Success(t *testing.T) {
	m := UnionMonoid[string](N.SemigroupSum[int]())
	f := func(v int) Record[string, int] { return Record[string, int]{"x": v, strconv.Itoa(v): v} }

	t.Run("left identity", func(t *testing.T) {
		for i := range 5 {
			assert.Equal(t, f(i), Chain[int](m)(f)(Of("k", i)))
		}
	})

	t.Run("Chain is FoldMap with the record monoid", func(t *testing.T) {
		for _, r := range lawSamples() {
			assert.Equal(t, FoldMap[string, int](m)(f)(r), Chain[int](m)(f)(r))
			assert.Equal(t, FoldMap[string, int](m)(f)(r), MonadChain(m, r, f))
			assert.Equal(t, FoldMap[string, int](m)(f)(r), ChainWithIndex[int](m)(F.Ignore1of2[string](f))(r))
			assert.Equal(t, FoldMap[string, int](m)(f)(r), MonadChainWithIndex(m, r, F.Ignore1of2[string](f)))
		}
	})

	t.Run("Map is ChainWithIndex of Singleton", func(t *testing.T) {
		for _, r := range lawSamples() {
			assert.Equal(t, Map[string](N.Inc[int])(r), ChainWithIndex[int](m)(func(k string, v int) Record[string, int] {
				return Singleton(k, N.Inc(v))
			})(r))
		}
	})

	t.Run("Flatten is Chain of Identity", func(t *testing.T) {
		nested := Record[string, Record[string, int]]{"g1": {"a": 1, "b": 2}, "g2": {"b": 3}}
		assert.Equal(t, Record[string, int]{"a": 1, "b": 5}, Flatten(m)(nested))
		assert.Equal(t, Chain[Record[string, int]](m)(F.Identity[Record[string, int]])(nested), Flatten(m)(nested))
	})

	t.Run("Ap is Chain of Map", func(t *testing.T) {
		mm := MergeMonoid[string, int]()
		fab := Record[string, func(int) int]{"f": N.Inc[int]}
		for _, r := range lawSamples() {
			expected := Chain[func(int) int](mm)(func(g func(int) int) Record[string, int] { return Map[string](g)(r) })(fab)
			assert.Equal(t, expected, MonadAp(mm, fab, r))
			assert.Equal(t, expected, Ap[int](mm)(r)(fab))
		}
	})
}

func TestMonoidLaws_Success(t *testing.T) {
	samples := lawSamples()

	t.Run("union monoids", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, UnionMonoid[string](N.SemigroupSum[int]()))(samples))
		assert.True(t, MT.AssertLaws(t, UnionLastMonoid[string, int]())(samples))
		assert.True(t, MT.AssertLaws(t, UnionFirstMonoid[string, int]())(samples))
		assert.True(t, MT.AssertLaws(t, MergeMonoid[string, int]())(samples))
	})

	t.Run("union semigroups", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, UnionSemigroup[string](N.SemigroupSum[int]()))(samples))
		assert.True(t, ST.AssertLaws(t, UnionLastSemigroup[string, int]())(samples))
		assert.True(t, ST.AssertLaws(t, UnionFirstSemigroup[string, int]())(samples))
	})

	t.Run("intersection is associative and empty is absorbing", func(t *testing.T) {
		// nil and empty results are equivalent here, so compare with Eq
		eqi := FromStrictEquals[string, int]()
		for _, m := range []Monoid[Record[string, int]]{
			IntersectionMonoid[string](N.SemigroupSum[int]()),
			IntersectionLastMonoid[string, int](),
			IntersectionFirstMonoid[string, int](),
		} {
			for _, a := range samples {
				for _, b := range samples {
					for _, c := range samples {
						assert.True(t, eqi.Equals(m.Concat(m.Concat(a, b), c), m.Concat(a, m.Concat(b, c))))
					}
				}
			}
			for _, r := range samples {
				assert.Empty(t, m.Concat(r, m.Empty()))
				assert.Empty(t, m.Concat(m.Empty(), r))
			}
		}
	})

	t.Run("first and last variants", func(t *testing.T) {
		l, r := Record[string, int]{"a": 1, "b": 2}, Record[string, int]{"b": 3, "c": 4}
		assert.Equal(t, Record[string, int]{"a": 1, "b": 3, "c": 4}, UnionLastMonoid[string, int]().Concat(l, r))
		assert.Equal(t, Record[string, int]{"a": 1, "b": 2, "c": 4}, UnionFirstMonoid[string, int]().Concat(l, r))
		assert.Equal(t, Record[string, int]{"a": 1, "b": 5, "c": 4}, UnionMonoid[string](N.SemigroupSum[int]()).Concat(l, r))
		assert.Equal(t, Record[string, int]{"b": 3}, IntersectionLastMonoid[string, int]().Concat(l, r))
		assert.Equal(t, Record[string, int]{"b": 2}, IntersectionFirstMonoid[string, int]().Concat(l, r))
		assert.Equal(t, Record[string, int]{"b": 5}, IntersectionMonoid[string](N.SemigroupSum[int]()).Concat(l, r))
	})

	t.Run("Union and Merge agree with the semigroups", func(t *testing.T) {
		for _, l := range samples {
			for _, r := range samples {
				assert.Equal(t, UnionSemigroup[string](N.SemigroupSum[int]()).Concat(l, r), Union[string](N.SemigroupSum[int]())(r)(l))
				assert.Equal(t, UnionLastSemigroup[string, int]().Concat(l, r), Merge(r)(l))
				assert.Equal(t, UnionLastSemigroup[string, int]().Concat(l, r), Union[string](SG.Last[int]())(r)(l))
				assert.Equal(t, UnionFirstSemigroup[string, int]().Concat(l, r), Union[string](SG.First[int]())(r)(l))
			}
		}
	})
}

func TestFilterConsistency_Integration(t *testing.T) {
	isEven := func(v int) bool { return v%2 == 0 }
	evenWithIndex := F.Ignore1of2[string](isEven)
	keyIsA := S.Equals("a")
	for _, r := range lawSamples() {
		filtered := FilterWithIndex(evenWithIndex)(r)
		assert.Equal(t, filtered, FilterMapWithIndex(F.Ignore1of2[string](O.FromPredicate(isEven)))(r))
		assert.Equal(t, filtered, FilterMap[string](O.FromPredicate(isEven))(r))
		assert.Equal(t, FilterWithIndex(F.Ignore2of2[int](keyIsA))(r), Filter[int](keyIsA)(r))

		parts := Partition[string](isEven)(r)
		assert.Equal(t, filtered, P.Tail(parts))
		assert.Equal(t, FilterWithIndex(F.Ignore1of2[string](F.Flow2(isEven, func(b bool) bool { return !b })))(r), P.Head(parts))
		assert.Equal(t, parts, PartitionWithIndex(evenWithIndex)(r))
		assert.Equal(t, parts, MonadPartition(r, isEven))
		assert.Equal(t, parts, MonadPartitionWithIndex(r, evenWithIndex))

		classify := E.FromPredicate(isEven, strconv.Itoa)
		mapped := PartitionMap[string](classify)(r)
		assert.Equal(t, FilterMap[string](F.Flow2(classify, E.ToOption[string, int]))(r), P.Tail(mapped))
		assert.Equal(t, FilterMap[string](F.Flow3(classify, E.Swap[string, int], E.ToOption[int, string]))(r), P.Head(mapped))
		assert.Equal(t, mapped, PartitionMapWithIndex(F.Ignore1of2[string](classify))(r))
		assert.Equal(t, mapped, MonadPartitionMap(r, classify))
		assert.Equal(t, mapped, MonadPartitionMapWithIndex(r, F.Ignore1of2[string](classify)))
		assert.Equal(t, Size(r), Size(P.Head(mapped))+Size(P.Tail(mapped)))

		m := UnionMonoid[string](N.SemigroupSum[int]())
		chainF := F.Flow2(O.FromPredicate(isEven), O.Map(F.Bind1st(Singleton[string, int], "x")))
		assert.Equal(t, Flatten(m)(FilterMap[string](chainF)(r)), FilterChain[int](m)(chainF)(r))
		assert.Equal(t, FilterChain[int](m)(chainF)(r), FilterChainWithIndex[int](m)(F.Ignore1of2[string](chainF))(r))
	}
}

func TestOrdering_Integration(t *testing.T) {
	for _, r := range lawSamples() {
		keys := KeysOrd[int](S.Ord)(r)
		values := ValuesOrd[int](S.Ord)(r)
		assert.ElementsMatch(t, Keys(r), keys)
		assert.ElementsMatch(t, Values(r), values)
		assert.Len(t, values, len(keys))
		for i, k := range keys {
			if i > 0 {
				assert.Less(t, keys[i-1], k)
			}
			assert.Equal(t, r[k], values[i])
		}
		collector := func(k string, v int) string { return k + strconv.Itoa(v) }
		assert.ElementsMatch(t, Collect(collector)(r), CollectOrd[int, string](S.Ord)(collector)(r))
		assert.ElementsMatch(t, ToEntries(r), ToArray(r))
		assert.True(t, FromStrictEquals[string, int]().Equals(r, FromEntries(ToEntries(r))))
		assert.Equal(t, FromEntries(ToEntries(r)), FromArray[string](SG.Last[int]())(ToEntries(r)))
	}
}

func TestFromEntries_EdgeCases(t *testing.T) {
	entries := Entries[string, int]{P.MakePair("a", 1), P.MakePair("b", 2), P.MakePair("a", 3)}
	assert.Equal(t, Record[string, int]{"a": 3, "b": 2}, FromEntries(entries))
	assert.Equal(t, Record[string, int]{"a": 4, "b": 2}, FromArray[string](N.SemigroupSum[int]())(entries))
	assert.Equal(t, Record[string, int]{"a": 1, "b": 2}, FromArray[string](SG.First[int]())(entries))
	assert.Equal(t, Record[string, int]{"1": 1, "2": 2}, FromArrayMap[int, string](SG.Last[int]())(func(i int) Entry[string, int] {
		return P.MakePair(strconv.Itoa(i), i)
	})([]int{1, 2}))
}

func TestLookup_Success(t *testing.T) {
	r := Record[string, int]{"a": 1}
	assert.Equal(t, O.Some(1), Lookup[int]("a")(r))
	assert.Equal(t, O.None[int](), Lookup[int]("b")(r))
	assert.Equal(t, Lookup[int]("a")(r), MonadLookup(r, "a"))
	assert.Equal(t, Lookup[int]("b")(r), MonadLookup(r, "b"))
	assert.True(t, Has("a", r))
	assert.False(t, Has("b", r))
}
