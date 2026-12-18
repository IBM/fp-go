//go:build !race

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

package readeriooption_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.
//
// Exec guards run a value built once outside the measured function, Build
// guards also build it inside. Only operations that do not allocate are
// guarded with 0; the parallel ones are guarded with their floor:
//   1 the result value itself (slice)
//   3 a closure that genuinely escapes (called through a value)
//   4 concurrency state that must live on the heap (WaitGroup + result slot,
//     goroutine closure)

import (
	"testing"

	O "github.com/IBM/fp-go/v2/option"
	RIOO "github.com/IBM/fp-go/v2/readeriooption"
	"github.com/IBM/fp-go/v2/tailrec"
)

// package level sinks, so that the results are used
var (
	allocSinkO O.Option[int]
	allocSinkS O.Option[hotState]
	allocSinkA O.Option[[]int]
)

// Non-allocating user callbacks, so that the guards below only count what the
// library allocates.
var (
	allocBounces = func() []RIOO.ReaderIOOption[int, tailrec.Trampoline[int, int]] {
		out := make([]RIOO.ReaderIOOption[int, tailrec.Trampoline[int, int]], 1001)
		for i := range len(out) {
			t := tailrec.Bounce[int](i - 1)
			if i == 0 {
				t = tailrec.Land[int](0)
			}
			io := func() O.Option[tailrec.Trampoline[int, int]] { return O.Some(t) }
			out[i] = func(int) func() O.Option[tailrec.Trampoline[int, int]] { return io }
		}
		return out
	}()
)

func countdownStatic(n int) RIOO.ReaderIOOption[int, tailrec.Trampoline[int, int]] {
	return allocBounces[n]
}

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if testing.CoverMode() != "" {
		// coverage counters change inlining and therefore escape analysis
		t.Skip("allocation guards do not apply to coverage builds")
	}
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func assertAllocsAtMost(t *testing.T, floor float64, f func()) {
	t.Helper()
	if testing.CoverMode() != "" {
		t.Skip("allocation guards do not apply to coverage builds")
	}
	if got := testing.AllocsPerRun(100, f); got > floor {
		t.Errorf("allocs per run: got %v, want <= %v", got, floor)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Ap", func(t *testing.T) {
		m := RIOO.Ap[int](RIOO.Of[int](1))(RIOO.Of[int](hotInc))
		// class 3: the IOs of Ap and of both Of, called through the reader value;
		// class 4: the shared result slot and the goroutine closure
		assertAllocsAtMost(t, 5, func() { allocSinkO = m(1)() })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := RIOO.TraverseArray(hotK)(hotInput)
		// class 3: the IO of every element and of the traversal;
		// class 1: the slice of element IOs and the result slice;
		// class 4: the shared state and the one method value all goroutines start from
		assertAllocsAtMost(t, 15, func() { allocSinkA = m(1)() })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		assertAllocs(t, 0, func() { allocSinkO = RIOO.Of[int](1)(1)() })
	})
	t.Run("Some", func(t *testing.T) {
		assertAllocs(t, 0, func() { allocSinkO = RIOO.Some[int](1)(1)() })
	})
	t.Run("None", func(t *testing.T) {
		assertAllocs(t, 0, func() { allocSinkO = RIOO.None[int, int]()(1)() })
	})
	t.Run("FromOption", func(t *testing.T) {
		assertAllocs(t, 0, func() { allocSinkO = RIOO.FromOption[int](O.Some(1))(1)() })
	})
	t.Run("SomeReader", func(t *testing.T) {
		assertAllocs(t, 0, func() { allocSinkO = RIOO.SomeReader(hotInc)(1)() })
	})
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { allocSinkO = RIOO.Map[int](hotInc)(RIOO.Of[int](1))(1)() })
	})
	t.Run("MonadMap", func(t *testing.T) {
		assertAllocs(t, 0, func() { allocSinkO = RIOO.MonadMap(RIOO.Of[int](1), hotInc)(1)() })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { allocSinkO = RIOO.Chain(hotK)(RIOO.Of[int](1))(1)() })
	})
	t.Run("MonadChain", func(t *testing.T) {
		assertAllocs(t, 0, func() { allocSinkO = RIOO.MonadChain(RIOO.Of[int](1), hotK)(1)() })
	})
	t.Run("BindTo", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			allocSinkS = RIOO.BindTo[int](func(x int) hotState { return hotState{X: x} })(RIOO.Of[int](1))(1)()
		})
	})
	t.Run("TailRec", func(t *testing.T) {
		assertAllocs(t, 0, func() { allocSinkO = RIOO.TailRec(countdownStatic)(1000)(1)() })
	})
	t.Run("Ap", func(t *testing.T) {
		// class 3: the IOs of both Of escape into the goroutine;
		// class 4: the shared result slot and the goroutine closure
		assertAllocsAtMost(t, 4, func() {
			allocSinkO = RIOO.Ap[int](RIOO.Of[int](1))(RIOO.Of[int](hotInc))(1)()
		})
	})
	t.Run("MonadAp", func(t *testing.T) {
		// class 3 + 4: see Ap
		assertAllocsAtMost(t, 4, func() { allocSinkO = RIOO.MonadAp(RIOO.Of[int](hotInc), RIOO.Of[int](1))(1)() })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		// class 3: reader and IO of every element (stored in slices);
		// class 1: the slices of element readers and IOs, the result slice;
		// class 3: the IO of the traversal;
		// class 4: the shared state and the one method value all goroutines start from
		assertAllocsAtMost(t, 25, func() { allocSinkA = RIOO.TraverseArray(hotK)(hotInput)(1)() })
	})
}
