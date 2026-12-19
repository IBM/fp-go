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

package generic

import (
	"slices"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/array"
	FC "github.com/IBM/fp-go/v2/internal/functor"
	M "github.com/IBM/fp-go/v2/monoid"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/pair"
)

// Of constructs a single element array
//
//go:inline
func Of[GA ~[]A, A any](value A) GA {
	return array.Of[GA](value)
}

func Reduce[GA ~[]A, A, B any](f func(B, A) B, initial B) func(GA) B {
	return func(as GA) B {
		return MonadReduce(as, f, initial)
	}
}

func ReduceWithIndex[GA ~[]A, A, B any](f func(int, B, A) B, initial B) func(GA) B {
	return func(as GA) B {
		return MonadReduceWithIndex(as, f, initial)
	}
}

func ReduceRight[GA ~[]A, A, B any](f func(A, B) B, initial B) func(GA) B {
	return func(as GA) B {
		return MonadReduceRight(as, f, initial)
	}
}

func ReduceRightWithIndex[GA ~[]A, A, B any](f func(int, A, B) B, initial B) func(GA) B {
	return func(as GA) B {
		return MonadReduceRightWithIndex(as, f, initial)
	}
}

func MonadReduce[GA ~[]A, A, B any](fa GA, f func(B, A) B, initial B) B {
	return array.Reduce(fa, f, initial)
}

func MonadReduceWithIndex[GA ~[]A, A, B any](fa GA, f func(int, B, A) B, initial B) B {
	return array.ReduceWithIndex(fa, f, initial)
}

func MonadReduceRight[GA ~[]A, A, B any](fa GA, f func(A, B) B, initial B) B {
	return array.ReduceRight(fa, f, initial)
}

func MonadReduceRightWithIndex[GA ~[]A, A, B any](fa GA, f func(int, A, B) B, initial B) B {
	return array.ReduceRightWithIndex(fa, f, initial)
}

// From constructs an array from a set of variadic arguments
func From[GA ~[]A, A any](data ...A) GA {
	return data
}

// MakeBy returns a `Array` of length `n` with element `i` initialized with `f(i)`.
// Returns nil (the canonical empty array) if n <= 0.
func MakeBy[AS ~[]A, F ~func(int) A, A any](n int, f F) AS {
	return array.MakeBy[AS](n, f)
}

// Replicate returns an array containing n copies of a.
// Returns nil (the canonical empty array) if n <= 0.
func Replicate[AS ~[]A, A any](n int, a A) AS {
	return MakeBy[AS](n, F.Constant1[int](a))
}

func Lookup[GA ~[]A, A any](idx int) func(GA) O.Option[A] {
	none := O.None[A]()
	if idx < 0 {
		return F.Constant1[GA](none)
	}
	return func(as GA) O.Option[A] {
		if idx < len(as) {
			return O.Some(as[idx])
		}
		return none
	}
}

func Tail[GA ~[]A, A any](as GA) O.Option[GA] {
	if array.IsEmpty(as) {
		return O.None[GA]()
	}
	return O.Some(as[1:])
}

func Head[GA ~[]A, A any](as GA) O.Option[A] {
	if array.IsEmpty(as) {
		return O.None[A]()
	}
	return O.Some(as[0])
}

func First[GA ~[]A, A any](as GA) O.Option[A] {
	return Head(as)
}

func Last[GA ~[]A, A any](as GA) O.Option[A] {
	if array.IsEmpty(as) {
		return O.None[A]()
	}
	return O.Some(as[len(as)-1])
}

func Append[GA ~[]A, A any](as GA, a A) GA {
	return array.Append(as, a)
}

// Empty returns nil, the canonical representation of the empty array.
func Empty[GA ~[]A, A any]() GA {
	return array.Empty[GA]()
}

//go:inline
func UpsertAt[GA ~[]A, A any](a A) func(GA) GA {
	return array.UpsertAt[GA](a)
}

//go:inline
func MonadMap[GA ~[]A, GB ~[]B, A, B any](as GA, f func(a A) B) GB {
	return array.MonadMap[GA, GB](as, f)
}

//go:inline
func Map[GA ~[]A, GB ~[]B, A, B any](f func(a A) B) func(GA) GB {
	return array.Map[GA, GB](f)
}

//go:inline
func MonadMapWithIndex[GA ~[]A, GB ~[]B, A, B any](as GA, f func(int, A) B) GB {
	return array.MonadMapWithIndex[GA, GB](as, f)
}

//go:inline
func MapWithIndex[GA ~[]A, GB ~[]B, A, B any](f func(int, A) B) func(GA) GB {
	return F.Bind2nd(MonadMapWithIndex[GA, GB, A, B], f)
}

func Size[GA ~[]A, A any](as GA) int {
	return len(as)
}

func filterMap[GA ~[]A, GB ~[]B, A, B any](fa GA, f func(A) O.Option[B]) GB {
	result := make(GB, 0, len(fa))
	for _, a := range fa {
		if b, ok := O.Unwrap(f(a)); ok {
			result = append(result, b)
		}
	}
	return array.EmptyToNil(result)
}

func filterMapWithIndex[GA ~[]A, GB ~[]B, A, B any](fa GA, f func(int, A) O.Option[B]) GB {
	result := make(GB, 0, len(fa))
	for i, a := range fa {
		if b, ok := O.Unwrap(f(i, a)); ok {
			result = append(result, b)
		}
	}
	return array.EmptyToNil(result)
}

func MonadFilterMap[GA ~[]A, GB ~[]B, A, B any](fa GA, f func(A) O.Option[B]) GB {
	return filterMap[GA, GB](fa, f)
}

func MonadFilterMapWithIndex[GA ~[]A, GB ~[]B, A, B any](fa GA, f func(int, A) O.Option[B]) GB {
	return filterMapWithIndex[GA, GB](fa, f)
}

func filterWithIndex[AS ~[]A, PRED ~func(int, A) bool, A any](fa AS, pred PRED) AS {
	result := make(AS, 0, len(fa))
	for i, a := range fa {
		if pred(i, a) {
			result = append(result, a)
		}
	}
	return array.EmptyToNil(result)
}

func filter[AS ~[]A, PRED ~func(A) bool, A any](fa AS, pred PRED) AS {
	result := make(AS, 0, len(fa))
	for _, a := range fa {
		if pred(a) {
			result = append(result, a)
		}
	}
	return array.EmptyToNil(result)
}

func FilterWithIndex[AS ~[]A, PRED ~func(int, A) bool, A any](pred PRED) func(AS) AS {
	return func(as AS) AS {
		return filterWithIndex(as, pred)
	}
}

func Filter[AS ~[]A, PRED ~func(A) bool, A any](pred PRED) func(AS) AS {
	// fused: calls pred directly instead of through an index-ignoring adapter
	return func(as AS) AS {
		return filter(as, pred)
	}
}

func ChainOptionK[GA ~[]A, GB ~[]B, A, B any](f func(a A) O.Option[GB]) func(GA) GB {
	return F.Flow2(
		FilterMap[GA, []GB](f),
		Flatten[[]GB],
	)
}

// Flatten concatenates the inner slices into a single slice. It uses the
// idiomatic [slices.Concat], which sizes the result in one allocation instead
// of growing it via append. For an empty or nil input a nil slice is returned,
// which is a valid representation of the empty array.
func Flatten[GAA ~[]GA, GA ~[]A, A any](mma GAA) GA {
	return slices.Concat(mma...)
}

func FilterMap[GA ~[]A, GB ~[]B, A, B any](f func(A) O.Option[B]) func(GA) GB {
	return func(as GA) GB {
		return filterMap[GA, GB](as, f)
	}
}

func FilterMapWithIndex[GA ~[]A, GB ~[]B, A, B any](f func(int, A) O.Option[B]) func(GA) GB {
	return func(as GA) GB {
		return filterMapWithIndex[GA, GB](as, f)
	}
}

// splitPartition turns the buffer filled by a partition loop into the two
// result slices. buf holds the r matching elements at the front and the
// remaining elements in reverse order at the back. The back part is reversed
// in place and both parts are capped, so that appending to one of them never
// writes into the other. An empty side is returned as nil.
func splitPartition[GA ~[]A, A any](buf GA, r int) pair.Pair[GA, GA] {
	n := len(buf)
	var left, right GA
	if r > 0 {
		right = buf[:r:r]
	}
	if r < n {
		left = buf[r:n:n]
		for i, j := 0, len(left)-1; i < j; i, j = i+1, j-1 {
			left[i], left[j] = left[j], left[i]
		}
	}
	return pair.MakePair(left, right)
}

func MonadPartition[GA ~[]A, A any](as GA, pred func(A) bool) pair.Pair[GA, GA] {
	// fused: one buffer of len(as) holds both sides (matches from the front, the others from the back)
	n := len(as)
	if n == 0 {
		return pair.MakePair[GA, GA](nil, nil)
	}
	buf := make(GA, n)
	r, l := 0, n
	for _, a := range as {
		if pred(a) {
			buf[r] = a
			r++
		} else {
			l--
			buf[l] = a
		}
	}
	return splitPartition(buf, r)
}

func MonadPartitionMap[GL ~[]L, GR ~[]R, GA ~[]A, A, L, R any](as GA, pred either.Kleisli[L, A, R]) pair.Pair[GL, GR] {
	var left GL
	var right GR
	for _, a := range as {
		res := pred(a)
		r, l := either.Unwrap(res)
		if either.IsRight(res) {
			right = append(right, r)
		} else {
			left = append(left, l)
		}
	}
	// returns the partition
	return pair.MakePair(left, right)
}

func PartitionMap[GL ~[]L, GR ~[]R, GA ~[]A, A, L, R any](pred either.Kleisli[L, A, R]) pair.Kleisli[GL, GA, GR] {
	return F.Bind2nd(MonadPartitionMap[GL, GR, GA], pred)
}

func Partition[GA ~[]A, A any](pred func(A) bool) func(GA) pair.Pair[GA, GA] {
	return func(as GA) pair.Pair[GA, GA] {
		return MonadPartition(as, pred)
	}
}

// MonadPartitionWithIndex splits a slice into two slices based on a predicate
// that receives both the zero-based index and the element. Elements for which
// the predicate returns true are placed in the right (tail) slice; elements
// for which it returns false are placed in the left (head) slice. The relative
// order of elements is preserved in both output slices.
//
// When the input slice is empty or nil, both output slices are nil, which is a
// valid representation of the empty array in Go.
//
// Type Parameters:
//   - GA: slice type, must be ~[]A
//   - A: element type
//
// Parameters:
//   - as: the source slice to partition
//   - pred: a function receiving the index and the element; returns true to
//     route the element to the right (tail) slice
//
// Returns:
//   - pair.Pair[GA, GA]: a pair where Head holds the non-matching elements and
//     Tail holds the matching elements
//
// See Also:
//   - MonadPartition: value-only variant
//   - PartitionWithIndex: curried variant
func MonadPartitionWithIndex[GA ~[]A, A any](as GA, pred func(int, A) bool) pair.Pair[GA, GA] {
	// fused: one buffer of len(as) holds both sides (matches from the front, the others from the back)
	n := len(as)
	if n == 0 {
		return pair.MakePair[GA, GA](nil, nil)
	}
	buf := make(GA, n)
	r, l := 0, n
	for i, a := range as {
		if pred(i, a) {
			buf[r] = a
			r++
		} else {
			l--
			buf[l] = a
		}
	}
	return splitPartition(buf, r)
}

// PartitionWithIndex returns a curried function that splits a slice into two
// slices based on a predicate that receives both the zero-based index and the
// element. The returned function accepts a slice and returns a pair where Head
// holds the non-matching elements and Tail holds the matching elements. The
// relative order of elements is preserved in both output slices.
//
// When the input slice is empty or nil, both output slices are nil, which is a
// valid representation of the empty array in Go.
//
// Type Parameters:
//   - GA: slice type, must be ~[]A
//   - A: element type
//
// Parameters:
//   - pred: a function receiving the index and the element; returns true to
//     route the element to the right (tail) slice
//
// Returns:
//   - func(GA) pair.Pair[GA, GA]: a reusable function from GA to
//     Pair[GA, GA]
//
// See Also:
//   - Partition: value-only variant
//   - MonadPartitionWithIndex: uncurried variant
func PartitionWithIndex[GA ~[]A, A any](pred func(int, A) bool) func(GA) pair.Pair[GA, GA] {
	return func(as GA) pair.Pair[GA, GA] {
		return MonadPartitionWithIndex(as, pred)
	}
}

const (
	// chainChunk is the number of inner results MonadChain keeps on the stack
	// to size its result before copying.
	chainChunk = 32
	// chainMaxAvg caps the per-element size that MonadChain extrapolates from
	// the first chunk, so that a large first chunk followed by small results
	// cannot over-allocate by more than chainMaxAvg elements per input.
	chainMaxAvg = 8
)

// MonadChain applies f to every element, in order and exactly once each, and
// concatenates the results. The result is nil if all results are empty.
func MonadChain[AS ~[]A, BS ~[]B, A, B any](as AS, f func(a A) BS) BS {
	// fused: the first chunk of inner results is held in a stack buffer, so the
	// result is allocated once with the exact size (short inputs) or with the
	// size extrapolated from that chunk (long inputs, append grows if needed)
	n := len(as)
	if n == 0 {
		return nil
	}
	var head [chainChunk]BS
	k := min(n, chainChunk)
	total := 0
	for i := range k {
		bs := f(as[i])
		head[i] = bs
		total += len(bs)
	}
	size := total
	if k < n {
		size += min(total/k, chainMaxAvg) * (n - k)
	}
	var result BS
	if size > 0 {
		result = make(BS, 0, size)
	}
	for i := range k {
		result = append(result, head[i]...)
	}
	for _, a := range as[k:] {
		result = append(result, f(a)...)
	}
	return result
}

func Chain[AS ~[]A, BS ~[]B, A, B any](f func(A) BS) func(AS) BS {
	return func(as AS) BS {
		return MonadChain(as, f)
	}
}

// MonadAp computes the applicative product: f(a) for each f in fab and each a
// in fa. Its length is known up front (len(fab)*len(fa)), so the result is
// allocated once via [slices.Grow] - the same idiom used by [slices.Concat] -
// instead of reallocating as it grows. For an empty result a nil slice is
// returned, which is a valid representation of the empty array.
func MonadAp[BS ~[]B, ABS ~[]func(A) B, AS ~[]A, B, A any](fab ABS, fa AS) BS {
	var result BS
	result = slices.Grow(result, len(fab)*len(fa))
	for _, f := range fab {
		for _, a := range fa {
			result = append(result, f(a))
		}
	}
	return result
}

func Ap[BS ~[]B, ABS ~[]func(A) B, AS ~[]A, B, A any](fa AS) func(ABS) BS {
	return F.Bind2nd(MonadAp[BS, ABS, AS], fa)
}

func IsEmpty[AS ~[]A, A any](as AS) bool {
	return array.IsEmpty(as)
}

func IsNil[GA ~[]A, A any](as GA) bool {
	return array.IsNil(as)
}

func IsNonNil[GA ~[]A, A any](as GA) bool {
	return array.IsNonNil(as)
}

func Match[AS ~[]A, A, B any](onEmpty func() B, onNonEmpty func(AS) B) func(AS) B {
	return func(as AS) B {
		if IsEmpty(as) {
			return onEmpty()
		}
		return onNonEmpty(as)
	}
}

func MatchLeft[AS ~[]A, A, B any](onEmpty func() B, onNonEmpty func(A, AS) B) func(AS) B {
	return func(as AS) B {
		if IsEmpty(as) {
			return onEmpty()
		}
		return onNonEmpty(as[0], as[1:])
	}
}

// Slice returns a function that extracts the subarray [start, end).
// Negative indices count backward from the end of the array.
// The function returns nil (the canonical empty array) when the resulting range is empty.
//
//go:inline
func Slice[AS ~[]A, A any](start, end int) func(AS) AS {
	return array.Slice[AS](start, end)
}

// SliceRight returns a function that extracts the suffix of an array starting at start.
// Negative indices count backward from the end of the array.
// The function returns nil (the canonical empty array) when start is at or beyond the end.
//
//go:inline
func SliceRight[AS ~[]A, A any](start int) func(AS) AS {
	return array.SliceRight[AS](start)
}

func Copy[AS ~[]A, A any](b AS) AS {
	buf := make(AS, len(b))
	copy(buf, b)
	return buf
}

func Clone[AS ~[]A, A any](f func(A) A) func(as AS) AS {
	// implementation assumes that map does not optimize for the empty array
	return Map[AS, AS](f)
}

// foldMap starts with f(as[0]) and concatenates f of the remaining elements;
// the empty element is only used for an empty input.
func foldMap[AS ~[]A, A, B any](m M.Monoid[B], f func(A) B, as AS) B {
	// fused: direct loop calling the monoid, no method value or reducer closure
	if len(as) == 0 {
		return m.Empty()
	}
	cur := f(as[0])
	for _, a := range as[1:] {
		cur = m.Concat(cur, f(a))
	}
	return cur
}

func FoldMap[AS ~[]A, A, B any](m M.Monoid[B]) func(func(A) B) func(AS) B {
	return func(f func(A) B) func(AS) B {
		return func(as AS) B {
			return foldMap(m, f, as)
		}
	}
}

func FoldMapWithIndex[AS ~[]A, A, B any](m M.Monoid[B]) func(func(int, A) B) func(AS) B {
	return func(f func(int, A) B) func(AS) B {
		return func(as AS) B {
			// fused: direct loop calling the monoid, no method value or reducer closure
			cur := m.Empty()
			for i, a := range as {
				cur = m.Concat(cur, f(i, a))
			}
			return cur
		}
	}
}

// fold starts with as[0] and concatenates the remaining elements; the empty
// element is only used for an empty input.
func fold[AS ~[]A, A any](m M.Monoid[A], as AS) A {
	// fused: direct loop calling the monoid, no method value
	if len(as) == 0 {
		return m.Empty()
	}
	cur := as[0]
	for _, a := range as[1:] {
		cur = m.Concat(cur, a)
	}
	return cur
}

func Fold[AS ~[]A, A any](m M.Monoid[A]) func(AS) A {
	return func(as AS) A {
		return fold(m, as)
	}
}

func Push[ENDO ~func(GA) GA, GA ~[]A, A any](a A) ENDO {
	return F.Bind2nd(array.Push[GA, A], a)
}

func MonadFlap[FAB ~func(A) B, GFAB ~[]FAB, GB ~[]B, A, B any](fab GFAB, a A) GB {
	return FC.MonadFlap(MonadMap[GFAB, GB], fab, a)
}

func Flap[FAB ~func(A) B, GFAB ~[]FAB, GB ~[]B, A, B any](a A) func(GFAB) GB {
	return FC.Flap(Map[GFAB, GB], a)
}

//go:inline
func Prepend[ENDO ~func(AS) AS, AS []A, A any](head A) ENDO {
	return array.Prepend[ENDO](head)
}

//go:inline
func Reverse[GT ~[]T, T any](as GT) GT {
	return array.Reverse(as)
}

// Extract returns the first element of an array, or a zero value if empty.
// This is the comonad extract operation for arrays.
//
// Extract is the dual of the monadic return/of operation. While Of wraps a value
// in a context, Extract unwraps a value from its context.
//
// Type Parameters:
//   - GA: The array type constraint
//   - A: The type of elements in the array
//
// Parameters:
//   - as: The input array
//
// Returns:
//   - The first element if the array is non-empty, otherwise the zero value of type A
//
// Behavior:
//   - Returns as[0] if the array has at least one element
//   - Returns the zero value of A if the array is empty
//   - Does not modify the input array
//
// Example:
//
//	result := Extract([]int{1, 2, 3})
//	// result: 1
//
// Example with empty array:
//
//	result := Extract([]int{})
//	// result: 0 (zero value for int)
//
// Comonad laws:
//   - Extract ∘ Of == Identity (extracting from a singleton returns the value)
//   - Extract ∘ Extend(f) == f (extract after extend equals applying f)
//
//go:inline
func Extract[GA ~[]A, A any](as GA) A {
	if len(as) > 0 {
		return as[0]
	}
	var zero A
	return zero
}

// Extend applies a function to every suffix of an array, creating a new array of results.
// This is the comonad extend operation for arrays.
//
// The function f is applied to progressively smaller suffixes of the input array:
//   - f(as[0:]) for the first element
//   - f(as[1:]) for the second element
//   - f(as[2:]) for the third element
//   - and so on...
//
// Type Parameters:
//   - GA: The input array type constraint
//   - GB: The output array type constraint
//   - A: The type of elements in the input array
//   - B: The type of elements in the output array
//
// Parameters:
//   - f: A function that takes an array suffix and returns a value
//
// Returns:
//   - A function that transforms an array of A into an array of B
//
// Behavior:
//   - Creates a new array with the same length as the input
//   - For each position i, applies f to the suffix starting at i
//   - Returns nil (the canonical empty array) if the input is empty
//
// Example:
//
//	// Sum all elements from current position to end
//	sumSuffix := Extend[[]int, []int](func(as []int) int {
//	    return MonadReduce(as, func(acc, x int) int { return acc + x }, 0)
//	})
//	result := sumSuffix([]int{1, 2, 3, 4})
//	// result: []int{10, 9, 7, 4}
//	// Explanation: [1+2+3+4, 2+3+4, 3+4, 4]
//
// Example with length:
//
//	// Get remaining length at each position
//	lengths := Extend[[]int, []int](Size[[]int, int])
//	result := lengths([]int{10, 20, 30})
//	// result: []int{3, 2, 1}
//
// Comonad laws:
//   - Left identity: Extend(Extract) == Identity
//   - Right identity: Extract ∘ Extend(f) == f
//   - Associativity: Extend(f) ∘ Extend(g) == Extend(f ∘ Extend(g))
//
//go:inline
func Extend[GA ~[]A, GB ~[]B, A, B any](f func(GA) B) func(GA) GB {
	return func(as GA) GB {
		return MakeBy[GB](len(as), func(i int) B { return f(as[i:]) })
	}
}

func UpdateAt[GT ~[]T, T any](i int, v T) func(GT) O.Option[GT] {
	none := O.None[GT]()
	if i < 0 {
		return F.Constant1[GT](none)
	}
	return func(g GT) O.Option[GT] {
		if i >= len(g) {
			return none
		}
		return O.Of(array.UnsafeUpdateAt(g, i, v))
	}
}
