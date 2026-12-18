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

package readerresult_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.
//
// Floors other than 0 are documented by class:
//   1 the result value itself (slice)
//   2 a user callback that allocates by itself
//   3 a closure that genuinely escapes (returned from a call that is not inlined)
//   4 concurrency state that must live on the heap

import (
	"errors"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	RR "github.com/IBM/fp-go/v2/idiomatic/readerresult"
	"github.com/IBM/fp-go/v2/reader"
	RES "github.com/IBM/fp-go/v2/result"
	T "github.com/IBM/fp-go/v2/tuple"
	"github.com/stretchr/testify/assert"
)

// The helpers below do not allocate by themselves (they are top level
// functions or package level values), so that the guards only count what the
// library allocates.
type allocState struct{ X, Y int }

var (
	allocErr    = errors.New("alloc")
	allocResult = RES.Of(2)
	allocInput  = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	allocRRs    = []RR.ReaderResult[int, int]{allocTwo, allocTwo, allocTwo}
	allocSinkA  int
	allocSinkS  allocState
	allocSinkE  error
)

func allocUse(a int, err error) { allocSinkA, allocSinkE = a, err }

func allocUseS(s allocState, err error) { allocSinkS, allocSinkE = s, err }

func allocUseN(as []int, err error) { allocSinkA, allocSinkE = len(as), err }

func allocUseT2(t T.Tuple2[int, int], err error) { allocSinkA, allocSinkE = t.F1+t.F2, err }

func allocUseT3(t T.Tuple3[int, int, int], err error) { allocSinkA, allocSinkE = t.F1+t.F3, err }

func allocUseT4(t T.Tuple4[int, int, int, int], err error) { allocSinkA, allocSinkE = t.F1+t.F4, err }

func allocInc(a int) int { return a + 1 }

func allocTwo(int) (int, error) { return 2, nil }

func allocFail(int) (int, error) { return 0, allocErr }

func allocFab(int) (func(int) int, error) { return allocInc, nil }

func allocNested(int) (RR.ReaderResult[int, int], error) { return allocTwo, nil }

func allocK(int) RR.ReaderResult[int, int] { return allocTwo }

func allocKState(allocState) RR.ReaderResult[int, int] { return allocTwo }

func allocErrK(error) RR.ReaderResult[int, int] { return allocTwo }

func allocLazy() RR.ReaderResult[int, int] { return allocTwo }

func allocIdErr(e error) error { return e }

func allocReader(r int) int { return r + 1 }

func allocReaderState(allocState) reader.Reader[int, int] { return allocReader }

func allocOnLeft(error) reader.Reader[int, int] { return allocReader }

func allocEitherK(int) RES.Result[int] { return allocResult }

func allocEitherKState(allocState) RES.Result[int] { return allocResult }

func allocResultK(a int) (int, error) { return a, nil }

func allocResultKState(s allocState) (int, error) { return s.X, nil }

func allocStateX(s allocState) int { return s.X * 2 }

func allocSetX(x int) func(allocState) allocState { return allocSetXFns[x&1] }

func allocSetY(y int) func(allocState) allocState { return allocSetYFns[y&1] }

func allocToState(x int) allocState { return allocState{X: x} }

var (
	allocSetXFns = [2]func(allocState) allocState{
		func(s allocState) allocState { s.X = 0; return s },
		func(s allocState) allocState { s.X = 1; return s },
	}
	allocSetYFns = [2]func(allocState) allocState{
		func(s allocState) allocState { s.Y = 0; return s },
		func(s allocState) allocState { s.Y = 1; return s },
	}
)

func allocsPerRun(t *testing.T, f func()) float64 {
	t.Helper()
	if testing.CoverMode() != "" {
		// coverage counters change inlining and therefore escape analysis
		t.Skip("allocation guards do not apply to coverage builds")
	}
	return testing.AllocsPerRun(100, f)
}

func TestAllocs_Exec(t *testing.T) {
	// A ReaderResult returns its values directly, so running a prebuilt
	// computation allocates nothing but the result values.
	t.Run("Chain", func(t *testing.T) {
		m := F.Pipe2(RR.ReaderResult[int, int](allocTwo), RR.Chain(allocK), RR.Map[int](allocInc))
		assert.Equal(t, 0.0, allocsPerRun(t, func() { allocUse(m(1)) }))
	})
	t.Run("DoNotation", func(t *testing.T) {
		m := F.Pipe3(
			RR.Do[int](allocState{}),
			RR.Bind(allocSetX, allocKState),
			RR.Let[int](allocSetY, allocStateX),
			RR.ApS(allocSetX, RR.ReaderResult[int, int](allocTwo)),
		)
		assert.Equal(t, 0.0, allocsPerRun(t, func() { allocUseS(m(1)) }))
	})
	t.Run("SequenceT4", func(t *testing.T) {
		m := RR.SequenceT4[int](allocTwo, allocTwo, allocTwo, allocTwo)
		assert.Equal(t, 0.0, allocsPerRun(t, func() { allocUseT4(m(1)) }))
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := RR.TraverseArray(allocK)(allocInput)
		// class 1: the result slice
		assert.Equal(t, 1.0, allocsPerRun(t, func() { allocUseN(m(1)) }))
	})
	t.Run("SequenceArray", func(t *testing.T) {
		m := RR.SequenceArray(allocRRs)
		// class 1: the result slice
		assert.Equal(t, 1.0, allocsPerRun(t, func() { allocUseN(m(1)) }))
	})
}

func TestAllocs_Build(t *testing.T) {
	n := 0
	t.Run("Constructors", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			allocUse(RR.FromEither[int](RES.Of(n))(1))
			allocUse(RR.Ask[int]()(1))
			allocUse(RR.Asks(allocReader)(1))
		}))
	})
	t.Run("Chain", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUse(RR.Chain(allocK)(allocTwo)(1))
			allocUse(RR.Chain(allocK)(allocFail)(1))
			allocUse(RR.ChainEitherK[int](allocEitherK)(allocTwo)(1))
			allocUse(RR.ChainReaderK[int](allocResultK)(allocTwo)(1))
			allocUse(RR.Flatten(allocNested)(1))
		}))
	})
	t.Run("Left handling", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUse(RR.MapLeft[int, int](allocIdErr)(allocFail)(1))
			allocUse(RR.Alt(allocLazy)(allocFail)(1))
			allocUse(RR.ChainFirstLeft[int](allocErrK)(allocFail)(1))
			allocUse(RR.GetOrElse(allocOnLeft)(allocFail)(1), nil)
		}))
	})
	t.Run("Ap", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			allocUse(RR.Ap[int](RR.ReaderResult[int, int](allocTwo))(allocFab)(1))
			allocUse(RR.Flap[int, int](n)(allocFab)(1))
			allocUse(RR.MonadFlap(allocFab, n)(1))
		}))
	})
	t.Run("Bind", func(t *testing.T) {
		do := RR.ReaderResult[int, allocState](func(int) (allocState, error) { return allocState{}, nil })
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUseS(RR.Bind(allocSetX, allocKState)(do)(1))
			allocUseS(RR.Let[int](allocSetX, allocStateX)(do)(1))
			allocUseS(RR.LetTo[int](allocSetX, 1)(do)(1))
			allocUseS(RR.BindTo[int](allocToState)(allocTwo)(1))
			allocUseS(RR.ApS(allocSetX, RR.ReaderResult[int, int](allocTwo))(do)(1))
			allocUseS(RR.BindReaderK(allocSetX, allocReaderState)(do)(1))
			allocUseS(RR.BindEitherK[int](allocSetX, allocEitherKState)(do)(1))
			allocUseS(RR.BindResultK[int](allocSetX, allocResultKState)(do)(1))
			allocUseS(RR.BindToReader[int](allocToState)(allocReader)(1))
			allocUseS(RR.BindToEither[int](allocToState)(allocResult)(1))
			allocUseS(RR.BindToResult[int](allocToState)(2, nil)(1))
			allocUseS(RR.ApReaderS(allocSetX, allocReader)(do)(1))
			allocUseS(RR.ApEitherS[int](allocSetX, allocResult)(do)(1))
		}))
	})
	t.Run("SequenceT", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUseT2(RR.SequenceT2[int](allocTwo, allocTwo)(1))
			allocUseT3(RR.SequenceT3[int](allocTwo, allocTwo, allocTwo)(1))
			allocUseT4(RR.SequenceT4[int](allocTwo, allocTwo, allocTwo, allocTwo)(1))
			t1, err := RR.SequenceT1[int](RR.ReaderResult[int, int](allocTwo))(1)
			allocUse(t1.F1, err)
		}))
	})
	t.Run("TraverseArray", func(t *testing.T) {
		// class 3: MonadTraverseArray does not inline, the empty computation it
		// returns captures the generic dictionary and escapes
		assert.Equal(t, 1.0, allocsPerRun(t, func() { allocUseN(RR.TraverseArray(allocK)([]int(nil))(1)) }))
		// class 1: the slice of element readers and the result slice;
		// class 3: the computation returned by MonadTraverseArray
		assert.LessOrEqual(t, allocsPerRun(t, func() {
			allocUseN(RR.TraverseArray(allocK)(allocInput)(1))
		}), 3.0)
		// class 1: the copy of the input slice and the result slice
		assert.LessOrEqual(t, allocsPerRun(t, func() {
			allocUseN(RR.SequenceArray(allocRRs)(1))
		}), 2.0)
	})
}
