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

package either_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. An Either[error, A] is
// modelled as the pair (A, error) (or a small struct where a value has to
// be stored in a slice); Map and Chain are if err != nil checks, AltAll is a
// "first success, else last error" loop, Eitherize is the plain
// (int, error) function, TraverseArray and SequenceArray are loops into a
// pre-sized slice that stop at the first error. They define the floor that
// the library is measured against.

import (
	"errors"
	"iter"
	"slices"
	"testing"
)

type nativeResult struct {
	v   int
	err error
}

var (
	nativeAlts = []nativeResult{
		{err: errors.New("error1")},
		{err: errors.New("error2")},
		{v: 42},
		{v: 100},
	}
	nativeAllLeft = []nativeResult{
		{err: errors.New("error1")},
		{err: errors.New("error2")},
		{err: errors.New("error3")},
	}
	nativeStart = nativeResult{err: errors.New("start")}
)

func nativeK(a int) (int, error) { return a + 1, nil }

func nativeLeftK(int) (int, error) { return 0, hotErr }

func nativeMap(a int, err error, f func(int) int) (int, error) {
	if err != nil {
		return 0, err
	}
	return f(a), nil
}

func nativeChain(a int, err error, f func(int) (int, error)) (int, error) {
	if err != nil {
		return 0, err
	}
	return f(a)
}

func nativeAltAllArray(start nativeResult) func([]nativeResult) nativeResult {
	if start.err == nil {
		return func([]nativeResult) nativeResult { return start }
	}
	return func(as []nativeResult) nativeResult {
		last := start
		for _, e := range as {
			if e.err == nil {
				return e
			}
			last = e
		}
		return last
	}
}

func nativeAltAllSeq(start nativeResult) func(iter.Seq[nativeResult]) nativeResult {
	if start.err == nil {
		return func(iter.Seq[nativeResult]) nativeResult { return start }
	}
	return func(as iter.Seq[nativeResult]) nativeResult {
		last := start
		for e := range as {
			if e.err == nil {
				return e
			}
			last = e
		}
		return last
	}
}

func BenchmarkNative_AltAllArray(b *testing.B) {
	m := nativeAltAllArray(nativeStart)
	hotLoop(b, func() { hotUse(m(nativeAlts)) })
}

func BenchmarkNative_AltAllArray_AllLeft(b *testing.B) {
	m := nativeAltAllArray(nativeStart)
	hotLoop(b, func() { hotUse(m(nativeAllLeft)) })
}

func BenchmarkNative_AltAllSeq(b *testing.B) {
	m := nativeAltAllSeq(nativeStart)
	hotLoop(b, func() { hotUse(m(slices.Values(nativeAlts))) })
}

func BenchmarkNative_AltAllSeq_AllLeft(b *testing.B) {
	m := nativeAltAllSeq(nativeStart)
	hotLoop(b, func() { hotUse(m(slices.Values(nativeAllLeft))) })
}

func BenchmarkNative_Map_Build(b *testing.B) {
	v, verr := 1, error(nil)
	hotLoop(b, func() {
		a, err := nativeMap(v, verr, hotInc)
		hotUse(a)
		hotUse(err)
	})
}

func BenchmarkNative_Chain_Build(b *testing.B) {
	v, verr := 1, error(nil)
	hotLoop(b, func() {
		a, err := nativeChain(v, verr, nativeK)
		hotUse(a)
		hotUse(err)
	})
}

func BenchmarkNative_Ap_Build(b *testing.B) {
	fab, fabErr := hotInc, error(nil)
	fa, faErr := 1, error(nil)
	ap := func(f func(int) int, ferr error, a int, aerr error) (int, error) {
		if ferr != nil {
			return 0, ferr
		}
		if aerr != nil {
			return 0, aerr
		}
		return f(a), nil
	}
	hotLoop(b, func() {
		a, err := ap(fab, fabErr, fa, faErr)
		hotUse(a)
		hotUse(err)
	})
}

func BenchmarkNative_Pipeline_Build(b *testing.B) {
	hotLoop(b, func() {
		a, err := nativeMap(1, nil, hotInc)
		a, err = nativeChain(a, err, nativeK)
		a, err = nativeMap(a, err, hotInc)
		a, err = nativeChain(a, err, nativeK)
		hotUse(a)
		hotUse(err)
	})
}

func BenchmarkNative_Left_Pipeline_Build(b *testing.B) {
	hotLoop(b, func() {
		a, err := nativeMap(0, hotErr, hotInc)
		a, err = nativeChain(a, err, nativeK)
		a, err = nativeMap(a, err, hotInc)
		a, err = nativeChain(a, err, nativeLeftK)
		hotUse(a)
		hotUse(err)
	})
}

func BenchmarkNative_Eitherize(b *testing.B) {
	m := hotParse
	hotLoop(b, func() {
		a, err := m("42")
		hotUse(a)
		hotUse(err)
	})
}

func nativeTraverse(f func(int) (int, error)) func([]int) ([]int, error) {
	return func(as []int) ([]int, error) {
		out := make([]int, len(as))
		for i, a := range as {
			b, err := f(a)
			if err != nil {
				return nil, err
			}
			out[i] = b
		}
		return out, nil
	}
}

func BenchmarkNative_TraverseArray10(b *testing.B) {
	m := nativeTraverse(nativeK)
	hotLoop(b, func() {
		as, err := m(hotInput)
		hotUse(as)
		hotUse(err)
	})
}

func BenchmarkNative_SequenceArray10(b *testing.B) {
	as := make([]nativeResult, len(hotInput))
	for i, a := range hotInput {
		as[i] = nativeResult{v: a}
	}
	sequence := func(rs []nativeResult) ([]int, error) {
		out := make([]int, len(rs))
		for i, r := range rs {
			if r.err != nil {
				return nil, r.err
			}
			out[i] = r.v
		}
		return out, nil
	}
	hotLoop(b, func() {
		vs, err := sequence(as)
		hotUse(vs)
		hotUse(err)
	})
}

func BenchmarkNative_DoBindLet(b *testing.B) {
	type state struct{ X, Y int }
	setX := func(x int) func(state) state { return func(s state) state { s.X = x; return s } }
	setY := func(y int) func(state) state { return func(s state) state { s.Y = y; return s } }
	hotLoop(b, func() {
		s := state{}
		x, err := func(s state) (int, error) { return s.Y + 1, nil }(s)
		if err != nil {
			hotUse(state{})
			hotUse(err)
			return
		}
		s = setX(x)(s)
		s = setY(s.X * 2)(s)
		hotUse(s)
		hotUse(err)
	})
}
