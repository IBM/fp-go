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

package readerreaderioresult_test

// Allocation guards for the hot paths. The race detector and coverage
// instrumentation change allocation behaviour, so these only run without
// either.
//
// Floors other than 0 are documented by class:
//   1 the result value itself (slice or map)
//   2 a user callback that allocates by itself
//   3 a non-static closure that escapes
//   4 concurrency state that must live on the heap
//
// A ReaderReaderIOResult is a func(R) func(context.Context) func() Result[A].
// When the value is opaque to the caller (built once and called through a
// variable captured by the measured closure, as in the Exec guards below)
// every stage returns its inner reader and its IO from calls that are not
// inlined, so these escape: two allocations per stage applied (class 3). The
// same holds for the static values returned by kStatic, kStaticAcc and kStep.
// The hot benchmarks call m(1)(ctx)() on a local value and inline all of it.
// Ap, ApS and TraverseArray run their operands in parallel: goroutine
// closures, result slots and the cancellable sub-context are class 4.

import (
	"testing"

	RRIOR "github.com/IBM/fp-go/v2/context/readerreaderioresult"
	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/tailrec"
)

// allocTwo and friends are static values and functions, so that calling them
// does not allocate and the guards below only count what the library
// allocates. allocSteps is the static step table of the TailRec guards.
var (
	allocTwo    = RRIOR.Of[int](2)
	allocIncM   = RRIOR.Of[int](hotInc)
	allocDo     = RRIOR.Do[int](hotState{})
	allocEither = either.Right[error](2)
	allocOption = option.Some(2)
	allocSteps  = func() []RRIOR.ReaderReaderIOResult[int, tailrec.Trampoline[int, int]] {
		steps := make([]RRIOR.ReaderReaderIOResult[int, tailrec.Trampoline[int, int]], 11)
		steps[0] = RRIOR.Of[int](tailrec.Land[int](0))
		for i := 1; i < len(steps); i++ {
			steps[i] = RRIOR.Of[int](tailrec.Bounce[int](i - 1))
		}
		return steps
	}()
)

func kStatic(int) RRIOR.ReaderReaderIOResult[int, int] { return allocTwo }

func kStaticAcc(hotState) RRIOR.ReaderReaderIOResult[int, int] { return allocTwo }

// kOfAcc builds its result inline, like hotK, for the Build guards
func kOfAcc(s hotState) RRIOR.ReaderReaderIOResult[int, int] { return RRIOR.Of[int](s.Y + 1) }

func kEither(int) either.Either[error, int] { return allocEither }

func kIO(int) io.IO[int] { return allocIO }

func kReader(int) reader.Reader[int, int] { return allocReader }

func kOption(int) option.Option[int] { return allocOption }

func kStep(n int) RRIOR.ReaderReaderIOResult[int, tailrec.Trampoline[int, int]] {
	return allocSteps[n]
}

func allocIO() int { return 1 }

func allocReader(r int) int { return r }

func allocOnNone() error { return errBench }

func allocStateX(s hotState) int { return s.X * 2 }

func allocToState(x int) hotState { return hotState{X: x} }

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
		m := RRIOR.Of[int](1)
		// class 3: the inner reader and the IO of Of
		assertAllocs(t, 2, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("Left", func(t *testing.T) {
		m := RRIOR.Left[int, int](errBench)
		// class 3: the inner reader and the IO of Left
		assertAllocs(t, 2, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("Map", func(t *testing.T) {
		m := RRIOR.Map[int](hotInc)(RRIOR.Of[int](1))
		// class 3: the inner readers and IOs of Map and Of
		assertAllocs(t, 4, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := RRIOR.Chain(kStatic)(RRIOR.Of[int](1))
		// class 3: the inner readers and IOs of Chain, Of and of the value returned by kStatic
		assertAllocs(t, 6, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := RRIOR.ChainFirst(kStatic)(RRIOR.Of[int](1))
		// class 3: the inner readers and IOs of ChainFirst, Of and of the value returned by kStatic
		assertAllocs(t, 6, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := RRIOR.Ap[int](RRIOR.Of[int](1))(RRIOR.Of[int](hotInc))
		// class 3: the inner readers and IOs of Ap and of both Of;
		// class 4: the parallel goroutine, its result slot and the sub-context
		assertAllocs(t, 23, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(
			RRIOR.Of[int](1),
			RRIOR.Map[int](hotInc),
			RRIOR.Chain(kStatic),
			RRIOR.Map[int](hotInc),
			RRIOR.Chain(kStatic),
		)
		// class 3: the inner readers and IOs of the 5 stages and of the 2 values
		// returned by kStatic
		assertAllocs(t, 14, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("Left_Pipeline", func(t *testing.T) {
		m := F.Pipe4(
			RRIOR.Left[int, int](errBench),
			RRIOR.Map[int](hotInc),
			RRIOR.Chain(kStatic),
			RRIOR.Map[int](hotInc),
			RRIOR.Chain(kStatic),
		)
		// class 3: the inner readers and IOs of the 5 stages
		assertAllocs(t, 10, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			RRIOR.Do[int](hotState{}),
			RRIOR.Bind(hotSetX, kStaticAcc),
			RRIOR.Let[int](hotSetY, allocStateX),
		)
		// class 2: hotSetX and hotSetY each return a closure capturing their argument;
		// class 3: the inner readers and IOs of Let, Bind, Do and of the value returned by kStaticAcc
		assertAllocs(t, 10, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("Bind", func(t *testing.T) {
		m := RRIOR.Bind(hotSetX, kStaticAcc)(allocDo)
		// class 2: hotSetX returns a closure capturing its argument;
		// class 3: the inner readers and IOs of Bind, Do and of the value returned by kStaticAcc
		assertAllocs(t, 7, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("Let", func(t *testing.T) {
		m := RRIOR.Let[int](hotSetY, allocStateX)(allocDo)
		// class 2: hotSetY returns a closure capturing its argument;
		// class 3: the inner readers and IOs of Let and Do
		assertAllocs(t, 5, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("LetTo", func(t *testing.T) {
		m := RRIOR.LetTo[int](hotSetY, 2)(allocDo)
		// class 3: the inner readers and IOs of LetTo and Do
		assertAllocs(t, 4, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("BindTo", func(t *testing.T) {
		m := RRIOR.BindTo[int](allocToState)(allocTwo)
		// class 3: the inner readers and IOs of BindTo and Of
		assertAllocs(t, 4, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("ApS", func(t *testing.T) {
		m := RRIOR.ApS(hotSetX, allocTwo)(allocDo)
		// class 2: hotSetX returns a closure capturing its argument;
		// class 3: the inner readers and IOs of the Map and Ap stages of ApS, of Do and of the operand;
		// class 4: the parallel goroutine, its result slot and the sub-context
		assertAllocs(t, 27, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("Flap", func(t *testing.T) {
		m := RRIOR.Flap[int, int](1)(allocIncM)
		// class 3: the inner readers and IOs of Flap and Of
		assertAllocs(t, 4, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("ChainEitherK", func(t *testing.T) {
		m := RRIOR.ChainEitherK[int](kEither)(allocTwo)
		// class 3: the inner readers and IOs of ChainEitherK and Of
		assertAllocs(t, 4, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("ChainIOK", func(t *testing.T) {
		m := RRIOR.ChainIOK[int](kIO)(allocTwo)
		// class 3: the inner readers and IOs of ChainIOK and Of
		assertAllocs(t, 4, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("ChainReaderK", func(t *testing.T) {
		m := RRIOR.ChainReaderK(kReader)(allocTwo)
		// class 3: the inner readers and IOs of ChainReaderK and Of
		assertAllocs(t, 4, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("ChainOptionK", func(t *testing.T) {
		m := RRIOR.ChainOptionK[int, int, int](allocOnNone)(kOption)(allocTwo)
		// class 3: the inner readers and IOs of ChainOptionK and Of and the
		// either.FromOption closure
		assertAllocs(t, 5, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := RRIOR.TraverseArray(kStatic)(hotInput)
		// class 3: the inner reader and the IO of the traversal and of the 10 values
		// returned by kStatic;
		// class 1 + 4: the element and result slices, the shared parallel state and the
		// one method value all goroutines start from
		assertAllocs(t, 27, func() { hotUse(m(1)(benchCtx)()) })
	})
	t.Run("TailRec", func(t *testing.T) {
		m := RRIOR.TailRec(kStep)(10)
		// class 3: the inner reader and the IO of TailRec and of the 11 static step values
		assertAllocs(t, 24, func() { hotUse(m(1)(benchCtx)()) })
	})
}

func TestAllocs_Build(t *testing.T) {
	n := 0
	t.Run("Of", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(RRIOR.Of[int](n)(1)(benchCtx)()) })
	})
	t.Run("Left", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(RRIOR.Left[int, int](errBench)(1)(benchCtx)()) })
	})
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(RRIOR.Map[int](hotInc)(RRIOR.Of[int](n))(1)(benchCtx)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(RRIOR.Chain(hotK)(RRIOR.Of[int](n))(1)(benchCtx)()) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		assertAllocs(t, 0, func() { n++; hotUse(RRIOR.ChainFirst(hotK)(RRIOR.Of[int](n))(1)(benchCtx)()) })
	})
	t.Run("Ap", func(t *testing.T) {
		// class 4: the parallel goroutine, its result slot and the sub-context, and the
		// inner readers and IOs of the operands that escape into the goroutine
		assertAllocs(t, 24, func() {
			n++
			hotUse(RRIOR.Ap[int](RRIOR.Of[int](n))(RRIOR.Of[int](hotInc))(1)(benchCtx)())
		})
	})
	t.Run("Pipeline", func(t *testing.T) {
		// class 3: the inliner does not inline a closure into another instance of
		// itself, so the inner reader and the IO of the 2 innermost stages (Of and
		// the first Map) escape
		assertAllocs(t, 4, func() {
			n++
			hotUse(F.Pipe4(
				RRIOR.Of[int](n),
				RRIOR.Map[int](hotInc),
				RRIOR.Chain(hotK),
				RRIOR.Map[int](hotInc),
				RRIOR.Chain(hotK),
			)(1)(benchCtx)())
		})
	})
	t.Run("Left_Pipeline", func(t *testing.T) {
		// class 3: as Pipeline, the inner reader and the IO of Left and the first Map escape
		assertAllocs(t, 4, func() {
			hotUse(F.Pipe4(
				RRIOR.Left[int, int](errBench),
				RRIOR.Map[int](hotInc),
				RRIOR.Chain(hotK),
				RRIOR.Map[int](hotInc),
				RRIOR.Chain(hotK),
			)(1)(benchCtx)())
		})
	})
	t.Run("DoBindLet", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe2(
				RRIOR.Do[int](hotState{}),
				RRIOR.Bind(hotSetX, kOfAcc),
				RRIOR.Let[int](hotSetY, allocStateX),
			)(1)(benchCtx)())
		})
	})
	t.Run("Bind", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(RRIOR.Bind(hotSetX, kOfAcc)(RRIOR.Do[int](hotState{}))(1)(benchCtx)())
		})
	})
	t.Run("Let", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(RRIOR.Let[int](hotSetY, allocStateX)(RRIOR.Do[int](hotState{}))(1)(benchCtx)())
		})
	})
	t.Run("LetTo", func(t *testing.T) {
		// class 2: the closure hotSetY(n) is built with the operator and escapes into its IO
		assertAllocs(t, 1, func() {
			n++
			hotUse(RRIOR.LetTo[int](hotSetY, n)(RRIOR.Do[int](hotState{}))(1)(benchCtx)())
		})
	})
	t.Run("BindTo", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			n++
			hotUse(RRIOR.BindTo[int](allocToState)(RRIOR.Of[int](n))(1)(benchCtx)())
		})
	})
	t.Run("ApS", func(t *testing.T) {
		// class 2: hotSetX returns a closure capturing its argument;
		// class 3: the stages of ApS that escape into the parallel branch;
		// class 4: the parallel goroutine, its result slot and the sub-context
		assertAllocs(t, 35, func() {
			n++
			hotUse(RRIOR.ApS(hotSetX, RRIOR.Of[int](n))(RRIOR.Do[int](hotState{}))(1)(benchCtx)())
		})
	})
	t.Run("Flap", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			n++
			hotUse(RRIOR.Flap[int, int](n)(RRIOR.Of[int](hotInc))(1)(benchCtx)())
		})
	})
	t.Run("ChainEitherK", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			n++
			hotUse(RRIOR.ChainEitherK[int](kEither)(RRIOR.Of[int](n))(1)(benchCtx)())
		})
	})
	t.Run("ChainIOK", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			n++
			hotUse(RRIOR.ChainIOK[int](kIO)(RRIOR.Of[int](n))(1)(benchCtx)())
		})
	})
	t.Run("ChainReaderK", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			n++
			hotUse(RRIOR.ChainReaderK(kReader)(RRIOR.Of[int](n))(1)(benchCtx)())
		})
	})
	t.Run("ChainOptionK", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			n++
			hotUse(RRIOR.ChainOptionK[int, int, int](allocOnNone)(kOption)(RRIOR.Of[int](n))(1)(benchCtx)())
		})
	})
	t.Run("TraverseArray", func(t *testing.T) {
		// class 3: the inner reader and the IO of the traversal and of the 10 values
		// returned by kStatic;
		// class 1 + 4: the slices of built elements, the result slice, the shared parallel
		// state and the one method value all goroutines start from
		assertAllocs(t, 28, func() { hotUse(RRIOR.TraverseArray(kStatic)(hotInput)(1)(benchCtx)()) })
	})
	t.Run("TailRec", func(t *testing.T) {
		// class 3: the inner reader and the IO of each of the 11 static step values
		assertAllocs(t, 22, func() { hotUse(RRIOR.TailRec(kStep)(10)(1)(benchCtx)()) })
	})
}
