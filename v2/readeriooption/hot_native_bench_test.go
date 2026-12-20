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

package readeriooption_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go and hot_extra_bench_test.go, written in plain idiomatic
// Go. A ReaderIOOption[R, A] is modelled as a closure func(R) (A, bool);
// Chain is an if !ok chain, TailRec a for loop, Ap and TraverseArray run
// their effects in parallel exactly like the library (one goroutine per
// value, a sync.WaitGroup, a pre-sized result slice). They define the floor
// that the library is measured against.

import (
	"sync"
	"testing"
)

type nativeRIOO func(int) (int, bool)

func nativeOf(a int) nativeRIOO {
	return func(int) (int, bool) { return a, true }
}

func nativeNone(int) (int, bool) { return 0, false }

func nativeK(a int) nativeRIOO { return nativeOf(a + 1) }

func nativeMap(fa nativeRIOO, f func(int) int) nativeRIOO {
	return func(r int) (int, bool) {
		a, ok := fa(r)
		if !ok {
			return 0, false
		}
		return f(a), true
	}
}

func nativeChain(fa nativeRIOO, f func(int) nativeRIOO) nativeRIOO {
	return func(r int) (int, bool) {
		a, ok := fa(r)
		if !ok {
			return 0, false
		}
		return f(a)(r)
	}
}

func BenchmarkNative_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := nativeOf(i)(1)
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Map_Exec(b *testing.B) {
	m := nativeMap(nativeOf(1), hotInc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMap(nativeOf(i), hotInc)
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Chain_Exec(b *testing.B) {
	m := nativeChain(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeOf(i), nativeK)
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

// nativeAp runs fab on the calling goroutine and fa on a second one, like
// the parallel library Ap.
func nativeAp(fab func(int) (func(int) int, bool), fa nativeRIOO) nativeRIOO {
	return func(r int) (int, bool) {
		var (
			wg  sync.WaitGroup
			a   int
			aOk bool
		)
		wg.Add(1)
		go func() {
			defer wg.Done()
			a, aOk = fa(r)
		}()
		f, ok := fab(r)
		wg.Wait()
		if !ok || !aOk {
			return 0, false
		}
		return f(a), true
	}
}

func nativeOfFunc(f func(int) int) func(int) (func(int) int, bool) {
	return func(int) (func(int) int, bool) { return f, true }
}

func BenchmarkNative_Ap_Exec(b *testing.B) {
	m := nativeAp(nativeOfFunc(hotInc), nativeOf(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeAp(nativeOfFunc(hotInc), nativeOf(i))
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Pipeline_Exec(b *testing.B) {
	m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(1), hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(i), hotInc), nativeK), hotInc), nativeK)
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_DoBindLet_Exec(b *testing.B) {
	m := func(r int) (hotState, bool) {
		s := hotState{}
		x, ok := nativeOf(s.Y + 1)(r)
		if !ok {
			return hotState{}, false
		}
		s = hotSetX(x)(s)
		s = hotSetY(s.X * 2)(s)
		return s, true
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, ok := m(1)
		hotUse(s)
		hotUse(ok)
	}
}

// nativeTraverse runs every element on its own goroutine, like the parallel
// library TraverseArray, and yields None if any element is None.
func nativeTraverse(f func(int) nativeRIOO, as []int) func(int) ([]int, bool) {
	fs := make([]nativeRIOO, len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return func(r int) ([]int, bool) {
		out := make([]int, len(fs))
		oks := make([]bool, len(fs))
		var wg sync.WaitGroup
		wg.Add(len(fs))
		for i, fb := range fs {
			go func() {
				defer wg.Done()
				out[i], oks[i] = fb(r)
			}()
		}
		wg.Wait()
		for _, ok := range oks {
			if !ok {
				return nil, false
			}
		}
		return out, true
	}
}

func BenchmarkNative_TraverseArray10_Exec(b *testing.B) {
	m := nativeTraverse(nativeK, hotInput)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		as, ok := m(1)
		hotUse(as)
		hotUse(ok)
	}
}

func BenchmarkNative_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		as, ok := nativeTraverse(nativeK, hotInput)(1)
		hotUse(as)
		hotUse(ok)
	}
}

func BenchmarkNative_TailRec1000_Exec(b *testing.B) {
	m := func(r int) (int, bool) {
		n := 1000
		for n > 0 {
			var ok bool
			if n, ok = nativeOf(n - 1)(r); !ok {
				return 0, false
			}
		}
		return n, true
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

// Twins of hot_extra_bench_test.go.

func nativeOptK(a int) (int, bool) { return a + 1, true }

func nativeAltSecond() nativeRIOO { return nativeOf(2) }

func nativeAlt(fa nativeRIOO, second func() nativeRIOO) nativeRIOO {
	return func(r int) (int, bool) {
		if a, ok := fa(r); ok {
			return a, true
		}
		return second()(r)
	}
}

func BenchmarkNative_Alt_Exec(b *testing.B) {
	m := nativeAlt(nativeNone, nativeAltSecond)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Alt_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeAlt(nativeNone, nativeAltSecond)
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

func nativeChainOptionK(fa nativeRIOO, f func(int) (int, bool)) nativeRIOO {
	return func(r int) (int, bool) {
		a, ok := fa(r)
		if !ok {
			return 0, false
		}
		return f(a)
	}
}

func BenchmarkNative_ChainOptionK_Exec(b *testing.B) {
	m := nativeChainOptionK(nativeOf(1), nativeOptK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_ChainOptionK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChainOptionK(nativeOf(i), nativeOptK)
		a, ok := m(1)
		hotUse(a)
		hotUse(ok)
	}
}
