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

package generic_test

import (
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	F "github.com/IBM/fp-go/v2/function"
	G "github.com/IBM/fp-go/v2/io/generic"
	N "github.com/IBM/fp-go/v2/number"
	P "github.com/IBM/fp-go/v2/pair"
	T "github.com/IBM/fp-go/v2/tuple"
	"github.com/stretchr/testify/assert"
)

// custom IO types to verify that the generic functions work with type sets
type (
	ioInt    func() int
	ioString func() string
	ioAny    func() any
	ioFn     func() func(int) int
	ioFnS    func() func(string) int
	ioFnI    func() func(int) string
)

// recorder records the names of executed effects in execution order
type recorder struct {
	mu  sync.Mutex
	log []string
}

func (r *recorder) add(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.log = append(r.log, name)
}

func (r *recorder) entries() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.log)
}

func trackInt(r *recorder, name string, a int) ioInt {
	return func() int {
		r.add(name)
		return a
	}
}

func trackString(r *recorder, name string, a string) ioString {
	return func() string {
		r.add(name)
		return a
	}
}

func TestBasics_Success(t *testing.T) {
	t.Run("constructors", func(t *testing.T) {
		assert.Equal(t, 1, G.Of[ioInt](1)())
		assert.Equal(t, 1, G.MonadOf[ioInt](1)())
		assert.Equal(t, 1, G.FromIO(ioInt(func() int { return 1 }))())
		assert.Equal(t, 1, G.MakeIO[ioInt](func() int { return 1 })())
		assert.False(t, G.Now[func() time.Time]()().IsZero())
	})

	t.Run("FromImpure runs the side effect and returns the unit value", func(t *testing.T) {
		count := 0
		res := G.FromImpure[ioAny](func() { countEffect(&count) })
		assert.Equal(t, 0, count)
		assert.Equal(t, any(F.VOID), res())
		assert.Equal(t, 1, count)
	})

	t.Run("functor", func(t *testing.T) {
		assert.Equal(t, "2", G.MonadMap[ioInt, ioString](G.Of[ioInt](2), strconv.Itoa)())
		assert.Equal(t, "2", G.Map[ioInt, ioString](strconv.Itoa)(G.Of[ioInt](2))())
		assert.Equal(t, "x", G.MonadMapTo[ioInt, ioString](G.Of[ioInt](2), "x")())
		assert.Equal(t, "x", G.MapTo[ioInt, ioString]("x")(G.Of[ioInt](2))())
		assert.Equal(t, 6, G.MonadFlap[func(int) int, ioFn, ioInt](G.Of[ioFn](N.Mul(2)), 3)())
		assert.Equal(t, 6, G.Flap[func(int) int, ioFn, ioInt](3)(G.Of[ioFn](N.Mul(2)))())
	})

	t.Run("chain", func(t *testing.T) {
		toS := F.Flow2(strconv.Itoa, G.Of[ioString])
		assert.Equal(t, "2", G.MonadChain(G.Of[ioInt](2), toS)())
		assert.Equal(t, "2", G.Chain[ioInt](toS)(G.Of[ioInt](2))())
		assert.Equal(t, "x", G.MonadChainTo(G.Of[ioInt](2), G.Of[ioString]("x"))())
		assert.Equal(t, "x", G.ChainTo[ioInt](G.Of[ioString]("x"))(G.Of[ioInt](2))())
		assert.Equal(t, 2, G.MonadChainFirst(G.Of[ioInt](2), toS)())
		assert.Equal(t, 2, G.ChainFirst[ioInt](toS)(G.Of[ioInt](2))())
	})

	t.Run("apply", func(t *testing.T) {
		fab := G.Of[ioFn](N.Mul(2))
		fa := G.Of[ioInt](21)
		assert.Equal(t, 42, G.MonadAp[ioInt, ioInt](fab, fa)())
		assert.Equal(t, 42, G.MonadApSeq[ioInt, ioInt](fab, fa)())
		assert.Equal(t, 42, G.MonadApPar[ioInt, ioInt](fab, fa)())
		assert.Equal(t, 42, G.Ap[ioInt, ioFn](fa)(fab)())
		assert.Equal(t, 42, G.ApSeq[ioInt, ioFn](fa)(fab)())
		assert.Equal(t, 42, G.ApPar[ioInt, ioFn](fa)(fab)())
	})

	t.Run("ApFirst and ApSecond select the correct value", func(t *testing.T) {
		first := G.Of[ioInt](1)
		second := G.Of[ioString]("x")
		assert.Equal(t, 1, G.MonadApFirst[ioInt, ioString, ioFnS](first, second)())
		assert.Equal(t, 1, G.MonadApFirstPar[ioInt, ioString, ioFnS](first, second)())
		assert.Equal(t, 1, G.MonadApFirstSeq[ioInt, ioString, ioFnS](first, second)())
		assert.Equal(t, 1, G.ApFirst[ioInt, ioString, ioFnS](second)(first)())
		assert.Equal(t, 1, G.ApFirstPar[ioInt, ioString, ioFnS](second)(first)())
		assert.Equal(t, 1, G.ApFirstSeq[ioInt, ioString, ioFnS](second)(first)())
		assert.Equal(t, "x", G.MonadApSecond[ioInt, ioString, func() func(string) string](first, second)())
		assert.Equal(t, "x", G.ApSecond[ioInt, ioString, func() func(string) string](second)(first)())
	})

	t.Run("Memoize, Defer, Delay, After", func(t *testing.T) {
		var count atomic.Int32
		eff := ioInt(func() int { return int(count.Add(1)) })
		m := G.Memoize(eff)
		assert.Equal(t, 1, m())
		assert.Equal(t, 1, m())

		gens := 0
		d := G.Defer(func() ioInt { gens++; return G.Of[ioInt](gens) })
		assert.Equal(t, 0, gens)
		assert.Equal(t, 1, d())
		assert.Equal(t, 2, d())

		start := time.Now()
		assert.Equal(t, 1, G.Delay[ioInt](5*time.Millisecond)(G.Of[ioInt](1))())
		assert.GreaterOrEqual(t, time.Since(start), 5*time.Millisecond)

		target := time.Now().Add(5 * time.Millisecond)
		assert.Equal(t, 1, G.After[ioInt](target)(G.Of[ioInt](1))())
		assert.False(t, time.Now().Before(target))
		assert.Equal(t, 1, G.After[ioInt](time.Now().Add(-time.Hour))(G.Of[ioInt](1))())
	})

	t.Run("WithTime and WithDuration", func(t *testing.T) {
		tm := G.WithTime[func() T.Tuple3[int, time.Time, time.Time]](G.Of[ioInt](1))()
		assert.Equal(t, 1, tm.F1)
		assert.False(t, tm.F3.Before(tm.F2))
		d := G.WithDuration[func() P.Pair[time.Duration, int]](G.Delay[ioInt](time.Millisecond)(G.Of[ioInt](1)))()
		assert.Equal(t, 1, P.Tail(d))
		assert.GreaterOrEqual(t, P.Head(d), time.Millisecond)
	})
}

func TestLaziness_Success(t *testing.T) {
	cases := []struct {
		name  string
		build func(eff ioInt) (func(), int32)
	}{
		{"MonadMap", func(eff ioInt) (func(), int32) { return run(G.MonadMap[ioInt, ioString](eff, strconv.Itoa)), 1 }},
		{"Map", func(eff ioInt) (func(), int32) { return run(G.Map[ioInt, ioString](strconv.Itoa)(eff)), 1 }},
		{"MonadMapTo", func(eff ioInt) (func(), int32) { return run(G.MonadMapTo[ioInt, ioString](eff, "x")), 1 }},
		{"MapTo", func(eff ioInt) (func(), int32) { return run(G.MapTo[ioInt, ioString]("x")(eff)), 1 }},
		{"MonadChain", func(eff ioInt) (func(), int32) { return run(G.MonadChain(eff, F.Constant1[int](eff))), 2 }},
		{"Chain", func(eff ioInt) (func(), int32) { return run(G.Chain[ioInt](F.Constant1[int](eff))(eff)), 2 }},
		{"MonadChainTo", func(eff ioInt) (func(), int32) { return run(G.MonadChainTo(eff, eff)), 2 }},
		{"ChainTo", func(eff ioInt) (func(), int32) { return run(G.ChainTo[ioInt](eff)(eff)), 2 }},
		{"MonadChainFirst", func(eff ioInt) (func(), int32) { return run(G.MonadChainFirst(eff, F.Constant1[int](eff))), 2 }},
		{"ChainFirst", func(eff ioInt) (func(), int32) { return run(G.ChainFirst[ioInt](F.Constant1[int](eff))(eff)), 2 }},
		{"MonadAp", func(eff ioInt) (func(), int32) { return run(G.MonadAp[ioInt, ioInt](mapAdd(eff), eff)), 2 }},
		{"MonadApSeq", func(eff ioInt) (func(), int32) { return run(G.MonadApSeq[ioInt, ioInt](mapAdd(eff), eff)), 2 }},
		{"MonadApPar", func(eff ioInt) (func(), int32) { return run(G.MonadApPar[ioInt, ioInt](mapAdd(eff), eff)), 2 }},
		{"Ap", func(eff ioInt) (func(), int32) { return run(G.Ap[ioInt, ioFn](eff)(mapAdd(eff))), 2 }},
		{"ApSeq", func(eff ioInt) (func(), int32) { return run(G.ApSeq[ioInt, ioFn](eff)(mapAdd(eff))), 2 }},
		{"ApPar", func(eff ioInt) (func(), int32) { return run(G.ApPar[ioInt, ioFn](eff)(mapAdd(eff))), 2 }},
		{"MonadApFirst", func(eff ioInt) (func(), int32) { return run(G.MonadApFirst[ioInt, ioInt, ioFn](eff, eff)), 2 }},
		{"MonadApFirstPar", func(eff ioInt) (func(), int32) { return run(G.MonadApFirstPar[ioInt, ioInt, ioFn](eff, eff)), 2 }},
		{"MonadApFirstSeq", func(eff ioInt) (func(), int32) { return run(G.MonadApFirstSeq[ioInt, ioInt, ioFn](eff, eff)), 2 }},
		{"ApFirst", func(eff ioInt) (func(), int32) { return run(G.ApFirst[ioInt, ioInt, ioFn](eff)(eff)), 2 }},
		{"ApFirstPar", func(eff ioInt) (func(), int32) { return run(G.ApFirstPar[ioInt, ioInt, ioFn](eff)(eff)), 2 }},
		{"ApFirstSeq", func(eff ioInt) (func(), int32) { return run(G.ApFirstSeq[ioInt, ioInt, ioFn](eff)(eff)), 2 }},
		{"MonadApSecond", func(eff ioInt) (func(), int32) { return run(G.MonadApSecond[ioInt, ioInt, ioFn](eff, eff)), 2 }},
		{"ApSecond", func(eff ioInt) (func(), int32) { return run(G.ApSecond[ioInt, ioInt, ioFn](eff)(eff)), 2 }},
		{"MonadFlap", func(eff ioInt) (func(), int32) {
			return run(G.MonadFlap[func(int) int, ioFn, ioInt](mapAdd(eff), 1)), 1
		}},
		{"Flap", func(eff ioInt) (func(), int32) { return run(G.Flap[func(int) int, ioFn, ioInt](1)(mapAdd(eff))), 1 }},
		{"Memoize", func(eff ioInt) (func(), int32) { return run(G.Memoize(eff)), 1 }},
		{"Defer", func(eff ioInt) (func(), int32) { return run(G.Defer(F.Constant(eff))), 1 }},
		{"Delay", func(eff ioInt) (func(), int32) { return run(G.Delay[ioInt](0)(eff)), 1 }},
		{"After", func(eff ioInt) (func(), int32) { return run(G.After[ioInt](time.Now())(eff)), 1 }},
		{"WithTime", func(eff ioInt) (func(), int32) {
			return run(G.WithTime[func() T.Tuple3[int, time.Time, time.Time]](eff)), 1
		}},
		{"WithDuration", func(eff ioInt) (func(), int32) {
			return run(G.WithDuration[func() P.Pair[time.Duration, int]](eff)), 1
		}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var count atomic.Int32
			eff := ioInt(func() int {
				count.Add(1)
				return 1
			})
			exec, expected := c.build(eff)
			assert.Equal(t, int32(0), count.Load(), "effect ran during construction")
			exec()
			assert.Equal(t, expected, count.Load(), "effect ran an unexpected number of times")
		})
	}
}

func TestEffectOrder_Success(t *testing.T) {
	t.Run("Chain and ChainFirst run the first effect first", func(t *testing.T) {
		r := &recorder{}
		assert.Equal(t, "1", G.MonadChain(trackInt(r, "a", 1), func(a int) ioString { return trackString(r, "b", strconv.Itoa(a)) })())
		assert.Equal(t, 1, G.MonadChainFirst(trackInt(r, "c", 1), func(a int) ioString { return trackString(r, "d", "") })())
		assert.Equal(t, []string{"a", "b", "c", "d"}, r.entries())
	})

	t.Run("sequential variants run the first effect first", func(t *testing.T) {
		r := &recorder{}
		fab := ioFnI(func() func(int) string { r.add("f"); return strconv.Itoa })
		assert.Equal(t, "2", G.MonadApSeq[ioInt, ioString](fab, trackInt(r, "a", 2))())
		assert.Equal(t, []string{"f", "a"}, r.entries())

		r = &recorder{}
		assert.Equal(t, 1, G.MonadApFirstSeq[ioInt, ioString, ioFnS](trackInt(r, "a", 1), trackString(r, "b", "x"))())
		assert.Equal(t, []string{"a", "b"}, r.entries())

		r = &recorder{}
		assert.Equal(t, 1, G.ApFirstSeq[ioInt, ioString, ioFnS](trackString(r, "b", "x"))(trackInt(r, "a", 1))())
		assert.Equal(t, []string{"a", "b"}, r.entries())

		r = &recorder{}
		assert.Equal(t, "x", G.ApSecond[ioInt, ioString, func() func(string) string](trackString(r, "b", "x"))(trackInt(r, "a", 1))())
		assert.Equal(t, []string{"a", "b"}, r.entries())
	})
}

func TestFlatten_EdgeCases(t *testing.T) {
	t.Run("Flatten evaluates the outer IO when called", func(t *testing.T) {
		var count atomic.Int32
		outer := func() ioInt {
			count.Add(1)
			return G.Of[ioInt](1)
		}
		res := G.Flatten(outer)
		assert.Equal(t, int32(1), count.Load())
		assert.Equal(t, 1, res())
		assert.Equal(t, 1, res())
		assert.Equal(t, int32(1), count.Load())
	})
}

func mapAdd(eff ioInt) ioFn {
	return G.Map[ioInt, ioFn](N.Add[int])(eff)
}

func run[GA ~func() A, A any](ma GA) func() {
	return func() { ma() }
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
