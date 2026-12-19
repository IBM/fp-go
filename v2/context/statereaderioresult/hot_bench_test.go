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

package statereaderioresult_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"context"
	"errors"
	"testing"

	statereaderioresult "github.com/IBM/fp-go/v2/context/statereaderioresult"
	F "github.com/IBM/fp-go/v2/function"
)

type hotState struct {
	X int
	Y int
}

var (
	benchCtx = context.Background()
	errBench = errors.New("bench")
	hotInput = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
)

//go:noinline
func hotUse[T any](_ T) {}

func hotInc(a int) int { return a + 1 }

func hotK(a int) statereaderioresult.StateReaderIOResult[int, int] {
	return statereaderioresult.Of[int](a + 1)
}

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
		hotUse(statereaderioresult.Of[int](i)(0)(benchCtx)())
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := statereaderioresult.Map[int](hotInc)(statereaderioresult.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0)(benchCtx)())
	}
}

func BenchmarkHot_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := statereaderioresult.Map[int](hotInc)(statereaderioresult.Of[int](i))
		hotUse(m(0)(benchCtx)())
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := statereaderioresult.Chain[int](hotK)(statereaderioresult.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0)(benchCtx)())
	}
}

func BenchmarkHot_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := statereaderioresult.Chain[int](hotK)(statereaderioresult.Of[int](i))
		hotUse(m(0)(benchCtx)())
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := statereaderioresult.Ap[int](statereaderioresult.Of[int](1))(statereaderioresult.Of[int](hotInc))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0)(benchCtx)())
	}
}

func BenchmarkHot_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := statereaderioresult.Ap[int](statereaderioresult.Of[int](i))(statereaderioresult.Of[int](hotInc))
		hotUse(m(0)(benchCtx)())
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		statereaderioresult.Of[int](1),
		statereaderioresult.Map[int](hotInc),
		statereaderioresult.Chain[int](hotK),
		statereaderioresult.Map[int](hotInc),
		statereaderioresult.Chain[int](hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0)(benchCtx)())
	}
}

func BenchmarkHot_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := F.Pipe4(
			statereaderioresult.Of[int](i),
			statereaderioresult.Map[int](hotInc),
			statereaderioresult.Chain[int](hotK),
			statereaderioresult.Map[int](hotInc),
			statereaderioresult.Chain[int](hotK),
		)
		hotUse(m(0)(benchCtx)())
	}
}

func BenchmarkHot_Left_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		statereaderioresult.Left[int, int](errBench),
		statereaderioresult.Map[int](hotInc),
		statereaderioresult.Chain[int](hotK),
		statereaderioresult.Map[int](hotInc),
		statereaderioresult.Chain[int](hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0)(benchCtx)())
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		statereaderioresult.Do[int](hotState{}),
		statereaderioresult.Bind(hotSetX, func(s hotState) statereaderioresult.StateReaderIOResult[int, int] {
			return statereaderioresult.Of[int](s.Y + 1)
		}),
		statereaderioresult.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(0)(benchCtx)())
	}
}
