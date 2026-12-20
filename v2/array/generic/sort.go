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
// slices.SortFunc runs the same pattern-defeating quicksort as sort.Slice
// (both are generated from the same template), so the order of equal
// elements is the same as with the former sort.Slice implementation, but it
// avoids the reflection based swapper and the index based less closure.
func sortCopy[GA ~[]T, T any](ma GA, cmp func(T, T) int) GA {
	// nothing to sort
	l := len(ma)
	if l < 2 {
		return ma
	}
	cpy := make(GA, l)
	copy(cpy, ma)
	slices.SortFunc(cpy, cmp)
	return cpy
}

// Sort implements a stable sort on the array given the provided ordering
func Sort[GA ~[]T, T any](ord O.Ord[T]) func(ma GA) GA {
	// fused: compares the elements directly, no identity key extraction
	cmp := func(a, b T) int {
		return ord.Compare(a, b)
	}
	return func(ma GA) GA {
		return sortCopy(ma, cmp)
	}
}

// SortByKey implements a stable sort on the array given the provided ordering on an extracted key
func SortByKey[GA ~[]T, K, T any](ord O.Ord[K], f func(T) K) func(ma GA) GA {
	cmp := func(a, b T) int {
		return ord.Compare(f(a), f(b))
	}
	return func(ma GA) GA {
		return sortCopy(ma, cmp)
	}
}

// SortBy implements a stable sort on the array given the provided ordering
func SortBy[GA ~[]T, GO ~[]O.Ord[T], T any](ord GO) func(ma GA) GA {
	return F.Pipe2(
		ord,
		Fold[GO](O.Monoid[T]()),
		Sort[GA, T],
	)
}
