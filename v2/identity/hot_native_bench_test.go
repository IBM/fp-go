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

package identity_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. An Identity[A] is just
// the plain value A; Map and Chain are plain function calls, Do/Bind/Let are
// plain struct updates. They define the floor that the library is measured
// against.

import (
	"testing"
)

func nativeK(a int) int { return a + 1 }

func BenchmarkNative_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(i)
	}
}

func BenchmarkNative_Map_Exec(b *testing.B) {
	m := hotInc(1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m)
	}
}

func BenchmarkNative_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := hotInc(i)
		hotUse(m)
	}
}

func BenchmarkNative_Chain_Exec(b *testing.B) {
	m := nativeK(1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m)
	}
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeK(i)
		hotUse(m)
	}
}

func BenchmarkNative_ChainFirst_Exec(b *testing.B) {
	m := 1
	_ = nativeK(m)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m)
	}
}

func BenchmarkNative_Ap_Exec(b *testing.B) {
	f := hotInc
	m := f(1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m)
	}
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f := hotInc
		m := f(i)
		hotUse(m)
	}
}

func BenchmarkNative_Pipeline_Exec(b *testing.B) {
	m := nativeK(hotInc(nativeK(hotInc(1))))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m)
	}
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeK(hotInc(nativeK(hotInc(i))))
		hotUse(m)
	}
}

func BenchmarkNative_DoBindLet_Exec(b *testing.B) {
	s := hotState{}
	s = hotSetX(s.Y + 1)(s)
	s = hotSetY(s.X * 2)(s)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(s)
	}
}
