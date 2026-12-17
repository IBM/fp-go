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

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go: range loops over maps
// into pre-sized maps and slices, slices.Sort on the collected keys for the
// ordered variants, maps.Copy for a right-biased Union and (A, bool) pairs
// for Option results. They define the floor that the library is measured
// against.

import (
	"maps"
	"slices"
	"testing"
)

func nativeHalf(a int) (int, bool) {
	if a%2 == 0 {
		return a / 2, true
	}
	return 0, false
}

func nativeSortedKeys(r map[string]int) []string {
	if len(r) == 0 {
		return nil
	}
	keys := make([]string, 0, len(r))
	for k := range r {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func BenchmarkNative_Map10(b *testing.B) {
	m := func(r map[string]int) map[string]int {
		out := make(map[string]int, len(r))
		for k, v := range r {
			out[k] = hotInc(v)
		}
		return out
	}
	hotLoop(b, func() { hotUse(m(hotSmall)) })
}

func BenchmarkNative_Map1000(b *testing.B) {
	m := func(r map[string]int) map[string]int {
		out := make(map[string]int, len(r))
		for k, v := range r {
			out[k] = hotInc(v)
		}
		return out
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_FilterMap1000(b *testing.B) {
	m := func(r map[string]int) map[string]int {
		out := make(map[string]int, len(r))
		for k, v := range r {
			if h, ok := nativeHalf(v); ok {
				out[k] = h
			}
		}
		return out
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_Reduce1000(b *testing.B) {
	m := func(r map[string]int) int {
		acc := 0
		for _, v := range r {
			acc = hotSum(acc, v)
		}
		return acc
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_ReduceOrd1000(b *testing.B) {
	m := func(r map[string]int) int {
		acc := 0
		for _, k := range nativeSortedKeys(r) {
			acc = hotSum(acc, r[k])
		}
		return acc
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_Fold1000(b *testing.B) {
	m := func(r map[string]int) int {
		sum := 0
		for _, v := range r {
			sum += v
		}
		return sum
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_Keys1000(b *testing.B) {
	m := func(r map[string]int) []string {
		keys := make([]string, 0, len(r))
		for k := range r {
			keys = append(keys, k)
		}
		return keys
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_KeysOrd1000(b *testing.B) {
	hotLoop(b, func() { hotUse(nativeSortedKeys(hotLarge)) })
}

func BenchmarkNative_Values1000(b *testing.B) {
	m := func(r map[string]int) []int {
		values := make([]int, 0, len(r))
		for _, v := range r {
			values = append(values, v)
		}
		return values
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_Collect1000(b *testing.B) {
	f := func(k string, v int) int { return v + len(k) }
	m := func(r map[string]int) []int {
		out := make([]int, 0, len(r))
		for k, v := range r {
			out = append(out, f(k, v))
		}
		return out
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_Union(b *testing.B) {
	right := hotOther
	m := func(left map[string]int) map[string]int {
		if len(left) == 0 {
			return right
		}
		if len(right) == 0 {
			return left
		}
		out := make(map[string]int, len(left)+len(right))
		maps.Copy(out, left)
		maps.Copy(out, right)
		return out
	}
	hotLoop(b, func() { hotUse(m(hotLarge)) })
}

func BenchmarkNative_TraverseOption10(b *testing.B) {
	some := func(a int) (int, bool) { return a, true }
	m := func(r map[string]int) (map[string]int, bool) {
		out := make(map[string]int, len(r))
		for k, v := range r {
			s, ok := some(v)
			if !ok {
				return nil, false
			}
			out[k] = s
		}
		return out, true
	}
	hotLoop(b, func() {
		r, ok := m(hotSmall)
		hotUse(r)
		hotUse(ok)
	})
}
