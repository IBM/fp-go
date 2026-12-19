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

package ioeither_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"errors"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	ioeither "github.com/IBM/fp-go/v2/ioeither"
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

func hotK(a int) ioeither.IOEither[error, int] { return ioeither.Of[error](a + 1) }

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
		hotUse(ioeither.Of[error](i)())
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := ioeither.Map[error](hotInc)(ioeither.Of[error](1))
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
		m := ioeither.Map[error](hotInc)(ioeither.Of[error](i))
		hotUse(m())
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := ioeither.Chain[error](hotK)(ioeither.Of[error](1))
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
		m := ioeither.Chain[error](hotK)(ioeither.Of[error](i))
		hotUse(m())
	}
}

func BenchmarkHot_ChainFirst_Exec(b *testing.B) {
	m := ioeither.ChainFirst[error](hotK)(ioeither.Of[error](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := ioeither.Ap[int](ioeither.Of[error](1))(ioeither.Of[error](hotInc))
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
		m := ioeither.Ap[int](ioeither.Of[error](i))(ioeither.Of[error](hotInc))
		hotUse(m())
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		ioeither.Of[error](1),
		ioeither.Map[error](hotInc),
		ioeither.Chain[error](hotK),
		ioeither.Map[error](hotInc),
		ioeither.Chain[error](hotK),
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
			ioeither.Of[error](i),
			ioeither.Map[error](hotInc),
			ioeither.Chain[error](hotK),
			ioeither.Map[error](hotInc),
			ioeither.Chain[error](hotK),
		)
		hotUse(m())
	}
}

func BenchmarkHot_Left_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		ioeither.Left[int](errBench),
		ioeither.Map[error](hotInc),
		ioeither.Chain[error](hotK),
		ioeither.Map[error](hotInc),
		ioeither.Chain[error](hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		ioeither.Do[error](hotState{}),
		ioeither.Bind(hotSetX, func(s hotState) ioeither.IOEither[error, int] { return ioeither.Of[error](s.Y + 1) }),
		ioeither.Let[error](hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_TraverseArray10_Exec(b *testing.B) {
	m := ioeither.TraverseArray[error](hotK)(hotInput)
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
		m := ioeither.TraverseArray[error](hotK)(hotInput)
		hotUse(m())
	}
}

func hotCountdown(n int) ioeither.IOEither[error, tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return ioeither.Of[error](tailrec.Land[int](n))
	}
	return ioeither.Of[error](tailrec.Bounce[int](n - 1))
}

func BenchmarkHot_TailRec1000_Exec(b *testing.B) {
	m := ioeither.TailRec(hotCountdown)(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}
