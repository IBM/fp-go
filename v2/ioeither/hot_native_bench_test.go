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

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go and hot_more_bench_test.go, written in plain idiomatic
// Go. An IOEither[error, A] is modelled as a closure func() (A, error), an
// Either as (A, error), an Option as (A, bool); Chain is an if err != nil
// chain, TailRec a for loop, Ap and TraverseArray / TraverseRecord run their
// effects in parallel exactly like the library (one goroutine per value, a
// sync.WaitGroup, a pre-sized result slice), the *Seq variants are plain
// loops. They define the floor that the library is measured against.

import (
	"sync"
	"testing"
	"time"
)

type nativeIOE = func() (int, error)

func nativeOfG[A any](a A) func() (A, error) {
	return func() (A, error) { return a, nil }
}

func nativeOf(a int) nativeIOE { return nativeOfG(a) }

func nativeLeft(err error) nativeIOE {
	return func() (int, error) { return 0, err }
}

func nativeK(a int) nativeIOE { return nativeOf(a + 1) }

func nativeMapG[A, B any](fa func() (A, error), f func(A) B) func() (B, error) {
	return func() (B, error) {
		a, err := fa()
		if err != nil {
			var b B
			return b, err
		}
		return f(a), nil
	}
}

func nativeMap(fa nativeIOE, f func(int) int) nativeIOE { return nativeMapG(fa, f) }

func nativeChainG[A, B any](fa func() (A, error), f func(A) func() (B, error)) func() (B, error) {
	return func() (B, error) {
		a, err := fa()
		if err != nil {
			var b B
			return b, err
		}
		return f(a)()
	}
}

func nativeChain(fa nativeIOE, f func(int) nativeIOE) nativeIOE { return nativeChainG(fa, f) }

func nativeChainFirst(fa nativeIOE, f func(int) nativeIOE) nativeIOE {
	return func() (int, error) {
		a, err := fa()
		if err != nil {
			return 0, err
		}
		if _, err := f(a)(); err != nil {
			return 0, err
		}
		return a, nil
	}
}

// nativeApG runs fab on the calling goroutine and fa on a second one, like
// the parallel library Ap.
func nativeApG[A, B any](fab func() (func(A) B, error), fa func() (A, error)) func() (B, error) {
	return func() (B, error) {
		var (
			wg   sync.WaitGroup
			a    A
			aErr error
		)
		wg.Add(1)
		go func() {
			defer wg.Done()
			a, aErr = fa()
		}()
		f, err := fab()
		wg.Wait()
		var b B
		if err != nil {
			return b, err
		}
		if aErr != nil {
			return b, aErr
		}
		return f(a), nil
	}
}

// nativeApSeqG runs fab, then fa, on the calling goroutine.
func nativeApSeqG[A, B any](fab func() (func(A) B, error), fa func() (A, error)) func() (B, error) {
	return func() (B, error) {
		var b B
		f, err := fab()
		if err != nil {
			return b, err
		}
		a, err := fa()
		if err != nil {
			return b, err
		}
		return f(a), nil
	}
}

func BenchmarkNative_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeOf(i)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Map_Exec(b *testing.B) {
	m := nativeMap(nativeOf(1), hotInc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMap(nativeOf(i), hotInc)
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Chain_Exec(b *testing.B) {
	m := nativeChain(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeOf(i), nativeK)
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_ChainFirst_Exec(b *testing.B) {
	m := nativeChainFirst(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Ap_Exec(b *testing.B) {
	m := nativeApG(nativeOfG(hotInc), nativeOf(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeApG(nativeOfG(hotInc), nativeOf(i))
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Pipeline_Exec(b *testing.B) {
	m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(1), hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(i), hotInc), nativeK), hotInc), nativeK)
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Left_Pipeline_Exec(b *testing.B) {
	m := nativeChain(nativeMap(nativeChain(nativeMap(nativeLeft(errBench), hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func nativeDoBindLet() func() (hotState, error) {
	return func() (hotState, error) {
		s := hotState{}
		x, err := nativeOf(s.Y + 1)()
		if err != nil {
			return hotState{}, err
		}
		s = hotSetX(x)(s)
		s = hotSetY(s.X * 2)(s)
		return s, nil
	}
}

func BenchmarkNative_DoBindLet_Exec(b *testing.B) {
	m := nativeDoBindLet()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, err := m()
		hotUse(s)
		hotUse(err)
	}
}

// nativeSequence runs every element on its own goroutine, like the parallel
// library SequenceArray / TraverseArray, and reports the leftmost error.
func nativeSequence(fs []nativeIOE) func() ([]int, error) {
	return func() ([]int, error) {
		out := make([]int, len(fs))
		errs := make([]error, len(fs))
		var wg sync.WaitGroup
		wg.Add(len(fs))
		for i, fb := range fs {
			go func() {
				defer wg.Done()
				out[i], errs[i] = fb()
			}()
		}
		wg.Wait()
		for _, err := range errs {
			if err != nil {
				return nil, err
			}
		}
		return out, nil
	}
}

// nativeTraverse applies f to every element when the traversal is built.
func nativeTraverse(f func(int) nativeIOE, as []int) func() ([]int, error) {
	fs := make([]nativeIOE, len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return nativeSequence(fs)
}

// nativeTraverseSeq runs the elements one after the other.
func nativeTraverseSeq(f func(int) nativeIOE, as []int) func() ([]int, error) {
	fs := make([]nativeIOE, len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return func() ([]int, error) {
		out := make([]int, len(fs))
		for i, fb := range fs {
			b, err := fb()
			if err != nil {
				return nil, err
			}
			out[i] = b
		}
		return out, nil
	}
}

func BenchmarkNative_TraverseArray10_Exec(b *testing.B) {
	m := nativeTraverse(nativeK, hotInput)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		as, err := m()
		hotUse(as)
		hotUse(err)
	}
}

func BenchmarkNative_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		as, err := nativeTraverse(nativeK, hotInput)()
		hotUse(as)
		hotUse(err)
	}
}

func BenchmarkNative_TailRec1000_Exec(b *testing.B) {
	m := func() (int, error) {
		n := 1000
		for n > 0 {
			var err error
			if n, err = nativeOf(n - 1)(); err != nil {
				return 0, err
			}
		}
		return n, nil
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

// hot_more_bench_test.go twins

func nativeIOK(a int) func() int { return func() int { return a + 1 } }

func nativeEitherK(a int) (int, error) { return a + 1, nil }

func nativeOptionK(a int) (int, bool) { return a + 1, true }

func nativeIOOf(a int) func() int { return func() int { return a } }

func nativeOnLeft(error) func() int { return nativeIOOf(0) }

func nativeRecover(error) nativeIOE { return nativeOf(0) }

func nativeLazyAlt() nativeIOE { return nativeOf(0) }

func nativeRelease(int) nativeIOE { return nativeOf(0) }

func nativeBracketRelease(int, int, error) nativeIOE { return nativeOf(0) }

func nativeIndexK(i int, a int) nativeIOE { return nativeOf(a + i) }

func nativeKeyK(_ string, a int) nativeIOE { return nativeOf(a + 1) }

func BenchmarkNative_Left_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeLeft(errBench)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Right_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeOf(i)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadMap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeMap(nativeOf(i), hotInc)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MapTo_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeMap(nativeOf(i), func(int) int { return i })()
		hotUse(a)
		hotUse(err)
	}
}

func nativeMapLeft(fa nativeIOE, f func(error) error) nativeIOE {
	return func() (int, error) {
		a, err := fa()
		if err != nil {
			return 0, f(err)
		}
		return a, nil
	}
}

func BenchmarkNative_MapLeft_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeMapLeft(nativeLeft(errBench), hotIdErr)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_BiMap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fa := nativeOf(i)
		m := func() (int, error) {
			a, err := fa()
			if err != nil {
				return 0, hotIdErr(err)
			}
			return hotInc(a), nil
		}
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadChain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChain(nativeOf(i), nativeK)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_ChainTo_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fa, fb := nativeOf(i), nativeOf(i)
		m := func() (int, error) {
			if _, err := fa(); err != nil {
				return 0, err
			}
			return fb()
		}
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_ChainFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChainFirst(nativeOf(i), nativeK)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadChainFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChainFirst(nativeOf(i), nativeK)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Flatten_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mma := nativeOfG(nativeOf(i))
		m := func() (int, error) {
			ma, err := mma()
			if err != nil {
				return 0, err
			}
			return ma()
		}
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadAp_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeApG(nativeOfG(hotInc), nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_ApSeq_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeApSeqG(nativeOfG(hotInc), nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadApSeq_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeApSeqG(nativeOfG(hotInc), nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_ApPar_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeApG(nativeOfG(hotInc), nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadApPar_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeApG(nativeOfG(hotInc), nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func nativeApFirst(first, second nativeIOE) nativeIOE {
	return nativeApG(nativeMapG(first, func(a int) func(int) int { return func(int) int { return a } }), second)
}

func nativeApSecond(first, second nativeIOE) nativeIOE {
	return nativeApG(nativeMapG(first, func(int) func(int) int { return func(x int) int { return x } }), second)
}

func BenchmarkNative_ApFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeApFirst(nativeOf(i), nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadApFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeApFirst(nativeOf(i), nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_ApSecond_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeApSecond(nativeOf(i), nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadApSecond_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeApSecond(nativeOf(i), nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Flap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeMapG(nativeOfG(hotInc), func(f func(int) int) int { return f(i) })()
		hotUse(a)
		hotUse(err)
	}
}

func nativeFold(fa nativeIOE, onLeft func(error) func() int, onRight func(int) func() int) func() int {
	return func() int {
		a, err := fa()
		if err != nil {
			return onLeft(err)()
		}
		return onRight(a)()
	}
}

func BenchmarkNative_Fold_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeFold(nativeOf(i), nativeOnLeft, nativeIOOf)())
	}
}

func BenchmarkNative_MonadFold_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeFold(nativeOf(i), nativeOnLeft, nativeIOOf)())
	}
}

func BenchmarkNative_GetOrElse_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fa := nativeLeft(errBench)
		m := func() int {
			a, err := fa()
			if err != nil {
				return nativeOnLeft(err)()
			}
			return a
		}
		hotUse(m())
	}
}

func nativeOrElse(fa nativeIOE, f func(error) nativeIOE) nativeIOE {
	return func() (int, error) {
		a, err := fa()
		if err != nil {
			return f(err)()
		}
		return a, nil
	}
}

func BenchmarkNative_OrElse_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeOrElse(nativeLeft(errBench), nativeRecover)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_ChainLeft_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeOrElse(nativeLeft(errBench), nativeRecover)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadChainLeft_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeOrElse(nativeLeft(errBench), nativeRecover)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_ChainFirstLeft_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fa := nativeLeft(errBench)
		m := func() (int, error) {
			a, err := fa()
			if err != nil {
				nativeRecover(err)()
				return 0, err
			}
			return a, nil
		}
		a, err := m()
		hotUse(a)
		hotUse(err)
	}
}

func nativeAlt(first nativeIOE, second func() nativeIOE) nativeIOE {
	return func() (int, error) {
		a, err := first()
		if err != nil {
			return second()()
		}
		return a, nil
	}
}

func BenchmarkNative_Alt_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeAlt(nativeLeft(errBench), nativeLazyAlt)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadAlt_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeAlt(nativeLeft(errBench), nativeLazyAlt)()
		hotUse(a)
		hotUse(err)
	}
}

func nativeFromEither(a int, err error) nativeIOE {
	return func() (int, error) { return a, err }
}

func BenchmarkNative_FromEither_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeFromEither(i, nil)()
		hotUse(a)
		hotUse(err)
	}
}

func nativeFromOption(onNone func() error, a int, ok bool) nativeIOE {
	return func() (int, error) {
		if !ok {
			return 0, onNone()
		}
		return a, nil
	}
}

func BenchmarkNative_FromOption_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeFromOption(hotOnNone, i, true)()
		hotUse(a)
		hotUse(err)
	}
}

func nativeFromIO(io func() int) nativeIOE {
	return func() (int, error) { return io(), nil }
}

func BenchmarkNative_FromIO_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeFromIO(nativeIOOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func nativeTryCatch(f func() (int, error), onThrow func(error) error) nativeIOE {
	return func() (int, error) {
		a, err := f()
		if err != nil {
			return 0, onThrow(err)
		}
		return a, nil
	}
}

func BenchmarkNative_TryCatch_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeTryCatch(hotTry, hotIdErr)()
		hotUse(a)
		hotUse(err)
	}
}

func nativeTryCatchError(f func() (int, error)) nativeIOE {
	return func() (int, error) { return f() }
}

func BenchmarkNative_TryCatchError_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeTryCatchError(hotTry)()
		hotUse(a)
		hotUse(err)
	}
}

func nativeChainEitherK(fa nativeIOE, f func(int) (int, error)) nativeIOE {
	return func() (int, error) {
		a, err := fa()
		if err != nil {
			return 0, err
		}
		return f(a)
	}
}

func BenchmarkNative_ChainEitherK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChainEitherK(nativeOf(i), nativeEitherK)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadChainEitherK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChainEitherK(nativeOf(i), nativeEitherK)()
		hotUse(a)
		hotUse(err)
	}
}

func nativeChainIOK(fa nativeIOE, f func(int) func() int) nativeIOE {
	return func() (int, error) {
		a, err := fa()
		if err != nil {
			return 0, err
		}
		return f(a)(), nil
	}
}

func BenchmarkNative_ChainIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChainIOK(nativeOf(i), nativeIOK)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadChainIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChainIOK(nativeOf(i), nativeIOK)()
		hotUse(a)
		hotUse(err)
	}
}

func nativeChainOptionK(onNone func() error, f func(int) (int, bool), fa nativeIOE) nativeIOE {
	return func() (int, error) {
		a, err := fa()
		if err != nil {
			return 0, err
		}
		b, ok := f(a)
		if !ok {
			return 0, onNone()
		}
		return b, nil
	}
}

func BenchmarkNative_ChainOptionK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChainOptionK(hotOnNone, nativeOptionK, nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func nativeChainFirstEitherK(fa nativeIOE, f func(int) (int, error)) nativeIOE {
	return func() (int, error) {
		a, err := fa()
		if err != nil {
			return 0, err
		}
		if _, err := f(a); err != nil {
			return 0, err
		}
		return a, nil
	}
}

func BenchmarkNative_ChainFirstEitherK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChainFirstEitherK(nativeOf(i), nativeEitherK)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadChainFirstEitherK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChainFirstEitherK(nativeOf(i), nativeEitherK)()
		hotUse(a)
		hotUse(err)
	}
}

func nativeChainFirstIOK(fa nativeIOE, f func(int) func() int) nativeIOE {
	return func() (int, error) {
		a, err := fa()
		if err != nil {
			return 0, err
		}
		f(a)()
		return a, nil
	}
}

func BenchmarkNative_ChainFirstIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChainFirstIOK(nativeOf(i), nativeIOK)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_MonadChainFirstIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeChainFirstIOK(nativeOf(i), nativeIOK)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_DoBindLet_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeDoBindLet()
		s, err := m()
		hotUse(s)
		hotUse(err)
	}
}

func BenchmarkNative_ApS_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fs := nativeMapG(nativeOfG(hotState{}), func(s hotState) func(int) hotState {
			return func(x int) hotState { return hotSetX(x)(s) }
		})
		m := nativeApG(fs, nativeOf(i))
		s, err := m()
		hotUse(s)
		hotUse(err)
	}
}

func BenchmarkNative_TraverseArrayWithIndex10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fs := make([]nativeIOE, len(hotInput))
		for j, a := range hotInput {
			fs[j] = nativeIndexK(j, a)
		}
		as, err := nativeSequence(fs)()
		hotUse(as)
		hotUse(err)
	}
}

func BenchmarkNative_TraverseArraySeq10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		as, err := nativeTraverseSeq(nativeK, hotInput)()
		hotUse(as)
		hotUse(err)
	}
}

func BenchmarkNative_TraverseArrayPar10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		as, err := nativeTraverse(nativeK, hotInput)()
		hotUse(as)
		hotUse(err)
	}
}

func BenchmarkNative_SequenceArray10_Build(b *testing.B) {
	in := make([]nativeIOE, len(hotInput))
	for i, a := range hotInput {
		in[i] = nativeOf(a)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		as, err := nativeSequence(in)()
		hotUse(as)
		hotUse(err)
	}
}

// nativeTraverseRecord applies f to every entry when the traversal is built
// and runs every entry on its own goroutine, like the parallel library
// TraverseRecord.
func nativeTraverseRecord(f func(string, int) nativeIOE, r map[string]int) func() (map[string]int, error) {
	keys := make([]string, 0, len(r))
	fs := make([]nativeIOE, 0, len(r))
	for k, a := range r {
		keys = append(keys, k)
		fs = append(fs, f(k, a))
	}
	return func() (map[string]int, error) {
		vals := make([]int, len(fs))
		errs := make([]error, len(fs))
		var wg sync.WaitGroup
		wg.Add(len(fs))
		for i, fb := range fs {
			go func() {
				defer wg.Done()
				vals[i], errs[i] = fb()
			}()
		}
		wg.Wait()
		out := make(map[string]int, len(fs))
		for i, err := range errs {
			if err != nil {
				return nil, err
			}
			out[keys[i]] = vals[i]
		}
		return out, nil
	}
}

// nativeTraverseRecordSeq runs the entries one after the other.
func nativeTraverseRecordSeq(f func(int) nativeIOE, r map[string]int) func() (map[string]int, error) {
	keys := make([]string, 0, len(r))
	fs := make([]nativeIOE, 0, len(r))
	for k, a := range r {
		keys = append(keys, k)
		fs = append(fs, f(a))
	}
	return func() (map[string]int, error) {
		out := make(map[string]int, len(fs))
		for i, fb := range fs {
			b, err := fb()
			if err != nil {
				return nil, err
			}
			out[keys[i]] = b
		}
		return out, nil
	}
}

func BenchmarkNative_TraverseRecord3_Build(b *testing.B) {
	f := func(_ string, a int) nativeIOE { return nativeK(a) }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r, err := nativeTraverseRecord(f, hotRecord)()
		hotUse(r)
		hotUse(err)
	}
}

func BenchmarkNative_TraverseRecordWithIndex3_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r, err := nativeTraverseRecord(nativeKeyK, hotRecord)()
		hotUse(r)
		hotUse(err)
	}
}

func BenchmarkNative_TraverseRecordSeq3_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r, err := nativeTraverseRecordSeq(nativeK, hotRecord)()
		hotUse(r)
		hotUse(err)
	}
}

// nativeBracket acquires, uses and releases the resource; a release error
// is reported only if the use succeeded, like the library Bracket.
func nativeBracket(acquire nativeIOE, use func(int) nativeIOE, release func(int, int, error) nativeIOE) nativeIOE {
	return func() (int, error) {
		a, err := acquire()
		if err != nil {
			return 0, err
		}
		b, bErr := use(a)()
		if _, err := release(a, b, bErr)(); err != nil {
			return 0, err
		}
		return b, bErr
	}
}

func BenchmarkNative_WithResource_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		release := func(r, _ int, bErr error) nativeIOE {
			rel := nativeRelease(r)
			if bErr == nil {
				return rel
			}
			return nativeMapLeft(rel, func(error) error { return bErr })
		}
		a, err := nativeBracket(nativeOf(i), nativeK, release)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Bracket_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeBracket(nativeOf(i), nativeK, nativeBracketRelease)()
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Memoize_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := sync.OnceValues(nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

func nativeDelay(d time.Duration, fa nativeIOE) nativeIOE {
	return func() (int, error) {
		time.Sleep(d)
		return fa()
	}
}

func BenchmarkNative_Delay_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeDelay(0, nativeOf(i))()
		hotUse(a)
		hotUse(err)
	}
}

// nativeSwap exchanges the two channels: the error becomes the value and the
// value becomes the left side.
func nativeSwap(fa nativeIOE) func() (error, int, bool) {
	return func() (error, int, bool) {
		a, err := fa()
		if err != nil {
			return err, 0, false
		}
		return nil, a, true
	}
}

func BenchmarkNative_Swap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e, a, isLeft := nativeSwap(nativeOf(i))()
		hotUse(e)
		hotUse(a)
		hotUse(isLeft)
	}
}

func nativeToIOOption(fa nativeIOE) func() (int, bool) {
	return func() (int, bool) {
		a, err := fa()
		return a, err == nil
	}
}

func BenchmarkNative_ToIOOption_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, ok := nativeToIOOption(nativeOf(i))()
		hotUse(a)
		hotUse(ok)
	}
}
