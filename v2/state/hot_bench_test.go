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

package state_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	state "github.com/IBM/fp-go/v2/state"
)

type hotState struct {
	X int
	Y int
}

var (
	hotInput = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
)

//go:noinline
func hotUse[T any](_ T) {}

func hotInc(a int) int { return a + 1 }

func hotK(a int) state.State[int, int] { return state.Of[int](a + 1) }

func hotSetX(x int) func(hotState) hotState {
	return func(s hotState) hotState { s.X = x; return s }
}

func hotSetY(y int) func(hotState) hotState {
	return func(s hotState) hotState { s.Y = y; return s }
}

func BenchmarkHot_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(state.Of[int](i)(0))
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := state.Map[int](hotInc)(state.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0))
	}
}

func BenchmarkHot_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := state.Map[int](hotInc)(state.Of[int](i))
		hotUse(m(0))
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := state.Chain[int](hotK)(state.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0))
	}
}

func BenchmarkHot_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := state.Chain[int](hotK)(state.Of[int](i))
		hotUse(m(0))
	}
}

func BenchmarkHot_ChainFirst_Exec(b *testing.B) {
	m := state.ChainFirst[int](hotK)(state.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0))
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := state.Ap[int](state.Of[int](1))(state.Of[int](hotInc))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0))
	}
}

func BenchmarkHot_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := state.Ap[int](state.Of[int](i))(state.Of[int](hotInc))
		hotUse(m(0))
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		state.Of[int](1),
		state.Map[int](hotInc),
		state.Chain[int](hotK),
		state.Map[int](hotInc),
		state.Chain[int](hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0))
	}
}

func BenchmarkHot_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := F.Pipe4(
			state.Of[int](i),
			state.Map[int](hotInc),
			state.Chain[int](hotK),
			state.Map[int](hotInc),
			state.Chain[int](hotK),
		)
		hotUse(m(0))
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		state.Do[int](hotState{}),
		state.Bind(hotSetX, func(s hotState) state.State[int, int] { return state.Of[int](s.Y + 1) }),
		state.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0))
	}
}
