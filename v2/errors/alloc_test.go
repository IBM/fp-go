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

package errors_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.
//
// The functions format with fmt.Errorf and must keep its semantics exactly,
// so the floor is what fmt.Errorf itself allocates for a plain closure
// (BenchmarkNative_OnSome_*): the formatted string and the *errorString
// (class 1: the result). The value is a small integer so that boxing it into
// an any does not allocate.

import (
	"fmt"
	"testing"

	E "github.com/IBM/fp-go/v2/errors"
)

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("OnSome_NoArgs", func(t *testing.T) {
		f := E.OnSome[int]("value %d")
		native := testing.AllocsPerRun(100, func() { hotUse(fmt.Errorf("value %d", 7)) })
		// class 1: the result of fmt.Errorf, same as the native closure
		assertAllocs(t, native, func() { hotUse(f(7)) })
	})
	t.Run("OnSome_Args", func(t *testing.T) {
		f := E.OnSome[int]("value %d in %s", "file")
		native := testing.AllocsPerRun(100, func() { hotUse(fmt.Errorf("value %d in %s", 7, "file")) })
		// class 1: the result of fmt.Errorf, same as the native closure
		assertAllocs(t, native, func() { hotUse(f(7)) })
	})
}

func TestAllocs_Build(t *testing.T) {
	native := testing.AllocsPerRun(100, func() { hotUse(fmt.Errorf("value %d", 7)) })
	t.Run("OnSome_NoArgs", func(t *testing.T) {
		// class 1: the result of fmt.Errorf, building the function is free
		assertAllocs(t, native, func() { hotUse(E.OnSome[int]("value %d")(7)) })
	})
}
