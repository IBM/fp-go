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

package ioresult_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.
//
// Floors other than 0 are documented by class:
//   1 the result value itself (slice)
//   2 a user callback that allocates by itself
//   3 a closure that genuinely escapes (returned from a call that is not inlined)
//   4 concurrency state that must live on the heap
//
// The Build guards build an operator and run it inside the measured function,
// where everything inlines. The Exec guards run an IOResult that was built
// outside the measured function.

import (
	"errors"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	IOR "github.com/IBM/fp-go/v2/idiomatic/ioresult"
	"github.com/IBM/fp-go/v2/io"
	"github.com/stretchr/testify/assert"
)

// The helpers below do not allocate by themselves (they return top level
// functions or package level values), so that the guards only count what the
// library allocates.
var (
	errAlloc    = errors.New("alloc")
	allocIOR    = IOR.Of(2)
	allocIORErr = IOR.Left[int](errAlloc)
	allocEither = either.Right[error](2)
	allocInput  = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	allocIncIOR = IOR.Of(allocInc)

	allocStateIOR = IOR.Of(allocState{})
)

type allocState struct {
	X, Y int
}

func allocInc(n int) int { return n + 1 }

func allocK(int) IOR.IOResult[int] { return allocIOR }

func allocKState(allocState) IOR.IOResult[int] { return allocIOR }

func allocIO() int { return 1 }

func allocIOK(int) io.IO[int] { return allocIO }

func allocEitherK(int) either.Either[error, int] { return allocEither }

func allocResultK(n int) (int, error) { return n, nil }

func allocIdErr(e error) error { return e }

func allocRecover(error) IOR.IOResult[int] { return allocIOR }

func allocLazyAlt() IOR.IOResult[int] { return allocIOR }

func allocOnLeft(error) io.IO[int] { return allocIO }

func allocOnRight(int) io.IO[int] { return allocIO }

func allocSetX(x int) func(allocState) allocState { return allocSetXTo[x&1] }

var allocSetXTo = [2]func(allocState) allocState{
	func(s allocState) allocState { s.X = 0; return s },
	func(s allocState) allocState { s.X = 1; return s },
}

func allocStateY(s allocState) int { return s.Y }

func allocToState(n int) allocState { return allocState{X: n} }

//go:noinline
func use[A any](a A, err error) {}

func allocsPerRun(t *testing.T, f func()) float64 {
	t.Helper()
	if testing.CoverMode() != "" {
		// coverage counters change inlining and therefore escape analysis
		t.Skip("allocation guards do not apply to coverage builds")
	}
	return testing.AllocsPerRun(100, f)
}

func TestAllocs_Build(t *testing.T) {
	n := 0
	t.Run("Constructors", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			use(IOR.Of(n)())
			use(IOR.MonadOf(n)())
			use(IOR.Right(n)())
			use(IOR.Left[int](errAlloc)())
			use(IOR.FromResult(n, nil)())
			use(IOR.FromIO(allocIO)())
			use(IOR.FromEither(allocEither)())
		}))
	})
	t.Run("Map", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			use(IOR.Map(allocInc)(IOR.Of(n))())
			use(IOR.MapTo[int](n)(allocIOR)())
			use(IOR.MapLeft[int](allocIdErr)(allocIORErr)())
			use(IOR.BiMap(allocIdErr, allocInc)(IOR.Of(n))())
			use(IOR.Flap[int](n)(allocIncIOR)())
		}))
	})
	t.Run("Chain", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			use(IOR.Chain(allocK)(IOR.Of(n))())
			use(IOR.ChainFirst(allocK)(IOR.Of(n))())
			use(IOR.ChainTo[int](allocIOR)(IOR.Of(n))())
			use(IOR.Flatten(IOR.Of(allocIOR))())
		}))
	})
	t.Run("ChainKinds", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			use(IOR.ChainEitherK(allocEitherK)(IOR.Of(n))())
			use(IOR.ChainFirstEitherK(allocEitherK)(IOR.Of(n))())
			use(IOR.ChainResultK(allocResultK)(IOR.Of(n))())
			use(IOR.ChainFirstResultK(allocResultK)(IOR.Of(n))())
			use(IOR.ChainIOK(allocIOK)(IOR.Of(n))())
			use(IOR.ChainFirstIOK(allocIOK)(IOR.Of(n))())
		}))
	})
	t.Run("Left handling", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			use(IOR.ChainLeft(allocRecover)(allocIORErr)())
			use(IOR.ChainFirstLeft[int](allocRecover)(allocIORErr)())
			use(IOR.Alt(allocLazyAlt)(allocIORErr)())
			use(IOR.Fold(allocOnLeft, allocOnRight)(IOR.Of(n))(), nil)
			use(IOR.GetOrElse(allocOnLeft)(allocIORErr)(), nil)
		}))
	})
	t.Run("ApSeq", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			n++
			use(IOR.ApSeq[int](allocIOR)(allocIncIOR)())
			use(IOR.MonadApSeq(allocIncIOR, IOR.Of(n))())
			use(IOR.MonadChainTo(allocIOR, IOR.Of(n))())
		}))
		// class 3: an IO that is captured by the curried operator closure
		// escapes, although the operator itself is inlined
		assert.LessOrEqual(t, allocsPerRun(t, func() {
			n++
			use(IOR.ApSeq[int](IOR.Of(n))(allocIncIOR)())
		}), 1.0)
	})
	t.Run("DoNotation", func(t *testing.T) {
		assert.Equal(t, 0.0, allocsPerRun(t, func() {
			use(F.Pipe4(
				IOR.Do(allocState{}),
				IOR.Bind(allocSetX, allocKState),
				IOR.Let(allocSetX, allocStateY),
				IOR.LetTo(allocSetX, 3),
				IOR.Map(F.Identity[allocState]),
			)())
			use(IOR.BindTo(allocToState)(allocIOR)())
		}))
	})
	t.Run("Ap", func(t *testing.T) {
		// class 4: the result slot and the goroutine closure of the parallel Ap
		assert.LessOrEqual(t, allocsPerRun(t, func() { use(IOR.Ap[int](allocIOR)(allocIncIOR)()) }), 2.0)
		assert.LessOrEqual(t, allocsPerRun(t, func() { use(IOR.ApFirst[int](allocIOR)(allocIOR)()) }), 2.0)
		assert.LessOrEqual(t, allocsPerRun(t, func() { use(IOR.ApSecond[int](allocIOR)(allocIOR)()) }), 2.0)
		assert.LessOrEqual(t, allocsPerRun(t, func() { use(IOR.ApS(allocSetX, allocIOR)(allocStateIOR)()) }), 2.0)
		assert.LessOrEqual(t, allocsPerRun(t, func() { use(IOR.MonadApFirst(allocIOR, allocIOR)()) }), 2.0)
		// class 4 as above; the value side runs on the calling goroutine
		assert.LessOrEqual(t, allocsPerRun(t, func() { n++; use(IOR.MonadAp(allocIncIOR, IOR.Of(n))()) }), 2.0)
		// class 4 as above; class 3: the function side Of escapes to the goroutine
		assert.LessOrEqual(t, allocsPerRun(t, func() { n++; use(IOR.MonadAp(IOR.Of(allocInc), allocIOR)()) }), 3.0)
	})
	t.Run("Instances", func(t *testing.T) {
		// class 3: the operators are returned through an interface method call
		// that is not devirtualized, Map/Chain and their IO escape (Of: 1)
		fu, mo, po := IOR.Functor[int, int](), IOR.Monad[int, int](), IOR.Pointed[int]()
		assert.LessOrEqual(t, allocsPerRun(t, func() { use(fu.Map(allocInc)(allocIOR)()) }), 2.0)
		assert.LessOrEqual(t, allocsPerRun(t, func() { use(mo.Chain(allocK)(allocIOR)()) }), 2.0)
		assert.LessOrEqual(t, allocsPerRun(t, func() { n++; use(po.Of(n)()) }), 1.0)
	})
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("TraverseArraySeq", func(t *testing.T) {
		m := IOR.TraverseArraySeq(allocK)(allocInput)
		// class 1: the result slice
		assert.Equal(t, 1.0, allocsPerRun(t, func() { use(m()) }))
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := IOR.TraverseArray(allocK)(allocInput)
		// class 4: the shared state and the one method value all goroutines start from (2);
		// class 1: the result slice
		assert.Equal(t, 3.0, allocsPerRun(t, func() { use(m()) }))
	})
	t.Run("TraverseRecordSeq", func(t *testing.T) {
		m := IOR.TraverseRecordSeq[string](allocK)(map[string]int{"a": 1, "b": 2})
		// the result map is created when the traversal is built
		assert.Equal(t, 0.0, allocsPerRun(t, func() { use(m()) }))
	})
	t.Run("TraverseRecordPar", func(t *testing.T) {
		m := IOR.TraverseRecordPar[string](allocK)(map[string]int{"a": 1, "b": 2})
		// class 4: the shared state, its value slots and one goroutine closure per entry
		assert.LessOrEqual(t, allocsPerRun(t, func() { use(m()) }), 4.0)
	})
	t.Run("Memoize", func(t *testing.T) {
		m := IOR.Memoize(allocIOR)
		assert.Equal(t, 0.0, allocsPerRun(t, func() { use(m()) }))
		// class 4: the shared once and result
		assert.LessOrEqual(t, allocsPerRun(t, func() { use(IOR.Memoize(allocIOR)()) }), 1.0)
	})
}
