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

package stateio_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. A StateIO[S, A] is
// modelled as a closure func(S) func() (S, A); Chain threads the state into
// the next closure, Ap runs the function side first and then the value side
// on the resulting state (sequential, like the library), Do/Bind/Let are
// plain struct updates. They define the floor that the library is measured
// against.

import (
	"testing"
)

type nativeSIO func(int) func() (int, int)

func nativeOf(a int) nativeSIO {
	return func(s int) func() (int, int) {
		return func() (int, int) { return s, a }
	}
}

func nativeK(a int) nativeSIO { return nativeOf(a + 1) }

func nativeMap(fa nativeSIO, f func(int) int) nativeSIO {
	return func(s int) func() (int, int) {
		return func() (int, int) {
			s, a := fa(s)()
			return s, f(a)
		}
	}
}

func nativeChain(fa nativeSIO, f func(int) nativeSIO) nativeSIO {
	return func(s int) func() (int, int) {
		return func() (int, int) {
			s, a := fa(s)()
			return f(a)(s)()
		}
	}
}

func BenchmarkNative_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, a := nativeOf(i)(0)()
		hotUse(s)
		hotUse(a)
	}
}

func BenchmarkNative_Map_Exec(b *testing.B) {
	m := nativeMap(nativeOf(1), hotInc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, a := m(0)()
		hotUse(s)
		hotUse(a)
	}
}

func BenchmarkNative_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMap(nativeOf(i), hotInc)
		s, a := m(0)()
		hotUse(s)
		hotUse(a)
	}
}

func BenchmarkNative_Chain_Exec(b *testing.B) {
	m := nativeChain(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, a := m(0)()
		hotUse(s)
		hotUse(a)
	}
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeOf(i), nativeK)
		s, a := m(0)()
		hotUse(s)
		hotUse(a)
	}
}

// nativeAp runs fab, then fa on the resulting state, like the library Ap.
func nativeAp(fab func(int) func() (int, func(int) int), fa nativeSIO) nativeSIO {
	return func(s int) func() (int, int) {
		return func() (int, int) {
			s, f := fab(s)()
			s, a := fa(s)()
			return s, f(a)
		}
	}
}

func nativeOfFunc(f func(int) int) func(int) func() (int, func(int) int) {
	return func(s int) func() (int, func(int) int) {
		return func() (int, func(int) int) { return s, f }
	}
}

func BenchmarkNative_Ap_Exec(b *testing.B) {
	m := nativeAp(nativeOfFunc(hotInc), nativeOf(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, a := m(0)()
		hotUse(s)
		hotUse(a)
	}
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeAp(nativeOfFunc(hotInc), nativeOf(i))
		s, a := m(0)()
		hotUse(s)
		hotUse(a)
	}
}

func BenchmarkNative_Pipeline_Exec(b *testing.B) {
	m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(1), hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, a := m(0)()
		hotUse(s)
		hotUse(a)
	}
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(i), hotInc), nativeK), hotInc), nativeK)
		s, a := m(0)()
		hotUse(s)
		hotUse(a)
	}
}

func BenchmarkNative_DoBindLet_Exec(b *testing.B) {
	m := func(st int) func() (int, hotState) {
		return func() (int, hotState) {
			v := hotState{}
			st, x := nativeOf(v.Y + 1)(st)()
			v = hotSetX(x)(v)
			v = hotSetY(v.X * 2)(v)
			return st, v
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, v := m(0)()
		hotUse(s)
		hotUse(v)
	}
}
