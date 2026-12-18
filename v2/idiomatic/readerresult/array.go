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

package readerresult

import "github.com/IBM/fp-go/v2/idiomatic/result"

// TraverseArray applies a ReaderResult-returning function to each element of an array,
// collecting the results. If any element fails, the entire operation fails with the first error.
//
// Example:
//
//	parseUser := func(id int) readerresult.ReaderResult[DB, User] { ... }
//	ids := []int{1, 2, 3}
//	result := readerresult.TraverseArray[DB](parseUser)(ids)
//	// result(db) returns ([]User, nil) with all users or (nil, error) on first error
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArray[R, A, B any](f Kleisli[R, A, B]) Kleisli[R, []A, []B] {
	return func(as []A) ReaderResult[R, []B] {
		return MonadTraverseArray(as, f)
	}
}

// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func MonadTraverseArray[R, A, B any](as []A, f Kleisli[R, A, B]) ReaderResult[R, []B] {
	return sequenceArray(traverseBuild(as, f))
}

// TraverseArrayWithIndex is like TraverseArray but the function also receives the element's index.
// This is useful when the transformation depends on the position in the array.
//
// Example:
//
//	processItem := func(idx int, item string) readerresult.ReaderResult[Config, int] {
//	    return readerresult.Of[Config](idx + len(item))
//	}
//	items := []string{"a", "bb", "ccc"}
//	result := readerresult.TraverseArrayWithIndex[Config](processItem)(items)
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArrayWithIndex[R, A, B any](f func(int, A) ReaderResult[R, B]) Kleisli[R, []A, []B] {
	return func(as []A) ReaderResult[R, []B] {
		return sequenceArray(traverseBuildWithIndex(as, f))
	}
}

// SequenceArray converts an array of ReaderResult values into a single ReaderResult of an array.
// If any element fails, the entire operation fails with the first error encountered.
// All computations share the same environment.
//
// Example:
//
//	readers := []readerresult.ReaderResult[Config, int]{
//	    readerresult.Of[Config](1),
//	    readerresult.Of[Config](2),
//	    readerresult.Of[Config](3),
//	}
//	result := readerresult.SequenceArray(readers)
//	// result(cfg) returns ([]int{1, 2, 3}, nil)
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func SequenceArray[R, A any](ma []ReaderResult[R, A]) ReaderResult[R, []A] {
	return sequenceArray(copyArray(ma))
}

// traverseBuild applies f to every element when the traversal is built, like
// the Ap fold it replaces; nil for an empty input.
func traverseBuild[R, A, B any](as []A, f Kleisli[R, A, B]) []ReaderResult[R, B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]ReaderResult[R, B], len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return fs
}

func traverseBuildWithIndex[R, A, B any](as []A, f func(int, A) ReaderResult[R, B]) []ReaderResult[R, B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]ReaderResult[R, B], len(as))
	for i, a := range as {
		fs[i] = f(i, a)
	}
	return fs
}

// copyArray snapshots the input when the sequence is built, like the Ap fold
// it replaces, so that later changes to the input do not leak into it.
func copyArray[R, A any](ma []ReaderResult[R, A]) []ReaderResult[R, A] {
	if len(ma) == 0 {
		return nil
	}
	fs := make([]ReaderResult[R, A], len(ma))
	copy(fs, ma)
	return fs
}

// sequenceArray runs the readers from left to right and stops at the first
// error, like the sequential Ap fold it replaces; nil for an empty input.
// fused: the Ap fold costs a Map and an Ap closure and append growth per element
func sequenceArray[R, B any](fs []ReaderResult[R, B]) ReaderResult[R, []B] {
	if len(fs) == 0 {
		return func(R) ([]B, error) { return nil, nil }
	}
	return func(r R) ([]B, error) {
		out := make([]B, len(fs))
		for i, f := range fs {
			b, err := f(r)
			if err != nil {
				return result.Left[[]B](err)
			}
			out[i] = b
		}
		return out, nil
	}
}
