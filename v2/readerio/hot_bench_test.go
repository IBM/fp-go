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

package readerio_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	readerio "github.com/IBM/fp-go/v2/readerio"
	"github.com/IBM/fp-go/v2/tailrec"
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

func hotK(a int) readerio.ReaderIO[int, int] { return readerio.Of[int](a + 1) }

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
		hotUse(readerio.Of[int](i)(1)())
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := readerio.Map[int](hotInc)(readerio.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerio.Map[int](hotInc)(readerio.Of[int](i))
		hotUse(m(1)())
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := readerio.Chain[int](hotK)(readerio.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerio.Chain[int](hotK)(readerio.Of[int](i))
		hotUse(m(1)())
	}
}

func BenchmarkHot_ChainFirst_Exec(b *testing.B) {
	m := readerio.ChainFirst[int](hotK)(readerio.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := readerio.Ap[int](readerio.Of[int](1))(readerio.Of[int](hotInc))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerio.Ap[int](readerio.Of[int](i))(readerio.Of[int](hotInc))
		hotUse(m(1)())
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		readerio.Of[int](1),
		readerio.Map[int](hotInc),
		readerio.Chain[int](hotK),
		readerio.Map[int](hotInc),
		readerio.Chain[int](hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := F.Pipe4(
			readerio.Of[int](i),
			readerio.Map[int](hotInc),
			readerio.Chain[int](hotK),
			readerio.Map[int](hotInc),
			readerio.Chain[int](hotK),
		)
		hotUse(m(1)())
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		readerio.Do[int](hotState{}),
		readerio.Bind(hotSetX, func(s hotState) readerio.ReaderIO[int, int] { return readerio.Of[int](s.Y + 1) }),
		readerio.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_TraverseArray10_Exec(b *testing.B) {
	m := readerio.TraverseArray[int](hotK)(hotInput)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerio.TraverseArray[int](hotK)(hotInput)
		hotUse(m(1)())
	}
}

func hotCountdown(n int) readerio.ReaderIO[int, tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return readerio.Of[int](tailrec.Land[int](n))
	}
	return readerio.Of[int](tailrec.Bounce[int](n - 1))
}

func BenchmarkHot_TailRec1000_Exec(b *testing.B) {
	m := readerio.TailRec(hotCountdown)(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}
