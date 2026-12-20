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

//go:build !race

package array_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/ord"
	P "github.com/IBM/fp-go/v2/pair"
)

// allocPair is a Kleisli arrow that does not allocate by itself, so that the
// guards below only count what the library allocates.
var allocPairResult = []int{1, 2}

func allocPair(int) []int { return allocPairResult }

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		m := A.Map(hotInc)
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(m(hotLarge)) })
	})
	t.Run("MapEmpty", func(t *testing.T) {
		m := A.Map(hotInc)
		assertAllocs(t, 0, func() { hotUse(m(hotEmpty)) })
	})
	t.Run("Chain10", func(t *testing.T) {
		m := A.Chain(allocPair)
		// class 1: the result slice, sized once
		assertAllocs(t, 1, func() { hotUse(m(hotSmall)) })
	})
	t.Run("Chain1000", func(t *testing.T) {
		m := A.Chain(allocPair)
		// class 1: the result slice, sized once from the first chunk
		assertAllocs(t, 1, func() { hotUse(m(hotLarge)) })
	})
	t.Run("Filter", func(t *testing.T) {
		m := A.Filter(hotEven)
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(m(hotLarge)) })
	})
	t.Run("FilterMap", func(t *testing.T) {
		m := A.FilterMap(hotHalf)
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(m(hotLarge)) })
	})
	t.Run("Partition", func(t *testing.T) {
		m := A.Partition(hotEven)
		// class 1: one buffer shared by both sides
		assertAllocs(t, 1, func() {
			res := m(hotLarge)
			hotUse(P.Head(res))
			hotUse(P.Tail(res))
		})
	})
	t.Run("Reduce", func(t *testing.T) {
		m := A.Reduce(hotSum, 0)
		assertAllocs(t, 0, func() { hotUse(m(hotLarge)) })
	})
	t.Run("Fold", func(t *testing.T) {
		m := A.Fold(N.MonoidSum[int]())
		assertAllocs(t, 0, func() { hotUse(m(hotLarge)) })
	})
	t.Run("FoldMap", func(t *testing.T) {
		m := A.FoldMap[int](N.MonoidSum[int]())(hotInc)
		assertAllocs(t, 0, func() { hotUse(m(hotLarge)) })
	})
	t.Run("Flatten", func(t *testing.T) {
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(A.Flatten(hotNest)) })
	})
	t.Run("HeadLast", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(A.Head(hotSmall))
			hotUse(A.Last(hotSmall))
		})
	})
	t.Run("Lookup", func(t *testing.T) {
		m := A.Lookup[int](5)
		assertAllocs(t, 0, func() { hotUse(m(hotSmall)) })
	})
	t.Run("Sort", func(t *testing.T) {
		m := A.Sort(ord.FromStrictCompare[int]())
		// class 1: the sorted copy
		assertAllocs(t, 1, func() { hotUse(m(hotLarge)) })
	})
	t.Run("Uniq", func(t *testing.T) {
		m := A.Uniq(func(a int) int { return a % 10 })
		// class 1: the result slice plus the lookup map (header, buckets)
		assertAllocs(t, 4, func() { hotUse(m(hotLarge)) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(A.Map(hotInc)(hotSmall)) })
	})
	t.Run("Chain", func(t *testing.T) {
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(A.Chain(allocPair)(hotSmall)) })
	})
	t.Run("Partition", func(t *testing.T) {
		// class 1: one buffer shared by both sides
		assertAllocs(t, 1, func() { hotUse(A.Partition(hotEven)(hotSmall)) })
	})
	t.Run("Reduce", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(A.Reduce(hotSum, 0)(hotLarge)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		// class 1: the results of Map and Filter
		assertAllocs(t, 2, func() {
			hotUse(F.Pipe3(
				hotLarge,
				A.Map(hotInc),
				A.Filter(hotEven),
				A.Reduce(hotSum, 0),
			))
		})
	})
}
