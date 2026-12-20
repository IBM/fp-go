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

package io_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	io "github.com/IBM/fp-go/v2/io"
)

// kStatic is a Kleisli arrow that does not allocate by itself, so that the
// guards below only count what the library allocates.
var hotTwo = io.Of(2)

func kStatic(int) io.IO[int] { return hotTwo }

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		m := io.Map(hotInc)(io.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := io.Chain(kStatic)(io.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := io.ChainFirst(kStatic)(io.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(io.Of(1), io.Map(hotInc), io.Chain(kStatic), io.Map(hotInc), io.Chain(kStatic))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			io.Do(hotState{}),
			io.Bind(hotSetX, func(hotState) io.IO[int] { return hotTwo }),
			io.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 2: hotSetX and hotSetY each return a closure capturing their argument
		assertAllocs(t, 2, func() { hotUse(m()) })
	})
	t.Run("ApSeq", func(t *testing.T) {
		m := io.ApSeq[int](io.Of(1))(io.Of(hotInc))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("MapTo", func(t *testing.T) {
		m := io.MapTo[int](2)(io.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("ChainTo", func(t *testing.T) {
		m := io.ChainTo[int](io.Of(2))(io.Of(1))
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("TraverseArraySeq", func(t *testing.T) {
		m := io.TraverseArraySeq(hotK)(hotInput)
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(m()) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := io.Ap[int](io.Of(1))(io.Of(hotInc))
		// class 4: the shared result slot and the goroutine closure
		assertAllocs(t, 2, func() { hotUse(m()) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := io.TraverseArray(hotK)(hotInput)
		// class 1 + 4: result slice, shared state and the one method value all goroutines start from
		assertAllocs(t, 3, func() { hotUse(m()) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(io.Map(hotInc)(io.Of(1))()) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(io.Chain(hotK)(io.Of(1))()) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(io.ChainFirst(hotK)(io.Of(1))()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe4(io.Of(1), io.Map(hotInc), io.Chain(hotK), io.Map(hotInc), io.Chain(hotK))())
		})
	})
	t.Run("MapTo", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(io.MapTo[int](2)(io.Of(1))()) })
	})
	t.Run("Flap", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(io.Flap[int](1)(io.Of(hotInc))()) })
	})
}
