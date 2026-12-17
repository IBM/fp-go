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

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"testing"

	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioref"
	"github.com/IBM/fp-go/v2/pair"
)

//go:noinline
func hotUse[T any](_ T) {}

func hotInc(a int) int { return a + 1 }

func hotIncIO(a int) io.IO[int] { return io.Of(a + 1) }

func hotIncWithResult(a int) pair.Pair[int, int] { return pair.MakePair(a+1, a) }

func BenchmarkHot_Write_Exec(b *testing.B) {
	ref := ioref.MakeIORef(0)()
	w := ioref.Write(1)(ref)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(w())
	}
}

func BenchmarkHot_Write_Build(b *testing.B) {
	ref := ioref.MakeIORef(0)()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioref.Write(i)(ref)())
	}
}

func BenchmarkHot_Modify_Exec(b *testing.B) {
	ref := ioref.MakeIORef(0)()
	m := ioref.Modify(hotInc)(ref)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_Modify_Build(b *testing.B) {
	ref := ioref.MakeIORef(0)()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioref.Modify(hotInc)(ref)())
	}
}

func BenchmarkHot_ModifyIOK_Exec(b *testing.B) {
	ref := ioref.MakeIORef(0)()
	m := ioref.ModifyIOK(hotIncIO)(ref)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_ModifyWithResult_Exec(b *testing.B) {
	ref := ioref.MakeIORef(0)()
	m := ioref.ModifyWithResult(hotIncWithResult)(ref)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m())
	}
}

func BenchmarkHot_ModifyReaderIOK_Exec(b *testing.B) {
	ref := ioref.MakeIORef(0)()
	m := ioref.ModifyReaderIOK(func(a int) func(int) io.IO[int] {
		return func(r int) io.IO[int] { return io.Of(a + r) }
	})(ref)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}
