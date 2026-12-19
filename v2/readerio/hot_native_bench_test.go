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

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go and hot_extra_bench_test.go, written in plain idiomatic
// Go. A ReaderIO[R, A] is modelled as a closure func(R) func() A; Chain calls
// the next closure with the same environment, TailRec is a for loop, Ap and
// TraverseArray run their effects in parallel exactly like the library (one
// goroutine per value, a sync.WaitGroup, a pre-sized result slice). They
// define the floor that the library is measured against.

import (
	"sync"
	"testing"
	"time"
)

type nativeRIO = func(int) func() int

func nativeOfG[A any](a A) func(int) func() A {
	return func(int) func() A { return func() A { return a } }
}

func nativeOf(a int) nativeRIO { return nativeOfG(a) }

func nativeK(a int) nativeRIO { return nativeOf(a + 1) }

func nativeIOK(a int) func() int { return func() int { return a + 1 } }

func nativeMapG[A, B any](fa func(int) func() A, f func(A) B) func(int) func() B {
	return func(r int) func() B {
		return func() B { return f(fa(r)()) }
	}
}

func nativeMap(fa nativeRIO, f func(int) int) nativeRIO { return nativeMapG(fa, f) }

func nativeChain(fa nativeRIO, f func(int) nativeRIO) nativeRIO {
	return func(r int) func() int {
		return func() int { return f(fa(r)())(r)() }
	}
}

func nativeChainFirst(fa nativeRIO, f func(int) nativeRIO) nativeRIO {
	return func(r int) func() int {
		return func() int {
			a := fa(r)()
			f(a)(r)()
			return a
		}
	}
}

// nativeApG runs fab on the calling goroutine and fa on a second one, like
// the parallel library Ap.
func nativeApG[A, B any](fab func(int) func() func(A) B, fa func(int) func() A) func(int) func() B {
	return func(r int) func() B {
		fio, aio := fab(r), fa(r)
		return func() B {
			var (
				wg sync.WaitGroup
				a  A
			)
			wg.Add(1)
			go func() {
				defer wg.Done()
				a = aio()
			}()
			f := fio()
			wg.Wait()
			return f(a)
		}
	}
}

// nativeApSeq runs fab, then fa, on the calling goroutine.
func nativeApSeq(fab func(int) func() func(int) int, fa nativeRIO) nativeRIO {
	return func(r int) func() int {
		return func() int {
			f := fab(r)()
			return f(fa(r)())
		}
	}
}

func BenchmarkNative_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeOf(i)(1)())
	}
}

func BenchmarkNative_Map_Exec(b *testing.B) {
	m := nativeMap(nativeOf(1), hotInc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkNative_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMap(nativeOf(i), hotInc)
		hotUse(m(1)())
	}
}

func BenchmarkNative_Chain_Exec(b *testing.B) {
	m := nativeChain(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeOf(i), nativeK)
		hotUse(m(1)())
	}
}

func BenchmarkNative_ChainFirst_Exec(b *testing.B) {
	m := nativeChainFirst(nativeOf(1), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkNative_Ap_Exec(b *testing.B) {
	m := nativeApG(nativeOfG(hotInc), nativeOf(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeApG(nativeOfG(hotInc), nativeOf(i))
		hotUse(m(1)())
	}
}

func BenchmarkNative_Pipeline_Exec(b *testing.B) {
	m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(1), hotInc), nativeK), hotInc), nativeK)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeChain(nativeMap(nativeChain(nativeMap(nativeOf(i), hotInc), nativeK), hotInc), nativeK)
		hotUse(m(1)())
	}
}

func nativeDoBindLet() func(int) func() hotState {
	return func(r int) func() hotState {
		return func() hotState {
			s := hotState{}
			s = hotSetX(nativeOf(s.Y + 1)(r)())(s)
			s = hotSetY(s.X * 2)(s)
			return s
		}
	}
}

func BenchmarkNative_DoBindLet_Exec(b *testing.B) {
	m := nativeDoBindLet()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

// nativeSequence runs every element on its own goroutine, like the parallel
// library SequenceArray / TraverseArray.
func nativeSequence(fs []nativeRIO) func(int) func() []int {
	return func(r int) func() []int {
		return func() []int {
			out := make([]int, len(fs))
			var wg sync.WaitGroup
			wg.Add(len(fs))
			for i, fb := range fs {
				go func() {
					defer wg.Done()
					out[i] = fb(r)()
				}()
			}
			wg.Wait()
			return out
		}
	}
}

// nativeTraverse applies f to every element when the traversal is built.
func nativeTraverse(f func(int) nativeRIO, as []int) func(int) func() []int {
	fs := make([]nativeRIO, len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return nativeSequence(fs)
}

func BenchmarkNative_TraverseArray10_Exec(b *testing.B) {
	m := nativeTraverse(nativeK, hotInput)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkNative_TraverseArray10_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeTraverse(nativeK, hotInput)
		hotUse(m(1)())
	}
}

func BenchmarkNative_TailRec1000_Exec(b *testing.B) {
	m := func(r int) func() int {
		return func() int {
			n := 1000
			for n > 0 {
				n = nativeOf(n - 1)(r)()
			}
			return n
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

// hot_extra_bench_test.go twins

func BenchmarkNative_MonadMap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeMap(nativeOf(i), hotInc)(1)())
	}
}

func BenchmarkNative_MonadChain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeChain(nativeOf(i), nativeK)(1)())
	}
}

func BenchmarkNative_MonadChainFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeChainFirst(nativeOf(i), nativeK)(1)())
	}
}

func BenchmarkNative_MonadAp_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeApG(nativeOfG(hotInc), nativeOf(i))(1)())
	}
}

func BenchmarkNative_MonadApSeq_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeApSeq(nativeOfG(hotInc), nativeOf(i))(1)())
	}
}

func BenchmarkNative_MonadApPar_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeApG(nativeOfG(hotInc), nativeOf(i))(1)())
	}
}

func BenchmarkNative_ChainFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeChainFirst(nativeOf(i), nativeK)(1)())
	}
}

func BenchmarkNative_Flatten_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mma := nativeOfG(nativeOf(i))
		m := func(r int) func() int {
			return func() int { return mma(r)()(r)() }
		}
		hotUse(m(1)())
	}
}

func BenchmarkNative_ChainIOK_Exec(b *testing.B) {
	fa := nativeOf(1)
	m := func(r int) func() int {
		return func() int { return nativeIOK(fa(r)())() }
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkNative_ChainIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fa := nativeOf(i)
		m := func(r int) func() int {
			return func() int { return nativeIOK(fa(r)())() }
		}
		hotUse(m(1)())
	}
}

func BenchmarkNative_ChainFirstIOK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fa := nativeOf(i)
		m := func(r int) func() int {
			return func() int {
				a := fa(r)()
				nativeIOK(a)()
				return a
			}
		}
		hotUse(m(1)())
	}
}

func BenchmarkNative_ChainReaderK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fa := nativeOf(i)
		m := func(r int) func() int {
			return func() int { return hotReaderK(fa(r)())(r) }
		}
		hotUse(m(1)())
	}
}

func BenchmarkNative_ChainFirstReaderK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fa := nativeOf(i)
		m := func(r int) func() int {
			return func() int {
				a := fa(r)()
				hotReaderK(a)(r)
				return a
			}
		}
		hotUse(m(1)())
	}
}

func BenchmarkNative_MapTo_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeMap(nativeOf(1), func(int) int { return i })(1)())
	}
}

func BenchmarkNative_Flap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMapG(nativeOfG(hotInc), func(f func(int) int) int { return f(i) })
		hotUse(m(1)())
	}
}

func BenchmarkNative_ApFirst_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		first := nativeMapG(nativeOf(i), func(a int) func(int) int { return func(int) int { return a } })
		hotUse(nativeApG(first, nativeOf(1))(1)())
	}
}

func BenchmarkNative_ApSecond_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		first := nativeMapG(nativeOf(i), func(int) func(int) int { return func(x int) int { return x } })
		hotUse(nativeApG(first, nativeOf(1))(1)())
	}
}

func BenchmarkNative_Ask_Exec(b *testing.B) {
	m := func(r int) func() int { return func() int { return r } }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(i)())
	}
}

func nativeAsks(f func(int) int) nativeRIO {
	return func(r int) func() int { return func() int { return f(r) } }
}

func BenchmarkNative_Asks_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeAsks(hotInc)(i)())
	}
}

func nativeFromIO(io func() int) nativeRIO {
	return func(int) func() int { return io }
}

func BenchmarkNative_FromIO_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeFromIO(func() int { return i })(1)())
	}
}

func BenchmarkNative_Defer_Exec(b *testing.B) {
	gen := func() nativeRIO { return nativeOf(1) }
	m := func(r int) func() int {
		return func() int { return gen()(r)() }
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

// nativeMemoize computes the value once, with the environment of the first
// call, like the library Memoize.
func nativeMemoize(rdr nativeRIO) nativeRIO {
	var (
		once   sync.Once
		result int
	)
	return func(r int) func() int {
		return func() int {
			once.Do(func() { result = rdr(r)() })
			return result
		}
	}
}

func BenchmarkNative_Memoize_Exec(b *testing.B) {
	m := nativeMemoize(nativeOf(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkNative_Memoize_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeMemoize(nativeOf(i))(1)())
	}
}

func nativeDelay(d time.Duration, fa nativeRIO) nativeRIO {
	return func(r int) func() int {
		io := fa(r)
		return func() int {
			time.Sleep(d)
			return io()
		}
	}
}

func BenchmarkNative_Delay_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeDelay(0, nativeOf(i))(1)())
	}
}

// nativeWithResource acquires, uses and releases the resource in sequence,
// like the library Bracket.
func nativeWithResource(onCreate nativeRIO, onRelease func(int) nativeRIO) func(func(int) nativeRIO) nativeRIO {
	return func(use func(int) nativeRIO) nativeRIO {
		return func(r int) func() int {
			return func() int {
				a := onCreate(r)()
				res := use(a)(r)()
				onRelease(a)(r)()
				return res
			}
		}
	}
}

func BenchmarkNative_WithResource_Build(b *testing.B) {
	release := func(int) nativeRIO { return nativeOf(0) }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(nativeWithResource(nativeOf(i), release)(nativeK)(1)())
	}
}

func BenchmarkNative_DoBindLet_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeDoBindLet()
		hotUse(m(1)())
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
		hotUse(m(1)())
	}
}

func BenchmarkNative_BindTo_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := nativeMapG(nativeOf(i), func(x int) hotState { return hotState{X: x} })
		hotUse(m(1)())
	}
}

func BenchmarkNative_TraverseArrayWithIndex10_Build(b *testing.B) {
	f := func(i, a int) nativeRIO { return nativeOf(i + a) }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fs := make([]nativeRIO, len(hotInput))
		for j, a := range hotInput {
			fs[j] = f(j, a)
		}
		hotUse(nativeSequence(fs)(1)())
	}
}

func BenchmarkNative_SequenceArray10_Exec(b *testing.B) {
	in := make([]nativeRIO, len(hotInput))
	for i, a := range hotInput {
		in[i] = nativeOf(a)
	}
	m := nativeSequence(in)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}
