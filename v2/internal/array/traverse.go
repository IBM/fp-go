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

package array

import (
	F "github.com/IBM/fp-go/v2/function"
)

// MonadSequenceSegment sequences a segment of an array of effects using a divide-and-conquer approach.
// It recursively splits the array segment in half, sequences each half, and concatenates the results.
//
// This function is optimized for performance by using a divide-and-conquer strategy that reduces
// the depth of nested function calls compared to a linear fold approach.
//
// Type parameters:
//   - HKTB: The higher-kinded type containing values (e.g., Option[B], Either[E, B])
//   - HKTRB: The higher-kinded type containing an array of values (e.g., Option[[]B], Either[E, []B])
//
// Parameters:
//   - fof: Function to lift a single HKTB into HKTRB
//   - empty: The empty/identity value for HKTRB
//   - concat: Function to concatenate two HKTRB values
//   - fbs: The array of effects to sequence
//   - start: The starting index of the segment (inclusive)
//   - end: The ending index of the segment (exclusive)
//
// Returns:
//   - HKTRB: The sequenced result for the segment
//
// The function handles three cases:
//   - Empty segment (end - start == 0): returns empty
//   - Single element (end - start == 1): returns fof(fbs[start])
//   - Multiple elements: recursively divides and conquers
func MonadSequenceSegment[HKTB, HKTRB any](
	fof func(HKTB) HKTRB,
	empty func() HKTRB,
	concat func(HKTRB, HKTRB) HKTRB,
	fbs []HKTB,
	start, end int,
) HKTRB {

	switch end - start {
	case 0:
		return empty()
	case 1:
		return fof(fbs[start])
	default:
		mid := (start + end) / 2
		return concat(
			MonadSequenceSegment(fof, empty, concat, fbs, start, mid),
			MonadSequenceSegment(fof, empty, concat, fbs, mid, end),
		)
	}
}

// SequenceSegment creates a function that sequences a whole array of effects.
// Unlike MonadSequenceSegment, this returns a curried function that can be reused.
//
// It uses the same divide-and-conquer strategy as MonadSequenceSegment.
//
// Type parameters:
//   - HKTB: The higher-kinded type containing values
//   - HKTRB: The higher-kinded type containing an array of values
//
// Parameters:
//   - fof: Function to lift a single HKTB into HKTRB
//   - empty: The empty/identity value for HKTRB
//   - concat: Function to concatenate two HKTRB values
//
// Returns:
//   - A function that takes an array of HKTB and returns HKTRB
func SequenceSegment[HKTB, HKTRB any](
	fof func(HKTB) HKTRB,
	empty HKTRB,
	concat func(HKTRB, HKTRB) HKTRB,
) func([]HKTB) HKTRB {
	return Sequence[[]HKTB](fof, F.Constant(empty), concat)
}

// MonadTraverse maps each element of an array to an effect, then sequences the results.
// This is the monadic version that takes the array as a direct parameter.
//
// Traverse combines mapping and sequencing in one operation. It's useful when you want to
// transform each element of an array into an effect (like Option, Either, IO, etc.) and
// then collect all those effects into a single effect containing an array.
//
// We need to pass the members of the applicative explicitly, because golang does neither
// support higher kinded types nor template methods on structs or interfaces.
//
// Type parameters:
//   - GA: The input array type (e.g., []A)
//   - GB: The output array type (e.g., []B)
//   - A: The input element type
//   - B: The output element type
//   - HKTB: HKT<B> - The effect containing B (e.g., Option[B])
//   - HKTAB: HKT<func(B)GB> - Intermediate applicative type
//   - HKTRB: HKT<GB> - The effect containing the result array (e.g., Option[[]B])
//
// Parameters:
//   - fof: Function to lift a value into the effect (Of/Pure)
//   - fmap: Function to map over the effect (Map)
//   - fap: Function to apply an effect of a function to an effect of a value (Ap)
//   - ta: The input array to traverse
//   - f: The function to apply to each element, producing an effect
//
// Returns:
//   - HKTRB: An effect containing the array of transformed values
//
// Note: traversing an empty array returns the effect of nil (not an empty non-nil
// slice), since nil is the canonical representation of the empty array.
//
// Example:
//
//	If any element produces None, the entire result is None.
//	If all elements produce Some, the result is Some containing all values.
//	For an empty input, the result is Some(nil).
func MonadTraverse[GA ~[]A, GB ~[]B, A, B, HKTB, HKTAB, HKTRB any](
	fof func(GB) HKTRB,
	fmap func(func(GB) func(B) GB) func(HKTRB) HKTAB,
	fap func(HKTB) func(HKTAB) HKTRB,

	ta GA,
	f func(A) HKTB) HKTRB {
	return MonadTraverseWithIndex(fof, fmap, fap, ta, F.Ignore1of2[int](f))
}

// MonadTraverseWithIndex is like MonadTraverse but the transformation function also receives the index.
// This is useful when the transformation depends on the element's position in the array.
//
// Type parameters: Same as MonadTraverse
//
// Parameters:
//   - fof: Function to lift a value into the effect (Of/Pure)
//   - fmap: Function to map over the effect (Map)
//   - fap: Function to apply an effect of a function to an effect of a value (Ap)
//   - ta: The input array to traverse
//   - f: The function to apply to each element with its index, producing an effect
//
// Returns:
//   - HKTRB: An effect containing the array of transformed values
//
// Note: traversing an empty array returns the effect of nil, consistent with
// MonadTraverse.
func MonadTraverseWithIndex[GA ~[]A, GB ~[]B, A, B, HKTB, HKTAB, HKTRB any](
	fof func(GB) HKTRB,
	fmap func(func(GB) func(B) GB) func(HKTRB) HKTAB,
	fap func(HKTB) func(HKTAB) HKTRB,

	ta GA,
	f func(int, A) HKTB) HKTRB {
	return TraverseWithIndex[GA](fof, fmap, fap, f)(ta)
}

// Traverse creates a curried function that maps each element to an effect and sequences the results.
// This is the curried version of MonadTraverse, useful for partial application and composition.
//
// Type parameters: Same as MonadTraverse
//
// Parameters:
//   - fof: Function to lift a value into the effect (Of/Pure)
//   - fmap: Function to map over the effect (Map)
//   - fap: Function to apply an effect of a function to an effect of a value (Ap)
//   - f: The function to apply to each element, producing an effect
//
// Returns:
//   - A function that takes an array and returns an effect containing the transformed array
func Traverse[GA ~[]A, GB ~[]B, A, B, HKTB, HKTAB, HKTRB any](
	fof func(GB) HKTRB,
	fmap func(func(GB) func(B) GB) func(HKTRB) HKTAB,
	fap func(HKTB) func(HKTAB) HKTRB,

	f func(A) HKTB) func(GA) HKTRB {
	return TraverseWithIndex[GA](fof, fmap, fap, F.Ignore1of2[int](f))
}

// MakeTraversable creates a fully curried traversal function that can be specialized for different effects.
// This is the most abstract form of traverse, returning a function that takes the transformation
// function and then the array, enabling maximum composability and reusability.
//
// This function is useful when you want to create a reusable traversal operation that can be
// applied to different transformation functions and arrays. It's particularly valuable in
// point-free style programming and when building traversal pipelines.
//
// Type Parameters:
//   - GA: The input array type (e.g., []A)
//   - GB: The output array type (e.g., []B)
//   - A: The input element type
//   - B: The output element type
//   - HKTB: The effect containing B (e.g., Option[B], Either[E, B])
//   - HKTAB: Intermediate applicative type for function application
//   - HKTRB: The effect containing the result array (e.g., Option[[]B])
//
// Parameters:
//   - fof: Function to lift a value into the effect (Of/Pure from the applicative)
//   - fmap: Function to map over the effect (Map from the functor)
//   - fap: Function to apply an effect of a function to an effect of a value (Ap from the applicative)
//
// Returns:
//   - A function that takes a transformation function and returns a function that takes an array
//     and returns an effect containing the transformed array
//
// Example:
//
//	import (
//	    O "github.com/IBM/fp-go/v2/option"
//	    A "github.com/IBM/fp-go/v2/array/generic"
//	    F "github.com/IBM/fp-go/v2/function"
//	)
//
//	// Create a reusable Option traversal for string arrays
//	traverseOption := A.MakeTraversable[[]string, []int](
//	    O.Of[[]int],
//	    O.Map[[]int, func(int) []int],
//	    O.Ap[int, []int],
//	)
//
//	// Use it with different transformation functions
//	parseInts := traverseOption(result.Eitherize1(strconv.Atoi))
//	result1 := parseInts([]string{"1", "2", "3"})  // Some([1, 2, 3])
//	result2 := parseInts([]string{"1", "x", "3"})  // None
//
// See Also:
//   - Traverse: Non-curried version that takes the transformation function directly
//   - MonadTraverse: Version that takes the array as a direct parameter
func MakeTraversable[GA ~[]A, GB ~[]B, A, B, HKTB, HKTAB, HKTRB any](
	fof func(GB) HKTRB,
	fmap func(func(GB) func(B) GB) func(HKTRB) HKTAB,
	fap func(HKTB) func(HKTAB) HKTRB,
) func(func(A) HKTB) func(GA) HKTRB {
	return F.Bind123of4(Traverse[GA, GB, A, B, HKTB, HKTAB, HKTRB])(fof, fmap, fap)
}

// TraverseWithIndex creates a curried function like Traverse but with index-aware transformation.
// This is the curried version of MonadTraverseWithIndex.
//
// Type parameters: Same as MonadTraverse
//
// Parameters:
//   - fof: Function to lift a value into the effect (Of/Pure)
//   - fmap: Function to map over the effect (Map)
//   - fap: Function to apply an effect of a function to an effect of a value (Ap)
//   - f: The function to apply to each element with its index, producing an effect
//
// Returns:
//   - A function that takes an array and returns an effect containing the transformed array
func TraverseWithIndex[GA ~[]A, GB ~[]B, A, B, HKTB, HKTAB, HKTRB any](
	fof func(GB) HKTRB,
	fmap func(func(GB) func(B) GB) func(HKTRB) HKTAB,
	fap func(HKTB) func(HKTAB) HKTRB,

	f func(int, A) HKTB) func(GA) HKTRB {
	return TraverseReduceWithIndex[GA](fof, fmap, fap, f, Append[GB, B], nil)
}

// MonadSequence sequences an array of effects into an effect of an array using the
// divide-and-conquer strategy of MonadSequenceSegment.
//
// We need to pass the members of the applicative explicitly, because golang does neither
// support higher kinded types nor template methods on structs or interfaces.
func MonadSequence[GA ~[]HKTA, HKTA, HKTRA any](
	fof func(HKTA) HKTRA,
	empty func() HKTRA,
	concat func(HKTRA, HKTRA) HKTRA,

	ta GA) HKTRA {
	return MonadSequenceSegment(fof, empty, concat, ta, 0, len(ta))
}

// Sequence is the curried version of MonadSequence.
func Sequence[GA ~[]HKTA, HKTA, HKTRA any](
	fof func(HKTA) HKTRA,
	empty func() HKTRA,
	concat func(HKTRA, HKTRA) HKTRA,
) func(GA) HKTRA {
	return F.Bind123of4(MonadSequence[GA, HKTA, HKTRA])(fof, empty, concat)
}

// TraverseStep returns the reducer step shared by all applicative traversals: it maps
// the accumulated effect r with mmap(k) and applies the effect f(k, a) to the result.
//
// Type parameters:
//   - K: The index or key type
//   - A: The input element type
//   - HKTB: The effect produced for a single element
//   - HKTAB: The intermediate applicative type holding the partially applied accumulator
//   - HKTRB: The effect holding the accumulated result
//
// Parameters:
//   - mmap: Maps the accumulated effect into an effect of a function awaiting the next value
//   - fap: Applies an effect of a function to an effect of a value (Ap)
//   - f: The function producing the effect for an element and its index or key
//
// Returns:
//   - A reducer of the shape func(K, HKTRB, A) HKTRB
func TraverseStep[K, A, HKTB, HKTAB, HKTRB any](
	mmap func(K) func(HKTRB) HKTAB,
	fap func(HKTB) func(HKTAB) HKTRB,
	f func(K, A) HKTB,
) func(K, HKTRB, A) HKTRB {
	return func(k K, r HKTRB, a A) HKTRB {
		return F.Pipe2(
			r,
			mmap(k),
			fap(f(k, a)),
		)
	}
}

// MonadTraverseReduce maps each element to an effect and folds the results into an
// accumulator using reduce, starting from initial.
func MonadTraverseReduce[GA ~[]A, GB, A, B, HKTB, HKTAB, HKTRB any](
	fof func(GB) HKTRB,
	fmap func(func(GB) func(B) GB) func(HKTRB) HKTAB,
	fap func(HKTB) func(HKTAB) HKTRB,

	ta GA,

	transform func(A) HKTB,
	reduce func(GB, B) GB,
	initial GB,
) HKTRB {
	return MonadTraverseReduceWithIndex(fof, fmap, fap, ta, F.Ignore1of2[int](transform), reduce, initial)
}

// MonadTraverseReduceWithIndex is like MonadTraverseReduce but the transformation
// function also receives the index.
func MonadTraverseReduceWithIndex[GA ~[]A, GB, A, B, HKTB, HKTAB, HKTRB any](
	fof func(GB) HKTRB,
	fmap func(func(GB) func(B) GB) func(HKTRB) HKTAB,
	fap func(HKTB) func(HKTAB) HKTRB,

	ta GA,

	transform func(int, A) HKTB,
	reduce func(GB, B) GB,
	initial GB,
) HKTRB {
	return ReduceWithIndex(ta, TraverseStep(F.Constant1[int](fmap(F.Curry2(reduce))), fap, transform), fof(initial))
}

// TraverseReduce is the curried version of MonadTraverseReduce.
func TraverseReduce[GA ~[]A, GB, A, B, HKTB, HKTAB, HKTRB any](
	fof func(GB) HKTRB,
	fmap func(func(GB) func(B) GB) func(HKTRB) HKTAB,
	fap func(HKTB) func(HKTAB) HKTRB,

	transform func(A) HKTB,
	reduce func(GB, B) GB,
	initial GB,
) func(GA) HKTRB {
	return TraverseReduceWithIndex[GA](fof, fmap, fap, F.Ignore1of2[int](transform), reduce, initial)
}

// TraverseReduceWithIndex creates a curried function for index-aware custom reduction during traversal.
// This is the curried version of MonadTraverseReduceWithIndex.
//
// Type parameters: Same as MonadTraverseReduce
//
// Parameters: Same as TraverseReduce, except:
//   - transform: Function that takes index and element, producing an effect
//
// Returns:
//   - A function that takes an array and returns an effect containing the accumulated value
func TraverseReduceWithIndex[GA ~[]A, GB, A, B, HKTB, HKTAB, HKTRB any](
	fof func(GB) HKTRB,
	fmap func(func(GB) func(B) GB) func(HKTRB) HKTAB,
	fap func(HKTB) func(HKTAB) HKTRB,

	transform func(int, A) HKTB,
	reduce func(GB, B) GB,
	initial GB,
) func(GA) HKTRB {
	return func(ta GA) HKTRB {
		return MonadTraverseReduceWithIndex(fof, fmap, fap, ta, transform, reduce, initial)
	}
}
