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

package statereaderioresult_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. A
// StateReaderIOResult[S, A] is modelled as a closure
// func(S, context.Context) (S, A, error); Chain is an if err != nil chain
// that threads the state and, like the library (context readerioresult
// Chain), checks ctx.Err() before every Kleisli step. Ap threads the state
// through the function side first and then the value side, sequentially,
// exactly like the library (statet.Ap over Chain). They define the floor
// that the library is measured against.

import (
	"context"
	"testing"
)

type nativeSRIOR func(int, context.Context) (int, int, error)

func nativeOf(a int) nativeSRIOR {
	return func(s int, _ context.Context) (int, int, error) { return s, a, nil }
}

func nativeK(a int) nativeSRIOR { return nativeOf(a + 1) }

func nativeMap(fa nativeSRIOR, f func(int) int) nativeSRIOR {
	return func(s int, ctx context.Context) (int, int, error) {
		s, a, err := fa(s, ctx)
		if err != nil {
			return s, 0, err
		}
		return s, f(a), nil
	}
}

func nativeChain(fa nativeSRIOR, f func(int) nativeSRIOR) nativeSRIOR {
	return func(s int, ctx context.Context) (int, int, error) {
		s, a, err := fa(s, ctx)
		if err != nil {
			return s, 0, err
		}
		fb := f(a)
		if ctx.Err() != nil {
			return s, 0, context.Cause(ctx)
		}
		return fb(s, ctx)
	}
}

func BenchmarkNative_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, a, err := nativeOf(i)(0, benchCtx)
		hotUse(s)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Map_Exec(b *testing.B) {
	m := nativeMap(nativeOf(1), hotInc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, a, err := m(0, benchCtx)
		hotUse(s)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMap(nativeOf(i), hotInc)
		s, a, err := m(0, benchCtx)
		hotUse(s)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Chain_Exec(b *testing.B) {
	m := nativeChain(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, a, err := m(0, benchCtx)
		hotUse(s)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeOf(i), nativeK)
		s, a, err := m(0, benchCtx)
		hotUse(s)
		hotUse(a)
		hotUse(err)
	}
}

// nativeAp threads the state through fab and then fa, checking ctx.Err()
// before fa like the library Ap (statet.Ap over the context Chain).
func nativeAp(fab func(int, context.Context) (int, func(int) int, error), fa nativeSRIOR) nativeSRIOR {
	return func(s int, ctx context.Context) (int, int, error) {
		s, f, err := fab(s, ctx)
		if err != nil {
			return s, 0, err
		}
		if ctx.Err() != nil {
			return s, 0, context.Cause(ctx)
		}
		s, a, err := fa(s, ctx)
		if err != nil {
			return s, 0, err
		}
		return s, f(a), nil
	}
}

func nativeOfFunc(f func(int) int) func(int, context.Context) (int, func(int) int, error) {
	return func(s int, _ context.Context) (int, func(int) int, error) { return s, f, nil }
}

func BenchmarkNative_Ap_Exec(b *testing.B) {
	m := nativeAp(nativeOfFunc(hotInc), nativeOf(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, a, err := m(0, benchCtx)
		hotUse(s)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeAp(nativeOfFunc(hotInc), nativeOf(i))
		s, a, err := m(0, benchCtx)
		hotUse(s)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Pipeline_Exec(b *testing.B) {
	m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(1), hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, a, err := m(0, benchCtx)
		hotUse(s)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(i), hotInc), nativeK), hotInc), nativeK)
		s, a, err := m(0, benchCtx)
		hotUse(s)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Left_Pipeline_Exec(b *testing.B) {
	left := func(s int, _ context.Context) (int, int, error) { return s, 0, errBench }
	m := nativeChain(nativeMap(nativeChain(nativeMap(left, hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, a, err := m(0, benchCtx)
		hotUse(s)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_DoBindLet_Exec(b *testing.B) {
	m := func(s int, ctx context.Context) (int, hotState, error) {
		st := hotState{}
		fx := nativeOf(st.Y + 1)
		if ctx.Err() != nil {
			return s, hotState{}, context.Cause(ctx)
		}
		s, x, err := fx(s, ctx)
		if err != nil {
			return s, hotState{}, err
		}
		st = hotSetX(x)(st)
		st = hotSetY(st.X * 2)(st)
		return s, st, nil
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, st, err := m(0, benchCtx)
		hotUse(s)
		hotUse(st)
		hotUse(err)
	}
}
