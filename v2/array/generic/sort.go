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

	F "github.com/IBM/fp-go/v2/function"
	O "github.com/IBM/fp-go/v2/ord"
)

// sortCopy sorts a copy of ma with cmp; inputs with fewer than two elements
// are returned as they are.
//
// The sort is STABLE: elements for which cmp returns 0 keep their relative
// input order. This is why [slices.SortStableFunc] is used and NOT
// [slices.SortFunc] or sort.Slice, which are unstable (pattern-defeating
// quicksort) and may reorder equal elements for inputs of more than 12
// elements. Do not replace it with an unstable sort, the exported Sort,
// SortByKey and SortBy functions guarantee stability.
func sortCopy[GA ~[]T, T any](ma GA, cmp func(T, T) int) GA {
	// nothing to sort
	l := len(ma)
	if l < 2 {
		return ma
	}
	cpy := make(GA, l)
	copy(cpy, ma)
	slices.SortStableFunc(cpy, cmp)
	return cpy
}

// Sort returns a function that sorts a copy of the array according to the
// provided ordering. The input array is not modified.
//
// The sort is STABLE: elements that compare equal under ord keep their
// relative order from the input.
func Sort[GA ~[]T, T any](ord O.Ord[T]) func(ma GA) GA {
	// fused: compares the elements directly, no identity key extraction
	cmp := func(a, b T) int {
		return ord.Compare(a, b)
	}
	return func(ma GA) GA {
		return sortCopy(ma, cmp)
	}
}

// SortByKey returns a function that sorts a copy of the array according to
// the provided ordering on a key extracted from each element. The input array
// is not modified.
//
// The sort is STABLE: elements whose extracted keys compare equal keep their
// relative order from the input.
func SortByKey[GA ~[]T, K, T any](ord O.Ord[K], f func(T) K) func(ma GA) GA {
	cmp := func(a, b T) int {
		return ord.Compare(f(a), f(b))
	}
	return func(ma GA) GA {
		return sortCopy(ma, cmp)
	}
}

// SortBy returns a function that sorts a copy of the array by multiple
// orderings, which are combined so that later orderings break ties of earlier
// ones. The input array is not modified.
//
// The sort is STABLE: elements that compare equal under all orderings keep
// their relative order from the input.
func SortBy[GA ~[]T, GO ~[]O.Ord[T], T any](ord GO) func(ma GA) GA {
	return F.Pipe2(
		ord,
		Fold[GO](O.Monoid[T]()),
		Sort[GA, T],
	)
}