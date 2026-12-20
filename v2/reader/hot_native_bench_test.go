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

package reader_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. A Reader[R, A] is
// modelled as a closure func(R) A; Chain calls the next closure with the same
// environment, TailRec is a for loop, Ap and TraverseArray are sequential
// (a pre-sized result slice). They define the floor that the library is
// measured against.

import (
	"testing"
)

type nativeReader func(int) int

func nativeOf(a int) nativeReader {
	return func(int) int { return a }
}

func nativeK(a int) nativeReader { return nativeOf(a + 1) }

func nativeMap(fa nativeReader, f func(int) int) nativeReader {
	return func(r int) int { return f(fa(r)) }
}

func nativeChain(fa nativeReader, f func(int) nativeReader) nativeReader {
	return func(r int) int { return f(fa(r))(r) }
}

func BenchmarkNative_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeOf(i)(1))
	}
}

func BenchmarkNative_Map_Exec(b *testing.B) {
	m := nativeMap(nativeOf(1), hotInc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1))
	}
}

func BenchmarkNative_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMap(nativeOf(i), hotInc)
		hotUse(m(1))
	}
}

func BenchmarkNative_Chain_Exec(b *testing.B) {
	m := nativeChain(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1))
	}
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeOf(i), nativeK)
		hotUse(m(1))
	}
}

func nativeAp(fab func(int) func(int) int, fa nativeReader) nativeReader {
	return func(r int) int { return fab(r)(fa(r)) }
}

func nativeOfFunc(f func(int) int) func(int) func(int) int {
	return func(int) func(int) int { return f }
}

func BenchmarkNative_Ap_Exec(b *testing.B) {
	m := nativeAp(nativeOfFunc(hotInc), nativeOf(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1))
	}
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeAp(nativeOfFunc(hotInc), nativeOf(i))
		hotUse(m(1))
	}
}

func BenchmarkNative_Pipeline_Exec(b *testing.B) {
	m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(1), hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1))
	}
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(i), hotInc), nativeK), hotInc), nativeK)
		hotUse(m(1))
	}
}

func BenchmarkNative_DoBindLet_Exec(b *testing.B) {
	m := func(r int) hotState {
		s := hotState{}
		s = hotSetX(nativeOf(s.Y + 1)(r))(s)
		s = hotSetY(s.X * 2)(s)
		return s
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1))
	}
}

// nativeTraverse applies f to every element when the traversal is built and
// runs the readers sequentially into a pre-sized slice.
func nativeTraverse(f func(int) nativeReader, as []int) func(int) []int {
	fs := make([]nativeReader, len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return func(r int) []int {
		out := make([]int, len(fs))
		for i, fb := range fs {
			out[i] = fb(r)
		}
		return out
	}
}

func BenchmarkNative_TraverseArray10_Exec(b *testing.B) {
	m := nativeTraverse(nativeK, hotInput)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1))
	}
}

func BenchmarkNative_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeTraverse(nativeK, hotInput)
		hotUse(m(1))
	}
}

func BenchmarkNative_TailRec1000_Exec(b *testing.B) {
	m := func(r int) int {
		n := 1000
		for n > 0 {
			n = nativeOf(n - 1)(r)
		}
		return n
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1))
	}
}
