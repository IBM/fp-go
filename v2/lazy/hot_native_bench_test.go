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

package lazy_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. A Lazy[A] is modelled as
// a closure func() A; Chain calls the next closure and Ap is sequential, like
// the library (lazy.Ap is io.ApSeq). TraverseArray runs every element on its
// own goroutine, because lazy.TraverseArray delegates to the parallel
// io.TraverseArray. They define the floor that the library is measured
// against.

import (
	"sync"
	"testing"
)

type nativeLazy func() int

func nativeOf(a int) nativeLazy {
	return func() int { return a }
}

func nativeK(a int) nativeLazy { return nativeOf(a + 1) }

func nativeMap(fa nativeLazy, f func(int) int) nativeLazy {
	return func() int { return f(fa()) }
}

func nativeChain(fa nativeLazy, f func(int) nativeLazy) nativeLazy {
	return func() int { return f(fa())() }
}

func BenchmarkNative_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeOf(i)())
	}
}

func BenchmarkNative_Map_Exec(b *testing.B) {
	m := nativeMap(nativeOf(1), hotInc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkNative_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMap(nativeOf(i), hotInc)
		hotUse(m())
	}
}

func BenchmarkNative_Chain_Exec(b *testing.B) {
	m := nativeChain(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeOf(i), nativeK)
		hotUse(m())
	}
}

func BenchmarkNative_ChainFirst_Exec(b *testing.B) {
	fa := nativeOf(1)
	m := func() int {
		a := fa()
		nativeK(a)()
		return a
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

// nativeAp evaluates fab, then fa, sequentially like lazy.Ap.
func nativeAp(fab func() func(int) int, fa nativeLazy) nativeLazy {
	return func() int {
		f := fab()
		return f(fa())
	}
}

func nativeOfFunc(f func(int) int) func() func(int) int {
	return func() func(int) int { return f }
}

func BenchmarkNative_Ap_Exec(b *testing.B) {
	m := nativeAp(nativeOfFunc(hotInc), nativeOf(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeAp(nativeOfFunc(hotInc), nativeOf(i))
		hotUse(m())
	}
}

func BenchmarkNative_Pipeline_Exec(b *testing.B) {
	m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(1), hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(i), hotInc), nativeK), hotInc), nativeK)
		hotUse(m())
	}
}

func BenchmarkNative_DoBindLet_Exec(b *testing.B) {
	m := func() hotState {
		s := hotState{}
		s = hotSetX(nativeOf(s.Y + 1)())(s)
		s = hotSetY(s.X * 2)(s)
		return s
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

// nativeTraverse runs every element on its own goroutine, like the parallel
// io.TraverseArray that lazy.TraverseArray delegates to.
func nativeTraverse(f func(int) nativeLazy, as []int) func() []int {
	fs := make([]nativeLazy, len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return func() []int {
		out := make([]int, len(fs))
		var wg sync.WaitGroup
		wg.Add(len(fs))
		for i, fb := range fs {
			go func() {
				defer wg.Done()
				out[i] = fb()
			}()
		}
		wg.Wait()
		return out
	}
}

func BenchmarkNative_TraverseArray10_Exec(b *testing.B) {
	m := nativeTraverse(nativeK, hotInput)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkNative_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeTraverse(nativeK, hotInput)
		hotUse(m())
	}
}
