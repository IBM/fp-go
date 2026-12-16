// Copyright (c) 2025 IBM Corp.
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

package option

import (
	F "github.com/IBM/fp-go/v2/function"
	RA "github.com/IBM/fp-go/v2/internal/array"
)

// TraverseArrayG transforms an array by applying a function that returns an Option to each element.
// Returns Some containing the array of results if all operations succeed, None if any fails.
// This is the generic version that works with custom slice types.
//
// Example:
//
//	parse := func(s string) Option[int] {
//	    n, err := strconv.Atoi(s)
//	    if err != nil { return None[int]() }
//	    return Some(n)
//	}
//	result := TraverseArrayG[[]string, []int](parse)([]string{"1", "2", "3"}) // Some([1, 2, 3])
//	result := TraverseArrayG[[]string, []int](parse)([]string{"1", "x", "3"}) // None
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArrayG[GA ~[]A, GB ~[]B, A, B any](f Kleisli[A, B]) Kleisli[GA, GB] {
	return TraverseArrayWithIndexG[GA, GB](F.Ignore1of2[int](f))
}

// TraverseArray transforms an array by applying a function that returns an Option to each element.
// Returns Some containing the array of results if all operations succeed, None if any fails.
//
// Example:
//
//	validate := F.Flow2(Predicate(N.MoreThan(0)), Map(N.Mul(2)))
//	result := TraverseArray(validate)([]int{1, 2, 3}) // Some([2, 4, 6])
//	result := TraverseArray(validate)([]int{1, -1, 3}) // None
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArray[A, B any](f Kleisli[A, B]) Kleisli[[]A, []B] {
	return TraverseArrayG[[]A, []B](f)
}

// TraverseArrayWithIndexG transforms an array by applying an indexed function that returns an Option.
// The function receives both the index and the element.
// This is the generic version that works with custom slice types.
//
// Example:
//
//	f := func(i int, s string) Option[string] {
//	    return Some(fmt.Sprintf("%d:%s", i, s))
//	}
//	result := TraverseArrayWithIndexG[[]string, []string](f)([]string{"a", "b"}) // Some(["0:a", "1:b"])
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArrayWithIndexG[GA ~[]A, GB ~[]B, A, B any](f func(int, A) Option[B]) Kleisli[GA, GB] {
	// primitive base case: stop calling f at the first None
	return func(as GA) Option[GB] {
		if len(as) == 0 {
			return Some(GB(nil))
		}
		bs := make(GB, len(as))
		for i, a := range as {
			b, ok := Unwrap(f(i, a))
			if !ok {
				return None[GB]()
			}
			bs[i] = b
		}
		return Some(bs)
	}
}

// TraverseArrayWithIndex transforms an array by applying an indexed function that returns an Option.
// The function receives both the index and the element.
//
// Example:
//
//	f := func(i int, x int) Option[int] {
//	    if x > i { return Some(x) }
//	    return None[int]()
//	}
//	result := TraverseArrayWithIndex(f)([]int{1, 2, 3}) // Some([1, 2, 3])
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArrayWithIndex[A, B any](f func(int, A) Option[B]) Kleisli[[]A, []B] {
	return TraverseArrayWithIndexG[[]A, []B](f)
}

// SequenceArrayG converts an array of Options into an Option of an array.
// Returns Some containing all values if all Options are Some, None if any is None.
// This is the generic version that works with custom slice types.
//
// Example:
//
//	type MySlice []int
//	result := SequenceArrayG[MySlice](A.From(Some(1), Some(2))) // Some(MySlice{1, 2})
//	result := SequenceArrayG[MySlice](A.From(Some(1), None[int]())) // None
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func SequenceArrayG[GA ~[]A, GOA ~[]Option[A], A any](ma GOA) Option[GA] {
	return TraverseArrayG[GOA, GA](F.Identity[Option[A]])(ma)
}

// SequenceArray converts an array of Options into an Option of an array.
// Returns Some containing all values if all Options are Some, None if any is None.
//
// Example:
//
//	result := SequenceArray(A.From(Some(1), Some(2), Some(3))) // Some([1, 2, 3])
//	result := SequenceArray(A.From(Some(1), None[int](), Some(3))) // None
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func SequenceArray[A any](ma []Option[A]) Option[[]A] {
	return SequenceArrayG[[]A](ma)
}

// CompactArrayG filters an array of Options, keeping only the Some values and discarding None values.
// This is the generic version that works with custom slice types.
//
// Example:
//
//	type MySlice []int
//	input := A.From(Some(1), None[int](), Some(3))
//	result := CompactArrayG[[]Option[int], MySlice](input) // MySlice{1, 3}
func CompactArrayG[A1 ~[]Option[A], A2 ~[]A, A any](fa A1) A2 {
	return RA.EmptyToNil(RA.Reduce(fa, func(as A2, oa Option[A]) A2 {
		return MonadFold(oa, F.Constant(as), F.Bind1st(RA.Append[A2, A], as))
	}, make(A2, 0, len(fa))))
}

// CompactArray filters an array of Options, keeping only the Some values and discarding None values.
//
// Example:
//
//	input := A.From(Some(1), None[int](), Some(3), Some(5), None[int]())
//	result := CompactArray(input) // [1, 3, 5]
//
//go:inline
func CompactArray[A any](fa []Option[A]) []A {
	return CompactArrayG[[]Option[A], []A](fa)
}

// TraversableArray returns a Traversable instance for arrays.
// A Traversable represents a data structure that can be traversed from left to right,
// applying an effectful function to each element and collecting the results.
//
// This function provides a way to obtain the traversal operation for arrays as a
// first-class value, which is useful when you need to pass the traversal operation
// as a parameter or compose it with other operations.
//
// Type Parameters:
//   - A: The input element type
//   - B: The output element type
//
// Returns:
//   - Traversable[A, B, []A, []B]: A function that takes a Kleisli arrow and returns
//     another Kleisli arrow that operates on arrays
//
// The returned Traversable has the signature:
//
//	func(Kleisli[A, B]) Kleisli[[]A, []B]
//
// which is equivalent to:
//
//	func(func(A) Option[B]) func([]A) Option[[]B]
//
// Example:
//
//	// Get the traversable instance
//	traversable := TraversableArray[string, int]()
//
//	// Use it with a parsing function
//	parse := func(s string) Option[int] {
//	    n, err := strconv.Atoi(s)
//	    if err != nil { return None[int]() }
//	    return Some(n)
//	}
//	result := traversable(parse)([]string{"1", "2", "3"}) // Some([1, 2, 3])
//
// See Also:
//   - TraverseArray: Direct traversal without obtaining the Traversable instance
//   - TraverseArrayG: Generic version supporting custom slice types
//
//go:inline
func TraversableArray[A, B any]() Traversable[A, B, []A, []B] {
	return TraverseArray[A, B]
}
