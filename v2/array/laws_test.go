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

package array_test

import (
	"fmt"
	"strconv"
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	AT "github.com/IBM/fp-go/v2/array/testing"
	E "github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	P "github.com/IBM/fp-go/v2/pair"
	ST "github.com/IBM/fp-go/v2/semigroup/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

var lawInputs = [][]int{nil, {1}, {1, 2}, {3, 1, 2}, {5, 4, 3, 2, 1, 0}}

func isEven(n int) bool { return n%2 == 0 }

func isOdd(n int) bool { return n%2 != 0 }

func sub(a, b int) int { return a - b }

func TestMonadLaws_Success(t *testing.T) {
	t.Run("array/testing laws for int -> string -> bool", func(t *testing.T) {
		laws := AT.AssertLaws(t,
			EQ.FromStrictEquals[int](),
			EQ.FromStrictEquals[string](),
			EQ.FromStrictEquals[bool](),
			strconv.Itoa,
			S.IsNonEmpty,
		)
		for i := range 5 {
			assert.True(t, laws(i))
		}
	})

	t.Run("left identity with multi-valued kleisli", func(t *testing.T) {
		f := func(n int) []int { return A.From(n, n*10) }
		for i := range 5 {
			assert.Equal(t, f(i), A.MonadChain(A.Of(i), f))
		}
	})

	t.Run("right identity", func(t *testing.T) {
		for _, as := range lawInputs {
			assert.Equal(t, as, A.MonadChain(as, A.Of[int]))
		}
	})

	t.Run("associativity with multi-valued kleislis", func(t *testing.T) {
		f := func(n int) []int { return A.From(n, n+1) }
		g := func(n int) []string { return A.Replicate(n%3, strconv.Itoa(n)) }
		for _, as := range lawInputs {
			assert.Equal(t,
				A.MonadChain(A.MonadChain(as, f), g),
				A.MonadChain(as, F.Flow2(f, A.Chain(g))),
			)
		}
	})

	t.Run("Map equals Chain of Of", func(t *testing.T) {
		for _, as := range lawInputs {
			assert.Equal(t, A.Map(strconv.Itoa)(as), A.Chain(F.Flow2(strconv.Itoa, A.Of[string]))(as))
		}
	})

	t.Run("Chain equals Flatten of Map", func(t *testing.T) {
		f := func(n int) []int { return A.Replicate(n, n) }
		for _, as := range lawInputs {
			assert.Equal(t, A.Flatten(A.MonadMap(as, f)), A.MonadChain(as, f))
		}
	})

	t.Run("Ap is consistent with Chain", func(t *testing.T) {
		fab := A.From(N.Add(1), N.Mul(2), N.Sub(3))
		for _, as := range lawInputs {
			assert.Equal(t,
				A.MonadChain(fab, func(f func(int) int) []int { return A.MonadMap(as, f) }),
				A.MonadAp(fab, as),
			)
		}
	})
}

func TestTraverseLaws_Success(t *testing.T) {
	traverseOption := func(f func(int) O.Option[int]) func([]int) O.Option[[]int] {
		return A.Traverse(O.Of[[]int], O.Map[[]int, func(int) []int], O.Ap[[]int, int], f)
	}
	traverseEither := func(f func(int) E.Either[string, int]) func([]int) E.Either[string, []int] {
		return A.Traverse(E.Of[string, []int], E.Map[string, []int, func(int) []int], E.Ap[[]int, string, int], f)
	}

	t.Run("option: traverse with Of is Of", func(t *testing.T) {
		for _, as := range lawInputs[1:] {
			assert.Equal(t, O.Of(as), traverseOption(O.Of[int])(as))
		}
	})

	t.Run("either: traverse with Of is Of", func(t *testing.T) {
		for _, as := range lawInputs[1:] {
			assert.Equal(t, E.Of[string](as), traverseEither(E.Of[string, int])(as))
		}
	})

	t.Run("option: traverse of total function is Of of Map", func(t *testing.T) {
		for _, as := range lawInputs[1:] {
			assert.Equal(t, O.Of(A.Map(N.Mul(3))(as)), traverseOption(F.Flow2(N.Mul(3), O.Of[int]))(as))
		}
	})

	t.Run("option: Sequence equals Traverse of Identity", func(t *testing.T) {
		seq := A.Sequence(O.Map(A.Of[int]), O.ApplicativeMonoid(A.Monoid[int]()))
		trav := A.Traverse(O.Of[[]int], O.Map[[]int, func(int) []int], O.Ap[[]int, int], F.Identity[O.Option[int]])
		inputs := [][]O.Option[int]{
			{O.Of(1)},
			{O.Of(1), O.Of(2), O.Of(3)},
			{O.Of(1), O.None[int](), O.Of(3)},
			{O.None[int]()},
		}
		for _, in := range inputs {
			assert.Equal(t, trav(in), seq(in))
			assert.Equal(t, trav(in), A.ArrayOption(in))
		}
	})

	t.Run("either: Sequence equals Traverse of Identity", func(t *testing.T) {
		seq := A.Sequence(E.Map[string](A.Of[int]), E.ApplicativeMonoid[string](A.Monoid[int]()))
		trav := A.Traverse(E.Of[string, []int], E.Map[string, []int, func(int) []int], E.Ap[[]int, string, int], F.Identity[E.Either[string, int]])
		inputs := [][]E.Either[string, int]{
			{E.Of[string](1)},
			{E.Of[string](1), E.Of[string](2)},
			{E.Of[string](1), E.Left[int]("a"), E.Left[int]("b")},
		}
		for _, in := range inputs {
			assert.Equal(t, trav(in), seq(in))
		}
	})
}

func TestTraverseLaws_Failure(t *testing.T) {
	t.Run("option: short-circuits to None", func(t *testing.T) {
		f := O.FromPredicate(isOdd)
		assert.Equal(t, O.None[[]int](), A.Traverse(O.Of[[]int], O.Map[[]int, func(int) []int], O.Ap[[]int, int], f)(A.From(1, 2, 3)))
	})

	t.Run("either: first Left wins", func(t *testing.T) {
		f := E.FromPredicate(isOdd, strconv.Itoa)
		assert.Equal(t, E.Left[[]int]("2"), A.Traverse(E.Of[string, []int], E.Map[string, []int, func(int) []int], E.Ap[[]int, string, int], f)(A.From(1, 2, 3, 4)))
	})
}

func TestFoldableLaws_Success(t *testing.T) {
	sum := N.MonoidSum[int]()

	t.Run("FoldMap equals Reduce with monoid", func(t *testing.T) {
		f := N.Mul(7)
		for _, as := range lawInputs {
			assert.Equal(t,
				A.Reduce(func(acc, a int) int { return sum.Concat(acc, f(a)) }, sum.Empty())(as),
				A.FoldMap[int](sum)(f)(as),
			)
		}
	})

	t.Run("FoldMap of Identity equals Fold equals ConcatAll", func(t *testing.T) {
		for _, as := range lawInputs {
			assert.Equal(t, A.Fold(sum)(as), A.FoldMap[int](sum)(F.Identity[int])(as))
			assert.Equal(t, A.Fold(sum)(as), A.ConcatAll(sum)(as))
		}
	})

	t.Run("FoldMap is Fold after Map for a non-commutative monoid", func(t *testing.T) {
		m := S.Monoid
		for _, as := range lawInputs {
			assert.Equal(t, A.Fold(m)(A.Map(strconv.Itoa)(as)), A.FoldMap[int](m)(strconv.Itoa)(as))
		}
	})

	t.Run("FoldMapWithIndex equals ReduceWithIndex with monoid", func(t *testing.T) {
		f := func(i, a int) string { return fmt.Sprintf("%d:%d,", i, a) }
		for _, as := range lawInputs {
			assert.Equal(t,
				A.ReduceWithIndex(func(i int, acc string, a int) string { return acc + f(i, a) }, "")(as),
				A.FoldMapWithIndex[int](S.Monoid)(f)(as),
			)
		}
	})

	t.Run("ReduceRight equals Reduce over Reverse with flipped arguments", func(t *testing.T) {
		f := func(a int, acc string) string { return acc + strconv.Itoa(a) }
		for _, as := range lawInputs {
			assert.Equal(t,
				A.Reduce(func(acc string, a int) string { return f(a, acc) }, ">")(A.Reverse(as)),
				A.ReduceRight(f, ">")(as),
			)
		}
	})

	t.Run("WithIndex variants ignore index consistently", func(t *testing.T) {
		for _, as := range lawInputs {
			assert.Equal(t, A.Reduce(sub, 100)(as), A.ReduceWithIndex(F.Ignore1of3[int](sub), 100)(as))
			assert.Equal(t, A.ReduceRight(sub, 100)(as), A.ReduceRightWithIndex(F.Ignore1of3[int](sub), 100)(as))
		}
	})
}

func TestMonoidLaws_Success(t *testing.T) {
	data := [][]int{nil, {1}, {2, 3}, {4, 5, 6}}

	t.Run("array monoid", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, A.Monoid[int]())(data))
	})

	t.Run("array semigroup", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, A.Semigroup[int]())(data))
	})

	t.Run("Fold with array monoid equals Flatten", func(t *testing.T) {
		assert.Equal(t, A.Flatten(data), A.Fold(A.Monoid[int]())(data))
		assert.Equal(t, A.Flatten(data), A.ArrayConcatAll(data...))
	})
}

func TestFilterLaws_Success(t *testing.T) {
	t.Run("Filter equals FilterMap of FromPredicate", func(t *testing.T) {
		for _, as := range lawInputs {
			assert.Equal(t, A.FilterMap(O.FromPredicate(isEven))(as), A.Filter(isEven)(as))
		}
	})

	t.Run("FilterWithIndex equals FilterMapWithIndex", func(t *testing.T) {
		pred := func(i, a int) bool { return (i+a)%2 == 0 }
		for _, as := range lawInputs {
			assert.Equal(t,
				A.FilterMapWithIndex(func(i, a int) O.Option[int] { return O.FromPredicate(F.Bind1st(pred, i))(a) })(as),
				A.FilterWithIndex(pred)(as),
			)
		}
	})

	t.Run("Partition equals pair of Filters", func(t *testing.T) {
		for _, as := range lawInputs {
			assert.Equal(t, P.MakePair(A.Filter(isOdd)(as), A.Filter(isEven)(as)), A.Partition(isEven)(as))
		}
	})

	t.Run("PartitionWithIndex equals pair of FilterWithIndex", func(t *testing.T) {
		pred := func(i, _ int) bool { return i%2 == 0 }
		notPred := func(i, a int) bool { return !pred(i, a) }
		for _, as := range lawInputs {
			assert.Equal(t, P.MakePair(A.FilterWithIndex(notPred)(as), A.FilterWithIndex(pred)(as)), A.PartitionWithIndex(pred)(as))
		}
	})

	t.Run("PartitionMap equals pair of FilterMaps", func(t *testing.T) {
		f := E.FromPredicate(isEven, strconv.Itoa)
		for _, as := range lawInputs {
			assert.Equal(t,
				P.MakePair(A.FilterMap(F.Flow3(f, E.Swap[string, int], E.ToOption[int, string]))(as), A.FilterMap(F.Flow2(f, E.ToOption[string, int]))(as)),
				A.PartitionMap(f)(as),
			)
		}
	})

	t.Run("Find, Any and Filter agree", func(t *testing.T) {
		for _, as := range lawInputs {
			assert.Equal(t, A.Head(A.Filter(isEven)(as)), A.FindFirst(isEven)(as))
			assert.Equal(t, A.Last(A.Filter(isEven)(as)), A.FindLast(isEven)(as))
			assert.Equal(t, O.IsSome(A.FindFirst(isEven)(as)), A.Any(isEven)(as))
			sel := O.FromPredicate(isEven)
			assert.Equal(t, A.Head(A.FilterMap(sel)(as)), A.FindFirstMap(sel)(as))
			assert.Equal(t, A.Last(A.FilterMap(sel)(as)), A.FindLastMap(sel)(as))
		}
	})

	t.Run("FilterRef equals Filter", func(t *testing.T) {
		for _, as := range lawInputs {
			assert.Equal(t, A.Filter(isEven)(as), A.FilterRef(func(p *int) bool { return isEven(*p) })(as))
		}
	})
}
