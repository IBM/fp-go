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

package readerreaderioeither_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.
//
// Floors other than 0 are documented by class:
//   1 the result value itself (slice or map)
//   2 a user callback that allocates by itself
//   3 a non-static closure that escapes
//   4 concurrency state that must live on the heap
//
// A ReaderReaderIOEither is a func(R) func(C) func() Either[E, A]. When the
// value is opaque to the caller (built once and called through a variable
// captured by the measured closure, as in the Exec guards below) every stage
// returns its inner reader and its IO from calls that are not inlined, so
// these escape: two allocations per stage applied (class 3). The hot
// benchmarks call m(1)(1)() on a local value and inline all of it.

import (
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/readerioeither"
	RRIOE "github.com/IBM/fp-go/v2/readerreaderioeither"
	"github.com/stretchr/testify/assert"
)

// allocTwo and friends are static functions, so that calling them does not
// allocate and the guards below only count what the library allocates.
var (
	allocTwo    RRIOE.ReaderReaderIOEither[int, int, error, int] = allocTwoR
	allocEither                                                  = either.Right[error](2)
)

func allocTwoR(int) readerioeither.ReaderIOEither[int, error, int] { return allocTwoC }

func allocTwoC(int) ioeither.IOEither[error, int] { return allocTwoIO }

func allocTwoIO() either.Either[error, int] { return allocEither }

func kStatic(int) RRIOE.ReaderReaderIOEither[int, int, error, int] { return allocTwo }

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if testing.CoverMode() != "" {
		// coverage counters change inlining and therefore escape analysis
		t.Skip("allocation guards do not apply to coverage builds")
	}
	assert.Equal(t, want, testing.AllocsPerRun(100, f))
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		m := RRIOE.Of[int, int, error](1)
		// class 3: the inner reader and the IO of Of
		assertAllocs(t, 2, func() { hotUse(m(1)(1)()) })
	})
	t.Run("Left", func(t *testing.T) {
		m := RRIOE.Left[int, int, int](errBench)
		// class 3: the inner reader and the IO of Left
		assertAllocs(t, 2, func() { hotUse(m(1)(1)()) })
	})
	t.Run("Map", func(t *testing.T) {
		m := RRIOE.Map[int, int, error](hotInc)(RRIOE.Of[int, int, error](1))
		// class 3: the inner readers and IOs of Map and Of
		assertAllocs(t, 4, func() { hotUse(m(1)(1)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := RRIOE.Chain(kStatic)(RRIOE.Of[int, int, error](1))
		// class 3: the inner readers and IOs of Chain and Of
		assertAllocs(t, 4, func() { hotUse(m(1)(1)()) })
	})
	t.Run("ApSeq", func(t *testing.T) {
		m := RRIOE.MonadApSeq(RRIOE.Of[int, int, error](hotInc), RRIOE.Of[int, int, error](1))
		// class 3: the inner readers and IOs of ApSeq and of both Of
		assertAllocs(t, 6, func() { hotUse(m(1)(1)()) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := RRIOE.Ap[int](RRIOE.Of[int, int, error](1))(RRIOE.Of[int, int, error](hotInc))
		// class 3: the inner readers and IOs of Ap and of both Of;
		// class 4: the shared parallel state and the goroutine closure
		assertAllocs(t, 8, func() { hotUse(m(1)(1)()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(
			RRIOE.Of[int, int, error](1),
			RRIOE.Map[int, int, error](hotInc),
			RRIOE.Chain(kStatic),
			RRIOE.Map[int, int, error](hotInc),
			RRIOE.Chain(kStatic),
		)
		// class 3: the inner readers and IOs of the 5 stages
		assertAllocs(t, 10, func() { hotUse(m(1)(1)()) })
	})
	t.Run("Left_Pipeline", func(t *testing.T) {
		m := F.Pipe4(
			RRIOE.Left[int, int, int](errBench),
			RRIOE.Map[int, int, error](hotInc),
			RRIOE.Chain(kStatic),
			RRIOE.Map[int, int, error](hotInc),
			RRIOE.Chain(kStatic),
		)
		// class 3: the inner readers and IOs of the 5 stages
		assertAllocs(t, 10, func() { hotUse(m(1)(1)()) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := RRIOE.TraverseArray(kStatic)(hotInput)
		// class 3: the inner reader and the IO of the traversal;
		// class 1 + 4: the element reader and IO slices, the result slice, the shared
		// parallel state and the one method value all goroutines start from
		assertAllocs(t, 7, func() { hotUse(m(1)(1)()) })
	})
	t.Run("TailRec", func(t *testing.T) {
		m := RRIOE.TailRec(hotCountdown)(10)
		// class 3: the inner reader and the IO of TailRec;
		// class 2: hotCountdown builds a fresh Of (two readers and an IO) per step
		assertAllocs(t, 35, func() { hotUse(m(1)(1)()) })
	})
}

func TestAllocs_Build(t *testing.T) {
	n := 0
	t.Run("Constructors", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			n++
			hotUse(RRIOE.Of[int, int, error](n)(1)(1)())
			hotUse(RRIOE.Right[int, int, error](n)(1)(1)())
			hotUse(RRIOE.Left[int, int, int](errBench)(1)(1)())
		})
	})
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(RRIOE.Map[int, int, error](hotInc)(RRIOE.Of[int, int, error](n))(1)(1)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(RRIOE.Chain(hotK)(RRIOE.Of[int, int, error](n))(1)(1)()) })
	})
	t.Run("ApSeq", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			n++
			hotUse(RRIOE.MonadApSeq(RRIOE.Of[int, int, error](hotInc), RRIOE.Of[int, int, error](n))(1)(1)())
		})
	})
	t.Run("Ap", func(t *testing.T) {
		// class 4: the shared parallel state, the goroutine closure and the
		// reader and IO of the operand that escape into the goroutine
		assertAllocs(t, 4, func() {
			n++
			hotUse(RRIOE.Ap[int](RRIOE.Of[int, int, error](n))(RRIOE.Of[int, int, error](hotInc))(1)(1)())
		})
	})
	t.Run("Pipeline", func(t *testing.T) {
		// class 3: the inliner does not inline a closure into another instance of
		// itself, so the inner reader and the IO of the 2 innermost stages (Of and
		// the first Map) escape
		assertAllocs(t, 4, func() {
			n++
			hotUse(F.Pipe4(
				RRIOE.Of[int, int, error](n),
				RRIOE.Map[int, int, error](hotInc),
				RRIOE.Chain(hotK),
				RRIOE.Map[int, int, error](hotInc),
				RRIOE.Chain(hotK),
			)(1)(1)())
		})
	})
	t.Run("TraverseArray", func(t *testing.T) {
		// class 3: the inner reader and the IO of the traversal;
		// class 1 + 4: the slices of built elements, element readers and IOs, the
		// result slice, the shared parallel state and the one method value all goroutines start from
		assertAllocs(t, 8, func() { hotUse(RRIOE.TraverseArray(kStatic)(hotInput)(1)(1)()) })
	})
}
