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

package state_test

import (
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/pair"
	ST "github.com/IBM/fp-go/v2/state"
	STT "github.com/IBM/fp-go/v2/state/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

var (
	sampleStates = []int{-7, 0, 1, 42}
	eqInt        = EQ.FromStrictEquals[int]()
	eqVoid       = EQ.FromStrictEquals[F.Void]()
	eqString     = EQ.FromStrictEquals[string]()
)

// putS replaces the current state by s.
func putS(s int) ST.State[int, F.Void] {
	return ST.Modify(F.Constant1[int](s))
}

// assertSameAt checks that two State computations agree on every sample state.
func assertSameAt[A any](t *testing.T, eqa EQ.Eq[A], l, r ST.State[int, A]) {
	t.Helper()
	for _, s := range sampleStates {
		assert.True(t, ST.Eq(eqInt, eqa)(s).Equals(l, r), "state %d: %v != %v", s, l(s), r(s))
	}
}

// log appends a marker to a string state, so the order of state transitions is observable.
func log(marker string) ST.State[string, F.Void] {
	return ST.Modify(func(s string) string { return s + marker })
}

func TestMonadLaws_Success(t *testing.T) {
	ab := strconv.Itoa
	bc := func(s string) bool { return len(s) > 1 }
	for _, s := range sampleStates {
		laws := STT.AssertLaws(t, eqInt, eqInt, eqString, EQ.FromStrictEquals[bool](), ab, bc, s)
		for i := range 5 {
			assert.True(t, laws(i*s-3))
		}
	}
}

func TestStateLaws_Success(t *testing.T) {
	t.Run("get then put is a no-op", func(t *testing.T) {
		assertSameAt(t, eqVoid, ST.MonadChain(ST.Get[int](), putS), ST.Of[int](F.VOID))
		assertSameAt(t, eqVoid, ST.MonadChain(ST.Get[int](), F.Constant1[int](ST.Put[int]())), ST.Put[int]())
	})

	t.Run("put then put keeps the last put", func(t *testing.T) {
		for _, s1 := range sampleStates {
			for _, s2 := range sampleStates {
				assertSameAt(t, eqVoid, F.Pipe1(putS(s1), ST.Chain(F.Constant1[F.Void](putS(s2)))), putS(s2))
			}
		}
	})

	t.Run("put then get yields the put state", func(t *testing.T) {
		for _, s := range sampleStates {
			assertSameAt(t, eqInt,
				F.Pipe1(putS(s), ST.Chain(F.Constant1[F.Void](ST.Get[int]()))),
				F.Pipe1(putS(s), ST.Map[int](F.Constant1[F.Void](s))),
			)
		}
	})

	t.Run("modify f then modify g equals modify of f then g", func(t *testing.T) {
		f := N.Mul(3)
		g := N.Add(5)
		assertSameAt(t, eqVoid,
			F.Pipe1(ST.Modify(f), ST.Chain(F.Constant1[F.Void](ST.Modify(g)))),
			ST.Modify(F.Flow2(f, g)),
		)
		assert.Equal(t, 8, ST.Execute[F.Void](1)(F.Pipe1(ST.Modify(f), ST.Chain(F.Constant1[F.Void](ST.Modify(g))))))
	})

	t.Run("gets equals map over get", func(t *testing.T) {
		assertSameAt(t, eqString, ST.Gets(strconv.Itoa), F.Pipe1(ST.Get[int](), ST.Map[int](strconv.Itoa)))
	})

	t.Run("map equals chain of of", func(t *testing.T) {
		m := F.Pipe1(ST.Get[int](), ST.Chain(F.Constant1[int](putS(10))))
		m2 := F.Pipe1(m, ST.Map[int](F.Constant1[F.Void](3)))
		assertSameAt(t, eqInt, ST.MonadMap(m2, N.Mul(2)), ST.MonadChain(m2, F.Flow2(N.Mul(2), ST.Of[int, int])))
	})

	t.Run("ap consistent with chain", func(t *testing.T) {
		fab := ST.Gets(func(s int) func(int) int { return N.Add(s) })
		fa := F.Pipe1(ST.Modify(N.Mul(2)), ST.Chain(F.Constant1[F.Void](ST.Get[int]())))
		viaChain := ST.MonadChain(fab, func(f func(int) int) ST.State[int, int] { return ST.MonadMap(fa, f) })
		assertSameAt(t, eqInt, ST.MonadAp(fab, fa), viaChain)
		assertSameAt(t, eqInt, F.Pipe1(fab, ST.Ap[int](fa)), viaChain)
	})

	t.Run("flap equals map of application", func(t *testing.T) {
		fab := ST.Gets(func(s int) func(int) int { return N.Add(s) })
		expected := F.Pipe1(fab, ST.Map[int](func(f func(int) int) int { return f(4) }))
		assertSameAt(t, eqInt, ST.MonadFlap(fab, 4), expected)
		assertSameAt(t, eqInt, F.Pipe1(fab, ST.Flap[int, int, int](4)), expected)
	})

	t.Run("chain first keeps the value and threads the state", func(t *testing.T) {
		m := ST.Gets(N.Add(1))
		assertSameAt(t, eqInt, ST.MonadChainFirst(m, putS), F.Pipe1(m, ST.Chain(func(a int) ST.State[int, int] {
			return F.Pipe1(putS(a), ST.Map[int](F.Constant1[F.Void](a)))
		})))
		assertSameAt(t, eqInt, F.Pipe1(m, ST.ChainFirst(putS)), ST.MonadChainFirst(m, putS))
	})

	t.Run("flatten equals chain identity", func(t *testing.T) {
		mma := ST.Gets(func(s int) ST.State[int, int] { return ST.Gets(N.Mul(s)) })
		assertSameAt(t, eqInt, ST.Flatten(mma), ST.MonadChain(mma, F.Identity[ST.State[int, int]]))
	})
}

func TestStateThreading_Success(t *testing.T) {
	t.Run("chain runs first then second", func(t *testing.T) {
		m := F.Pipe1(log("a"), ST.Chain(F.Constant1[F.Void](log("b"))))
		assert.Equal(t, "_ab", ST.Execute[F.Void]("_")(m))
	})

	t.Run("ap runs the function computation first", func(t *testing.T) {
		fab := F.Pipe1(log("f"), ST.Map[string](F.Constant1[F.Void](F.Identity[F.Void])))
		res := ST.MonadAp(fab, log("a"))("_")
		assert.Equal(t, pair.MakePair("_fa", F.VOID), res)
		assert.Equal(t, res, F.Pipe1(fab, ST.Ap[F.Void](log("a")))("_"))
	})

	t.Run("ap uses the state produced by the function computation", func(t *testing.T) {
		fab := F.Pipe1(ST.Modify(N.Mul(2)), ST.Map[int](F.Constant1[F.Void](N.Add(100))))
		fa := F.Pipe1(ST.Modify(N.Add(3)), ST.Chain(F.Constant1[F.Void](ST.Get[int]())))
		assert.Equal(t, pair.MakePair(5, 105), ST.MonadAp(fab, fa)(1))
	})

	t.Run("chain first threads the state through both", func(t *testing.T) {
		m := F.Pipe1(log("a"), ST.ChainFirst(F.Constant1[F.Void](log("b"))))
		assert.Equal(t, "_ab", ST.Execute[F.Void]("_")(m))
	})

	t.Run("applicative monoid concatenates in order", func(t *testing.T) {
		m := ST.ApplicativeMonoid[string](S.Monoid)
		left := F.Pipe1(log("l"), ST.Map[string](F.Constant1[F.Void]("x")))
		right := F.Pipe1(log("r"), ST.Map[string](F.Constant1[F.Void]("y")))
		assert.Equal(t, pair.MakePair("_lr", "xy"), m.Concat(left, right)("_"))
	})
}

func TestEvaluateExecute_Success(t *testing.T) {
	m := F.Pipe1(ST.Modify(N.Add(2)), ST.Chain(F.Constant1[F.Void](ST.Gets(strconv.Itoa))))
	for _, s := range sampleStates {
		p := m(s)
		assert.Equal(t, pair.Head(p), ST.Execute[string](s)(m))
		assert.Equal(t, pair.Tail(p), ST.Evaluate[string](s)(m))
		assert.Equal(t, s+2, ST.Execute[string](s)(m))
		assert.Equal(t, strconv.Itoa(s+2), ST.Evaluate[string](s)(m))
	}
}

func TestLaziness_EdgeCases(t *testing.T) {
	counter := func(calls *int) func(int) int {
		return func(a int) int {
			*calls++
			return a
		}
	}
	kleisli := func(calls *int) func(int) ST.State[int, int] {
		return func(a int) ST.State[int, int] {
			*calls++
			return ST.Of[int](a)
		}
	}
	setter := func(calls *int) func(int) func(int) int {
		return func(a int) func(int) int {
			*calls++
			return F.Constant1[int](a)
		}
	}

	t.Run("map chain chainfirst do not run at construction", func(t *testing.T) {
		calls := 0
		ms := []ST.State[int, int]{
			ST.MonadMap(ST.Get[int](), counter(&calls)),
			F.Pipe1(ST.Get[int](), ST.Map[int](counter(&calls))),
			ST.MonadChain(ST.Get[int](), kleisli(&calls)),
			F.Pipe1(ST.Get[int](), ST.Chain(kleisli(&calls))),
			ST.MonadChainFirst(ST.Get[int](), kleisli(&calls)),
			F.Pipe1(ST.Get[int](), ST.ChainFirst(kleisli(&calls))),
			ST.Gets(counter(&calls)),
			F.Pipe1(ST.Get[int](), ST.Bind(setter(&calls), kleisli(&calls))),
			F.Pipe1(ST.Get[int](), ST.Let[int](setter(&calls), counter(&calls))),
		}
		assert.Equal(t, 0, calls)
		for i, m := range ms {
			before := calls
			assert.Equal(t, pair.MakePair(7, 7), m(7))
			assert.Positive(t, calls-before, "computation %d", i)
		}
	})

	t.Run("effects run once per execution", func(t *testing.T) {
		calls := 0
		m := F.Pipe2(ST.Get[int](), ST.Map[int](counter(&calls)), ST.Chain(kleisli(&calls)))
		for i := range 3 {
			assert.Equal(t, pair.MakePair(i, i), m(i))
			assert.Equal(t, 2*(i+1), calls)
		}
	})

	t.Run("ap and modify do not run at construction", func(t *testing.T) {
		calls := 0
		m := ST.MonadAp(ST.Of[int](func(v F.Void) F.Void { calls++; return v }), ST.Modify(counter(&calls)))
		ma := F.Pipe1(ST.Of[int](counter(&calls)), ST.Ap[int](ST.Gets(counter(&calls))))
		assert.Equal(t, 0, calls)
		assert.Equal(t, pair.MakePair(3, F.VOID), m(3))
		assert.Equal(t, 2, calls)
		assert.Equal(t, pair.MakePair(3, 3), ma(3))
		assert.Equal(t, 4, calls)
	})
}

type bindAcc struct {
	X int
	Y string
}

func TestBindLet_Integration(t *testing.T) {
	setX := func(x int) func(bindAcc) bindAcc { return func(a bindAcc) bindAcc { a.X = x; return a } }
	setY := func(y string) func(bindAcc) bindAcc { return func(a bindAcc) bindAcc { a.Y = y; return a } }
	eqAcc := EQ.FromStrictEquals[bindAcc]()
	assertSame := func(t *testing.T, l, r ST.State[int, bindAcc]) {
		t.Helper()
		for _, s := range sampleStates {
			assert.True(t, ST.Eq(eqInt, eqAcc)(s).Equals(l, r))
		}
	}

	t.Run("bind matches manual chain", func(t *testing.T) {
		f := func(a bindAcc) ST.State[int, int] {
			return F.Pipe1(ST.Modify(N.Add(a.X)), ST.Chain(F.Constant1[F.Void](ST.Get[int]())))
		}
		start := ST.Of[int](bindAcc{X: 2})
		manual := ST.MonadChain(start, func(a bindAcc) ST.State[int, bindAcc] {
			return ST.MonadMap(f(a), func(x int) bindAcc { return setX(x)(a) })
		})
		assertSame(t, F.Pipe1(start, ST.Bind(setX, f)), manual)
	})

	t.Run("let matches manual map", func(t *testing.T) {
		start := ST.Gets(func(s int) bindAcc { return bindAcc{X: s} })
		f := func(a bindAcc) string { return strconv.Itoa(a.X * 2) }
		manual := ST.MonadMap(start, func(a bindAcc) bindAcc { return setY(f(a))(a) })
		assertSame(t, F.Pipe1(start, ST.Let[int](setY, f)), manual)
		assertSame(t, F.Pipe1(start, ST.LetTo[int](setY, "c")), ST.MonadMap(start, setY("c")))
	})

	t.Run("aps matches bind with constant computation", func(t *testing.T) {
		start := ST.Do[int](bindAcc{Y: "y"})
		fa := F.Pipe1(ST.Modify(N.Mul(2)), ST.Chain(F.Constant1[F.Void](ST.Get[int]())))
		assertSame(t, F.Pipe1(start, ST.ApS(setX, fa)), F.Pipe1(start, ST.Bind(setX, F.Constant1[bindAcc](fa))))
	})

	t.Run("bindto matches map", func(t *testing.T) {
		toAcc := func(x int) bindAcc { return bindAcc{X: x} }
		assertSame(t, F.Pipe1(ST.Get[int](), ST.BindTo[int](toAcc)), ST.Gets(toAcc))
	})
}
