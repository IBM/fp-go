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

package readereither_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	R "github.com/IBM/fp-go/v2/reader"
	RE "github.com/IBM/fp-go/v2/readereither"
	"github.com/IBM/fp-go/v2/tailrec"
)

// kStatic is a Kleisli arrow that does not allocate by itself, so that the
// guards below only count what the library allocates.
var hotTwo = RE.Of[int, error](2)

func kStatic(int) RE.ReaderEither[int, error, int] { return hotTwo }

var (
	hotBounce = RE.Of[int, error](tailrec.Bounce[int](0))
	hotLand   = RE.Of[int, error](tailrec.Land[int](0))
	hotLeft   = RE.Left[int, int](errBench)
	hotZero   = R.Of[int](0)
)

func kStaticRec(n int) RE.ReaderEither[int, error, tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return hotLand
	}
	return hotBounce
}

func kReader(int) R.Reader[int, int] { return hotZero }

func kLeftReader(error) R.Reader[int, int] { return hotZero }

func kLeft(error) RE.ReaderEither[int, error, int] { return hotTwo }

func hotSecond() RE.ReaderEither[int, error, int] { return hotTwo }

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func assertAllocsAtMost(t *testing.T, limit float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got > limit {
		t.Errorf("allocs per run: got %v, want at most %v", got, limit)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		m := RE.Map[int, error](hotInc)(RE.Of[int, error](1))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := RE.Chain(kStatic)(RE.Of[int, error](1))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := RE.ChainFirst(kStatic)(RE.Of[int, error](1))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("ChainReaderK", func(t *testing.T) {
		m := RE.ChainReaderK[error](kReader)(RE.Of[int, error](1))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := RE.Ap[int](RE.Of[int, error](1))(RE.Of[int, error](hotInc))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(RE.Of[int, error](1), RE.Map[int, error](hotInc), RE.Chain(kStatic), RE.Map[int, error](hotInc), RE.Chain(kStatic))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Left_Pipeline", func(t *testing.T) {
		m := F.Pipe4(hotLeft, RE.Map[int, error](hotInc), RE.Chain(kStatic), RE.Map[int, error](hotInc), RE.Chain(kStatic))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			RE.Do[int, error](hotState{}),
			RE.Bind(hotSetX, func(hotState) RE.ReaderEither[int, error, int] { return hotTwo }),
			RE.Let[int, error](hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2: hotSetX and hotSetY each return a closure capturing their argument
		assertAllocs(t, 2, func() { hotUse(m(1)) })
	})
	t.Run("Fold", func(t *testing.T) {
		m := RE.Fold(kLeftReader, kReader)(hotLeft)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("GetOrElse", func(t *testing.T) {
		m := RE.GetOrElse(kLeftReader)(hotLeft)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("ChainLeft", func(t *testing.T) {
		m := RE.ChainLeft(kLeft)(hotLeft)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("OrElse", func(t *testing.T) {
		m := RE.OrElse(kLeft)(hotTwo)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("ChainFirstLeft", func(t *testing.T) {
		m := RE.ChainFirstLeft[int](kLeft)(hotLeft)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Alt", func(t *testing.T) {
		m := RE.Alt(hotSecond)(hotLeft)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("MapLeft", func(t *testing.T) {
		m := RE.MapLeft[int, error, error, int](F.Identity[error])(hotLeft)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Flap", func(t *testing.T) {
		m := RE.Flap[int, error, int](1)(RE.Of[int, error](hotInc))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := RE.TraverseArray(kStatic)(hotInput)
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(m(1)) })
	})
	t.Run("TailRec", func(t *testing.T) {
		m := RE.TailRec(kStaticRec)(1000)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(RE.Map[int, error](hotInc)(RE.Of[int, error](1))(1)) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(RE.Chain(hotK)(RE.Of[int, error](1))(1)) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(RE.ChainFirst(hotK)(RE.Of[int, error](1))(1)) })
	})
	t.Run("Ap", func(t *testing.T) {
		// class 3: the operand is captured by the curried operator
		assertAllocs(t, 1, func() { hotUse(RE.Ap[int](RE.Of[int, error](1))(RE.Of[int, error](hotInc))(1)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe4(RE.Of[int, error](1), RE.Map[int, error](hotInc), RE.Chain(hotK), RE.Map[int, error](hotInc), RE.Chain(hotK))(1))
		})
	})
	t.Run("TraverseArray", func(t *testing.T) {
		// class 1 + 3: the slice of element readers and the result slice, plus
		// the traversal closure when it is not inlined (e.g. under -cover)
		assertAllocsAtMost(t, 3, func() { hotUse(RE.TraverseArray(kStatic)(hotInput)(1)) })
	})
}
