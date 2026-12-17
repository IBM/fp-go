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

package readeroption_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	R "github.com/IBM/fp-go/v2/reader"
	RO "github.com/IBM/fp-go/v2/readeroption"
	"github.com/IBM/fp-go/v2/tailrec"
)

// kStatic is a Kleisli arrow that does not allocate by itself, so that the
// guards below only count what the library allocates.
var hotTwo = RO.Of[int](2)

func kStatic(int) RO.ReaderOption[int, int] { return hotTwo }

var (
	hotBounce = RO.Of[int](tailrec.Bounce[int](0))
	hotLand   = RO.Of[int](tailrec.Land[int](0))
	hotNone   = RO.None[int, int]()
	hotZero   = R.Of[int](0)
)

func kStaticRec(n int) RO.ReaderOption[int, tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return hotLand
	}
	return hotBounce
}

func kReader(a int) R.Reader[int, int] { return hotZero }

func hotSecond() RO.ReaderOption[int, int] { return hotTwo }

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
		m := RO.Map[int](hotInc)(RO.Of[int](1))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := RO.Chain(kStatic)(RO.Of[int](1))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := RO.Ap[int](RO.Of[int](1))(RO.Of[int](hotInc))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(RO.Of[int](1), RO.Map[int](hotInc), RO.Chain(kStatic), RO.Map[int](hotInc), RO.Chain(kStatic))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			RO.Do[int](hotState{}),
			RO.Bind(hotSetX, func(hotState) RO.ReaderOption[int, int] { return hotTwo }),
			RO.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2: hotSetX and hotSetY each return a closure capturing their argument
		assertAllocs(t, 2, func() { hotUse(m(1)) })
	})
	t.Run("Fold", func(t *testing.T) {
		m := RO.Fold(hotZero, kReader)(hotNone)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("GetOrElse", func(t *testing.T) {
		m := RO.GetOrElse(hotZero)(hotNone)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Alt", func(t *testing.T) {
		m := RO.Alt(hotSecond)(hotNone)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Flap", func(t *testing.T) {
		m := RO.Flap[int, int](1)(RO.Of[int](hotInc))
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := RO.TraverseArray(kStatic)(hotInput)
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(m(1)) })
	})
	t.Run("TailRec", func(t *testing.T) {
		m := RO.TailRec(kStaticRec)(1000)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(RO.Map[int](hotInc)(RO.Of[int](1))(1)) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(RO.Chain(hotK)(RO.Of[int](1))(1)) })
	})
	t.Run("Ap", func(t *testing.T) {
		// class 3: the operand is captured by the curried operator
		assertAllocs(t, 1, func() { hotUse(RO.Ap[int](RO.Of[int](1))(RO.Of[int](hotInc))(1)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe4(RO.Of[int](1), RO.Map[int](hotInc), RO.Chain(hotK), RO.Map[int](hotInc), RO.Chain(hotK))(1))
		})
	})
	t.Run("TraverseArray", func(t *testing.T) {
		// class 1 + 3: the slice of element readers and the result slice, plus
		// the traversal closure when it is not inlined (e.g. under -cover)
		assertAllocsAtMost(t, 3, func() { hotUse(RO.TraverseArray(kStatic)(hotInput)(1)) })
	})
}
