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

package record_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code.

import (
	"strconv"
	"testing"

	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/ord"
	R "github.com/IBM/fp-go/v2/record"
	SG "github.com/IBM/fp-go/v2/semigroup"
)

func hotRecord(n int) map[string]int {
	r := make(map[string]int, n)
	for i := range n {
		r[strconv.Itoa(i)] = i
	}
	return r
}

var (
	hotSmall = hotRecord(10)
	hotLarge = hotRecord(1000)
	hotOther = hotRecord(500)
	hotOrd   = ord.FromStrictCompare[string]()
)

//go:noinline
func hotUse[T any](_ T) {}

func hotInc(a int) int      { return a + 1 }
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
	m := R.Map[string](hotInc)
	hotLoop(b, func() { hotUse(m(hotSmall)) })
}

func BenchmarkHot_Map1000(b *testing.B) {
	m := R.Map[string](hotInc)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_FilterMap1000(b *testing.B) {
	m := R.FilterMap[string](hotHalf)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Reduce1000(b *testing.B) {
	m := R.Reduce[string](hotSum, 0)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_ReduceOrd1000(b *testing.B) {
	m := R.ReduceOrd[int, int](hotOrd)(hotSum, 0)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Fold1000(b *testing.B) {
	m := R.Fold[string](N.MonoidSum[int]())
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Keys1000(b *testing.B) {
	hotLoop(b, func() { hotUse(R.Keys(hotLarge)) })
}

func BenchmarkHot_KeysOrd1000(b *testing.B) {
	m := R.KeysOrd[int](hotOrd)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Values1000(b *testing.B) {
	hotLoop(b, func() { hotUse(R.Values(hotLarge)) })
}

func BenchmarkHot_Collect1000(b *testing.B) {
	m := R.Collect(func(k string, v int) int { return v + len(k) })
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_Union(b *testing.B) {
	m := R.Union[string](SG.Last[int]())(hotOther)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkHot_TraverseOption10(b *testing.B) {
	m := O.TraverseRecord[string](O.Some[int])
	hotLoop(b, func() { hotUse(m(hotSmall)) })
}
