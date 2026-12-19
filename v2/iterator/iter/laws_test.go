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

package iter

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/pair"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

// counting returns a sequence over as that increments count for every element pulled
func counting[A any](count *int, as ...A) Seq[A] {
	return func(yield func(A) bool) {
		for _, a := range as {
			countEffect(count)
			if !yield(a) {
				return
			}
		}
	}
}

// counting2 returns a key-value sequence (index, value) that increments count for every pair pulled
func counting2[A any](count *int, as ...A) Seq2[int, A] {
	return func(yield func(int, A) bool) {
		for i, a := range as {
			countEffect(count)
			if !yield(i, a) {
				return
			}
		}
	}
}

// takeN collects at most n elements of a sequence, stopping the iteration early
func takeN[A any](seq Seq[A], n int) []A {
	result := []A{}
	if n <= 0 {
		return result
	}
	for a := range seq {
		result = append(result, a)
		if len(result) >= n {
			break
		}
	}
	return result
}

// takeN2 collects at most n pairs of a key-value sequence, stopping the iteration early
func takeN2[K, A any](seq Seq2[K, A], n int) []Pair[K, A] {
	return takeN(ToSeqPair(seq), n)
}

var lawInputs = [][]int{
	{},
	{1},
	{1, 2, 3},
	{5, 3, 5, 1, 2, 3, 4},
}

func TestFunctorLaws_Success(t *testing.T) {
	f := N.Mul(2)
	g := strconv.Itoa

	for i, data := range lawInputs {
		t.Run(fmt.Sprintf("input %d", i), func(t *testing.T) {
			// identity
			assert.Equal(t, slices.Collect(From(data...)), slices.Collect(MonadMap(From(data...), F.Identity[int])))
			assert.Equal(t, slices.Collect(From(data...)), slices.Collect(MonadMapWithIndex(From(data...), F.Ignore1of2[int](F.Identity[int]))))
			// composition
			assert.Equal(t,
				slices.Collect(Map(F.Flow2(f, g))(From(data...))),
				slices.Collect(F.Pipe2(From(data...), Map(f), Map(g))),
			)
			// MapWithIndex receives a zero based index
			assert.Equal(t,
				slices.Collect(MonadMap(From(data...), F.Flow2(f, g))),
				slices.Collect(MonadMapWithIndex(From(data...), F.Ignore1of2[int](F.Flow2(f, g)))),
			)
		})
	}
}

func TestMonadLaws_Success(t *testing.T) {
	f := func(x int) Seq[int] { return From(x, x*10) }
	g := func(x int) Seq[string] { return Replicate(x%3, strconv.Itoa(x)) }

	chains := map[string]func(Seq[int], Kleisli[int, int]) Seq[int]{
		"Chain":    MonadChain[int, int],
		"ChainSeq": MonadChainSeq[int, int],
		"ChainPar": MonadChainPar[int, int],
	}

	for name, chain := range chains {
		t.Run(name, func(t *testing.T) {
			for _, data := range lawInputs {
				fa := From(data...)
				// right identity
				assert.Equal(t, slices.Collect(fa), slices.Collect(chain(fa, Of[int])))
				// associativity
				assert.Equal(t,
					slices.Collect(MonadChain(chain(fa, f), g)),
					slices.Collect(MonadChain(fa, func(a int) Seq[string] { return MonadChain(f(a), g) })),
				)
				// Map == Chain . Of
				assert.Equal(t,
					slices.Collect(MonadMap(fa, N.Add(1))),
					slices.Collect(chain(fa, F.Flow2(N.Add(1), Of[int]))),
				)
			}
			// left identity
			for i := range 5 {
				assert.Equal(t, slices.Collect(f(i)), slices.Collect(chain(Of(i), f)))
			}
		})
	}

	t.Run("Flatten variants agree with Chain(Identity)", func(t *testing.T) {
		nested := From(From(1, 2), Empty[int](), From(3))
		expected := []int{1, 2, 3}
		assert.Equal(t, expected, slices.Collect(Flatten(nested)))
		assert.Equal(t, expected, slices.Collect(FlattenSeq(nested)))
		assert.Equal(t, expected, slices.Collect(FlattenPar(nested)))
		assert.Equal(t, expected, slices.Collect(MonadChain(nested, F.Identity[Seq[int]])))
	})
}

func TestApplicativeLaws_Success(t *testing.T) {
	fab := From(N.Mul(2), N.Add(10))
	fa := From(5, 3)
	expected := []int{10, 6, 15, 13}

	viaChain := slices.Collect(MonadChain(fab, func(h func(int) int) Seq[int] { return MonadMap(fa, h) }))
	assert.Equal(t, expected, viaChain)

	t.Run("Ap consistent with Chain", func(t *testing.T) {
		assert.Equal(t, expected, slices.Collect(MonadAp(fab, fa)))
		assert.Equal(t, expected, slices.Collect(MonadApSeq(fab, fa)))
		assert.Equal(t, expected, slices.Collect(MonadApPar(fab, fa)))
		assert.Equal(t, expected, slices.Collect(Ap[int](fa)(fab)))
		assert.Equal(t, expected, slices.Collect(ApSeq[int](fa)(fab)))
		assert.Equal(t, expected, slices.Collect(ApPar[int](fa)(fab)))
	})

	t.Run("identity", func(t *testing.T) {
		assert.Equal(t, []int{5, 3}, slices.Collect(MonadAp(Of(F.Identity[int]), fa)))
	})

	t.Run("homomorphism", func(t *testing.T) {
		assert.Equal(t, slices.Collect(Of(N.Mul(2)(7))), slices.Collect(MonadAp(Of(N.Mul(2)), Of(7))))
	})

	t.Run("interchange", func(t *testing.T) {
		assert.Equal(t,
			slices.Collect(MonadAp(fab, Of(4))),
			slices.Collect(MonadAp(Of(func(h func(int) int) int { return h(4) }), fab)),
		)
	})

	t.Run("Flap == Map(apply)", func(t *testing.T) {
		assert.Equal(t, []int{10, 15}, slices.Collect(MonadFlap(fab, 5)))
		assert.Equal(t, []int{10, 15}, slices.Collect(Flap[int](5)(fab)))
	})

	t.Run("empty operands", func(t *testing.T) {
		assert.Empty(t, slices.Collect(MonadAp(Empty[func(int) int](), fa)))
		assert.Empty(t, slices.Collect(MonadAp(fab, Empty[int]())))
	})
}

func TestChainFirst_Success(t *testing.T) {
	t.Run("keeps original values once per inner element", func(t *testing.T) {
		f := func(x int) Seq[string] { return Replicate(x, strconv.Itoa(x)) }
		expected := []int{1, 2, 2}
		assert.Equal(t, expected, slices.Collect(MonadChainFirst(From(0, 1, 2), f)))
		assert.Equal(t, expected, slices.Collect(ChainFirst(f)(From(0, 1, 2))))
		assert.Equal(t, expected, slices.Collect(Tap(f)(From(0, 1, 2))))
	})

	t.Run("IOK variants keep the original value and run the IO", func(t *testing.T) {
		var seen []int
		f := func(x int) IO[string] {
			return func() string {
				recordEffect(&seen, x)
				return strconv.Itoa(x)
			}
		}
		assert.Equal(t, []int{1, 2, 3}, slices.Collect(MonadChainFirstIOK(From(1, 2, 3), f)))
		assert.Equal(t, []int{1, 2, 3}, slices.Collect(ChainFirstIOK(f)(From(1, 2, 3))))
		assert.Equal(t, []int{1, 2, 3}, slices.Collect(TapIOK(f)(From(1, 2, 3))))
		assert.Equal(t, []string{"1", "2", "3"}, slices.Collect(MonadChainIOK(From(1, 2, 3), f)))
		assert.Equal(t, []string{"1", "2", "3"}, slices.Collect(ChainIOK(f)(From(1, 2, 3))))
		assert.Equal(t, []int{1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 3}, seen)
	})
}

func TestTraverseLaws_Success(t *testing.T) {
	collect := O.Map(slices.Collect[int])

	for i, data := range lawInputs {
		t.Run(fmt.Sprintf("input %d", i), func(t *testing.T) {
			fa := From(data...)
			// traverse with Of == Of
			assert.Equal(t, O.Of(slices.Collect(fa)), collect(O.TraverseIter(O.Of[int])(fa)))
			// sequence == traverse(identity)
			foa := MonadMap(fa, O.Of[int])
			assert.Equal(t, collect(O.TraverseIter(F.Identity[Option[int]])(foa)), collect(O.SequenceIter(foa)))
		})
	}

	t.Run("sequence short circuits on None", func(t *testing.T) {
		foa := From(O.Of(1), O.None[int](), O.Of(3))
		assert.Equal(t, O.None[[]int](), collect(O.SequenceIter(foa)))
		assert.Equal(t, O.None[[]int](), collect(O.TraverseIter(F.Identity[Option[int]])(foa)))
	})
}

func TestFoldMap_Success(t *testing.T) {
	m := S.Monoid
	f := strconv.Itoa
	fi := func(i, x int) string { return fmt.Sprintf("%d:%d,", i, x) }

	for i, data := range lawInputs {
		t.Run(fmt.Sprintf("input %d", i), func(t *testing.T) {
			fa := From(data...)
			viaReduce := MonadReduce(fa, func(b string, a int) string { return m.Concat(b, f(a)) }, m.Empty())()
			assert.Equal(t, viaReduce, MonadFoldMap(fa, f, m)())
			assert.Equal(t, viaReduce, FoldMap[int](m)(f)(fa)())
			assert.Equal(t, viaReduce, MonadFold(MonadMap(fa, f), m)())
			assert.Equal(t, viaReduce, Fold(m)(MonadMap(fa, f))())

			viaReduceWithIndex := MonadReduceWithIndex(fa, func(i int, b string, a int) string { return m.Concat(b, fi(i, a)) }, m.Empty())()
			assert.Equal(t, viaReduceWithIndex, MonadFoldMapWithIndex(fa, fi, m)())
			assert.Equal(t, viaReduceWithIndex, FoldMapWithIndex[int](m)(fi)(fa)())
			assert.Equal(t, viaReduceWithIndex, ReduceWithIndex(func(i int, b string, a int) string { return m.Concat(b, fi(i, a)) }, m.Empty())(fa)())

			var cnt int
			fa2 := counting2(&cnt, data...)
			viaReduceWithKey := MonadReduceWithKey(fa2, func(k int, b string, a int) string { return m.Concat(b, fi(k, a)) }, m.Empty())()
			assert.Equal(t, viaReduceWithIndex, viaReduceWithKey)
			assert.Equal(t, viaReduceWithKey, MonadFoldMapWithKey(fa2, fi, m)())
			assert.Equal(t, viaReduceWithKey, FoldMapWithKey[int, int](m)(fi)(fa2)())
			assert.Equal(t, viaReduceWithKey, ReduceWithKey(func(k int, b string, a int) string { return m.Concat(b, fi(k, a)) }, m.Empty())(fa2)())
		})
	}
}

func TestFilterConsistency_Success(t *testing.T) {
	even := func(x int) bool { return x%2 == 0 }
	evenIdx := func(i, _ int) bool { return i%2 == 0 }
	evenKey := func(k, _ int) bool { return k%2 == 0 }
	double := N.Mul(2)

	for i, data := range lawInputs {
		t.Run(fmt.Sprintf("input %d", i), func(t *testing.T) {
			fa := From(data...)
			filtered := slices.Collect(MonadFilter(fa, even))

			assert.Equal(t, filtered, slices.Collect(Filter(even)(fa)))
			assert.Equal(t, filtered, slices.Collect(MonadFilterMap(fa, O.FromPredicate(even))))
			assert.Equal(t, filtered, slices.Collect(MonadFilterWithIndex(fa, F.Ignore1of2[int](even))))
			assert.Equal(t, filtered, slices.Collect(MonadFilterMapWithIndex(fa, F.Ignore1of2[int](O.FromPredicate(even)))))
			assert.Equal(t, filtered, slices.Collect(MonadChainOptionK(fa, O.FromPredicate(even))))

			// FilterMap(Some . f) == Map(f)
			assert.Equal(t, slices.Collect(MonadMap(fa, double)), slices.Collect(FilterMap(F.Flow2(double, O.Of[int]))(fa)))
			// FilterMap(p, f) == Map(f) . Filter(p)
			assert.Equal(t,
				slices.Collect(F.Pipe2(fa, Filter(even), Map(double))),
				slices.Collect(FilterMap(F.Flow2(O.FromPredicate(even), O.Map(double)))(fa)),
			)
			// FilterWithIndex == FilterMapWithIndex(FromPredicate)
			assert.Equal(t,
				slices.Collect(FilterWithIndex(evenIdx)(fa)),
				slices.Collect(FilterMapWithIndex(func(i, a int) Option[int] { return O.FromPredicate(F.Bind1st(evenIdx, i))(a) })(fa)),
			)
			// FilterWithKey == FilterMapWithKey(FromPredicate) and consistent with FilterWithIndex
			var cnt int
			fa2 := counting2(&cnt, data...)
			byKey := slices.Collect(ToSeqPair(FilterWithKey(evenKey)(fa2)))
			assert.Equal(t, byKey, slices.Collect(ToSeqPair(FilterMapWithKey(func(k, a int) Option[int] { return O.FromPredicate(F.Bind1st(evenKey, k))(a) })(fa2))))
			assert.Equal(t, slices.Collect(FilterWithIndex(evenIdx)(fa)), slices.Collect(MonadMap(slices.Values(byKey), pair.Tail[int, int])))
			// MapWithKey consistent with MapWithIndex
			assert.Equal(t,
				slices.Collect(MapWithIndex(func(i, a int) int { return i * a })(fa)),
				slices.Collect(MonadMap(ToSeqPair(MapWithKey(func(k, a int) int { return k * a })(fa2)), pair.Tail[int, int])),
			)
			// Skip(n) == FilterWithIndex(i >= n)
			assert.Equal(t, slices.Collect(FilterWithIndex(func(i, _ int) bool { return i >= 2 })(fa)), slices.Collect(Skip[int](2)(fa)))
		})
	}
}

func TestLaziness_Success(t *testing.T) {
	ops := map[string]func(Seq[int]) any{
		"Map":                func(s Seq[int]) any { return Map(N.Add(1))(s) },
		"MapWithIndex":       func(s Seq[int]) any { return MapWithIndex(func(i, a int) int { return i + a })(s) },
		"Filter":             func(s Seq[int]) any { return Filter(N.MoreThan(0))(s) },
		"FilterWithIndex":    func(s Seq[int]) any { return FilterWithIndex(func(i, _ int) bool { return i > 0 })(s) },
		"FilterMap":          func(s Seq[int]) any { return FilterMap(O.Of[int])(s) },
		"FilterMapWithIndex": func(s Seq[int]) any { return FilterMapWithIndex(F.Ignore1of2[int](O.Of[int]))(s) },
		"Chain":              func(s Seq[int]) any { return Chain(Of[int])(s) },
		"ChainSeq":           func(s Seq[int]) any { return ChainSeq(Of[int])(s) },
		"ChainPar":           func(s Seq[int]) any { return ChainPar(Of[int])(s) },
		"MergeMap":           func(s Seq[int]) any { return MergeMap(Of[int])(s) },
		"ChainFirst":         func(s Seq[int]) any { return ChainFirst(Of[int])(s) },
		"ChainIOK":           func(s Seq[int]) any { return ChainIOK(F.Constant1[int](F.Constant(1)))(s) },
		"ChainFirstIOK":      func(s Seq[int]) any { return ChainFirstIOK(F.Constant1[int](F.Constant(1)))(s) },
		"Ap":                 func(s Seq[int]) any { return Ap[int](s)(Of(N.Add(1))) },
		"Flap":               func(s Seq[int]) any { return Flap[int](1)(MonadMap(s, N.Add[int])) },
		"Scan":               func(s Seq[int]) any { return Scan(add, 0)(s) },
		"Take":               func(s Seq[int]) any { return Take[int](2)(s) },
		"TakeWhile":          func(s Seq[int]) any { return TakeWhile(N.MoreThan(0))(s) },
		"TakeWhileInclusive": func(s Seq[int]) any { return TakeWhileInclusive(N.MoreThan(0))(s) },
		"Skip":               func(s Seq[int]) any { return Skip[int](1)(s) },
		"SkipWhile":          func(s Seq[int]) any { return SkipWhile(N.MoreThan(0))(s) },
		"Uniq":               func(s Seq[int]) any { return StrictUniq(s) },
		"Zip":                func(s Seq[int]) any { return Zip[int](s)(s) },
		"Compress":           func(s Seq[int]) any { return Compress[int](MonadMap(s, N.MoreThan(0)))(s) },
		"Cycle":              func(s Seq[int]) any { return Cycle(s) },
		"Prepend":            func(s Seq[int]) any { return Prepend(0)(s) },
		"Append":             func(s Seq[int]) any { return Append(0)(s) },
		"Async":              func(s Seq[int]) any { return Async(s) },
		"ToSeqPair":          func(s Seq[int]) any { return ToSeqPair(MonadZip(s, s)) },
		"FromSeqPair":        func(s Seq[int]) any { return FromSeqPair(MonadMap(s, F.Bind1st(pair.MakePair[int, int], 0))) },
		"Reduce":             func(s Seq[int]) any { return Reduce(add, 0)(s) },
		"ReduceWithIndex":    func(s Seq[int]) any { return ReduceWithIndex(func(i, b, a int) int { return i + b + a }, 0)(s) },
		"Fold":               func(s Seq[int]) any { return Fold(N.MonoidSum[int]())(s) },
		"FoldMap":            func(s Seq[int]) any { return FoldMap[int](S.Monoid)(strconv.Itoa)(s) },
		"FoldMapWithIndex": func(s Seq[int]) any {
			return FoldMapWithIndex[int](S.Monoid)(func(_, a int) string { return strconv.Itoa(a) })(s)
		},
		"Collect":   func(s Seq[int]) any { return Collect(s) },
		"First":     func(s Seq[int]) any { return First(s) },
		"Last":      func(s Seq[int]) any { return Last(s) },
		"FindFirst": func(s Seq[int]) any { return FindFirst(N.MoreThan(0))(s) },
		"FindLast":  func(s Seq[int]) any { return FindLast(N.MoreThan(0))(s) },
	}

	for name, op := range ops {
		t.Run(name, func(t *testing.T) {
			var count int
			result := op(counting(&count, 1, 2, 3))
			assert.NotNil(t, result)
			assert.Equal(t, 0, count, "source must not be consumed during construction")
		})
	}

	t.Run("Seq2 operators", func(t *testing.T) {
		var count int
		src := counting2(&count, 1, 2, 3)
		_ = MapWithKey(func(k, a int) int { return k + a })(src)
		_ = FilterWithKey(func(k, _ int) bool { return k > 0 })(src)
		_ = FilterMapWithKey(func(_, a int) Option[int] { return O.Of(a) })(src)
		_ = ReduceWithKey(func(k, b, a int) int { return k + b + a }, 0)(src)
		_ = FoldMapWithKey[int, int](S.Monoid)(func(_, a int) string { return strconv.Itoa(a) })(src)
		_ = Async2(src)
		assert.Equal(t, 0, count)
	})

	t.Run("FromIO does not run the IO during construction", func(t *testing.T) {
		var count int
		seq := FromIO(func() int { countEffect(&count); return count })
		assert.Equal(t, 0, count)
		assert.Equal(t, []int{1}, slices.Collect(seq))
		assert.Equal(t, []int{2}, slices.Collect(seq))
	})

	t.Run("MakeBy does not call the generator during construction", func(t *testing.T) {
		var count int
		seq := MakeBy(3, func(i int) int { countEffect(&count); return i })
		assert.Equal(t, 0, count)
		assert.Equal(t, []int{0}, takeN(seq, 1))
		assert.Equal(t, 1, count)
	})
}

func TestEarlyTermination_Success(t *testing.T) {
	data := []int{1, 2, 3, 4, 5, 6, 7, 8}

	// each operator is consumed until 3 elements are produced, expected source pulls given per operator
	ops := []struct {
		name     string
		op       Operator[int, int]
		expected []int
		pulls    int
	}{
		{"Map", Map(N.Mul(10)), []int{10, 20, 30}, 3},
		{"MapWithIndex", MapWithIndex(func(i, a int) int { return i * a }), []int{0, 2, 6}, 3},
		{"Filter", Filter(N.MoreThan(2)), []int{3, 4, 5}, 5},
		{"FilterWithIndex", FilterWithIndex(func(i, _ int) bool { return i%2 == 1 }), []int{2, 4, 6}, 6},
		{"FilterMap", FilterMap(O.FromPredicate(N.MoreThan(2))), []int{3, 4, 5}, 5},
		{"FilterMapWithIndex", FilterMapWithIndex(F.Ignore1of2[int](O.FromPredicate(N.MoreThan(2)))), []int{3, 4, 5}, 5},
		{"ChainOptionK", ChainOptionK(O.FromPredicate(N.MoreThan(2))), []int{3, 4, 5}, 5},
		{"ChainSeq", ChainSeq(func(a int) Seq[int] { return From(a, a) }), []int{1, 1, 2}, 2},
		{"ChainFirstIOK", ChainFirstIOK(F.Constant1[int](F.Constant("x"))), []int{1, 2, 3}, 3},
		{"ChainIOK", ChainIOK(F.Flow2(N.Mul(2), io0[int])), []int{2, 4, 6}, 3},
		{"Scan", Scan(add, 0), []int{1, 3, 6}, 3},
		{"Take", Take[int](3), []int{1, 2, 3}, 3},
		{"TakeWhile", TakeWhile(N.LessThan(10)), []int{1, 2, 3}, 3},
		{"TakeWhileInclusive", TakeWhileInclusive(N.LessThan(10)), []int{1, 2, 3}, 3},
		{"Skip", Skip[int](2), []int{3, 4, 5}, 5},
		{"SkipWhile", SkipWhile(N.LessThan(3)), []int{3, 4, 5}, 5},
		{"Uniq", StrictUniq[int], []int{1, 2, 3}, 3},
		{"Prepend", Prepend(0), []int{0, 1, 2}, 2},
		{"Append", Append(0), []int{1, 2, 3}, 3},
		{"Cycle", Cycle[int], []int{1, 2, 3}, 3},
		{"Compress", Compress[int](Replicate(10, true)), []int{1, 2, 3}, 3},
		{"Zip+ToSeqPair", F.Flow2(Zip[int](From(1, 2, 3, 4)), F.Flow2(ToSeqPair[int, int], Map(pair.Head[int, int]))), []int{1, 2, 3}, 3},
	}

	for _, tc := range ops {
		t.Run(tc.name, func(t *testing.T) {
			var count int
			assert.Equal(t, tc.expected, takeN(tc.op(counting(&count, data...)), 3))
			assert.Equal(t, tc.pulls, count, "number of pulled source elements")
		})
	}

	t.Run("Take pulls n+1 elements when fully consumed", func(t *testing.T) {
		var count int
		assert.Equal(t, []int{1, 2, 3}, slices.Collect(Take[int](3)(counting(&count, data...))))
		assert.Equal(t, 4, count)
	})

	t.Run("TakeWhile pulls the first failing element", func(t *testing.T) {
		var count int
		assert.Equal(t, []int{1, 2}, slices.Collect(TakeWhile(N.LessThan(3))(counting(&count, data...))))
		assert.Equal(t, 3, count)
		count = 0
		assert.Equal(t, []int{1, 2, 3}, slices.Collect(TakeWhileInclusive(N.LessThan(3))(counting(&count, data...))))
		assert.Equal(t, 3, count)
	})

	t.Run("First pulls exactly one element", func(t *testing.T) {
		var count int
		assert.Equal(t, O.Of(1), First(counting(&count, data...))())
		assert.Equal(t, 1, count)
	})

	t.Run("FindFirst stops at the first match", func(t *testing.T) {
		var count int
		assert.Equal(t, O.Of(3), FindFirst(N.MoreThan(2))(counting(&count, data...))())
		assert.Equal(t, 3, count)
	})

	t.Run("Last consumes everything", func(t *testing.T) {
		var count int
		assert.Equal(t, O.Of(8), Last(counting(&count, data...))())
		assert.Equal(t, 8, count)
	})

	t.Run("Seq2 operators", func(t *testing.T) {
		var count int
		assert.Equal(t,
			[]Pair[int, int]{pair.MakePair(0, 1), pair.MakePair(1, 3)},
			takeN2(MapWithKey(func(k, a int) int { return k + a })(counting2(&count, data...)), 2))
		assert.Equal(t, 2, count)

		count = 0
		assert.Equal(t,
			[]Pair[int, int]{pair.MakePair(1, 2), pair.MakePair(3, 4)},
			takeN2(FilterWithKey(func(k, _ int) bool { return k%2 == 1 })(counting2(&count, data...)), 2))
		assert.Equal(t, 4, count)

		count = 0
		assert.Equal(t,
			[]Pair[int, int]{pair.MakePair(1, 20), pair.MakePair(3, 40)},
			takeN2(FilterMapWithKey(func(k, a int) Option[int] {
				return O.FromPredicate(func(int) bool { return k%2 == 1 })(a * 10)
			})(counting2(&count, data...)), 2))
		assert.Equal(t, 4, count)

		count = 0
		assert.Equal(t,
			[]Pair[int, int]{pair.MakePair(0, 1), pair.MakePair(1, 2)},
			takeN2(FromSeqPair(ToSeqPair(counting2(&count, data...))), 2))
		assert.Equal(t, 2, count)
	})

	t.Run("Zip stops pulling both sides", func(t *testing.T) {
		var ca, cb int
		zipped := MonadZip(counting(&ca, data...), counting(&cb, data...))
		assert.Len(t, takeN2(zipped, 2), 2)
		assert.Equal(t, 2, cb)
		assert.LessOrEqual(t, ca, 3)
	})
}

// io0 lifts a value into an IO
func io0[A any](a A) IO[A] {
	return F.Constant(a)
}

func TestReiteration_Success(t *testing.T) {
	// operators with internal state must reset the state for every iteration
	data := From(1, 2, 2, 3, 1, 4)
	ops := map[string]Operator[int, int]{
		"MapWithIndex":       MapWithIndex(func(i, a int) int { return i*10 + a }),
		"FilterWithIndex":    FilterWithIndex(func(i, _ int) bool { return i%2 == 0 }),
		"FilterMapWithIndex": FilterMapWithIndex(func(i, a int) Option[int] { return O.FromPredicate(func(int) bool { return i > 2 })(a) }),
		"Take":               Take[int](3),
		"Skip":               Skip[int](3),
		"SkipWhile":          SkipWhile(N.LessThan(3)),
		"Scan":               Scan(add, 0),
		"Uniq":               StrictUniq[int],
	}
	for name, op := range ops {
		t.Run(name, func(t *testing.T) {
			seq := op(data)
			first := slices.Collect(seq)
			assert.NotEmpty(t, first)
			assert.Equal(t, first, slices.Collect(seq))
		})
	}
}

func TestTake_EdgeCases(t *testing.T) {
	assert.Empty(t, slices.Collect(Take[int](0)(From(1, 2, 3))))
	assert.Empty(t, slices.Collect(Take[int](-1)(From(1, 2, 3))))
	assert.Empty(t, slices.Collect(Take[int](3)(Empty[int]())))
	assert.Equal(t, []int{1, 2, 3}, slices.Collect(Take[int](10)(From(1, 2, 3))))
	assert.Equal(t, []int{1, 2, 3}, slices.Collect(Take[int](3)(From(1, 2, 3))))
	assert.Equal(t, []int{1}, slices.Collect(Take[int](1)(From(1, 2, 3))))
	assert.Equal(t, []int{0, 1, 2}, slices.Collect(Take[int](3)(MakeBy(1000, F.Identity[int]))))
	assert.Equal(t, []int{1, 2, 1, 2, 1}, slices.Collect(Take[int](5)(Cycle(From(1, 2)))))

	t.Run("Take(0) never pulls", func(t *testing.T) {
		var count int
		assert.Empty(t, slices.Collect(Take[int](0)(counting(&count, 1, 2))))
		assert.Equal(t, 0, count)
	})
}

func TestSkip_EdgeCases(t *testing.T) {
	assert.Equal(t, []int{1, 2, 3}, slices.Collect(Skip[int](0)(From(1, 2, 3))))
	assert.Equal(t, []int{1, 2, 3}, slices.Collect(Skip[int](-2)(From(1, 2, 3))))
	assert.Empty(t, slices.Collect(Skip[int](3)(From(1, 2, 3))))
	assert.Empty(t, slices.Collect(Skip[int](5)(From(1, 2, 3))))
	assert.Empty(t, slices.Collect(Skip[int](1)(Empty[int]())))
	// Skip and Take partition a sequence
	for n := range 5 {
		assert.Equal(t, []int{1, 2, 3}, append(slices.Collect(Take[int](n)(From(1, 2, 3))), slices.Collect(Skip[int](n)(From(1, 2, 3)))...))
	}
}

func TestZip_EdgeCases(t *testing.T) {
	pairs := func(s Seq2[int, string]) []Pair[int, string] { return slices.Collect(ToSeqPair(s)) }

	assert.Empty(t, pairs(MonadZip(Empty[int](), From("a", "b"))))
	assert.Empty(t, pairs(MonadZip(From(1, 2), Empty[string]())))
	assert.Equal(t, []Pair[int, string]{pair.MakePair(1, "a")}, pairs(MonadZip(From(1), From("a", "b"))))
	assert.Equal(t, []Pair[int, string]{pair.MakePair(1, "a")}, pairs(MonadZip(From(1, 2), From("a"))))
	assert.Equal(t, []Pair[int, string]{pair.MakePair(1, "a"), pair.MakePair(2, "b")}, pairs(Zip[int](From("a", "b"))(From(1, 2))))
	assert.Equal(t, []Pair[int, string]{pair.MakePair(1, "a"), pair.MakePair(2, "b")}, pairs(MonadZip(Cycle(From(1, 2)), From("a", "b"))))

	t.Run("round trip through pairs", func(t *testing.T) {
		zipped := MonadZip(From(1, 2, 3), From("a", "b", "c"))
		assert.Equal(t, pairs(zipped), pairs(FromSeqPair(ToSeqPair(zipped))))
	})
}

func TestFirstLast_EdgeCases(t *testing.T) {
	assert.Equal(t, O.None[int](), First(Empty[int]())())
	assert.Equal(t, O.None[int](), Last(Empty[int]())())
	assert.Equal(t, O.Of(7), First(Of(7))())
	assert.Equal(t, O.Of(7), Last(Of(7))())
	assert.Equal(t, O.Of(1), First(From(1, 2, 3))())
	assert.Equal(t, O.Of(3), Last(From(1, 2, 3))())
}

// add is the binary sum of two integers
var add = N.MonoidSum[int]().Concat
