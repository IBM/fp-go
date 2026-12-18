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

package state_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	state "github.com/IBM/fp-go/v2/state"
)

// kStatic is a Kleisli arrow that does not allocate by itself, so that the
// guards below only count what the library allocates.
var hotTwo = state.Of[int](2)

func kStatic(int) state.State[int, int] { return hotTwo }

func kStaticAcc(hotState) state.State[int, int] { return hotTwo }

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		m := state.Of[int](1)
		assertAllocs(t, 0, func() { hotUse(m(0)) })
	})
	t.Run("Map", func(t *testing.T) {
		m := state.Map[int](hotInc)(state.Of[int](1))
		assertAllocs(t, 0, func() { hotUse(m(0)) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := state.Chain[int](kStatic)(state.Of[int](1))
		assertAllocs(t, 0, func() { hotUse(m(0)) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := state.ChainFirst[int](kStatic)(state.Of[int](1))
		assertAllocs(t, 0, func() { hotUse(m(0)) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := state.Ap[int](state.Of[int](1))(state.Of[int](hotInc))
		assertAllocs(t, 0, func() { hotUse(m(0)) })
	})
	t.Run("Flap", func(t *testing.T) {
		m := state.Flap[int, int, int](1)(state.Of[int](hotInc))
		assertAllocs(t, 0, func() { hotUse(m(0)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(state.Of[int](1), state.Map[int](hotInc), state.Chain[int](kStatic), state.Map[int](hotInc), state.Chain[int](kStatic))
		assertAllocs(t, 0, func() { hotUse(m(0)) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			state.Do[int](hotState{}),
			state.Bind(hotSetX, kStaticAcc),
			state.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2: hotSetX and hotSetY each return a closure capturing their argument.
		// Tier 2: Bind and Let are derived through internal/chain and internal/functor,
		// which add the Map stages per run (main: 5).
		assertAllocs(t, 5, func() { hotUse(m(0)) })
	})
	t.Run("ApSLetToBindTo", func(t *testing.T) {
		m := F.Pipe2(
			state.BindTo[int](func(x int) hotState { return hotState{X: x} })(state.Of[int](1)),
			state.ApS(hotSetY, hotTwo),
			state.LetTo[int](hotSetX, 3),
		)
		// class 2: hotSetY returns a closure capturing its argument (hotSetX(3)
		// is applied once when LetTo is built). Tier 2: ApS is derived through internal/apply,
		// which adds a Map stage per run.
		assertAllocs(t, 2, func() { hotUse(m(0)) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(state.Of[int](1)(0)) })
	})
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(state.Map[int](hotInc)(state.Of[int](1))(0)) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(state.Chain[int](hotK)(state.Of[int](1))(0)) })
	})
	t.Run("Ap", func(t *testing.T) {
		// class 3: the curried operator captures the closure state.Of(1); the
		// gc escape analysis keeps the (dead) inlined operator literal and lets
		// its capture escape, see MonadAp below for the same operation at 0
		assertAllocs(t, 1, func() { hotUse(state.Ap[int](state.Of[int](1))(state.Of[int](hotInc))(0)) })
	})
	t.Run("MonadAp", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(state.MonadAp(state.Of[int](hotInc), state.Of[int](1))(0)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe4(state.Of[int](1), state.Map[int](hotInc), state.Chain[int](hotK), state.Map[int](hotInc), state.Chain[int](hotK))(0))
		})
	})
}
