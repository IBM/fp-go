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

package readerresult_test

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/reader"
	RR "github.com/IBM/fp-go/v2/readerresult"
	RRT "github.com/IBM/fp-go/v2/readerresult/testing"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

type lawEnv struct{ Base int }

type lawState struct {
	X int
	Y int
}

var (
	lawErr  = errors.New("law error")
	lawEnvs = []lawEnv{{Base: -3}, {Base: 0}, {Base: 4}}
)

func lawSamples() []RR.ReaderResult[lawEnv, int] {
	return []RR.ReaderResult[lawEnv, int]{
		RR.Of[lawEnv](2),
		RR.Left[lawEnv, int](lawErr),
		func(e lawEnv) result.Result[int] {
			if e.Base < 0 {
				return result.Left[int](lawErr)
			}
			return result.Of(e.Base)
		},
	}
}

func lawF(a int) RR.ReaderResult[lawEnv, int] {
	return func(e lawEnv) result.Result[int] {
		if a+e.Base > 5 {
			return result.Left[int](fmt.Errorf("too big: %d", a+e.Base))
		}
		return result.Of(a + e.Base)
	}
}

func lawG(a int) RR.ReaderResult[lawEnv, string] {
	return func(e lawEnv) result.Result[string] {
		if a%2 != 0 {
			return result.Left[string](fmt.Errorf("odd: %d", a))
		}
		return result.Of(strconv.Itoa(a * e.Base))
	}
}

func assertSame[A any](t *testing.T, expected, actual RR.ReaderResult[lawEnv, A]) {
	t.Helper()
	for _, e := range lawEnvs {
		assert.Equal(t, expected(e), actual(e))
	}
}

// counting returns a ReaderResult that increments the counter each time it is run
func counting[A any](counter *int, ra RR.ReaderResult[lawEnv, A]) RR.ReaderResult[lawEnv, A] {
	return func(e lawEnv) result.Result[A] {
		*counter++
		return ra(e)
	}
}

func TestMonadLaws_Success(t *testing.T) {
	eqa := EQ.FromStrictEquals[int]()
	eqb := EQ.FromStrictEquals[string]()
	eqc := EQ.FromStrictEquals[int]()
	for _, e := range lawEnvs {
		laws := RRT.AssertLaws(t, eqa, eqb, eqc, strconv.Itoa, func(s string) int { return len(s) }, e)
		for i := range 5 {
			assert.True(t, laws(i-2))
		}
	}
}

func TestMonadLaws_EnvironmentDependent(t *testing.T) {
	t.Run("left identity", func(t *testing.T) {
		for i := range 6 {
			assertSame(t, lawF(i), RR.MonadChain(RR.Of[lawEnv](i), lawF))
		}
	})
	t.Run("right identity", func(t *testing.T) {
		for _, m := range lawSamples() {
			assertSame(t, m, RR.MonadChain(m, RR.Of[lawEnv, int]))
		}
	})
	t.Run("associativity", func(t *testing.T) {
		for _, m := range lawSamples() {
			assertSame(t,
				F.Pipe2(m, RR.Chain(lawF), RR.Chain(lawG)),
				F.Pipe1(m, RR.Chain(F.Flow2(lawF, RR.Chain(lawG)))),
			)
		}
	})
	t.Run("functor identity and composition", func(t *testing.T) {
		for _, m := range lawSamples() {
			assertSame(t, m, RR.MonadMap(m, F.Identity[int]))
			assertSame(t,
				F.Pipe2(m, RR.Map[lawEnv](N.Mul(3)), RR.Map[lawEnv](strconv.Itoa)),
				F.Pipe1(m, RR.Map[lawEnv](F.Flow2(N.Mul(3), strconv.Itoa))),
			)
		}
	})
	t.Run("map is chain of of", func(t *testing.T) {
		for _, m := range lawSamples() {
			assertSame(t, RR.MonadMap(m, strconv.Itoa), RR.MonadChain(m, F.Flow2(strconv.Itoa, RR.Of[lawEnv, string])))
		}
	})
	t.Run("ap is consistent with chain", func(t *testing.T) {
		for _, mf := range lawSamples() {
			fab := RR.MonadMap(mf, N.Add[int])
			for _, ma := range lawSamples() {
				assertSame(t,
					RR.MonadAp(fab, ma),
					RR.MonadChain(fab, func(f func(int) int) RR.ReaderResult[lawEnv, int] { return RR.MonadMap(ma, f) }),
				)
			}
		}
	})
}

func TestMonadMorphism_Success(t *testing.T) {
	t.Run("FromReader preserves Of and Chain", func(t *testing.T) {
		rf := func(a int) reader.Reader[lawEnv, int] { return func(e lawEnv) int { return a * e.Base } }
		getBase := func(e lawEnv) int { return e.Base }
		assertSame(t, RR.Of[lawEnv](3), RR.FromReader(reader.Of[lawEnv](3)))
		assertSame(t,
			RR.FromReader(reader.MonadChain(getBase, rf)),
			RR.MonadChain(RR.FromReader(getBase), F.Flow2(rf, RR.FromReader[lawEnv, int])),
		)
	})
	t.Run("FromEither preserves Of and Chain", func(t *testing.T) {
		rf := func(a int) result.Result[int] {
			if a > 2 {
				return result.Left[int](lawErr)
			}
			return result.Of(a * 2)
		}
		assertSame(t, RR.Of[lawEnv](3), RR.FromEither[lawEnv](result.Of(3)))
		for i := range 5 {
			assertSame(t,
				RR.FromEither[lawEnv](result.MonadChain(result.Of(i), rf)),
				RR.MonadChain(RR.FromEither[lawEnv](result.Of(i)), F.Flow2(rf, RR.FromEither[lawEnv, int])),
			)
		}
	})
}

func TestLaziness_EdgeCases(t *testing.T) {
	t.Run("construction does not run the reader", func(t *testing.T) {
		count := 0
		m := counting(&count, RR.Of[lawEnv](1))
		ops := []RR.ReaderResult[lawEnv, int]{
			RR.MonadMap(m, N.Mul(2)),
			RR.MonadChain(m, lawF),
			RR.MonadChainFirst(m, lawG),
			RR.MonadAp(RR.Of[lawEnv](N.Add(1)), m),
			RR.MonadAlt(m, lazy.Of(m)),
			RR.Flatten(RR.Of[lawEnv](m)),
			RR.Local[int](F.Identity[lawEnv])(m),
			RR.OrElse(F.Constant1[error](m))(m),
			RR.MapLeft[lawEnv, int](F.Identity[error])(m),
			RR.FromReader(reader.Of[lawEnv](0)),
		}
		assert.Equal(t, 0, count)
		for _, op := range ops {
			op(lawEnvs[0])
		}
	})
	t.Run("effects run exactly once per execution", func(t *testing.T) {
		count := 0
		m := counting(&count, RR.Of[lawEnv](1))
		F.Pipe3(m, RR.Map[lawEnv](N.Mul(2)), RR.Chain(lawF), RR.ChainFirst(lawG))(lawEnvs[1])
		assert.Equal(t, 1, count)
	})
	t.Run("Alt evaluates the fallback lazily", func(t *testing.T) {
		calls := 0
		second := func() RR.ReaderResult[lawEnv, int] { calls++; return RR.Of[lawEnv](9) }
		alt := RR.Alt(second)
		assert.Equal(t, result.Of(1), alt(RR.Of[lawEnv](1))(lawEnvs[0]))
		assert.Equal(t, 0, calls)
		assert.Equal(t, result.Of(9), alt(RR.Left[lawEnv, int](lawErr))(lawEnvs[0]))
		assert.Equal(t, 1, calls)
	})
	t.Run("OfLazy defers the computation", func(t *testing.T) {
		calls := 0
		rr := RR.OfLazy[lawEnv](func() int { calls++; return 5 })
		assert.Equal(t, 0, calls)
		assert.Equal(t, result.Of(5), rr(lawEnvs[0]))
		assert.Equal(t, 1, calls)
	})
}

func TestShortCircuit_Failure(t *testing.T) {
	left := RR.Left[lawEnv, int](lawErr)
	called := 0
	k := func(a int) RR.ReaderResult[lawEnv, int] { called++; return RR.Of[lawEnv](a) }
	f := func(a int) int { called++; return a }
	ops := []RR.ReaderResult[lawEnv, int]{
		RR.MonadChain(left, k),
		RR.MonadMap(left, f),
		RR.MonadChainFirst(left, k),
		RR.MonadChainEitherK(left, F.Flow2(f, result.Of[int])),
		RR.MonadChainReaderK(left, F.Flow2(f, reader.Of[lawEnv, int])),
		RR.MonadMap(F.Pipe1(RR.Do[lawEnv](lawState{}), RR.Bind(
			func(x int) func(lawState) lawState { return func(s lawState) lawState { s.X = x; return s } },
			func(s lawState) RR.ReaderResult[lawEnv, int] { return RR.MonadChain(left, k) },
		)), func(s lawState) int { return f(s.X) }),
	}
	for _, op := range ops {
		assert.Equal(t, result.Left[int](lawErr), op(lawEnvs[1]))
	}
	assert.Equal(t, 0, called)
}

func TestEnvironment_Success(t *testing.T) {
	getBase := func(e lawEnv) int { return e.Base }
	t.Run("Ask returns the environment", func(t *testing.T) {
		for _, e := range lawEnvs {
			assert.Equal(t, result.Of(e), RR.Ask[lawEnv]()(e))
			assert.Equal(t, result.Of(e), RR.Identity[lawEnv]()(e))
		}
	})
	t.Run("Asks is Map over Ask", func(t *testing.T) {
		assertSame(t, RR.Asks(getBase), RR.MonadMap(RR.Ask[lawEnv](), getBase))
	})
	t.Run("Local over Ask is Asks", func(t *testing.T) {
		toEnv := func(i int) lawEnv { return lawEnv{Base: i * 2} }
		for i := range 3 {
			assert.Equal(t, RR.Asks(toEnv)(i), RR.Local[lawEnv](toEnv)(RR.Ask[lawEnv]())(i))
		}
	})
	t.Run("Local identity and composition", func(t *testing.T) {
		inc := func(e lawEnv) lawEnv { return lawEnv{Base: e.Base + 1} }
		dbl := func(e lawEnv) lawEnv { return lawEnv{Base: e.Base * 2} }
		for _, m := range lawSamples() {
			assertSame(t, m, RR.Local[int](F.Identity[lawEnv])(m))
			assertSame(t,
				RR.Local[int](F.Flow2(inc, dbl))(m),
				F.Pipe2(m, RR.Local[int](dbl), RR.Local[int](inc)),
			)
		}
	})
}

func TestBind_Integration(t *testing.T) {
	setX := func(x int) func(lawState) lawState { return func(s lawState) lawState { s.X = x; return s } }
	setY := func(y int) func(lawState) lawState { return func(s lawState) lawState { s.Y = y; return s } }
	stateF := func(s lawState) RR.ReaderResult[lawEnv, int] { return lawF(s.X) }
	initial := []RR.ReaderResult[lawEnv, lawState]{
		RR.Do[lawEnv](lawState{X: 1}),
		RR.Do[lawEnv](lawState{X: 3}),
		RR.Left[lawEnv, lawState](lawErr),
	}
	for _, m := range initial {
		assertSame(t,
			RR.Bind(setY, stateF)(m),
			RR.MonadChain(m, func(s lawState) RR.ReaderResult[lawEnv, lawState] {
				return RR.MonadMap(stateF(s), func(y int) lawState { return setY(y)(s) })
			}),
		)
		assertSame(t,
			RR.Let[lawEnv](setY, func(s lawState) int { return s.X * 2 })(m),
			RR.MonadMap(m, func(s lawState) lawState { return setY(s.X * 2)(s) }),
		)
		assertSame(t, RR.LetTo[lawEnv](setY, 7)(m), RR.MonadMap(m, setY(7)))
		for _, fa := range lawSamples() {
			assertSame(t,
				RR.ApS(setY, fa)(m),
				RR.MonadChain(m, func(s lawState) RR.ReaderResult[lawEnv, lawState] {
					return RR.MonadMap(fa, func(y int) lawState { return setY(y)(s) })
				}),
			)
		}
	}
	for _, fa := range lawSamples() {
		assertSame(t, RR.BindTo[lawEnv](func(x int) lawState { return lawState{X: x} })(fa), RR.MonadMap(fa, func(x int) lawState { return setX(x)(lawState{}) }))
	}
}

func TestFold_Success(t *testing.T) {
	onLeft := func(err error) reader.Reader[lawEnv, string] { return reader.Of[lawEnv]("left: " + err.Error()) }
	onRight := func(a int) reader.Reader[lawEnv, string] {
		return func(e lawEnv) string { return "right: " + strconv.Itoa(a+e.Base) }
	}
	fold := RR.Fold(onLeft, onRight)
	assert.Equal(t, "right: 6", fold(RR.Of[lawEnv](2))(lawEnv{Base: 4}))
	assert.Equal(t, "left: law error", fold(RR.Left[lawEnv, int](lawErr))(lawEnv{Base: 4}))
}

func TestGetOrElse_Success(t *testing.T) {
	def := func(err error) reader.Reader[lawEnv, int] { return func(e lawEnv) int { return -e.Base } }
	goe := RR.GetOrElse(def)
	assert.Equal(t, 2, goe(RR.Of[lawEnv](2))(lawEnv{Base: 4}))
	assert.Equal(t, -4, goe(RR.Left[lawEnv, int](lawErr))(lawEnv{Base: 4}))
}

func TestChainFirst_Success(t *testing.T) {
	for _, m := range lawSamples() {
		// ChainFirst keeps the original value when the side computation succeeds and
		// propagates the error of the side computation otherwise
		assertSame(t,
			RR.MonadChainFirst(m, lawG),
			RR.MonadChain(m, func(a int) RR.ReaderResult[lawEnv, int] { return RR.MonadMap(lawG(a), F.Constant1[string](a)) }),
		)
	}
}
