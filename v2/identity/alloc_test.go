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

package identity_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	identity "github.com/IBM/fp-go/v2/identity"
)

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		m := identity.Map(hotInc)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := identity.Chain(hotK)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := identity.ChainFirst(hotK)
		assertAllocs(t, 0, func() { hotUse(m(1)) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := identity.Ap[int](1)
		assertAllocs(t, 0, func() { hotUse(m(hotInc)) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Flow2(
			identity.Bind(hotSetX, func(s hotState) int { return s.Y + 1 }),
			identity.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2: hotSetX and hotSetY each return a closure capturing their argument
		assertAllocs(t, 2, func() { hotUse(m(identity.Do(hotState{}))) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(identity.Map(hotInc)(identity.Of(1))) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(identity.Chain(hotK)(identity.Of(1))) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(identity.ChainFirst(hotK)(identity.Of(1))) })
	})
	t.Run("Ap", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(identity.Ap[int](1)(hotInc)) })
	})
	t.Run("Flap", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(identity.Flap[int](1)(hotInc)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe4(identity.Of(1), identity.Map(hotInc), identity.Chain(hotK), identity.Map(hotInc), identity.Chain(hotK)))
		})
	})
	t.Run("DoBindLet", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe2(
				identity.Do(hotState{}),
				identity.Bind(hotSetX, func(s hotState) int { return s.Y + 1 }),
				identity.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
			))
		})
	})
	t.Run("ApS", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(identity.ApS(hotSetX, 2)(hotState{})) })
	})
}
