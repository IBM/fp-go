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

package readerioresult_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"errors"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	readerioresult "github.com/IBM/fp-go/v2/readerioresult"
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

func hotK(a int) readerioresult.ReaderIOResult[int, int] { return readerioresult.Of[int](a + 1) }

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
		hotUse(readerioresult.Of[int](i)(1)())
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := readerioresult.Map[int](hotInc)(readerioresult.Of[int](1))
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
		m := readerioresult.Map[int](hotInc)(readerioresult.Of[int](i))
		hotUse(m(1)())
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := readerioresult.Chain[int](hotK)(readerioresult.Of[int](1))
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
		m := readerioresult.Chain[int](hotK)(readerioresult.Of[int](i))
		hotUse(m(1)())
	}
}

func BenchmarkHot_ChainFirst_Exec(b *testing.B) {
	m := readerioresult.ChainFirst[int](hotK)(readerioresult.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := readerioresult.Ap[int](readerioresult.Of[int](1))(readerioresult.Of[int](hotInc))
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
		m := readerioresult.Ap[int](readerioresult.Of[int](i))(readerioresult.Of[int](hotInc))
		hotUse(m(1)())
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		readerioresult.Of[int](1),
		readerioresult.Map[int](hotInc),
		readerioresult.Chain[int](hotK),
		readerioresult.Map[int](hotInc),
		readerioresult.Chain[int](hotK),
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
			readerioresult.Of[int](i),
			readerioresult.Map[int](hotInc),
			readerioresult.Chain[int](hotK),
			readerioresult.Map[int](hotInc),
			readerioresult.Chain[int](hotK),
		)
		hotUse(m(1)())
	}
}

func BenchmarkHot_Left_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		readerioresult.Left[int, int](errBench),
		readerioresult.Map[int](hotInc),
		readerioresult.Chain[int](hotK),
		readerioresult.Map[int](hotInc),
		readerioresult.Chain[int](hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		readerioresult.Do[int](hotState{}),
		readerioresult.Bind(hotSetX, func(s hotState) readerioresult.ReaderIOResult[int, int] { return readerioresult.Of[int](s.Y + 1) }),
		readerioresult.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_TraverseArray10_Exec(b *testing.B) {
	m := readerioresult.TraverseArray[int](hotK)(hotInput)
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
		m := readerioresult.TraverseArray[int](hotK)(hotInput)
		hotUse(m(1)())
	}
}

func hotCountdown(n int) readerioresult.ReaderIOResult[int, tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return readerioresult.Of[int](tailrec.Land[int](n))
	}
	return readerioresult.Of[int](tailrec.Bounce[int](n - 1))
}

func BenchmarkHot_TailRec1000_Exec(b *testing.B) {
	m := readerioresult.TailRec(hotCountdown)(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}
