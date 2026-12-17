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

package statereaderioresult_test

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"

	RIORES "github.com/IBM/fp-go/v2/context/readerioresult"
	CRR "github.com/IBM/fp-go/v2/context/readerresult"
	SR "github.com/IBM/fp-go/v2/context/statereaderioresult"
	SRT "github.com/IBM/fp-go/v2/context/statereaderioresult/testing"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	IOR "github.com/IBM/fp-go/v2/ioresult"
	N "github.com/IBM/fp-go/v2/number"
	L "github.com/IBM/fp-go/v2/optics/lens"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/reader"
	RIO "github.com/IBM/fp-go/v2/readerio"
	R "github.com/IBM/fp-go/v2/result"
	ST "github.com/IBM/fp-go/v2/state"
	"github.com/stretchr/testify/assert"
)

type (
	srior[A any] = SR.StateReaderIOResult[int, A]
	res[A any]   = R.Result[pair.Pair[int, A]]
)

type ctxKey string

const nameKey ctxKey = "name"

var (
	sampleStates = []int{-7, 0, 1, 42}
	errBoom      = errors.New("boom")
)

func sampleContexts(t *testing.T) []context.Context {
	return []context.Context{t.Context(), context.WithValue(t.Context(), nameKey, "abc")}
}

func cancelled(t *testing.T) context.Context {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

func run[A any](m srior[A], s int, ctx context.Context) res[A] {
	return m(s)(ctx)()
}

// assertSame checks that two computations agree for all sample states and contexts.
func assertSame[A comparable](t *testing.T, l, r srior[A]) {
	t.Helper()
	for _, ctx := range sampleContexts(t) {
		for _, s := range sampleStates {
			assert.True(t, SR.FromStrictEquals[int, A]()(ctx)(s).Equals(l, r),
				"state %d: %v != %v", s, run(l, s, ctx), run(r, s, ctx))
		}
	}
}

// step records name in log when executed, increments the state and returns the state seen plus v.
func step(log *[]string, name string, v int) srior[int] {
	return func(s int) RIORES.ReaderIOResult[pair.Pair[int, int]] {
		return func(_ context.Context) IOR.IOResult[pair.Pair[int, int]] {
			return func() res[int] {
				recordEffect(log, name)
				return R.Of(pair.MakePair(s+1, s+v))
			}
		}
	}
}

// fail records name in log when executed and fails.
func fail[A any](log *[]string, name string) srior[A] {
	return func(_ int) RIORES.ReaderIOResult[pair.Pair[int, A]] {
		return func(_ context.Context) IOR.IOResult[pair.Pair[int, A]] {
			return func() res[A] {
				recordEffect(log, name)
				return R.Left[pair.Pair[int, A]](errBoom)
			}
		}
	}
}

func nameLen(ctx context.Context) int {
	n, _ := ctx.Value(nameKey).(string)
	return len(n)
}

// ctxLen adds the length of the name stored in the context to the state.
func ctxLen(a int) srior[int] {
	return func(s int) RIORES.ReaderIOResult[pair.Pair[int, int]] {
		return func(ctx context.Context) IOR.IOResult[pair.Pair[int, int]] {
			return IOR.Of(pair.MakePair(s+nameLen(ctx), a*2))
		}
	}
}

func TestMonadLaws_Success(t *testing.T) {
	eqi := EQ.FromStrictEquals[int]()
	eqs := EQ.FromStrictEquals[string]()
	eqb := EQ.FromStrictEquals[bool]()
	bc := func(s string) bool { return len(s) > 1 }
	for _, ctx := range sampleContexts(t) {
		for _, s := range sampleStates {
			laws := SRT.AssertLaws(t, eqi, eqi, eqs, eqb, strconv.Itoa, bc, s, ctx)
			for i := range 5 {
				assert.True(t, laws(i*s-3))
			}
		}
	}
}

func TestMonadLaws_Integration(t *testing.T) {
	t.Run("associativity with state and context effects", func(t *testing.T) {
		var log []string
		m := step(&log, "m", 1)
		f := F.Flow2(N.Add(1), ctxLen)
		g := func(n int) srior[string] { return SR.Map[int](strconv.Itoa)(step(&log, "g", n)) }
		assertSame(t,
			F.Pipe2(m, SR.Chain(f), SR.Chain(g)),
			F.Pipe1(m, SR.Chain(F.Flow2(f, SR.Chain(g)))),
		)
	})

	t.Run("left and right identity", func(t *testing.T) {
		assertSame(t, SR.MonadChain(SR.Of[int](3), ctxLen), ctxLen(3))
		m := F.Pipe1(SR.Of[int](3), SR.Chain(ctxLen))
		assertSame(t, SR.MonadChain(m, SR.Of[int, int]), m)
	})

	t.Run("map equals chain of of", func(t *testing.T) {
		m := F.Pipe1(SR.Of[int](3), SR.Chain(ctxLen))
		assertSame(t, SR.MonadMap(m, strconv.Itoa), SR.MonadChain(m, F.Flow2(strconv.Itoa, SR.Of[int, string])))
		assertSame(t, F.Pipe1(m, SR.Map[int](strconv.Itoa)), SR.MonadMap(m, strconv.Itoa))
	})

	t.Run("ap consistent with chain", func(t *testing.T) {
		fab := SR.MonadMap(ctxLen(1), N.Add[int])
		fa := F.Pipe1(SR.Of[int](5), SR.Chain(ctxLen))
		viaChain := SR.MonadChain(fab, F.Bind1st(SR.MonadMap[int, int, int], fa))
		assertSame(t, SR.MonadAp(fab, fa), viaChain)
		assertSame(t, F.Pipe1(fab, SR.Ap[int](fa)), viaChain)
	})

	t.Run("flatten equals chain of identity", func(t *testing.T) {
		mma := SR.MonadMap(ctxLen(2), ctxLen)
		assertSame(t, SR.Flatten(mma), SR.MonadChain(mma, F.Identity[srior[int]]))
	})
}

func TestMonadVariants_Success(t *testing.T) {
	m := F.Pipe1(SR.Of[int](4), SR.Chain(ctxLen))
	rk := F.Flow2(strconv.Itoa, R.Of[string])
	iork := F.Flow2(rk, IOR.FromResult[string])
	riork := F.Flow2(rk, RIORES.FromResult[string])
	iok := F.Flow2(strconv.Itoa, io.Of[string])

	assertSame(t, SR.MonadChainResultK(m, rk), SR.ChainResultK[int](rk)(m))
	assertSame(t, SR.MonadChainIOResultK(m, iork), SR.ChainIOResultK[int](iork)(m))
	assertSame(t, SR.MonadChainReaderIOResultK(m, riork), SR.ChainReaderIOResultK[int](riork)(m))
	assertSame(t, SR.MonadChainIOK(m, iok), SR.ChainIOK[int](iok)(m))
	assertSame(t, SR.MonadChainResultK(m, rk), SR.MonadChain(m, SR.FromResultK[int](rk)))
	assertSame(t, SR.MonadChainIOResultK(m, iork), SR.MonadChain(m, SR.FromIOResultK[int](iork)))
	assertSame(t, SR.MonadChainReaderIOResultK(m, riork), SR.MonadChain(m, SR.FromReaderIOResultK[int](riork)))
	assertSame(t, SR.MonadChainIOK(m, iok), SR.MonadChain(m, SR.FromIOK[int](iok)))
}

func TestMonadVariants_Failure(t *testing.T) {
	rk := F.Constant1[int](R.Left[int](errBoom))
	iork := F.Flow2(rk, IOR.FromResult[int])
	riork := F.Flow2(rk, RIORES.FromResult[int])
	left := R.Left[pair.Pair[int, int]](errBoom)
	for _, s := range sampleStates {
		assert.Equal(t, left, run(SR.MonadChainResultK(ctxLen(1), rk), s, t.Context()))
		assert.Equal(t, left, run(SR.MonadChainIOResultK(ctxLen(1), iork), s, t.Context()))
		assert.Equal(t, left, run(SR.MonadChainReaderIOResultK(ctxLen(1), riork), s, t.Context()))
	}
}

func TestLiftMorphisms_Success(t *testing.T) {
	t.Run("lifts preserve of", func(t *testing.T) {
		of := SR.Of[int](7)
		assertSame(t, SR.FromResult[int](R.Of(7)), of)
		assertSame(t, SR.FromIOResult[int](IOR.Of(7)), of)
		assertSame(t, SR.FromReaderIOResult[int](RIORES.Of(7)), of)
		assertSame(t, SR.FromReaderResult[int](CRR.Of(7)), of)
		assertSame(t, SR.FromIO[int](io.Of(7)), of)
		assertSame(t, SR.FromReader[int](reader.Of[context.Context](7)), of)
		assertSame(t, SR.FromReaderIO[int](RIO.Of[context.Context](7)), of)
		assertSame(t, SR.FromState(ST.Of[int](7)), of)
		assertSame(t, SR.Right[int](7), of)
	})

	t.Run("lifts preserve chain", func(t *testing.T) {
		f := func(n int) RIORES.ReaderIOResult[int] {
			return RIORES.FromReader(F.Flow2(nameLen, N.Add(n)))
		}
		m := RIORES.FromReader(nameLen)
		assertSame(t,
			SR.FromReaderIOResult[int](RIORES.MonadChain(m, f)),
			SR.MonadChain(SR.FromReaderIOResult[int](m), SR.FromReaderIOResultK[int](f)),
		)

		g := func(n int) IOR.IOResult[int] { return IOR.Of(n * 3) }
		assertSame(t,
			SR.FromIOResult[int](IOR.MonadChain(IOR.Of(2), g)),
			SR.MonadChain(SR.FromIOResult[int](IOR.Of(2)), SR.FromIOResultK[int](g)),
		)

		h := F.Flow2(N.Add(1), R.Of[int])
		assertSame(t,
			SR.FromResult[int](R.MonadChain(R.Of(2), h)),
			SR.MonadChain(SR.FromResult[int](R.Of(2)), SR.FromResultK[int](h)),
		)

		sk := func(n int) ST.State[int, int] { return ST.Gets(N.Add(n)) }
		assertSame(t,
			SR.FromState(ST.MonadChain(ST.Gets(N.Add(1)), sk)),
			SR.MonadChain(SR.FromState(ST.Gets(N.Add(1))), F.Flow2(sk, SR.FromState[int, int])),
		)
		assert.Equal(t, R.Of(pair.MakePair(6, F.VOID)), run(SR.FromState(ST.Modify(N.Mul(3))), 2, t.Context()))
	})
}

func TestLiftMorphisms_Failure(t *testing.T) {
	left := SR.Left[int, int](errBoom)
	assertSame(t, SR.FromResult[int](R.Left[int](errBoom)), left)
	assertSame(t, SR.FromIOResult[int](IOR.Left[int](errBoom)), left)
	assertSame(t, SR.FromReaderIOResult[int](RIORES.Left[int](errBoom)), left)
	assertSame(t, SR.FromReaderResult[int](CRR.Left[int](errBoom)), left)
}

func TestAsks_EdgeCases(t *testing.T) {
	t.Run("asks passes context and state", func(t *testing.T) {
		m := SR.Asks(F.Flow2(nameLen, ctxLen))
		ctx := context.WithValue(t.Context(), nameKey, "abc")
		assert.Equal(t, R.Of(pair.MakePair(13, 6)), run(m, 10, ctx))
	})

	t.Run("asks is lazy", func(t *testing.T) {
		calls := 0
		m := SR.Asks(func(ctx context.Context) srior[int] {
			countEffect(&calls)
			return ctxLen(nameLen(ctx))
		})
		assert.Equal(t, 0, calls)
		rior := m(1)
		assert.Equal(t, 0, calls)
		ior := rior(context.WithValue(t.Context(), nameKey, "ab"))
		assert.Equal(t, 1, calls)
		assert.Equal(t, R.Of(pair.MakePair(3, 4)), ior())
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
	start := SR.Do[int](person{name: "x", age: 1})

	t.Run("bind equals manual chain", func(t *testing.T) {
		f := func(p person) srior[int] { return ctxLen(p.age) }
		assertSame(t,
			F.Pipe1(start, SR.Bind(setAge, f)),
			SR.MonadChain(start, func(p person) srior[person] {
				return SR.MonadMap(f(p), F.Flip(setAge)(p))
			}),
		)
		assertSame(t, F.Pipe1(start, SR.BindL(ageLens, ctxLen)), F.Pipe1(start, SR.Bind(setAge, F.Flow2(ageLens.Get, ctxLen))))
	})

	t.Run("let equals manual map", func(t *testing.T) {
		assertSame(t,
			F.Pipe1(start, SR.Let[int](setName, func(p person) string { return strconv.Itoa(p.age) })),
			SR.Of[int](person{name: "1", age: 1}),
		)
		assertSame(t, F.Pipe1(start, SR.LetTo[int](setName, "y")), SR.Of[int](person{name: "y", age: 1}))
		assertSame(t, F.Pipe1(start, SR.LetL[int](ageLens, N.Add(4))), SR.Of[int](person{name: "x", age: 5}))
		assertSame(t, F.Pipe1(start, SR.LetToL[int](ageLens, 9)), SR.Of[int](person{name: "x", age: 9}))
	})

	t.Run("aps equals manual ap", func(t *testing.T) {
		fa := ctxLen(3)
		manual := SR.MonadAp(SR.MonadMap(start, F.Flip(setAge)), fa)
		assertSame(t, F.Pipe1(start, SR.ApS(setAge, fa)), manual)
		assertSame(t, F.Pipe1(start, SR.ApSL(ageLens, fa)), manual)
	})

	t.Run("bindTo wraps value", func(t *testing.T) {
		mk := func(n int) person { return person{age: n} }
		assertSame(t, F.Pipe1(ctxLen(2), SR.BindTo[int](mk)), SR.MonadMap(ctxLen(2), mk))
	})
}

func TestDoNotation_Failure(t *testing.T) {
	setAge := func(a int) func(person) person { return func(p person) person { p.age = a; return p } }
	var log []string
	m := F.Pipe2(
		SR.Do[int](person{}),
		SR.Bind(setAge, F.Constant1[person](fail[int](&log, "bind"))),
		SR.ApS(setAge, step(&log, "aps", 0)),
	)
	assert.Equal(t, R.Left[pair.Pair[int, person]](errBoom), run(m, 0, t.Context()))
	assert.Equal(t, []string{"bind"}, log)
}

func TestEq_EdgeCases(t *testing.T) {
	ctx := context.WithValue(t.Context(), nameKey, "a")
	eqAt := SR.FromStrictEquals[int, int]()(ctx)
	assert.True(t, eqAt(1).Equals(SR.Of[int](1), SR.Of[int](1)))
	assert.False(t, eqAt(1).Equals(SR.Of[int](1), SR.Of[int](2)))
	assert.False(t, eqAt(1).Equals(SR.Of[int](2), ctxLen(1)))
	assert.False(t, eqAt(1).Equals(SR.Of[int](1), SR.Left[int, int](errBoom)))
	assert.True(t, eqAt(1).Equals(SR.Left[int, int](errBoom), SR.Left[int, int](errBoom)))
	eqr := RIORES.Eq(R.Eq(pair.Eq(EQ.FromStrictEquals[int](), EQ.FromStrictEquals[int]())))(ctx)
	assert.True(t, SR.Eq(eqr)(4).Equals(ctxLen(1), SR.FromState(ST.Of[int](2))) == false)
	assert.True(t, SR.Eq(eqr)(4).Equals(ctxLen(1), ctxLen(1)))
}

func TestFilterOrElse_Success(t *testing.T) {
	onFalse := func(n int) error { return errors.New(strconv.Itoa(n)) }
	filter := SR.FilterOrElse[int](N.MoreThan(0), onFalse)
	assert.Equal(t, R.Of(pair.MakePair(3, 5)), run(filter(SR.FromState(func(s int) pair.Pair[int, int] { return pair.MakePair(s+1, 5) })), 2, t.Context()))
	assert.Equal(t, R.Left[pair.Pair[int, int]](onFalse(-1)), run(filter(SR.Of[int](-1)), 0, t.Context()))
	assert.Equal(t, R.Left[pair.Pair[int, int]](errBoom), run(filter(SR.Left[int, int](errBoom)), 0, t.Context()))
}

func TestTypeClasses_Success(t *testing.T) {
	m := ctxLen(3)
	assertSame(t, SR.Pointed[int, int]().Of(2), SR.Of[int](2))
	assertSame(t, SR.Functor[int, int, string]().Map(strconv.Itoa)(m), SR.Map[int](strconv.Itoa)(m))
	ap := SR.Applicative[int, int, string]()
	assertSame(t, ap.Of(2), SR.Of[int](2))
	assertSame(t, ap.Map(strconv.Itoa)(m), SR.Map[int](strconv.Itoa)(m))
	assertSame(t, ap.Ap(m)(SR.Of[int](strconv.Itoa)), SR.Map[int](strconv.Itoa)(m))
	mo := SR.Monad[int, int, string]()
	assertSame(t, mo.Of(2), SR.Of[int](2))
	assertSame(t, mo.Map(strconv.Itoa)(m), SR.Map[int](strconv.Itoa)(m))
	assertSame(t, mo.Ap(m)(SR.Of[int](strconv.Itoa)), SR.Map[int](strconv.Itoa)(m))
	assertSame(t, mo.Chain(F.Flow2(strconv.Itoa, SR.Of[int, string]))(m), SR.Map[int](strconv.Itoa)(m))
}

func TestLaziness_EdgeCases(t *testing.T) {
	t.Run("construction runs no effects", func(t *testing.T) {
		var log []string
		_ = F.Pipe5(
			step(&log, "a", 0),
			SR.Chain(func(n int) srior[int] { return step(&log, "b", n) }),
			SR.Map[int](N.Add(1)),
			SR.ChainIOK[int](func(n int) io.IO[int] {
				return func() int { recordEffect(&log, "io"); return n }
			}),
			SR.Map[int](N.Add[int]),
			SR.Ap[int](step(&log, "c", 0)),
		)
		_ = SR.Ap[int](step(&log, "fa", 0))(SR.MonadMap(step(&log, "fab", 0), N.Add[int]))(0)(t.Context())
		assert.Empty(t, log)
	})

	t.Run("effects run once in order and state is threaded", func(t *testing.T) {
		var log []string
		m := F.Pipe2(
			step(&log, "a", 10),
			SR.Chain(func(n int) srior[int] { return step(&log, "b", n) }),
			SR.ChainIOK[int](func(n int) io.IO[int] {
				return func() int { recordEffect(&log, "io"); return n }
			}),
		)
		assert.Equal(t, R.Of(pair.MakePair(2, 11)), run(m, 0, t.Context()))
		assert.Equal(t, []string{"a", "b", "io"}, log)
	})

	t.Run("ap runs function then value", func(t *testing.T) {
		var log []string
		m := SR.MonadAp(SR.MonadMap(step(&log, "fab", 0), N.Add[int]), step(&log, "fa", 100))
		assert.Equal(t, R.Of(pair.MakePair(2, 101)), run(m, 0, t.Context()))
		assert.Equal(t, []string{"fab", "fa"}, log)
	})

	t.Run("short-circuit on error", func(t *testing.T) {
		var log []string
		m := F.Pipe2(
			fail[int](&log, "fail"),
			SR.Chain(func(n int) srior[int] { return step(&log, "chain", n) }),
			SR.ChainIOK[int](func(n int) io.IO[int] {
				return func() int { recordEffect(&log, "io"); return n }
			}),
		)
		assert.Equal(t, R.Left[pair.Pair[int, int]](errBoom), run(m, 0, t.Context()))
		assert.Equal(t, []string{"fail"}, log)

		log = nil
		ap := SR.MonadAp(fail[func(int) int](&log, "fab"), step(&log, "fa", 0))
		assert.Equal(t, R.Left[pair.Pair[int, int]](errBoom), run(ap, 0, t.Context()))
		assert.Equal(t, []string{"fab"}, log)
	})
}

func TestCancellation_EdgeCases(t *testing.T) {
	left := R.Left[pair.Pair[int, int]](context.Canceled)

	t.Run("lifts and map do not check cancellation", func(t *testing.T) {
		ctx := cancelled(t)
		assert.Equal(t, R.Of(pair.MakePair(0, 1)), run(SR.Of[int](1), 0, ctx))
		assert.Equal(t, R.Of(pair.MakePair(0, 2)), run(SR.MonadMap(SR.Of[int](1), N.Mul(2)), 0, ctx))
		assert.Equal(t, R.Of(pair.MakePair(0, 1)), run(SR.FromIO[int](io.Of(1)), 0, ctx))
		assert.Equal(t, R.Of(pair.MakePair(0, 1)), run(SR.Let[int](F.Constant1[int](F.Identity[int]), F.Identity[int])(SR.Of[int](1)), 0, ctx))
		assert.Equal(t, R.Of(pair.MakePair(0, 1)), run(SR.MapLeft[int, int](F.Identity[error])(SR.Of[int](1)), 0, ctx))
	})

	t.Run("chain based operators stop before the continuation", func(t *testing.T) {
		var log []string
		k := func(n int) srior[int] { return step(&log, "k", n) }
		ctx := cancelled(t)
		assert.Equal(t, left, run(SR.MonadChain(step(&log, "m", 0), k), 0, ctx))
		assert.Equal(t, left, run(SR.Chain(k)(step(&log, "m", 0)), 0, ctx))
		assert.Equal(t, left, run(SR.Flatten(SR.MonadMap(step(&log, "m", 0), k)), 0, ctx))
		assert.Equal(t, left, run(SR.MonadAp(SR.Of[int](N.Add(1)), step(&log, "fa", 0)), 0, ctx))
		assert.Equal(t, left, run(SR.Ap[int](step(&log, "fa", 0))(SR.Of[int](N.Add(1))), 0, ctx))
		assert.Equal(t, left, run(SR.Bind(F.Constant1[int](F.Identity[int]), k)(SR.Of[int](0)), 0, ctx))
		assert.Equal(t, left, run(SR.ApS(F.Constant1[int](F.Identity[int]), step(&log, "fa", 0))(SR.Of[int](0)), 0, ctx))
		assert.Equal(t, left, run(SR.ChainIOK[int](F.Flow2(N.Add(1), io.Of[int]))(SR.Of[int](0)), 0, ctx))
		assert.Equal(t, left, run(SR.ChainResultK[int](F.Flow2(N.Add(1), R.Of[int]))(SR.Of[int](0)), 0, ctx))
		assert.Equal(t, []string{"m", "m", "m"}, log)
	})

	t.Run("error handlers stop before the handler", func(t *testing.T) {
		var log []string
		h := func(error) srior[int] { return step(&log, "h", 0) }
		ctx := cancelled(t)
		failing := SR.Left[int, int](errBoom)
		assert.Equal(t, left, run(SR.MonadChainLeft(failing, h), 0, ctx))
		assert.Equal(t, left, run(SR.ChainLeft(h)(failing), 0, ctx))
		assert.Equal(t, left, run(SR.OrElse(h)(failing), 0, ctx))
		// the tap keeps the original error but the handler is not executed
		assert.Equal(t, R.Left[pair.Pair[int, int]](errBoom), run(SR.MonadChainFirstLeft(failing, h), 0, ctx))
		assert.Equal(t, R.Left[pair.Pair[int, int]](errBoom), run(SR.ChainFirstLeft[int](h)(failing), 0, ctx))
		assert.Empty(t, log)
	})

	t.Run("cancellation cause is reported", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(t.Context())
		cancel(errBoom)
		m := SR.Chain(ctxLen)(SR.Of[int](1))
		assert.Equal(t, R.Left[pair.Pair[int, int]](errBoom), run(m, 0, ctx))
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
