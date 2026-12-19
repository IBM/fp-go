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

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go: loops over slices with
// pre-sized results, a map for Uniq, slices.Clone + slices.Sort for Sort,
// slices.Concat for Flatten and (A, bool) pairs for Option results. They
// define the floor that the library is measured against.

import (
	"slices"
	"testing"
)

func nativeHalf(a int) (int, bool) {
	if a%2 == 0 {
		return a / 2, true
	}
	return 0, false
}

func nativeMap(f func(int) int) func([]int) []int {
	return func(as []int) []int {
		out := make([]int, len(as))
		for i, a := range as {
			out[i] = f(a)
		}
		return out
	}
}

func nativeFilter(pred func(int) bool) func([]int) []int {
	return func(as []int) []int {
		out := make([]int, 0, len(as))
		for _, a := range as {
			if pred(a) {
				out = append(out, a)
			}
		}
		return out
	}
}

func nativeReduce(f func(int, int) int, initial int) func([]int) int {
	return func(as []int) int {
		acc := initial
		for _, a := range as {
			acc = f(acc, a)
		}
		return acc
	}
}

func BenchmarkNative_Map10(b *testing.B) {
	m := nativeMap(hotInc)
	hotLoop(b, func() { hotUse(m(hotSmall)) })
}

func BenchmarkNative_Map1000(b *testing.B) {
	m := nativeMap(hotInc)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_Map_Build(b *testing.B) {
	hotLoop(b, func() { hotUse(nativeMap(hotInc)(hotSmall)) })
}

func BenchmarkNative_MapEmpty(b *testing.B) {
	m := nativeMap(hotInc)
	hotLoop(b, func() { hotUse(m(hotEmpty)) })
}

func nativeChain(f func(int) []int) func([]int) []int {
	return func(as []int) []int {
		var out []int
		for _, a := range as {
			out = append(out, f(a)...)
		}
		return out
	}
}

func BenchmarkNative_Chain10(b *testing.B) {
	m := nativeChain(hotPair)
	hotLoop(b, func() { hotUse(m(hotSmall)) })
}

func BenchmarkNative_Chain1000(b *testing.B) {
	m := nativeChain(hotPair)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_Filter1000(b *testing.B) {
	m := nativeFilter(hotEven)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_FilterMap1000(b *testing.B) {
	m := func(as []int) []int {
		out := make([]int, 0, len(as))
		for _, a := range as {
			if v, ok := nativeHalf(a); ok {
				out = append(out, v)
			}
		}
		return out
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_Partition1000(b *testing.B) {
	m := func(as []int) ([]int, []int) {
		left := make([]int, 0, len(as))
		right := make([]int, 0, len(as))
		for _, a := range as {
			if hotEven(a) {
				right = append(right, a)
			} else {
				left = append(left, a)
			}
		}
		return left, right
	}
	hotLoop(b, func() {
		left, right := m(hotLarge)
		hotUse(left)
		hotUse(right)
	})
}

func BenchmarkNative_Reduce1000(b *testing.B) {
	m := nativeReduce(hotSum, 0)
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_Fold1000(b *testing.B) {
	m := func(as []int) int {
		sum := 0
		for _, a := range as {
			sum += a
		}
		return sum
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_FoldMap1000(b *testing.B) {
	m := func(as []int) int {
		sum := 0
		for _, a := range as {
			sum += hotInc(a)
		}
		return sum
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_Flatten(b *testing.B) {
	hotLoop(b, func() { hotUse(slices.Concat(hotNest...)) })
}

func BenchmarkNative_HeadLast(b *testing.B) {
	head := func(as []int) (int, bool) {
		if len(as) == 0 {
			return 0, false
		}
		return as[0], true
	}
	last := func(as []int) (int, bool) {
		if len(as) == 0 {
			return 0, false
		}
		return as[len(as)-1], true
	}
	hotLoop(b, func() {
		h, hok := head(hotSmall)
		hotUse(h)
		hotUse(hok)
		l, lok := last(hotSmall)
		hotUse(l)
		hotUse(lok)
	})
}

func BenchmarkNative_Lookup(b *testing.B) {
	idx := 5
	m := func(as []int) (int, bool) {
		if idx < 0 || idx >= len(as) {
			return 0, false
		}
		return as[idx], true
	}
	hotLoop(b, func() {
		a, ok := m(hotSmall)
		hotUse(a)
		hotUse(ok)
	})
}

func BenchmarkNative_Uniq1000(b *testing.B) {
	key := func(a int) int { return a % 10 }
	m := func(as []int) []int {
		seen := make(map[int]struct{})
		out := make([]int, 0, len(as))
		for _, a := range as {
			k := key(a)
			if _, has := seen[k]; has {
				continue
			}
			seen[k] = struct{}{}
			out = append(out, a)
		}
		return out
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_Sort1000(b *testing.B) {
	m := func(as []int) []int {
		if len(as) < 2 {
			return as
		}
		out := slices.Clone(as)
		slices.Sort(out)
		return out
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_TraverseOption10(b *testing.B) {
	some := func(a int) (int, bool) { return a, true }
	m := func(as []int) ([]int, bool) {
		out := make([]int, len(as))
		for i, a := range as {
			v, ok := some(a)
			if !ok {
				return nil, false
			}
			out[i] = v
		}
		return out, true
	}
	hotLoop(b, func() {
		as, ok := m(hotSmall)
		hotUse(as)
		hotUse(ok)
	})
}

func BenchmarkNative_Pipeline1000(b *testing.B) {
	hotLoop(b, func() {
		hotUse(nativeReduce(hotSum, 0)(nativeFilter(hotEven)(nativeMap(hotInc)(hotLarge))))
	})
}
