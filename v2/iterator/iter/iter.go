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

// Package iter provides functional programming utilities for Go 1.23+ iterators.
//
// This package offers a comprehensive set of operations for working with lazy sequences
// using Go's native iter.Seq and iter.Seq2 types. It follows functional programming
// principles and provides monadic operations, transformations, and reductions.
//
// The package supports:
//   - Functor operations (Map, MapWithIndex, MapWithKey)
//   - Monad operations (Chain, Flatten, Ap)
//   - Filtering (Filter, FilterMap, FilterWithIndex, FilterWithKey)
//   - Folding and reduction (Reduce, Fold, FoldMap)
//   - Sequence construction (Of, From, MakeBy, Replicate)
//   - Sequence combination (Zip, Prepend, Append)
//
// All operations are lazy and only execute when the sequence is consumed via iteration.
//
// Relationship to IO:
//
// A single-element iterator created with Of is semantically equivalent to an IO computation.
// Both represent deferred computations that produce a single value when executed. The FromIO
// function makes this relationship explicit by converting IO computations into single-element
// sequences. This equivalence allows iterators to serve as a bridge between pure functional
// code and effectful computations.
//
// Example usage:
//
//	// Create a sequence and transform it
//	seq := From(1, 2, 3, 4, 5)
//	doubled := Map(N.Mul(2))(seq)
//
//	// Filter and reduce
//	evens := Filter(func(x int) bool { return x%2 == 0 })(doubled)
//	sumIO := MonadReduce(evens, func(acc, x int) int { return acc + x }, 0)
//	sum := sumIO()
//	// sum = 20 (2+4+6+8+10 from doubled evens)
package iter

import (
	"slices"

	I "iter"

	A "github.com/IBM/fp-go/v2/array"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/chain"
	"github.com/IBM/fp-go/v2/internal/fromio"
	"github.com/IBM/fp-go/v2/internal/functor"
	G "github.com/IBM/fp-go/v2/internal/iter"
	"github.com/IBM/fp-go/v2/io"
	M "github.com/IBM/fp-go/v2/monoid"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/reader"
)

// Of creates a sequence containing a single element.
//
// A single-element iterator is semantically equivalent to an IO computation,
// as both represent deferred computations that produce a single value when executed.
// This makes Of useful for lifting pure values into the iterator context while
// maintaining the lazy evaluation semantics.
//
// Type Parameters:
//   - A: The type of the element
//
// Parameters:
//   - a: The element to wrap in a sequence
//
// Returns:
//   - Seq[A]: A sequence containing the single element
//
// Example:
//
//	seq := Of(42)
//	// yields: 42
//
// See Also:
//   - FromIO: Converts an IO computation to a single-element sequence
//   - MonadOf: Alias for Of in monadic context
//
//go:inline
func Of[A any](a A) Seq[A] {
	return G.Of[Seq[A]](a)
}

// MonadOf is an alias for Of in monadic context.
// It creates a single-element sequence containing the provided value.
// Functionally identical to Of; prefer Of unless working with higher-order
// combinators that expect a MonadOf-named constructor.
//
//go:inline
func MonadOf[A any](a A) Seq[A] {
	return G.Of[Seq[A]](a)
}

// FromIO converts an IO computation into a single-element sequence.
// The IO computation is executed when the sequence is consumed, and its result
// becomes the single element of the sequence.
//
// This function bridges the IO monad with lazy sequences, allowing side effects
// to be deferred until iteration time.
//
// Type Parameters:
//   - A: The type of value produced by the IO computation
//
// Parameters:
//   - io: An IO computation that produces a value of type A
//
// Returns:
//   - Seq[A]: A sequence containing the single value produced by the IO computation
//
// Example:
//
//	getTime := func() time.Time { return time.Now() }
//	seq := FromIO(getTime)
//	for t := range seq {
//	    fmt.Println(t) // prints current time when iterated
//	}
//
// See Also:
//   - FromLazy: Converts a Lazy computation to a sequence
//   - Of: Creates a sequence from a pure value
func FromIO[A any](io IO[A]) Seq[A] {
	return func(yield func(A) bool) {
		yield(io())
	}
}

// FromLazy converts a Lazy computation into a single-element sequence.
// The Lazy computation is executed when the sequence is consumed, and its result
// becomes the single element of the sequence.
//
// This is a convenience function that delegates to FromIO, since Lazy is an alias
// for IO. It provides semantic clarity when working with lazy computations.
//
// Type Parameters:
//   - A: The type of value produced by the Lazy computation
//
// Parameters:
//   - l: A Lazy computation that produces a value of type A
//
// Returns:
//   - Seq[A]: A sequence containing the single value produced by the Lazy computation
//
// Example:
//
//	expensiveCalc := func() int {
//	    // Expensive computation here
//	    return 42
//	}
//	seq := FromLazy(expensiveCalc)
//	// Computation only runs when sequence is consumed
//	for v := range seq {
//	    fmt.Println(v) // prints 42
//	}
//
// See Also:
//   - FromIO: Converts an IO computation to a sequence
//   - Of: Creates a sequence from a pure value
func FromLazy[A any](l Lazy[A]) Seq[A] {
	return FromIO(l)
}

// Of2 creates a key-value sequence containing a single key-value pair.
//
// Example:
//
//	seq := Of2("key", 100)
//	// yields: ("key", 100)
func Of2[K, A any](k K, a A) Seq2[K, A] {
	return func(yield func(K, A) bool) {
		yield(k, a)
	}
}

// MonadMap transforms each element in a sequence using the provided function.
// This is the monadic version that takes the sequence as the first parameter.
//
// Marble Diagram:
//
//	Input:  --1--2--3-->
//	Map(x => x * 2)
//	Output: --2--4--6-->
//
// RxJS Equivalent: [map] - https://rxjs.dev/api/operators/map
//
// Example:
//
//	seq := From(1, 2, 3)
//	result := MonadMap(seq, N.Mul(2))
//	// yields: 2, 4, 6
func MonadMap[A, B any](as Seq[A], f func(A) B) Seq[B] {
	return func(yield Predicate[B]) {
		for a := range as {
			if !yield(f(a)) {
				return
			}
		}
	}
}

// Map returns a function that transforms each element in a sequence.
// This is the curried version of MonadMap.
//
// Example:
//
//	double := Map(N.Mul(2))
//	seq := From(1, 2, 3)
//	result := double(seq)
//	// yields: 2, 4, 6
//
//go:inline
func Map[A, B any](f func(A) B) Operator[A, B] {
	return func(as Seq[A]) Seq[B] {
		return MonadMap(as, f)
	}
}

// MonadMapWithIndex transforms each element in a sequence using a function that also receives the element's index.
//
// Example:
//
//	seq := From("a", "b", "c")
//	result := MonadMapWithIndex(seq, func(i int, s string) string {
//	    return fmt.Sprintf("%d:%s", i, s)
//	})
//	// yields: "0:a", "1:b", "2:c"
func MonadMapWithIndex[A, B any](as Seq[A], f func(int, A) B) Seq[B] {
	return func(yield Predicate[B]) {
		var i int
		for a := range as {
			if !yield(f(i, a)) {
				return
			}
			i += 1
		}
	}
}

// MapWithIndex returns a function that transforms elements with their indices.
// This is the curried version of MonadMapWithIndex.
//
// Example:
//
//	addIndex := MapWithIndex(func(i int, s string) string {
//	    return fmt.Sprintf("%d:%s", i, s)
//	})
//	seq := From("a", "b", "c")
//	result := addIndex(seq)
//	// yields: "0:a", "1:b", "2:c"
//
//go:inline
func MapWithIndex[A, B any](f func(int, A) B) Operator[A, B] {
	return func(as Seq[A]) Seq[B] {
		return MonadMapWithIndex(as, f)
	}
}

// MonadMapWithKey transforms values in a key-value sequence using a function that receives both key and value.
//
// Example:
//
//	seq := Of2("x", 10)
//	result := MonadMapWithKey(seq, func(k string, v int) int { return v * 2 })
//	// yields: ("x", 20)
func MonadMapWithKey[K, A, B any](as Seq2[K, A], f func(K, A) B) Seq2[K, B] {
	return func(yield func(K, B) bool) {
		for k, a := range as {
			if !yield(k, f(k, a)) {
				return
			}
		}
	}
}

// MapWithKey returns a function that transforms values using their keys.
// This is the curried version of MonadMapWithKey.
//
// Example:
//
//	doubleValue := MapWithKey(func(k string, v int) int { return v * 2 })
//	seq := Of2("x", 10)
//	result := doubleValue(seq)
//	// yields: ("x", 20)
//
//go:inline
func MapWithKey[K, A, B any](f func(K, A) B) Operator2[K, A, B] {
	return func(as Seq2[K, A]) Seq2[K, B] {
		return MonadMapWithKey(as, f)
	}
}

// MonadFilter returns a sequence containing only elements that satisfy the predicate.
//
// Marble Diagram:
//
//	Input:  --1--2--3--4--5-->
//	Filter(x => x % 2 == 0)
//	Output: -----2-----4----->
//
// RxJS Equivalent: [filter] - https://rxjs.dev/api/operators/filter
//
// Example:
//
//	seq := From(1, 2, 3, 4, 5)
//	result := MonadFilter(seq, func(x int) bool { return x%2 == 0 })
//	// yields: 2, 4
func MonadFilter[A any](as Seq[A], pred func(A) bool) Seq[A] {
	return func(yield Predicate[A]) {
		for a := range as {
			if pred(a) {
				if !yield(a) {
					return
				}
			}
		}
	}
}

// Filter returns a function that filters elements based on a predicate.
// This is the curried version of MonadFilter.
//
// Example:
//
//	evens := Filter(func(x int) bool { return x%2 == 0 })
//	seq := From(1, 2, 3, 4, 5)
//	result := evens(seq)
//	// yields: 2, 4
//
//go:inline
func Filter[A any](pred func(A) bool) Operator[A, A] {
	return func(as Seq[A]) Seq[A] {
		return MonadFilter(as, pred)
	}
}

// MonadFilterWithIndex filters elements using a predicate that also receives the element's index.
//
// Example:
//
//	seq := From("a", "b", "c", "d")
//	result := MonadFilterWithIndex(seq, func(i int, s string) bool { return i%2 == 0 })
//	// yields: "a", "c" (elements at even indices)
func MonadFilterWithIndex[A any](as Seq[A], pred func(int, A) bool) Seq[A] {
	return func(yield Predicate[A]) {
		var i int
		for a := range as {
			if pred(i, a) {
				if !yield(a) {
					return
				}
			}
			i++
		}
	}
}

// FilterWithIndex returns a function that filters elements based on their index and value.
// This is the curried version of MonadFilterWithIndex.
//
// Example:
//
//	evenIndices := FilterWithIndex(func(i int, s string) bool { return i%2 == 0 })
//	seq := From("a", "b", "c", "d")
//	result := evenIndices(seq)
//	// yields: "a", "c"
//
//go:inline
func FilterWithIndex[A any](pred func(int, A) bool) Operator[A, A] {
	return func(as Seq[A]) Seq[A] {
		return MonadFilterWithIndex(as, pred)
	}
}

// MonadFilterWithKey filters key-value pairs using a predicate that receives both key and value.
//
// Example:
//
//	seq := Of2("x", 10)
//	result := MonadFilterWithKey(seq, func(k string, v int) bool { return v > 5 })
//	// yields: ("x", 10)
func MonadFilterWithKey[K, A any](as Seq2[K, A], pred func(K, A) bool) Seq2[K, A] {
	return func(yield func(K, A) bool) {
		for k, a := range as {
			if pred(k, a) {
				if !yield(k, a) {
					return
				}
			}
		}
	}
}

// FilterWithKey returns a function that filters key-value pairs based on a predicate.
// This is the curried version of MonadFilterWithKey.
//
// Example:
//
//	largeValues := FilterWithKey(func(k string, v int) bool { return v > 5 })
//	seq := Of2("x", 10)
//	result := largeValues(seq)
//	// yields: ("x", 10)
//
//go:inline
func FilterWithKey[K, A any](pred func(K, A) bool) Operator2[K, A, A] {
	return func(as Seq2[K, A]) Seq2[K, A] {
		return MonadFilterWithKey(as, pred)
	}
}

// MonadFilterMap applies a function that returns an Option to each element,
// keeping only the Some values and unwrapping them.
//
// Marble Diagram:
//
//	Input:  --1--2--3--4--5-->
//	FilterMap(x => x % 2 == 0 ? Some(x * 10) : None)
//	Output: -----20----40---->
//
// Example:
//
//	seq := From(1, 2, 3, 4, 5)
//	result := MonadFilterMap(seq, func(x int) Option[int] {
//	    if x%2 == 0 {
//	        return option.Some(x * 10)
//	    }
//	    return option.None[int]()
//	})
//	// yields: 20, 40
func MonadFilterMap[A, B any](as Seq[A], f option.Kleisli[A, B]) Seq[B] {
	return func(yield Predicate[B]) {
		for a := range as {
			if b, ok := option.Unwrap(f(a)); ok {
				if !yield(b) {
					return
				}
			}
		}
	}
}

// FilterMap returns a function that filters and maps in one operation.
// This is the curried version of MonadFilterMap.
//
// Example:
//
//	evenDoubled := FilterMap(func(x int) Option[int] {
//	    if x%2 == 0 {
//	        return option.Some(x * 2)
//	    }
//	    return option.None[int]()
//	})
//	seq := From(1, 2, 3, 4)
//	result := evenDoubled(seq)
//	// yields: 4, 8
//
//go:inline
func FilterMap[A, B any](f option.Kleisli[A, B]) Operator[A, B] {
	return func(as Seq[A]) Seq[B] {
		return MonadFilterMap(as, f)
	}
}

// MonadFilterMapWithIndex applies a function with index that returns an Option,
// keeping only the Some values.
//
// Example:
//
//	seq := From("a", "b", "c")
//	result := MonadFilterMapWithIndex(seq, func(i int, s string) Option[string] {
//	    if i%2 == 0 {
//	        return option.Some(fmt.Sprintf("%d:%s", i, s))
//	    }
//	    return option.None[string]()
//	})
//	// yields: "0:a", "2:c"
func MonadFilterMapWithIndex[A, B any](as Seq[A], f func(int, A) Option[B]) Seq[B] {
	return func(yield Predicate[B]) {
		var i int
		for a := range as {
			if b, ok := option.Unwrap(f(i, a)); ok {
				if !yield(b) {
					return
				}
			}
			i++
		}
	}
}

// FilterMapWithIndex returns a function that filters and maps with index.
// This is the curried version of MonadFilterMapWithIndex.
//
// Example:
//
//	evenIndexed := FilterMapWithIndex(func(i int, s string) Option[string] {
//	    if i%2 == 0 {
//	        return option.Some(s)
//	    }
//	    return option.None[string]()
//	})
//	seq := From("a", "b", "c", "d")
//	result := evenIndexed(seq)
//	// yields: "a", "c"
//
//go:inline
func FilterMapWithIndex[A, B any](f func(int, A) Option[B]) Operator[A, B] {
	return func(as Seq[A]) Seq[B] {
		return MonadFilterMapWithIndex(as, f)
	}
}

// MonadFilterMapWithKey applies a function with key that returns an Option to key-value pairs,
// keeping only the Some values.
//
// Example:
//
//	seq := Of2("x", 10)
//	result := MonadFilterMapWithKey(seq, func(k string, v int) Option[int] {
//	    if v > 5 {
//	        return option.Some(v * 2)
//	    }
//	    return option.None[int]()
//	})
//	// yields: ("x", 20)
func MonadFilterMapWithKey[K, A, B any](as Seq2[K, A], f func(K, A) Option[B]) Seq2[K, B] {
	return func(yield func(K, B) bool) {
		for k, a := range as {
			if b, ok := option.Unwrap(f(k, a)); ok {
				if !yield(k, b) {
					return
				}
			}
		}
	}
}

// FilterMapWithKey returns a function that filters and maps key-value pairs.
// This is the curried version of MonadFilterMapWithKey.
//
// Example:
//
//	largeDoubled := FilterMapWithKey(func(k string, v int) Option[int] {
//	    if v > 5 {
//	        return option.Some(v * 2)
//	    }
//	    return option.None[int]()
//	})
//	seq := Of2("x", 10)
//	result := largeDoubled(seq)
//	// yields: ("x", 20)
//
//go:inline
func FilterMapWithKey[K, A, B any](f func(K, A) Option[B]) Operator2[K, A, B] {
	return func(as Seq2[K, A]) Seq2[K, B] {
		return MonadFilterMapWithKey(as, f)
	}
}

// MonadChain maps f over as and flattens the results with deterministic output
// order. All mapped sequences run concurrently; only output order is guaranteed.
// This is the uncurried form of Chain.
//
// Marble Diagram:
//
//	Input:  --1-----2-----3---->
//	Chain(x => [x, x*10])
//	Output: --1-10--2-20--3-30->  (output order preserved; producers concurrent)
//
// Example:
//
//	seq := From(1, 2, 3)
//	result := MonadChain(seq, func(x int) Seq[int] {
//	    return From(x, x*10)
//	})
//	// yields: 1, 10, 2, 20, 3, 30
func MonadChain[A, B any](as Seq[A], f Kleisli[A, B]) Seq[B] {
	return MonadConcatMap(as, f)
}

// MonadChainSeq is the uncurried form of ChainSeq. It maps f over as and
// flattens the results using purely sequential iteration — no goroutines, no
// channels. Alias for MonadConcatMapSeq.
//
// See Also:
//   - MonadChain: Concurrent producers, same output order
//   - MonadChainPar: Always concurrent
//   - ChainSeq: The curried/operator form
func MonadChainSeq[A, B any](as Seq[A], f Kleisli[A, B]) Seq[B] {
	return MonadConcatMapSeq(as, f)
}

// MonadChainPar is the uncurried form of ChainPar. It maps f over as and
// flattens the results using ConcatAllPar with defaultBufferSize — all inner
// sequences run concurrently and are drained in input order. Alias for
// MonadConcatMapPar.
//
// See Also:
//   - MonadChain: Dispatches to sequential when bufSize == 1
//   - MonadChainSeq: Always sequential
//   - ChainPar: The curried/operator form
func MonadChainPar[A, B any](as Seq[A], f Kleisli[A, B]) Seq[B] {
	return MonadConcatMapPar(as, f)
}

// Chain maps each element to a sequence and flattens all results with
// deterministic output order (concurrent inner producers, sequential drain).
// Alias for ConcatMap. See ConcatMapBuf for the full semantics.
//
// Example:
//
//	duplicate := Chain(func(x int) Seq[int] { return From(x, x) })
//	seq := From(1, 2, 3)
//	result := duplicate(seq)
//	// yields: 1, 1, 2, 2, 3, 3
//
//go:inline
func Chain[A, B any](f Kleisli[A, B]) Operator[A, B] {
	return ConcatMap(f)
}

// ChainSeq maps each element to a sequence and flattens the results using
// purely sequential iteration — no goroutines, no channels. Alias for
// ConcatMapSeq.
//
// See Also:
//   - Chain: Concurrent producers, same output order
//   - ChainPar: Always concurrent
//
//go:inline
func ChainSeq[A, B any](f Kleisli[A, B]) Operator[A, B] {
	return ConcatMapSeq(f)
}

// ChainPar maps each element to a sequence and flattens the results using
// ConcatAllPar with defaultBufferSize — all inner sequences run concurrently
// and are drained in input order. Alias for ConcatMapPar.
//
// See Also:
//   - Chain: Dispatches to sequential when bufSize == 1
//   - ChainSeq: Always sequential, no goroutines
//
//go:inline
func ChainPar[A, B any](f Kleisli[A, B]) Operator[A, B] {
	return ConcatMapPar(f)
}

// FlatMap is an alias for Chain.
// It maps each element to a sequence and flattens all resulting sequences into one.
// Provided as a familiar name for developers coming from languages where flatMap
// is the conventional term for the monadic bind operation.
//
//go:inline
func FlatMap[A, B any](f Kleisli[A, B]) Operator[A, B] {
	return Chain(f)
}

// FlatMapPar is an alias for ChainPar. It maps each element to a sequence and
// flattens the results using concurrent inner producers drained in input order.
//
// See Also:
//   - FlatMap: Dispatches to sequential when bufSize == 1
//   - FlatMapSeq: Always sequential, no goroutines
//
//go:inline
func FlatMapPar[A, B any](f Kleisli[A, B]) Operator[A, B] {
	return ChainPar(f)
}

// FlatMapSeq is an alias for ChainSeq. It maps each element to a sequence and
// flattens the results using purely sequential iteration — no goroutines, no
// channels.
//
// See Also:
//   - FlatMap: Concurrent producers, same output order
//   - FlatMapPar: Always concurrent
//
//go:inline
func FlatMapSeq[A, B any](f Kleisli[A, B]) Operator[A, B] {
	return ChainSeq(f)
}

// ConcatMap maps each element to a sequence and flattens the results with
// deterministic output order (concurrent inner producers, sequential drain).
// Convenience wrapper around ConcatMapBuf using defaultBufferSize.
//
// Example:
//
//	seq := From(1, 2, 3)
//	result := ConcatMap(func(x int) Seq[int] {
//	    return From(x, x*10)
//	})(seq)
//	// yields: 1, 10, 2, 20, 3, 30 (output order preserved)
//
//go:inline
func ConcatMap[A, B any](f func(A) Seq[B]) Operator[A, B] {
	return ConcatMapBuf(f, defaultBufferSize)
}

// ConcatMapSeq maps each element to a sequence and flattens the results using
// purely sequential iteration — no goroutines, no channels. Each inner
// sequence is fully drained before f is called on the next element. Use this
// when inner sequences are cheap and synchronous and goroutine overhead is
// undesirable.
//
// See Also:
//   - ConcatMap: Concurrent producers, same output order, uses defaultBufferSize
//   - ConcatMapPar: Always concurrent (bypasses the sequential optimisation)
//
//go:inline
func ConcatMapSeq[A, B any](f func(A) Seq[B]) Operator[A, B] {
	return F.Flow2(
		Map(f),
		ConcatAllSeq[B](),
	)
}

// ConcatMapPar maps each element to a sequence and flattens the results using
// ConcatAllPar with defaultBufferSize. All mapped sequences always run in their
// own goroutines and are drained in input order, bypassing the bufSize == 1
// sequential optimisation that ConcatMap applies.
//
// Use this when you need the concurrent-producers model regardless of buffer
// size, for example to ensure forward progress in I/O-bound pipelines.
//
// See Also:
//   - ConcatMap: Dispatches to sequential when bufSize == 1
//   - ConcatMapSeq: Always sequential, no goroutines
//
//go:inline
func ConcatMapPar[A, B any](f func(A) Seq[B]) Operator[A, B] {
	return ConcatMapBufPar(f, defaultBufferSize)
}

// Flatten flattens a sequence of sequences into a single sequence with
// deterministic output order. Inner sequences run concurrently but are drained
// in order. Convenience wrapper around ConcatAll using defaultBufferSize.
//
// Marble Diagram:
//
//	Input:  --[1,2]--[3,4]--[5]-->
//	Flatten (concurrent producers, sequential drain)
//	Output: --1-2----3-4----5---->
//
// Example:
//
//	nested := From(From(1, 2), From(3, 4), From(5))
//	result := Flatten(nested)
//	// yields: 1, 2, 3, 4, 5
//
//go:inline
func Flatten[A any](mma Seq[Seq[A]]) Seq[A] {
	return ConcatAll[A](defaultBufferSize)(mma)
}

// FlattenSeq flattens a sequence of sequences into a single sequence using
// purely sequential iteration — no goroutines, no channels. Each inner
// sequence is fully drained before the next one is started.
//
// See Also:
//   - Flatten: Concurrent producers, same output order
//   - FlattenPar: Always concurrent (bypasses the sequential optimisation)
//
//go:inline
func FlattenSeq[A any](mma Seq[Seq[A]]) Seq[A] {
	return ConcatAllSeq[A]()(mma)
}

// FlattenPar flattens a sequence of sequences into a single sequence using
// ConcatAllPar with defaultBufferSize — all inner sequences run concurrently
// in their own goroutines and are drained in input order.
//
// See Also:
//   - Flatten: Dispatches to sequential when bufSize == 1
//   - FlattenSeq: Always sequential, no goroutines
//
//go:inline
func FlattenPar[A any](mma Seq[Seq[A]]) Seq[A] {
	return ConcatAllPar[A](defaultBufferSize)(mma)
}

// MonadAp applies a sequence of functions to a sequence of values.
// This is the applicative apply operation.
//
// Marble Diagram:
//
//	Functions: --(*2)---(+10)-->
//	Values:    --5------3------>
//	Ap
//	Output:    --10-6---15-13-->
//	           (each function applied to each value)
//
// Example:
//
//	fns := From(N.Mul(2), N.Add(10))
//	vals := From(5, 3)
//	result := MonadAp(fns, vals)
//	// yields: 10, 6, 15, 13 (each function applied to each value)
//
//go:inline
func MonadAp[B, A any](fab Seq[func(A) B], fa Seq[A]) Seq[B] {
	return MonadChain(fab, func(f func(A) B) Seq[B] { return MonadMap(fa, f) })
}

// MonadApSeq applies a sequence of functions to a sequence of values using
// purely sequential iteration — no goroutines, no channels. Each function is
// applied to every value before the next function is processed.
//
// See Also:
//   - MonadAp: Concurrent inner producers, same output order
//   - MonadApPar: Always concurrent
//   - ApSeq: The curried/operator form
//
//go:inline
func MonadApSeq[B, A any](fab Seq[func(A) B], fa Seq[A]) Seq[B] {
	return MonadChainSeq(fab, func(f func(A) B) Seq[B] { return MonadMap(fa, f) })
}

// MonadApPar applies a sequence of functions to a sequence of values using
// concurrent inner producers drained in input order.
//
// See Also:
//   - MonadAp: Dispatches to sequential when bufSize == 1
//   - MonadApSeq: Always sequential, no goroutines
//   - ApPar: The curried/operator form
//
//go:inline
func MonadApPar[B, A any](fab Seq[func(A) B], fa Seq[A]) Seq[B] {
	return MonadChainPar(fab, func(f func(A) B) Seq[B] { return MonadMap(fa, f) })
}

// Ap returns an Operator that applies a sequence of functions to fa, the value
// sequence captured at construction. For each function f in the input sequence
// it computes MonadMap(fa, f); the per-function results are then concatenated
// in function-sequence order. This is the curried form of MonadAp.
//
// Marble Diagram:
//
//	fa  (values, captured): --5------3------>
//	fab (functions, input): --(*2)---(+10)-->
//	Ap(fa)(fab)
//	Output:                 --10-6---15-13-->
//	                        (for each f ∈ fab: f applied to every v ∈ fa)
//
// Example:
//
//	applyTo := Ap[int, int](From(5, 3))
//	fns := From(N.Mul(2), N.Add(10))
//	result := applyTo(fns)
//	// yields: 10, 6, 15, 13
//
// See Also:
//   - MonadAp: Uncurried form
//   - ApSeq: Sequential inner application, no goroutines
//   - ApPar: Always concurrent inner application
//
//go:inline
func Ap[B, A any](fa Seq[A]) Operator[func(A) B, B] {
	return Chain(func(f func(A) B) Seq[B] { return MonadMap(fa, f) })
}

// ApSeq returns an operator that applies a sequence of functions to fa using
// purely sequential iteration — no goroutines, no channels. The curried form
// of MonadApSeq.
//
// See Also:
//   - Ap: Concurrent producers, same output order
//   - ApPar: Always concurrent
//
//go:inline
func ApSeq[B, A any](fa Seq[A]) Operator[func(A) B, B] {
	return ChainSeq(func(f func(A) B) Seq[B] { return MonadMap(fa, f) })
}

// ApPar returns an operator that applies a sequence of functions to fa using
// concurrent inner producers drained in input order. The curried form of
// MonadApPar.
//
// See Also:
//   - Ap: Dispatches to sequential when bufSize == 1
//   - ApSeq: Always sequential, no goroutines
//
//go:inline
func ApPar[B, A any](fa Seq[A]) Operator[func(A) B, B] {
	return ChainPar(func(f func(A) B) Seq[B] { return MonadMap(fa, f) })
}

// From creates a sequence from a variadic list of elements.
//
// Example:
//
//	seq := From(1, 2, 3, 4, 5)
//	// yields: 1, 2, 3, 4, 5
//
//go:inline
func From[A any](data ...A) Seq[A] {
	return slices.Values(data)
}

// Empty returns an empty sequence that yields no elements.
//
// Example:
//
//	seq := Empty[int]()
//	// yields nothing
//
//go:inline
func Empty[A any]() Seq[A] {
	return G.Empty[Seq[A]]()
}

// MakeBy creates a sequence of n elements by applying a function to each index.
// Returns an empty sequence if n <= 0.
//
// Example:
//
//	seq := MakeBy(5, func(i int) int { return i * i })
//	// yields: 0, 1, 4, 9, 16
func MakeBy[A any](n int, f func(int) A) Seq[A] {
	// sanity check
	if n <= 0 {
		return Empty[A]()
	}
	// run the generator function across the input
	return func(yield Predicate[A]) {
		for i := range n {
			if !yield(f(i)) {
				return
			}
		}
	}
}

// Replicate creates a sequence containing n copies of the same element.
//
// Example:
//
//	seq := Replicate(3, "hello")
//	// yields: "hello", "hello", "hello"
//
//go:inline
func Replicate[A any](n int, a A) Seq[A] {
	return MakeBy(n, F.Constant1[int](a))
}

// MonadReduce reduces a sequence to a single value by applying a function to each element
// and an accumulator, starting with an initial value.
//
// The reduction itself is deferred and returned as an IO. The sequence is only consumed
// when the returned IO is executed.
//
// Marble Diagram:
//
//	Input:  --1--2--3--4--5--|
//	Reduce((acc, x) => acc + x, 0)
//	Output: --------------IO(15)|
//	        (produces an IO for the final result)
//
// RxJS Equivalent: [reduce] - https://rxjs.dev/api/operators/reduce
//
// Example:
//
//	seq := From(1, 2, 3, 4, 5)
//	sumIO := MonadReduce(seq, func(acc, x int) int { return acc + x }, 0)
//	sum := sumIO()
//	// sum == 15
//
//go:inline
func MonadReduce[A, B any](fa Seq[A], f func(B, A) B, initial B) IO[B] {
	return G.MonadReduce[IO[B]](fa, f, initial)
}

// Reduce returns a function that reduces a sequence to a single value and produces an IO.
// This is the curried version of MonadReduce.
//
// The return type is IO because a Seq represents a dynamic lazy sequence. Reducing it
// requires consuming the iterator, so the final value is also deferred as a lazy effect.
// In that sense, an IO is the single-value equivalent of a Seq: both represent work that
// is only performed when evaluated.
//
// Example:
//
//	sum := Reduce(func(acc, x int) int { return acc + x }, 0)
//	seq := From(1, 2, 3, 4, 5)
//	resultIO := sum(seq)
//	result := resultIO()
//	// result == 15
func Reduce[A, B any](f func(B, A) B, initial B) func(Seq[A]) IO[B] {
	return func(fa Seq[A]) IO[B] {
		return MonadReduce(fa, f, initial)
	}
}

// MonadReduceWithIndex reduces a sequence using a function that also receives the element's index.
//
// Example:
//
//	seq := From(10, 20, 30)
//	result := MonadReduceWithIndex(seq, func(i, acc, x int) int {
//	    return acc + (i * x)
//	}, 0)
//	// returns: 0*10 + 1*20 + 2*30 = 80
//
//go:inline
func MonadReduceWithIndex[A, B any](fa Seq[A], f func(int, B, A) B, initial B) IO[B] {
	return G.MonadReduceWithIndex[IO[B]](fa, f, initial)
}

// ReduceWithIndex returns a function that reduces with index.
// This is the curried version of MonadReduceWithIndex.
//
// Example:
//
//	weightedSum := ReduceWithIndex(func(i, acc, x int) int {
//	    return acc + (i * x)
//	}, 0)
//	seq := From(10, 20, 30)
//	result := weightedSum(seq)
//	// returns: 80
func ReduceWithIndex[A, B any](f func(int, B, A) B, initial B) func(Seq[A]) IO[B] {
	return func(fa Seq[A]) IO[B] {
		return MonadReduceWithIndex(fa, f, initial)
	}
}

// MonadReduceWithKey reduces a key-value sequence using a function that receives the key.
//
// Example:
//
//	seq := Of2("x", 10)
//	result := MonadReduceWithKey(seq, func(k string, acc int, v int) int {
//	    return acc + v
//	}, 0)
//	// returns: 10
func MonadReduceWithKey[K, A, B any](fa Seq2[K, A], f func(K, B, A) B, initial B) IO[B] {
	return func() B {
		current := initial
		for k, a := range fa {
			current = f(k, current, a)
		}
		return current
	}
}

// ReduceWithKey returns a function that reduces key-value pairs.
// This is the curried version of MonadReduceWithKey.
//
// Example:
//
//	sumValues := ReduceWithKey(func(k string, acc int, v int) int {
//	    return acc + v
//	}, 0)
//	seq := Of2("x", 10)
//	result := sumValues(seq)
//	// returns: 10
func ReduceWithKey[K, A, B any](f func(K, B, A) B, initial B) func(Seq2[K, A]) IO[B] {
	return func(fa Seq2[K, A]) IO[B] {
		return MonadReduceWithKey(fa, f, initial)
	}
}

// MonadFold folds a sequence using a monoid's concat operation and empty value.
//
// Example:
//
//	import "github.com/IBM/fp-go/v2/number"
//	seq := From(1, 2, 3, 4, 5)
//	sum := MonadFold(seq, number.MonoidSum[int]())
//	// returns: 15
//
//go:inline
func MonadFold[A any](fa Seq[A], m M.Monoid[A]) IO[A] {
	return MonadReduce(fa, m.Concat, m.Empty())
}

// Fold returns a function that folds a sequence using a monoid.
// This is the curried version of MonadFold.
//
// Example:
//
//	import "github.com/IBM/fp-go/v2/number"
//	sumAll := Fold(number.MonoidSum[int]())
//	seq := From(1, 2, 3, 4, 5)
//	result := sumAll(seq)
//	// returns: 15
//
//go:inline
func Fold[A any](m M.Monoid[A]) func(Seq[A]) IO[A] {
	return Reduce(m.Concat, m.Empty())
}

// MonadFoldMap maps each element to a monoid value and combines them using the monoid.
//
// Example:
//
//	import "github.com/IBM/fp-go/v2/string"
//	seq := From(1, 2, 3)
//	result := MonadFoldMap(seq, func(x int) string {
//	    return fmt.Sprintf("%d ", x)
//	}, string.Monoid)
//	// returns: "1 2 3 "
//
//go:inline
func MonadFoldMap[A, B any](fa Seq[A], f func(A) B, m M.Monoid[B]) IO[B] {
	return MonadFold(MonadMap(fa, f), m)
}

// FoldMap returns a function that maps and folds using a monoid.
// This is the curried version of MonadFoldMap.
//
// Example:
//
//	import "github.com/IBM/fp-go/v2/string"
//	stringify := FoldMap(string.Monoid)(func(x int) string {
//	    return fmt.Sprintf("%d ", x)
//	})
//	seq := From(1, 2, 3)
//	result := stringify(seq)
//	// returns: "1 2 3 "
//
//go:inline
func FoldMap[A, B any](m M.Monoid[B]) func(func(A) B) func(Seq[A]) IO[B] {
	return F.Pipe1(
		Map[A, B],
		reader.Map[func(A) B](reader.Map[Seq[A]](Fold(m))),
	)
}

// MonadFoldMapWithIndex maps each element with its index to a monoid value and combines them.
//
// Example:
//
//	import "github.com/IBM/fp-go/v2/string"
//	seq := From("a", "b", "c")
//	result := MonadFoldMapWithIndex(seq, func(i int, s string) string {
//	    return fmt.Sprintf("%d:%s ", i, s)
//	}, string.Monoid)
//	// returns: "0:a 1:b 2:c "
//
//go:inline
func MonadFoldMapWithIndex[A, B any](fa Seq[A], f func(int, A) B, m M.Monoid[B]) IO[B] {
	return MonadReduceWithIndex(fa, func(i int, b B, a A) B {
		return m.Concat(b, f(i, a))
	}, m.Empty())
}

// FoldMapWithIndex returns a function that maps with index and folds.
// This is the curried version of MonadFoldMapWithIndex.
//
// Example:
//
//	import "github.com/IBM/fp-go/v2/string"
//	indexedStringify := FoldMapWithIndex(string.Monoid)(func(i int, s string) string {
//	    return fmt.Sprintf("%d:%s ", i, s)
//	})
//	seq := From("a", "b", "c")
//	result := indexedStringify(seq)
//	// returns: "0:a 1:b 2:c "
//
//go:inline
func FoldMapWithIndex[A, B any](m M.Monoid[B]) func(func(int, A) B) func(Seq[A]) IO[B] {
	return func(f func(int, A) B) func(Seq[A]) IO[B] {
		return func(as Seq[A]) IO[B] {
			return MonadFoldMapWithIndex(as, f, m)
		}
	}
}

// MonadFoldMapWithKey maps each key-value pair to a monoid value and combines them.
//
// Example:
//
//	import "github.com/IBM/fp-go/v2/string"
//	seq := Of2("x", 10)
//	result := MonadFoldMapWithKey(seq, func(k string, v int) string {
//	    return fmt.Sprintf("%s:%d ", k, v)
//	}, string.Monoid)
//	// returns: "x:10 "
//
//go:inline
func MonadFoldMapWithKey[K, A, B any](fa Seq2[K, A], f func(K, A) B, m M.Monoid[B]) IO[B] {
	return MonadReduceWithKey(fa, func(k K, b B, a A) B {
		return m.Concat(b, f(k, a))
	}, m.Empty())
}

// FoldMapWithKey returns a function that maps with key and folds.
// This is the curried version of MonadFoldMapWithKey.
//
//go:inline
func FoldMapWithKey[K, A, B any](m M.Monoid[B]) func(func(K, A) B) func(Seq2[K, A]) IO[B] {
	return func(f func(K, A) B) func(Seq2[K, A]) IO[B] {
		return func(as Seq2[K, A]) IO[B] {
			return MonadFoldMapWithKey(as, f, m)
		}
	}
}

// MonadFlap applies a fixed value to a sequence of functions.
// This is the dual of MonadAp.
//
// Marble Diagram:
//
//	Functions: --(*2)---(+10)-->
//	Value:     5 (fixed)
//	Flap
//	Output:    --10-----15----->
//
// Example:
//
//	fns := From(N.Mul(2), N.Add(10))
//	result := MonadFlap(fns, 5)
//	// yields: 10, 15
//
//go:inline
func MonadFlap[B, A any](fab Seq[func(A) B], a A) Seq[B] {
	return functor.MonadFlap(MonadMap[func(A) B, B], fab, a)
}

// Flap returns a function that applies a fixed value to functions.
// This is the curried version of MonadFlap.
//
//go:inline
func Flap[B, A any](a A) Operator[func(A) B, B] {
	return functor.Flap(Map[func(A) B, B], a)
}

// Prepend returns a function that adds an element to the beginning of a sequence.
//
// Marble Diagram:
//
//	Input:  -----2--3--4-->
//	Prepend(1)
//	Output: --1--2--3--4-->
//
// RxJS Equivalent: [startWith] - https://rxjs.dev/api/operators/startWith
//
// Example:
//
//	seq := From(2, 3, 4)
//	result := Prepend(1)(seq)
//	// yields: 1, 2, 3, 4
//
//go:inline
func Prepend[A any](head A) Operator[A, A] {
	return G.Prepend[Seq[A]](head)
}

// Append returns a function that adds an element to the end of a sequence.
//
// Marble Diagram:
//
//	Input:  --1--2--3-----|
//	Append(4)
//	Output: --1--2--3--4--|
//
// RxJS Equivalent: [endWith] - https://rxjs.dev/api/operators/endWith
//
// Example:
//
//	seq := From(1, 2, 3)
//	result := Append(4)(seq)
//	// yields: 1, 2, 3, 4
//
//go:inline
func Append[A any](tail A) Operator[A, A] {
	return G.Append[Seq[A]](tail)
}

// MonadZip combines two sequences into a sequence of pairs.
// The resulting sequence stops when either input sequence is exhausted.
//
// Marble Diagram:
//
//	SeqA:   --1--2--3---->
//	SeqB:   --a--b------->
//	Zip
//	Output: --(1,a)-(2,b)|
//	        (stops when shorter sequence ends)
//
// RxJS Equivalent: [zip] - https://rxjs.dev/api/operators/zip
//
// Example:
//
//	seqA := From(1, 2, 3)
//	seqB := From("a", "b")
//	result := MonadZip(seqA, seqB)
//	// yields: (1, "a"), (2, "b")
func MonadZip[A, B any](fa Seq[A], fb Seq[B]) Seq2[A, B] {

	return func(yield func(A, B) bool) {
		na, sa := I.Pull(fa)
		defer sa()

		for b := range fb {
			a, ok := na()
			if !ok {
				return
			}

			if !yield(a, b) {
				return
			}
		}
	}
}

// Zip returns a function that zips a sequence with another sequence.
// This is the curried version of MonadZip.
//
// Example:
//
//	seqA := From(1, 2, 3)
//	zipWithA := Zip(seqA)
//	seqB := From("a", "b", "c")
//	result := zipWithA(seqB)
//	// yields: (1, "a"), (2, "b"), (3, "c")
//
//go:inline
func Zip[A, B any](fb Seq[B]) func(Seq[A]) Seq2[A, B] {
	return func(as Seq[A]) Seq2[A, B] {
		return MonadZip(as, fb)
	}
}

// MonadMapToArray maps each element in a sequence using a function and collects the results into an array.
// This is a convenience function that combines Map and collection into a single operation.
//
// Type Parameters:
//   - A: The type of elements in the input sequence
//   - B: The type of elements in the output array
//
// Parameters:
//   - fa: The input sequence to map
//   - f: The mapping function to apply to each element
//
// Returns:
//   - A slice containing all mapped elements, or nil if the sequence is empty
//
// Example:
//
//	seq := From(1, 2, 3)
//	result := MonadMapToArray(seq, N.Mul(2))
//	// returns: []int{2, 4, 6}
//
//go:inline
func MonadMapToArray[A, B any](fa Seq[A], f func(A) B) []B {
	return G.MonadMapToArray[Seq[A], []B](fa, f)
}

// MapToArray returns a function that maps elements and collects them into an array.
// This is the curried version of MonadMapToArray.
//
// Type Parameters:
//   - A: The type of elements in the input sequence
//   - B: The type of elements in the output array
//
// Parameters:
//   - f: The mapping function to apply to each element
//
// Returns:
//   - A function that takes a sequence and returns a slice of mapped elements
//     (nil if the sequence is empty)
//
// Example:
//
//	double := MapToArray(N.Mul(2))
//	seq := From(1, 2, 3)
//	result := double(seq)
//	// returns: []int{2, 4, 6}
//
//go:inline
func MapToArray[A, B any](f func(A) B) func(Seq[A]) []B {
	return G.MapToArray[Seq[A], []B](f)
}

// ToSeqPair converts a key-value sequence (Seq2) into a sequence of Pairs.
//
// This function transforms a Seq2[A, B] (which yields key-value pairs when iterated)
// into a Seq[Pair[A, B]] (which yields Pair objects). This is useful when you need
// to work with pairs as first-class values rather than as separate key-value arguments.
//
// Type Parameters:
//   - A: The type of the first element (key) in each pair
//   - B: The type of the second element (value) in each pair
//
// Parameters:
//   - as: A Seq2 that yields key-value pairs
//
// Returns:
//   - A Seq that yields Pair objects containing the key-value pairs
//
// Example - Basic conversion:
//
//	seq2 := iter.MonadZip(iter.From("a", "b", "c"), iter.From(1, 2, 3))
//	pairs := iter.ToSeqPair(seq2)
//	// yields: Pair("a", 1), Pair("b", 2), Pair("c", 3)
//
// Example - Using with Map:
//
//	seq2 := iter.MonadZip(iter.From(1, 2, 3), iter.From(10, 20, 30))
//	pairs := iter.ToSeqPair(seq2)
//	sums := iter.MonadMap(pairs, func(p Pair[int, int]) int {
//	    return p.Fst + p.Snd
//	})
//	// yields: 11, 22, 33
//
// Example - Empty sequence:
//
//	seq2 := iter.Empty[int]()
//	zipped := iter.MonadZip(seq2, iter.Empty[string]())
//	pairs := iter.ToSeqPair(zipped)
//	// yields: nothing (empty sequence)
func ToSeqPair[A, B any](as Seq2[A, B]) Seq[Pair[A, B]] {
	return func(yield Predicate[Pair[A, B]]) {
		for a, b := range as {
			if !yield(pair.MakePair(a, b)) {
				return
			}
		}
	}
}

// FromSeqPair converts a sequence of Pairs into a key-value sequence.
//
// This function transforms a Seq[Pair[A, B]] (which yields Pair objects when iterated)
// into a Seq2[A, B] (which yields key-value pairs as separate arguments). This is the
// inverse operation of ToSeqPair and is useful when you need to convert from working
// with pairs as first-class values back to the key-value iteration pattern.
//
// # Type Parameters
//
//   - A: The type of the first element (key) in each pair
//   - B: The type of the second element (value) in each pair
//
// # Parameters
//
//   - as: A Seq that yields Pair objects
//
// # Returns
//
//   - Seq2[A, B]: A key-value sequence that yields the unpacked pairs
//
// # Example Usage
//
//	// Create a sequence of pairs
//	pairs := From(
//	    pair.MakePair("a", 1),
//	    pair.MakePair("b", 2),
//	    pair.MakePair("c", 3),
//	)
//	seq2 := FromSeqPair(pairs)
//
//	// Iterate as key-value pairs
//	for k, v := range seq2 {
//	    fmt.Printf("%s: %d\n", k, v)
//	}
//	// Output:
//	// a: 1
//	// b: 2
//	// c: 3
//
// # Example with Map
//
//	pairs := From(
//	    pair.MakePair(1, 10),
//	    pair.MakePair(2, 20),
//	    pair.MakePair(3, 30),
//	)
//	seq2 := FromSeqPair(pairs)
//
//	// Use with Seq2 operations
//	mapped := MonadMapWithKey(seq2, func(k, v int) int {
//	    return k + v
//	})
//	// yields: 11, 22, 33
//
// # Example - Round-trip conversion
//
//	original := MonadZip(From(1, 2, 3), From("a", "b", "c"))
//	pairs := ToSeqPair(original)
//	restored := FromSeqPair(pairs)
//	// restored is equivalent to original
//
// # See Also
//
//   - ToSeqPair: Converts Seq2 to Seq of Pairs (inverse operation)
//   - MonadZip: Creates key-value sequences from two sequences
//   - pair.MakePair: Creates a Pair from two values
//   - pair.Unpack: Unpacks a Pair into two values
func FromSeqPair[A, B any](as Seq[Pair[A, B]]) Seq2[A, B] {
	return func(yield func(A, B) bool) {
		for p := range as {
			if !yield(pair.Unpack(p)) {
				return
			}
		}
	}
}

// Skip returns an operator that skips the first n elements of a sequence.
//
// This function creates a transformation that discards the first n elements from
// the source sequence and yields all remaining elements. If n is less than or equal
// to 0, all elements are yielded. If n is greater than or equal to the sequence length,
// an empty sequence is returned.
//
// The operation is lazy and only consumes elements from the source sequence as needed.
// The first n elements are consumed and discarded, then subsequent elements are yielded.
//
// Marble Diagram:
//
//	Input:  --1--2--3--4--5--6--7--8-->
//	Skip(3)
//	Output: -----------4--5--6--7--8-->
//
// RxJS Equivalent: [skip] - https://rxjs.dev/api/operators/skip
//
// Type Parameters:
//   - U: The type of elements in the sequence
//
// Parameters:
//   - count: The number of elements to skip from the beginning of the sequence
//
// Returns:
//   - An Operator that transforms a Seq[U] by skipping the first count elements
//
// Example - Skip first 3 elements:
//
//	seq := From(1, 2, 3, 4, 5)
//	result := Skip[int](3)(seq)
//	// yields: 4, 5
//
// Example - Skip more than available:
//
//	seq := From(1, 2)
//	result := Skip[int](5)(seq)
//	// yields: nothing (empty sequence)
//
// Example - Skip zero or negative:
//
//	seq := From(1, 2, 3)
//	result := Skip[int](0)(seq)
//	// yields: 1, 2, 3 (all elements)
//
// Example - Chaining with other operations:
//
//	seq := From(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
//	result := F.Pipe2(
//	    seq,
//	    Skip[int](3),
//	    MonadFilter(seq, func(x int) bool { return x%2 == 0 }),
//	)
//	// yields: 4, 6, 8, 10 (skip first 3, then filter evens)
func Skip[U any](count int) Operator[U, U] {
	return FilterWithIndex(func(idx int, _ U) bool { return idx >= count })
}

// Collect materializes a lazy sequence into a slice by consuming all elements.
// This function eagerly evaluates the entire sequence and collects all values
// into a slice in memory.
//
// The return type is IO because collecting a Seq is itself a reduction over a dynamic
// lazy source. The slice is not available until the iterator has been consumed, so the
// collected value must remain deferred. IO is the natural single-value counterpart to Seq:
// both are lazy and both represent work that only happens when evaluated.
//
// This is a convenience wrapper around slices.Collect from the standard library,
// providing a consistent API within the functional programming ecosystem.
//
// Type Parameters:
//   - T: The type of elements in the sequence
//
// Parameters:
//   - fa: The sequence to collect into a slice
//
// Returns:
//   - IO[[]T]: A deferred computation that produces a slice containing all elements from the sequence in order
//
// Example:
//
//	seq := From(1, 2, 3, 4, 5)
//	resultIO := Collect(seq)
//	result := resultIO()
//	// result = []int{1, 2, 3, 4, 5}
//
// Example - With transformations:
//
//	seq := From(1, 2, 3, 4, 5)
//	doubled := Map(N.Mul(2))(seq)
//	resultIO := Collect(doubled)
//	result := resultIO()
//	// result = []int{2, 4, 6, 8, 10}
//
// Example - Empty sequence:
//
//	seq := Empty[int]()
//	resultIO := Collect(seq)
//	result := resultIO()
//	// result = []int{} (empty slice)
//
// See Also:
//   - From: Creates a sequence from slice elements
//   - MonadReduce: Reduces a sequence to a single value
//   - ToSeqPair: Converts Seq2 to Seq of pairs
func Collect[T any](fa Seq[T]) IO[[]T] {
	return MonadReduce(fa, A.Append, nil)
}

// MonadChainFirst executes f for each element's side effects but passes the
// original element through unchanged. This is the monadic (uncurried) form.
//
// Unlike MonadChain, the results of f are discarded; only the elements from
// the original sequence ma are yielded. This is useful for performing
// sequential side effects while keeping the original values in scope.
//
// Marble Diagram:
//
//	Input:  --1--2--3-->
//	f produces a side-effecting sequence for each element
//	Output: --1--2--3-->  (original values, side effects happened)
//
// RxJS Equivalent: [tap/do] - https://rxjs.dev/api/operators/tap
//
// Example:
//
//	seq := From(1, 2, 3)
//	sideEffect := func(x int) Seq[string] {
//	    fmt.Printf("processing %d\n", x)
//	    return From("done")
//	}
//	result := MonadChainFirst(seq, sideEffect)
//	// yields: 1, 2, 3 (prints "processing 1", "processing 2", "processing 3")
func MonadChainFirst[A, B any](ma Seq[A], f Kleisli[A, B]) Seq[A] {
	return chain.MonadChainFirst(
		MonadChain[A, A],
		MonadMap[B, A],
		ma,
		f,
	)
}

// ChainFirst is the curried version of MonadChainFirst.
// It returns an operator that executes f for side effects but preserves the original element.
//
// Example:
//
//	log := ChainFirst(func(x int) Seq[string] {
//	    fmt.Printf("element: %d\n", x)
//	    return Of("logged")
//	})
//	seq := From(1, 2, 3)
//	result := log(seq)
//	// yields: 1, 2, 3 (and prints each element)
func ChainFirst[A, B any](f Kleisli[A, B]) Operator[A, A] {
	return chain.ChainFirst(
		Chain[A, A],
		Map[B, A],
		f,
	)
}

// Tap is an alias for ChainFirst.
// It executes f for each element's side effects and passes the original element through.
//
// RxJS Equivalent: [tap] - https://rxjs.dev/api/operators/tap
//
// Example:
//
//	logged := Tap(func(x int) Seq[string] {
//	    fmt.Printf("element: %d\n", x)
//	    return Of("logged")
//	})
//	seq := From(10, 20, 30)
//	result := logged(seq)
//	// yields: 10, 20, 30 (and prints each element)
func Tap[A, B any](f Kleisli[A, B]) Operator[A, A] {
	return ChainFirst(f)
}

// MonadChainFirstIOK is the uncurried form of ChainFirstIOK.
// For each element a in ma, it executes f(a) (an IO computation) for its side effect
// and passes the original a through unchanged.
//
// The IO returned by f is executed but its result is discarded.
//
// Example:
//
//	seq := From(1, 2, 3)
//	logIO := func(x int) func() string {
//	    return func() string {
//	        fmt.Printf("logging %d\n", x)
//	        return "ok"
//	    }
//	}
//	result := MonadChainFirstIOK(seq, logIO)
//	// yields: 1, 2, 3 (and executes logIO for each element when iterated)
func MonadChainFirstIOK[A, B any](ma Seq[A], f io.Kleisli[A, B]) Seq[A] {
	return fromio.MonadChainFirstIOK(
		MonadChainSeq[A, A],
		MonadMap[B, A],
		FromIO,
		ma,
		f,
	)
}

// ChainFirstIOK is the curried version of MonadChainFirstIOK.
// It returns an operator that executes an IO-returning function for side effects
// while passing the original elements through unchanged.
//
// Example:
//
//	logIO := ChainFirstIOK(func(x int) func() string {
//	    return func() string {
//	        fmt.Printf("element: %d\n", x)
//	        return "logged"
//	    }
//	})
//	seq := From(1, 2, 3)
//	result := logIO(seq)
//	// yields: 1, 2, 3 (IO side effects run on iteration)
func ChainFirstIOK[A, B any](f io.Kleisli[A, B]) Operator[A, A] {
	return fromio.ChainFirstIOK(
		ChainSeq[A, A],
		Map[B, A],
		FromIO,
		f,
	)
}

// TapIOK is an alias for ChainFirstIOK.
// It executes an IO-returning function for side effects and passes the original element through.
//
// Example:
//
//	logged := TapIOK(func(x int) func() string {
//	    return func() string {
//	        fmt.Printf("element: %d\n", x)
//	        return "ok"
//	    }
//	})
//	result := logged(From(10, 20, 30))
//	// yields: 10, 20, 30 (IO executes on iteration)
func TapIOK[A, B any](f io.Kleisli[A, B]) Operator[A, A] {
	return ChainFirstIOK(f)
}

// MonadChainIOK is the uncurried form of ChainIOK.
// For each element a in ma, it calls f(a) to get an IO[B], converts it to a
// single-element Seq[B] via FromIO, and flattens the results.
//
// Example:
//
//	seq := From(1, 2, 3)
//	toStringIO := func(x int) func() string {
//	    return func() string { return fmt.Sprintf("item-%d", x) }
//	}
//	result := MonadChainIOK(seq, toStringIO)
//	// yields: "item-1", "item-2", "item-3"
func MonadChainIOK[A, B any](ma Seq[A], f io.Kleisli[A, B]) Seq[B] {
	return fromio.MonadChainIOK(
		MonadChainSeq[A, B],
		FromIO[B],
		ma, f,
	)
}

// ChainIOK is the curried version of MonadChainIOK.
// It returns an operator that maps each element through an IO-producing function
// and lifts each IO result into the sequence.
//
// Example:
//
//	toStringIO := ChainIOK(func(x int) func() string {
//	    return func() string { return fmt.Sprintf("item-%d", x) }
//	})
//	seq := From(1, 2, 3)
//	result := toStringIO(seq)
//	// yields: "item-1", "item-2", "item-3"
func ChainIOK[A, B any](f io.Kleisli[A, B]) Operator[A, B] {
	return fromio.ChainIOK(
		ChainSeq[A, B],
		FromIO[B],
		f,
	)
}
