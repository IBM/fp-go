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

package readerio_test

// Additional hot path benchmarks for operations not covered by
// hot_bench_test.go. They use the public API only, so the same file
// runs against the baseline commit and the current code.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	readerio "github.com/IBM/fp-go/v2/readerio"
)

func hotIOK(a int) io.IO[int] { return io.Of(a + 1) }

func hotReaderK(a int) func(int) int { return func(r int) int { return a + r } }

func BenchmarkHot_MonadMap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.MonadMap(readerio.Of[int](i), hotInc)(1)())
	}
}

func BenchmarkHot_MonadChain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.MonadChain(readerio.Of[int](i), hotK)(1)())
	}
}

func BenchmarkHot_MonadChainFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.MonadChainFirst(readerio.Of[int](i), hotK)(1)())
	}
}

func BenchmarkHot_MonadAp_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.MonadAp(readerio.Of[int](hotInc), readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_MonadApSeq_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.MonadApSeq(readerio.Of[int](hotInc), readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_MonadApPar_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.MonadApPar(readerio.Of[int](hotInc), readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_ChainFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.ChainFirst[int](hotK)(readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_Flatten_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.Flatten(readerio.Of[int](readerio.Of[int](i)))(1)())
	}
}

func BenchmarkHot_ChainIOK_Exec(b *testing.B) {
	m := readerio.ChainIOK[int](hotIOK)(readerio.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_ChainIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.ChainIOK[int](hotIOK)(readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_ChainFirstIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.ChainFirstIOK[int](hotIOK)(readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_ChainReaderK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.ChainReaderK(hotReaderK)(readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_ChainFirstReaderK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.ChainFirstReaderK(hotReaderK)(readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_MapTo_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.MapTo[int, int](i)(readerio.Of[int](1))(1)())
	}
}

func BenchmarkHot_Flap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.Flap[int, int](i)(readerio.Of[int](hotInc))(1)())
	}
}

func BenchmarkHot_ApFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.ApFirst[int](readerio.Of[int](1))(readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_ApSecond_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.ApSecond[int](readerio.Of[int](1))(readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_Ask_Exec(b *testing.B) {
	m := readerio.Ask[int]()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(i)())
	}
}

func BenchmarkHot_Asks_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.Asks(hotInc)(i)())
	}
}

func BenchmarkHot_FromIO_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.FromIO[int](io.Of(i))(1)())
	}
}

func BenchmarkHot_Defer_Exec(b *testing.B) {
	m := readerio.Defer(func() readerio.ReaderIO[int, int] { return readerio.Of[int](1) })
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_Memoize_Exec(b *testing.B) {
	m := readerio.Memoize(readerio.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_Memoize_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.Memoize(readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_Delay_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.Delay[int, int](0)(readerio.Of[int](i))(1)())
	}
}

func BenchmarkHot_WithResource_Build(b *testing.B) {
	release := func(int) readerio.ReaderIO[int, int] { return readerio.Of[int](0) }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.WithResource[int, int, int](readerio.Of[int](i), release)(hotK)(1)())
	}
}

func BenchmarkHot_DoBindLet_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := F.Pipe2(
			readerio.Do[int](hotState{}),
			readerio.Bind(hotSetX, func(s hotState) readerio.ReaderIO[int, int] { return readerio.Of[int](s.Y + 1) }),
			readerio.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		hotUse(m(1)())
	}
}

func BenchmarkHot_ApS_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := F.Pipe1(
			readerio.Do[int](hotState{}),
			readerio.ApS(hotSetX, readerio.Of[int](i)),
		)
		hotUse(m(1)())
	}
}

func BenchmarkHot_BindTo_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := F.Pipe1(
			readerio.Of[int](i),
			readerio.BindTo[int](func(x int) hotState { return hotState{X: x} }),
		)
		hotUse(m(1)())
	}
}

func BenchmarkHot_TraverseArrayWithIndex10_Build(b *testing.B) {
	f := func(i, a int) readerio.ReaderIO[int, int] { return readerio.Of[int](i + a) }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(readerio.TraverseArrayWithIndex(f)(hotInput)(1)())
	}
}

func BenchmarkHot_SequenceArray10_Exec(b *testing.B) {
	in := make([]readerio.ReaderIO[int, int], len(hotInput))
	for i, a := range hotInput {
		in[i] = readerio.Of[int](a)
	}
	m := readerio.SequenceArray(in)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}
