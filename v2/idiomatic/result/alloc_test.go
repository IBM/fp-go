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

package result_test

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
	"errors"
	"fmt"
	"testing"

	"github.com/IBM/fp-go/v2/eq"
	R "github.com/IBM/fp-go/v2/idiomatic/result"
	"github.com/IBM/fp-go/v2/optics/lens"
	S "github.com/IBM/fp-go/v2/semigroup"
	"github.com/stretchr/testify/assert"
)

type (
	allocState struct {
		X int
		Y int
	}

	allocCodeError struct{ Code int }
)

func (e *allocCodeError) Error() string { return fmt.Sprintf("code %d", e.Code) }

// The fixtures below do not allocate by themselves (they are top level
// functions or package level values), so that the guards only count what the
// library allocates.
var (
	errAlloc      = errors.New("alloc")
	errAllocOther = errors.New("alloc other")
	allocCodeErr  = &allocCodeError{Code: 1}
	allocWrapped  = fmt.Errorf("wrapped: %w", allocCodeErr)
	allocInts     = []int{1, 2, 3, 4, 5}
	allocRecord   = map[string]int{"a": 1, "b": 2, "c": 3}
	allocXLens    = lens.MakeLens(allocGetX, allocSetX)
	allocSg       = S.First[error]()
	allocEq       = eq.FromStrictEquals[int]()
	allocPtr      = new(int)
	allocAny      any
	allocSink     int
	allocErrSink  error
	allocBoolSink bool
)

func allocInc(a int) int { return a + 1 }

func allocK(a int) (int, error) { return a + 1, nil }

func allocKErr(int) (int, error) { return 0, errAlloc }

func allocIdxK(i, a int) (int, error) { return i + a, nil }

func allocRecK(_ string, a int) (int, error) { return a, nil }

func allocOptK(a int) (int, bool) { return a, a > 0 }

func allocOnNone() error { return errAlloc }

func allocEndo(e error) error { return e }

func allocOnLeft(error) int { return 0 }

func allocRecover(error) (int, error) { return 0, nil }

func allocLazy() (int, error) { return 9, nil }

func allocPred(a int) bool { return a > 0 }

func allocOnFalse(int) error { return errAlloc }

func allocOnAny(any) error { return errAlloc }

func allocValidate(int) error { return nil }

func allocAdd(b, a int) int { return b + a }

func allocCodeK(e *allocCodeError) (int, error) { return e.Code, nil }

func allocMapCode(*allocCodeError) error { return errAllocOther }

func allocGetX(s allocState) int { return s.X }

func allocSetX(s allocState, x int) allocState { s.X = x; return s }

func allocSetY(y int) func(allocState) allocState { return allocSetYFn[y&1] }

var allocSetYFn = [2]func(allocState) allocState{
	func(s allocState) allocState { s.Y = 0; return s },
	func(s allocState) allocState { s.Y = 1; return s },
}

func allocStateK(s allocState) (int, error) { return s.X, nil }

func allocStateX(s allocState) int { return s.X }

func allocToState(a int) allocState { return allocState{X: a} }

func allocCreate() (int, error) { return 1, nil }

func allocRelease(int) (int, error) { return 0, nil }

func allocUse(r int) (int, error) { return r + 1, nil }

func allocSum(a, b int) (int, error) { return a + b, nil }

func allocCurried(a int) func(int) (int, error) { return allocCurriedFn }

func allocCurriedFn(b int) (int, error) { return b, nil }

func allocsPerRun(t *testing.T, f func()) float64 {
	t.Helper()
	if testing.CoverMode() != "" {
		// coverage counters change inlining and therefore escape analysis
		t.Skip("allocation guards do not apply to coverage builds")
	}
	return testing.AllocsPerRun(100, f)
}

func use[A any](a A, err error) {
	allocAny = nil
	allocErrSink = err
	_ = a
}

func useInt(a int, err error) {
	allocSink = a
	allocErrSink = err
}

func TestAllocs_Exec(t *testing.T) {
	ops := []struct {
		name string
		run  func()
	}{}
	add := func(name string, run func()) {
		ops = append(ops, struct {
			name string
			run  func()
		}{name, run})
	}

	mMap := R.Map(allocInc)
	add("Map", func() { useInt(mMap(1, nil)); useInt(mMap(0, errAlloc)) })
	mChain := R.Chain(allocK)
	add("Chain", func() { useInt(mChain(1, nil)); useInt(mChain(0, errAlloc)) })
	mChainFirst := R.ChainFirst(allocK)
	add("ChainFirst", func() { useInt(mChainFirst(1, nil)); useInt(mChainFirst(0, errAlloc)) })
	mAp := R.Ap[int](1, nil)
	add("Ap", func() { useInt(mAp(allocInc, nil)); useInt(mAp(nil, errAlloc)) })
	mApV := R.ApV[int, int](allocSg)(1, errAlloc)
	add("ApV", func() { useInt(mApV(allocInc, nil)); useInt(mApV(nil, errAllocOther)) })
	mBiMap := R.BiMap(allocEndo, allocInc)
	add("BiMap", func() { useInt(mBiMap(1, nil)); useInt(mBiMap(0, errAlloc)) })
	mMapLeft := R.MapLeft[int](allocEndo)
	add("MapLeft", func() { useInt(mMapLeft(1, nil)); useInt(mMapLeft(0, errAlloc)) })
	mMapTo := R.MapTo[int](2)
	add("MapTo", func() { useInt(mMapTo(1, nil)) })
	mChainTo := R.ChainTo[int](2, nil)
	add("ChainTo", func() { useInt(mChainTo(1, nil)); useInt(mChainTo(0, errAlloc)) })
	mChainOptionK := R.ChainOptionK[int, int](allocOnNone)(allocOptK)
	add("ChainOptionK", func() { useInt(mChainOptionK(1, nil)); useInt(mChainOptionK(0, nil)) })
	mFlap := R.Flap[int](1)
	add("Flap", func() { useInt(mFlap(allocInc, nil)) })
	mAlt := R.Alt(allocLazy)
	add("Alt", func() { useInt(mAlt(1, nil)); useInt(mAlt(0, errAlloc)) })
	mOrElse := R.OrElse(allocRecover)
	add("OrElse", func() { useInt(mOrElse(1, nil)); useInt(mOrElse(0, errAlloc)) })
	mFold := R.Fold(allocOnLeft, allocInc)
	add("Fold", func() { allocSink = mFold(1, nil) + mFold(0, errAlloc) })
	mGetOrElse := R.GetOrElse(allocOnLeft)
	add("GetOrElse", func() { allocSink = mGetOrElse(1, nil) + mGetOrElse(0, errAlloc) })
	mReduce := R.Reduce(allocAdd, 1)
	add("Reduce", func() { allocSink = mReduce(1, nil) + mReduce(0, errAlloc) })
	mFromOption := R.FromOption[int](allocOnNone)
	add("FromOption", func() { useInt(mFromOption(1, true)); useInt(mFromOption(0, false)) })
	mFromPredicate := R.FromPredicate(allocPred, allocOnFalse)
	add("FromPredicate", func() { useInt(mFromPredicate(1)); useInt(mFromPredicate(0)) })
	mFilterOrElse := R.FilterOrElse(allocPred, allocOnFalse)
	add("FilterOrElse", func() { useInt(mFilterOrElse(1, nil)); useInt(mFilterOrElse(0, nil)) })
	mFromError := R.FromError(allocValidate)
	add("FromError", func() { useInt(mFromError(1)) })
	mFromNillable := R.FromNillable[int](errAlloc)
	add("FromNillable", func() { use(mFromNillable(allocPtr)); use(mFromNillable(nil)) })
	mToType := R.ToType[int](allocOnAny)
	add("ToType", func() { useInt(mToType(allocAny)) })
	mChainFirstLeft := R.ChainFirstLeft[int](allocRecover)
	add("ChainFirstLeft", func() { useInt(mChainFirstLeft(1, nil)); useInt(mChainFirstLeft(0, errAlloc)) })
	mTapLeft := R.TapLeft[int](allocRecover)
	add("TapLeft", func() { useInt(mTapLeft(1, nil)); useInt(mTapLeft(0, errAlloc)) })
	mCatchIs := R.CatchIs(errAlloc, allocRecover)
	add("CatchIs", func() {
		useInt(mCatchIs(1, nil))
		useInt(mCatchIs(0, errAlloc))
		useInt(mCatchIs(0, errAllocOther))
	})
	mCatchAs := R.CatchAs(allocCodeK)
	add("CatchAs", func() { useInt(mCatchAs(1, nil)) })
	mMapErrorAs := R.MapErrorAs[*allocCodeError, int](allocMapCode)
	add("MapErrorAs", func() { useInt(mMapErrorAs(1, nil)) })
	mTapErrorAs := R.TapErrorAs[*allocCodeError, int](allocCodeK)
	add("TapErrorAs", func() { useInt(mTapErrorAs(1, nil)) })
	mBind := R.Bind(allocSetY, allocStateK)
	add("Bind", func() { use(mBind(allocState{X: 1}, nil)); use(mBind(allocState{}, errAlloc)) })
	mLet := R.Let(allocSetY, allocStateX)
	add("Let", func() { use(mLet(allocState{X: 1}, nil)) })
	mLetTo := R.LetTo(allocSetY, 1)
	add("LetTo", func() { use(mLetTo(allocState{X: 1}, nil)) })
	mBindTo := R.BindTo(allocToState)
	add("BindTo", func() { use(mBindTo(1, nil)) })
	mApS := R.ApS(allocSetY)(1, nil)
	add("ApS", func() { use(mApS(allocState{X: 1}, nil)) })
	mLetL := R.LetL(allocXLens, allocInc)
	add("LetL", func() { use(mLetL(allocState{X: 1}, nil)) })
	mTraverseTuple2 := R.TraverseTuple2[func(int) (int, error), func(int) (int, error), error](allocK, allocK)
	add("TraverseTuple2", func() { a, b, err := mTraverseTuple2(1, 2); allocSink = a + b; allocErrSink = err })
	mFlow2 := R.Flow2(mMap, mChain)
	add("Flow2", func() { useInt(mFlow2(1, nil)) })
	mUncurry2 := R.Uncurry2(allocCurried)
	add("Uncurry2", func() { useInt(mUncurry2(1, 2)) })
	mWithResource := R.WithResource[int, int](allocCreate, allocRelease)
	add("WithResource", func() { useInt(mWithResource(allocUse)) })

	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			assert.Equal(t, 0.0, allocsPerRun(t, op.run))
		})
	}

	t.Run("TraverseArray", func(t *testing.T) {
		m := R.TraverseArray(allocK)
		// class 1: the result slice
		assert.Equal(t, 1.0, allocsPerRun(t, func() { use(m(allocInts)) }))
	})
	t.Run("TraverseArrayWithIndex", func(t *testing.T) {
		m := R.TraverseArrayWithIndex(allocIdxK)
		// class 1: the result slice
		assert.Equal(t, 1.0, allocsPerRun(t, func() { use(m(allocInts)) }))
	})
	t.Run("TraverseRecord", func(t *testing.T) {
		m := R.TraverseRecord[string](allocK)
		// class 1: the result map (pre-sized, the header and one bucket group)
		assert.Equal(t, 2.0, allocsPerRun(t, func() { use(m(allocRecord)) }))
	})
	t.Run("TraverseRecordWithIndex", func(t *testing.T) {
		m := R.TraverseRecordWithIndex(allocRecK)
		// class 1: the result map (pre-sized, the header and one bucket group)
		assert.Equal(t, 2.0, allocsPerRun(t, func() { use(m(allocRecord)) }))
	})
	t.Run("TraverseArray/Left", func(t *testing.T) {
		m := R.TraverseArray(allocKErr)
		// class 1: the result slice is allocated before the failure is known
		assert.Equal(t, 1.0, allocsPerRun(t, func() { use(m(allocInts)) }))
	})
	t.Run("BindL", func(t *testing.T) {
		m := R.BindL(allocXLens, allocK)
		// class 2: the curried Set of the lens returns a new endomorphism
		assert.Equal(t, 1.0, allocsPerRun(t, func() { use(m(allocState{X: 1}, nil)) }))
	})
	t.Run("LetToL", func(t *testing.T) {
		m := R.LetToL(allocXLens, 2)
		// class 2: the curried Set of the lens returns a new endomorphism
		assert.Equal(t, 1.0, allocsPerRun(t, func() { use(m(allocState{X: 1}, nil)) }))
	})
	t.Run("ApSL", func(t *testing.T) {
		m := R.ApSL(allocXLens)(2, nil)
		// class 2: the curried Set of the lens returns a new endomorphism
		assert.Equal(t, 1.0, allocsPerRun(t, func() { use(m(allocState{X: 1}, nil)) }))
	})
	t.Run("Eq", func(t *testing.T) {
		m := R.Eq(allocEq)
		// class 3: the curried comparison returned by the first application
		assert.Equal(t, 1.0, allocsPerRun(t, func() { allocBoolSink = m(1, nil)(1, nil) }))
	})
	t.Run("CatchAs/Left", func(t *testing.T) {
		m := R.CatchAs(allocCodeK)
		// class 2: errors.As needs the address of the target, which escapes
		assert.Equal(t, 1.0, allocsPerRun(t, func() { useInt(m(0, allocWrapped)) }))
	})
}

func TestAllocs_Build(t *testing.T) {
	ops := []struct {
		name string
		run  func()
	}{
		{"Of", func() { useInt(R.Of(1)) }},
		{"Left", func() { useInt(R.Left[int](errAlloc)) }},
		{"Map", func() { useInt(R.Map(allocInc)(1, nil)) }},
		{"Chain", func() { useInt(R.Chain(allocK)(1, nil)) }},
		{"ChainFirst", func() { useInt(R.ChainFirst(allocK)(1, nil)) }},
		{"Ap", func() { useInt(R.Ap[int](1, nil)(allocInc, nil)) }},
		{"ApV", func() { useInt(R.ApV[int, int](allocSg)(1, nil)(allocInc, nil)) }},
		{"BiMap", func() { useInt(R.BiMap(allocEndo, allocInc)(1, nil)) }},
		{"MapLeft", func() { useInt(R.MapLeft[int](allocEndo)(0, errAlloc)) }},
		{"MapTo", func() { useInt(R.MapTo[int](2)(1, nil)) }},
		{"ChainTo", func() { useInt(R.ChainTo[int](2, nil)(1, nil)) }},
		{"ChainOptionK", func() { useInt(R.ChainOptionK[int, int](allocOnNone)(allocOptK)(1, nil)) }},
		{"Flap", func() { useInt(R.Flap[int](1)(allocInc, nil)) }},
		{"Alt", func() { useInt(R.Alt(allocLazy)(0, errAlloc)) }},
		{"OrElse", func() { useInt(R.OrElse(allocRecover)(0, errAlloc)) }},
		{"Fold", func() { allocSink = R.Fold(allocOnLeft, allocInc)(1, nil) }},
		{"GetOrElse", func() { allocSink = R.GetOrElse(allocOnLeft)(0, errAlloc) }},
		{"Reduce", func() { allocSink = R.Reduce(allocAdd, 1)(1, nil) }},
		{"FromOption", func() { useInt(R.FromOption[int](allocOnNone)(1, true)) }},
		{"FromPredicate", func() { useInt(R.FromPredicate(allocPred, allocOnFalse)(1)) }},
		{"FilterOrElse", func() { useInt(R.FilterOrElse(allocPred, allocOnFalse)(1, nil)) }},
		{"FromError", func() { useInt(R.FromError(allocValidate)(1)) }},
		{"FromNillable", func() { use(R.FromNillable[int](errAlloc)(allocPtr)) }},
		{"ToType", func() { useInt(R.ToType[int](allocOnAny)(allocAny)) }},
		{"ChainFirstLeft", func() { useInt(R.ChainFirstLeft[int](allocRecover)(0, errAlloc)) }},
		{"TapLeft", func() { useInt(R.TapLeft[int](allocRecover)(0, errAlloc)) }},
		{"CatchIs", func() { useInt(R.CatchIs(errAlloc, allocRecover)(0, errAlloc)) }},
		{"CatchAs", func() { useInt(R.CatchAs(allocCodeK)(1, nil)) }},
		{"MapErrorAs", func() { useInt(R.MapErrorAs[*allocCodeError, int](allocMapCode)(1, nil)) }},
		{"TapErrorAs", func() { useInt(R.TapErrorAs[*allocCodeError, int](allocCodeK)(1, nil)) }},
		{"Do", func() { use(R.Do(allocState{})) }},
		{"Bind", func() { use(R.Bind(allocSetY, allocStateK)(allocState{X: 1}, nil)) }},
		{"Let", func() { use(R.Let(allocSetY, allocStateX)(allocState{X: 1}, nil)) }},
		{"LetTo", func() { use(R.LetTo(allocSetY, 1)(allocState{X: 1}, nil)) }},
		{"BindTo", func() { use(R.BindTo(allocToState)(1, nil)) }},
		{"ApS", func() { use(R.ApS(allocSetY)(1, nil)(allocState{X: 1}, nil)) }},
		{"Flow2", func() { useInt(R.Flow2(R.Map(allocInc), R.Chain(allocK))(1, nil)) }},
		{"Pipe2", func() { useInt(R.Pipe2(1, allocK, R.Map(allocInc))) }},
		{"Curry2", func() { useInt(R.Curry2(allocSum)(1)(2)) }},
		{"WithResource", func() { useInt(R.WithResource[int, int](allocCreate, allocRelease)(allocUse)) }},
		{"Eq", func() { allocBoolSink = R.Eq(allocEq)(1, nil)(1, nil) }},
	}
	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			assert.Equal(t, 0.0, allocsPerRun(t, op.run))
		})
	}

	t.Run("LetL", func(t *testing.T) {
		// class 3: the endomorphism of Lens.Modify and the operator closure,
		// LetL exceeds the inline budget because Lens.Modify is inlined into it
		assert.Equal(t, 2.0, allocsPerRun(t, func() { use(R.LetL(allocXLens, allocInc)(allocState{X: 1}, nil)) }))
	})
	t.Run("BindL", func(t *testing.T) {
		// class 2: the curried Set of the lens returns a new endomorphism
		assert.Equal(t, 1.0, allocsPerRun(t, func() { use(R.BindL(allocXLens, allocK)(allocState{X: 1}, nil)) }))
	})
	t.Run("Monad", func(t *testing.T) {
		// class 3: the operator returned through the interface method escapes
		assert.Equal(t, 1.0, allocsPerRun(t, func() { useInt(R.MakeMonad[int, int]().Chain(allocK)(1, nil)) }))
	})
}
