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

package readerreaderioeither_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"errors"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	readerreaderioeither "github.com/IBM/fp-go/v2/readerreaderioeither"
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

func hotK(a int) readerreaderioeither.ReaderReaderIOEither[int, int, error, int] {
	return readerreaderioeither.Of[int, int, error](a + 1)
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
		hotUse(readerreaderioeither.Of[int, int, error](i)(1)(1)())
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := readerreaderioeither.Map[int, int, error](hotInc)(readerreaderioeither.Of[int, int, error](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerreaderioeither.Map[int, int, error](hotInc)(readerreaderioeither.Of[int, int, error](i))
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := readerreaderioeither.Chain[int, int, error](hotK)(readerreaderioeither.Of[int, int, error](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerreaderioeither.Chain[int, int, error](hotK)(readerreaderioeither.Of[int, int, error](i))
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_ChainFirst_Exec(b *testing.B) {
	m := readerreaderioeither.ChainFirst[int, int, error](hotK)(readerreaderioeither.Of[int, int, error](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := readerreaderioeither.Ap[int](readerreaderioeither.Of[int, int, error](1))(readerreaderioeither.Of[int, int, error](hotInc))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerreaderioeither.Ap[int](readerreaderioeither.Of[int, int, error](i))(readerreaderioeither.Of[int, int, error](hotInc))
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		readerreaderioeither.Of[int, int, error](1),
		readerreaderioeither.Map[int, int, error](hotInc),
		readerreaderioeither.Chain[int, int, error](hotK),
		readerreaderioeither.Map[int, int, error](hotInc),
		readerreaderioeither.Chain[int, int, error](hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := F.Pipe4(
			readerreaderioeither.Of[int, int, error](i),
			readerreaderioeither.Map[int, int, error](hotInc),
			readerreaderioeither.Chain[int, int, error](hotK),
			readerreaderioeither.Map[int, int, error](hotInc),
			readerreaderioeither.Chain[int, int, error](hotK),
		)
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_Left_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		readerreaderioeither.Left[int, int, int](errBench),
		readerreaderioeither.Map[int, int, error](hotInc),
		readerreaderioeither.Chain[int, int, error](hotK),
		readerreaderioeither.Map[int, int, error](hotInc),
		readerreaderioeither.Chain[int, int, error](hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		readerreaderioeither.Do[int, int, error](hotState{}),
		readerreaderioeither.Bind(hotSetX, func(s hotState) readerreaderioeither.ReaderReaderIOEither[int, int, error, int] {
			return readerreaderioeither.Of[int, int, error](s.Y + 1)
		}),
		readerreaderioeither.Let[int, int, error](hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_TraverseArray10_Exec(b *testing.B) {
	m := readerreaderioeither.TraverseArray[int, int, error](hotK)(hotInput)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(1)())
	}
}

func BenchmarkHot_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readerreaderioeither.TraverseArray[int, int, error](hotK)(hotInput)
		hotUse(m(1)(1)())
	}
}

func hotCountdown(n int) readerreaderioeither.ReaderReaderIOEither[int, int, error, tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return readerreaderioeither.Of[int, int, error](tailrec.Land[int](n))
	}
	return readerreaderioeither.Of[int, int, error](tailrec.Bounce[int](n - 1))
}

func BenchmarkHot_TailRec1000_Exec(b *testing.B) {
	m := readerreaderioeither.TailRec(hotCountdown)(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)(1)())
	}
}
