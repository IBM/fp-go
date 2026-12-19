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

package option_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	O "github.com/IBM/fp-go/v2/option"
)

type allocState struct{ X, Y int }

var (
	allocTwo    = O.Some(2)
	allocStateV = O.Some(allocState{X: 1})
	allocSomes  = []O.Option[int]{allocTwo, allocTwo, allocTwo}
	allocSetY   = func(y int) func(allocState) allocState { return func(s allocState) allocState { s.Y = y; return s } }
	allocLetF   = func(s allocState) int { return s.X * 2 }
)

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	one := O.Some(1)
	none := O.None[int]()
	t.Run("Map", func(t *testing.T) {
		m := O.Map(hotInc)
		assertAllocs(t, 0, func() { hotUse(m(one)) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := O.Chain(hotK)
		assertAllocs(t, 0, func() { hotUse(m(one)) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := O.ChainFirst(hotK)
		assertAllocs(t, 0, func() { hotUse(m(one)) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := O.Ap[int](one)
		fab := O.Some(hotInc)
		assertAllocs(t, 0, func() { hotUse(m(fab)) })
	})
	t.Run("Fold", func(t *testing.T) {
		m := O.Fold(hotZero, hotInc)
		assertAllocs(t, 0, func() { hotUse(m(one)) })
	})
	t.Run("GetOrElse", func(t *testing.T) {
		m := O.GetOrElse(hotZero)
		assertAllocs(t, 0, func() { hotUse(m(none)) })
	})
	t.Run("Alt", func(t *testing.T) {
		m := O.Alt(func() O.Option[int] { return allocTwo })
		assertAllocs(t, 0, func() { hotUse(m(none)) })
	})
	t.Run("Let", func(t *testing.T) {
		m := O.Let(allocSetY, allocLetF)
		// class 2: the user setter returns a closure capturing its argument
		assertAllocs(t, 1, func() { hotUse(m(allocStateV)) })
	})
	t.Run("LetTo", func(t *testing.T) {
		m := O.LetTo(allocSetY, 3)
		assertAllocs(t, 0, func() { hotUse(m(allocStateV)) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := O.TraverseArray(hotK)
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(m(hotInput)) })
	})
	t.Run("SequenceArray", func(t *testing.T) {
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(O.SequenceArray(allocSomes)) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(O.Chain(hotK)(O.Some(1))) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(O.ChainFirst(hotK)(O.Some(1))) })
	})
	t.Run("Fold", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(O.Fold(hotZero, hotInc)(O.Some(1))) })
	})
	t.Run("GetOrElse", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(O.GetOrElse(hotZero)(O.None[int]())) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe4(O.Some(1), O.Map(hotInc), O.Chain(hotK), O.Map(hotInc), O.Chain(hotK)))
		})
	})
	t.Run("DoBindLet", func(t *testing.T) {
		setX := func(x int) func(allocState) allocState { return func(s allocState) allocState { s.X = x; return s } }
		setY := func(y int) func(allocState) allocState { return func(s allocState) allocState { s.Y = y; return s } }
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe3(
				O.Do(allocState{}),
				O.Bind(setX, func(s allocState) O.Option[int] { return O.Some(s.Y + 1) }),
				O.Let(setY, func(s allocState) int { return s.X * 2 }),
				O.ApS(setY, allocTwo),
			))
		})
	})
}
