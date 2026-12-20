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

package statereaderioeither_test

import (
	"errors"
	"strconv"
	"sync"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	N "github.com/IBM/fp-go/v2/number"
	L "github.com/IBM/fp-go/v2/optics/lens"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/reader"
	RE "github.com/IBM/fp-go/v2/readereither"
	RIO "github.com/IBM/fp-go/v2/readerio"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
	ST "github.com/IBM/fp-go/v2/state"
	SR "github.com/IBM/fp-go/v2/statereaderioeither"
	SRT "github.com/IBM/fp-go/v2/statereaderioeither/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

type (
	srioe[A any]  = SR.StateReaderIOEither[int, string, error, A]
	result[A any] = E.Either[error, pair.Pair[int, A]]
)

var (
	sampleStates = []int{-7, 0, 1, 42}
	sampleEnvs   = []string{"", "env"}
	errBoom      = errors.New("boom")
)

// run executes a computation with the given state and environment.
func run[A any](m srioe[A], s int, r string) result[A] {
	return m(s)(r)()
}

// assertSame checks that two computations agree for all sample states and environments.
func assertSame[A comparable](t *testing.T, l, r srioe[A]) {
	t.Helper()
	for _, env := range sampleEnvs {
		for _, s := range sampleStates {
			assert.True(t, SR.FromStrictEquals[int, string, error, A]()(env)(s).Equals(l, r),
				"state %d env %q: %v != %v", s, env, run(l, s, env), run(r, s, env))
		}
	}
}

// step records name in log when executed, increments the state and returns the state seen plus v.
func step(log *[]string, name string, v int) srioe[int] {
	return func(s int) RIOE.ReaderIOEither[string, error, pair.Pair[int, int]] {
		return func(_ string) IOE.IOEither[error, pair.Pair[int, int]] {
			return func() result[int] {
				recordEffect(log, name)
				return E.Right[error](pair.MakePair(s+1, s+v))
			}
		}
	}
}

// fail records name in log when executed and fails.
func fail[A any](log *[]string, name string) srioe[A] {
	return func(_ int) RIOE.ReaderIOEither[string, error, pair.Pair[int, A]] {
		return func(_ string) IOE.IOEither[error, pair.Pair[int, A]] {
			return func() result[A] {
				recordEffect(log, name)
				return E.Left[pair.Pair[int, A]](errBoom)
			}
		}
	}
}

// envLen reads the length of the environment and adds it to the state.
func envLen(a int) srioe[int] {
	return func(s int) RIOE.ReaderIOEither[string, error, pair.Pair[int, int]] {
		return func(r string) IOE.IOEither[error, pair.Pair[int, int]] {
			return IOE.Of[error](pair.MakePair(s+len(r), a*2))
		}
	}
}

func TestMonadLaws_Success(t *testing.T) {
	eqi := EQ.FromStrictEquals[int]()
	eqs := EQ.FromStrictEquals[string]()
	eqb := EQ.FromStrictEquals[bool]()
	eqe := EQ.FromStrictEquals[error]()
	bc := func(s string) bool { return len(s) > 1 }
	for _, env := range sampleEnvs {
		for _, s := range sampleStates {
			laws := SRT.AssertLaws(t, eqi, eqe, eqi, eqs, eqb, strconv.Itoa, bc, s, env)
			for i := range 5 {
				assert.True(t, laws(i*s-3))
			}
		}
	}
}

func TestMonadLaws_Integration(t *testing.T) {
	t.Run("associativity with state and environment effects", func(t *testing.T) {
		var log []string
		m := step(&log, "m", 1)
		f := F.Flow2(N.Add(1), envLen)
		g := func(n int) srioe[string] { return SR.Map[int, string, error](strconv.Itoa)(step(&log, "g", n)) }
		assertSame(t,
			F.Pipe2(m, SR.Chain(f), SR.Chain(g)),
			F.Pipe1(m, SR.Chain(F.Flow2(f, SR.Chain(g)))),
		)
	})

	t.Run("left and right identity", func(t *testing.T) {
		assertSame(t, SR.MonadChain(SR.Of[int, string, error](3), envLen), envLen(3))
		m := F.Pipe1(SR.Of[int, string, error](3), SR.Chain(envLen))
		assertSame(t, SR.MonadChain(m, SR.Of[int, string, error, int]), m)
	})

	t.Run("map equals chain of of", func(t *testing.T) {
		m := F.Pipe1(SR.Of[int, string, error](3), SR.Chain(envLen))
		assertSame(t, SR.MonadMap(m, strconv.Itoa), SR.MonadChain(m, F.Flow2(strconv.Itoa, SR.Of[int, string, error, string])))
		assertSame(t, F.Pipe1(m, SR.Map[int, string, error](strconv.Itoa)), SR.MonadMap(m, strconv.Itoa))
	})

	t.Run("ap consistent with chain", func(t *testing.T) {
		fab := SR.MonadMap(envLen(1), N.Add[int])
		fa := F.Pipe1(SR.Of[int, string, error](5), SR.Chain(envLen))
		viaChain := SR.MonadChain(fab, F.Bind1st(SR.MonadMap[int, string, error, int, int], fa))
		assertSame(t, SR.MonadAp(fab, fa), viaChain)
		assertSame(t, F.Pipe1(fab, SR.Ap[int](fa)), viaChain)
	})

	t.Run("flatten equals chain of identity", func(t *testing.T) {
		mma := SR.MonadMap(envLen(2), envLen)
		assertSame(t, SR.Flatten(mma), SR.MonadChain(mma, F.Identity[srioe[int]]))
	})
}

func TestMonadVariants_Success(t *testing.T) {
	m := F.Pipe1(SR.Of[int, string, error](4), SR.Chain(envLen))
	ek := func(n int) E.Either[error, string] { return E.Right[error](strconv.Itoa(n)) }
	iek := F.Flow2(ek, IOE.FromEither[error, string])
	riek := func(n int) RIOE.ReaderIOEither[string, error, string] {
		return RIOE.Asks[error](S.Format[string]("%s-" + strconv.Itoa(n)))
	}
	iok := F.Flow2(strconv.Itoa, io.Of[string])

	assertSame(t, SR.MonadChainEitherK(m, ek), SR.ChainEitherK[int, string](ek)(m))
	assertSame(t, SR.MonadChainIOEitherK(m, iek), SR.ChainIOEitherK[int, string](iek)(m))
	assertSame(t, SR.MonadChainReaderIOEitherK(m, riek), SR.ChainReaderIOEitherK[int](riek)(m))
	assertSame(t, SR.MonadChainIOK(m, iok), SR.ChainIOK[int, string, error](iok)(m))
	assertSame(t, SR.MonadChainEitherK(m, ek), SR.MonadChain(m, F.Flow2(ek, SR.FromEither[int, string, error, string])))
	assertSame(t, SR.MonadChainReaderIOEitherK(m, riek), SR.MonadChain(m, F.Flow2(riek, SR.FromReaderIOEither[int, string, error, string])))
}

func TestMonadVariants_Failure(t *testing.T) {
	ek := func(n int) E.Either[error, int] { return E.Left[int](errBoom) }
	iek := F.Flow2(ek, IOE.FromEither[error, int])
	riek := F.Flow2(ek, RIOE.FromEither[string, error, int])
	for _, s := range sampleStates {
		assert.Equal(t, E.Left[pair.Pair[int, int]](errBoom), run(SR.MonadChainEitherK(envLen(1), ek), s, "x"))
		assert.Equal(t, E.Left[pair.Pair[int, int]](errBoom), run(SR.MonadChainIOEitherK(envLen(1), iek), s, "x"))
		assert.Equal(t, E.Left[pair.Pair[int, int]](errBoom), run(SR.MonadChainReaderIOEitherK(envLen(1), riek), s, "x"))
	}
}

func TestLiftMorphisms_Success(t *testing.T) {
	t.Run("lifts preserve of", func(t *testing.T) {
		of := SR.Of[int, string, error](7)
		assertSame(t, SR.FromEither[int, string](E.Of[error](7)), of)
		assertSame(t, SR.FromIOEither[int, string](IOE.Of[error](7)), of)
		assertSame(t, SR.FromReaderIOEither[int](RIOE.Of[string, error](7)), of)
		assertSame(t, SR.FromReaderEither[int](RE.Of[string, error](7)), of)
		assertSame(t, SR.FromIO[int, string, error](io.Of(7)), of)
		assertSame(t, SR.FromReader[int, error](reader.Of[string](7)), of)
		assertSame(t, SR.FromReaderIO[int, error](RIO.Of[string](7)), of)
		assertSame(t, SR.FromState[string, error](ST.Of[int](7)), of)
		assertSame(t, SR.Right[int, string, error](7), of)
	})

	t.Run("lifts preserve chain", func(t *testing.T) {
		f := func(n int) RIOE.ReaderIOEither[string, error, int] {
			return RIOE.Asks[error](F.Flow2(S.Size, N.Add(n)))
		}
		m := RIOE.Asks[error](S.Size)
		assertSame(t,
			SR.FromReaderIOEither[int](RIOE.MonadChain(m, f)),
			SR.MonadChain(SR.FromReaderIOEither[int](m), F.Flow2(f, SR.FromReaderIOEither[int, string, error, int])),
		)

		g := func(n int) IOE.IOEither[error, int] { return IOE.Of[error](n * 3) }
		assertSame(t,
			SR.FromIOEither[int, string](IOE.MonadChain(IOE.Of[error](2), g)),
			SR.MonadChain(SR.FromIOEither[int, string](IOE.Of[error](2)), SR.FromIOEitherK[int, string](g)),
		)

		h := func(n int) E.Either[error, int] { return E.Right[error](n + 1) }
		assertSame(t,
			SR.FromEither[int, string](E.MonadChain(E.Of[error](2), h)),
			SR.MonadChain(SR.FromEither[int, string](E.Of[error](2)), SR.FromEitherK[int, string](h)),
		)

		sk := func(n int) ST.State[int, int] { return ST.Gets(N.Add(n)) }
		sm := ST.Modify(N.Mul(3))
		assertSame(t,
			SR.FromState[string, error](ST.MonadChain(ST.Gets(N.Add(1)), sk)),
			SR.MonadChain(SR.FromState[string, error](ST.Gets(N.Add(1))), F.Flow2(sk, SR.FromState[string, error, int, int])),
		)
		assert.Equal(t, E.Right[error](pair.MakePair(6, F.VOID)), run(SR.FromState[string, error](sm), 2, ""))
	})
}

func TestLiftMorphisms_Failure(t *testing.T) {
	left := SR.Left[int, string, int](errBoom)
	assertSame(t, SR.FromEither[int, string](E.Left[int](errBoom)), left)
	assertSame(t, SR.FromIOEither[int, string](IOE.Left[int](errBoom)), left)
	assertSame(t, SR.FromReaderIOEither[int](RIOE.Left[string, int](errBoom)), left)
	assertSame(t, SR.FromReaderEither[int](RE.Left[string, int](errBoom)), left)
}

func TestLocalAsks_Success(t *testing.T) {
	t.Run("local transforms the environment", func(t *testing.T) {
		m := SR.Local[int, error, int, int](S.Format[string]("%s!!"))(envLen(1))
		assert.Equal(t, E.Right[error](pair.MakePair(5, 2)), run(m, 0, "abc"))
	})

	t.Run("asks passes environment and state", func(t *testing.T) {
		m := SR.Asks(F.Flow2(S.Size, envLen))
		assert.Equal(t, E.Right[error](pair.MakePair(13, 6)), run(m, 10, "abc"))
	})

	t.Run("asks is lazy", func(t *testing.T) {
		calls := 0
		m := SR.Asks(func(r string) srioe[int] {
			countEffect(&calls)
			return envLen(len(r))
		})
		assert.Equal(t, 0, calls)
		rioe := m(1)
		assert.Equal(t, 0, calls)
		ioe := rioe("ab")
		assert.Equal(t, 1, calls)
		assert.Equal(t, E.Right[error](pair.MakePair(3, 4)), ioe())
	})
}

type person struct {
	name string
	age  int
}

func TestDoNotation_Success(t *testing.T) {
	setName := func(n string) func(person) person { return func(p person) person { p.name = n; return p } }
	setAge := func(a int) func(person) person { return func(p person) person { p.age = a; return p } }
	ageLens := L.MakeLens(func(p person) int { return p.age }, func(p person, a int) person { p.age = a; return p })
	start := SR.Do[int, string, error](person{name: "x", age: 1})

	t.Run("bind equals manual chain", func(t *testing.T) {
		f := func(p person) srioe[int] { return envLen(p.age) }
		assertSame(t,
			F.Pipe1(start, SR.Bind(setAge, f)),
			SR.MonadChain(start, func(p person) srioe[person] {
				return SR.MonadMap(f(p), F.Flip(setAge)(p))
			}),
		)
		assertSame(t, F.Pipe1(start, SR.BindL(ageLens, envLen)), F.Pipe1(start, SR.Bind(setAge, F.Flow2(ageLens.Get, envLen))))
	})

	t.Run("let equals manual map", func(t *testing.T) {
		assertSame(t,
			F.Pipe1(start, SR.Let[int, string, error](setName, func(p person) string { return strconv.Itoa(p.age) })),
			SR.Of[int, string, error](person{name: "1", age: 1}),
		)
		assertSame(t, F.Pipe1(start, SR.LetTo[int, string, error](setName, "y")), SR.Of[int, string, error](person{name: "y", age: 1}))
		assertSame(t, F.Pipe1(start, SR.LetL[int, string, error](ageLens, N.Add(4))), SR.Of[int, string, error](person{name: "x", age: 5}))
		assertSame(t, F.Pipe1(start, SR.LetToL[int, string, error](ageLens, 9)), SR.Of[int, string, error](person{name: "x", age: 9}))
	})

	t.Run("aps equals manual ap", func(t *testing.T) {
		fa := envLen(3)
		manual := SR.MonadAp(SR.MonadMap(start, F.Flip(setAge)), fa)
		assertSame(t, F.Pipe1(start, SR.ApS(setAge, fa)), manual)
		assertSame(t, F.Pipe1(start, SR.ApSL(ageLens, fa)), manual)
	})

	t.Run("bindTo wraps value", func(t *testing.T) {
		assertSame(t,
			F.Pipe1(envLen(2), SR.BindTo[int, string, error](func(n int) person { return person{age: n} })),
			SR.MonadMap(envLen(2), func(n int) person { return person{age: n} }),
		)
	})
}

func TestDoNotation_Failure(t *testing.T) {
	setAge := func(a int) func(person) person { return func(p person) person { p.age = a; return p } }
	var log []string
	m := F.Pipe2(
		SR.Do[int, string, error](person{}),
		SR.Bind(setAge, F.Constant1[person](fail[int](&log, "bind"))),
		SR.ApS(setAge, step(&log, "aps", 0)),
	)
	assert.Equal(t, E.Left[pair.Pair[int, person]](errBoom), run(m, 0, ""))
	assert.Equal(t, []string{"bind"}, log)
}

func TestEq_EdgeCases(t *testing.T) {
	eqAt := SR.FromStrictEquals[int, string, error, int]()("")
	assert.True(t, eqAt(1).Equals(SR.Of[int, string, error](1), SR.Of[int, string, error](1)))
	assert.False(t, eqAt(1).Equals(SR.Of[int, string, error](1), SR.Of[int, string, error](2)))
	assert.False(t, eqAt(1).Equals(SR.Of[int, string, error](1), envLen(1)))
	assert.False(t, eqAt(1).Equals(SR.Of[int, string, error](1), SR.Left[int, string, int](errBoom)))
	assert.True(t, eqAt(1).Equals(SR.Left[int, string, int](errBoom), SR.Left[int, string, int](errBoom)))
	// same value but different state
	assert.False(t, eqAt(0).Equals(envLen(1), SR.Local[int, error, int, int](S.Format[string]("%s!"))(envLen(1))))
}

func TestLaziness_EdgeCases(t *testing.T) {
	t.Run("construction runs no effects", func(t *testing.T) {
		var log []string
		_ = F.Pipe5(
			step(&log, "a", 0),
			SR.Chain(func(n int) srioe[int] { return step(&log, "b", n) }),
			SR.Map[int, string, error](N.Add(1)),
			SR.ChainIOK[int, string, error](func(n int) io.IO[int] {
				return func() int { recordEffect(&log, "io"); return n }
			}),
			SR.Map[int, string, error](N.Add[int]),
			SR.Ap[int](step(&log, "c", 0)),
		)
		_ = SR.Ap[int](step(&log, "fa", 0))(SR.MonadMap(step(&log, "fab", 0), N.Add[int]))(0)("")
		assert.Empty(t, log)
	})

	t.Run("effects run once in order and state is threaded", func(t *testing.T) {
		var log []string
		m := F.Pipe2(
			step(&log, "a", 10),
			SR.Chain(func(n int) srioe[int] { return step(&log, "b", n) }),
			SR.ChainIOK[int, string, error](func(n int) io.IO[int] {
				return func() int { recordEffect(&log, "io"); return n }
			}),
		)
		assert.Equal(t, E.Right[error](pair.MakePair(2, 11)), run(m, 0, ""))
		assert.Equal(t, []string{"a", "b", "io"}, log)
	})

	t.Run("ap runs function then value", func(t *testing.T) {
		var log []string
		m := SR.MonadAp(SR.MonadMap(step(&log, "fab", 0), N.Add[int]), step(&log, "fa", 100))
		assert.Equal(t, E.Right[error](pair.MakePair(2, 101)), run(m, 0, ""))
		assert.Equal(t, []string{"fab", "fa"}, log)
	})

	t.Run("short-circuit on left", func(t *testing.T) {
		var log []string
		m := F.Pipe2(
			fail[int](&log, "fail"),
			SR.Chain(func(n int) srioe[int] { return step(&log, "chain", n) }),
			SR.ChainIOK[int, string, error](func(n int) io.IO[int] {
				return func() int { recordEffect(&log, "io"); return n }
			}),
		)
		assert.Equal(t, E.Left[pair.Pair[int, int]](errBoom), run(m, 0, ""))
		assert.Equal(t, []string{"fail"}, log)

		log = nil
		ap := SR.MonadAp(fail[func(int) int](&log, "fab"), step(&log, "fa", 0))
		assert.Equal(t, E.Left[pair.Pair[int, int]](errBoom), run(ap, 0, ""))
		assert.Equal(t, []string{"fab"}, log)
	})

	t.Run("with resource releases exactly once after use", func(t *testing.T) {
		var log []string
		use := func(n int) srioe[int] { return step(&log, "use", n) }
		release := func(n int) srioe[int] { return step(&log, "release", n) }
		m := SR.WithResource[int](step(&log, "create", 0), release)
		assert.Empty(t, log)
		r := m(use)
		assert.Empty(t, log)
		// the state change of release is not part of the result, the state after use is returned
		assert.Equal(t, E.Right[error](pair.MakePair(2, 1)), run(r, 0, ""))
		assert.Equal(t, []string{"create", "use", "release"}, log)

		log = nil
		failing := m(F.Constant1[int](fail[int](&log, "use")))
		assert.Equal(t, E.Left[pair.Pair[int, int]](errBoom), run(failing, 0, ""))
		assert.Equal(t, []string{"create", "use", "release"}, log)

		log = nil
		noCreate := SR.WithResource[int](fail[int](&log, "create"), release)(use)
		assert.Equal(t, E.Left[pair.Pair[int, int]](errBoom), run(noCreate, 0, ""))
		assert.Equal(t, []string{"create"}, log)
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
