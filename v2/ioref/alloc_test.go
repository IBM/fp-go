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

package ioref_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioref"
)

// kStatic is a Kleisli arrow that does not allocate by itself, so that the
// guards below only count what the library allocates.
var hotTwo = io.Of(2)

func kStatic(int) io.IO[int] { return hotTwo }

func kStaticR(int) func(int) io.IO[int] { return kStatic }

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	ref := ioref.MakeIORef(0)()
	t.Run("Read", func(t *testing.T) {
		m := ioref.Read(ref)
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Write", func(t *testing.T) {
		m := ioref.Write(1)(ref)
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("Modify", func(t *testing.T) {
		m := ioref.Modify(hotInc)(ref)
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("ModifyIOK", func(t *testing.T) {
		m := ioref.ModifyIOK(kStatic)(ref)
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
	t.Run("ModifyReaderIOK", func(t *testing.T) {
		m := ioref.ModifyReaderIOK(kStaticR)(ref)
		// class 3: m is opaque here, the IO returned by m(1) escapes
		assertAllocs(t, 1, func() { hotUse(m(1)()) })
	})
	t.Run("ModifyWithResult", func(t *testing.T) {
		m := ioref.ModifyWithResult(hotIncWithResult)(ref)
		assertAllocs(t, 0, func() { hotUse(m()) })
	})
}

func TestAllocs_Build(t *testing.T) {
	ref := ioref.MakeIORef(0)()
	t.Run("Write", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(ioref.Write(1)(ref)()) })
	})
	// Modify and ModifyIOK are derived from ModifyWithResult (Tier 2): building one allocates the
	// adapter closure that turns f into a pair-producing transformation. main allocated 3.
	t.Run("Modify", func(t *testing.T) {
		assertAllocs(t, 1, func() { hotUse(ioref.Modify(hotInc)(ref)()) })
	})
	t.Run("ModifyIOK", func(t *testing.T) {
		assertAllocs(t, 1, func() { hotUse(ioref.ModifyIOK(kStatic)(ref)()) })
	})
	t.Run("ModifyWithResult", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(ioref.ModifyWithResult(hotIncWithResult)(ref)()) })
	})
}
