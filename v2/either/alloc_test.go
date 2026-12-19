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

package either_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"slices"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
)

type allocState struct{ X, Y int }

var (
	allocTwo     = E.Right[error](2)
	allocStateV  = E.Right[error](allocState{X: 1})
	allocSetX    = func(x int) func(allocState) allocState { return func(s allocState) allocState { s.X = x; return s } }
	allocSetY    = func(y int) func(allocState) allocState { return func(s allocState) allocState { s.Y = y; return s } }
	allocBindK   = func(allocState) E.Either[error, int] { return allocTwo }
	allocLetF    = func(s allocState) int { return s.X * 2 }
	allocToState = func(x int) allocState { return allocState{X: x} }
	allocRights  = []E.Either[error, int]{allocTwo, allocTwo, allocTwo}
)

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	one := E.Right[error](1)
	t.Run("Map", func(t *testing.T) {
		m := E.Map[error](hotInc)
		assertAllocs(t, 0, func() { hotUse(m(one)) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := E.Chain(hotK)
		assertAllocs(t, 0, func() { hotUse(m(one)) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := E.ChainFirst(hotK)
		assertAllocs(t, 0, func() { hotUse(m(one)) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := E.Ap[int](one)
		fab := E.Right[error](hotInc)
		assertAllocs(t, 0, func() { hotUse(m(fab)) })
	})
	t.Run("Bind", func(t *testing.T) {
		m := E.Bind(allocSetX, allocBindK)
		// class 2: the user setter returns a closure capturing its argument
		assertAllocs(t, 1, func() { hotUse(m(allocStateV)) })
	})
	t.Run("Let", func(t *testing.T) {
		m := E.Let[error](allocSetY, allocLetF)
		// class 2: the user setter returns a closure capturing its argument
		assertAllocs(t, 1, func() { hotUse(m(allocStateV)) })
	})
	t.Run("LetTo", func(t *testing.T) {
		m := E.LetTo[error](allocSetY, 3)
		assertAllocs(t, 0, func() { hotUse(m(allocStateV)) })
	})
	t.Run("BindTo", func(t *testing.T) {
		m := E.BindTo[error](allocToState)
		assertAllocs(t, 0, func() { hotUse(m(one)) })
	})
	t.Run("ApS", func(t *testing.T) {
		m := E.ApS(allocSetY, allocTwo)
		// class 2: the user setter returns a closure capturing its argument
		assertAllocs(t, 1, func() { hotUse(m(allocStateV)) })
	})
	t.Run("AltAllArray", func(t *testing.T) {
		m := E.AltAllArray(hotStart)
		assertAllocs(t, 0, func() { hotUse(m(hotAlts)) })
	})
	t.Run("AltAllSeq", func(t *testing.T) {
		m := E.AltAllSeq(hotStart)
		// class 3: the call through m is opaque, so the range-over-func body,
		// its state and the accumulator escape to the heap
		assertAllocs(t, 3, func() { hotUse(m(slices.Values(hotAlts))) })
	})
	t.Run("Eitherize", func(t *testing.T) {
		m := E.Eitherize1(hotParse)
		assertAllocs(t, 0, func() { hotUse(m("42")) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := E.TraverseArray(hotK)
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(m(hotInput)) })
	})
	t.Run("SequenceArray", func(t *testing.T) {
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(E.SequenceArray(allocRights)) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Pipeline", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe4(E.Right[error](1), E.Map[error](hotInc), E.Chain(hotK), E.Map[error](hotInc), E.Chain(hotK)))
		})
	})
	t.Run("DoBindLet", func(t *testing.T) {
		// class 2: each of the three user setter calls returns a closure
		// capturing its argument; the library itself allocates nothing
		assertAllocs(t, 3, func() {
			hotUse(F.Pipe3(
				E.Do[error](allocState{}),
				E.Bind(allocSetX, allocBindK),
				E.Let[error](allocSetY, allocLetF),
				E.ApS(allocSetY, allocTwo),
			))
		})
	})
	t.Run("DoBindLet_InlinedSetters", func(t *testing.T) {
		setX := func(x int) func(allocState) allocState { return func(s allocState) allocState { s.X = x; return s } }
		setY := func(y int) func(allocState) allocState { return func(s allocState) allocState { s.Y = y; return s } }
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe2(
				E.Do[error](allocState{}),
				E.Bind(setX, func(s allocState) E.Either[error, int] { return E.Right[error](s.Y + 1) }),
				E.Let[error](setY, func(s allocState) int { return s.X * 2 }),
			))
		})
	})
	t.Run("AltAllArray", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(E.AltAllArray(hotStart)(hotAlts)) })
	})
	t.Run("AltAllSeq", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(E.AltAllSeq(hotStart)(slices.Values(hotAlts))) })
	})
}
