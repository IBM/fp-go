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
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	P "github.com/IBM/fp-go/v2/pair"
	SG "github.com/IBM/fp-go/v2/semigroup"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

type nilCase struct {
	name    string
	value   any
	wantNil bool
}

func assertNilCases(t *testing.T, cases []nilCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.wantNil {
				assert.Nil(t, c.value)
			} else {
				assert.NotNil(t, c.value)
			}
		})
	}
}

// TestNilSemantics_EdgeCases pins down exactly which operations return a nil
// result and which return a non-nil empty result for nil and empty inputs.
func TestNilSemantics_EdgeCases(t *testing.T) {
	var nilMap Record[string, int]
	empty := Record[string, int]{}
	var nilEntries Entries[string, int]
	emptyEntries := Entries[string, int]{}
	m := MergeMonoid[string, int]()
	toOpt := O.FromPredicate(N.MoreThan(0))
	toRec := func(v int) Record[string, int] { return Singleton("x", v) }

	for _, in := range []struct {
		name string
		r    Record[string, int]
	}{{"nil", nilMap}, {"empty", empty}} {
		r := in.r
		t.Run(in.name, func(t *testing.T) {
			assertNilCases(t, []nilCase{
				{"Keys", Keys(r), true},
				{"Values", Values(r), true},
				{"Collect", Collect(F.First[string, int])(r), true},
				{"CollectOrd", CollectOrd[int, string](S.Ord)(F.First[string, int])(r), true},
				{"KeysOrd", KeysOrd[int](S.Ord)(r), true},
				{"ValuesOrd", ValuesOrd[int](S.Ord)(r), true},
				{"ToArray", ToArray(r), true},
				{"ToEntries", ToEntries(r), true},
				{"MonadMap", MonadMap(r, N.Inc[int]), false},
				{"Map", Map[string](N.Inc[int])(r), false},
				{"MapWithIndex", MapWithIndex(F.Second[string, int])(r), false},
				{"MapRef", MapRef[string](func(v *int) int { return *v })(r), false},
				{"MapRefWithIndex", MapRefWithIndex(func(_ string, v *int) int { return *v })(r), false},
				{"Filter", Filter[int](S.IsNonEmpty)(r), false},
				{"FilterWithIndex", FilterWithIndex(func(string, int) bool { return true })(r), false},
				{"FilterMap", FilterMap[string](toOpt)(r), false},
				{"FilterMapWithIndex", FilterMapWithIndex(F.Ignore1of2[string](toOpt))(r), false},
				{"FilterChain", FilterChain[int](m)(F.Flow2(toRec, O.Of[Record[string, int]]))(r), false},
				{"FilterChainWithIndex", FilterChainWithIndex[int](m)(func(_ string, v int) Option[Record[string, int]] { return O.Of(toRec(v)) })(r), false},
				{"Chain", Chain[int](m)(toRec)(r), false},
				{"ChainWithIndex", ChainWithIndex[int](m)(F.Ignore1of2[string](toRec))(r), false},
				{"MonadChain", MonadChain(m, r, toRec), false},
				{"MonadChainWithIndex", MonadChainWithIndex(m, r, F.Ignore1of2[string](toRec)), false},
				{"MonadAp", MonadAp(m, Record[string, func(int) int](nil), r), false},
				{"Ap", Ap[int](m)(r)(Record[string, func(int) int]{"a": N.Inc[int]}), false},
				{"Copy", Copy(r), false},
				{"Clone", Clone[string](N.Inc[int])(r), false},
				{"UpsertAt", UpsertAt("a", 1)(r), false},
				{"DeleteAt", DeleteAt[string, int]("a")(r), in.name == "nil"},
				{"Partition.Head", P.Head(Partition[string](N.MoreThan(0))(r)), false},
				{"Partition.Tail", P.Tail(Partition[string](N.MoreThan(0))(r)), false},
				{"PartitionMap.Head", P.Head(PartitionMap[string](E.Right[string, int])(r)), false},
				{"PartitionMap.Tail", P.Tail(PartitionMap[string](E.Right[string, int])(r)), false},
			})
		})
	}

	assertNilCases(t, []nilCase{
		{"FromEntries(nil)", FromEntries(nilEntries), true},
		{"FromEntries(empty)", FromEntries(emptyEntries), true},
		{"FromArray(nil)", FromArray[string](SG.Last[int]())(nilEntries), true},
		{"FromArray(empty)", FromArray[string](SG.Last[int]())(emptyEntries), true},
		{"FromArrayMap(empty)", FromArrayMap[int, string](SG.Last[int]())(F.Bind1st(P.MakePair[string, int], "a"))([]int{}), true},
		{"Union(nil)(empty)", Union[string](SG.Last[int]())(nilMap)(empty), true},
		{"Union(empty)(nil)", Union[string](SG.Last[int]())(empty)(nilMap), false},
		{"Merge(nil)(empty)", Merge(nilMap)(empty), true},
		{"Merge(empty)(nil)", Merge(empty)(nilMap), false},
		{"UnionSemigroup(nil, empty)", UnionSemigroup[string](N.SemigroupSum[int]()).Concat(nilMap, empty), false},
		{"UnionSemigroup(empty, nil)", UnionSemigroup[string](N.SemigroupSum[int]()).Concat(empty, nilMap), true},
		{"UnionLastSemigroup(nil, empty)", UnionLastSemigroup[string, int]().Concat(nilMap, empty), false},
		{"UnionLastSemigroup(empty, nil)", UnionLastSemigroup[string, int]().Concat(empty, nilMap), true},
		{"UnionFirstSemigroup(nil, empty)", UnionFirstSemigroup[string, int]().Concat(nilMap, empty), true},
		{"UnionFirstSemigroup(empty, nil)", UnionFirstSemigroup[string, int]().Concat(empty, nilMap), false},
		{"UnionMonoid(nil, empty)", UnionMonoid[string](N.SemigroupSum[int]()).Concat(nilMap, empty), false},
		{"UnionMonoid(empty, nil)", UnionMonoid[string](N.SemigroupSum[int]()).Concat(empty, nilMap), true},
		{"UnionLastMonoid(nil, empty)", UnionLastMonoid[string, int]().Concat(nilMap, empty), false},
		{"UnionLastMonoid(empty, nil)", UnionLastMonoid[string, int]().Concat(empty, nilMap), true},
		{"UnionFirstMonoid(nil, empty)", UnionFirstMonoid[string, int]().Concat(nilMap, empty), true},
		{"UnionFirstMonoid(empty, nil)", UnionFirstMonoid[string, int]().Concat(empty, nilMap), false},
		{"MergeMonoid(nil, empty)", MergeMonoid[string, int]().Concat(nilMap, empty), false},
		{"IntersectionMonoid(a, empty)", IntersectionMonoid[string](N.SemigroupSum[int]()).Concat(Singleton("a", 1), empty), true},
		{"IntersectionLastMonoid(empty, a)", IntersectionLastMonoid[string, int]().Concat(empty, Singleton("a", 1)), true},
		{"IntersectionFirstMonoid(a, nil)", IntersectionFirstMonoid[string, int]().Concat(Singleton("a", 1), nilMap), true},
		{"IntersectionMonoid(a, b) disjoint", IntersectionMonoid[string](N.SemigroupSum[int]()).Concat(Singleton("a", 1), Singleton("b", 1)), false},
		{"Flatten(nil)", Flatten(m)(nil), false},
		{"Flap(nil)", Flap[int, string](1)(nil), false},
		{"Do", Do[string, int](), false},
		{"Empty", Empty[string, int](), false},
		{"ConstNil", ConstNil[string, int](), true},
	})
}

// TestIdentitySemantics_EdgeCases pins down which operations return one of
// their inputs unchanged (aliasing) instead of a fresh copy.
func TestIdentitySemantics_EdgeCases(t *testing.T) {
	a := Record[string, int]{"a": 1}
	empty := Record[string, int]{}

	t.Run("Union with empty returns the other side", func(t *testing.T) {
		union := Union[string](SG.Last[int]())
		F.Pipe1(empty, union(a))["z"] = 1
		assert.Equal(t, 1, a["z"])
		delete(a, "z")
		F.Pipe1(a, union(empty))["z"] = 1
		assert.Equal(t, 1, a["z"])
		delete(a, "z")
	})

	t.Run("DeleteAt on empty returns the input", func(t *testing.T) {
		F.Pipe1(empty, DeleteAt[string, int]("a"))["z"] = 1
		assert.Equal(t, 1, empty["z"])
		delete(empty, "z")
	})

	t.Run("UpsertAt and DeleteAt do not modify the input", func(t *testing.T) {
		assert.Equal(t, Record[string, int]{"a": 1, "b": 2}, UpsertAt("b", 2)(a))
		assert.Equal(t, Record[string, int]{}, DeleteAt[string, int]("a")(a))
		assert.Equal(t, Record[string, int]{"a": 1}, a)
	})

	t.Run("Copy returns a fresh map", func(t *testing.T) {
		Copy(a)["z"] = 1
		assert.Equal(t, Record[string, int]{"a": 1}, a)
	})
}

// TestCollectOrd_EvaluationOrder pins down the order in which the collector is invoked.
func TestCollectOrd_EvaluationOrder(t *testing.T) {
	var calls []string
	r := Record[string, int]{"a": 1, "b": 2, "c": 3}
	res := CollectOrd[int, string](S.Ord)(func(k string, v int) string {
		calls = append(calls, k)
		return k + strconv.Itoa(v)
	})(r)
	assert.Equal(t, []string{"a1", "b2", "c3"}, res)
	assert.Equal(t, []string{"c", "b", "a"}, calls)
}

// TestReduceOrd_EvaluationOrder checks that ordered reductions visit keys in ascending order.
func TestReduceOrd_EvaluationOrder(t *testing.T) {
	r := Record[string, int]{"c": 3, "a": 1, "b": 2}
	assert.Equal(t, "a1b2c3", ReduceOrdWithIndex[int, string](S.Ord)(func(k string, acc string, v int) string {
		return acc + k + strconv.Itoa(v)
	}, "")(r))
	assert.Equal(t, "123", ReduceOrd[int, string](S.Ord)(func(acc string, v int) string {
		return acc + strconv.Itoa(v)
	}, "")(r))
	assert.Equal(t, "a1b2c3", FoldMapOrdWithIndex[string, int, string](S.Ord)(S.Monoid)(func(k string, v int) string {
		return k + strconv.Itoa(v)
	})(r))
	assert.Equal(t, "123", FoldMapOrd[int, string](S.Ord)(S.Monoid)(strconv.Itoa)(r))
	assert.Equal(t, "123", FoldOrd[string](S.Ord)(S.Monoid)(Map[string](strconv.Itoa)(r)))
}
