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

package lazy_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	lazy "github.com/IBM/fp-go/v2/lazy"
)

// kStatic does not allocate by itself, so that the guards below only count
// what the library allocates.
var hotTwo = lazy.Of(2)

func kStatic(int) lazy.Lazy[int] { return hotTwo }

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func assertAllocsAtMost(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got > want {
		t.Errorf("allocs per run: got %v, want at most %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(lazy.Of(1)()) })
	})
	t.Run("Map", func(t *testing.T) {
		m := lazy.Map(hotInc)(lazy.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := lazy.Chain(kStatic)(lazy.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := lazy.ChainFirst(kStatic)(lazy.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := lazy.Ap[int](lazy.Of(1))(lazy.Of(hotInc))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(lazy.Of(1), lazy.Map(hotInc), lazy.Chain(kStatic), lazy.Map(hotInc), lazy.Chain(kStatic))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			lazy.Do(hotState{}),
			lazy.Bind(hotSetX, func(hotState) lazy.Lazy[int] { return hotTwo }),
			lazy.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2 at most: hotSetX and hotSetY return closures capturing their argument
		assertAllocsAtMost(t, 2, func() { hotUse(m()) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := lazy.TraverseArray(kStatic)(hotInput)
		// class 1 + 4: result slice, shared state and the one method value all goroutines start from
		assertAllocs(t, 3, func() { hotUse(m()) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(lazy.Map(hotInc)(lazy.Of(1))()) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(lazy.Chain(kStatic)(lazy.Of(1))()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe4(lazy.Of(1), lazy.Map(hotInc), lazy.Chain(kStatic), lazy.Map(hotInc), lazy.Chain(kStatic))())
		})
	})
	t.Run("Ap", func(t *testing.T) {
		// class 3: the curried operator captures the argument closure, which escapes
		assertAllocsAtMost(t, 1, func() { hotUse(lazy.Ap[int](lazy.Of(1))(lazy.Of(hotInc))()) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		// class 1 + 3 + 4: the effect slice, the escaping traversal closure and 12 run allocations
		assertAllocsAtMost(t, 14, func() { hotUse(lazy.TraverseArray(kStatic)(hotInput)()) })
	})
}
