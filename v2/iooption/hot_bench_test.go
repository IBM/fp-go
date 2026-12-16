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

package iooption_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	iooption "github.com/IBM/fp-go/v2/iooption"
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

func hotK(a int) iooption.IOOption[int] { return iooption.Of(a + 1) }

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
		hotUse(iooption.Of(i)())
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := iooption.Map(hotInc)(iooption.Of(1))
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
		m := iooption.Map(hotInc)(iooption.Of(i))
		hotUse(m())
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := iooption.Chain(hotK)(iooption.Of(1))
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
		m := iooption.Chain(hotK)(iooption.Of(i))
		hotUse(m())
	}
}

func BenchmarkHot_ChainFirst_Exec(b *testing.B) {
	m := iooption.ChainFirst(hotK)(iooption.Of(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := iooption.Ap[int](iooption.Of(1))(iooption.Of(hotInc))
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
		m := iooption.Ap[int](iooption.Of(i))(iooption.Of(hotInc))
		hotUse(m())
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		iooption.Of(1),
		iooption.Map(hotInc),
		iooption.Chain(hotK),
		iooption.Map(hotInc),
		iooption.Chain(hotK),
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
			iooption.Of(i),
			iooption.Map(hotInc),
			iooption.Chain(hotK),
			iooption.Map(hotInc),
			iooption.Chain(hotK),
		)
		hotUse(m())
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		iooption.Do(hotState{}),
		iooption.Bind(hotSetX, func(s hotState) iooption.IOOption[int] { return iooption.Of(s.Y + 1) }),
		iooption.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_TraverseArray10_Exec(b *testing.B) {
	m := iooption.TraverseArray(hotK)(hotInput)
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
		m := iooption.TraverseArray(hotK)(hotInput)
		hotUse(m())
	}
}

func hotCountdown(n int) iooption.IOOption[tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return iooption.Of(tailrec.Land[int](n))
	}
	return iooption.Of(tailrec.Bounce[int](n - 1))
}

func BenchmarkHot_TailRec1000_Exec(b *testing.B) {
	m := iooption.TailRec(hotCountdown)(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}
