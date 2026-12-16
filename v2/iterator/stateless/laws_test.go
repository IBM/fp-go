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

package stateless

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	RA "github.com/IBM/fp-go/v2/array"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	P "github.com/IBM/fp-go/v2/pair"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

// eqIterator compares iterators by their elements
func eqIterator[A any](e EQ.Eq[A]) EQ.Eq[Iterator[A]] {
	return EQ.ContraMap(ToArray[A])(RA.Eq(e))
}

// countingBy returns an infinite iterator 0, 1, 2, ... that counts the number of evaluated elements
func countingBy(count *int) Iterator[int] {
	return MakeBy(func(i int) int {
		*count++
		return i
	})
}

var statelessInputs = [][]int{
	{},
	{1},
	{1, 2, 3},
	{5, 3, 5, 1, 2, 3, 4},
}

func TestMonadLaws_Success(t *testing.T) {
	eqa := EQ.FromStrictEquals[bool]()
	eqb := EQ.FromStrictEquals[int]()
	eqc := EQ.FromStrictEquals[string]()

	ab := func(a bool) int {
		if a {
			return 1
		}
		return 0
	}
	bc := func(b int) string {
		return fmt.Sprintf("value %d", b)
	}

	laws := L.AssertLaws(t,
		eqIterator(eqa),
		eqIterator(eqb),
		eqIterator(eqc),

		Of[bool],
		Of[int],
		Of[string],

		Of[func(bool) bool],
		Of[func(bool) int],
		Of[func(int) string],
		Of[func(func(bool) int) int],

		MonadMap[bool, bool],
		MonadMap[bool, int],
		MonadMap[bool, string],
		MonadMap[int, string],

		MonadMap[func(int) string, func(func(bool) int) func(bool) string],

		MonadChain[bool, bool],
		MonadChain[bool, int],
		MonadChain[bool, string],
		MonadChain[int, string],

		MonadAp[bool, bool],
		MonadAp[int, bool],
		MonadAp[string, int],
		MonadAp[string, bool],

		MonadAp[int, func(bool) int],
		MonadAp[func(bool) string, func(bool) int],

		ab,
		bc,
	)

	assert.True(t, laws(true))
	assert.True(t, laws(false))
}

func TestMonadLaws_Integration(t *testing.T) {
	f := func(x int) Iterator[int] { return From(x, x*10) }
	g := func(x int) Iterator[string] { return Repeat(x%3, strconv.Itoa(x)) }
	m := Monad[int, int]()

	for i, data := range statelessInputs {
		t.Run(fmt.Sprintf("input %d", i), func(t *testing.T) {
			fa := FromArray(data)
			// functor identity and composition
			assert.Equal(t, ToArray(fa), ToArray(MonadMap(fa, F.Identity[int])))
			assert.Equal(t, ToArray(Map(F.Flow2(N.Mul(2), strconv.Itoa))(fa)), ToArray(F.Pipe2(fa, Map(N.Mul(2)), Map(strconv.Itoa))))
			// right identity
			assert.Equal(t, ToArray(fa), ToArray(MonadChain(fa, Of[int])))
			// associativity
			assert.Equal(t,
				ToArray(Chain(g)(Chain(f)(fa))),
				ToArray(Chain(F.Flow2(f, Chain(g)))(fa)),
			)
			// Map == Chain . Of
			assert.Equal(t, ToArray(Map(N.Add(1))(fa)), ToArray(Chain(F.Flow2(N.Add(1), Of[int]))(fa)))
			// monad instance agrees with the functions
			assert.Equal(t, ToArray(Map(N.Add(1))(fa)), ToArray(m.Map(N.Add(1))(fa)))
			assert.Equal(t, ToArray(Chain(f)(fa)), ToArray(m.Chain(f)(fa)))
			// Flatten == Chain(Identity)
			assert.Equal(t, ToArray(Chain(f)(fa)), ToArray(Flatten(Map(f)(fa))))
		})
	}

	t.Run("left identity", func(t *testing.T) {
		for i := range 5 {
			assert.Equal(t, ToArray(f(i)), ToArray(Chain(f)(Of(i))))
		}
	})

	t.Run("Ap consistent with Chain", func(t *testing.T) {
		fab := From(N.Mul(2), N.Add(10))
		fa := From(5, 3)
		expected := []int{10, 6, 15, 13}
		assert.Equal(t, expected, ToArray(MonadAp(fab, fa)))
		assert.Equal(t, expected, ToArray(Ap[int](fa)(fab)))
		assert.Equal(t, expected, ToArray(Monad[int, int]().Ap(fa)(fab)))
		assert.Equal(t, expected, ToArray(Chain(func(h func(int) int) Iterator[int] { return Map(h)(fa) })(fab)))
	})

	t.Run("ChainFirst keeps the original values", func(t *testing.T) {
		f := func(x int) Iterator[string] { return Repeat(x, strconv.Itoa(x)) }
		assert.Equal(t, []int{1, 2, 2}, ToArray(MonadChainFirst(From(0, 1, 2), f)))
		assert.Equal(t, []int{1, 2, 2}, ToArray(ChainFirst(f)(From(0, 1, 2))))
	})
}

func TestMonoid_Success(t *testing.T) {
	m := Monoid[int]()
	a, b, c := From(1, 2), From(3), From(4, 5)
	assert.Equal(t, ToArray(m.Concat(m.Concat(a, b), c)), ToArray(m.Concat(a, m.Concat(b, c))))
	assert.Equal(t, ToArray(a), ToArray(m.Concat(m.Empty(), a)))
	assert.Equal(t, ToArray(a), ToArray(m.Concat(a, m.Empty())))
	assert.Equal(t, []int{1, 2, 3}, ToArray(m.Concat(a, b)))
}

func TestFoldMap_Success(t *testing.T) {
	for i, data := range statelessInputs {
		t.Run(fmt.Sprintf("input %d", i), func(t *testing.T) {
			fa := FromArray(data)
			viaReduce := Reduce(func(b string, a int) string { return S.Monoid.Concat(b, strconv.Itoa(a)) }, S.Monoid.Empty())(fa)
			assert.Equal(t, viaReduce, FoldMap[int](S.Monoid)(strconv.Itoa)(fa))
			assert.Equal(t, viaReduce, Fold(S.Monoid)(Map(strconv.Itoa)(fa)))
		})
	}
}

func TestFilterConsistency_Success(t *testing.T) {
	even := func(x int) bool { return x%2 == 0 }
	for i, data := range statelessInputs {
		t.Run(fmt.Sprintf("input %d", i), func(t *testing.T) {
			fa := FromArray(data)
			filtered := ToArray(Filter(even)(fa))
			assert.Equal(t, filtered, ToArray(FilterMap(O.FromPredicate(even))(fa)))
			assert.Equal(t, ToArray(Map(N.Mul(2))(fa)), ToArray(FilterMap(F.Flow2(N.Mul(2), O.Of[int]))(fa)))
			assert.Equal(t,
				ToArray(F.Pipe2(fa, Filter(even), Map(N.Mul(2)))),
				ToArray(FilterMap(F.Flow2(O.FromPredicate(even), O.Map(N.Mul(2))))(fa)),
			)
			assert.Equal(t,
				ToArray(Chain(F.Flow2(N.Mul(2), Of[int]))(Filter(even)(fa))),
				ToArray(FilterChain(F.Flow2(O.FromPredicate(even), O.Map(F.Flow2(N.Mul(2), Of[int]))))(fa)),
			)
			assert.Equal(t, Any(even)(fa), len(filtered) > 0)
		})
	}
}

func TestLaziness_Success(t *testing.T) {
	ops := map[string]func(Iterator[int]) any{
		"Map":         func(s Iterator[int]) any { return Map(N.Add(1))(s) },
		"Filter":      func(s Iterator[int]) any { return Filter(N.MoreThan(0))(s) },
		"FilterMap":   func(s Iterator[int]) any { return FilterMap(O.Of[int])(s) },
		"Chain":       func(s Iterator[int]) any { return Chain(Of[int])(s) },
		"ChainFirst":  func(s Iterator[int]) any { return ChainFirst(Of[int])(s) },
		"Ap":          func(s Iterator[int]) any { return Ap[int](s)(Of(N.Add(1))) },
		"Scan":        func(s Iterator[int]) any { return Scan(N.MonoidSum[int]().Concat, 0)(s) },
		"Take":        func(s Iterator[int]) any { return Take[int](2)(s) },
		"DropWhile":   func(s Iterator[int]) any { return DropWhile(N.LessThan(2))(s) },
		"Uniq":        func(s Iterator[int]) any { return StrictUniq(s) },
		"Zip":         func(s Iterator[int]) any { return Zip[int](s)(s) },
		"Compress":    func(s Iterator[int]) any { return Compress[int](Map(N.MoreThan(0))(s))(s) },
		"Cycle":       func(s Iterator[int]) any { return Cycle(s) },
		"Concat":      func(s Iterator[int]) any { return Monoid[int]().Concat(s, s) },
		"ToSeq":       func(s Iterator[int]) any { return ToSeq(s) },
		"ToSeq2":      func(s Iterator[int]) any { return ToSeq2(Zip[int](s)(s)) },
		"FilterChain": func(s Iterator[int]) any { return FilterChain(F.Flow2(Of[int], O.Of[Iterator[int]]))(s) },
	}

	for name, op := range ops {
		t.Run(name, func(t *testing.T) {
			var count int
			result := op(countingBy(&count))
			assert.NotNil(t, result)
			assert.Equal(t, 0, count, "source must not be evaluated during construction")
		})
	}

	t.Run("FromLazy does not run the computation during construction", func(t *testing.T) {
		var count int
		it := FromLazy(func() int { count++; return count })
		assert.Equal(t, 0, count)
		assert.Equal(t, []int{1}, ToArray(it))
		assert.Equal(t, []int{2}, ToArray(FromIO(func() int { count++; return count })))
	})
}

func TestEarlyTermination_Success(t *testing.T) {
	ops := []struct {
		name     string
		op       Operator[int, int]
		expected []int
		pulls    int
	}{
		{"Map", Map(N.Mul(10)), []int{0, 10, 20}, 3},
		{"Filter", Filter(N.MoreThan(2)), []int{3, 4, 5}, 6},
		{"FilterMap", FilterMap(O.FromPredicate(N.MoreThan(2))), []int{3, 4, 5}, 6},
		{"Chain", Chain(func(a int) Iterator[int] { return From(a, a) }), []int{0, 0, 1}, 2},
		{"Scan", Scan(N.MonoidSum[int]().Concat, 0), []int{0, 1, 3}, 3},
		{"DropWhile", DropWhile(N.LessThan(2)), []int{2, 3, 4}, 5},
		{"Uniq", Uniq(F.Identity[int]), []int{0, 1, 2}, 3},
		{"Cycle", Cycle[int], []int{0, 1, 2}, 3},
	}

	for _, tc := range ops {
		t.Run(tc.name, func(t *testing.T) {
			var count int
			assert.Equal(t, tc.expected, ToArray(Take[int](3)(tc.op(countingBy(&count)))))
			assert.Equal(t, tc.pulls, count, "number of evaluated source elements")
		})
	}

	t.Run("ToSeq stops pulling when yield returns false", func(t *testing.T) {
		var count int
		var result []int
		for v := range ToSeq(countingBy(&count)) {
			result = append(result, v)
			if len(result) == 3 {
				break
			}
		}
		assert.Equal(t, []int{0, 1, 2}, result)
		assert.Equal(t, 3, count)
	})

	t.Run("ToSeq2 stops pulling when yield returns false", func(t *testing.T) {
		var count int
		var keys []int
		for k, v := range ToSeq2(Zip[int](Map(strconv.Itoa)(countingBy(&count)))(countingBy(&count))) {
			keys = append(keys, k)
			assert.Equal(t, strconv.Itoa(k), v)
			if len(keys) == 2 {
				break
			}
		}
		assert.Equal(t, []int{0, 1}, keys)
		assert.Equal(t, 4, count)
	})

	t.Run("First evaluates exactly one element", func(t *testing.T) {
		var count int
		assert.Equal(t, O.Of(0), First(countingBy(&count)))
		assert.Equal(t, 1, count)
	})
}

func TestTake_EdgeCases(t *testing.T) {
	assert.Empty(t, ToArray(Take[int](0)(From(1, 2, 3))))
	assert.Empty(t, ToArray(Take[int](-1)(From(1, 2, 3))))
	assert.Empty(t, ToArray(Take[int](3)(Empty[int]())))
	assert.Equal(t, []int{1, 2, 3}, ToArray(Take[int](10)(From(1, 2, 3))))
	assert.Equal(t, []int{7, 7}, ToArray(Repeat(2, 7)))
	assert.Equal(t, []int{5, 6, 7}, ToArray(Take[int](3)(Count(5))))
	assert.Equal(t, []int{1, 2, 1, 2, 1}, ToArray(Take[int](5)(Cycle(From(1, 2)))))

	t.Run("Take(0) never evaluates", func(t *testing.T) {
		var count int
		assert.Empty(t, ToArray(Take[int](0)(countingBy(&count))))
		assert.Equal(t, 0, count)
	})
}

func TestZip_EdgeCases(t *testing.T) {
	assert.Empty(t, ToArray(Zip[int](From("a"))(Empty[int]())))
	assert.Empty(t, ToArray(Zip[int](Empty[string]())(From(1))))
	assert.Equal(t, []Pair[int, string]{P.MakePair(1, "a")}, ToArray(Zip[int](From("a", "b"))(From(1))))
	assert.Equal(t, []Pair[int, string]{P.MakePair(1, "a")}, ToArray(Zip[int](From("a"))(From(1, 2))))
	assert.Equal(t, []string{"1a", "2b"}, ToArray(ZipWith(From(1, 2, 3), From("a", "b"), func(a int, b string) string { return strconv.Itoa(a) + b })))
	assert.Equal(t, []int{1, 3}, ToArray(Compress[int](From(true, false, true))(From(1, 2, 3, 4))))
}

func TestFirstLast_EdgeCases(t *testing.T) {
	assert.Equal(t, O.None[int](), First(Empty[int]()))
	assert.Equal(t, O.None[int](), Last(Empty[int]()))
	assert.Equal(t, O.Of(7), First(Of(7)))
	assert.Equal(t, O.Of(7), Last(Of(7)))
	assert.Equal(t, O.Of(3), Last(From(1, 2, 3)))
}

func TestNextCurrent_Success(t *testing.T) {
	step, ok := O.Unwrap(From(1, 2)())
	assert.True(t, ok)
	assert.Equal(t, 1, Current(step))
	assert.Equal(t, []int{2}, ToArray(Next(step)))
	assert.Equal(t, []int{1, 2}, slices.Collect(ToSeq(From(1, 2))))
}
