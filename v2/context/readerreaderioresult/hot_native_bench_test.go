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

package readerreaderioresult_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. A
// ReaderReaderIOResult[R, A] is modelled as a closure
// func(R) func(context.Context) (A, error); Chain is an if err != nil chain,
// TailRec a for loop. Like the library, every Kleisli step of Chain,
// ChainFirst, Bind and TailRec checks ctx.Err() before it runs. Ap runs its
// effects in parallel exactly like the library (the function on the calling
// goroutine, the value on a second one, a sync.WaitGroup, and a sub-context
// that is cancelled when either side fails); TraverseArray runs every element
// on its own goroutine. They define the floor that the library is measured
// against.

import (
	"context"
	"sync"
	"testing"
)

type nativeRRIOR func(int) func(context.Context) (int, error)

func nativeOf(a int) nativeRRIOR {
	return func(int) func(context.Context) (int, error) {
		return func(context.Context) (int, error) { return a, nil }
	}
}

func nativeK(a int) nativeRRIOR { return nativeOf(a + 1) }

func nativeMap(fa nativeRRIOR, f func(int) int) nativeRRIOR {
	return func(r int) func(context.Context) (int, error) {
		return func(ctx context.Context) (int, error) {
			a, err := fa(r)(ctx)
			if err != nil {
				return 0, err
			}
			return f(a), nil
		}
	}
}

func nativeChain(fa nativeRRIOR, f func(int) nativeRRIOR) nativeRRIOR {
	return func(r int) func(context.Context) (int, error) {
		return func(ctx context.Context) (int, error) {
			a, err := fa(r)(ctx)
			if err != nil {
				return 0, err
			}
			fb := f(a)
			if ctx.Err() != nil {
				return 0, context.Cause(ctx)
			}
			return fb(r)(ctx)
		}
	}
}

func BenchmarkNative_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := nativeOf(i)(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Map_Exec(b *testing.B) {
	m := nativeMap(nativeOf(1), hotInc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMap(nativeOf(i), hotInc)
		a, err := m(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Chain_Exec(b *testing.B) {
	m := nativeChain(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeOf(i), nativeK)
		a, err := m(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_ChainFirst_Exec(b *testing.B) {
	fa := nativeOf(1)
	m := func(r int) func(context.Context) (int, error) {
		return func(ctx context.Context) (int, error) {
			a, err := fa(r)(ctx)
			if err != nil {
				return 0, err
			}
			fb := nativeK(a)
			if ctx.Err() != nil {
				return 0, context.Cause(ctx)
			}
			if _, err := fb(r)(ctx); err != nil {
				return 0, err
			}
			return a, nil
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

// nativeAp runs fab on the calling goroutine and fa on a second one, like
// the parallel library Ap. Both run against a sub-context that is cancelled
// as soon as one of them fails.
func nativeAp(fab func(int) func(context.Context) (func(int) int, error), fa nativeRRIOR) nativeRRIOR {
	return func(r int) func(context.Context) (int, error) {
		return func(ctx context.Context) (int, error) {
			if ctx.Err() != nil {
				return 0, context.Cause(ctx)
			}
			ctxSub, cancel := context.WithCancelCause(ctx)
			defer cancel(nil)
			var (
				wg   sync.WaitGroup
				a    int
				aErr error
			)
			wg.Add(1)
			go func() {
				defer wg.Done()
				if ctxSub.Err() != nil {
					aErr = context.Cause(ctxSub)
					return
				}
				if a, aErr = fa(r)(ctxSub); aErr != nil {
					cancel(aErr)
				}
			}()
			var (
				f   func(int) int
				err error
			)
			if ctxSub.Err() != nil {
				err = context.Cause(ctxSub)
			} else if f, err = fab(r)(ctxSub); err != nil {
				cancel(err)
			}
			wg.Wait()
			if err != nil {
				return 0, err
			}
			if aErr != nil {
				return 0, aErr
			}
			return f(a), nil
		}
	}
}

func nativeOfFunc(f func(int) int) func(int) func(context.Context) (func(int) int, error) {
	return func(int) func(context.Context) (func(int) int, error) {
		return func(context.Context) (func(int) int, error) { return f, nil }
	}
}

func BenchmarkNative_Ap_Exec(b *testing.B) {
	m := nativeAp(nativeOfFunc(hotInc), nativeOf(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeAp(nativeOfFunc(hotInc), nativeOf(i))
		a, err := m(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Pipeline_Exec(b *testing.B) {
	m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(1), hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(i), hotInc), nativeK), hotInc), nativeK)
		a, err := m(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_Left_Pipeline_Exec(b *testing.B) {
	left := func(int) func(context.Context) (int, error) {
		return func(context.Context) (int, error) { return 0, errBench }
	}
	m := nativeChain(nativeMap(nativeChain(nativeMap(left, hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}

func BenchmarkNative_DoBindLet_Exec(b *testing.B) {
	m := func(r int) func(context.Context) (hotState, error) {
		return func(ctx context.Context) (hotState, error) {
			s := hotState{}
			fx := nativeOf(s.Y + 1)
			if ctx.Err() != nil {
				return hotState{}, context.Cause(ctx)
			}
			x, err := fx(r)(ctx)
			if err != nil {
				return hotState{}, err
			}
			s = hotSetX(x)(s)
			s = hotSetY(s.X * 2)(s)
			return s, nil
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, err := m(1)(benchCtx)
		hotUse(s)
		hotUse(err)
	}
}

// nativeTraverse runs every element on its own goroutine, like the parallel
// library TraverseArray, and reports the leftmost error.
func nativeTraverse(f func(int) nativeRRIOR, as []int) func(int) func(context.Context) ([]int, error) {
	fs := make([]nativeRRIOR, len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return func(r int) func(context.Context) ([]int, error) {
		return func(ctx context.Context) ([]int, error) {
			out := make([]int, len(fs))
			errs := make([]error, len(fs))
			var wg sync.WaitGroup
			wg.Add(len(fs))
			for i, fb := range fs {
				go func() {
					defer wg.Done()
					out[i], errs[i] = fb(r)(ctx)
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
}

func BenchmarkNative_TraverseArray10_Exec(b *testing.B) {
	m := nativeTraverse(nativeK, hotInput)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		as, err := m(1)(benchCtx)
		hotUse(as)
		hotUse(err)
	}
}

func BenchmarkNative_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		as, err := nativeTraverse(nativeK, hotInput)(1)(benchCtx)
		hotUse(as)
		hotUse(err)
	}
}

func BenchmarkNative_TailRec1000_Exec(b *testing.B) {
	m := func(r int) func(context.Context) (int, error) {
		return func(ctx context.Context) (int, error) {
			n := 1000
			for n > 0 {
				if ctx.Err() != nil {
					return 0, context.Cause(ctx)
				}
				var err error
				if n, err = nativeOf(n - 1)(r)(ctx); err != nil {
					return 0, err
				}
			}
			return n, nil
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a, err := m(1)(benchCtx)
		hotUse(a)
		hotUse(err)
	}
}
