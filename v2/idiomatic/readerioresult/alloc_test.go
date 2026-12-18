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

package readerioresult_test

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

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/idiomatic/ioresult"
	RIOR "github.com/IBM/fp-go/v2/idiomatic/readerioresult"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/stretchr/testify/assert"
)

// The helpers below do not allocate by themselves (they return top level
// functions or package level values), so that the guards only count what the
// library allocates.
var (
	allocErr    = errors.New("alloc")
	allocEither = either.Right[error](2)
	allocSinkA  int
	allocSinkE  error
)

func allocUse(a int, err error) { allocSinkA, allocSinkE = a, err }

func allocInc(a int) int { return a + 1 }

func allocIORes() (int, error) { return 2, nil }

func allocIOFail() (int, error) { return 0, allocErr }

func allocTwo(int) ioresult.IOResult[int] { return allocIORes }

func allocFail(int) ioresult.IOResult[int] { return allocIOFail }

func allocIncIORes() (func(int) int, error) { return allocInc, nil }

func allocFab(int) ioresult.IOResult[func(int) int] { return allocIncIORes }

func allocNestedIORes() (RIOR.ReaderIOResult[int, int], error) { return allocTwo, nil }

func allocNested(int) ioresult.IOResult[RIOR.ReaderIOResult[int, int]] { return allocNestedIORes }

func allocK(int) RIOR.ReaderIOResult[int, int] { return allocTwo }

func allocErrK(error) RIOR.ReaderIOResult[int, int] { return allocTwo }

func allocIdErr(e error) error { return e }

func allocIO() int { return 1 }

func allocIOErr() error { return allocErr }

func allocReader(r int) int { return r + 1 }

func allocReaderErr(int) error { return allocErr }

func allocReaderIO(int) io.IO[int] { return allocIO }

func allocEitherK(int) either.Either[error, int] { return allocEither }

func allocReaderK(int) reader.Reader[int, int] { return allocReader }

func allocReaderIOK(int) func(int) io.IO[int] { return allocReaderIO }

func allocIOK(int) io.IO[int] { return allocIO }

func allocsPerRun(t *testing.T, f func()) float64 {
	t.Helper()
	if testing.CoverMode() != "" {
		// coverage counters change inlining and therefore escape analysis
		t.Skip("allocation guards do not apply to coverage builds")
	}
	return testing.AllocsPerRun(100, f)
}

func TestAllocs_Exec(t *testing.T) {
	// A computation built once and applied through a captured variable returns
	// its IO from a call that is not inlined, so the IO of the last stage
	// escapes (class 3, one allocation).
	t.Run("Map", func(t *testing.T) {
		m := RIOR.Map[int](allocInc)(allocTwo)
		// class 3: the IO returned by the Map stage
		assert.Equal(t, 1.0, allocsPerRun(t, func() { allocUse(m(1)()) }))
	})
	t.Run("Chain", func(t *testing.T) {
		m := RIOR.Chain(allocK)(allocTwo)
		// class 3: the IO returned by the Chain stage
		assert.Equal(t, 1.0, allocsPerRun(t, func() { allocUse(m(1)()) }))
	})
	t.Run("Local", func(t *testing.T) {
		m := RIOR.Local[int](allocReader)(allocTwo)
		assert.Equal(t, 0.0, allocsPerRun(t, func() { allocUse(m(1)()) }))
	})
	t.Run("Ask", func(t *testing.T) {
		m := RIOR.Ask[int]()
		// class 3: the IO capturing the environment
		assert.Equal(t, 1.0, allocsPerRun(t, func() { allocUse(m(1)()) }))
	})
	t.Run("ApPar", func(t *testing.T) {
		m := RIOR.Ap[int](RIOR.ReaderIOResult[int, int](allocTwo))(allocFab)
		// class 4: the result slot and the goroutine closure of ioresult.MonadApPar;
		// class 3: the IO returned by the Ap stage
		assert.LessOrEqual(t, allocsPerRun(t, func() { allocUse(m(1)()) }), 3.0)
	})
}

func TestAllocs_Build(t *testing.T) {
	n := 0
	t.Run("Constructors", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			allocUse(RIOR.Of[int](n)(1)())
			allocUse(RIOR.Right[int](n)(1)())
			allocUse(RIOR.Left[int, int](allocErr)(1)())
			allocUse(RIOR.FromEither[int](either.Right[error](n))(1)())
			allocUse(RIOR.FromIOResult[int](allocIORes)(1)())
			allocUse(RIOR.FromReader(allocReader)(1)())
			allocUse(RIOR.RightReader(allocReader)(1)())
			allocUse(RIOR.LeftReader[int](allocReaderErr)(1)())
			allocUse(RIOR.Ask[int]()(1)())
			allocUse(RIOR.Asks(allocReader)(1)())
			allocUse(RIOR.RightReaderIO(allocReaderIO)(1)())
			allocUse(RIOR.FromReaderIO(allocReaderIO)(1)())
			allocUse(RIOR.RightIO[int](allocIO)(1)())
			allocUse(RIOR.FromIO[int, error](allocIO)(1)())
			allocUse(RIOR.LeftIO[int, int](allocIOErr)(1)())
		}))
	})
	t.Run("Map", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUse(RIOR.Map[int](allocInc)(allocTwo)(1)())
			allocUse(RIOR.MonadMap(allocTwo, allocInc)(1)())
			allocUse(RIOR.MapTo[int, int](2)(allocTwo)(1)())
			allocUse(RIOR.Map[int](allocInc)(allocFail)(1)())
		}))
	})
	t.Run("Chain", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUse(RIOR.Chain(allocK)(allocTwo)(1)())
			allocUse(RIOR.MonadChain(allocTwo, allocK)(1)())
			allocUse(RIOR.ChainFirst(allocK)(allocTwo)(1)())
			allocUse(RIOR.Tap(allocK)(allocTwo)(1)())
			allocUse(RIOR.Chain(allocK)(allocFail)(1)())
		}))
	})
	t.Run("Flatten", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() { allocUse(RIOR.Flatten(allocNested)(1)()) }))
	})
	t.Run("ChainKinds", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUse(RIOR.ChainEitherK[int](allocEitherK)(allocTwo)(1)())
			allocUse(RIOR.ChainFirstEitherK[int](allocEitherK)(allocTwo)(1)())
			allocUse(RIOR.ChainReaderK(allocReaderK)(allocTwo)(1)())
			allocUse(RIOR.ChainFirstReaderK(allocReaderK)(allocTwo)(1)())
			allocUse(RIOR.ChainReaderIOK(allocReaderIOK)(allocTwo)(1)())
			allocUse(RIOR.ChainFirstReaderIOK(allocReaderIOK)(allocTwo)(1)())
			allocUse(RIOR.ChainIOK[int](allocIOK)(allocTwo)(1)())
			allocUse(RIOR.ChainFirstIOK[int](allocIOK)(allocTwo)(1)())
		}))
	})
	t.Run("Left handling", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUse(RIOR.ChainLeft(allocErrK)(allocFail)(1)())
			allocUse(RIOR.OrElse(allocErrK)(allocFail)(1)())
			allocUse(RIOR.MapLeft[int, int](allocIdErr)(allocFail)(1)())
			allocUse(RIOR.ChainFirstLeft[int](allocErrK)(allocFail)(1)())
			allocUse(RIOR.TapLeft[int](allocErrK)(allocFail)(1)())
		}))
	})
	t.Run("Flap", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			allocUse(RIOR.Flap[int, int](n)(allocFab)(1)())
			allocUse(RIOR.MonadFlap(allocFab, n)(1)())
		}))
	})
	t.Run("Environment", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUse(RIOR.Local[int](allocReader)(allocTwo)(1)())
			allocUse(RIOR.ProMap(allocReader, allocInc)(allocTwo)(1)())
			allocUse(RIOR.ReadIOResult[int](allocIORes)(allocTwo)())
		}))
	})
	t.Run("Flip", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUse(RIOR.Sequence(allocNested)(1)(1)())
			allocUse(RIOR.Traverse[int](allocK)(allocTwo)(1)(1)())
			allocUse(RIOR.TraverseReader[int](allocReaderK)(allocTwo)(1)(1)())
		}))
	})
	t.Run("ApSeq", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			allocUse(RIOR.MonadApSeq(allocFab, allocTwo)(1)())
		}))
	})
	t.Run("Ap", func(t *testing.T) {
		// class 4: the result slot and the goroutine closure of ioresult.MonadApPar
		assert.LessOrEqual(t, allocsPerRun(t, func() {
			allocUse(RIOR.Ap[int](RIOR.ReaderIOResult[int, int](allocTwo))(allocFab)(1)())
		}), 2.0)
	})
}
