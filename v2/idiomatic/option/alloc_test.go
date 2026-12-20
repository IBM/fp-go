//go:build !race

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

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.
//
// Floors other than 0 are documented by class:
//   1 the result value itself (slice, map)
//   2 a user callback that allocates by itself
//   3 a closure that genuinely escapes (returned from a call that is not inlined)
//   4 concurrency state that must live on the heap
//
// The Exec guards build the operator once and run it through a captured
// variable, the Build guards build and run the operator inside the measured
// function, so that the operator closure only escapes when its constructor
// does not inline.

import (
	"testing"

	"github.com/IBM/fp-go/v2/eq"
	O "github.com/IBM/fp-go/v2/idiomatic/option"
	"github.com/IBM/fp-go/v2/optics/lens"
	"github.com/IBM/fp-go/v2/ord"
	"github.com/stretchr/testify/assert"
)

type allocState struct {
	X int
	Y int
}

// The fixtures below do not allocate by themselves (they are top level
// functions or package level values), so that the guards only count what the
// library allocates.
var (
	allocInts     = []int{1, 2, 3, 4, 5}
	allocRecord   = map[string]int{"a": 1, "b": 2, "c": 3}
	allocXLens    = lens.MakeLens(allocGetX, allocSetX)
	allocEq       = eq.FromStrictEquals[int]()
	allocOrd      = ord.FromStrictCompare[int]()
	allocPtr      = new(int)
	allocAny      any
	allocSink     int
	allocOkSink   bool
	allocPtrSink  *int
	allocAnySink  any
	allocStateOut allocState
)

func allocInc(a int) int { return a + 1 }

func allocK(a int) (int, bool) { return a + 1, a >= 0 }

func allocKNone(int) (int, bool) { return 0, false }

func allocIdxK(i, a int) (int, bool) { return i + a, true }

func allocRecK(_ string, a int) (int, bool) { return a, true }

func allocPred(a int) bool { return a > 0 }

func allocZero() int { return 0 }

func allocLazy() (int, bool) { return 9, true }

func allocAdd(b, a int) int { return b + a }

func allocGetX(s allocState) int { return s.X }

func allocSetX(s allocState, x int) allocState { s.X = x; return s }

func allocSetY(y int) func(allocState) allocState { return allocSetYFn[y&1] }

var allocSetYFn = [2]func(allocState) allocState{
	func(s allocState) allocState { s.Y = 0; return s },
	func(s allocState) allocState { s.Y = 1; return s },
}

func allocStateK(s allocState) (int, bool) { return s.X, true }

func allocStateX(s allocState) int { return s.X }

func allocToState(a int) allocState { return allocState{X: a} }

func allocsPerRun(t *testing.T, f func()) float64 {
	t.Helper()
	if testing.CoverMode() != "" {
		// coverage counters change inlining and therefore escape analysis
		t.Skip("allocation guards do not apply to coverage builds")
	}
	return testing.AllocsPerRun(100, f)
}

func useInt(a int, ok bool) {
	allocSink = a
	allocOkSink = ok
}

func useState(s allocState, ok bool) {
	allocStateOut = s
	allocOkSink = ok
}

type allocOp struct {
	name string
	run  func()
}

func TestAllocs_Exec(t *testing.T) {
	mMap := O.Map(allocInc)
	mChain := O.Chain(allocK)
	mChainFirst := O.ChainFirst(allocK)
	mAp := O.Ap[int](1, true)
	mApNone := O.Ap[int](0, false)
	mMapTo := O.MapTo[int](2)
	mChainTo := O.ChainTo[int](2, true)
	mFlap := O.Flap[int](1)
	mAlt := O.Alt(allocLazy)
	mFold := O.Fold(allocZero, allocInc)
	mGetOrElse := O.GetOrElse(allocZero)
	mReduce := O.Reduce(allocAdd, 1)
	mFilter := O.Filter(allocPred)
	mFromPredicate := O.FromPredicate(allocPred)
	mFromZero := O.FromZero[int]()
	mFromNonZero := O.FromNonZero[int]()
	mFromEq := O.FromEq(allocEq)(1)
	mBind := O.Bind(allocSetY, allocStateK)
	mLet := O.Let(allocSetY, allocStateX)
	mLetTo := O.LetTo(allocSetY, 1)
	mBindTo := O.BindTo(allocToState)
	mApS := O.ApS(allocSetY)(1, true)
	mLetL := O.LetL(allocXLens, allocInc)
	mLetToL := O.LetToL(allocXLens, 2)
	mApSL := O.ApSL(allocXLens)(2, true)
	mTraverseTuple2 := O.TraverseTuple2(allocK, allocK)
	mFlow2 := O.Flow2(mMap, mChain)
	mTraverseArrayNone := O.TraverseArray(allocKNone)
	ops := []allocOp{
		{"Map", func() { useInt(mMap(1, true)); useInt(mMap(0, false)) }},
		{"Chain", func() { useInt(mChain(1, true)); useInt(mChain(0, false)) }},
		{"ChainFirst", func() { useInt(mChainFirst(1, true)); useInt(mChainFirst(0, false)) }},
		{"Ap", func() { useInt(mAp(allocInc, true)); useInt(mApNone(allocInc, true)) }},
		{"MapTo", func() { useInt(mMapTo(1, true)) }},
		{"ChainTo", func() { useInt(mChainTo(1, true)) }},
		{"Flap", func() { useInt(mFlap(allocInc, true)) }},
		{"Alt", func() { useInt(mAlt(1, true)); useInt(mAlt(0, false)) }},
		{"Fold", func() { allocSink = mFold(1, true) + mFold(0, false) }},
		{"GetOrElse", func() { allocSink = mGetOrElse(1, true) + mGetOrElse(0, false) }},
		{"Reduce", func() { allocSink = mReduce(1, true) + mReduce(0, false) }},
		{"Filter", func() { useInt(mFilter(1, true)) }},
		{"FromPredicate", func() { useInt(mFromPredicate(1)) }},
		{"FromZero", func() { useInt(mFromZero(1)) }},
		{"FromNonZero", func() { useInt(mFromNonZero(1)) }},
		{"FromEq", func() { useInt(mFromEq(1)) }},
		{"Bind", func() { useState(mBind(allocState{X: 1}, true)) }},
		{"Let", func() { useState(mLet(allocState{X: 1}, true)) }},
		{"LetTo", func() { useState(mLetTo(allocState{X: 1}, true)) }},
		{"BindTo", func() { useState(mBindTo(1, true)) }},
		{"ApS", func() { useState(mApS(allocState{X: 1}, true)) }},
		{"LetL", func() { useState(mLetL(allocState{X: 1}, true)) }},
		{"LetToL", func() { useState(mLetToL(allocState{X: 1}, true)) }},
		{"ApSL", func() { useState(mApSL(allocState{X: 1}, true)) }},
		{"TraverseTuple2", func() { a, b, ok := mTraverseTuple2(1, 2); allocSink = a + b; allocOkSink = ok }},
		{"Flow2", func() { useInt(mFlow2(1, true)) }},
		{"TraverseArray/None", func() { _, allocOkSink = mTraverseArrayNone(nil) }},
	}
	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			assert.Equal(t, 0.0, allocsPerRun(t, op.run))
		})
	}

	t.Run("BindL", func(t *testing.T) {
		m := O.BindL(allocXLens, allocK)
		// class 2: the curried Set of the lens returns a new endomorphism
		assert.Equal(t, 1.0, allocsPerRun(t, func() { useState(m(allocState{X: 1}, true)) }))
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := O.TraverseArray(allocK)
		// class 1: the result slice
		assert.Equal(t, 1.0, allocsPerRun(t, func() { _, allocOkSink = m(allocInts) }))
	})
	t.Run("TraverseArrayWithIndex", func(t *testing.T) {
		m := O.TraverseArrayWithIndex(allocIdxK)
		// class 1: the result slice
		assert.Equal(t, 1.0, allocsPerRun(t, func() { _, allocOkSink = m(allocInts) }))
	})
	t.Run("TraverseRecord", func(t *testing.T) {
		m := O.TraverseRecord[string](allocK)
		// class 1: the pre-sized result map
		assert.Equal(t, 2.0, allocsPerRun(t, func() { _, allocOkSink = m(allocRecord) }))
	})
	t.Run("TraverseRecordWithIndex", func(t *testing.T) {
		m := O.TraverseRecordWithIndex(allocRecK)
		// class 1: the pre-sized result map
		assert.Equal(t, 2.0, allocsPerRun(t, func() { _, allocOkSink = m(allocRecord) }))
	})
	t.Run("Eq", func(t *testing.T) {
		m := O.Eq(allocEq)
		// class 3: the curried comparison returned by the first application
		assert.Equal(t, 1.0, allocsPerRun(t, func() { allocOkSink = m(1, true)(1, true) }))
	})
	t.Run("Ord", func(t *testing.T) {
		m := O.Ord(allocOrd)
		// class 3: the curried comparison returned by the first application
		assert.Equal(t, 1.0, allocsPerRun(t, func() { allocSink = m(1, true)(1, true) }))
	})
}

func TestAllocs_Build(t *testing.T) {
	ops := []allocOp{
		{"Some", func() { useInt(O.Some(1)) }},
		{"None", func() { useInt(O.None[int]()) }},
		{"Of", func() { useInt(O.Of(1)) }},
		{"Map", func() { useInt(O.Map(allocInc)(1, true)) }},
		{"Chain", func() { useInt(O.Chain(allocK)(1, true)) }},
		{"ChainFirst", func() { useInt(O.ChainFirst(allocK)(1, true)) }},
		{"Ap", func() { useInt(O.Ap[int](1, true)(allocInc, true)) }},
		{"MapTo", func() { useInt(O.MapTo[int](2)(1, true)) }},
		{"ChainTo", func() { useInt(O.ChainTo[int](2, true)(1, true)) }},
		{"Flap", func() { useInt(O.Flap[int](1)(allocInc, true)) }},
		{"Alt", func() { useInt(O.Alt(allocLazy)(0, false)) }},
		{"Fold", func() { allocSink = O.Fold(allocZero, allocInc)(1, true) }},
		{"GetOrElse", func() { allocSink = O.GetOrElse(allocZero)(0, false) }},
		{"Reduce", func() { allocSink = O.Reduce(allocAdd, 1)(1, true) }},
		{"Filter", func() { useInt(O.Filter(allocPred)(1, true)) }},
		{"FromPredicate", func() { useInt(O.FromPredicate(allocPred)(1)) }},
		{"FromZero", func() { useInt(O.FromZero[int]()(1)) }},
		{"FromNonZero", func() { useInt(O.FromNonZero[int]()(1)) }},
		{"FromNillable", func() { allocPtrSink, allocOkSink = O.FromNillable(allocPtr) }},
		{"ToType", func() { useInt(O.ToType[int](allocAny)) }},
		{"ToAny", func() { allocAnySink, allocOkSink = O.ToAny(allocPtr) }},
		{"Do", func() { useState(O.Do(allocState{})) }},
		{"Bind", func() { useState(O.Bind(allocSetY, allocStateK)(allocState{X: 1}, true)) }},
		{"Let", func() { useState(O.Let(allocSetY, allocStateX)(allocState{X: 1}, true)) }},
		{"LetTo", func() { useState(O.LetTo(allocSetY, 1)(allocState{X: 1}, true)) }},
		{"BindTo", func() { useState(O.BindTo(allocToState)(1, true)) }},
		{"ApS", func() { useState(O.ApS(allocSetY)(1, true)(allocState{X: 1}, true)) }},
		{"Flow2", func() { useInt(O.Flow2(O.Map(allocInc), O.Chain(allocK))(1, true)) }},
		{"Pipe2", func() { useInt(O.Pipe2(1, allocK, O.Map(allocInc))) }},
	}
	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			assert.Equal(t, 0.0, allocsPerRun(t, op.run))
		})
	}

	t.Run("FromEq", func(t *testing.T) {
		// class 3: the predicate for the value, returned from a call that is not inlined
		assert.Equal(t, 1.0, allocsPerRun(t, func() { useInt(O.FromEq(allocEq)(1)(1)) }))
	})
	t.Run("LetL", func(t *testing.T) {
		// class 3: the endomorphism of Lens.Modify and the operator closure
		assert.Equal(t, 2.0, allocsPerRun(t, func() { useState(O.LetL(allocXLens, allocInc)(allocState{X: 1}, true)) }))
	})
	t.Run("BindL", func(t *testing.T) {
		// class 2: the curried Set of the lens returns a new endomorphism
		assert.Equal(t, 1.0, allocsPerRun(t, func() { useState(O.BindL(allocXLens, allocK)(allocState{X: 1}, true)) }))
	})
}
