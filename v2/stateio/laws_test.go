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

package stateio_test

import (
	"strconv"
	"sync"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/pair"
	SIO "github.com/IBM/fp-go/v2/stateio"
	SIOT "github.com/IBM/fp-go/v2/stateio/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

var (
	sampleStates = []int{-7, 0, 1, 42}
	eqInt        = EQ.FromStrictEquals[int]()
	eqString     = EQ.FromStrictEquals[string]()
)

// assertSameAt checks that two StateIO computations agree on every sample state.
func assertSameAt[A any](t *testing.T, eqa EQ.Eq[A], l, r SIO.StateIO[int, A]) {
	t.Helper()
	for _, s := range sampleStates {
		assert.True(t, SIOT.Eq(eqInt, eqa, s).Equals(l, r), "state %d: %v != %v", s, l(s)(), r(s)())
	}
}

// get returns the current state as value.
func get() SIO.StateIO[int, int] {
	return func(s int) io.IO[pair.Pair[int, int]] {
		return io.Of(pair.Of(s))
	}
}

// modify updates the state with f.
func modify(f func(int) int) SIO.StateIO[int, F.Void] {
	return func(s int) io.IO[pair.Pair[int, F.Void]] {
		return io.Of(pair.MakePair(f(s), F.VOID))
	}
}

// record lifts an IO effect that appends marker to log and returns value.
func record[A any](log *[]string, marker string, value A) SIO.StateIO[int, A] {
	return SIO.FromIO[int](func() A {
		recordEffect(log, marker)
		return value
	})
}

func TestMonadLaws_Success(t *testing.T) {
	ab := strconv.Itoa
	bc := func(s string) bool { return len(s) > 1 }
	for _, s := range sampleStates {
		laws := SIOT.AssertLaws(t, eqInt, eqInt, eqString, EQ.FromStrictEquals[bool](), ab, bc, s)
		for i := range 5 {
			assert.True(t, laws(i*s-3))
		}
	}
}

func TestDerivedLaws_Success(t *testing.T) {
	m := F.Pipe1(modify(N.Mul(3)), SIO.Chain(F.Constant1[F.Void](get())))

	t.Run("map equals chain of of", func(t *testing.T) {
		expected := SIO.MonadChain(m, F.Flow2(strconv.Itoa, SIO.Of[int, string]))
		assertSameAt(t, eqString, SIO.MonadMap(m, strconv.Itoa), expected)
		assertSameAt(t, eqString, F.Pipe1(m, SIO.Map[int](strconv.Itoa)), expected)
	})

	t.Run("monad chain equals chain", func(t *testing.T) {
		f := func(a int) SIO.StateIO[int, int] {
			return F.Pipe1(modify(N.Add(a)), SIO.Map[int](F.Constant1[F.Void](a*2)))
		}
		assertSameAt(t, eqInt, SIO.MonadChain(m, f), F.Pipe1(m, SIO.Chain(f)))
	})

	t.Run("ap consistent with chain", func(t *testing.T) {
		fab := SIO.MonadMap(get(), N.Add[int])
		fa := F.Pipe1(modify(N.Mul(2)), SIO.Chain(F.Constant1[F.Void](get())))
		viaChain := SIO.MonadChain(fab, func(f func(int) int) SIO.StateIO[int, int] { return SIO.MonadMap(fa, f) })
		assertSameAt(t, eqInt, SIO.MonadAp(fab, fa), viaChain)
		assertSameAt(t, eqInt, F.Pipe1(fab, SIO.Ap[int](fa)), viaChain)
	})

	t.Run("flatten equals chain identity", func(t *testing.T) {
		mma := SIO.MonadMap(get(), func(s int) SIO.StateIO[int, int] { return SIO.MonadMap(get(), N.Mul(s)) })
		assertSameAt(t, eqInt, SIO.Flatten(mma), SIO.MonadChain(mma, F.Identity[SIO.StateIO[int, int]]))
	})

	t.Run("applicative monoid has identity and is associative", func(t *testing.T) {
		mon := SIO.ApplicativeMonoid[int](S.Monoid)
		a := SIO.MonadMap(get(), strconv.Itoa)
		b := F.Pipe1(modify(N.Add(1)), SIO.Map[int](F.Constant1[F.Void]("b")))
		c := SIO.MonadMap(get(), F.Flow2(N.Mul(2), strconv.Itoa))
		assertSameAt(t, eqString, mon.Concat(mon.Empty(), a), a)
		assertSameAt(t, eqString, mon.Concat(a, mon.Empty()), a)
		assertSameAt(t, eqString, mon.Concat(mon.Concat(a, b), c), mon.Concat(a, mon.Concat(b, c)))
	})
}

func TestFromIO_Success(t *testing.T) {
	t.Run("from io preserves of", func(t *testing.T) {
		assertSameAt(t, eqInt, SIO.FromIO[int](io.Of(5)), SIO.Of[int](5))
	})

	t.Run("from io preserves chain", func(t *testing.T) {
		f := F.Flow2(N.Mul(3), io.Of[int])
		ma := io.Of(4)
		assertSameAt(t, eqInt,
			SIO.FromIO[int](io.MonadChain(ma, f)),
			SIO.MonadChain(SIO.FromIO[int](ma), F.Flow2(f, SIO.FromIO[int, int])),
		)
	})

	t.Run("from io keeps the state", func(t *testing.T) {
		for _, s := range sampleStates {
			assert.Equal(t, pair.MakePair(s, "x"), SIO.FromIO[int](io.Of("x"))(s)())
		}
	})

	t.Run("from io k equals flow of from io", func(t *testing.T) {
		f := F.Flow2(strconv.Itoa, io.Of[string])
		for i := range 3 {
			assertSameAt(t, eqString, SIO.FromIOK[int](f)(i), SIO.FromIO[int](f(i)))
		}
	})
}

func TestEffectOrder_Success(t *testing.T) {
	t.Run("chain runs first then second", func(t *testing.T) {
		var log []string
		m := F.Pipe1(record(&log, "a", 1), SIO.Chain(func(a int) SIO.StateIO[int, int] { return record(&log, "b", a+1) }))
		assert.Equal(t, pair.MakePair(0, 2), m(0)())
		assert.Equal(t, []string{"a", "b"}, log)
	})

	t.Run("ap runs the function computation first", func(t *testing.T) {
		var log []string
		fab := record(&log, "f", N.Add(1))
		res := SIO.MonadAp(fab, record(&log, "a", 2))(0)()
		assert.Equal(t, pair.MakePair(0, 3), res)
		assert.Equal(t, []string{"f", "a"}, log)
		assert.Equal(t, res, F.Pipe1(fab, SIO.Ap[int](record(&log, "a", 2)))(0)())
		assert.Equal(t, []string{"f", "a", "f", "a"}, log)
	})

	t.Run("ap uses the state produced by the function computation", func(t *testing.T) {
		fab := F.Pipe1(modify(N.Mul(2)), SIO.Map[int](F.Constant1[F.Void](N.Add(100))))
		fa := F.Pipe1(modify(N.Add(3)), SIO.Chain(F.Constant1[F.Void](get())))
		assert.Equal(t, pair.MakePair(5, 105), SIO.MonadAp(fab, fa)(1)())
	})

	t.Run("applicative monoid concatenates in order", func(t *testing.T) {
		var log []string
		mon := SIO.ApplicativeMonoid[int](S.Monoid)
		assert.Equal(t, pair.MakePair(0, "xy"), mon.Concat(record(&log, "l", "x"), record(&log, "r", "y"))(0)())
		assert.Equal(t, []string{"l", "r"}, log)
	})
}

func TestLaziness_EdgeCases(t *testing.T) {
	t.Run("construction and state application do not run effects", func(t *testing.T) {
		var log []string
		k := func(a int) SIO.StateIO[int, int] { return record(&log, "k", a) }
		ms := []SIO.StateIO[int, int]{
			record(&log, "io", 7),
			SIO.MonadMap(record(&log, "io", 7), F.Identity[int]),
			F.Pipe1(record(&log, "io", 7), SIO.Map[int](F.Identity[int])),
			SIO.MonadChain(record(&log, "io", 7), k),
			F.Pipe1(record(&log, "io", 7), SIO.Chain(k)),
			SIO.MonadAp(record(&log, "io", F.Identity[int]), record(&log, "io", 7)),
			F.Pipe1(record(&log, "io", F.Identity[int]), SIO.Ap[int](record(&log, "io", 7))),
			SIO.Flatten(record(&log, "io", record(&log, "io", 7))),
			SIO.FromIOK[int](func(a int) io.IO[int] { return func() int { recordEffect(&log, "io"); return a } })(7),
		}
		ios := make([]io.IO[pair.Pair[int, int]], len(ms))
		for i, m := range ms {
			ios[i] = m(3)
		}
		assert.Empty(t, log)
		for i, run := range ios {
			before := len(log)
			assert.Equal(t, pair.MakePair(3, 7), run(), "computation %d", i)
			assert.Positive(t, len(log)-before, "computation %d", i)
		}
	})

	t.Run("effects run once per execution", func(t *testing.T) {
		var log []string
		m := F.Pipe2(
			record(&log, "a", 1),
			SIO.Map[int](N.Add(1)),
			SIO.Chain(func(a int) SIO.StateIO[int, int] { return record(&log, "b", a) }),
		)
		for i := range 3 {
			assert.Equal(t, pair.MakePair(i, 2), m(i)())
			assert.Len(t, log, 2*(i+1))
		}
	})
}

func TestWithResource_Integration(t *testing.T) {
	t.Run("create use release in order with threaded state", func(t *testing.T) {
		var log []string
		var releaseState int
		onCreate := F.Pipe1(modify(N.Add(1)), SIO.Chain(F.Constant1[F.Void](record(&log, "create", "res"))))
		onRelease := func(r string) SIO.StateIO[int, F.Void] {
			return func(s int) io.IO[pair.Pair[int, F.Void]] {
				return func() pair.Pair[int, F.Void] {
					releaseState = s
					recordEffect(&log, "release "+r)
					return pair.MakePair(s*1000, F.VOID)
				}
			}
		}
		use := func(r string) SIO.StateIO[int, int] {
			return F.Pipe1(modify(N.Mul(10)), SIO.Chain(F.Constant1[F.Void](record(&log, "use "+r, len(r)))))
		}
		m := SIO.WithResource[int](onCreate, onRelease)(use)
		assert.Empty(t, log)
		assert.Equal(t, pair.MakePair(20, 3), m(1)())
		assert.Equal(t, []string{"create", "use res", "release res"}, log)
		assert.Equal(t, 2, releaseState)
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

	t.Run("bind matches manual chain", func(t *testing.T) {
		f := func(a bindAcc) SIO.StateIO[int, int] {
			return F.Pipe1(modify(N.Add(a.X)), SIO.Chain(F.Constant1[F.Void](get())))
		}
		start := SIO.Of[int](bindAcc{X: 2})
		manual := SIO.MonadChain(start, func(a bindAcc) SIO.StateIO[int, bindAcc] {
			return SIO.MonadMap(f(a), func(x int) bindAcc { return setX(x)(a) })
		})
		assertSameAt(t, eqAcc, F.Pipe1(start, SIO.Bind(setX, f)), manual)
	})

	t.Run("let matches manual map", func(t *testing.T) {
		start := SIO.MonadMap(get(), func(s int) bindAcc { return bindAcc{X: s} })
		f := func(a bindAcc) string { return strconv.Itoa(a.X * 2) }
		assertSameAt(t, eqAcc, F.Pipe1(start, SIO.Let[int](setY, f)), SIO.MonadMap(start, func(a bindAcc) bindAcc { return setY(f(a))(a) }))
		assertSameAt(t, eqAcc, F.Pipe1(start, SIO.LetTo[int](setY, "c")), SIO.MonadMap(start, setY("c")))
	})

	t.Run("aps matches bind with constant computation", func(t *testing.T) {
		start := SIO.Do[int](bindAcc{Y: "y"})
		fa := F.Pipe1(modify(N.Mul(2)), SIO.Chain(F.Constant1[F.Void](get())))
		assertSameAt(t, eqAcc, F.Pipe1(start, SIO.ApS(setX, fa)), F.Pipe1(start, SIO.Bind(setX, F.Constant1[bindAcc](fa))))
	})

	t.Run("bindto matches map", func(t *testing.T) {
		toAcc := func(x int) bindAcc { return bindAcc{X: x} }
		assertSameAt(t, eqAcc, F.Pipe1(get(), SIO.BindTo[int](toAcc)), SIO.MonadMap(get(), toAcc))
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
