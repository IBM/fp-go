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

package record_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	R "github.com/IBM/fp-go/v2/record"
)

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

// allocSum is built once, so that the guards do not count the construction
// of the monoid.
var allocSum = N.MonoidSum[int]()

func TestAllocs_Exec(t *testing.T) {
	t.Run("FilterMap", func(t *testing.T) {
		m := R.FilterMap[string](hotHalf)
		// class 1: the result map pre-sized for half of the 1000 input entries
		// (header, directory and tables), the same as a native
		// make(map[string]int, 500)
		assertAllocs(t, 4, func() { hotUse(m(hotLarge)) })
	})
	t.Run("TraverseOption", func(t *testing.T) {
		m := O.TraverseRecord[string](O.Some[int])
		// class 1: the result map pre-sized for the 10 input entries, the same
		// as a native make(map[string]int, 10)
		assertAllocs(t, 4, func() { hotUse(m(hotSmall)) })
	})
	t.Run("Reduce", func(t *testing.T) {
		m := R.Reduce[string](hotSum, 0)
		assertAllocs(t, 0, func() { hotUse(m(hotLarge)) })
	})
	t.Run("Fold", func(t *testing.T) {
		m := R.Fold[string](allocSum)
		assertAllocs(t, 0, func() { hotUse(m(hotLarge)) })
	})
	t.Run("ReduceOrd", func(t *testing.T) {
		m := R.ReduceOrd[int, int](hotOrd)(hotSum, 0)
		// class 1: the sorted entries
		assertAllocs(t, 1, func() { hotUse(m(hotLarge)) })
	})
	t.Run("KeysOrd", func(t *testing.T) {
		m := R.KeysOrd[int](hotOrd)
		// class 1: the sorted keys
		assertAllocs(t, 1, func() { hotUse(m(hotLarge)) })
	})
	t.Run("Keys", func(t *testing.T) {
		// class 1: the keys
		assertAllocs(t, 1, func() { hotUse(R.Keys(hotLarge)) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Fold", func(t *testing.T) {
		// class 3: the fold closure, generic.Fold evaluates the empty element of
		// the monoid when the fold is built and is too big to inline
		assertAllocs(t, 1, func() { hotUse(R.Fold[string](allocSum)(hotSmall)) })
	})
	t.Run("ReduceOrd", func(t *testing.T) {
		// class 1: the sorted entries
		assertAllocs(t, 1, func() { hotUse(R.ReduceOrd[int, int](hotOrd)(hotSum, 0)(hotSmall)) })
	})
}
