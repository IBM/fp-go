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

package stateio_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/stateio"
)

// A StateIO is a func(S) IO[Pair[S, A]]: applying the state returns an IO.
// When the StateIO value is opaque to the caller (built once and called
// through a variable captured by the measured closure, as below) every stage
// returns its IO from a call that is not inlined, so that IO escapes: one
// allocation per stage applied (class 3). The hot benchmarks call m(0)() on a
// local value and inline all of it, so they report 0 there.

// kStatic is a Kleisli arrow that does not allocate by itself, so that the
// guards below only count what the library allocates.
var hotTwo = stateio.Of[int](2)

func kStatic(int) stateio.StateIO[int, int] { return hotTwo }

func kStaticAcc(hotState) stateio.StateIO[int, int] { return hotTwo }

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		m := stateio.Of[int](1)
		// class 3: the IO of Of
		assertAllocs(t, 1, func() { hotUse(m(0)()) })
	})
	t.Run("Map", func(t *testing.T) {
		m := stateio.Map[int](hotInc)(stateio.Of[int](1))
		// class 3: the IOs of Map and Of
		assertAllocs(t, 2, func() { hotUse(m(0)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := stateio.Chain(kStatic)(stateio.Of[int](1))
		// class 3: the IOs of Chain, Of and of the StateIO returned by kStatic
		assertAllocs(t, 3, func() { hotUse(m(0)()) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := stateio.Ap[int](stateio.Of[int](1))(stateio.Of[int](hotInc))
		// class 3: the IOs of Ap and of both Of
		assertAllocs(t, 3, func() { hotUse(m(0)()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(stateio.Of[int](1), stateio.Map[int](hotInc), stateio.Chain(kStatic), stateio.Map[int](hotInc), stateio.Chain(kStatic))
		// class 3: the IOs of the 5 stages and of the 2 StateIOs returned by kStatic
		assertAllocs(t, 7, func() { hotUse(m(0)()) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			stateio.Do[int](hotState{}),
			stateio.Bind(hotSetX, kStaticAcc),
			stateio.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2: hotSetX and hotSetY each return a closure capturing their argument;
		// class 3: the IOs of Let, Bind, Do and of the StateIO returned by kStaticAcc;
		// Tier 2: Bind and Let are derived through internal/chain and internal/functor (main: 18)
		assertAllocs(t, 10, func() { hotUse(m(0)()) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(stateio.Of[int](1)(0)()) })
	})
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(stateio.Map[int](hotInc)(stateio.Of[int](1))(0)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(stateio.Chain(hotK)(stateio.Of[int](1))(0)()) })
	})
	t.Run("Ap", func(t *testing.T) {
		// class 3: as MonadAp
		assertAllocs(t, 1, func() { hotUse(stateio.Ap[int](stateio.Of[int](1))(stateio.Of[int](hotInc))(0)()) })
	})
	t.Run("MonadAp", func(t *testing.T) {
		// class 3: the value stateio.Of(1) can only be applied to the state
		// produced by the IO of the function, so it is captured by that IO and
		// escapes with it
		assertAllocs(t, 1, func() { hotUse(stateio.MonadAp(stateio.Of[int](hotInc), stateio.Of[int](1))(0)()) })
	})
	t.Run("FromIO", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(stateio.FromIO[int](hotIO)(0)()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		// class 3: the inlining budget ends after the outer stages, the IOs of
		// the 2 innermost stages (Of and the first Map) escape
		assertAllocs(t, 2, func() {
			hotUse(F.Pipe4(stateio.Of[int](1), stateio.Map[int](hotInc), stateio.Chain(hotK), stateio.Map[int](hotInc), stateio.Chain(hotK))(0)())
		})
	})
}

func hotIO() int { return 1 }
