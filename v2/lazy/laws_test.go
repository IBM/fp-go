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

package lazy_test

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	FT "github.com/IBM/fp-go/v2/internal/functor/testing"
	. "github.com/IBM/fp-go/v2/lazy"
	LT "github.com/IBM/fp-go/v2/lazy/testing"
	N "github.com/IBM/fp-go/v2/number"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

// counted returns a lazy value that records each evaluation in calls.
func counted[A any](calls *atomic.Int32, a A) Lazy[A] {
	return func() A {
		calls.Add(1)
		return a
	}
}

// logged returns a lazy value that appends name to log when evaluated.
func logged[A any](log *[]string, name string, a A) Lazy[A] {
	return func() A {
		recordEffect(log, name)
		return a
	}
}

func TestLaws_Monad(t *testing.T) {
	eqInt := EQ.FromStrictEquals[int]()
	eqString := EQ.FromStrictEquals[string]()

	laws := LT.AssertLaws(t, eqInt, eqString, eqInt, strconv.Itoa, S.Size)

	for i := range 10 {
		assert.True(t, laws(i*13-50))
	}
}

func TestLaws_Functor(t *testing.T) {
	eqInt := Eq(EQ.FromStrictEquals[int]())

	laws := FT.AssertLaws(t,
		eqInt,
		eqInt,
		MonadMap[int, int],
		MonadMap[int, string],
		MonadMap[int, int],
		MonadMap[string, int],
		strconv.Itoa,
		S.Size,
	)

	for i := range 10 {
		assert.True(t, laws(Of(i)))
	}
}

func TestLaws_DerivedOps(t *testing.T) {
	t.Run("Map equals Chain composed with Of", func(t *testing.T) {
		for i := range 10 {
			assert.Equal(t,
				Map(strconv.Itoa)(Of(i))(),
				Chain(F.Flow2(strconv.Itoa, Of[string]))(Of(i))(),
			)
		}
	})

	t.Run("Ap is consistent with Chain", func(t *testing.T) {
		f := N.Mul(3)
		for i := range 10 {
			viaChain := MonadChain(Of(f), func(g func(int) int) Lazy[int] {
				return MonadMap(Of(i), g)
			})
			assert.Equal(t, viaChain(), F.Pipe1(Of(f), Ap[int](Of(i)))())
		}
	})

	t.Run("Monad and curried variants agree", func(t *testing.T) {
		f := N.Add(5)
		k := F.Flow2(f, Of[int])
		for i := range 10 {
			fa := Of(i)
			assert.Equal(t, Map(f)(fa)(), MonadMap(fa, f)())
			assert.Equal(t, Chain(k)(fa)(), MonadChain(fa, k)())
			assert.Equal(t, Ap[int](fa)(Of(f))(), MonadAp(Of(f), fa)())
			assert.Equal(t, MapTo[int]("x")(fa)(), MonadMapTo(fa, "x")())
			assert.Equal(t, ChainFirst(k)(fa)(), MonadChainFirst(fa, k)())
			assert.Equal(t, ChainTo[int](Of("y"))(fa)(), MonadChainTo(fa, Of("y"))())
			assert.Equal(t, ApFirst[int](Of("y"))(fa)(), MonadApFirst(fa, Of("y"))())
			assert.Equal(t, ApSecond[int](Of("y"))(fa)(), MonadApSecond(fa, Of("y"))())
			assert.Equal(t, TraverseArray(k)([]int{i, i + 1})(), MonadTraverseArray([]int{i, i + 1}, k)())
		}
	})

	t.Run("ChainFirst keeps the original value and runs the function", func(t *testing.T) {
		var calls atomic.Int32
		result := F.Pipe1(Of(42), ChainFirst(func(n int) Lazy[string] {
			return counted(&calls, strconv.Itoa(n))
		}))
		assert.Equal(t, 42, result())
		assert.Equal(t, int32(1), calls.Load())
	})

	t.Run("ApFirst and ApSecond choose correctly and evaluate both", func(t *testing.T) {
		var firstCalls, secondCalls atomic.Int32
		first := counted(&firstCalls, 1)
		second := counted(&secondCalls, "two")

		assert.Equal(t, 1, MonadApFirst(first, second)())
		assert.Equal(t, "two", MonadApSecond(first, second)())
		assert.Equal(t, int32(2), firstCalls.Load())
		assert.Equal(t, int32(2), secondCalls.Load())
	})

	t.Run("Ap evaluates the function before the value", func(t *testing.T) {
		var log []string
		fab := logged(&log, "fab", N.Add(1))
		fa := logged(&log, "fa", 1)

		assert.Equal(t, 2, MonadAp(fab, fa)())
		assert.Equal(t, []string{"fab", "fa"}, log)
	})

	t.Run("Flatten equals Chain of Identity", func(t *testing.T) {
		mma := Of(Of(5))
		assert.Equal(t, Chain(F.Identity[Lazy[int]])(mma)(), Flatten(mma)())
	})

	t.Run("Traverse with Of equals Of", func(t *testing.T) {
		as := []int{1, 2, 3}
		assert.Equal(t, Of(as)(), TraverseArray(Of[int])(as)())

		rec := map[string]int{"a": 1, "b": 2}
		assert.Equal(t, Of(rec)(), TraverseRecord[string](Of[int])(rec)())
	})

	t.Run("Sequence equals Traverse of Identity", func(t *testing.T) {
		as := []Lazy[int]{Of(1), Of(2), Of(3)}
		assert.Equal(t, TraverseArray(F.Identity[Lazy[int]])(as)(), SequenceArray(as)())

		rec := map[string]Lazy[int]{"a": Of(1), "b": Of(2)}
		assert.Equal(t, TraverseRecord[string](F.Identity[Lazy[int]])(rec)(), SequenceRecord(rec)())
	})
}

func TestLaws_Laziness(t *testing.T) {
	t.Run("combinators do not evaluate at construction", func(t *testing.T) {
		var calls atomic.Int32
		fa := counted(&calls, 1)
		fs := counted(&calls, "s")
		k := func(n int) Lazy[int] { return counted(&calls, n+1) }
		setter := func(n int) func(int) int { return F.Constant1[int](n) }

		constructed := []Lazy[any]{
			F.Pipe1(fa, Map(F.ToAny[int])),
			F.Pipe1(fa, MapTo[int, any](nil)),
			Map(F.ToAny[int])(F.Pipe1(fa, Chain(k))),
			Map(F.ToAny[int])(F.Pipe1(fa, ChainFirst(k))),
			Map(F.ToAny[int])(F.Pipe1(fa, ApFirst[int](fs))),
			Map(F.ToAny[string])(F.Pipe1(fa, ApSecond[int](fs))),
			Map(F.ToAny[string])(F.Pipe1(fa, ChainTo[int](fs))),
			Map(F.ToAny[int])(F.Pipe1(Of(N.Add(1)), Ap[int](fa))),
			Map(F.ToAny[int])(Flatten(Of(fa))),
			Map(F.ToAny[int])(F.Pipe1(fa, Bind(setter, k))),
			Map(F.ToAny[int])(F.Pipe1(fa, Let(setter, N.Add(1)))),
			Map(F.ToAny[int])(F.Pipe1(fa, ApS(setter, fa))),
			Map(F.ToAny[[]int])(TraverseArray(k)([]int{1, 2})),
			Map(F.ToAny[[]int])(SequenceArray([]Lazy[int]{fa, fa})),
			Map(F.ToAny[map[string]int])(SequenceRecord(map[string]Lazy[int]{"a": fa})),
			Map(F.ToAny[int])(Defer(func() Lazy[int] { calls.Add(1); return fa })),
			Map(F.ToAny[int])(Memoize(fa)),
		}

		assert.Equal(t, int32(0), calls.Load())
		for _, c := range constructed {
			c()
		}
		assert.Greater(t, calls.Load(), int32(0))
	})

	t.Run("lazy values are re-evaluated on each call", func(t *testing.T) {
		var calls atomic.Int32
		fa := F.Pipe1(counted(&calls, 1), Map(N.Add(1)))
		for range 3 {
			assert.Equal(t, 2, fa())
		}
		assert.Equal(t, int32(3), calls.Load())
	})

	t.Run("Memoize evaluates exactly once", func(t *testing.T) {
		var calls atomic.Int32
		memo := Memoize(counted(&calls, 7))
		assert.Equal(t, int32(0), calls.Load())
		for range 5 {
			assert.Equal(t, 7, memo())
		}
		assert.Equal(t, int32(1), calls.Load())
	})

	t.Run("Memoize evaluates exactly once under concurrency", func(t *testing.T) {
		var calls atomic.Int32
		memo := Memoize(counted(&calls, 9))

		var wg sync.WaitGroup
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				assert.Equal(t, 9, memo())
			}()
		}
		wg.Wait()
		assert.Equal(t, int32(1), calls.Load())
	})

	t.Run("Defer calls the generator on every evaluation", func(t *testing.T) {
		gens := 0
		deferred := Defer(func() Lazy[int] {
			gens++
			return Of(gens)
		})
		assert.Equal(t, 0, gens)
		assert.Equal(t, 1, deferred())
		assert.Equal(t, 2, deferred())
	})
}

type lawState struct {
	X int
	Y string
}

func TestLaws_DoNotation(t *testing.T) {
	setX := func(x int) func(lawState) lawState {
		return func(s lawState) lawState { s.X = x; return s }
	}
	setY := func(y string) func(lawState) lawState {
		return func(s lawState) lawState { s.Y = y; return s }
	}
	s := lawState{X: 2, Y: "a"}

	t.Run("Bind matches manual Chain and Map", func(t *testing.T) {
		f := func(s lawState) Lazy[int] { return Of(s.X * 10) }
		manual := MonadChain(Of(s), func(s1 lawState) Lazy[lawState] {
			return MonadMap(f(s1), func(x int) lawState { return setX(x)(s1) })
		})
		assert.Equal(t, manual(), Bind(setX, f)(Of(s))())
	})

	t.Run("Let matches manual Map", func(t *testing.T) {
		f := func(s lawState) string { return s.Y + strconv.Itoa(s.X) }
		manual := MonadMap(Of(s), func(s1 lawState) lawState { return setY(f(s1))(s1) })
		assert.Equal(t, manual(), Let(setY, f)(Of(s))())
	})

	t.Run("Let equals Bind with Of", func(t *testing.T) {
		f := func(s lawState) int { return s.X + 1 }
		assert.Equal(t, Bind(setX, F.Flow2(f, Of[int]))(Of(s))(), Let(setX, f)(Of(s))())
	})

	t.Run("LetTo and ApS match manual code", func(t *testing.T) {
		assert.Equal(t, setY("c")(s), LetTo(setY, "c")(Of(s))())
		assert.Equal(t, setY("c")(s), ApS(setY, Of("c"))(Of(s))())
	})

	t.Run("BindTo matches Map", func(t *testing.T) {
		mk := func(x int) lawState { return lawState{X: x} }
		assert.Equal(t, MonadMap(Of(3), mk)(), BindTo(mk)(Of(3))())
	})

	t.Run("Bind evaluates the state before the bound computation", func(t *testing.T) {
		var log []string
		result := F.Pipe1(
			logged(&log, "state", s),
			Bind(setX, func(s lawState) Lazy[int] { return logged(&log, "bound", s.X+1) }),
		)
		assert.Empty(t, log)
		assert.Equal(t, setX(3)(s), result())
		assert.Equal(t, []string{"state", "bound"}, log)
	})
}

// effectMu guards the effect logs and counters of the test fixtures, which may run
// concurrently under the parallel Ap, the parallel traversals or the parallel Eq.
var effectMu sync.Mutex

// recordEffect appends values to log, safe for concurrent use.
func recordEffect[T any](log *[]T, values ...T) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*log = append(*log, values...)
}

// countEffect increments counter, safe for concurrent use.
func countEffect[N ~int | ~int32 | ~int64 | ~uint32 | ~uint64](counter *N) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*counter++
}
