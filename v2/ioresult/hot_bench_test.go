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

package ioresult_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"errors"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	ioresult "github.com/IBM/fp-go/v2/ioresult"
	"github.com/IBM/fp-go/v2/tailrec"
)

type hotState struct {
	X int
	Y int
}

var (
	errBench = errors.New("bench")
	hotInput = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
)

//go:noinline
func hotUse[T any](_ T) {}

func hotInc(a int) int { return a + 1 }

func hotK(a int) ioresult.IOResult[int] { return ioresult.Of(a + 1) }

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
		hotUse(ioresult.Of(i)())
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := ioresult.Map(hotInc)(ioresult.Of(1))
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
		m := ioresult.Map(hotInc)(ioresult.Of(i))
		hotUse(m())
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := ioresult.Chain(hotK)(ioresult.Of(1))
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
		m := ioresult.Chain(hotK)(ioresult.Of(i))
		hotUse(m())
	}
}

func BenchmarkHot_ChainFirst_Exec(b *testing.B) {
	m := ioresult.ChainFirst(hotK)(ioresult.Of(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := ioresult.Ap[int](ioresult.Of(1))(ioresult.Of(hotInc))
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
		m := ioresult.Ap[int](ioresult.Of(i))(ioresult.Of(hotInc))
		hotUse(m())
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		ioresult.Of(1),
		ioresult.Map(hotInc),
		ioresult.Chain(hotK),
		ioresult.Map(hotInc),
		ioresult.Chain(hotK),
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
			ioresult.Of(i),
			ioresult.Map(hotInc),
			ioresult.Chain(hotK),
			ioresult.Map(hotInc),
			ioresult.Chain(hotK),
		)
		hotUse(m())
	}
}

func BenchmarkHot_Left_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		ioresult.Left[int](errBench),
		ioresult.Map(hotInc),
		ioresult.Chain(hotK),
		ioresult.Map(hotInc),
		ioresult.Chain(hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		ioresult.Do(hotState{}),
		ioresult.Bind(hotSetX, func(s hotState) ioresult.IOResult[int] { return ioresult.Of(s.Y + 1) }),
		ioresult.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_TraverseArray10_Exec(b *testing.B) {
	m := ioresult.TraverseArray(hotK)(hotInput)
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
		m := ioresult.TraverseArray(hotK)(hotInput)
		hotUse(m())
	}
}

func hotCountdown(n int) ioresult.IOResult[tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return ioresult.Of(tailrec.Land[int](n))
	}
	return ioresult.Of(tailrec.Bounce[int](n - 1))
}

func BenchmarkHot_TailRec1000_Exec(b *testing.B) {
	m := ioresult.TailRec(hotCountdown)(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}
