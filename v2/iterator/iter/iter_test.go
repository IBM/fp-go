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
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	R "github.com/IBM/fp-go/v2/record"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

// Helper function to collect sequence into a slice
func toSlice[T any](seq Seq[T]) []T {
	return slices.Collect(seq)
}

// Helper function to collect Seq2 into a map
func toMap[K comparable, V any](seq Seq2[K, V]) map[K]V {
	return maps.Collect(seq)
}

func TestOf(t *testing.T) {
	seq := Of(42)
	result := toSlice(seq)
	assert.Equal(t, A.Of(42), result)
}

func TestOf2(t *testing.T) {
	seq := Of2("key", 100)
	result := toMap(seq)
	assert.Equal(t, R.Of("key", 100), result)
}

func TestFrom(t *testing.T) {
	seq := From(1, 2, 3, 4, 5)
	result := toSlice(seq)
	assert.Equal(t, []int{1, 2, 3, 4, 5}, result)
}

func TestEmpty(t *testing.T) {
	seq := Empty[int]()
	result := toSlice(seq)
	assert.Empty(t, result)
}
func TestFromIO_Success(t *testing.T) {
	t.Run("converts IO computation to single-element sequence", func(t *testing.T) {
		io := func() int { return 42 }
		seq := FromIO(io)
		result := toSlice(seq)
		assert.Equal(t, []int{42}, result)
	})

	t.Run("executes IO computation when sequence is consumed", func(t *testing.T) {
		executed := false
		io := func() string {
			executed = true
			return "hello"
		}
		seq := FromIO(io)

		// IO should not be executed yet
		assert.False(t, executed)

		// Consume the sequence
		result := toSlice(seq)

		// Now IO should be executed
		assert.True(t, executed)
		assert.Equal(t, []string{"hello"}, result)
	})

	t.Run("works with different types", func(t *testing.T) {
		t.Run("string", func(t *testing.T) {
			io := func() string { return "test" }
			seq := FromIO(io)
			result := toSlice(seq)
			assert.Equal(t, []string{"test"}, result)
		})

		t.Run("struct", func(t *testing.T) {
			type Person struct {
				Name string
				Age  int
			}
			io := func() Person { return Person{Name: "Alice", Age: 30} }
			seq := FromIO(io)
			result := toSlice(seq)
			assert.Equal(t, []Person{{Name: "Alice", Age: 30}}, result)
		})

		t.Run("pointer", func(t *testing.T) {
			value := 100
			io := func() *int { return &value }
			seq := FromIO(io)
			result := toSlice(seq)
			assert.Len(t, result, 1)
			assert.Equal(t, 100, *result[0])
		})
	})

	t.Run("can be composed with other operations", func(t *testing.T) {
		io := func() int { return 10 }
		seq := F.Pipe1(
			FromIO(io),
			Map(N.Mul(2)),
		)
		result := toSlice(seq)
		assert.Equal(t, []int{20}, result)
	})

	t.Run("can be used in chain operations", func(t *testing.T) {
		io := func() int { return 3 }
		seq := F.Pipe1(
			FromIO(io),
			Chain(func(n int) Seq[int] {
				return From(n, n*2, n*3)
			}),
		)
		result := toSlice(seq)
		assert.Equal(t, []int{3, 6, 9}, result)
	})
}

func TestFromIO_EdgeCases(t *testing.T) {
	t.Run("handles zero value", func(t *testing.T) {
		io := func() int { return 0 }
		seq := FromIO(io)
		result := toSlice(seq)
		assert.Equal(t, []int{0}, result)
	})

	t.Run("handles empty string", func(t *testing.T) {
		io := func() string { return "" }
		seq := FromIO(io)
		result := toSlice(seq)
		assert.Equal(t, []string{""}, result)
	})

	t.Run("handles nil pointer", func(t *testing.T) {
		io := func() *int { return nil }
		seq := FromIO(io)
		result := toSlice(seq)
		assert.Len(t, result, 1)
		assert.Nil(t, result[0])
	})
}

func TestFromIO_Integration(t *testing.T) {
	t.Run("multiple iterations execute IO multiple times", func(t *testing.T) {
		counter := 0
		io := func() int {
			countEffect(&counter)
			return counter
		}
		seq := FromIO(io)

		// First iteration
		result1 := toSlice(seq)
		assert.Equal(t, []int{1}, result1)

		// Second iteration - IO executes again
		result2 := toSlice(seq)
		assert.Equal(t, []int{2}, result2)
	})

	t.Run("works with filter", func(t *testing.T) {
		io := func() int { return 5 }
		seq := F.Pipe1(
			FromIO(io),
			Filter(func(n int) bool { return n > 3 }),
		)
		result := toSlice(seq)
		assert.Equal(t, []int{5}, result)
	})

	t.Run("works with reduce", func(t *testing.T) {
		io := func() int { return 10 }
		resultIO := MonadReduce(
			FromIO(io),
			func(acc, n int) int { return acc + n },
			5,
		)
		assert.Equal(t, 15, resultIO())
	})
}

func TestFromLazy_Success(t *testing.T) {
	t.Run("converts Lazy computation to single-element sequence", func(t *testing.T) {
		lazy := func() int { return 42 }
		seq := FromLazy(lazy)
		result := toSlice(seq)
		assert.Equal(t, []int{42}, result)
	})

	t.Run("defers computation until sequence is consumed", func(t *testing.T) {
		executed := false
		lazy := func() string {
			executed = true
			return "lazy value"
		}
		seq := FromLazy(lazy)

		// Lazy computation should not be executed yet
		assert.False(t, executed)

		// Consume the sequence
		result := toSlice(seq)

		// Now lazy computation should be executed
		assert.True(t, executed)
		assert.Equal(t, []string{"lazy value"}, result)
	})

	t.Run("works with different types", func(t *testing.T) {
		t.Run("bool", func(t *testing.T) {
			lazy := func() bool { return true }
			seq := FromLazy(lazy)
			result := toSlice(seq)
			assert.Equal(t, []bool{true}, result)
		})

		t.Run("slice", func(t *testing.T) {
			lazy := func() []int { return []int{1, 2, 3} }
			seq := FromLazy(lazy)
			result := toSlice(seq)
			assert.Len(t, result, 1)
			assert.Equal(t, []int{1, 2, 3}, result[0])
		})

		t.Run("map", func(t *testing.T) {
			lazy := func() map[string]int {
				return map[string]int{"a": 1, "b": 2}
			}
			seq := FromLazy(lazy)
			result := toSlice(seq)
			assert.Len(t, result, 1)
			assert.Equal(t, map[string]int{"a": 1, "b": 2}, result[0])
		})
	})

	t.Run("can be composed with other operations", func(t *testing.T) {
		lazy := func() int { return 5 }
		seq := F.Pipe1(
			FromLazy(lazy),
			Map(func(n int) int { return n * n }),
		)
		result := toSlice(seq)
		assert.Equal(t, []int{25}, result)
	})

	t.Run("can be used with filterMap", func(t *testing.T) {
		lazy := func() int { return 10 }
		seq := F.Pipe1(
			FromLazy(lazy),
			FilterMap(func(n int) O.Option[string] {
				if n > 5 {
					return O.Some(strconv.Itoa(n))
				}
				return O.None[string]()
			}),
		)
		result := toSlice(seq)
		assert.Equal(t, []string{"10"}, result)
	})
}

func TestFromLazy_EdgeCases(t *testing.T) {
	t.Run("handles expensive computation", func(t *testing.T) {
		lazy := func() int {
			// Simulate expensive computation
			sum := 0
			for i := range 1000 {
				sum += i
			}
			return sum
		}
		seq := FromLazy(lazy)
		result := toSlice(seq)
		assert.Equal(t, []int{499500}, result)
	})

	t.Run("handles function returning function", func(t *testing.T) {
		lazy := func() func(int) int {
			return N.Mul(2)
		}
		seq := FromLazy(lazy)
		result := toSlice(seq)
		assert.Len(t, result, 1)
		assert.Equal(t, 10, result[0](5))
	})
}

func TestFromLazy_Integration(t *testing.T) {
	t.Run("multiple iterations execute lazy computation multiple times", func(t *testing.T) {
		counter := 0
		lazy := func() int {
			countEffect(&counter)
			return counter * 10
		}
		seq := FromLazy(lazy)

		// First iteration
		result1 := toSlice(seq)
		assert.Equal(t, []int{10}, result1)

		// Second iteration - lazy computation executes again
		result2 := toSlice(seq)
		assert.Equal(t, []int{20}, result2)
	})

	t.Run("works with append and prepend", func(t *testing.T) {
		lazy := func() int { return 2 }
		seq := F.Pipe1(
			FromLazy(lazy),
			Prepend(1),
		)
		seq = Append(3)(seq)
		result := toSlice(seq)
		assert.Equal(t, []int{1, 2, 3}, result)
	})

	t.Run("works with zip", func(t *testing.T) {
		lazy1 := func() int { return 1 }
		lazy2 := func() string { return "a" }
		seq := MonadZip(FromLazy(lazy1), FromLazy(lazy2))
		result := toMap(seq)
		assert.Equal(t, map[int]string{1: "a"}, result)
	})

	t.Run("works with foldMap", func(t *testing.T) {
		lazy := func() int { return 7 }
		result := MonadFoldMap(
			FromLazy(lazy),
			func(n int) string { return strings.Repeat("*", n) },
			S.Monoid,
		)
		assert.Equal(t, "*******", result())
	})
}

func TestFromIO_vs_FromLazy(t *testing.T) {
	t.Run("FromLazy delegates to FromIO", func(t *testing.T) {
		value := 42
		io := func() int { return value }
		lazy := func() int { return value }

		seqIO := FromIO(io)
		seqLazy := FromLazy(lazy)

		resultIO := toSlice(seqIO)
		resultLazy := toSlice(seqLazy)

		assert.Equal(t, resultIO, resultLazy)
	})

	t.Run("both handle side effects similarly", func(t *testing.T) {
		counterIO := 0
		counterLazy := 0

		io := func() int {
			counterIO++
			return counterIO
		}
		lazy := func() int {
			counterLazy++
			return counterLazy
		}

		seqIO := FromIO(io)
		seqLazy := FromLazy(lazy)

		// Both should execute on consumption
		resultIO := toSlice(seqIO)
		resultLazy := toSlice(seqLazy)

		assert.Equal(t, []int{1}, resultIO)
		assert.Equal(t, []int{1}, resultLazy)
		assert.Equal(t, 1, counterIO)
		assert.Equal(t, 1, counterLazy)
	})
}

func TestMonadMap(t *testing.T) {
	seq := From(1, 2, 3)
	doubled := MonadMap(seq, N.Mul(2))
	result := toSlice(doubled)
	assert.Equal(t, []int{2, 4, 6}, result)
}

func TestMap(t *testing.T) {
	seq := From(1, 2, 3)
	double := Map(N.Mul(2))
	result := toSlice(double(seq))
	assert.Equal(t, []int{2, 4, 6}, result)
}

func TestMonadMapWithIndex(t *testing.T) {
	seq := From("a", "b", "c")
	indexed := MonadMapWithIndex(seq, func(i int, s string) string {
		return fmt.Sprintf("%d:%s", i, s)
	})
	result := toSlice(indexed)
	assert.Equal(t, []string{"0:a", "1:b", "2:c"}, result)
}

func TestMapWithIndex(t *testing.T) {
	seq := From("a", "b", "c")
	indexer := MapWithIndex(func(i int, s string) string {
		return fmt.Sprintf("%d:%s", i, s)
	})
	result := toSlice(indexer(seq))
	assert.Equal(t, []string{"0:a", "1:b", "2:c"}, result)
}

func TestMonadMapWithKey(t *testing.T) {
	seq := Of2("x", 10)
	doubled := MonadMapWithKey(seq, func(k string, v int) int { return v * 2 })
	result := toMap(doubled)
	assert.Equal(t, map[string]int{"x": 20}, result)
}

func TestMapWithKey(t *testing.T) {
	seq := Of2("x", 10)
	doubler := MapWithKey(func(k string, v int) int { return v * 2 })
	result := toMap(doubler(seq))
	assert.Equal(t, map[string]int{"x": 20}, result)
}

func TestMonadFilter(t *testing.T) {
	seq := From(1, 2, 3, 4, 5)
	evens := MonadFilter(seq, func(x int) bool { return x%2 == 0 })
	result := toSlice(evens)
	assert.Equal(t, []int{2, 4}, result)
}

func TestFilter(t *testing.T) {
	seq := From(1, 2, 3, 4, 5)
	isEven := Filter(func(x int) bool { return x%2 == 0 })
	result := toSlice(isEven(seq))
	assert.Equal(t, []int{2, 4}, result)
}

func TestMonadFilterWithIndex(t *testing.T) {
	seq := From("a", "b", "c", "d")
	oddIndices := MonadFilterWithIndex(seq, func(i int, _ string) bool { return i%2 == 1 })
	result := toSlice(oddIndices)
	assert.Equal(t, []string{"b", "d"}, result)
}

func TestFilterWithIndex(t *testing.T) {
	seq := From("a", "b", "c", "d")
	oddIndexFilter := FilterWithIndex(func(i int, _ string) bool { return i%2 == 1 })
	result := toSlice(oddIndexFilter(seq))
	assert.Equal(t, []string{"b", "d"}, result)
}

func TestMonadFilterWithKey(t *testing.T) {
	seq := Of2("x", 10)
	filtered := MonadFilterWithKey(seq, func(k string, v int) bool { return v > 5 })
	result := toMap(filtered)
	assert.Equal(t, map[string]int{"x": 10}, result)

	seq2 := Of2("y", 3)
	filtered2 := MonadFilterWithKey(seq2, func(k string, v int) bool { return v > 5 })
	result2 := toMap(filtered2)
	assert.Equal(t, map[string]int{}, result2)
}

func TestFilterWithKey(t *testing.T) {
	seq := Of2("x", 10)
	filter := FilterWithKey(func(k string, v int) bool { return v > 5 })
	result := toMap(filter(seq))
	assert.Equal(t, map[string]int{"x": 10}, result)
}

func TestMonadFilterMap(t *testing.T) {
	seq := From(1, 2, 3, 4)
	result := MonadFilterMap(seq, func(x int) Option[int] {
		if x%2 == 0 {
			return O.Some(x * 10)
		}
		return O.None[int]()
	})
	assert.Equal(t, []int{20, 40}, toSlice(result))
}

func TestFilterMap(t *testing.T) {
	seq := From(1, 2, 3, 4)
	filterMapper := FilterMap(func(x int) Option[int] {
		if x%2 == 0 {
			return O.Some(x * 10)
		}
		return O.None[int]()
	})
	result := toSlice(filterMapper(seq))
	assert.Equal(t, []int{20, 40}, result)
}

func TestMonadFilterMapWithIndex(t *testing.T) {
	seq := From("a", "b", "c")
	result := MonadFilterMapWithIndex(seq, func(i int, s string) Option[string] {
		if i%2 == 0 {
			return O.Some(strings.ToUpper(s))
		}
		return O.None[string]()
	})
	assert.Equal(t, []string{"A", "C"}, toSlice(result))
}

func TestFilterMapWithIndex(t *testing.T) {
	seq := From("a", "b", "c")
	filterMapper := FilterMapWithIndex(func(i int, s string) Option[string] {
		if i%2 == 0 {
			return O.Some(strings.ToUpper(s))
		}
		return O.None[string]()
	})
	result := toSlice(filterMapper(seq))
	assert.Equal(t, []string{"A", "C"}, result)
}

func TestMonadFilterMapWithKey(t *testing.T) {
	seq := Of2("x", 10)
	result := MonadFilterMapWithKey(seq, func(k string, v int) Option[int] {
		if v > 5 {
			return O.Some(v * 2)
		}
		return O.None[int]()
	})
	assert.Equal(t, map[string]int{"x": 20}, toMap(result))
}

func TestFilterMapWithKey(t *testing.T) {
	seq := Of2("x", 10)
	filterMapper := FilterMapWithKey(func(k string, v int) Option[int] {
		if v > 5 {
			return O.Some(v * 2)
		}
		return O.None[int]()
	})
	result := toMap(filterMapper(seq))
	assert.Equal(t, map[string]int{"x": 20}, result)
}

func TestMonadChain(t *testing.T) {
	seq := From(1, 2)
	result := MonadChain(seq, func(x int) Seq[int] {
		return From(x, x*10)
	})
	assert.Equal(t, []int{1, 10, 2, 20}, toSlice(result))
}

func TestChain(t *testing.T) {
	seq := From(1, 2)
	chainer := Chain(func(x int) Seq[int] {
		return From(x, x*10)
	})
	result := toSlice(chainer(seq))
	assert.Equal(t, []int{1, 10, 2, 20}, result)
}

func TestFlatten(t *testing.T) {
	seq := From(From(1, 2), From(3, 4))
	result := Flatten(seq)
	assert.Equal(t, []int{1, 2, 3, 4}, toSlice(result))
}

func TestMonadAp(t *testing.T) {
	fns := From(
		N.Mul(2),
		N.Add(10),
	)
	vals := From(1, 2)
	result := MonadAp(fns, vals)
	assert.Equal(t, []int{2, 4, 11, 12}, toSlice(result))
}

func TestAp(t *testing.T) {
	fns := From(
		N.Mul(2),
		N.Add(10),
	)
	vals := From(1, 2)
	applier := Ap[int](vals)
	result := toSlice(applier(fns))
	assert.Equal(t, []int{2, 4, 11, 12}, result)
}

func TestApCurried(t *testing.T) {
	f := F.Curry3(func(s1 string, n int, s2 string) string {
		return fmt.Sprintf("%s-%d-%s", s1, n, s2)
	})

	result := F.Pipe4(
		Of(f),
		Ap[func(int) func(string) string](From("a", "b")),
		Ap[func(string) string](From(1, 2)),
		Ap[string](From("c", "d")),
		toSlice[string],
	)

	expected := []string{"a-1-c", "a-1-d", "a-2-c", "a-2-d", "b-1-c", "b-1-d", "b-2-c", "b-2-d"}
	assert.Equal(t, expected, result)
}

func TestMakeBy(t *testing.T) {
	seq := MakeBy(5, func(i int) int { return i * i })
	result := toSlice(seq)
	assert.Equal(t, []int{0, 1, 4, 9, 16}, result)
}

func TestMakeByZero(t *testing.T) {
	seq := MakeBy(0, F.Identity)
	result := toSlice(seq)
	assert.Empty(t, result)
}

func TestMakeByNegative(t *testing.T) {
	seq := MakeBy(-5, F.Identity)
	result := toSlice(seq)
	assert.Empty(t, result)
}

func TestReplicate(t *testing.T) {
	seq := Replicate(3, "hello")
	result := toSlice(seq)
	assert.Equal(t, []string{"hello", "hello", "hello"}, result)
}

func TestMonadReduce(t *testing.T) {
	seq := From(1, 2, 3, 4)
	sum := MonadReduce(seq, func(acc, x int) int { return acc + x }, 0)
	assert.Equal(t, 10, sum())
}

func TestReduce(t *testing.T) {
	seq := From(1, 2, 3, 4)
	sum := Reduce(func(acc, x int) int { return acc + x }, 0)
	result := sum(seq)
	assert.Equal(t, 10, result())
}

func TestMonadReduceWithIndex(t *testing.T) {
	seq := From(10, 20, 30)
	result := MonadReduceWithIndex(seq, func(i, acc, x int) int {
		return acc + (i * x)
	}, 0)
	// 0*10 + 1*20 + 2*30 = 0 + 20 + 60 = 80
	assert.Equal(t, 80, result())
}

func TestReduceWithIndex(t *testing.T) {
	seq := From(10, 20, 30)
	reducer := ReduceWithIndex(func(i, acc, x int) int {
		return acc + (i * x)
	}, 0)
	result := reducer(seq)
	assert.Equal(t, 80, result())
}

func TestMonadReduceWithKey(t *testing.T) {
	seq := Of2("x", 10)
	result := MonadReduceWithKey(seq, func(k string, acc, v int) int {
		return acc + v
	}, 0)
	assert.Equal(t, 10, result())
}

func TestReduceWithKey(t *testing.T) {
	seq := Of2("x", 10)
	reducer := ReduceWithKey(func(k string, acc, v int) int {
		return acc + v
	}, 0)
	result := reducer(seq)
	assert.Equal(t, 10, result())
}

func TestMonadFold(t *testing.T) {
	seq := From("Hello", " ", "World")
	result := MonadFold(seq, S.Monoid)
	assert.Equal(t, "Hello World", result())
}

func TestFold(t *testing.T) {
	seq := From("Hello", " ", "World")
	folder := Fold(S.Monoid)
	result := folder(seq)
	assert.Equal(t, "Hello World", result())
}

func TestMonadFoldMap(t *testing.T) {
	seq := From(1, 2, 3)
	result := MonadFoldMap(seq, strconv.Itoa, S.Monoid)
	assert.Equal(t, "123", result())
}

func TestFoldMap(t *testing.T) {
	seq := From(1, 2, 3)
	folder := FoldMap[int](S.Monoid)(strconv.Itoa)
	result := folder(seq)
	assert.Equal(t, "123", result())
}

func TestMonadFoldMapWithIndex(t *testing.T) {
	seq := From("a", "b", "c")
	result := MonadFoldMapWithIndex(seq, func(i int, s string) string {
		return fmt.Sprintf("%d:%s ", i, s)
	}, S.Monoid)
	assert.Equal(t, "0:a 1:b 2:c ", result())
}

func TestFoldMapWithIndex(t *testing.T) {
	seq := From("a", "b", "c")
	folder := FoldMapWithIndex[string](S.Monoid)(func(i int, s string) string {
		return fmt.Sprintf("%d:%s ", i, s)
	})
	result := folder(seq)
	assert.Equal(t, "0:a 1:b 2:c ", result())
}

func TestMonadFoldMapWithKey(t *testing.T) {
	seq := Of2("x", 10)
	result := MonadFoldMapWithKey(seq, func(k string, v int) string {
		return fmt.Sprintf("%s:%d ", k, v)
	}, S.Monoid)
	assert.Equal(t, "x:10 ", result())
}

func TestFoldMapWithKey(t *testing.T) {
	seq := Of2("x", 10)
	folder := FoldMapWithKey[string, int](S.Monoid)(func(k string, v int) string {
		return fmt.Sprintf("%s:%d ", k, v)
	})
	result := folder(seq)
	assert.Equal(t, "x:10 ", result())
}

func TestMonadFlap(t *testing.T) {
	fns := From(
		N.Mul(2),
		N.Add(10),
	)
	result := MonadFlap(fns, 5)
	assert.Equal(t, []int{10, 15}, toSlice(result))
}

func TestFlap(t *testing.T) {
	fns := From(
		N.Mul(2),
		N.Add(10),
	)
	flapper := Flap[int](5)
	result := toSlice(flapper(fns))
	assert.Equal(t, []int{10, 15}, result)
}

func TestPrepend(t *testing.T) {
	seq := From(2, 3, 4)
	result := Prepend(1)(seq)
	assert.Equal(t, []int{1, 2, 3, 4}, toSlice(result))
}

func TestAppend(t *testing.T) {
	seq := From(1, 2, 3)
	result := Append(4)(seq)
	assert.Equal(t, []int{1, 2, 3, 4}, toSlice(result))
}

func TestMonadZip(t *testing.T) {
	seqA := From(1, 2, 3)
	seqB := From("a", "b")
	result := MonadZip(seqB, seqA)

	var pairs []string
	for a, b := range result {
		pairs = append(pairs, fmt.Sprintf("%d:%s", b, a))
	}
	assert.Equal(t, []string{"1:a", "2:b"}, pairs)
}

func TestZip(t *testing.T) {
	seqA := From(1, 2, 3)
	seqB := From("a", "b", "c")
	zipWithA := Zip[int](seqB)
	result := zipWithA(seqA)

	var pairs []string
	for a, b := range result {
		pairs = append(pairs, fmt.Sprintf("%d:%s", a, b))
	}
	assert.Equal(t, []string{"1:a", "2:b", "3:c"}, pairs)
}

func TestMonoid(t *testing.T) {
	m := Monoid[int]()
	seq1 := From(1, 2)
	seq2 := From(3, 4)
	result := m.Concat(seq1, seq2)
	assert.Equal(t, []int{1, 2, 3, 4}, toSlice(result))
}

func TestMonoidEmpty(t *testing.T) {
	m := Monoid[int]()
	empty := m.Empty()
	assert.Empty(t, toSlice(empty))
}

func TestMonoidAssociativity(t *testing.T) {
	m := Monoid[int]()
	seq1 := From(1, 2)
	seq2 := From(3, 4)
	seq3 := From(5, 6)

	// (seq1 + seq2) + seq3
	left := m.Concat(m.Concat(seq1, seq2), seq3)
	// seq1 + (seq2 + seq3)
	right := m.Concat(seq1, m.Concat(seq2, seq3))

	assert.Equal(t, toSlice(left), toSlice(right))
}

func TestMonoidIdentity(t *testing.T) {
	m := Monoid[int]()
	seq := From(1, 2, 3)
	empty := m.Empty()

	// seq + empty = seq
	leftIdentity := m.Concat(seq, empty)
	assert.Equal(t, []int{1, 2, 3}, toSlice(leftIdentity))

	// empty + seq = seq
	rightIdentity := m.Concat(empty, seq)
	assert.Equal(t, []int{1, 2, 3}, toSlice(rightIdentity))
}

func TestPipelineComposition(t *testing.T) {
	// Test a complex pipeline
	result := F.Pipe4(
		From(1, 2, 3, 4, 5, 6),
		Filter(func(x int) bool { return x%2 == 0 }),
		Map(N.Mul(10)),
		Prepend(0),
		toSlice[int],
	)
	assert.Equal(t, []int{0, 20, 40, 60}, result)
}

func TestLazyEvaluation(t *testing.T) {
	// Test that operations are lazy
	callCount := 0
	seq := From(1, 2, 3, 4, 5)
	mapped := MonadMap(seq, func(x int) int {
		callCount++
		return x * 2
	})

	// No calls yet since we haven't iterated
	assert.Equal(t, 0, callCount)

	// Iterate only first 2 elements
	count := 0
	for range mapped {
		countEffect(&count)
		if count == 2 {
			break
		}
	}

	// Should have called the function only twice
	assert.Equal(t, 2, callCount)
}

func ExampleFoldMap() {
	seq := From("a", "b", "c")
	fold := FoldMap[string](S.Monoid)(strings.ToUpper)
	result := fold(seq)
	fmt.Println(result())
	// Output: ABC
}

func ExampleChain() {
	seq := From(1, 2)
	result := F.Pipe2(
		seq,
		Chain(func(x int) Seq[int] {
			return From(x, x*10)
		}),
		toSlice[int],
	)
	fmt.Println(result)
	// Output: [1 10 2 20]
}

func ExampleMonoid() {
	m := Monoid[int]()
	seq1 := From(1, 2, 3)
	seq2 := From(4, 5, 6)
	combined := m.Concat(seq1, seq2)
	result := toSlice(combined)
	fmt.Println(result)
	// Output: [1 2 3 4 5 6]
}

func TestMonadMapToArray(t *testing.T) {
	seq := From(1, 2, 3)
	result := MonadMapToArray(seq, N.Mul(2))
	assert.Equal(t, []int{2, 4, 6}, result)
}

func TestMonadMapToArrayEmpty(t *testing.T) {
	seq := Empty[int]()
	result := MonadMapToArray(seq, N.Mul(2))
	assert.Empty(t, result)
}

func TestMapToArray(t *testing.T) {
	seq := From(1, 2, 3)
	mapper := MapToArray(N.Mul(2))
	result := mapper(seq)
	assert.Equal(t, []int{2, 4, 6}, result)
}

func TestMapToArrayIdentity(t *testing.T) {
	seq := From("a", "b", "c")
	mapper := MapToArray(F.Identity[string])
	result := mapper(seq)
	assert.Equal(t, []string{"a", "b", "c"}, result)
}

// TestSkip tests basic Skip functionality
func TestSkip(t *testing.T) {
	t.Run("skips first n elements from sequence", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5)
		result := toSlice(Skip[int](3)(seq))
		assert.Equal(t, []int{4, 5}, result)
	})

	t.Run("skips first element", func(t *testing.T) {
		seq := From(10, 20, 30)
		result := toSlice(Skip[int](1)(seq))
		assert.Equal(t, []int{20, 30}, result)
	})

	t.Run("skips all elements when n equals length", func(t *testing.T) {
		seq := From(1, 2, 3)
		result := toSlice(Skip[int](3)(seq))
		assert.Empty(t, result)
	})

	t.Run("skips all elements when n exceeds length", func(t *testing.T) {
		seq := From(1, 2, 3)
		result := toSlice(Skip[int](10)(seq))
		assert.Empty(t, result)
	})

	t.Run("skips from string sequence", func(t *testing.T) {
		seq := From("a", "b", "c", "d", "e")
		result := toSlice(Skip[string](2)(seq))
		assert.Equal(t, []string{"c", "d", "e"}, result)
	})

	t.Run("skips from single element sequence", func(t *testing.T) {
		seq := From(42)
		result := toSlice(Skip[int](1)(seq))
		assert.Empty(t, result)
	})

	t.Run("skips from large sequence", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
		result := toSlice(Skip[int](7)(seq))
		assert.Equal(t, []int{8, 9, 10}, result)
	})
}

// TestSkipZeroOrNegative tests Skip with zero or negative values
func TestSkipZeroOrNegative(t *testing.T) {
	t.Run("returns all elements when n is zero", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5)
		result := toSlice(Skip[int](0)(seq))
		assert.Equal(t, []int{1, 2, 3, 4, 5}, result)
	})

	t.Run("returns all elements when n is negative", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5)
		result := toSlice(Skip[int](-1)(seq))
		assert.Equal(t, []int{1, 2, 3, 4, 5}, result)
	})

	t.Run("returns all elements when n is large negative", func(t *testing.T) {
		seq := From("a", "b", "c")
		result := toSlice(Skip[string](-100)(seq))
		assert.Equal(t, []string{"a", "b", "c"}, result)
	})
}

// TestSkipEmpty tests Skip with empty sequences
func TestSkipEmpty(t *testing.T) {
	t.Run("returns empty from empty integer sequence", func(t *testing.T) {
		seq := Empty[int]()
		result := toSlice(Skip[int](5)(seq))
		assert.Empty(t, result)
	})

	t.Run("returns empty from empty string sequence", func(t *testing.T) {
		seq := Empty[string]()
		result := toSlice(Skip[string](3)(seq))
		assert.Empty(t, result)
	})

	t.Run("returns empty when skipping zero from empty", func(t *testing.T) {
		seq := Empty[int]()
		result := toSlice(Skip[int](0)(seq))
		assert.Empty(t, result)
	})
}

// TestSkipWithComplexTypes tests Skip with complex data types
func TestSkipWithComplexTypes(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}

	t.Run("skips structs", func(t *testing.T) {
		seq := From(
			Person{"Alice", 30},
			Person{"Bob", 25},
			Person{"Charlie", 35},
			Person{"David", 28},
		)
		result := toSlice(Skip[Person](2)(seq))
		expected := []Person{
			{"Charlie", 35},
			{"David", 28},
		}
		assert.Equal(t, expected, result)
	})

	t.Run("skips pointers", func(t *testing.T) {
		p1 := &Person{"Alice", 30}
		p2 := &Person{"Bob", 25}
		p3 := &Person{"Charlie", 35}
		seq := From(p1, p2, p3)
		result := toSlice(Skip[*Person](1)(seq))
		assert.Equal(t, []*Person{p2, p3}, result)
	})

	t.Run("skips slices", func(t *testing.T) {
		seq := From([]int{1, 2}, []int{3, 4}, []int{5, 6}, []int{7, 8})
		result := toSlice(Skip[[]int](2)(seq))
		expected := [][]int{{5, 6}, {7, 8}}
		assert.Equal(t, expected, result)
	})
}

// TestSkipWithChainedOperations tests Skip with other sequence operations
func TestSkipWithChainedOperations(t *testing.T) {
	t.Run("skip after map", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5)
		mapped := MonadMap(seq, N.Mul(2))
		result := toSlice(Skip[int](2)(mapped))
		assert.Equal(t, []int{6, 8, 10}, result)
	})

	t.Run("skip after filter", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
		filtered := MonadFilter(seq, func(x int) bool { return x%2 == 0 })
		result := toSlice(Skip[int](2)(filtered))
		assert.Equal(t, []int{6, 8, 10}, result)
	})

	t.Run("map after skip", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5)
		skipped := Skip[int](2)(seq)
		result := toSlice(MonadMap(skipped, N.Mul(10)))
		assert.Equal(t, []int{30, 40, 50}, result)
	})

	t.Run("filter after skip", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5, 6, 7, 8)
		skipped := Skip[int](2)(seq)
		result := toSlice(MonadFilter(skipped, func(x int) bool { return x%2 == 0 }))
		assert.Equal(t, []int{4, 6, 8}, result)
	})

	t.Run("skip after chain", func(t *testing.T) {
		seq := From(1, 2, 3)
		chained := MonadChain(seq, func(x int) Seq[int] {
			return From(x, x*10)
		})
		result := toSlice(Skip[int](3)(chained))
		assert.Equal(t, []int{20, 3, 30}, result)
	})

	t.Run("multiple skips", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
		skipped1 := Skip[int](2)(seq)
		skipped2 := Skip[int](3)(skipped1)
		result := toSlice(skipped2)
		assert.Equal(t, []int{6, 7, 8, 9, 10}, result)
	})

	t.Run("skip and take", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
		skipped := Skip[int](3)(seq)
		taken := Take[int](3)(skipped)
		result := toSlice(taken)
		assert.Equal(t, []int{4, 5, 6}, result)
	})

	t.Run("take and skip", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
		taken := Take[int](7)(seq)
		skipped := Skip[int](2)(taken)
		result := toSlice(skipped)
		assert.Equal(t, []int{3, 4, 5, 6, 7}, result)
	})
}

// TestSkipWithReplicate tests Skip with Replicate
func TestSkipWithReplicate(t *testing.T) {
	t.Run("skips from replicated sequence", func(t *testing.T) {
		seq := Replicate(10, 42)
		result := toSlice(Skip[int](7)(seq))
		assert.Equal(t, []int{42, 42, 42}, result)
	})

	t.Run("skips all from short replicate", func(t *testing.T) {
		seq := Replicate(2, "hello")
		result := toSlice(Skip[string](5)(seq))
		assert.Empty(t, result)
	})

	t.Run("skips zero from replicate", func(t *testing.T) {
		seq := Replicate(3, 100)
		result := toSlice(Skip[int](0)(seq))
		assert.Equal(t, []int{100, 100, 100}, result)
	})
}

// TestSkipWithMakeBy tests Skip with MakeBy
func TestSkipWithMakeBy(t *testing.T) {
	t.Run("skips from generated sequence", func(t *testing.T) {
		seq := MakeBy(10, func(i int) int { return i * i })
		result := toSlice(Skip[int](5)(seq))
		assert.Equal(t, []int{25, 36, 49, 64, 81}, result)
	})

	t.Run("skips more than generated", func(t *testing.T) {
		seq := MakeBy(3, func(i int) int { return i + 1 })
		result := toSlice(Skip[int](10)(seq))
		assert.Empty(t, result)
	})
}

// TestSkipWithPrependAppend tests Skip with Prepend and Append
func TestSkipWithPrependAppend(t *testing.T) {
	t.Run("skip from prepended sequence", func(t *testing.T) {
		seq := From(2, 3, 4, 5)
		prepended := Prepend(1)(seq)
		result := toSlice(Skip[int](2)(prepended))
		assert.Equal(t, []int{3, 4, 5}, result)
	})

	t.Run("skip from appended sequence", func(t *testing.T) {
		seq := From(1, 2, 3)
		appended := Append(4)(seq)
		result := toSlice(Skip[int](2)(appended))
		assert.Equal(t, []int{3, 4}, result)
	})

	t.Run("skip includes appended element", func(t *testing.T) {
		seq := From(1, 2, 3)
		appended := Append(4)(seq)
		result := toSlice(Skip[int](3)(appended))
		assert.Equal(t, []int{4}, result)
	})
}

// TestSkipWithFlatten tests Skip with Flatten
func TestSkipWithFlatten(t *testing.T) {
	t.Run("skips from flattened sequence", func(t *testing.T) {
		nested := From(From(1, 2), From(3, 4), From(5, 6))
		flattened := Flatten(nested)
		result := toSlice(Skip[int](3)(flattened))
		assert.Equal(t, []int{4, 5, 6}, result)
	})

	t.Run("skips from flattened with empty inner sequences", func(t *testing.T) {
		nested := From(From(1, 2), Empty[int](), From(3, 4))
		flattened := Flatten(nested)
		result := toSlice(Skip[int](2)(flattened))
		assert.Equal(t, []int{3, 4}, result)
	})
}

// TestSkipDoesNotConsumeSkippedElements tests that Skip is efficient
func TestSkipDoesNotConsumeSkippedElements(t *testing.T) {
	t.Run("processes all elements including skipped", func(t *testing.T) {
		callCount := 0
		seq := MonadMap(From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10), func(x int) int {
			callCount++
			return x * 2
		})

		skipped := Skip[int](7)(seq)

		result := []int{}
		for v := range skipped {
			result = append(result, v)
		}

		assert.Equal(t, []int{16, 18, 20}, result)
		// Skip still needs to iterate through skipped elements to count them
		assert.Equal(t, 10, callCount, "should process all elements")
	})
}

// TestSkipEdgeCases tests edge cases
func TestSkipEdgeCases(t *testing.T) {
	t.Run("skip 0 from single element", func(t *testing.T) {
		seq := From(42)
		result := toSlice(Skip[int](0)(seq))
		assert.Equal(t, []int{42}, result)
	})

	t.Run("skip 1 from single element", func(t *testing.T) {
		seq := From(42)
		result := toSlice(Skip[int](1)(seq))
		assert.Empty(t, result)
	})

	t.Run("skip large number from small sequence", func(t *testing.T) {
		seq := From(1, 2)
		result := toSlice(Skip[int](1000000)(seq))
		assert.Empty(t, result)
	})

	t.Run("skip with very large n", func(t *testing.T) {
		seq := From(1, 2, 3)
		result := toSlice(Skip[int](int(^uint(0) >> 1))(seq)) // max int
		assert.Empty(t, result)
	})

	t.Run("skip all but one", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5)
		result := toSlice(Skip[int](4)(seq))
		assert.Equal(t, []int{5}, result)
	})
}

// Benchmark tests for Skip
func BenchmarkSkip(b *testing.B) {
	seq := From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	b.ResetTimer()
	for range b.N {
		skipped := Skip[int](5)(seq)
		for range skipped {
		}
	}
}

func BenchmarkSkipLargeSequence(b *testing.B) {
	data := make([]int, 1000)
	for i := range data {
		data[i] = i
	}
	seq := From(data...)
	b.ResetTimer()
	for range b.N {
		skipped := Skip[int](900)(seq)
		for range skipped {
		}
	}
}

func BenchmarkSkipWithMap(b *testing.B) {
	seq := From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	b.ResetTimer()
	for range b.N {
		mapped := MonadMap(seq, N.Mul(2))
		skipped := Skip[int](5)(mapped)
		for range skipped {
		}
	}
}

func BenchmarkSkipWithFilter(b *testing.B) {
	seq := From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	b.ResetTimer()
	for range b.N {
		filtered := MonadFilter(seq, func(x int) bool { return x%2 == 0 })
		skipped := Skip[int](2)(filtered)
		for range skipped {
		}
	}
}

// Example tests for documentation
func ExampleSkip() {
	seq := From(1, 2, 3, 4, 5)
	skipped := Skip[int](3)(seq)

	for v := range skipped {
		fmt.Printf("%d ", v)
	}
	// Output: 4 5
}

func ExampleSkip_more_than_available() {
	seq := From(1, 2, 3)
	skipped := Skip[int](10)(seq)

	count := 0
	for range skipped {
		countEffect(&count)
	}
	fmt.Printf("Count: %d\n", count)
	// Output: Count: 0
}

func ExampleSkip_zero() {
	seq := From(1, 2, 3, 4, 5)
	skipped := Skip[int](0)(seq)

	for v := range skipped {
		fmt.Printf("%d ", v)
	}
	// Output: 1 2 3 4 5
}

func ExampleSkip_with_filter() {
	seq := From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	evens := MonadFilter(seq, func(x int) bool { return x%2 == 0 })
	skipped := Skip[int](2)(evens)

	for v := range skipped {
		fmt.Printf("%d ", v)
	}
	// Output: 6 8 10
}

func ExampleSkip_with_map() {
	seq := From(1, 2, 3, 4, 5)
	doubled := MonadMap(seq, N.Mul(2))
	skipped := Skip[int](2)(doubled)

	for v := range skipped {
		fmt.Printf("%d ", v)
	}
	// Output: 6 8 10
}

func ExampleSkip_chained() {
	seq := From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	result := F.Pipe3(
		seq,
		Skip[int](3),
		Filter(func(x int) bool { return x%2 == 0 }),
		toSlice[int],
	)

	fmt.Println(result)
	// Output: [4 6 8 10]
}

// TestCollect_success tests basic Collect functionality
func TestCollect_success(t *testing.T) {
	t.Run("collects simple sequence into slice", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5)
		result := Collect(seq)
		assert.Equal(t, []int{1, 2, 3, 4, 5}, result())
	})

	t.Run("collects empty sequence into nil slice", func(t *testing.T) {
		seq := Empty[int]()
		result := Collect(seq)
		assert.Nil(t, result())
	})

	t.Run("collects single element sequence", func(t *testing.T) {
		seq := Of(42)
		result := Collect(seq)
		assert.Equal(t, []int{42}, result())
	})

	t.Run("works with different types", func(t *testing.T) {
		t.Run("string", func(t *testing.T) {
			seq := From("hello", "world", "test")
			result := Collect(seq)
			assert.Equal(t, []string{"hello", "world", "test"}, result())
		})

		t.Run("struct", func(t *testing.T) {
			type Person struct {
				Name string
				Age  int
			}
			seq := From(
				Person{"Alice", 30},
				Person{"Bob", 25},
			)
			result := Collect(seq)
			assert.Equal(t, []Person{{"Alice", 30}, {"Bob", 25}}, result())
		})

		t.Run("pointer", func(t *testing.T) {
			val1, val2 := 10, 20
			seq := From(&val1, &val2)
			result := Collect(seq)
			assert.Equal(t, []*int{&val1, &val2}, result())
		})
	})

	t.Run("collects transformed sequence", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5)
		doubled := Map(N.Mul(2))(seq)
		result := Collect(doubled)
		assert.Equal(t, []int{2, 4, 6, 8, 10}, result())
	})

	t.Run("collects filtered sequence", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5, 6)
		evens := Filter(func(x int) bool { return x%2 == 0 })(seq)
		result := Collect(evens)
		assert.Equal(t, []int{2, 4, 6}, result())
	})
}

// TestCollect_EdgeCases tests edge cases
func TestCollect_EdgeCases(t *testing.T) {
	t.Run("handles zero values", func(t *testing.T) {
		seq := From(0, 0, 0)
		result := Collect(seq)
		assert.Equal(t, []int{0, 0, 0}, result())
	})

	t.Run("handles empty strings", func(t *testing.T) {
		seq := From("", "a", "", "b")
		result := Collect(seq)
		assert.Equal(t, []string{"", "a", "", "b"}, result())
	})

	t.Run("handles nil pointers", func(t *testing.T) {
		var nilPtr *int
		val := 42
		seq := From(nilPtr, &val, nilPtr)
		result := Collect(seq)
		assert.Equal(t, []*int{nilPtr, &val, nilPtr}, result())
	})

	t.Run("handles large sequence", func(t *testing.T) {
		seq := MakeBy(1000, F.Identity[int])
		result := Collect(seq)()
		assert.Len(t, result, 1000)
		assert.Equal(t, 0, result[0])
		assert.Equal(t, 999, result[999])
	})

	t.Run("handles replicated values", func(t *testing.T) {
		seq := Replicate(5, "test")
		result := Collect(seq)
		assert.Equal(t, []string{"test", "test", "test", "test", "test"}, result())
	})
}

// TestCollect_Integration tests integration with other operations
func TestCollect_Integration(t *testing.T) {
	t.Run("works with chain of transformations", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5)
		result := F.Pipe3(
			seq,
			Map(N.Mul(2)),
			Filter(func(x int) bool { return x > 5 }),
			Collect[int],
		)
		assert.Equal(t, []int{6, 8, 10}, result())
	})

	t.Run("works with MonadChain", func(t *testing.T) {
		seq := From(1, 2, 3)
		chained := MonadChain(seq, func(x int) Seq[int] {
			return From(x, x*10)
		})
		result := Collect(chained)
		assert.Equal(t, []int{1, 10, 2, 20, 3, 30}, result())
	})

	t.Run("works with Flatten", func(t *testing.T) {
		nested := From(
			From(1, 2),
			From(3, 4),
			From(5),
		)
		flattened := Flatten(nested)
		result := Collect(flattened)
		assert.Equal(t, []int{1, 2, 3, 4, 5}, result())
	})

	t.Run("works with Prepend and Append", func(t *testing.T) {
		seq := From(2, 3, 4)
		result := F.Pipe2(
			seq,
			Prepend(1),
			Append(5),
		)
		collected := Collect(result)
		assert.Equal(t, []int{1, 2, 3, 4, 5}, collected())
	})

	t.Run("works with FilterMap", func(t *testing.T) {
		seq := From("1", "2", "not a number", "3", "4")
		parseInt := func(s string) O.Option[int] {
			if n, err := strconv.Atoi(s); err == nil {
				return O.Some(n)
			}
			return O.None[int]()
		}
		filtered := MonadFilterMap(seq, parseInt)
		result := Collect(filtered)
		assert.Equal(t, []int{1, 2, 3, 4}, result())
	})

	t.Run("works with Skip", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5)
		skipped := Skip[int](2)(seq)
		result := Collect(skipped)
		assert.Equal(t, []int{3, 4, 5}, result())
	})

	t.Run("works with FromIO", func(t *testing.T) {
		counter := 0
		io := func() int {
			countEffect(&counter)
			return counter * 10
		}
		seq := FromIO(io)
		result := Collect(seq)
		assert.Equal(t, []int{10}, result())
		assert.Equal(t, 1, counter)
	})

	t.Run("works with FromLazy", func(t *testing.T) {
		lazy := func() string { return "computed" }
		seq := FromLazy(lazy)
		result := Collect(seq)
		assert.Equal(t, []string{"computed"}, result())
	})
}

// TestCollect_Comparison tests Collect vs toSlice helper
func TestCollect_Comparison(t *testing.T) {
	t.Run("Collect produces same result as toSlice helper", func(t *testing.T) {
		seq := From(1, 2, 3, 4, 5)

		// Both should produce identical results
		result1 := Collect(seq)
		result2 := toSlice(seq)

		assert.Equal(t, result1(), result2)
	})

	t.Run("Collect is equivalent to slices.Collect", func(t *testing.T) {
		seq := From("a", "b", "c")

		// Collect should delegate to slices.Collect
		result1 := Collect(seq)
		result2 := slices.Collect(seq)

		assert.Equal(t, result1(), result2)
	})
}

// ---------------------------------------------------------------------------
// MonadOf
// ---------------------------------------------------------------------------

func TestMonadOf(t *testing.T) {
	t.Run("produces single-element sequence", func(t *testing.T) {
		seq := MonadOf(42)
		assert.Equal(t, []int{42}, toSlice(seq))
	})

	t.Run("behaves identically to Of", func(t *testing.T) {
		assert.Equal(t, toSlice(Of("hello")), toSlice(MonadOf("hello")))
	})
}

// ---------------------------------------------------------------------------
// FlatMap
// ---------------------------------------------------------------------------

func TestFlatMap(t *testing.T) {
	t.Run("maps and flattens like Chain", func(t *testing.T) {
		seq := From(1, 2, 3)
		result := FlatMap(func(x int) Seq[int] {
			return From(x, x*10)
		})(seq)
		assert.Equal(t, []int{1, 10, 2, 20, 3, 30}, toSlice(result))
	})

	t.Run("produces same result as Chain", func(t *testing.T) {
		f := func(x int) Seq[int] { return From(x, x+100) }
		seq := From(1, 2, 3)
		assert.Equal(t, toSlice(Chain(f)(seq)), toSlice(FlatMap(f)(seq)))
	})

	t.Run("empty input yields empty output", func(t *testing.T) {
		result := FlatMap(func(x int) Seq[int] { return From(x) })(Empty[int]())
		assert.Empty(t, toSlice(result))
	})
}

// ---------------------------------------------------------------------------
// ConcatAll
// ---------------------------------------------------------------------------

func TestConcatAll(t *testing.T) {
	t.Run("flattens nested sequences", func(t *testing.T) {
		nested := From(From(1, 2), From(3, 4), From(5))
		result := ConcatAll[int](8)(nested)
		assert.Equal(t, []int{1, 2, 3, 4, 5}, toSlice(result))
	})

	t.Run("behaves identically to Flatten", func(t *testing.T) {
		nested := From(From("a", "b"), From("c"))
		assert.Equal(t, toSlice(Flatten(nested)), toSlice(ConcatAll[string](8)(nested)))
	})

	t.Run("handles empty inner sequences", func(t *testing.T) {
		nested := From(From(1, 2), Empty[int](), From(3))
		assert.Equal(t, []int{1, 2, 3}, toSlice(ConcatAll[int](8)(nested)))
	})
}

// ---------------------------------------------------------------------------
// MonadChainFirst / ChainFirst / Tap
// ---------------------------------------------------------------------------

func TestMonadChainFirst(t *testing.T) {
	t.Run("returns original elements unchanged", func(t *testing.T) {
		seq := From(1, 2, 3)
		result := MonadChainFirst(seq, func(x int) Seq[string] {
			return Of(fmt.Sprintf("side-%d", x))
		})
		assert.Equal(t, []int{1, 2, 3}, toSlice(result))
	})

	t.Run("executes side effects in order", func(t *testing.T) {
		var seen []int
		seq := From(10, 20, 30)
		result := MonadChainFirst(seq, func(x int) Seq[int] {
			recordEffect(&seen, x)
			return Of(x * 2)
		})
		toSlice(result)
		assert.Equal(t, []int{10, 20, 30}, seen)
	})

	t.Run("empty input produces no side effects", func(t *testing.T) {
		called := false
		result := MonadChainFirst(Empty[int](), func(x int) Seq[string] {
			called = true
			return Of("x")
		})
		assert.Empty(t, toSlice(result))
		assert.False(t, called)
	})
}

func TestChainFirst(t *testing.T) {
	t.Run("returns original elements unchanged", func(t *testing.T) {
		var seen []int
		op := ChainFirst(func(x int) Seq[int] {
			recordEffect(&seen, x)
			return Of(0)
		})
		result := op(From(1, 2, 3))
		assert.Equal(t, []int{1, 2, 3}, toSlice(result))
		assert.Equal(t, []int{1, 2, 3}, seen)
	})
}

func TestTap(t *testing.T) {
	t.Run("is equivalent to ChainFirst", func(t *testing.T) {
		f := func(x int) Seq[string] { return Of(fmt.Sprintf("%d", x)) }
		seq := From(1, 2, 3)
		assert.Equal(t, toSlice(ChainFirst(f)(seq)), toSlice(Tap(f)(seq)))
	})

	t.Run("preserves all elements with side effects", func(t *testing.T) {
		sum := 0
		op := Tap(func(x int) Seq[int] {
			sum += x
			return Of(0)
		})
		result := op(From(1, 2, 3, 4))
		assert.Equal(t, []int{1, 2, 3, 4}, toSlice(result))
		assert.Equal(t, 10, sum)
	})
}

// ---------------------------------------------------------------------------
// MonadChainFirstIOK / ChainFirstIOK / TapIOK
// ---------------------------------------------------------------------------

func TestMonadChainFirstIOK(t *testing.T) {
	t.Run("returns original elements and executes IO", func(t *testing.T) {
		// Chain uses ConcatAll which starts inner producers concurrently,
		// so side-effect order is non-deterministic. Assert only on output values
		// and that all effects fired exactly once.
		var mu sync.Mutex
		var executed []int
		ioF := func(x int) func() string {
			return func() string {
				mu.Lock()
				recordEffect(&executed, x)
				mu.Unlock()
				return fmt.Sprintf("log-%d", x)
			}
		}
		result := MonadChainFirstIOK(From(1, 2, 3), ioF)
		assert.Equal(t, []int{1, 2, 3}, toSlice(result))
		assert.ElementsMatch(t, []int{1, 2, 3}, executed)
	})

	t.Run("IO is lazy — not called until iteration", func(t *testing.T) {
		called := false
		ioF := func(x int) func() string {
			return func() string {
				called = true
				return "ok"
			}
		}
		result := MonadChainFirstIOK(From(1), ioF)
		assert.False(t, called)
		toSlice(result)
		assert.True(t, called)
	})
}

func TestChainFirstIOK(t *testing.T) {
	t.Run("returns original elements unchanged", func(t *testing.T) {
		// Output order is deterministic; side-effect order is not (concurrent producers).
		var mu sync.Mutex
		var seen []int
		op := ChainFirstIOK(func(x int) func() int {
			return func() int {
				mu.Lock()
				recordEffect(&seen, x)
				mu.Unlock()
				return x * 2
			}
		})
		result := op(From(10, 20, 30))
		assert.Equal(t, []int{10, 20, 30}, toSlice(result))
		assert.ElementsMatch(t, []int{10, 20, 30}, seen)
	})
}

func TestTapIOK(t *testing.T) {
	t.Run("is equivalent to ChainFirstIOK", func(t *testing.T) {
		f := func(x int) func() string {
			return func() string { return fmt.Sprintf("%d", x) }
		}
		seq := From(1, 2, 3)
		assert.Equal(t, toSlice(ChainFirstIOK(f)(seq)), toSlice(TapIOK(f)(seq)))
	})
}

// ---------------------------------------------------------------------------
// MonadChainIOK / ChainIOK
// ---------------------------------------------------------------------------

func TestMonadChainIOK(t *testing.T) {
	t.Run("maps elements through IO-returning function", func(t *testing.T) {
		ioF := func(x int) func() string {
			return func() string { return fmt.Sprintf("item-%d", x) }
		}
		result := MonadChainIOK(From(1, 2, 3), ioF)
		assert.Equal(t, []string{"item-1", "item-2", "item-3"}, toSlice(result))
	})

	t.Run("empty input yields empty output", func(t *testing.T) {
		ioF := func(x int) func() int { return func() int { return x * 2 } }
		result := MonadChainIOK(Empty[int](), ioF)
		assert.Empty(t, toSlice(result))
	})

	t.Run("IO computation is deferred", func(t *testing.T) {
		called := false
		ioF := func(x int) func() int {
			return func() int {
				called = true
				return x
			}
		}
		result := MonadChainIOK(From(42), ioF)
		assert.False(t, called)
		toSlice(result)
		assert.True(t, called)
	})
}

func TestChainIOK(t *testing.T) {
	t.Run("maps elements through IO-returning function", func(t *testing.T) {
		double := ChainIOK(func(x int) func() int {
			return func() int { return x * 2 }
		})
		result := double(From(1, 2, 3))
		assert.Equal(t, []int{2, 4, 6}, toSlice(result))
	})

	t.Run("produces same result as MonadChainIOK", func(t *testing.T) {
		f := func(x int) func() string {
			return func() string { return strconv.Itoa(x) }
		}
		seq := From(10, 20, 30)
		assert.Equal(t, toSlice(MonadChainIOK(seq, f)), toSlice(ChainIOK(f)(seq)))
	})
}
