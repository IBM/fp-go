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

package reader_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	R "github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/tailrec"
)

// kStatic is a Kleisli arrow that does not allocate by itself, so that the
// guards below only count what the library allocates.
var hotTwo = R.Of[int](2)

func kStatic(int) R.Reader[int, int] { return hotTwo }

var (
	hotBounce = R.Of[int](tailrec.Bounce[int](0))
	hotLand   = R.Of[int](tailrec.Land[int](0))
)

func kStaticRec(n int) R.Reader[int, tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return hotLand
	}
	return hotBounce
}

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
		m := R.Map[int](hotInc)(R.Of[int](1))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := R.Chain(kStatic)(R.Of[int](1))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := R.Ap[int](R.Of[int](1))(R.Of[int](hotInc))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(R.Of[int](1), R.Map[int](hotInc), R.Chain(kStatic), R.Map[int](hotInc), R.Chain(kStatic))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			R.Do[int](hotState{}),
			R.Bind(hotSetX, func(hotState) R.Reader[int, int] { return hotTwo }),
			R.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2: hotSetX and hotSetY each return a closure capturing their argument
		assertAllocs(t, 2, func() { hotUse(m(1)) })
	})
	t.Run("ApS", func(t *testing.T) {
		m := R.ApS(hotSetX, hotTwo)(R.Of[int](hotState{}))
		// class 2: hotSetX returns a closure capturing its argument
		assertAllocs(t, 1, func() { hotUse(m(1)) })
	})
	t.Run("Flap", func(t *testing.T) {
		m := R.Flap[int, int](1)(R.Of[int](hotInc))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := R.TraverseArray(kStatic)(hotInput)
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(m(1)) })
	})
	t.Run("TailRec", func(t *testing.T) {
		m := R.TailRec(kStaticRec)(1000)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(R.Map[int](hotInc)(R.Of[int](1))(1)) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(R.Chain(hotK)(R.Of[int](1))(1)) })
	})
	t.Run("Ap", func(t *testing.T) {
		// class 3: the operand reader is captured by the curried operator
		assertAllocs(t, 1, func() { hotUse(R.Ap[int](R.Of[int](1))(R.Of[int](hotInc))(1)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe4(R.Of[int](1), R.Map[int](hotInc), R.Chain(hotK), R.Map[int](hotInc), R.Chain(hotK))(1))
		})
	})
	t.Run("Flap", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(R.Flap[int, int](1)(R.Of[int](hotInc))(1)) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		// class 1 + 3: the slice of element readers and the result slice, plus
		// the traversal closure when it is not inlined (e.g. under -cover)
		assertAllocsAtMost(t, 3, func() { hotUse(R.TraverseArray(kStatic)(hotInput)(1)) })
	})
}
