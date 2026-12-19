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

package lens_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/optics/lens"
)

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(hotInnerL.Get(hotSubject)) })
	})
	t.Run("Set", func(t *testing.T) {
		set := hotInnerL.Set(hotInner{Value: 2})
		assertAllocs(t, 0, func() { hotUse(set(hotSubject)) })
	})
	t.Run("ComposedGet", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(hotComposed.Get(hotSubject)) })
	})
	t.Run("ComposedSet", func(t *testing.T) {
		set := hotComposed.Set(2)
		assertAllocs(t, 0, func() { hotUse(set(hotSubject)) })
	})
	t.Run("Modify", func(t *testing.T) {
		m := L.Modify[hotOuter](hotInc)(hotComposed)
		assertAllocs(t, 0, func() { hotUse(m(hotSubject)) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Modify", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(L.Modify[hotOuter](hotInc)(hotComposed)(hotSubject)) })
	})
	t.Run("Compose", func(t *testing.T) {
		// class 3: the composed lens escapes; Get, Set and the record of the
		// uncurried setters are its three heap objects
		if got := testing.AllocsPerRun(100, func() {
			hotUse(F.Pipe1(hotInnerL, L.Compose[hotOuter](hotValueL)).Get(hotSubject))
		}); got > 3 {
			t.Errorf("allocs per run: got %v, want at most 3", got)
		}
	})
}
