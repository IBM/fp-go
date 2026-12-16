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

package array_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code.

import (
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/ord"
)

var (
	hotSmall = A.MakeBy(10, F.Identity[int])
	hotLarge = A.MakeBy(1000, F.Identity[int])
	hotEmpty = []int{}
	hotNest  = A.MakeBy(10, func(i int) []int { return A.MakeBy(i, F.Identity[int]) })
)

//go:noinline
func hotUse[T any](_ T) {}

func hotInc(a int) int      { return a + 1 }
func hotEven(a int) bool    { return a%2 == 0 }
func hotPair(a int) []int   { return []int{a, a} }
func hotSum(acc, a int) int { return acc + a }
func hotHalf(a int) O.Option[int] {
	if a%2 == 0 {
		return O.Some(a / 2)
	}
	return O.None[int]()
}

func hotLoop(b *testing.B, f func()) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f()
	}
}

func BenchmarkHot_Map10(b *testing.B) {
	m := A.Map(hotInc)
	hotLoop(b, func() { hotUse(m(hotSmall)) })
}

func BenchmarkHot_Map1000(b *testing.B) {
	m := A.Map(hotInc)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Map_Build(b *testing.B) {
	hotLoop(b, func() { hotUse(A.Map(hotInc)(hotSmall)) })
}

func BenchmarkHot_MapEmpty(b *testing.B) {
	m := A.Map(hotInc)
	hotLoop(b, func() { hotUse(m(hotEmpty)) })
}

func BenchmarkHot_Chain10(b *testing.B) {
	m := A.Chain(hotPair)
	hotLoop(b, func() { hotUse(m(hotSmall)) })
}

func BenchmarkHot_Chain1000(b *testing.B) {
	m := A.Chain(hotPair)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Filter1000(b *testing.B) {
	m := A.Filter(hotEven)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_FilterMap1000(b *testing.B) {
	m := A.FilterMap(hotHalf)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Partition1000(b *testing.B) {
	m := A.Partition(hotEven)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Reduce1000(b *testing.B) {
	m := A.Reduce(hotSum, 0)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Fold1000(b *testing.B) {
	m := A.Fold(N.MonoidSum[int]())
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_FoldMap1000(b *testing.B) {
	m := A.FoldMap[int](N.MonoidSum[int]())(hotInc)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Flatten(b *testing.B) {
	hotLoop(b, func() { hotUse(A.Flatten(hotNest)) })
}

func BenchmarkHot_HeadLast(b *testing.B) {
	hotLoop(b, func() {
		hotUse(A.Head(hotSmall))
		hotUse(A.Last(hotSmall))
	})
}

func BenchmarkHot_Lookup(b *testing.B) {
	m := A.Lookup[int](5)
	hotLoop(b, func() { hotUse(m(hotSmall)) })
}

func BenchmarkHot_Uniq1000(b *testing.B) {
	m := A.Uniq(func(a int) int { return a % 10 })
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Sort1000(b *testing.B) {
	m := A.Sort(ord.FromStrictCompare[int]())
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_TraverseOption10(b *testing.B) {
	m := O.TraverseArray(O.Some[int])
	hotLoop(b, func() { hotUse(m(hotSmall)) })
}

func BenchmarkHot_Pipeline1000(b *testing.B) {
	hotLoop(b, func() {
		hotUse(F.Pipe3(
			hotLarge,
			A.Map(hotInc),
			A.Filter(hotEven),
			A.Reduce(hotSum, 0),
		))
	})
}
