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

package ioeither_test

// Additional hot path benchmarks for operations not covered by
// hot_bench_test.go. They use the public API only, so the same file runs
// against the baseline commit and the current code. All of them build the
// value in the loop and run it.

import (
	"testing"

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/io"
	ioeither "github.com/IBM/fp-go/v2/ioeither"
	O "github.com/IBM/fp-go/v2/option"
)

var hotRecord = map[string]int{"a": 1, "b": 2, "c": 3}

func hotIOK(a int) io.IO[int] { return io.Of(a + 1) }

func hotEitherK(a int) either.Either[error, int] { return either.Right[error](a + 1) }

func hotOptionK(a int) O.Option[int] { return O.Some(a + 1) }

func hotOnNone() error { return errBench }

func hotOnLeft(_ error) io.IO[int] { return io.Of(0) }

func hotRecover(_ error) ioeither.IOEither[error, int] { return ioeither.Of[error](0) }

func hotLazyAlt() ioeither.IOEither[error, int] { return ioeither.Of[error](0) }

func hotTry() (int, error) { return 1, nil }

func hotIdErr(e error) error { return e }

func hotRelease(_ int) ioeither.IOEither[error, int] { return ioeither.Of[error](0) }

func hotBracketRelease(_ int, _ either.Either[error, int]) ioeither.IOEither[error, int] {
	return ioeither.Of[error](0)
}

func hotIndexK(i int, a int) ioeither.IOEither[error, int] { return ioeither.Of[error](a + i) }

func hotKeyK(_ string, a int) ioeither.IOEither[error, int] { return ioeither.Of[error](a + 1) }

func BenchmarkHot_Left_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.Left[int](errBench)())
	}
}

func BenchmarkHot_Right_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.Right[error](i)())
	}
}

func BenchmarkHot_MonadMap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadMap(ioeither.Of[error](i), hotInc)())
	}
}

func BenchmarkHot_MapTo_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MapTo[error, int](i)(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_MapLeft_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MapLeft[int](hotIdErr)(ioeither.Left[int](errBench))())
	}
}

func BenchmarkHot_BiMap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.BiMap(hotIdErr, hotInc)(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_MonadChain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadChain(ioeither.Of[error](i), hotK)())
	}
}

func BenchmarkHot_ChainTo_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ChainTo[int](ioeither.Of[error](i))(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_ChainFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ChainFirst(hotK)(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_MonadChainFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadChainFirst(ioeither.Of[error](i), hotK)())
	}
}

func BenchmarkHot_Flatten_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.Flatten(ioeither.Of[error](ioeither.Of[error](i)))())
	}
}

func BenchmarkHot_MonadAp_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadAp(ioeither.Of[error](hotInc), ioeither.Of[error](i))())
	}
}

func BenchmarkHot_ApSeq_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ApSeq[int](ioeither.Of[error](i))(ioeither.Of[error](hotInc))())
	}
}

func BenchmarkHot_MonadApSeq_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadApSeq(ioeither.Of[error](hotInc), ioeither.Of[error](i))())
	}
}

func BenchmarkHot_ApPar_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ApPar[int](ioeither.Of[error](i))(ioeither.Of[error](hotInc))())
	}
}

func BenchmarkHot_MonadApPar_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadApPar(ioeither.Of[error](hotInc), ioeither.Of[error](i))())
	}
}

func BenchmarkHot_ApFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ApFirst[int](ioeither.Of[error](i))(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_MonadApFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadApFirst(ioeither.Of[error](i), ioeither.Of[error](i))())
	}
}

func BenchmarkHot_ApSecond_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ApSecond[int](ioeither.Of[error](i))(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_MonadApSecond_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadApSecond(ioeither.Of[error](i), ioeither.Of[error](i))())
	}
}

func BenchmarkHot_Flap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.Flap[error, int](i)(ioeither.Of[error](hotInc))())
	}
}

func BenchmarkHot_Fold_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.Fold(hotOnLeft, io.Of[int])(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_MonadFold_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadFold(ioeither.Of[error](i), hotOnLeft, io.Of[int])())
	}
}

func BenchmarkHot_GetOrElse_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.GetOrElse(hotOnLeft)(ioeither.Left[int](errBench))())
	}
}

func BenchmarkHot_OrElse_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.OrElse(hotRecover)(ioeither.Left[int](errBench))())
	}
}

func BenchmarkHot_ChainLeft_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ChainLeft(hotRecover)(ioeither.Left[int](errBench))())
	}
}

func BenchmarkHot_MonadChainLeft_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadChainLeft(ioeither.Left[int](errBench), hotRecover)())
	}
}

func BenchmarkHot_ChainFirstLeft_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ChainFirstLeft[int](hotRecover)(ioeither.Left[int](errBench))())
	}
}

func BenchmarkHot_Alt_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.Alt(hotLazyAlt)(ioeither.Left[int](errBench))())
	}
}

func BenchmarkHot_MonadAlt_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadAlt(ioeither.Left[int](errBench), hotLazyAlt)())
	}
}

func BenchmarkHot_FromEither_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.FromEither(either.Right[error](i))())
	}
}

func BenchmarkHot_FromOption_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.FromOption[int](hotOnNone)(O.Some(i))())
	}
}

func BenchmarkHot_FromIO_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.FromIO[error](io.Of(i))())
	}
}

func BenchmarkHot_TryCatch_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.TryCatch(hotTry, hotIdErr)())
	}
}

func BenchmarkHot_TryCatchError_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.TryCatchError(hotTry)())
	}
}

func BenchmarkHot_ChainEitherK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ChainEitherK(hotEitherK)(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_MonadChainEitherK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadChainEitherK(ioeither.Of[error](i), hotEitherK)())
	}
}

func BenchmarkHot_ChainIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ChainIOK[error](hotIOK)(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_MonadChainIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadChainIOK(ioeither.Of[error](i), hotIOK)())
	}
}

func BenchmarkHot_ChainOptionK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ChainOptionK[int, int](hotOnNone)(hotOptionK)(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_ChainFirstEitherK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ChainFirstEitherK(hotEitherK)(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_MonadChainFirstEitherK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadChainFirstEitherK(ioeither.Of[error](i), hotEitherK)())
	}
}

func BenchmarkHot_ChainFirstIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ChainFirstIOK[error](hotIOK)(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_MonadChainFirstIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.MonadChainFirstIOK(ioeither.Of[error](i), hotIOK)())
	}
}

func BenchmarkHot_DoBindLet_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := ioeither.Let[error](hotSetY, func(s hotState) int { return s.X * 2 })(
			ioeither.Bind(hotSetX, func(s hotState) ioeither.IOEither[error, int] { return ioeither.Of[error](s.Y + 1) })(
				ioeither.Do[error](hotState{})))
		hotUse(m())
	}
}

func BenchmarkHot_ApS_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := ioeither.ApS(hotSetX, ioeither.Of[error](i))(ioeither.Do[error](hotState{}))
		hotUse(m())
	}
}

func BenchmarkHot_TraverseArrayWithIndex10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.TraverseArrayWithIndex(hotIndexK)(hotInput)())
	}
}

func BenchmarkHot_TraverseArraySeq10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.TraverseArraySeq(hotK)(hotInput)())
	}
}

func BenchmarkHot_TraverseArrayPar10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.TraverseArrayPar(hotK)(hotInput)())
	}
}

func BenchmarkHot_SequenceArray10_Build(b *testing.B) {
	in := make([]ioeither.IOEither[error, int], len(hotInput))
	for i, a := range hotInput {
		in[i] = ioeither.Of[error](a)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.SequenceArray(in)())
	}
}

func BenchmarkHot_TraverseRecord3_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.TraverseRecord[string](hotK)(hotRecord)())
	}
}

func BenchmarkHot_TraverseRecordWithIndex3_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.TraverseRecordWithIndex(hotKeyK)(hotRecord)())
	}
}

func BenchmarkHot_TraverseRecordSeq3_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.TraverseRecordSeq[string](hotK)(hotRecord)())
	}
}

func BenchmarkHot_WithResource_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.WithResource[int](ioeither.Of[error](i), hotRelease)(hotK)())
	}
}

func BenchmarkHot_Bracket_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.Bracket(ioeither.Of[error](i), hotK, hotBracketRelease)())
	}
}

func BenchmarkHot_Memoize_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.Memoize(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_Delay_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.Delay[error, int](0)(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_Swap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.Swap(ioeither.Of[error](i))())
	}
}

func BenchmarkHot_ToIOOption_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(ioeither.ToIOOption(ioeither.Of[error](i))())
	}
}
