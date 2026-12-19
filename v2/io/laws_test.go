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

package io_test

import (
	"context"
	stdio "io"
	"log"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/io"
	IOT "github.com/IBM/fp-go/v2/io/testing"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/pair"
	S "github.com/IBM/fp-go/v2/string"
	TR "github.com/IBM/fp-go/v2/tailrec"
	T "github.com/IBM/fp-go/v2/tuple"
	"github.com/stretchr/testify/assert"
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

// track returns an IO that records name when it is executed and returns a
func track[A any](r *recorder, name string, a A) io.IO[A] {
	return func() A {
		r.add(name)
		return a
	}
}

type state struct {
	a int
	b string
}

func setA(a int) func(state) state {
	return func(s state) state {
		s.a = a
		return s
	}
}

func setB(b string) func(state) state {
	return func(s state) state {
		s.b = b
		return s
	}
}

func toState(a int) state {
	return state{a: a}
}

var lensA = L.MakeLens(func(s state) int { return s.a }, func(s state, a int) state { s.a = a; return s })

func TestMonadLaws_Success(t *testing.T) {
	t.Run("int -> string -> int", func(t *testing.T) {
		laws := IOT.AssertLaws(t,
			EQ.FromStrictEquals[int](),
			EQ.FromStrictEquals[string](),
			EQ.FromStrictEquals[int](),
			strconv.Itoa,
			S.Size,
		)
		for i := range 10 {
			assert.True(t, laws(i*13))
		}
	})

	t.Run("string -> int -> bool", func(t *testing.T) {
		laws := IOT.AssertLaws(t,
			EQ.FromStrictEquals[string](),
			EQ.FromStrictEquals[int](),
			EQ.FromStrictEquals[bool](),
			S.Size,
			N.MoreThan(2),
		)
		for _, s := range []string{"", "a", "abc", "abcdef"} {
			assert.True(t, laws(s))
		}
	})
}

func TestDerivedLaws_Success(t *testing.T) {
	eqi := io.FromStrictEquals[int]()
	eqs := io.FromStrictEquals[string]()
	double := N.Mul(2)
	kleisli := F.Flow2(strconv.Itoa, io.Of[string])

	t.Run("Map equals Chain with Of", func(t *testing.T) {
		for i := range 5 {
			assert.True(t, eqi.Equals(io.Map(double)(io.Of(i)), io.Chain(F.Flow2(double, io.Of[int]))(io.Of(i))))
			assert.True(t, eqi.Equals(io.MonadMap(io.Of(i), double), io.Map(double)(io.Of(i))))
		}
	})

	t.Run("Ap, ApSeq and ApPar are consistent with Chain", func(t *testing.T) {
		fab := io.Of(double)
		for i := range 5 {
			expected := io.Chain(func(f func(int) int) io.IO[int] { return io.Map(f)(io.Of(i)) })(fab)
			assert.True(t, eqi.Equals(expected, io.Ap[int](io.Of(i))(fab)))
			assert.True(t, eqi.Equals(expected, io.ApSeq[int](io.Of(i))(fab)))
			assert.True(t, eqi.Equals(expected, io.ApPar[int](io.Of(i))(fab)))
			assert.True(t, eqi.Equals(expected, io.MonadAp(fab, io.Of(i))))
			assert.True(t, eqi.Equals(expected, io.MonadApSeq(fab, io.Of(i))))
			assert.True(t, eqi.Equals(expected, io.MonadApPar(fab, io.Of(i))))
		}
	})

	t.Run("ApSeq satisfies the applicative laws", func(t *testing.T) {
		for i := range 5 {
			v := io.Of(i)
			// identity
			assert.True(t, eqi.Equals(v, io.ApSeq[int](v)(io.Of(F.Identity[int]))))
			// homomorphism
			assert.True(t, eqi.Equals(io.Of(double(i)), io.ApSeq[int](v)(io.Of(double))))
			// interchange
			assert.True(t, eqi.Equals(
				io.ApSeq[int](v)(io.Of(double)),
				io.ApSeq[int](io.Of(double))(io.Of(func(f func(int) int) int { return f(i) })),
			))
		}
	})

	t.Run("ChainFirst keeps the original value", func(t *testing.T) {
		assert.True(t, eqi.Equals(io.Of(7), io.ChainFirst(kleisli)(io.Of(7))))
		assert.True(t, eqi.Equals(io.Of(7), io.MonadChainFirst(io.Of(7), kleisli)))
		assert.True(t, eqi.Equals(io.Of(7), io.Tap(kleisli)(io.Of(7))))
	})

	t.Run("ApFirst and ApSecond select the correct value", func(t *testing.T) {
		assert.True(t, eqi.Equals(io.Of(1), io.ApFirst[int](io.Of("x"))(io.Of(1))))
		assert.True(t, eqi.Equals(io.Of(1), io.MonadApFirst(io.Of(1), io.Of("x"))))
		assert.True(t, eqs.Equals(io.Of("x"), io.ApSecond[int](io.Of("x"))(io.Of(1))))
		assert.True(t, eqs.Equals(io.Of("x"), io.MonadApSecond(io.Of(1), io.Of("x"))))
	})

	t.Run("MapTo and ChainTo replace the value", func(t *testing.T) {
		assert.True(t, eqs.Equals(io.Of("x"), io.MapTo[int]("x")(io.Of(1))))
		assert.True(t, eqs.Equals(io.Of("x"), io.MonadMapTo(io.Of(1), "x")))
		assert.True(t, eqs.Equals(io.Of("x"), io.ChainTo[int](io.Of("x"))(io.Of(1))))
		assert.True(t, eqs.Equals(io.Of("x"), io.MonadChainTo(io.Of(1), io.Of("x"))))
	})

	t.Run("Flap equals Map with application", func(t *testing.T) {
		assert.True(t, eqi.Equals(io.Of(6), io.Flap[int](3)(io.Of(double))))
		assert.True(t, eqi.Equals(io.Of(6), io.MonadFlap(io.Of(double), 3)))
	})

	t.Run("Flatten, Defer and FromIO", func(t *testing.T) {
		assert.True(t, eqi.Equals(io.Of(3), io.Flatten(io.Of(io.Of(3)))))
		assert.True(t, eqi.Equals(io.Of(3), io.Defer(lazy.Of(io.Of(3)))))
		assert.True(t, eqi.Equals(io.Of(3), io.FromIO(io.Of(3))))
		assert.True(t, eqi.Equals(io.Of(3), io.MonadOf(3)))
	})

	t.Run("traverse with Of equals Of", func(t *testing.T) {
		eqa := io.Eq(EQ.FromEquals(slices.Equal[[]int]))
		data := []int{1, 2, 3}
		assert.True(t, eqa.Equals(io.Of(data), io.TraverseArray(io.Of[int])(data)))
		assert.True(t, eqa.Equals(io.Of(data), io.TraverseArraySeq(io.Of[int])(data)))
		assert.True(t, eqa.Equals(io.Of(data), io.MonadTraverseArray(data, io.Of[int])))
		assert.True(t, eqa.Equals(io.Of(data), io.MonadTraverseArraySeq(data, io.Of[int])))
		assert.True(t, eqa.Equals(io.Of(data), io.TraverseArrayWithIndex(F.Ignore1of2[int](io.Of[int]))(data)))
		assert.True(t, eqa.Equals(io.Of(data), io.TraverseArrayWithIndexSeq(F.Ignore1of2[int](io.Of[int]))(data)))
		assert.Equal(t, data, slices.Collect(io.TraverseIter(io.Of[int])(slices.Values(data))()))

		rec := map[string]int{"a": 1, "b": 2}
		assert.Equal(t, rec, io.TraverseRecord[string](io.Of[int])(rec)())
		assert.Equal(t, rec, io.TraverseRecordSeq[string](io.Of[int])(rec)())
		assert.Equal(t, rec, io.MonadTraverseRecord(rec, io.Of[int])())
		assert.Equal(t, rec, io.MonadTraverseRecordSeq(rec, io.Of[int])())
		assert.Equal(t, rec, io.TraverseRecordWithIndex(F.Ignore1of2[string](io.Of[int]))(rec)())
		assert.Equal(t, rec, io.TraverseRecordWithIndeSeq(F.Ignore1of2[string](io.Of[int]))(rec)())
	})

	t.Run("Sequence equals Traverse with Identity", func(t *testing.T) {
		ios := []io.IO[int]{io.Of(1), io.Of(2), io.Of(3)}
		assert.Equal(t, io.TraverseArray(F.Identity[io.IO[int]])(ios)(), io.SequenceArray(ios)())
		assert.Equal(t, io.TraverseArraySeq(F.Identity[io.IO[int]])(ios)(), io.SequenceArraySeq(ios)())
		assert.Equal(t, []int{1, 2, 3}, slices.Collect(io.SequenceIter(slices.Values(ios))()))
		rec := map[string]io.IO[int]{"a": io.Of(1), "b": io.Of(2)}
		assert.Equal(t, io.TraverseRecord[string](F.Identity[io.IO[int]])(rec)(), io.SequenceRecord(rec)())
		assert.Equal(t, io.TraverseRecordSeq[string](F.Identity[io.IO[int]])(rec)(), io.SequenceRecordSeq(rec)())
	})

	t.Run("empty traversals produce nil", func(t *testing.T) {
		assert.Nil(t, io.TraverseArray(io.Of[int])(nil)())
		assert.Nil(t, io.TraverseArraySeq(io.Of[int])([]int{})())
		assert.Nil(t, io.SequenceArray[int](nil)())
	})

	t.Run("WithDuration is consistent with WithTime", func(t *testing.T) {
		p := io.WithTime(io.Of(1))()
		assert.Equal(t, 1, pair.Tail(p))
		assert.False(t, pair.Tail(pair.Head(p)).Before(pair.Head(pair.Head(p))))
		d := io.WithDuration(io.Delay[int](time.Millisecond)(io.Of(2)))()
		assert.Equal(t, 2, pair.Tail(d))
		assert.GreaterOrEqual(t, pair.Head(d), time.Millisecond)
	})
}

func TestBind_Integration(t *testing.T) {
	eq := io.FromStrictEquals[state]()
	start := io.Do(state{b: "x"})
	getA := func(s state) int { return S.Size(s.b) }
	fa := F.Flow2(getA, io.Of[int])

	t.Run("Bind equals manual Chain and Map", func(t *testing.T) {
		manual := io.Chain(func(s state) io.IO[state] {
			return io.Map(func(a int) state { return setA(a)(s) })(fa(s))
		})(start)
		assert.True(t, eq.Equals(manual, io.Bind(setA, fa)(start)))
	})

	t.Run("Let equals manual Map", func(t *testing.T) {
		manual := io.Map(func(s state) state { return setA(getA(s))(s) })(start)
		assert.True(t, eq.Equals(manual, io.Let(setA, getA)(start)))
	})

	t.Run("LetTo, BindTo and ApS equal manual equivalents", func(t *testing.T) {
		assert.True(t, eq.Equals(io.Map(setA(5))(start), io.LetTo(setA, 5)(start)))
		assert.True(t, eq.Equals(io.Of(state{b: "y"}), io.BindTo(func(b string) state { return state{b: b} })(io.Of("y"))))
		assert.True(t, eq.Equals(io.Bind(setA, F.Constant1[state](io.Of(9)))(start), io.ApS(setA, io.Of(9))(start)))
	})

	t.Run("lens variants equal setter variants", func(t *testing.T) {
		inc := N.Add(1)
		assert.True(t, eq.Equals(io.ApS(setA, io.Of(9))(start), io.ApSL(lensA, io.Of(9))(start)))
		assert.True(t, eq.Equals(io.Let(setA, F.Flow2(lensA.Get, inc))(start), io.LetL(lensA, inc)(start)))
		assert.True(t, eq.Equals(io.Bind(setA, F.Flow3(lensA.Get, inc, io.Of[int]))(start), io.BindL(lensA, F.Flow2(inc, io.Of[int]))(start)))
		assert.True(t, eq.Equals(io.LetTo(setA, 3)(start), io.LetToL(lensA, 3)(start)))
	})

	t.Run("steps run in order", func(t *testing.T) {
		r := &recorder{}
		res := F.Pipe3(
			io.Do(state{}),
			io.Bind(setA, func(state) io.IO[int] { return track(r, "a", 1) }),
			io.Bind(setB, func(s state) io.IO[string] { return track(r, "b", strconv.Itoa(s.a)) }),
			io.Let(setA, func(s state) int { r.add("let"); return s.a + 1 }),
		)
		assert.Empty(t, r.entries())
		assert.Equal(t, state{a: 2, b: "1"}, res())
		assert.Equal(t, []string{"a", "b", "let"}, r.entries())
	})
}

func TestLaziness_Success(t *testing.T) {
	inc := N.Add(1)
	discard := log.New(stdio.Discard, "", 0)

	// each case constructs an IO from the tracked effect and returns how often the
	// effect is expected to run when the constructed IO is executed once
	cases := []struct {
		name  string
		build func(eff io.IO[int]) (func(), int)
	}{
		{"Map", func(eff io.IO[int]) (func(), int) { return run(io.Map(inc)(eff)), 1 }},
		{"MonadMap", func(eff io.IO[int]) (func(), int) { return run(io.MonadMap(eff, inc)), 1 }},
		{"MapTo", func(eff io.IO[int]) (func(), int) { return run(io.MapTo[int]("x")(eff)), 1 }},
		{"MonadMapTo", func(eff io.IO[int]) (func(), int) { return run(io.MonadMapTo(eff, "x")), 1 }},
		{"Chain", func(eff io.IO[int]) (func(), int) { return run(io.Chain(io.Of[int])(eff)), 1 }},
		{"Chain inner", func(eff io.IO[int]) (func(), int) { return run(io.Chain(F.Constant1[int](eff))(io.Of(0))), 1 }},
		{"MonadChain", func(eff io.IO[int]) (func(), int) { return run(io.MonadChain(eff, io.Of[int])), 1 }},
		{"ChainFirst", func(eff io.IO[int]) (func(), int) { return run(io.ChainFirst(F.Constant1[int](eff))(eff)), 2 }},
		{"MonadChainFirst", func(eff io.IO[int]) (func(), int) { return run(io.MonadChainFirst(eff, io.Of[int])), 1 }},
		{"Tap", func(eff io.IO[int]) (func(), int) { return run(io.Tap(F.Constant1[int](eff))(io.Of(0))), 1 }},
		{"ChainTo", func(eff io.IO[int]) (func(), int) { return run(io.ChainTo[int](eff)(eff)), 2 }},
		{"MonadChainTo", func(eff io.IO[int]) (func(), int) { return run(io.MonadChainTo(eff, io.Of(1))), 1 }},
		{"Ap", func(eff io.IO[int]) (func(), int) { return run(io.Ap[int](eff)(io.Map(N.Add[int])(eff))), 2 }},
		{"ApSeq", func(eff io.IO[int]) (func(), int) { return run(io.ApSeq[int](eff)(io.Map(N.Add[int])(eff))), 2 }},
		{"ApPar", func(eff io.IO[int]) (func(), int) { return run(io.ApPar[int](eff)(io.Map(N.Add[int])(eff))), 2 }},
		{"MonadAp", func(eff io.IO[int]) (func(), int) { return run(io.MonadAp(io.Map(N.Add[int])(eff), eff)), 2 }},
		{"MonadApSeq", func(eff io.IO[int]) (func(), int) { return run(io.MonadApSeq(io.Map(N.Add[int])(eff), eff)), 2 }},
		{"MonadApPar", func(eff io.IO[int]) (func(), int) { return run(io.MonadApPar(io.Map(N.Add[int])(eff), eff)), 2 }},
		{"ApFirst", func(eff io.IO[int]) (func(), int) { return run(io.ApFirst[int](eff)(eff)), 2 }},
		{"MonadApFirst", func(eff io.IO[int]) (func(), int) { return run(io.MonadApFirst(eff, eff)), 2 }},
		{"ApSecond", func(eff io.IO[int]) (func(), int) { return run(io.ApSecond[int](eff)(eff)), 2 }},
		{"MonadApSecond", func(eff io.IO[int]) (func(), int) { return run(io.MonadApSecond(eff, eff)), 2 }},
		{"Flap", func(eff io.IO[int]) (func(), int) { return run(io.Flap[int](1)(io.Map(N.Add[int])(eff))), 1 }},
		{"MonadFlap", func(eff io.IO[int]) (func(), int) { return run(io.MonadFlap(io.Map(N.Add[int])(eff), 1)), 1 }},
		{"Flatten", func(eff io.IO[int]) (func(), int) { return run(io.Flatten(io.Map(io.Of[int])(eff))), 1 }},
		{"Flatten inner", func(eff io.IO[int]) (func(), int) { return run(io.Flatten(io.Of(eff))), 1 }},
		{"Defer", func(eff io.IO[int]) (func(), int) { return run(io.Defer(lazy.Of(eff))), 1 }},
		{"Memoize", func(eff io.IO[int]) (func(), int) { return run(io.Memoize(eff)), 1 }},
		{"Delay", func(eff io.IO[int]) (func(), int) { return run(io.Delay[int](0)(eff)), 1 }},
		{"After", func(eff io.IO[int]) (func(), int) { return run(io.After[int](time.Now())(eff)), 1 }},
		{"WithTime", func(eff io.IO[int]) (func(), int) { return run(io.WithTime(eff)), 1 }},
		{"WithDuration", func(eff io.IO[int]) (func(), int) { return run(io.WithDuration(eff)), 1 }},
		{"WithLock", func(eff io.IO[int]) (func(), int) {
			var m sync.Mutex
			lock := func() context.CancelFunc { m.Lock(); return m.Unlock }
			return run(io.WithLock[int](lock)(eff)), 1
		}},
		{"Bind", func(eff io.IO[int]) (func(), int) {
			return run(io.Bind(setA, F.Constant1[state](eff))(io.Do(state{}))), 1
		}},
		{"Bind outer", func(eff io.IO[int]) (func(), int) {
			return run(io.Bind(N.Add[int], io.Of[int])(eff)), 1
		}},
		{"Let", func(eff io.IO[int]) (func(), int) { return run(io.Let(N.Add[int], inc)(eff)), 1 }},
		{"LetTo", func(eff io.IO[int]) (func(), int) { return run(io.LetTo(setA, 1)(io.BindTo(toState)(eff))), 1 }},
		{"BindTo", func(eff io.IO[int]) (func(), int) { return run(io.BindTo(toState)(eff)), 1 }},
		{"ApS", func(eff io.IO[int]) (func(), int) { return run(io.ApS(setA, eff)(io.BindTo(toState)(eff))), 2 }},
		{"ApSL", func(eff io.IO[int]) (func(), int) { return run(io.ApSL(lensA, eff)(io.Do(state{}))), 1 }},
		{"BindL", func(eff io.IO[int]) (func(), int) {
			return run(io.BindL(lensA, F.Constant1[int](eff))(io.Do(state{}))), 1
		}},
		{"LetL", func(eff io.IO[int]) (func(), int) { return run(io.LetL(lensA, inc)(io.BindTo(toState)(eff))), 1 }},
		{"LetToL", func(eff io.IO[int]) (func(), int) { return run(io.LetToL(lensA, 1)(io.BindTo(toState)(eff))), 1 }},
		{"TraverseArray", func(eff io.IO[int]) (func(), int) {
			return run(io.TraverseArray(F.Constant1[int](eff))([]int{1, 2, 3})), 3
		}},
		{"TraverseArraySeq", func(eff io.IO[int]) (func(), int) {
			return run(io.TraverseArraySeq(F.Constant1[int](eff))([]int{1, 2, 3})), 3
		}},
		{"MonadTraverseArray", func(eff io.IO[int]) (func(), int) {
			return run(io.MonadTraverseArray([]int{1, 2}, F.Constant1[int](eff))), 2
		}},
		{"MonadTraverseArraySeq", func(eff io.IO[int]) (func(), int) {
			return run(io.MonadTraverseArraySeq([]int{1, 2}, F.Constant1[int](eff))), 2
		}},
		{"TraverseArrayWithIndex", func(eff io.IO[int]) (func(), int) {
			return run(io.TraverseArrayWithIndex(F.Constant2[int, int](eff))([]int{1, 2})), 2
		}},
		{"TraverseArrayWithIndexSeq", func(eff io.IO[int]) (func(), int) {
			return run(io.TraverseArrayWithIndexSeq(F.Constant2[int, int](eff))([]int{1, 2})), 2
		}},
		{"SequenceArray", func(eff io.IO[int]) (func(), int) { return run(io.SequenceArray([]io.IO[int]{eff, eff})), 2 }},
		{"SequenceArraySeq", func(eff io.IO[int]) (func(), int) { return run(io.SequenceArraySeq([]io.IO[int]{eff, eff})), 2 }},
		{"TraverseRecord", func(eff io.IO[int]) (func(), int) {
			return run(io.TraverseRecord[string](F.Constant1[int](eff))(map[string]int{"a": 1, "b": 2})), 2
		}},
		{"TraverseRecordSeq", func(eff io.IO[int]) (func(), int) {
			return run(io.TraverseRecordSeq[string](F.Constant1[int](eff))(map[string]int{"a": 1, "b": 2})), 2
		}},
		{"MonadTraverseRecord", func(eff io.IO[int]) (func(), int) {
			return run(io.MonadTraverseRecord(map[string]int{"a": 1}, F.Constant1[int](eff))), 1
		}},
		{"MonadTraverseRecordSeq", func(eff io.IO[int]) (func(), int) {
			return run(io.MonadTraverseRecordSeq(map[string]int{"a": 1}, F.Constant1[int](eff))), 1
		}},
		{"TraverseRecordWithIndex", func(eff io.IO[int]) (func(), int) {
			return run(io.TraverseRecordWithIndex(F.Constant2[string, int](eff))(map[string]int{"a": 1})), 1
		}},
		{"TraverseRecordWithIndeSeq", func(eff io.IO[int]) (func(), int) {
			return run(io.TraverseRecordWithIndeSeq(F.Constant2[string, int](eff))(map[string]int{"a": 1})), 1
		}},
		{"SequenceRecord", func(eff io.IO[int]) (func(), int) {
			return run(io.SequenceRecord(map[string]io.IO[int]{"a": eff, "b": eff})), 2
		}},
		{"SequenceRecordSeq", func(eff io.IO[int]) (func(), int) {
			return run(io.SequenceRecordSeq(map[string]io.IO[int]{"a": eff, "b": eff})), 2
		}},
		{"SequenceIter", func(eff io.IO[int]) (func(), int) {
			return run(io.SequenceIter(slices.Values([]io.IO[int]{eff, eff}))), 2
		}},
		{"TraverseIter", func(eff io.IO[int]) (func(), int) {
			res := io.TraverseIter(F.Constant1[int](eff))(slices.Values([]int{1, 2}))
			return func() { _ = slices.Collect(res()) }, 2
		}},
		{"SequenceT2", func(eff io.IO[int]) (func(), int) { return run(io.SequenceT2(eff, eff)), 2 }},
		{"SequenceSeqT2", func(eff io.IO[int]) (func(), int) { return run(io.SequenceSeqT2(eff, eff)), 2 }},
		{"SequenceParT2", func(eff io.IO[int]) (func(), int) { return run(io.SequenceParT2(eff, eff)), 2 }},
		{"ApplicativeMonoid", func(eff io.IO[int]) (func(), int) {
			return run(io.ApplicativeMonoid(N.MonoidSum[int]()).Concat(eff, eff)), 2
		}},
		{"Bracket", func(eff io.IO[int]) (func(), int) {
			return run(io.Bracket(eff, F.Constant1[int](eff), func(int, int) io.IO[int] { return eff })), 3
		}},
		{"WithResource", func(eff io.IO[int]) (func(), int) {
			return run(io.WithResource[int, int](eff, F.Constant1[int](eff))(F.Constant1[int](eff))), 3
		}},
		{"FromConsumer", func(eff io.IO[int]) (func(), int) { return run(io.Chain(io.FromConsumer(func(int) {}))(eff)), 1 }},
		{"ChainConsumer", func(eff io.IO[int]) (func(), int) { return run(io.ChainConsumer(func(int) {})(eff)), 1 }},
		{"Logger", func(eff io.IO[int]) (func(), int) { return run(io.Chain(io.Logger[int](discard)("p"))(eff)), 1 }},
		{"TailRec", func(eff io.IO[int]) (func(), int) {
			step := func(n int) io.IO[TR.Trampoline[int, int]] {
				return io.Map(func(int) TR.Trampoline[int, int] {
					if n >= 3 {
						return TR.Land[int](n)
					}
					return TR.Bounce[int](n + 1)
				})(eff)
			}
			return run(io.TailRec(step)(0)), 4
		}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var count atomic.Int32
			eff := func() int {
				count.Add(1)
				return 1
			}
			exec, expected := c.build(eff)
			assert.Equal(t, int32(0), count.Load(), "effect ran during construction")
			exec()
			assert.Equal(t, int32(expected), count.Load(), "effect ran an unexpected number of times")
		})
	}
}

// run converts an IO into a function that executes it and discards the result
func run[A any](ma io.IO[A]) func() {
	return func() { ma() }
}

func TestEffectOrder_Success(t *testing.T) {
	t.Run("Chain runs the first effect before the continuation", func(t *testing.T) {
		r := &recorder{}
		res := io.Chain(func(a int) io.IO[int] { return track(r, "b", a+1) })(track(r, "a", 1))
		assert.Equal(t, 2, res())
		assert.Equal(t, []string{"a", "b"}, r.entries())
	})

	t.Run("ChainFirst runs both effects in order and keeps the first value", func(t *testing.T) {
		r := &recorder{}
		res := io.MonadChainFirst(track(r, "a", 1), func(a int) io.IO[string] { return track(r, "b", "x") })
		assert.Equal(t, 1, res())
		assert.Equal(t, []string{"a", "b"}, r.entries())
	})

	t.Run("ApSeq runs the function effect before the value effect", func(t *testing.T) {
		r := &recorder{}
		res := io.ApSeq[int](track(r, "a", 2))(track(r, "f", N.Mul(3)))
		assert.Equal(t, 6, res())
		assert.Equal(t, []string{"f", "a"}, r.entries())

		r2 := &recorder{}
		assert.Equal(t, 6, io.MonadApSeq(track(r2, "f", N.Mul(3)), track(r2, "a", 2))())
		assert.Equal(t, []string{"f", "a"}, r2.entries())
	})

	t.Run("ApPar runs the value effect on a different goroutine", func(t *testing.T) {
		started := make(chan struct{})
		release := make(chan struct{})
		// the function effect waits for the value effect to start, which would deadlock if sequential
		fab := func() func(int) int {
			<-started
			close(release)
			return N.Mul(2)
		}
		fa := func() int {
			close(started)
			<-release
			return 21
		}
		assert.Equal(t, 42, io.ApPar[int](fa)(fab)())
	})

	t.Run("Ap is parallel by default", func(t *testing.T) {
		started := make(chan struct{})
		fab := func() func(int) int {
			<-started
			return N.Mul(2)
		}
		fa := func() int {
			close(started)
			return 21
		}
		assert.Equal(t, 42, io.Ap[int](io.IO[int](fa))(fab)())
	})

	t.Run("ApFirst and ApSecond run both effects exactly once", func(t *testing.T) {
		r := &recorder{}
		assert.Equal(t, 1, io.ApFirst[int](track(r, "b", "x"))(track(r, "a", 1))())
		assert.ElementsMatch(t, []string{"a", "b"}, r.entries())

		r2 := &recorder{}
		assert.Equal(t, "x", io.ApSecond[int](track(r2, "b", "x"))(track(r2, "a", 1))())
		assert.ElementsMatch(t, []string{"a", "b"}, r2.entries())
	})

	t.Run("sequential traversals keep the input order", func(t *testing.T) {
		r := &recorder{}
		data := []string{"a", "b", "c", "d"}
		f := func(s string) io.IO[string] { return track(r, s, s+s) }
		assert.Equal(t, []string{"aa", "bb", "cc", "dd"}, io.TraverseArraySeq(f)(data)())
		assert.Equal(t, data, r.entries())

		r = &recorder{}
		assert.Equal(t, []string{"aa", "bb", "cc", "dd"}, io.MonadTraverseArraySeq(data, f)())
		assert.Equal(t, data, r.entries())

		r = &recorder{}
		assert.Equal(t, []string{"0a", "1b", "2c", "3d"}, io.TraverseArrayWithIndexSeq(func(i int, s string) io.IO[string] {
			return track(r, s, strconv.Itoa(i)+s)
		})(data)())
		assert.Equal(t, data, r.entries())

		r = &recorder{}
		assert.Equal(t, []int{1, 2, 3}, io.SequenceArraySeq([]io.IO[int]{track(r, "a", 1), track(r, "b", 2), track(r, "c", 3)})())
		assert.Equal(t, []string{"a", "b", "c"}, r.entries())

		r = &recorder{}
		io.SequenceSeqT3(track(r, "a", 1), track(r, "b", 2), track(r, "c", 3))()
		assert.Equal(t, []string{"a", "b", "c"}, r.entries())
	})

	t.Run("parallel traversals keep the result order", func(t *testing.T) {
		data := []int{1, 2, 3, 4, 5}
		res := io.TraverseArray(func(i int) io.IO[int] {
			return io.Map(N.Mul(2))(io.Delay[int](time.Duration(6-i) * time.Millisecond)(io.Of(i)))
		})(data)()
		assert.Equal(t, []int{2, 4, 6, 8, 10}, res)
	})

	t.Run("WithResource acquires, uses and releases in order", func(t *testing.T) {
		r := &recorder{}
		var released []int
		withRes := io.WithResource[int, string](
			track(r, "create", 7),
			func(res int) io.IO[int] {
				released = append(released, res)
				return track(r, "release", 0)
			},
		)
		res := withRes(func(res int) io.IO[string] { return track(r, "use", strconv.Itoa(res)) })
		assert.Empty(t, r.entries())
		assert.Equal(t, "7", res())
		assert.Equal(t, []string{"create", "use", "release"}, r.entries())
		assert.Equal(t, []int{7}, released)
		// every execution acquires and releases again
		assert.Equal(t, "7", res())
		assert.Equal(t, []string{"create", "use", "release", "create", "use", "release"}, r.entries())
	})

	t.Run("Bracket passes the resource and the result to release", func(t *testing.T) {
		r := &recorder{}
		res := io.Bracket(
			track(r, "acquire", 2),
			func(a int) io.IO[int] { return track(r, "use", a*10) },
			func(a, b int) io.IO[F.Void] { return track(r, "release "+strconv.Itoa(a)+" "+strconv.Itoa(b), F.VOID) },
		)
		assert.Equal(t, 20, res())
		assert.Equal(t, []string{"acquire", "use", "release 2 20"}, r.entries())
	})

	t.Run("Delay and After wait before the effect", func(t *testing.T) {
		start := time.Now()
		var at time.Time
		io.Delay[int](5 * time.Millisecond)(func() int { at = time.Now(); return 0 })()
		assert.GreaterOrEqual(t, at.Sub(start), 5*time.Millisecond)

		target := time.Now().Add(5 * time.Millisecond)
		io.After[int](target)(func() int { at = time.Now(); return 0 })()
		assert.False(t, at.Before(target))
	})
}

func TestMemoize_Success(t *testing.T) {
	t.Run("runs the effect exactly once", func(t *testing.T) {
		var count atomic.Int32
		m := io.Memoize(func() int { return int(count.Add(1)) })
		assert.Equal(t, int32(0), count.Load())
		for range 5 {
			assert.Equal(t, 1, m())
		}
		assert.Equal(t, int32(1), count.Load())
	})

	t.Run("runs the effect exactly once under concurrency", func(t *testing.T) {
		var count atomic.Int32
		m := io.Memoize(func() int { return int(count.Add(1)) })
		var wg sync.WaitGroup
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				assert.Equal(t, 1, m())
			}()
		}
		wg.Wait()
		assert.Equal(t, int32(1), count.Load())
	})
}

func TestDefer_EdgeCases(t *testing.T) {
	t.Run("calls the generator on every execution", func(t *testing.T) {
		var gens atomic.Int32
		d := io.Defer(func() io.IO[int] {
			n := gens.Add(1)
			return io.Of(int(n))
		})
		assert.Equal(t, int32(0), gens.Load())
		assert.Equal(t, 1, d())
		assert.Equal(t, 2, d())
	})

	t.Run("non memoized IO runs on every execution", func(t *testing.T) {
		var count atomic.Int32
		m := io.Map(N.Add(1))(func() int { return int(count.Add(1)) })
		assert.Equal(t, 2, m())
		assert.Equal(t, 3, m())
	})
}

func TestRand_EdgeCases(t *testing.T) {
	t.Run("Int and IntN produce values in range", func(t *testing.T) {
		for range 10 {
			assert.GreaterOrEqual(t, io.Int()(), 0)
			n := io.IntN(5)()
			assert.GreaterOrEqual(t, n, 0)
			assert.Less(t, n, 5)
		}
	})

	t.Run("IntN panics only when executed", func(t *testing.T) {
		r := io.IntN(0)
		assert.Panics(t, func() { r() })
	})
}

func TestTupleTraversals_Success(t *testing.T) {
	t.Run("sequential tuple traversals run in order", func(t *testing.T) {
		r := &recorder{}
		f := func(name string) func(int) io.IO[int] {
			return func(i int) io.IO[int] { return track(r, name, i*2) }
		}
		res := io.TraverseSeqTuple2(f("a"), f("b"))(T.MakeTuple2(1, 2))()
		assert.Equal(t, T.MakeTuple2(2, 4), res)
		assert.Equal(t, []string{"a", "b"}, r.entries())
		assert.Equal(t, T.MakeTuple1(1), io.SequenceSeqT1(track(r, "c", 1))())
	})

	t.Run("parallel tuple traversals run every effect once", func(t *testing.T) {
		r := &recorder{}
		f := func(name string) func(int) io.IO[int] {
			return func(i int) io.IO[int] { return track(r, name, i*2) }
		}
		res := io.TraverseParTuple2(f("a"), f("b"))(T.MakeTuple2(1, 2))()
		assert.Equal(t, T.MakeTuple2(2, 4), res)
		assert.ElementsMatch(t, []string{"a", "b"}, r.entries())
		assert.Equal(t, T.MakeTuple1(1), io.SequenceParT1(track(r, "c", 1))())
	})
}
