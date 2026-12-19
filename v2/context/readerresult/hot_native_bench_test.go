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

package readerresult_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. A ReaderResult[A] is
// modelled as a closure func(context.Context) (A, error); Chain is an
// if err != nil chain, TailRec a for loop. Like the library (WithContextK),
// every Kleisli step of Chain, ChainFirst, Bind, TraverseArray and TailRec
// checks ctx.Err() before it runs. Everything is sequential, there is no IO
// layer. They define the floor that the library is measured against.

import (
	"context"
	"testing"
)

type nativeRR func(context.Context) (int, error)

func nativeOf(a int) nativeRR {
	return func(context.Context) (int, error) { return a, nil }
}

func nativeK(a int) nativeRR { return nativeOf(a + 1) }

func nativeMap(fa nativeRR, f func(int) int) nativeRR {
	return func(ctx context.Context) (int, error) {
		a, err := fa(ctx)
		if err != nil {
			return 0, err
		}
		return f(a), nil
	}
}

func nativeChain(fa nativeRR, f func(int) nativeRR) nativeRR {
	return func(ctx context.Context) (int, error) {
		a, err := fa(ctx)
		if err != nil {
			return 0, err
		}
		fb := f(a)
		if ctx.Err() != nil {
			return 0, context.Cause(ctx)
		}
		return fb(ctx)
	}
}

func BenchmarkNative_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeOf(i)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Map_Exec(b *testing.B) {
	m := nativeMap(nativeOf(1), hotInc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMap(nativeOf(i), hotInc)
		a, err := m(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Chain_Exec(b *testing.B) {
	m := nativeChain(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeOf(i), nativeK)
		a, err := m(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_ChainFirst_Exec(b *testing.B) {
	fa := nativeOf(1)
	m := func(ctx context.Context) (int, error) {
		a, err := fa(ctx)
		if err != nil {
			return 0, err
		}
		fb := nativeK(a)
		if ctx.Err() != nil {
			return 0, context.Cause(ctx)
		}
		if _, err := fb(ctx); err != nil {
			return 0, err
		}
		return a, nil
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

// nativeAp runs fab and then fa on the calling goroutine, like the
// sequential library Ap.
func nativeAp(fab func(context.Context) (func(int) int, error), fa nativeRR) nativeRR {
	return func(ctx context.Context) (int, error) {
		f, err := fab(ctx)
		if err != nil {
			return 0, err
		}
		a, err := fa(ctx)
		if err != nil {
			return 0, err
		}
		return f(a), nil
	}
}

func nativeOfFunc(f func(int) int) func(context.Context) (func(int) int, error) {
	return func(context.Context) (func(int) int, error) { return f, nil }
}

func BenchmarkNative_Ap_Exec(b *testing.B) {
	m := nativeAp(nativeOfFunc(hotInc), nativeOf(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeAp(nativeOfFunc(hotInc), nativeOf(i))
		a, err := m(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Pipeline_Exec(b *testing.B) {
	m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(1), hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(i), hotInc), nativeK), hotInc), nativeK)
		a, err := m(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Left_Pipeline_Exec(b *testing.B) {
	left := func(context.Context) (int, error) { return 0, errBench }
	m := nativeChain(nativeMap(nativeChain(nativeMap(left, hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_DoBindLet_Exec(b *testing.B) {
	m := func(ctx context.Context) (hotState, error) {
		s := hotState{}
		fx := nativeOf(s.Y + 1)
		if ctx.Err() != nil {
			return hotState{}, context.Cause(ctx)
		}
		x, err := fx(ctx)
		if err != nil {
			return hotState{}, err
		}
		s = hotSetX(x)(s)
		s = hotSetY(s.X * 2)(s)
		return s, nil
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, err := m(benchCtx)
		hotUse(s)
		hotUse(err)
	}
}

// nativeTraverse applies f to every element when built and runs the
// results in order at run time, checking ctx.Err() before every element and
// stopping at the first error.
func nativeTraverse(f func(int) nativeRR, as []int) func(context.Context) ([]int, error) {
	fs := make([]nativeRR, len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return func(ctx context.Context) ([]int, error) {
		out := make([]int, len(fs))
		for i, fb := range fs {
			if ctx.Err() != nil {
				return nil, context.Cause(ctx)
			}
			b, err := fb(ctx)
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
		as, err := m(benchCtx)
		hotUse(as)
		hotUse(err)
	}
}

func BenchmarkNative_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		as, err := nativeTraverse(nativeK, hotInput)(benchCtx)
		hotUse(as)
		hotUse(err)
	}
}

func BenchmarkNative_TailRec1000_Exec(b *testing.B) {
	m := func(ctx context.Context) (int, error) {
		n := 1000
		for n > 0 {
			if ctx.Err() != nil {
				return 0, context.Cause(ctx)
			}
			var err error
			if n, err = nativeOf(n - 1)(ctx); err != nil {
				return 0, err
			}
		}
		return n, nil
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}
