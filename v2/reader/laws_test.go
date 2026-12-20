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

package reader_test

import (
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	RD "github.com/IBM/fp-go/v2/reader"
	G "github.com/IBM/fp-go/v2/reader/generic"
	RT "github.com/IBM/fp-go/v2/reader/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

type lawEnv struct {
	Base   int
	Factor int
	Name   string
}

var lawEnvs = []lawEnv{
	{},
	{Base: 1, Factor: 2, Name: "a"},
	{Base: -7, Factor: 3, Name: "bc"},
	{Base: 100, Factor: -1, Name: "xyz"},
}

// assertSameReader compares two readers by running them with all sample environments
func assertSameReader[A any](t *testing.T, expected, actual RD.Reader[lawEnv, A]) {
	t.Helper()
	for _, env := range lawEnvs {
		assert.Equal(t, expected(env), actual(env), "env %v", env)
	}
}

func getBase(e lawEnv) int    { return e.Base }
func getName(e lawEnv) string { return e.Name }

func addFactor(n int) RD.Reader[lawEnv, int] {
	return func(e lawEnv) int { return n + e.Factor }
}

func describe(n int) RD.Reader[lawEnv, string] {
	return func(e lawEnv) string { return e.Name + strconv.Itoa(n) }
}

func TestReaderMonadLaws_Success(t *testing.T) {
	t.Run("helper laws hold for every sample environment", func(t *testing.T) {
		for _, env := range lawEnvs {
			laws := RT.AssertLaws(t,
				EQ.FromStrictEquals[int](),
				EQ.FromStrictEquals[string](),
				EQ.FromStrictEquals[bool](),
				strconv.Itoa,
				S.IsNonEmpty,
				env,
			)
			for i := range 4 {
				assert.True(t, laws(i*3-4))
			}
		}
	})

	t.Run("functor identity", func(t *testing.T) {
		assertSameReader(t, getBase, RD.Map[lawEnv](F.Identity[int])(getBase))
	})

	t.Run("functor composition", func(t *testing.T) {
		f := N.Mul(3)
		g := strconv.Itoa
		assertSameReader(t,
			RD.Map[lawEnv](F.Flow2(f, g))(getBase),
			F.Pipe2(getBase, RD.Map[lawEnv](f), RD.Map[lawEnv](g)),
		)
	})

	t.Run("left identity", func(t *testing.T) {
		for i := range 5 {
			assertSameReader(t, addFactor(i), RD.Chain(addFactor)(RD.Of[lawEnv](i)))
		}
	})

	t.Run("right identity", func(t *testing.T) {
		assertSameReader(t, getBase, RD.Chain(RD.Of[lawEnv, int])(getBase))
	})

	t.Run("chain associativity", func(t *testing.T) {
		assertSameReader(t,
			F.Pipe2(getBase, RD.Chain(addFactor), RD.Chain(describe)),
			RD.Chain(F.Flow2(addFactor, RD.Chain(describe)))(getBase),
		)
	})

	t.Run("map equals chain with of", func(t *testing.T) {
		f := N.Add(10)
		assertSameReader(t,
			RD.Map[lawEnv](f)(getBase),
			RD.Chain(F.Flow2(f, RD.Of[lawEnv, int]))(getBase),
		)
	})

	t.Run("ap is consistent with chain", func(t *testing.T) {
		fab := RD.Asks(func(e lawEnv) func(int) string {
			return func(n int) string { return e.Name + ":" + strconv.Itoa(n) }
		})
		assertSameReader(t,
			RD.MonadAp(fab, getBase),
			RD.MonadChain(fab, F.Flow2(RD.Map[lawEnv, int, string], RD.Read[RD.Reader[lawEnv, string], RD.Reader[lawEnv, int]](getBase))),
		)
	})

	t.Run("applicative homomorphism and identity", func(t *testing.T) {
		f := N.Mul(7)
		assertSameReader(t, RD.Of[lawEnv](f(6)), RD.Ap[int](RD.Of[lawEnv](6))(RD.Of[lawEnv](f)))
		assertSameReader(t, getBase, RD.Ap[int](getBase)(RD.Of[lawEnv](F.Identity[int])))
	})

	t.Run("flap equals ap of constant", func(t *testing.T) {
		fab := RD.Asks(func(e lawEnv) func(int) int { return N.Mul(e.Factor) })
		assertSameReader(t, RD.Ap[int](RD.Of[lawEnv](5))(fab), RD.Flap[lawEnv, int](5)(fab))
		assertSameReader(t, RD.Flap[lawEnv, int](5)(fab), RD.MonadFlap(fab, 5))
	})

	t.Run("monad and curried variants agree", func(t *testing.T) {
		assertSameReader(t, RD.Map[lawEnv](strconv.Itoa)(getBase), RD.MonadMap(getBase, strconv.Itoa))
		assertSameReader(t, RD.Chain(describe)(getBase), RD.MonadChain(getBase, describe))
		fab := RD.Asks(func(e lawEnv) func(int) int { return N.Add(e.Factor) })
		assertSameReader(t, RD.Ap[int](getBase)(fab), RD.MonadAp(fab, getBase))
	})
}

func TestReaderGenericConsistency_Success(t *testing.T) {
	fab := RD.Asks(func(e lawEnv) func(int) int { return N.Add(e.Factor) })

	t.Run("Map", func(t *testing.T) {
		assertSameReader(t, RD.MonadMap(getBase, strconv.Itoa), G.MonadMap[RD.Reader[lawEnv, int], RD.Reader[lawEnv, string]](getBase, strconv.Itoa))
	})
	t.Run("Ap", func(t *testing.T) {
		assertSameReader(t, RD.MonadAp(fab, getBase), G.MonadAp[RD.Reader[lawEnv, int], RD.Reader[lawEnv, int]](fab, getBase))
	})
	t.Run("Chain", func(t *testing.T) {
		assertSameReader(t, RD.MonadChain(getBase, describe), G.MonadChain(getBase, describe))
	})
	t.Run("Local", func(t *testing.T) {
		local := func(e lawEnv) int { return e.Base * 2 }
		assertSameReader(t, RD.Local[string](local)(strconv.Itoa), G.Local[func(int) string, RD.Reader[lawEnv, string]](local)(strconv.Itoa))
	})
	t.Run("ProMap", func(t *testing.T) {
		pre := func(e lawEnv) int { return e.Base * 2 }
		assertSameReader(t, RD.ProMap(pre, S.Size)(strconv.Itoa), G.ProMap[func(int) string, RD.Reader[lawEnv, int]](pre, S.Size)(strconv.Itoa))
	})
}

func TestLocalAsksLaws_Success(t *testing.T) {
	t.Run("Local(id) == id", func(t *testing.T) {
		assertSameReader(t, getBase, RD.Local[int](F.Identity[lawEnv])(getBase))
	})

	t.Run("Local(f) . Local(g) == Local(g . f)", func(t *testing.T) {
		// g: lawEnv -> int, f: int -> string; reader runs on string
		g := getBase
		f := strconv.Itoa
		r := S.Size
		assertSameReader(t,
			RD.Local[int](F.Flow2(g, f))(r),
			F.Pipe2(r, RD.Local[int](f), RD.Local[int](g)),
		)
	})

	t.Run("Asks(f) == Map(f)(Ask())", func(t *testing.T) {
		assertSameReader(t, RD.Asks(getName), RD.Map[lawEnv](getName)(RD.Ask[lawEnv]()))
	})

	t.Run("Local(f)(Ask()) == Asks(f)", func(t *testing.T) {
		assertSameReader(t, RD.Asks(getBase), RD.Local[int](getBase)(RD.Ask[int]()))
	})

	t.Run("ContraMap and WithLocal agree with Local", func(t *testing.T) {
		assertSameReader(t, RD.Local[string](getBase)(strconv.Itoa), RD.ContraMap[string](getBase)(strconv.Itoa))
		assertSameReader(t, RD.Local[string](getBase)(strconv.Itoa), RD.WithLocal(strconv.Itoa, getBase))
	})

	t.Run("Local distributes over Map", func(t *testing.T) {
		assertSameReader(t,
			RD.Map[lawEnv](S.Size)(RD.Local[string](getBase)(strconv.Itoa)),
			RD.Local[int](getBase)(RD.Map[int](S.Size)(strconv.Itoa)),
		)
	})
}

type bindState struct {
	Base int
	Name string
	Sum  int
}

func TestBindLetLaws_Success(t *testing.T) {
	setBase := func(b int) func(bindState) bindState {
		return func(s bindState) bindState { s.Base = b; return s }
	}
	setName := func(n string) func(bindState) bindState {
		return func(s bindState) bindState { s.Name = n; return s }
	}
	setSum := func(n int) func(bindState) bindState {
		return func(s bindState) bindState { s.Sum = n; return s }
	}

	t.Run("Bind equals manual Chain", func(t *testing.T) {
		f := func(s bindState) RD.Reader[lawEnv, int] { return addFactor(s.Sum) }
		start := RD.Of[lawEnv](bindState{Sum: 4})
		assertSameReader(t,
			RD.Chain(func(s bindState) RD.Reader[lawEnv, bindState] {
				return RD.Map[lawEnv](func(b int) bindState { return setBase(b)(s) })(f(s))
			})(start),
			RD.Bind(setBase, f)(start),
		)
	})

	t.Run("Let equals manual Map", func(t *testing.T) {
		f := func(s bindState) int { return s.Base * 2 }
		start := RD.Asks(func(e lawEnv) bindState { return bindState{Base: e.Base} })
		assertSameReader(t,
			RD.Map[lawEnv](func(s bindState) bindState { return setSum(f(s))(s) })(start),
			RD.Let[lawEnv](setSum, f)(start),
		)
	})

	t.Run("LetTo equals Let with constant", func(t *testing.T) {
		start := RD.Do[lawEnv](bindState{})
		assertSameReader(t, RD.Let[lawEnv](setSum, F.Constant1[bindState](9))(start), RD.LetTo[lawEnv](setSum, 9)(start))
	})

	t.Run("ApS equals Bind with constant reader", func(t *testing.T) {
		start := RD.Asks(func(e lawEnv) bindState { return bindState{Base: e.Base} })
		nameR := RD.Asks(getName)
		assertSameReader(t,
			RD.Bind(setName, F.Constant1[bindState](nameR))(start),
			RD.ApS(setName, nameR)(start),
		)
	})

	t.Run("BindTo equals Map", func(t *testing.T) {
		mk := func(b int) bindState { return bindState{Base: b} }
		assertSameReader(t, RD.Map[lawEnv](mk)(getBase), RD.BindTo[lawEnv](mk)(getBase))
	})

	t.Run("do-notation pipeline matches direct computation", func(t *testing.T) {
		r := F.Pipe4(
			RD.Do[lawEnv](bindState{}),
			RD.Bind(setBase, F.Constant1[bindState](RD.Asks(getBase))),
			RD.ApS(setName, RD.Asks(getName)),
			RD.Bind(setSum, func(s bindState) RD.Reader[lawEnv, int] { return addFactor(s.Base) }),
			RD.Map[lawEnv](func(s bindState) string { return s.Name + strconv.Itoa(s.Sum) }),
		)
		assertSameReader(t, func(e lawEnv) string { return e.Name + strconv.Itoa(e.Base+e.Factor) }, r)
	})
}

func TestTraverseSequenceLaws_Success(t *testing.T) {
	t.Run("traverse with Of equals Of", func(t *testing.T) {
		as := []int{1, 2, 3}
		assertSameReader(t, RD.Of[lawEnv](as), RD.TraverseArray(RD.Of[lawEnv, int])(as))
	})

	t.Run("sequence equals traverse with identity", func(t *testing.T) {
		rs := []RD.Reader[lawEnv, int]{getBase, addFactor(1), RD.Of[lawEnv](3)}
		assertSameReader(t, RD.TraverseArray(F.Identity[RD.Reader[lawEnv, int]])(rs), RD.SequenceArray(rs))
	})

	t.Run("sequence record equals traverse record with identity", func(t *testing.T) {
		rs := map[string]RD.Reader[lawEnv, int]{"a": getBase, "b": addFactor(1)}
		assertSameReader(t, RD.TraverseRecord[string](F.Identity[RD.Reader[lawEnv, int]])(rs), RD.SequenceRecord(rs))
	})

	t.Run("flip Sequence twice is identity", func(t *testing.T) {
		k := func(n int) RD.Reader[lawEnv, string] { return describe(n) }
		for i := range 3 {
			assertSameReader(t, k(i), RD.Sequence(RD.Sequence(k))(i))
		}
	})
}

func TestReaderLaziness_Success(t *testing.T) {
	counting := func(calls *int) RD.Reader[lawEnv, int] {
		return func(e lawEnv) int { *calls++; return e.Base }
	}

	t.Run("combinators do not run the reader at construction", func(t *testing.T) {
		calls := 0
		r := counting(&calls)
		fab := RD.Map[lawEnv](N.Add[int])(r)
		built := []any{
			RD.Map[lawEnv](N.Mul(2))(r),
			RD.MonadMap(r, N.Mul(2)),
			RD.Chain(addFactor)(r),
			RD.MonadChain(r, addFactor),
			RD.Ap[int](r)(fab),
			RD.MonadAp(fab, r),
			RD.Flap[lawEnv, int](1)(fab),
			RD.Local[int](F.Identity[lawEnv])(r),
			RD.Flatten(RD.Of[lawEnv](r)),
			RD.BindTo[lawEnv](F.Identity[int])(r),
			RD.ApS(func(n int) func(int) int { return N.Add(n) }, r)(r),
			RD.Bind(func(n int) func(int) int { return N.Add(n) }, F.Constant1[int](r))(r),
			RD.Let[lawEnv](func(n int) func(int) int { return N.Add(n) }, N.Mul(2))(r),
			RD.SequenceArray([]RD.Reader[lawEnv, int]{r, r}),
			RD.SequenceT2(r, r),
			RD.Traverse[lawEnv](addFactor)(r),
		}
		assert.Len(t, built, 16)
		assert.Equal(t, 0, calls)
	})

	t.Run("kleisli function is not called at construction", func(t *testing.T) {
		calls := 0
		k := func(n int) RD.Reader[lawEnv, int] { calls++; return addFactor(n) }
		r := RD.Chain(k)(getBase)
		assert.Equal(t, 0, calls)
		assert.Equal(t, 3, r(lawEnv{Base: 1, Factor: 2}))
		assert.Equal(t, 1, calls)
	})

	t.Run("reader runs exactly once per execution in Chain", func(t *testing.T) {
		calls := 0
		r := RD.Chain(addFactor)(counting(&calls))
		r(lawEnvs[1])
		assert.Equal(t, 1, calls)
		r(lawEnvs[2])
		assert.Equal(t, 2, calls)
	})

	t.Run("MapTo and ChainTo never run the ignored reader", func(t *testing.T) {
		calls := 0
		r := counting(&calls)
		assert.Equal(t, "done", RD.MapTo[lawEnv, int]("done")(r)(lawEnvs[1]))
		assert.Equal(t, "a", RD.ChainTo[int](RD.Asks(getName))(r)(lawEnvs[1]))
		assert.Equal(t, 0, calls)
	})
}
