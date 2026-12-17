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

package either

import (
	"iter"
	"slices"

	F "github.com/IBM/fp-go/v2/function"
	RA "github.com/IBM/fp-go/v2/internal/array"
)

// TraverseArrayG transforms an array by applying a function that returns an Either to each element.
// If any element produces a Left, the entire result is that Left (short-circuits).
// Otherwise, returns Right containing the array of all Right values.
// The G suffix indicates support for generic slice types.
//
// Example:
//
//	parse := func(s string) either.Either[error, int] {
//	    v, err := strconv.Atoi(s)
//	    return either.FromError(v, err)
//	}
//	result := either.TraverseArrayG[[]string, []int](parse)([]string{"1", "2", "3"})
//	// result is Right([]int{1, 2, 3})
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArrayG[GA ~[]A, GB ~[]B, E, A, B any](f Kleisli[E, A, B]) Kleisli[E, GA, GB] {
	return func(ga GA) Either[E, GB] {
		if len(ga) == 0 {
			return Of[E](GB(nil))
		}
		bs := make(GB, len(ga))
		for i, a := range ga {
			fb := f(a)
			b, e := Unwrap(fb)
			if IsLeft(fb) {
				return Left[GB](e)
			}
			bs[i] = b
		}
		return Of[E](bs)
	}
}

// TraverseArray transforms an array by applying a function that returns an Either to each element.
// If any element produces a Left, the entire result is that Left (short-circuits).
// Otherwise, returns Right containing the array of all Right values.
//
// Example:
//
//	parse := func(s string) either.Either[error, int] {
//	    v, err := strconv.Atoi(s)
//	    return either.FromError(v, err)
//	}
//	result := either.TraverseArray(parse)([]string{"1", "2", "3"})
//	// result is Right([]int{1, 2, 3})
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArray[E, A, B any](f Kleisli[E, A, B]) Kleisli[E, []A, []B] {
	return TraverseArrayG[[]A, []B](f)
}

// TraverseArrayWithIndexG transforms an array by applying an indexed function that returns an Either.
// The function receives both the index and the element.
// If any element produces a Left, the entire result is that Left (short-circuits).
// The G suffix indicates support for generic slice types.
//
// Example:
//
//	validate := func(i int, s string) either.Either[error, string] {
//	    if S.IsNonEmpty(s) {
//	        return either.Right[error](fmt.Sprintf("%d:%s", i, s))
//	    }
//	    return either.Left[string](fmt.Errorf("empty at index %d", i))
//	}
//	result := either.TraverseArrayWithIndexG[[]string, []string](validate)([]string{"a", "b"})
//	// result is Right([]string{"0:a", "1:b"})
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArrayWithIndexG[GA ~[]A, GB ~[]B, E, A, B any](f func(int, A) Either[E, B]) Kleisli[E, GA, GB] {
	return func(ga GA) Either[E, GB] {
		if len(ga) == 0 {
			return Of[E](GB(nil))
		}
		bs := make(GB, len(ga))
		for i, a := range ga {
			fb := f(i, a)
			b, e := Unwrap(fb)
			if IsLeft(fb) {
				return Left[GB](e)
			}
			bs[i] = b
		}
		return Of[E](bs)
	}
}

// TraverseArrayWithIndex transforms an array by applying an indexed function that returns an Either.
// The function receives both the index and the element.
// If any element produces a Left, the entire result is that Left (short-circuits).
//
// Example:
//
//	validate := func(i int, s string) either.Either[error, string] {
//	    if S.IsNonEmpty(s) {
//	        return either.Right[error](fmt.Sprintf("%d:%s", i, s))
//	    }
//	    return either.Left[string](fmt.Errorf("empty at index %d", i))
//	}
//	result := either.TraverseArrayWithIndex(validate)([]string{"a", "b"})
//	// result is Right([]string{"0:a", "1:b"})
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArrayWithIndex[E, A, B any](f func(int, A) Either[E, B]) Kleisli[E, []A, []B] {
	return TraverseArrayWithIndexG[[]A, []B](f)
}

// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func SequenceArrayG[GA ~[]A, GOA ~[]Either[E, A], E, A any](ma GOA) Either[E, GA] {
	return TraverseArrayG[GOA, GA](F.Identity[Either[E, A]])(ma)
}

// SequenceArray converts a homogeneous sequence of Either into an Either of sequence.
// If any element is Left, returns that Left (short-circuits).
// Otherwise, returns Right containing all the Right values.
//
// Example:
//
//	eithers := A.From(
//	    either.Right[error](1),
//	    either.Right[error](2),
//	    either.Right[error](3),
//	)
//	result := either.SequenceArray(eithers)
//	// result is Right([]int{1, 2, 3})
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func SequenceArray[E, A any](ma []Either[E, A]) Either[E, []A] {
	return SequenceArrayG[[]A](ma)
}

// CompactArrayG discards all Left values and keeps only the Right values.
// The G suffix indicates support for generic slice types.
//
// Example:
//
//	eithers := A.From(
//	    either.Right[error](1),
//	    either.Left[int](errors.New("error")),
//	    either.Right[error](3),
//	)
//	result := either.CompactArrayG[[]either.Either[error, int], []int](eithers)
//	// result is []int{1, 3}
//
//go:inline
func CompactArrayG[A1 ~[]Either[E, A], A2 ~[]A, E, A any](fa A1) A2 {
	// direct loop: a Reduce with MonadFold allocates two closures per element
	out := make(A2, 0, len(fa))
	for _, value := range fa {
		if a, _ := Unwrap(value); IsRight(value) {
			out = append(out, a)
		}
	}
	return RA.EmptyToNil(out)
}

// CompactArray discards all Left values and keeps only the Right values.
//
// Example:
//
//	eithers := A.From(
//	    either.Right[error](1),
//	    either.Left[int](errors.New("error")),
//	    either.Right[error](3),
//	)
//	result := either.CompactArray(eithers)
//	// result is []int{1, 3}
//
//go:inline
func CompactArray[E, A any](fa []Either[E, A]) []A {
	return CompactArrayG[[]Either[E, A], []A](fa)
}

// TraverseSeq transforms an iterator by applying a function that returns an Either to each element.
// If any element produces a Left, the entire result is that Left (short-circuits).
// Otherwise, returns Right containing an iterator of all Right values.
//
// The function eagerly evaluates all elements in the input iterator to detect any Left values,
// then returns an iterator over the collected Right values. This is necessary because Either
// represents computations that can fail, and we need to know if any element failed before
// producing the result iterator.
//
// # Type Parameters
//
//   - E: The error type for Left values
//   - A: The input element type
//   - B: The output element type
//
// # Parameters
//
//   - f: A function that transforms each element into an Either
//
// # Returns
//
//   - A function that takes an iterator of A and returns Either containing an iterator of B
//
// # Example Usage
//
//	parse := func(s string) either.Either[error, int] {
//	    v, err := strconv.Atoi(s)
//	    return either.FromError(v, err)
//	}
//	input := slices.Values([]string{"1", "2", "3"})
//	result := either.TraverseSeq(parse)(input)
//	// result is Right(iterator over [1, 2, 3])
//
// # See Also
//
//   - TraverseArray: For slice-based traversal
//   - SequenceSeq: For sequencing iterators of Either values
func TraverseSeq[E, A, B any](f Kleisli[E, A, B]) Kleisli[E, iter.Seq[A], iter.Seq[B]] {
	return func(ga iter.Seq[A]) Either[E, iter.Seq[B]] {
		var bs []B
		for a := range ga {
			fb := f(a)
			b, e := Unwrap(fb)
			if IsLeft(fb) {
				return Left[iter.Seq[B]](e)
			}
			bs = append(bs, b)
		}
		return Of[E](slices.Values(bs))
	}
}

// SequenceSeq converts an iterator of Either into an Either of iterator.
// If any element is Left, returns that Left (short-circuits).
// Otherwise, returns Right containing an iterator of all the Right values.
//
// This function eagerly evaluates all Either values in the input iterator to detect
// any Left values, then returns an iterator over the collected Right values.
//
// # Type Parameters
//
//   - E: The error type for Left values
//   - A: The value type for Right values
//
// # Parameters
//
//   - ma: An iterator of Either values
//
// # Returns
//
//   - Either containing an iterator of Right values, or the first Left encountered
//
// # Example Usage
//
//	eithers := slices.Values([]either.Either[error, int]{
//	    either.Right[error](1),
//	    either.Right[error](2),
//	    either.Right[error](3),
//	})
//	result := either.SequenceSeq(eithers)
//	// result is Right(iterator over [1, 2, 3])
//
// # See Also
//
//   - SequenceArray: For slice-based sequencing
//   - TraverseSeq: For transforming and sequencing in one step
func SequenceSeq[E, A any](ma iter.Seq[Either[E, A]]) Either[E, iter.Seq[A]] {
	return TraverseSeq(F.Identity[Either[E, A]])(ma)
}

func TraversableArray[E, A, B any]() Traversable[E, A, B, []A, []B] {
	return TraverseArrayG[[]A, []B, E, A, B]
}
