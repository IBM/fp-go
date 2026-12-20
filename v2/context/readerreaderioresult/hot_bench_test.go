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

package readerreaderioresult_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"context"
	"errors"
	"testing"

	readerreaderioresult "github.com/IBM/fp-go/v2/context/readerreaderioresult"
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

func hotK(a int) readerreaderioresult.ReaderReaderIOResult[int, int] {
	return readerreaderioresult.Of[int](a + 1)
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
		hotUse(readerreaderioresult.Of[int](i)(1)(benchCtx)())
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := readerreaderioresult.Map[int](hotInc)(readerreaderioresult.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerreaderioresult.Map[int](hotInc)(readerreaderioresult.Of[int](i))
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := readerreaderioresult.Chain[int](hotK)(readerreaderioresult.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerreaderioresult.Chain[int](hotK)(readerreaderioresult.Of[int](i))
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_ChainFirst_Exec(b *testing.B) {
	m := readerreaderioresult.ChainFirst[int](hotK)(readerreaderioresult.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := readerreaderioresult.Ap[int](readerreaderioresult.Of[int](1))(readerreaderioresult.Of[int](hotInc))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerreaderioresult.Ap[int](readerreaderioresult.Of[int](i))(readerreaderioresult.Of[int](hotInc))
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		readerreaderioresult.Of[int](1),
		readerreaderioresult.Map[int](hotInc),
		readerreaderioresult.Chain[int](hotK),
		readerreaderioresult.Map[int](hotInc),
		readerreaderioresult.Chain[int](hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := F.Pipe4(
			readerreaderioresult.Of[int](i),
			readerreaderioresult.Map[int](hotInc),
			readerreaderioresult.Chain[int](hotK),
			readerreaderioresult.Map[int](hotInc),
			readerreaderioresult.Chain[int](hotK),
		)
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_Left_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		readerreaderioresult.Left[int, int](errBench),
		readerreaderioresult.Map[int](hotInc),
		readerreaderioresult.Chain[int](hotK),
		readerreaderioresult.Map[int](hotInc),
		readerreaderioresult.Chain[int](hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		readerreaderioresult.Do[int](hotState{}),
		readerreaderioresult.Bind(hotSetX, func(s hotState) readerreaderioresult.ReaderReaderIOResult[int, int] {
			return readerreaderioresult.Of[int](s.Y + 1)
		}),
		readerreaderioresult.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_TraverseArray10_Exec(b *testing.B) {
	m := readerreaderioresult.TraverseArray[int](hotK)(hotInput)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(benchCtx)())
	}
}

func BenchmarkHot_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerreaderioresult.TraverseArray[int](hotK)(hotInput)
		hotUse(m(1)(benchCtx)())
	}
}

func hotCountdown(n int) readerreaderioresult.ReaderReaderIOResult[int, tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return readerreaderioresult.Of[int](tailrec.Land[int](n))
	}
	return readerreaderioresult.Of[int](tailrec.Bounce[int](n - 1))
}

func BenchmarkHot_TailRec1000_Exec(b *testing.B) {
	m := readerreaderioresult.TailRec(hotCountdown)(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(benchCtx)())
	}
}
