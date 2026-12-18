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

package ioeither_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.
//
// Floors other than 0 are documented by class:
//   1 the result value itself (slice or map)
//   2 a user callback that allocates by itself
//   3 a non-static closure captured by a curried operator escapes
//   4 concurrency or once state that must live on the heap

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	ioeither "github.com/IBM/fp-go/v2/ioeither"
)

// kStatic is a Kleisli arrow that does not allocate by itself, so that the
// guards below only count what the library allocates.
var hotTwo = ioeither.Of[error](2)

func kStatic(int) ioeither.IOEither[error, int] { return hotTwo }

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

func TestAllocs_Exec(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		m := ioeither.Map[error](hotInc)(ioeither.Of[error](1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := ioeither.Chain(kStatic)(ioeither.Of[error](1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := ioeither.ChainFirst(kStatic)(ioeither.Of[error](1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(ioeither.Of[error](1), ioeither.Map[error](hotInc), ioeither.Chain(kStatic), ioeither.Map[error](hotInc), ioeither.Chain(kStatic))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("LeftPipeline", func(t *testing.T) {
		m := F.Pipe4(ioeither.Left[int](errBench), ioeither.Map[error](hotInc), ioeither.Chain(kStatic), ioeither.Map[error](hotInc), ioeither.Chain(kStatic))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			ioeither.Do[error](hotState{}),
			ioeither.Bind(hotSetX, func(hotState) ioeither.IOEither[error, int] { return hotTwo }),
			ioeither.Let[error](hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2: hotSetX and hotSetY each return a closure capturing their argument
		assertAllocs(t, 2, func() { hotUse(m()) })
	})
	t.Run("ApSeq", func(t *testing.T) {
		m := ioeither.ApSeq[int](ioeither.Of[error](1))(ioeither.Of[error](hotInc))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := ioeither.Ap[int](ioeither.Of[error](1))(ioeither.Of[error](hotInc))
		// class 4: the shared parallel state and the goroutine closure
		assertAllocs(t, 2, func() { hotUse(m()) })
	})
	t.Run("TraverseArraySeq", func(t *testing.T) {
		m := ioeither.TraverseArraySeq(kStatic)(hotInput)
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(m()) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := ioeither.TraverseArray(kStatic)(hotInput)
		// class 1 + 4: result slice, shared state and the one method value all goroutines start from
		assertAllocs(t, 3, func() { hotUse(m()) })
	})
	t.Run("TraverseRecordSeq", func(t *testing.T) {
		m := ioeither.TraverseRecordSeq[string](kStatic)(hotRecord)
		// class 1: the result map (header and one group)
		assertAllocs(t, 2, func() { hotUse(m()) })
	})
	t.Run("TailRec", func(t *testing.T) {
		m := ioeither.TailRec(hotCountdown)(10)
		// class 2: hotCountdown allocates one IOEither per step
		assertAllocs(t, 10, func() { hotUse(m()) })
	})
	t.Run("Memoize", func(t *testing.T) {
		m := ioeither.Memoize(ioeither.Of[error](1))
		m()
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
}

func TestAllocs_Build(t *testing.T) {
	n := 0
	t.Run("Constructors", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			n++
			hotUse(ioeither.Of[error](n)())
			hotUse(ioeither.Right[error](n)())
			hotUse(ioeither.Left[int](errBench)())
			hotUse(ioeither.FromIO[error](io.Of(n))())
			hotUse(ioeither.TryCatchError(hotTry)())
		})
	})
	t.Run("FromOption", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(ioeither.FromOption[int](hotOnNone)(hotOptionK(n))()) })
	})
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(ioeither.Map[error](hotInc)(ioeither.Of[error](n))()) })
	})
	t.Run("MapTo", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(ioeither.MapTo[error, int](2)(ioeither.Of[error](n))()) })
	})
	t.Run("MapLeft", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(ioeither.MapLeft[int](hotIdErr)(ioeither.Left[int](errBench))()) })
	})
	t.Run("BiMap", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(ioeither.BiMap(hotIdErr, hotInc)(ioeither.Of[error](n))()) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(ioeither.Chain(hotK)(ioeither.Of[error](n))()) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(ioeither.ChainFirst(hotK)(ioeither.Of[error](n))()) })
	})
	t.Run("ChainTo", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(ioeither.ChainTo[int](hotTwo)(ioeither.Of[error](n))()) })
		// class 3: the non-static fb captured by the curried operator escapes
		assertAllocs(t, 1, func() { n++; hotUse(ioeither.ChainTo[int](ioeither.Of[error](n))(ioeither.Of[error](n))()) })
	})
	t.Run("Flatten", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(ioeither.Flatten(ioeither.Of[error](hotTwo))()) })
	})
	t.Run("ChainKinds", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			n++
			hotUse(ioeither.ChainEitherK(hotEitherK)(ioeither.Of[error](n))())
			hotUse(ioeither.ChainIOK[error](hotIOK)(ioeither.Of[error](n))())
			hotUse(ioeither.ChainOptionK[int, int](hotOnNone)(hotOptionK)(ioeither.Of[error](n))())
			hotUse(ioeither.ChainFirstEitherK(hotEitherK)(ioeither.Of[error](n))())
			hotUse(ioeither.ChainFirstIOK[error](hotIOK)(ioeither.Of[error](n))())
		})
	})
	t.Run("Left handling", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			n++
			hotUse(ioeither.Fold(hotOnLeft, io.Of[int])(ioeither.Of[error](n))())
			hotUse(ioeither.GetOrElse(hotOnLeft)(ioeither.Left[int](errBench))())
			hotUse(ioeither.OrElse(hotRecover)(ioeither.Left[int](errBench))())
			hotUse(ioeither.ChainLeft(hotRecover)(ioeither.Left[int](errBench))())
			hotUse(ioeither.ChainFirstLeft[int](hotRecover)(ioeither.Left[int](errBench))())
			hotUse(ioeither.Alt(hotLazyAlt)(ioeither.Left[int](errBench))())
			hotUse(ioeither.Swap(ioeither.Of[error](n))())
			hotUse(ioeither.ToIOOption(ioeither.Of[error](n))())
		})
	})
	t.Run("Flap", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(ioeither.Flap[error, int](n)(ioeither.Of[error](hotInc))()) })
	})
	t.Run("ApSeq", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(ioeither.MonadApSeq(ioeither.Of[error](hotInc), ioeither.Of[error](n))()) })
		assertAllocs(t, 0, func() { hotUse(ioeither.ApSeq[int](hotTwo)(ioeither.Of[error](hotInc))()) })
	})
	t.Run("Ap", func(t *testing.T) {
		// class 4: parallel state, goroutine closure and the escaping operand
		assertAllocs(t, 3, func() { n++; hotUse(ioeither.Ap[int](ioeither.Of[error](n))(ioeither.Of[error](hotInc))()) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe2(
				ioeither.Do[error](hotState{}),
				ioeither.Bind(hotSetX, kStaticState),
				ioeither.Let[error](hotSetY, hotStateX),
			)())
		})
	})
	t.Run("Bracket", func(t *testing.T) {
		// shared internal/bracket implementation: allocates by design`r`n		assertAllocs(t, 13, func() { n++; hotUse(ioeither.Bracket(ioeither.Of[error](n), hotK, hotBracketRelease)()) })
	})
	t.Run("WithResource", func(t *testing.T) {
		// shared implementation: allocates by design`r`n		assertAllocs(t, 15, func() { hotUse(ioeither.WithResource[int](hotTwo, hotRelease)(hotK)()) })
		// class 3: the non-static onCreate captured by the curried operator escapes
		assertAllocs(t, 16, func() { n++; hotUse(ioeither.WithResource[int](ioeither.Of[error](n), hotRelease)(hotK)()) })
	})
	t.Run("Memoize", func(t *testing.T) {
		// class 4: the sync.Once and its result live on the heap
		assertAllocs(t, 1, func() { n++; hotUse(ioeither.Memoize(ioeither.Of[error](n))()) })
	})
	t.Run("Delay", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(ioeither.Delay[error, int](0)(ioeither.Of[error](n))()) })
	})
}

func kStaticState(hotState) ioeither.IOEither[error, int] { return hotTwo }

func hotStateX(s hotState) int { return s.X * 2 }
