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

package readerioeither_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.
//
// Floors other than 0 are only asserted for the parallel operations and are
// documented by class:
//   1 the result value itself (slice)
//   2 a user callback that allocates by itself
//   3 a closure that genuinely escapes (returned from a call that is not inlined)
//   4 concurrency state that must live on the heap
//
// A ReaderIOEither is a func(R) func() Either[E, A]. When it is built once
// and called through a variable captured by the measured closure (the Exec
// guards) every stage returns its IO from a call that is not inlined, so the
// IO escapes (class 3, one allocation per stage). The hot benchmarks call
// m(1)() on a local value and inline all of it; that is not reproducible
// through testing.AllocsPerRun, so the sequential Exec operations are not
// guarded here.

import (
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/readerio"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
	"github.com/stretchr/testify/assert"
)

// The helpers below do not allocate by themselves (they return top level
// functions or package level values), so that the guards only count what the
// library allocates. Note that a package level ReaderIOEither built with Of
// would allocate its IO every time it is applied to an environment.
var (
	allocIOE    = ioeither.Of[error](2)
	allocEither = either.Right[error](2)
)

func allocTwo(int) ioeither.IOEither[error, int] { return allocIOE }

func allocIO() int { return 1 }

func allocIOErr() error { return errBench }

func allocReader(r int) int { return r + 1 }

func allocReaderIO(int) io.IO[int] { return allocIO }

func allocReaderIOErr(int) io.IO[error] { return allocIOErr }

func allocReaderEither(int) either.Either[error, int] { return allocEither }

func allocKStatic(int) RIOE.ReaderIOEither[int, error, int] { return allocTwo }

func allocKState(hotState) RIOE.ReaderIOEither[int, error, int] { return allocTwo }

func allocStateX(s hotState) int { return s.X * 2 }

func allocEitherK(a int) either.Either[error, int] { return either.Right[error](a) }

func allocOptionK(a int) option.Option[int] { return option.Some(a) }

func allocOnNone() error { return errBench }

func allocIOK(int) io.IO[int] { return allocIO }

func allocIOEitherK(int) ioeither.IOEither[error, int] { return allocIOE }

func allocReaderK(int) func(int) int { return allocReader }

func allocReaderIOK(int) readerio.ReaderIO[int, int] { return allocReaderIO }

func allocReaderEitherK(int) func(int) either.Either[error, int] { return allocReaderEither }

func allocRecover(error) RIOE.ReaderIOEither[int, error, int] { return allocTwo }

func allocOnLeft(error) readerio.ReaderIO[int, int] { return allocReaderIO }

func allocOnRight(int) readerio.ReaderIO[int, int] { return allocReaderIO }

func allocOrLeft(error) readerio.ReaderIO[int, error] { return allocReaderIOErr }

func allocLazyAlt() RIOE.ReaderIOEither[int, error, int] { return allocTwo }

func allocIdErr(e error) error { return e }

func allocBracketRelease(int, either.Either[error, int]) RIOE.ReaderIOEither[int, error, int] {
	return allocTwo
}

func allocRelease(int) RIOE.ReaderIOEither[int, error, int] { return allocTwo }

func allocsPerRun(t *testing.T, f func()) float64 {
	t.Helper()
	if testing.CoverMode() != "" {
		// coverage counters change inlining and therefore escape analysis
		t.Skip("allocation guards do not apply to coverage builds")
	}
	return testing.AllocsPerRun(100, f)
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Ap", func(t *testing.T) {
		m := RIOE.Ap[int](RIOE.Of[int, error](1))(RIOE.Of[int, error](hotInc))
		// class 4: the result slot and the goroutine closure of parallel.Run;
		// class 3: the IO of Ap and the IOs of both Of
		assert.LessOrEqual(t, allocsPerRun(t, func() { hotUse(m(1)()) }), 5.0)
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := RIOE.TraverseArray(hotK)(hotInput)
		// class 4: the shared state and the one method value all goroutines start from (2);
		// class 1: the result slice and the slice of element IOs (2);
		// class 3: the IO of the traversal and the IO of every element (11)
		assert.LessOrEqual(t, allocsPerRun(t, func() { hotUse(m(1)()) }), 15.0)
	})
}

func TestAllocs_Build(t *testing.T) {
	n := 0
	t.Run("Constructors", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			hotUse(RIOE.Of[int, error](n)(1)())
			hotUse(RIOE.Right[int, error](n)(1)())
			hotUse(RIOE.Left[int, int](errBench)(1)())
			hotUse(RIOE.FromEither[int](either.Right[error](n))(1)())
			hotUse(RIOE.FromIO[int, error](allocIO)(1)())
			hotUse(RIOE.FromIOEither[int](allocIOE)(1)())
			hotUse(RIOE.FromReader[error](allocReader)(1)())
			hotUse(RIOE.Ask[int, error]()(1)())
			hotUse(RIOE.Asks[error](allocReader)(1)())
		}))
	})
	t.Run("FromOption", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			hotUse(RIOE.FromOption[int, int](allocOnNone)(option.Some(n))(1)())
		}))
	})
	t.Run("Map", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() { n++; hotUse(RIOE.Map[int, error](hotInc)(RIOE.Of[int, error](n))(1)()) }))
	})
	t.Run("MapTo", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() { n++; hotUse(RIOE.MapTo[int, error, int](2)(RIOE.Of[int, error](n))(1)()) }))
	})
	t.Run("MapLeft", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			hotUse(RIOE.MapLeft[int, int](allocIdErr)(RIOE.Left[int, int](errBench))(1)())
		}))
	})
	t.Run("BiMap", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() { n++; hotUse(RIOE.BiMap[int](allocIdErr, hotInc)(RIOE.Of[int, error](n))(1)()) }))
	})
	t.Run("Chain", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() { n++; hotUse(RIOE.Chain(hotK)(RIOE.Of[int, error](n))(1)()) }))
	})
	t.Run("ChainFirst", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() { n++; hotUse(RIOE.ChainFirst(hotK)(RIOE.Of[int, error](n))(1)()) }))
	})
	t.Run("Flatten", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			hotUse(RIOE.Flatten(RIOE.Of[int, error](RIOE.ReaderIOEither[int, error, int](allocTwo)))(1)())
			hotUse(RIOE.FlattenIO(RIOE.Of[int, error](io.IO[int](allocIO)))(1)())
			hotUse(RIOE.FlattenIOEither(RIOE.Of[int, error](allocIOE))(1)())
		}))
	})
	t.Run("ChainKinds", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			hotUse(RIOE.ChainEitherK[int](allocEitherK)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.ChainFirstEitherK[int](allocEitherK)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.ChainOptionK[int, int, int](allocOnNone)(allocOptionK)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.ChainIOK[int, error](allocIOK)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.ChainFirstIOK[int, error](allocIOK)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.ChainIOEitherK[int](allocIOEitherK)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.ChainFirstIOEitherK[int](allocIOEitherK)(RIOE.Of[int, error](n))(1)())
		}))
	})
	t.Run("ChainReaderKinds", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			hotUse(RIOE.ChainReaderK[error](allocReaderK)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.ChainFirstReaderK[error](allocReaderK)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.ChainReaderIOK[error](allocReaderIOK)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.ChainFirstReaderIOK[error](allocReaderIOK)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.ChainReaderEitherK[error](allocReaderEitherK)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.ChainFirstReaderEitherK[error](allocReaderEitherK)(RIOE.Of[int, error](n))(1)())
		}))
	})
	t.Run("Left handling", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			hotUse(RIOE.Fold(allocOnLeft, allocOnRight)(RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.GetOrElse(allocOnLeft)(RIOE.Left[int, int](errBench))(1)())
			hotUse(RIOE.OrLeft[int](allocOrLeft)(RIOE.Left[int, int](errBench))(1)())
			hotUse(RIOE.OrElse(allocRecover)(RIOE.Left[int, int](errBench))(1)())
			hotUse(RIOE.ChainLeft(allocRecover)(RIOE.Left[int, int](errBench))(1)())
			hotUse(RIOE.ChainFirstLeft[int](allocRecover)(RIOE.Left[int, int](errBench))(1)())
			hotUse(RIOE.Alt(allocLazyAlt)(RIOE.Left[int, int](errBench))(1)())
			hotUse(RIOE.Swap(RIOE.Of[int, error](n))(1)())
		}))
	})
	t.Run("Flap", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() { n++; hotUse(RIOE.Flap[int, error, int](n)(RIOE.Of[int, error](hotInc))(1)()) }))
	})
	t.Run("ApSeq", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			hotUse(RIOE.MonadApSeq(RIOE.Of[int, error](hotInc), RIOE.Of[int, error](n))(1)())
			hotUse(RIOE.MonadApSeq(RIOE.Of[int, error](hotInc), allocTwo)(1)())
		}))
	})
	t.Run("Ap", func(t *testing.T) {
		// class 4: the result slot and the goroutine closure of parallel.Run;
		// class 3: Of(n) and its IO escape to the goroutine
		assert.LessOrEqual(t, allocsPerRun(t, func() {
			n++
			hotUse(RIOE.Ap[int](RIOE.Of[int, error](n))(RIOE.Of[int, error](hotInc))(1)())
		}), 4.0)
		// class 4 only: the result slot and the goroutine closure of parallel.Run
		assert.LessOrEqual(t, allocsPerRun(t, func() {
			hotUse(RIOE.Ap[int](allocTwo)(RIOE.Of[int, error](hotInc))(1)())
		}), 2.0)
	})
	t.Run("ApS", func(t *testing.T) {
		// class 4: the result slot and the goroutine closure of parallel.Run
		assert.LessOrEqual(t, allocsPerRun(t, func() {
			hotUse(RIOE.ApS(hotSetX, allocTwo)(RIOE.Of[int, error](hotState{}))(1)())
		}), 2.0)
	})
	t.Run("DoBindLet", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			hotUse(F.Pipe2(
				RIOE.Do[int, error](hotState{}),
				RIOE.Bind(hotSetX, allocKState),
				RIOE.Let[int, error](hotSetY, allocStateX),
			)(1)())
		}))
	})
	t.Run("Bracket", func(t *testing.T) {
		// shared implementation: allocates by design`r`n		assert.Equal(t, 33.0, allocsPerRun(t, func() { n++; hotUse(RIOE.Bracket(RIOE.Of[int, error](n), hotK, allocBracketRelease)(1)()) }))
	})
	t.Run("WithResource", func(t *testing.T) {
		assert.Equal(t, 15.0, allocsPerRun(t, func() { hotUse(RIOE.WithResource[int](allocTwo, allocRelease)(allocKStatic)(1)()) }))
	})
	t.Run("Delay", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() { n++; hotUse(RIOE.Delay[int, error, int](0)(RIOE.Of[int, error](n))(1)()) }))
	})
	t.Run("TraverseArray", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() { hotUse(RIOE.TraverseArray(hotK)([]int(nil))(1)()) }))
		// class 4: the shared state and the one method value all goroutines start from (2);
		// class 1: the result slice, the slice of element readers and the slice of element IOs (3);
		// class 2: hotK returns a reader capturing its argument (10);
		// class 3: the IO of every element escapes to its goroutine (10)
		assert.LessOrEqual(t, allocsPerRun(t, func() { hotUse(RIOE.TraverseArray(hotK)(hotInput)(1)()) }), 25.0)
	})
}
