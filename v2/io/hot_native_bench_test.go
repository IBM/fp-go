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

package io_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go and hot_extra_bench_test.go, written in plain idiomatic
// Go. An IO[A] is modelled as a closure func() A; Chain calls the next
// closure, TailRec is a for loop, Ap and TraverseArray run their effects in
// parallel exactly like the library (one goroutine per value, a
// sync.WaitGroup, a pre-sized result slice). They define the floor that the
// library is measured against.

import (
	"math/rand/v2"
	"sync"
	"testing"
)

type nativeIO func() int

func nativeOf(a int) nativeIO {
	return func() int { return a }
}

func nativeK(a int) nativeIO { return nativeOf(a + 1) }

func nativeMap(fa nativeIO, f func(int) int) nativeIO {
	return func() int { return f(fa()) }
}

func nativeChain(fa nativeIO, f func(int) nativeIO) nativeIO {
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

// nativeAp runs fab on the calling goroutine and fa on a second one, like
// the parallel library Ap.
func nativeAp(fab func() func(int) int, fa nativeIO) nativeIO {
	return func() int {
		var (
			wg sync.WaitGroup
			a  int
		)
		wg.Add(1)
		go func() {
			defer wg.Done()
			a = fa()
		}()
		f := fab()
		wg.Wait()
		return f(a)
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
// library TraverseArray.
func nativeTraverse(f func(int) nativeIO, as []int) func() []int {
	fs := make([]nativeIO, len(as))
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

func BenchmarkNative_TailRec1000_Exec(b *testing.B) {
	m := func() int {
		n := 1000
		for n > 0 {
			n = nativeOf(n - 1)()
		}
		return n
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func nativeIntN(n int) nativeIO {
	return func() int { return rand.IntN(n) }
}

func BenchmarkNative_IntN_Exec(b *testing.B) {
	r := nativeIntN(100)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(r())
	}
}

func BenchmarkNative_IntN_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeIntN(100)())
	}
}
