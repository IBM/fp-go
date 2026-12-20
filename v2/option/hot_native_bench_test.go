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

package option_test

// Hand-written Go equivalents of the hot path benchmarks, using the
// idiomatic (value, ok) pair instead of Option.

import (
	"testing"
)

func nativeK(a int) (int, bool) { return a + 1, true }

func nativeNoneK(int) (int, bool) { return 0, false }

func nativeMap(a int, ok bool, f func(int) int) (int, bool) {
	if !ok {
		return 0, false
	}
	return f(a), true
}

func nativeChain(a int, ok bool, f func(int) (int, bool)) (int, bool) {
	if !ok {
		return 0, false
	}
	return f(a)
}

func BenchmarkNative_Map_Build(b *testing.B) {
	v, vok := 1, true
	hotLoop(b, func() {
		a, ok := nativeMap(v, vok, hotInc)
		hotUse(a)
		hotUse(ok)
	})
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	v, vok := 1, true
	hotLoop(b, func() {
		a, ok := nativeChain(v, vok, nativeK)
		hotUse(a)
		hotUse(ok)
	})
}

func BenchmarkNative_ChainFirst_Build(b *testing.B) {
	v, vok := 1, true
	hotLoop(b, func() {
		a, ok := v, vok
		if ok {
			if _, kok := nativeK(a); !kok {
				a, ok = 0, false
			}
		}
		hotUse(a)
		hotUse(ok)
	})
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	fab, fabOk := hotInc, true
	fa, faOk := 1, true
	ap := func(f func(int) int, fok bool, a int, aok bool) (int, bool) {
		if fok && aok {
			return f(a), true
		}
		return 0, false
	}
	hotLoop(b, func() {
		a, ok := ap(fab, fabOk, fa, faOk)
		hotUse(a)
		hotUse(ok)
	})
}

func BenchmarkNative_Fold_Build(b *testing.B) {
	v, vok := 1, true
	hotLoop(b, func() {
		if vok {
			hotUse(hotInc(v))
		} else {
			hotUse(hotZero())
		}
	})
}

func BenchmarkNative_GetOrElse_Build(b *testing.B) {
	v, vok := 0, false
	hotLoop(b, func() {
		if vok {
			hotUse(v)
		} else {
			hotUse(hotZero())
		}
	})
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	hotLoop(b, func() {
		a, ok := nativeMap(1, true, hotInc)
		a, ok = nativeChain(a, ok, nativeK)
		a, ok = nativeMap(a, ok, hotInc)
		a, ok = nativeChain(a, ok, nativeK)
		hotUse(a)
		hotUse(ok)
	})
}

func BenchmarkNative_None_Pipeline_Build(b *testing.B) {
	hotLoop(b, func() {
		a, ok := nativeMap(0, false, hotInc)
		a, ok = nativeChain(a, ok, nativeK)
		a, ok = nativeMap(a, ok, hotInc)
		a, ok = nativeChain(a, ok, nativeNoneK)
		hotUse(a)
		hotUse(ok)
	})
}

func nativeTraverse(f func(int) (int, bool)) func([]int) ([]int, bool) {
	return func(as []int) ([]int, bool) {
		out := make([]int, len(as))
		for i, a := range as {
			b, ok := f(a)
			if !ok {
				return nil, false
			}
			out[i] = b
		}
		return out, true
	}
}

func BenchmarkNative_TraverseArray10(b *testing.B) {
	m := nativeTraverse(nativeK)
	hotLoop(b, func() {
		as, ok := m(hotInput)
		hotUse(as)
		hotUse(ok)
	})
}

type nativeOpt struct {
	v  int
	ok bool
}

func BenchmarkNative_SequenceArray10(b *testing.B) {
	as := make([]nativeOpt, len(hotInput))
	for i, a := range hotInput {
		as[i] = nativeOpt{v: a, ok: true}
	}
	sequence := func(rs []nativeOpt) ([]int, bool) {
		out := make([]int, len(rs))
		for i, r := range rs {
			if !r.ok {
				return nil, false
			}
			out[i] = r.v
		}
		return out, true
	}
	hotLoop(b, func() {
		vs, ok := sequence(as)
		hotUse(vs)
		hotUse(ok)
	})
}

func BenchmarkNative_DoBindLet(b *testing.B) {
	type state struct{ X, Y int }
	setX := func(x int) func(state) state { return func(s state) state { s.X = x; return s } }
	setY := func(y int) func(state) state { return func(s state) state { s.Y = y; return s } }
	hotLoop(b, func() {
		s := state{}
		x, ok := func(s state) (int, bool) { return s.Y + 1, true }(s)
		if !ok {
			hotUse(state{})
			hotUse(ok)
			return
		}
		s = setX(x)(s)
		s = setY(s.X * 2)(s)
		hotUse(s)
		hotUse(ok)
	})
}
