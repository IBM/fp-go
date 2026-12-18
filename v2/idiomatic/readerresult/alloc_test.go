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
	RES "github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

var (
	allocErr    = errors.New("alloc")
	allocResult = RES.Of(2)
	allocInput  = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	allocRRs    = []RR.ReaderResult[int, int]{allocTwo, allocTwo, allocTwo}
	allocSinkA  int
	allocSinkE  error
)

func allocUse(a int, err error) { allocSinkA, allocSinkE = a, err }

func allocUseN(as []int, err error) { allocSinkA, allocSinkE = len(as), err }

func allocInc(a int) int { return a + 1 }

func allocTwo(int) (int, error) { return 2, nil }

func allocFail(int) (int, error) { return 0, allocErr }

func allocFab(int) (func(int) int, error) { return allocInc, nil }

func allocNested(int) (RR.ReaderResult[int, int], error) { return allocTwo, nil }

func allocK(int) RR.ReaderResult[int, int] { return allocTwo }

func allocEitherK(int) RES.Result[int] { return allocResult }

func allocResultK(a int) (int, error) { return a, nil }

var ()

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
	t.Run("Chain", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUse(RR.Chain(allocK)(allocTwo)(1))
			allocUse(RR.Chain(allocK)(allocFail)(1))
			allocUse(RR.ChainEitherK[int](allocEitherK)(allocTwo)(1))
			allocUse(RR.ChainReaderK[int](allocResultK)(allocTwo)(1))
			allocUse(RR.Flatten(allocNested)(1))
		}))
	})
	t.Run("Ap", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			allocUse(RR.Ap[int](RR.ReaderResult[int, int](allocTwo))(allocFab)(1))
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
