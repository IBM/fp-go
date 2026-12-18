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

package iooption_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	iooption "github.com/IBM/fp-go/v2/iooption"
	"github.com/IBM/fp-go/v2/tailrec"
)

// kStatic and friends do not allocate by themselves, so that the guards
// below only count what the library allocates.
var (
	hotTwo    = iooption.Of(2)
	hotTwoIO  = io.Of(2)
	hotNone   = iooption.None[int]()
	hotLand   = iooption.Of(tailrec.Land[int](0))
	hotBounce = iooption.Of(tailrec.Bounce[int](0))
)

func kStatic(int) iooption.IOOption[int] { return hotTwo }

func kStaticIO(int) io.IO[int] { return hotTwoIO }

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
		assertAllocs(t, 0, func() { hotUse(iooption.Of(1)()) })
	})
	t.Run("Map", func(t *testing.T) {
		m := iooption.Map(hotInc)(iooption.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := iooption.Chain(kStatic)(iooption.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("ChainNone", func(t *testing.T) {
		m := iooption.Chain(kStatic)(hotNone)
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := iooption.ChainFirst(kStatic)(iooption.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("ChainIOK", func(t *testing.T) {
		m := iooption.ChainIOK(kStaticIO)(iooption.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("ChainFirstIOK", func(t *testing.T) {
		m := iooption.ChainFirstIOK(kStaticIO)(iooption.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Alt", func(t *testing.T) {
		m := iooption.Alt(hotTwo)(hotNone)
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Fold", func(t *testing.T) {
		m := iooption.Fold(hotTwoIO, kStaticIO)(iooption.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(iooption.Of(1), iooption.Map(hotInc), iooption.Chain(kStatic), iooption.Map(hotInc), iooption.Chain(kStatic))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			iooption.Do(hotState{}),
			iooption.Bind(hotSetX, func(hotState) iooption.IOOption[int] { return hotTwo }),
			iooption.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2 at most: hotSetX and hotSetY return closures capturing their argument
		assertAllocsAtMost(t, 2, func() { hotUse(m()) })
	})
	t.Run("ApSeq", func(t *testing.T) {
		m := iooption.ApSeq[int](iooption.Of(1))(iooption.Of(hotInc))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := iooption.Ap[int](iooption.Of(1))(iooption.Of(hotInc))
		// class 4: the shared result slot and the goroutine closure
		assertAllocs(t, 2, func() { hotUse(m()) })
	})
	t.Run("ApS", func(t *testing.T) {
		m := iooption.ApS(hotSetX, hotTwo)(iooption.Of(hotState{}))
		// class 4: the shared result slot and the goroutine closure, class 2 at most: hotSetX
		assertAllocsAtMost(t, 3, func() { hotUse(m()) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := iooption.TraverseArray(kStatic)(hotInput)
		// class 1 + 4: result slice, shared state and the one method value all goroutines start from
		assertAllocs(t, 3, func() { hotUse(m()) })
	})
	t.Run("TailRec", func(t *testing.T) {
		n := 0
		step := func(int) iooption.IOOption[tailrec.Trampoline[int, int]] {
			n++
			if n%100 == 0 {
				return hotLand
			}
			return hotBounce
		}
		m := iooption.TailRec(step)(0)
		// 0 per step: 100 steps per run
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(iooption.Map(hotInc)(iooption.Of(1))()) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(iooption.Chain(kStatic)(iooption.Of(1))()) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(iooption.ChainFirst(kStatic)(iooption.Of(1))()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe4(iooption.Of(1), iooption.Map(hotInc), iooption.Chain(kStatic), iooption.Map(hotInc), iooption.Chain(kStatic))())
		})
	})
	t.Run("ApSeq", func(t *testing.T) {
		// class 3: the curried operator captures the argument closure, which escapes
		assertAllocsAtMost(t, 1, func() { hotUse(iooption.ApSeq[int](iooption.Of(1))(iooption.Of(hotInc))()) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		// class 1 + 3 + 4: the effect slice, the escaping traversal closure and 11 run allocations
		assertAllocsAtMost(t, 14, func() { hotUse(iooption.TraverseArray(kStatic)(hotInput)()) })
	})
}
