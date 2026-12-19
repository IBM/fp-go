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

package readeroption

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/stretchr/testify/assert"
)

type lawEnv struct {
	factor int
}

var sampleEnv = lawEnv{factor: 3}

// countingReader returns a ReaderOption that increments the counter every time it is run.
func countingReader[A any](counter *int, result Option[A]) ReaderOption[lawEnv, A] {
	return func(lawEnv) Option[A] {
		*counter++
		return result
	}
}

func TestLaziness_Success(t *testing.T) {
	t.Run("combinators do not run the reader at construction time", func(t *testing.T) {
		counter := 0
		ma := countingReader(&counter, O.Some(1))
		kleisli := F.Constant1[int](countingReader(&counter, O.Some(2)))

		chained := F.Pipe6(
			ma,
			Map[lawEnv](N.Add(1)),
			Chain(kleisli),
			Alt(F.Constant(countingReader(&counter, O.Some(3)))),
			ChainOptionK[lawEnv](O.Some[int]),
			ChainReaderK(F.Constant1[int](reader.Asks(func(e lawEnv) int { counter++; return e.factor }))),
			Bind(F.Constant1[int](F.Identity[int]), kleisli),
		)
		assert.Equal(t, 0, counter)

		assert.Equal(t, O.Some(3), chained(sampleEnv))
		assert.Equal(t, 4, counter)
	})

	t.Run("Ap and Flap do not run the readers at construction time", func(t *testing.T) {
		counter := 0
		fab := func(lawEnv) Option[func(int) int] {
			counter++
			return O.Some(N.Add(1))
		}
		applied := F.Pipe1(fab, Ap[int](countingReader(&counter, O.Some(1))))
		flapped := F.Pipe1(fab, Flap[lawEnv, int](1))
		assert.Equal(t, 0, counter)
		assert.Equal(t, O.Some(2), applied(sampleEnv))
		assert.Equal(t, O.Some(2), flapped(sampleEnv))
		assert.Equal(t, 3, counter)
	})

	t.Run("readers run once per execution", func(t *testing.T) {
		counter := 0
		ma := countingReader(&counter, O.Some(1))
		mapped := F.Pipe2(ma, Map[lawEnv](N.Add(1)), Chain(Some[lawEnv, int]))
		for i := range 3 {
			mapped(sampleEnv)
			assert.Equal(t, i+1, counter)
		}
	})
}

func TestShortCircuit_Failure(t *testing.T) {
	t.Run("Chain does not call the continuation on None", func(t *testing.T) {
		called := false
		result := F.Pipe1(
			None[lawEnv, int](),
			Chain(func(int) ReaderOption[lawEnv, int] {
				called = true
				return Some[lawEnv](1)
			}),
		)(sampleEnv)
		assert.Equal(t, O.None[int](), result)
		assert.False(t, called)
	})

	t.Run("Map does not call the function on None", func(t *testing.T) {
		called := false
		result := F.Pipe1(
			None[lawEnv, int](),
			Map[lawEnv](func(n int) int { called = true; return n }),
		)(sampleEnv)
		assert.Equal(t, O.None[int](), result)
		assert.False(t, called)
	})

	t.Run("ChainReaderK does not run the reader on None", func(t *testing.T) {
		counter := 0
		result := F.Pipe1(
			None[lawEnv, int](),
			ChainReaderK(F.Constant1[int](reader.Asks(func(e lawEnv) int { counter++; return e.factor }))),
		)(sampleEnv)
		assert.Equal(t, O.None[int](), result)
		assert.Equal(t, 0, counter)
	})

	t.Run("Alt does not evaluate the alternative on Some", func(t *testing.T) {
		counter := 0
		result := F.Pipe1(
			Some[lawEnv](1),
			Alt(func() ReaderOption[lawEnv, int] { counter++; return Some[lawEnv](2) }),
		)(sampleEnv)
		assert.Equal(t, O.Some(1), result)
		assert.Equal(t, 0, counter)
	})

	t.Run("Ap with None function yields None", func(t *testing.T) {
		result := F.Pipe1(None[lawEnv, func(int) int](), Ap[int](Some[lawEnv](1)))(sampleEnv)
		assert.Equal(t, O.None[int](), result)
	})
}

func TestReaderOps_Success(t *testing.T) {
	t.Run("Ask returns the environment", func(t *testing.T) {
		assert.Equal(t, O.Some(sampleEnv), Ask[lawEnv]()(sampleEnv))
	})

	t.Run("Asks projects the environment", func(t *testing.T) {
		assert.Equal(t, O.Some(3), Asks(func(e lawEnv) int { return e.factor })(sampleEnv))
	})

	t.Run("Local modifies the environment", func(t *testing.T) {
		ma := Asks(func(e lawEnv) int { return e.factor })
		result := Local[int](func(n int) lawEnv { return lawEnv{factor: n * 2} })(ma)(5)
		assert.Equal(t, O.Some(10), result)
	})

	t.Run("Local with identity is identity", func(t *testing.T) {
		ma := Asks(func(e lawEnv) int { return e.factor })
		assert.Equal(t, ma(sampleEnv), Local[int](F.Identity[lawEnv])(ma)(sampleEnv))
	})
}

func TestMonadMorphisms_Success(t *testing.T) {
	f := func(n int) reader.Reader[lawEnv, string] {
		return func(e lawEnv) string { return strconv.Itoa(n * e.factor) }
	}

	t.Run("FromReader preserves Of", func(t *testing.T) {
		assert.Equal(t, Of[lawEnv](1)(sampleEnv), FromReader(reader.Of[lawEnv](1))(sampleEnv))
	})

	t.Run("FromReader preserves Chain", func(t *testing.T) {
		ma := reader.Asks(func(e lawEnv) int { return e.factor })
		left := FromReader(reader.MonadChain(ma, f))
		right := MonadChain(FromReader(ma), F.Flow2(f, FromReader[lawEnv, string]))
		assert.Equal(t, left(sampleEnv), right(sampleEnv))
	})

	t.Run("FromOption preserves Of and Chain", func(t *testing.T) {
		g := func(n int) Option[string] { return O.Some(strconv.Itoa(n)) }
		assert.Equal(t, Of[lawEnv](1)(sampleEnv), FromOption[lawEnv](O.Of(1))(sampleEnv))
		for _, ma := range []Option[int]{O.Some(2), O.None[int]()} {
			left := FromOption[lawEnv](O.MonadChain(ma, g))
			right := MonadChain(FromOption[lawEnv](ma), F.Flow2(g, FromOption[lawEnv, string]))
			assert.Equal(t, left(sampleEnv), right(sampleEnv))
		}
	})

	t.Run("Some equals Of and SomeReader equals FromReader", func(t *testing.T) {
		assert.Equal(t, Of[lawEnv](7)(sampleEnv), Some[lawEnv](7)(sampleEnv))
		r := reader.Asks(func(e lawEnv) int { return e.factor })
		assert.Equal(t, FromReader(r)(sampleEnv), SomeReader(r)(sampleEnv))
	})
}

func TestFoldBranches_Success(t *testing.T) {
	onNone := reader.Of[lawEnv]("none")
	onSome := func(n int) reader.Reader[lawEnv, string] {
		return func(e lawEnv) string { return strconv.Itoa(n * e.factor) }
	}

	t.Run("Fold of Some hits the some branch", func(t *testing.T) {
		assert.Equal(t, "6", Fold(onNone, onSome)(Some[lawEnv](2))(sampleEnv))
		assert.Equal(t, "6", MonadFold(Some[lawEnv](2), onNone, onSome)(sampleEnv))
	})

	t.Run("Fold of None hits the none branch", func(t *testing.T) {
		assert.Equal(t, "none", Fold(onNone, onSome)(None[lawEnv, int]())(sampleEnv))
		assert.Equal(t, "none", MonadFold(None[lawEnv, int](), onNone, onSome)(sampleEnv))
	})

	t.Run("GetOrElse branches", func(t *testing.T) {
		def := reader.Asks(func(e lawEnv) int { return e.factor })
		assert.Equal(t, 1, GetOrElse(def)(Some[lawEnv](1))(sampleEnv))
		assert.Equal(t, 3, GetOrElse(def)(None[lawEnv, int]())(sampleEnv))
	})
}

func TestDerivedOps_Success(t *testing.T) {
	type state struct {
		a int
		b string
	}
	setA := func(a int) func(state) state { return func(s state) state { s.a = a; return s } }
	setB := func(b string) func(state) state { return func(s state) state { s.b = b; return s } }

	t.Run("Bind matches manual Chain/Map", func(t *testing.T) {
		f := func(s state) ReaderOption[lawEnv, int] {
			return Asks(func(e lawEnv) int { return e.factor + s.a })
		}
		start := Of[lawEnv](state{a: 1})
		bound := Bind(setA, f)(start)
		manual := MonadChain(start, func(s state) ReaderOption[lawEnv, state] {
			return MonadMap(f(s), func(a int) state { return setA(a)(s) })
		})
		assert.Equal(t, manual(sampleEnv), bound(sampleEnv))
		assert.Equal(t, O.Some(state{a: 4}), bound(sampleEnv))
	})

	t.Run("Let matches manual Map", func(t *testing.T) {
		f := func(s state) string { return strconv.Itoa(s.a) }
		start := Of[lawEnv](state{a: 5})
		assert.Equal(t,
			MonadMap(start, func(s state) state { return setB(f(s))(s) })(sampleEnv),
			Let[lawEnv](setB, f)(start)(sampleEnv),
		)
	})

	t.Run("LetTo, BindTo and ApS", func(t *testing.T) {
		result := F.Pipe2(
			Some[lawEnv](2),
			BindTo[lawEnv](func(a int) state { return state{a: a} }),
			LetTo[lawEnv](setB, "x"),
		)
		assert.Equal(t, O.Some(state{a: 2, b: "x"}), result(sampleEnv))
		assert.Equal(t, O.Some(state{a: 9}), ApS(setA, Some[lawEnv](9))(Do[lawEnv](state{}))(sampleEnv))
		assert.Equal(t, O.None[state](), ApS(setA, None[lawEnv, int]())(Do[lawEnv](state{}))(sampleEnv))
	})

	t.Run("Bind short-circuits on None", func(t *testing.T) {
		result := Bind(setA, F.Constant1[state](None[lawEnv, int]()))(Of[lawEnv](state{}))
		assert.Equal(t, O.None[state](), result(sampleEnv))
	})

	t.Run("Flatten equals Chain(Identity)", func(t *testing.T) {
		mma := Of[lawEnv](Asks(func(e lawEnv) int { return e.factor }))
		assert.Equal(t, MonadChain(mma, F.Identity[ReaderOption[lawEnv, int]])(sampleEnv), Flatten(mma)(sampleEnv))
	})

	t.Run("Alt laws", func(t *testing.T) {
		a := None[lawEnv, int]()
		b := Some[lawEnv](1)
		c := Some[lawEnv](2)
		left := MonadAlt(MonadAlt(a, F.Constant(b)), F.Constant(c))
		right := MonadAlt(a, func() ReaderOption[lawEnv, int] { return MonadAlt(b, F.Constant(c)) })
		assert.Equal(t, left(sampleEnv), right(sampleEnv))
		assert.Equal(t, O.Some(2), MonadAlt(None[lawEnv, int](), F.Constant(c))(sampleEnv))
		assert.Equal(t, O.Some(1), Alt(F.Constant(c))(b)(sampleEnv))
	})
}
