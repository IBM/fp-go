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

package ioref_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. An IORef[A] is modelled
// as a pointer to a struct holding the value and a sync.RWMutex, an IO[A] as
// a closure func() A; every write or modify takes the write lock, like the
// library. They define the floor that the library is measured against.

import (
	"sync"
	"testing"
)

type nativeRef struct {
	mu sync.RWMutex
	a  int
}

func nativeMakeRef(a int) func() *nativeRef {
	return func() *nativeRef { return &nativeRef{a: a} }
}

func nativeWrite(a int) func(*nativeRef) func() int {
	return func(ref *nativeRef) func() int {
		return func() int {
			ref.mu.Lock()
			defer ref.mu.Unlock()
			ref.a = a
			return a
		}
	}
}

func nativeModify(f func(int) int) func(*nativeRef) func() int {
	return func(ref *nativeRef) func() int {
		return func() int {
			ref.mu.Lock()
			defer ref.mu.Unlock()
			ref.a = f(ref.a)
			return ref.a
		}
	}
}

func nativeIncIO(a int) func() int { return func() int { return a + 1 } }

func BenchmarkNative_Write_Exec(b *testing.B) {
	ref := nativeMakeRef(0)()
	w := nativeWrite(1)(ref)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(w())
	}
}

func BenchmarkNative_Write_Build(b *testing.B) {
	ref := nativeMakeRef(0)()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeWrite(i)(ref)())
	}
}

func BenchmarkNative_Modify_Exec(b *testing.B) {
	ref := nativeMakeRef(0)()
	m := nativeModify(hotInc)(ref)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkNative_Modify_Build(b *testing.B) {
	ref := nativeMakeRef(0)()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeModify(hotInc)(ref)())
	}
}

func BenchmarkNative_ModifyIOK_Exec(b *testing.B) {
	ref := nativeMakeRef(0)()
	m := func() int {
		ref.mu.Lock()
		defer ref.mu.Unlock()
		ref.a = nativeIncIO(ref.a)()
		return ref.a
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkNative_ModifyWithResult_Exec(b *testing.B) {
	ref := nativeMakeRef(0)()
	f := func(a int) (int, int) { return a + 1, a }
	m := func() int {
		ref.mu.Lock()
		defer ref.mu.Unlock()
		var res int
		ref.a, res = f(ref.a)
		return res
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkNative_ModifyReaderIOK_Exec(b *testing.B) {
	ref := nativeMakeRef(0)()
	f := func(a int) func(int) func() int {
		return func(r int) func() int { return func() int { return a + r } }
	}
	m := func(r int) func() int {
		return func() int {
			ref.mu.Lock()
			defer ref.mu.Unlock()
			ref.a = f(ref.a)(r)()
			return ref.a
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}
