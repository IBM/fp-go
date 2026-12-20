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

package readerresult_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"context"
	"errors"
	"testing"

	readerresult "github.com/IBM/fp-go/v2/context/readerresult"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/tailrec"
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

func hotK(a int) readerresult.ReaderResult[int] { return readerresult.Of(a + 1) }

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
		hotUse(readerresult.Of(i)(benchCtx))
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := readerresult.Map(hotInc)(readerresult.Of(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerresult.Map(hotInc)(readerresult.Of(i))
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := readerresult.Chain(hotK)(readerresult.Of(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerresult.Chain(hotK)(readerresult.Of(i))
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_ChainFirst_Exec(b *testing.B) {
	m := readerresult.ChainFirst(hotK)(readerresult.Of(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := readerresult.Ap[int, int](readerresult.Of(1))(readerresult.Of(hotInc))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerresult.Ap[int, int](readerresult.Of(i))(readerresult.Of(hotInc))
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		readerresult.Of(1),
		readerresult.Map(hotInc),
		readerresult.Chain(hotK),
		readerresult.Map(hotInc),
		readerresult.Chain(hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := F.Pipe4(
			readerresult.Of(i),
			readerresult.Map(hotInc),
			readerresult.Chain(hotK),
			readerresult.Map(hotInc),
			readerresult.Chain(hotK),
		)
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_Left_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		readerresult.Left[int](errBench),
		readerresult.Map(hotInc),
		readerresult.Chain(hotK),
		readerresult.Map(hotInc),
		readerresult.Chain(hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		readerresult.Do(hotState{}),
		readerresult.Bind(hotSetX, func(s hotState) readerresult.ReaderResult[int] { return readerresult.Of(s.Y + 1) }),
		readerresult.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_TraverseArray10_Exec(b *testing.B) {
	m := readerresult.TraverseArray(hotK)(hotInput)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(benchCtx))
	}
}

func BenchmarkHot_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerresult.TraverseArray(hotK)(hotInput)
		hotUse(m(benchCtx))
	}
}

func hotCountdown(n int) readerresult.ReaderResult[tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return readerresult.Of(tailrec.Land[int](n))
	}
	return readerresult.Of(tailrec.Bounce[int](n - 1))
}

func BenchmarkHot_TailRec1000_Exec(b *testing.B) {
	m := readerresult.TailRec(hotCountdown)(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(benchCtx))
	}
}
