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

package iooption_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. An IOOption[A] is
// modelled as a closure func() (A, bool); Chain is an if !ok chain, TailRec a
// for loop, Ap and TraverseArray run their effects in parallel exactly like
// the library (one goroutine per value, a sync.WaitGroup, a pre-sized result
// slice). They define the floor that the library is measured against.

import (
	"sync"
	"testing"
)

type nativeIOO func() (int, bool)

func nativeOf(a int) nativeIOO {
	return func() (int, bool) { return a, true }
}

func nativeK(a int) nativeIOO { return nativeOf(a + 1) }

func nativeMap(fa nativeIOO, f func(int) int) nativeIOO {
	return func() (int, bool) {
		a, ok := fa()
		if !ok {
			return 0, false
		}
		return f(a), true
	}
}

func nativeChain(fa nativeIOO, f func(int) nativeIOO) nativeIOO {
	return func() (int, bool) {
		a, ok := fa()
		if !ok {
			return 0, false
		}
		return f(a)()
	}
}

func BenchmarkNative_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := nativeOf(i)()
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Map_Exec(b *testing.B) {
	m := nativeMap(nativeOf(1), hotInc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m()
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMap(nativeOf(i), hotInc)
		a, ok := m()
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Chain_Exec(b *testing.B) {
	m := nativeChain(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m()
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeOf(i), nativeK)
		a, ok := m()
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_ChainFirst_Exec(b *testing.B) {
	fa := nativeOf(1)
	m := func() (int, bool) {
		a, ok := fa()
		if !ok {
			return 0, false
		}
		if _, ok := nativeK(a)(); !ok {
			return 0, false
		}
		return a, true
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m()
		hotUse(a)
		hotUse(ok)
	}
}

// nativeAp runs fab on the calling goroutine and fa on a second one, like
// the parallel library Ap.
func nativeAp(fab func() (func(int) int, bool), fa nativeIOO) nativeIOO {
	return func() (int, bool) {
		var (
			wg  sync.WaitGroup
			a   int
			aOk bool
		)
		wg.Add(1)
		go func() {
			defer wg.Done()
			a, aOk = fa()
		}()
		f, ok := fab()
		wg.Wait()
		if !ok || !aOk {
			return 0, false
		}
		return f(a), true
	}
}

func nativeOfFunc(f func(int) int) func() (func(int) int, bool) {
	return func() (func(int) int, bool) { return f, true }
}

func BenchmarkNative_Ap_Exec(b *testing.B) {
	m := nativeAp(nativeOfFunc(hotInc), nativeOf(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m()
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeAp(nativeOfFunc(hotInc), nativeOf(i))
		a, ok := m()
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Pipeline_Exec(b *testing.B) {
	m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(1), hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m()
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(i), hotInc), nativeK), hotInc), nativeK)
		a, ok := m()
		hotUse(a)
		hotUse(ok)
	}
}

func BenchmarkNative_DoBindLet_Exec(b *testing.B) {
	m := func() (hotState, bool) {
		s := hotState{}
		x, ok := nativeOf(s.Y + 1)()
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
		s, ok := m()
		hotUse(s)
		hotUse(ok)
	}
}

// nativeTraverse runs every element on its own goroutine, like the parallel
// library TraverseArray; any None makes the result None.
func nativeTraverse(f func(int) nativeIOO, as []int) func() ([]int, bool) {
	fs := make([]nativeIOO, len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return func() ([]int, bool) {
		out := make([]int, len(fs))
		oks := make([]bool, len(fs))
		var wg sync.WaitGroup
		wg.Add(len(fs))
		for i, fb := range fs {
			go func() {
				defer wg.Done()
				out[i], oks[i] = fb()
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
		as, ok := m()
		hotUse(as)
		hotUse(ok)
	}
}

func BenchmarkNative_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		as, ok := nativeTraverse(nativeK, hotInput)()
		hotUse(as)
		hotUse(ok)
	}
}

func BenchmarkNative_TailRec1000_Exec(b *testing.B) {
	m := func() (int, bool) {
		n := 1000
		for n > 0 {
			var ok bool
			if n, ok = nativeOf(n - 1)(); !ok {
				return 0, false
			}
		}
		return n, true
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := m()
		hotUse(a)
		hotUse(ok)
	}
}
