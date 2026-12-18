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

package statereaderioeither_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/readerioeither"
	SRIOE "github.com/IBM/fp-go/v2/statereaderioeither"
)

// A StateReaderIOEither is a func(S) func(R) func() Either[E, Pair[S, A]].
// When the value is opaque to the caller (built once and called through a
// variable captured by the measured closure, as in the Exec guards below)
// every stage returns its reader and its IO from calls that are not inlined,
// so these escape: up to two allocations per stage applied (class 3). The hot
// benchmarks call m(0)(1)() on a local value and inline all of it.

// kStatic and friends do not allocate by themselves, so that the guards
// below only count what the library allocates.
var (
	allocTwo = SRIOE.Of[int, int, error](2)
	// a static reader: readerioeither.Of builds its IO per application
	allocRIOE   = readerioeither.FromIOEither[int](allocIOE)
	allocIOE    = ioeither.Of[error](2)
	allocEither = either.Right[error](2)
)

func kStatic(int) SRIOE.StateReaderIOEither[int, int, error, int] { return allocTwo }

func kStaticAcc(hotState) SRIOE.StateReaderIOEither[int, int, error, int] { return allocTwo }

func kEither(int) either.Either[error, int] { return allocEither }

func kIOE(int) ioeither.IOEither[error, int] { return allocIOE }

func kRIOE(int) readerioeither.ReaderIOEither[int, error, int] { return allocRIOE }

func kIO(int) func() int { return allocIO }

func allocIO() int { return 1 }

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		m := SRIOE.Of[int, int, error](1)
		// class 3: the reader and the IO of Of
		assertAllocs(t, 2, func() { hotUse(m(0)(1)()) })
	})
	t.Run("Left", func(t *testing.T) {
		m := SRIOE.Left[int, int, int](errBench)
		assertAllocs(t, 0, func() { hotUse(m(0)(1)()) })
	})
	t.Run("Map", func(t *testing.T) {
		m := SRIOE.Map[int, int, error](hotInc)(SRIOE.Of[int, int, error](1))
		// class 3: the readers and IOs of Map and Of
		assertAllocs(t, 4, func() { hotUse(m(0)(1)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := SRIOE.Chain(kStatic)(SRIOE.Of[int, int, error](1))
		// class 3: the readers and IOs of Chain, Of and of the value returned by kStatic
		assertAllocs(t, 6, func() { hotUse(m(0)(1)()) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := SRIOE.Ap[int](SRIOE.Of[int, int, error](1))(SRIOE.Of[int, int, error](hotInc))
		// class 3: the readers and IOs of Ap and of both Of
		assertAllocs(t, 6, func() { hotUse(m(0)(1)()) })
	})
	t.Run("Left_Pipeline", func(t *testing.T) {
		m := F.Pipe4(
			SRIOE.Left[int, int, int](errBench),
			SRIOE.Map[int, int, error](hotInc),
			SRIOE.Chain(kStatic),
			SRIOE.Map[int, int, error](hotInc),
			SRIOE.Chain(kStatic),
		)
		// class 3: the readers and IOs of the 4 stages after Left
		assertAllocs(t, 8, func() { hotUse(m(0)(1)()) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			SRIOE.Do[int, int, error](hotState{}),
			SRIOE.Bind(hotSetX, kStaticAcc),
			SRIOE.Let[int, int, error](hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2: hotSetX and hotSetY each return a closure capturing their argument;
		// class 3: the readers and IOs of Let, Bind, Do and of the value returned by kStaticAcc
		assertAllocs(t, 10, func() { hotUse(m(0)(1)()) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(SRIOE.Of[int, int, error](1)(0)(1)()) })
	})
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(SRIOE.Map[int, int, error](hotInc)(SRIOE.Of[int, int, error](1))(0)(1)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(SRIOE.Chain(hotK)(SRIOE.Of[int, int, error](1))(0)(1)()) })
	})
	t.Run("Ap", func(t *testing.T) {
		// class 3: the value Of(1) can only be applied to the state produced by
		// the IO of the function, so it is captured by that IO and escapes with it
		assertAllocs(t, 1, func() {
			hotUse(SRIOE.Ap[int](SRIOE.Of[int, int, error](1))(SRIOE.Of[int, int, error](hotInc))(0)(1)())
		})
	})
	t.Run("ChainEitherK", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(SRIOE.ChainEitherK[int, int](kEither)(SRIOE.Of[int, int, error](1))(0)(1)())
		})
	})
	t.Run("ChainIOK", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(SRIOE.ChainIOK[int, int, error](kIO)(SRIOE.Of[int, int, error](1))(0)(1)())
		})
	})
	t.Run("ChainIOEitherK", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(SRIOE.ChainIOEitherK[int, int](kIOE)(SRIOE.Of[int, int, error](1))(0)(1)())
		})
	})
	t.Run("ChainReaderIOEitherK", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(SRIOE.ChainReaderIOEitherK[int](kRIOE)(SRIOE.Of[int, int, error](1))(0)(1)())
		})
	})
	t.Run("FromIO", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(SRIOE.FromIO[int, int, error](allocIO)(0)(1)()) })
	})
	t.Run("FromIOEither", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(SRIOE.FromIOEither[int, int](allocIOE)(0)(1)()) })
	})
	t.Run("FromReaderIOEither", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(SRIOE.FromReaderIOEither[int](allocRIOE)(0)(1)()) })
	})
	t.Run("FromEither", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(SRIOE.FromEither[int, int](allocEither)(0)(1)()) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		// class 2: hotSetX and hotSetY each return a closure capturing their argument
		assertAllocs(t, 2, func() {
			hotUse(F.Pipe2(
				SRIOE.Do[int, int, error](hotState{}),
				SRIOE.Bind(hotSetX, kStaticAcc),
				SRIOE.Let[int, int, error](hotSetY, func(s hotState) int { return s.X * 2 }),
			)(0)(1)())
		})
	})
	t.Run("Pipeline", func(t *testing.T) {
		// class 3: the inliner does not inline a closure into another instance of
		// itself, so the reader and the IO of the 2 innermost stages (Of and the
		// first Map) escape
		assertAllocs(t, 4, func() {
			hotUse(F.Pipe4(
				SRIOE.Of[int, int, error](1),
				SRIOE.Map[int, int, error](hotInc),
				SRIOE.Chain(hotK),
				SRIOE.Map[int, int, error](hotInc),
				SRIOE.Chain(hotK),
			)(0)(1)())
		})
	})
}
