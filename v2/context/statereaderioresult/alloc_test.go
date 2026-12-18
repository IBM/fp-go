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

package statereaderioresult_test

// Allocation guards for the hot paths. The race detector and coverage
// instrumentation change allocation behaviour, so these only run without
// either.

import (
	"testing"

	SRIOR "github.com/IBM/fp-go/v2/context/statereaderioresult"
	F "github.com/IBM/fp-go/v2/function"
)

// A StateReaderIOResult is a func(S) func(context.Context) func() Result[Pair[S, A]].
// When the value is opaque to the caller (built once and called through a
// variable captured by the measured closure, as in the Exec guards below)
// every stage returns its reader and its IO from calls that are not inlined,
// so these escape: up to two allocations per stage applied (class 3). The hot
// benchmarks call m(0)(ctx)() on a local value and inline all of it. The
// floors are the same as those of statereaderioeither: the cancellation
// checks that Chain, Ap, Bind, ApS and the error-channel operations add do
// not allocate.

// allocTwo and friends do not allocate by themselves, so that the guards
// below only count what the library allocates. Left builds its shared reader
// and IO when it is constructed (3 allocations, as in statereaderioeither), so
// the Build guards of the error-channel operations use the static allocLeft.
var (
	allocTwo  = SRIOR.Of[int](2)
	allocLeft = SRIOR.Left[int, int](errBench)
)

func kStatic(int) SRIOR.StateReaderIOResult[int, int] { return allocTwo }

func kStaticAcc(hotState) SRIOR.StateReaderIOResult[int, int] { return allocTwo }

func kStaticErr(error) SRIOR.StateReaderIOResult[int, int] { return allocTwo }

// kOfErr builds its result inline, like hotK, for the Build guards
func kOfErr(error) SRIOR.StateReaderIOResult[int, int] { return SRIOR.Of[int](2) }

func allocWrap(e error) error { return e }

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if testing.CoverMode() != "" {
		t.Skip("coverage instrumentation allocates")
	}
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		m := SRIOR.Of[int](1)
		// class 3: the reader and the IO of Of
		assertAllocs(t, 2, func() { hotUse(m(0)(benchCtx)()) })
	})
	t.Run("Left", func(t *testing.T) {
		m := SRIOR.Left[int, int](errBench)
		assertAllocs(t, 0, func() { hotUse(m(0)(benchCtx)()) })
	})
	t.Run("Map", func(t *testing.T) {
		m := SRIOR.Map[int](hotInc)(SRIOR.Of[int](1))
		// class 3: the readers and IOs of Map and Of
		assertAllocs(t, 4, func() { hotUse(m(0)(benchCtx)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := SRIOR.Chain(kStatic)(SRIOR.Of[int](1))
		// class 3: the readers and IOs of Chain, Of and of the value returned by kStatic
		assertAllocs(t, 6, func() { hotUse(m(0)(benchCtx)()) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := SRIOR.Ap[int](SRIOR.Of[int](1))(SRIOR.Of[int](hotInc))
		// class 3: the readers and IOs of Ap and of both Of
		assertAllocs(t, 6, func() { hotUse(m(0)(benchCtx)()) })
	})
	t.Run("Left_Pipeline", func(t *testing.T) {
		m := F.Pipe4(
			SRIOR.Left[int, int](errBench),
			SRIOR.Map[int](hotInc),
			SRIOR.Chain(kStatic),
			SRIOR.Map[int](hotInc),
			SRIOR.Chain(kStatic),
		)
		// class 3: the readers and IOs of the 4 stages after Left
		assertAllocs(t, 8, func() { hotUse(m(0)(benchCtx)()) })
	})
	t.Run("ChainLeft", func(t *testing.T) {
		m := SRIOR.ChainLeft(kStaticErr)(SRIOR.Left[int, int](errBench))
		// class 3: the readers and IOs of ChainLeft and of the value returned by kStaticErr
		assertAllocs(t, 4, func() { hotUse(m(0)(benchCtx)()) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			SRIOR.Do[int](hotState{}),
			SRIOR.Bind(hotSetX, kStaticAcc),
			SRIOR.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2: hotSetX and hotSetY each return a closure capturing their argument;
		// class 3: the readers and IOs of Let, Bind, Do and of the value returned by kStaticAcc
		assertAllocs(t, 10, func() { hotUse(m(0)(benchCtx)()) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(SRIOR.Of[int](1)(0)(benchCtx)()) })
	})
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(SRIOR.Map[int](hotInc)(SRIOR.Of[int](1))(0)(benchCtx)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(SRIOR.Chain(hotK)(SRIOR.Of[int](1))(0)(benchCtx)()) })
	})
	t.Run("MonadChain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(SRIOR.MonadChain(SRIOR.Of[int](1), hotK)(0)(benchCtx)()) })
	})
	t.Run("Ap", func(t *testing.T) {
		// class 3: the value Of(1) can only be applied to the state produced by
		// the IO of the function, so it is captured by that IO and escapes with it
		assertAllocs(t, 1, func() {
			hotUse(SRIOR.Ap[int](SRIOR.Of[int](1))(SRIOR.Of[int](hotInc))(0)(benchCtx)())
		})
	})
	t.Run("ChainLeft", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(SRIOR.ChainLeft(kOfErr)(allocLeft)(0)(benchCtx)())
		})
	})
	t.Run("ChainFirstLeft", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(SRIOR.ChainFirstLeft[int](kOfErr)(allocLeft)(0)(benchCtx)())
		})
	})
	t.Run("MapLeft", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(SRIOR.MapLeft[int, int](allocWrap)(allocLeft)(0)(benchCtx)())
		})
	})
	t.Run("DoBindLet", func(t *testing.T) {
		// class 2: hotSetX and hotSetY each return a closure capturing their argument;
		// Let is statereaderioeither.Let, derived through functor.Let (one closure)
		assertAllocs(t, 3, func() {
			hotUse(F.Pipe2(
				SRIOR.Do[int](hotState{}),
				SRIOR.Bind(hotSetX, kStaticAcc),
				SRIOR.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
			)(0)(benchCtx)())
		})
	})
	t.Run("ApS", func(t *testing.T) {
		// class 2: hotSetX returns a closure capturing its argument
		assertAllocs(t, 1, func() {
			hotUse(SRIOR.ApS(hotSetX, SRIOR.Of[int](2))(SRIOR.Do[int](hotState{}))(0)(benchCtx)())
		})
	})
	t.Run("Pipeline", func(t *testing.T) {
		// class 3: the inliner does not inline a closure into another instance of
		// itself, so the reader and the IO of the 2 innermost stages (Of and the
		// first Map) escape
		assertAllocs(t, 4, func() {
			hotUse(F.Pipe4(
				SRIOR.Of[int](1),
				SRIOR.Map[int](hotInc),
				SRIOR.Chain(hotK),
				SRIOR.Map[int](hotInc),
				SRIOR.Chain(hotK),
			)(0)(benchCtx)())
		})
	})
}
