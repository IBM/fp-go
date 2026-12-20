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

package lazy_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	lazy "github.com/IBM/fp-go/v2/lazy"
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

func hotK(a int) lazy.Lazy[int] { return lazy.Of(a + 1) }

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
		hotUse(lazy.Of(i)())
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := lazy.Map(hotInc)(lazy.Of(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := lazy.Map(hotInc)(lazy.Of(i))
		hotUse(m())
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := lazy.Chain(hotK)(lazy.Of(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := lazy.Chain(hotK)(lazy.Of(i))
		hotUse(m())
	}
}

func BenchmarkHot_ChainFirst_Exec(b *testing.B) {
	m := lazy.ChainFirst(hotK)(lazy.Of(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := lazy.Ap[int](lazy.Of(1))(lazy.Of(hotInc))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := lazy.Ap[int](lazy.Of(i))(lazy.Of(hotInc))
		hotUse(m())
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		lazy.Of(1),
		lazy.Map(hotInc),
		lazy.Chain(hotK),
		lazy.Map(hotInc),
		lazy.Chain(hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := F.Pipe4(
			lazy.Of(i),
			lazy.Map(hotInc),
			lazy.Chain(hotK),
			lazy.Map(hotInc),
			lazy.Chain(hotK),
		)
		hotUse(m())
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		lazy.Do(hotState{}),
		lazy.Bind(hotSetX, func(s hotState) lazy.Lazy[int] { return lazy.Of(s.Y + 1) }),
		lazy.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_TraverseArray10_Exec(b *testing.B) {
	m := lazy.TraverseArray(hotK)(hotInput)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := lazy.TraverseArray(hotK)(hotInput)
		hotUse(m())
	}
}
