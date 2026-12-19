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

package option_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	O "github.com/IBM/fp-go/v2/option"
)

var hotInput = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

//go:noinline
func hotUse[T any](_ T) {}

func hotInc(a int) int           { return a + 1 }
func hotK(a int) O.Option[int]   { return O.Some(a + 1) }
func hotNoneK(int) O.Option[int] { return O.None[int]() }
func hotZero() int               { return 0 }

func hotLoop(b *testing.B, f func()) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f()
	}
}

func BenchmarkHot_Map_Build(b *testing.B) {
	v := O.Some(1)
	hotLoop(b, func() { hotUse(O.Map(hotInc)(v)) })
}

func BenchmarkHot_Chain_Build(b *testing.B) {
	v := O.Some(1)
	hotLoop(b, func() { hotUse(O.Chain(hotK)(v)) })
}

func BenchmarkHot_ChainFirst_Build(b *testing.B) {
	v := O.Some(1)
	hotLoop(b, func() { hotUse(O.ChainFirst(hotK)(v)) })
}

func BenchmarkHot_Ap_Build(b *testing.B) {
	fab := O.Some(hotInc)
	fa := O.Some(1)
	hotLoop(b, func() { hotUse(O.Ap[int](fa)(fab)) })
}

func BenchmarkHot_Fold_Build(b *testing.B) {
	v := O.Some(1)
	hotLoop(b, func() { hotUse(O.Fold(hotZero, hotInc)(v)) })
}

func BenchmarkHot_GetOrElse_Build(b *testing.B) {
	v := O.None[int]()
	hotLoop(b, func() { hotUse(O.GetOrElse(hotZero)(v)) })
}

func BenchmarkHot_Pipeline_Build(b *testing.B) {
	hotLoop(b, func() {
		hotUse(F.Pipe4(
			O.Some(1),
			O.Map(hotInc),
			O.Chain(hotK),
			O.Map(hotInc),
			O.Chain(hotK),
		))
	})
}

func BenchmarkHot_None_Pipeline_Build(b *testing.B) {
	hotLoop(b, func() {
		hotUse(F.Pipe4(
			O.None[int](),
			O.Map(hotInc),
			O.Chain(hotK),
			O.Map(hotInc),
			O.Chain(hotNoneK),
		))
	})
}

func BenchmarkHot_TraverseArray10(b *testing.B) {
	m := O.TraverseArray(hotK)
	hotLoop(b, func() { hotUse(m(hotInput)) })
}

func BenchmarkHot_SequenceArray10(b *testing.B) {
	as := make([]O.Option[int], len(hotInput))
	for i, a := range hotInput {
		as[i] = O.Some(a)
	}
	hotLoop(b, func() { hotUse(O.SequenceArray(as)) })
}

func BenchmarkHot_DoBindLet(b *testing.B) {
	type state struct{ X, Y int }
	setX := func(x int) func(state) state { return func(s state) state { s.X = x; return s } }
	setY := func(y int) func(state) state { return func(s state) state { s.Y = y; return s } }
	hotLoop(b, func() {
		hotUse(F.Pipe2(
			O.Do(state{}),
			O.Bind(setX, func(s state) O.Option[int] { return O.Some(s.Y + 1) }),
			O.Let(setY, func(s state) int { return s.X * 2 }),
		))
	})
}
