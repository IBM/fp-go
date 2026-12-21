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

package array_test

import (
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	G "github.com/IBM/fp-go/v2/array/generic"
	"github.com/IBM/fp-go/v2/ord"
	"github.com/stretchr/testify/assert"
)

// These tests pin the documented STABILITY of Sort, SortByKey and SortBy:
// elements that compare equal must keep their input order. Unstable sorts
// (sort.Slice, slices.SortFunc) only start to reorder equal elements for
// inputs of more than 12 elements, so the sizes below cover both sides of
// that threshold as well as large inputs.

type stableItem struct {
	Key  int
	Key2 int
	Pos  int // unique, records the input position
}

type stableItems []stableItem

var stableSizes = []int{0, 1, 2, 3, 5, 12, 13, 14, 24, 50, 100, 1000}

var (
	stableOrdInt = ord.FromStrictCompare[int]()
	stableKey1   = func(s stableItem) int { return s.Key }
	stableKey2   = func(s stableItem) int { return s.Key2 }
	stableOrdK1  = ord.ContraMap(stableKey1)(stableOrdInt)
	stableOrdK2  = ord.ContraMap(stableKey2)(stableOrdInt)
)

// stablePattern generates the keys of the i-th element
type stablePattern func(i int) (key, key2 int)

// stablePatterns produce different input shapes (cycling, runs, descending,
// pseudo random, constant) that exercise the different paths of a quicksort.
func stablePatterns(buckets int) map[string]stablePattern {
	r := rand.New(rand.NewSource(42))
	return map[string]stablePattern{
		"cycling":       func(i int) (int, int) { return i % buckets, i % 2 },
		"runs":          func(i int) (int, int) { return (i / 7) % buckets, (i / 3) % 2 },
		"descending":    func(i int) (int, int) { return buckets - 1 - (i % buckets), 0 },
		"pseudo random": func(i int) (int, int) { return (i * 7919) % buckets, (i * 31) % 2 },
		"random":        func(int) (int, int) { return r.Intn(buckets), r.Intn(2) },
		"all equal":     func(int) (int, int) { return 1, 1 },
	}
}

func makeStableItems(n int, p stablePattern) stableItems {
	items := make(stableItems, n)
	for i := range items {
		k, k2 := p(i)
		items[i] = stableItem{Key: k, Key2: k2, Pos: i}
	}
	return items
}

// forAllStableInputs runs f for every combination of pattern, number of
// distinct keys and size
func forAllStableInputs(t *testing.T, f func(t *testing.T, in stableItems)) {
	for _, buckets := range []int{1, 2, 3, 5, 50} {
		for name := range stablePatterns(buckets) {
			for _, n := range stableSizes {
				t.Run(fmt.Sprintf("%s/buckets=%d/n=%d", name, buckets, n), func(t *testing.T) {
					// fresh pattern per run so that "random" is reproducible
					f(t, makeStableItems(n, stablePatterns(buckets)[name]))
				})
			}
		}
	}
}

// referenceSort is an independent stable sort (sort.SliceStable), used as oracle
func referenceSort(in stableItems, cmp func(a, b stableItem) int) stableItems {
	out := slices.Clone(in)
	sort.SliceStable(out, func(i, j int) bool { return cmp(out[i], out[j]) < 0 })
	return out
}

// assertStableSorted verifies that out is a sorted permutation of in, that
// equal elements keep their input order, and that out matches the oracle.
func assertStableSorted(t *testing.T, in, out stableItems, cmp func(a, b stableItem) int) {
	t.Helper()
	if !assert.Len(t, out, len(in)) {
		return
	}
	for i := 1; i < len(out); i++ {
		c := cmp(out[i-1], out[i])
		if !assert.LessOrEqual(t, c, 0, "not sorted at %d", i) {
			return
		}
		if c == 0 && !assert.Less(t, out[i-1].Pos, out[i].Pos,
			"unstable: equal elements reordered at positions %d,%d", i-1, i) {
			return
		}
	}
	assert.Equal(t, referenceSort(in, cmp), out)
}

func cmpKey1(a, b stableItem) int { return stableOrdInt.Compare(a.Key, b.Key) }

func cmpKey1Key2(a, b stableItem) int {
	if c := cmpKey1(a, b); c != 0 {
		return c
	}
	return stableOrdInt.Compare(a.Key2, b.Key2)
}

func TestSortByKeyIsStable(t *testing.T) {
	forAllStableInputs(t, func(t *testing.T, in stableItems) {
		assertStableSorted(t, in, A.SortByKey(stableOrdInt, stableKey1)(in), cmpKey1)
	})
}

func TestSortIsStable(t *testing.T) {
	forAllStableInputs(t, func(t *testing.T, in stableItems) {
		assertStableSorted(t, in, A.Sort(stableOrdK1)(in), cmpKey1)
	})
}

func TestSortByIsStable(t *testing.T) {
	forAllStableInputs(t, func(t *testing.T, in stableItems) {
		// a single ordering
		assertStableSorted(t, in, A.SortBy([]ord.Ord[stableItem]{stableOrdK1})(in), cmpKey1)
		// two orderings, the second breaks ties of the first
		assertStableSorted(t, in, A.SortBy([]ord.Ord[stableItem]{stableOrdK1, stableOrdK2})(in), cmpKey1Key2)
	})
}

// the generic variants are exercised with a named slice type
func TestGenericSortIsStable(t *testing.T) {
	forAllStableInputs(t, func(t *testing.T, in stableItems) {
		assertStableSorted(t, in, G.SortByKey[stableItems](stableOrdInt, stableKey1)(in), cmpKey1)
		assertStableSorted(t, in, G.Sort[stableItems](stableOrdK1)(in), cmpKey1)
		assertStableSorted(t, in, G.SortBy[stableItems]([]ord.Ord[stableItem]{stableOrdK1, stableOrdK2})(in), cmpKey1Key2)
	})
}

// sorting twice, or sorting an already sorted array, must not reorder anything
func TestSortIsIdempotentAndStableOnSortedInput(t *testing.T) {
	forAllStableInputs(t, func(t *testing.T, in stableItems) {
		once := A.SortByKey(stableOrdInt, stableKey1)(in)
		twice := A.SortByKey(stableOrdInt, stableKey1)(once)
		assert.Equal(t, once, twice)
	})
}

// a stable sort on key2 followed by a stable sort on key1 equals a sort on
// (key1, key2): the classic way to build a multi-key sort from stable sorts
func TestSortCompositionOfStableSorts(t *testing.T) {
	forAllStableInputs(t, func(t *testing.T, in stableItems) {
		composed := A.SortByKey(stableOrdInt, stableKey1)(A.SortByKey(stableOrdInt, stableKey2)(in))
		assert.Equal(t, A.SortBy([]ord.Ord[stableItem]{stableOrdK1, stableOrdK2})(in), composed)
	})
}

func TestSortDoesNotModifyInput(t *testing.T) {
	forAllStableInputs(t, func(t *testing.T, in stableItems) {
		orig := slices.Clone(in)
		A.SortByKey(stableOrdInt, stableKey1)(in)
		A.Sort(stableOrdK1)(in)
		A.SortBy([]ord.Ord[stableItem]{stableOrdK1, stableOrdK2})(in)
		assert.Equal(t, orig, in)
	})
}

func TestSortStabilityMinimalRegression(t *testing.T) {
	// 100 items, keys cycle 0..2: reordered equal keys with an unstable sort
	items := make([]stableItem, 100)
	for i := range items {
		items[i] = stableItem{Key: i % 3, Pos: i}
	}
	sorted := A.SortByKey(stableOrdInt, stableKey1)(items)
	for i := 1; i < len(sorted); i++ {
		if sorted[i].Key == sorted[i-1].Key {
			assert.Less(t, sorted[i-1].Pos, sorted[i].Pos)
		}
	}
}
