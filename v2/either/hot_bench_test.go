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

package either_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. The AltAll
// benchmarks replace the ones that lived in internal/common.

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
)

var (
	hotErr   = errors.New("bench")
	hotInput = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	hotAlts  = []E.Either[error, int]{
		E.Left[int](errors.New("error1")),
		E.Left[int](errors.New("error2")),
		E.Right[error](42),
		E.Right[error](100),
	}
	hotAllLeft = []E.Either[error, int]{
		E.Left[int](errors.New("error1")),
		E.Left[int](errors.New("error2")),
		E.Left[int](errors.New("error3")),
	}
	hotStart = E.Left[int](errors.New("start"))
)

//go:noinline
func hotUse[T any](_ T) {}

func hotInc(a int) int                    { return a + 1 }
func hotK(a int) E.Either[error, int]     { return E.Right[error](a + 1) }
func hotParse(s string) (int, error)      { return strconv.Atoi(s) }
func hotLeftK(a int) E.Either[error, int] { return E.Left[int](hotErr) }

func hotLoop(b *testing.B, f func()) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f()
	}
}

func BenchmarkHot_AltAllArray(b *testing.B) {
	m := E.AltAllArray(hotStart)
	hotLoop(b, func() { hotUse(m(hotAlts)) })
}

func BenchmarkHot_AltAllArray_AllLeft(b *testing.B) {
	m := E.AltAllArray(hotStart)
	hotLoop(b, func() { hotUse(m(hotAllLeft)) })
}

func BenchmarkHot_AltAllSeq(b *testing.B) {
	m := E.AltAllSeq(hotStart)
	hotLoop(b, func() { hotUse(m(slices.Values(hotAlts))) })
}

func BenchmarkHot_AltAllSeq_AllLeft(b *testing.B) {
	m := E.AltAllSeq(hotStart)
	hotLoop(b, func() { hotUse(m(slices.Values(hotAllLeft))) })
}

func BenchmarkHot_Map_Build(b *testing.B) {
	v := E.Right[error](1)
	hotLoop(b, func() { hotUse(E.Map[error](hotInc)(v)) })
}

func BenchmarkHot_Chain_Build(b *testing.B) {
	v := E.Right[error](1)
	hotLoop(b, func() { hotUse(E.Chain(hotK)(v)) })
}

func BenchmarkHot_Ap_Build(b *testing.B) {
	fab := E.Right[error](hotInc)
	fa := E.Right[error](1)
	hotLoop(b, func() { hotUse(E.Ap[int](fa)(fab)) })
}

func BenchmarkHot_Pipeline_Build(b *testing.B) {
	hotLoop(b, func() {
		hotUse(F.Pipe4(
			E.Right[error](1),
			E.Map[error](hotInc),
			E.Chain(hotK),
			E.Map[error](hotInc),
			E.Chain(hotK),
		))
	})
}

func BenchmarkHot_Left_Pipeline_Build(b *testing.B) {
	hotLoop(b, func() {
		hotUse(F.Pipe4(
			E.Left[int](hotErr),
			E.Map[error](hotInc),
			E.Chain(hotK),
			E.Map[error](hotInc),
			E.Chain(hotLeftK),
		))
	})
}

func BenchmarkHot_Eitherize(b *testing.B) {
	m := E.Eitherize1(hotParse)
	hotLoop(b, func() { hotUse(m("42")) })
}

func BenchmarkHot_TraverseArray10(b *testing.B) {
	m := E.TraverseArray(hotK)
	hotLoop(b, func() { hotUse(m(hotInput)) })
}

func BenchmarkHot_SequenceArray10(b *testing.B) {
	as := make([]E.Either[error, int], len(hotInput))
	for i, a := range hotInput {
		as[i] = E.Right[error](a)
	}
	hotLoop(b, func() { hotUse(E.SequenceArray(as)) })
}

func BenchmarkHot_DoBindLet(b *testing.B) {
	type state struct{ X, Y int }
	setX := func(x int) func(state) state { return func(s state) state { s.X = x; return s } }
	setY := func(y int) func(state) state { return func(s state) state { s.Y = y; return s } }
	hotLoop(b, func() {
		hotUse(F.Pipe2(
			E.Do[error](state{}),
			E.Bind(setX, func(s state) E.Either[error, int] { return E.Right[error](s.Y + 1) }),
			E.Let[error](setY, func(s state) int { return s.X * 2 }),
		))
	})
}
