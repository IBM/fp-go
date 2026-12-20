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

package readereither

import (
	"strconv"
	"testing"

	ET "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

type lawEnv struct {
	factor int
}

var sampleEnv = lawEnv{factor: 3}

type RE[A any] = ReaderEither[lawEnv, string, A]

// countingReader returns a ReaderEither that increments the counter every time it is run.
func countingReader[A any](counter *int, result Either[string, A]) RE[A] {
	return func(lawEnv) Either[string, A] {
		*counter++
		return result
	}
}

func factorOf(e lawEnv) int {
	return e.factor
}

func TestLaziness_Success(t *testing.T) {
	t.Run("combinators do not run the reader at construction time", func(t *testing.T) {
		counter := 0
		ma := countingReader(&counter, ET.Right[string](1))
		kleisli := F.Constant1[int](countingReader(&counter, ET.Right[string](2)))

		chained := F.Pipe8(
			ma,
			Map[lawEnv, string](N.Add(1)),
			Chain(kleisli),
			ChainFirst(kleisli),
			Alt(F.Constant(countingReader(&counter, ET.Right[string](3)))),
			ChainEitherK[lawEnv](ET.Right[string, int]),
			ChainFirstEitherK[lawEnv](ET.Right[string, int]),
			ChainReaderK[string](F.Constant1[int](reader.Asks(func(e lawEnv) int { counter++; return e.factor }))),
			Bind(F.Constant1[int](F.Identity[int]), kleisli),
		)
		assert.Equal(t, 0, counter)

		assert.Equal(t, ET.Right[string](3), chained(sampleEnv))
		assert.Equal(t, 5, counter)
	})

	t.Run("Ap and Flap do not run the readers at construction time", func(t *testing.T) {
		counter := 0
		fab := func(lawEnv) Either[string, func(int) int] {
			counter++
			return ET.Right[string](N.Add(1))
		}
		applied := F.Pipe1(fab, Ap[int](countingReader(&counter, ET.Right[string](1))))
		flapped := F.Pipe1(fab, Flap[lawEnv, string, int](1))
		assert.Equal(t, 0, counter)
		assert.Equal(t, ET.Right[string](2), applied(sampleEnv))
		assert.Equal(t, ET.Right[string](2), flapped(sampleEnv))
		assert.Equal(t, 3, counter)
	})

	t.Run("OfLazy defers the computation", func(t *testing.T) {
		counter := 0
		ma := OfLazy[lawEnv, string](func() int { counter++; return 1 })
		assert.Equal(t, 0, counter)
		assert.Equal(t, ET.Right[string](1), ma(sampleEnv))
		assert.Equal(t, ET.Right[string](1), ma(sampleEnv))
		assert.Equal(t, 2, counter)
	})

	t.Run("left combinators do not run the reader at construction time", func(t *testing.T) {
		counter := 0
		ma := countingReader(&counter, ET.Left[int]("e"))
		handler := func(e string) RE[int] { return countingReader(&counter, ET.Left[int](e+"!")) }
		result := F.Pipe4(
			ma,
			ChainFirstLeft[int](handler),
			ChainLeft(handler),
			MapLeft[lawEnv, string, string, int](S.Append("?")),
			OrLeft[int](func(e string) reader.Reader[lawEnv, string] {
				return func(r lawEnv) string { counter++; return e + strconv.Itoa(r.factor) }
			}),
		)
		assert.Equal(t, 0, counter)
		assert.Equal(t, ET.Left[int]("e!?3"), result(sampleEnv))
		assert.Equal(t, 4, counter)
	})
}

func TestShortCircuit_Failure(t *testing.T) {
	t.Run("Chain does not call the continuation on Left", func(t *testing.T) {
		called := false
		result := F.Pipe1(
			Left[lawEnv, int]("boom"),
			Chain(func(int) RE[int] {
				called = true
				return Right[lawEnv, string](1)
			}),
		)(sampleEnv)
		assert.Equal(t, ET.Left[int]("boom"), result)
		assert.False(t, called)
	})

	t.Run("Map, ChainFirst and ChainReaderK skip Left", func(t *testing.T) {
		counter := 0
		result := F.Pipe3(
			Left[lawEnv, int]("boom"),
			Map[lawEnv, string](func(n int) int { counter++; return n }),
			ChainFirst(func(n int) RE[int] { counter++; return Of[lawEnv, string](n) }),
			ChainReaderK[string](F.Constant1[int](reader.Asks(func(e lawEnv) int { counter++; return e.factor }))),
		)(sampleEnv)
		assert.Equal(t, ET.Left[int]("boom"), result)
		assert.Equal(t, 0, counter)
	})

	t.Run("left combinators skip Right", func(t *testing.T) {
		counter := 0
		handler := func(e string) RE[int] { counter++; return Left[lawEnv, int](e) }
		result := F.Pipe4(
			Right[lawEnv, string](1),
			ChainFirstLeft[int](handler),
			ChainLeft(handler),
			OrElse(handler),
			Alt(func() RE[int] { counter++; return Right[lawEnv, string](2) }),
		)(sampleEnv)
		assert.Equal(t, ET.Right[string](1), result)
		assert.Equal(t, 0, counter)
	})

	t.Run("ChainFirstLeft keeps the original error", func(t *testing.T) {
		result := ChainFirstLeft[int](func(e string) RE[string] {
			return Right[lawEnv, string](e + "handled")
		})(Left[lawEnv, int]("boom"))
		assert.Equal(t, ET.Left[int]("boom"), result(sampleEnv))
		assert.Equal(t, ET.Left[int]("boom"), MonadTapLeft(Left[lawEnv, int]("boom"), func(e string) RE[int] {
			return Left[lawEnv, int]("other")
		})(sampleEnv))
	})

	t.Run("Ap with Left function yields Left", func(t *testing.T) {
		result := F.Pipe1(Left[lawEnv, func(int) int]("boom"), Ap[int](Right[lawEnv, string](1)))(sampleEnv)
		assert.Equal(t, ET.Left[int]("boom"), result)
	})
}

func TestReaderOps_Success(t *testing.T) {
	t.Run("Ask returns the environment", func(t *testing.T) {
		assert.Equal(t, ET.Right[string](sampleEnv), Ask[lawEnv, string]()(sampleEnv))
	})

	t.Run("Asks projects the environment", func(t *testing.T) {
		assert.Equal(t, ET.Right[string](3), Asks[string](factorOf)(sampleEnv))
	})

	t.Run("Local modifies the environment", func(t *testing.T) {
		ma := Asks[string](factorOf)
		result := Local[string, int](func(n int) lawEnv { return lawEnv{factor: n * 2} })(ma)(5)
		assert.Equal(t, ET.Right[string](10), result)
	})

	t.Run("Read and ReadEither", func(t *testing.T) {
		ma := Asks[string](factorOf)
		assert.Equal(t, ET.Right[string](3), Read[string, int](sampleEnv)(ma))
		assert.Equal(t, ET.Right[string](3), ReadEither[string, int](ET.Right[string](sampleEnv))(ma))
		assert.Equal(t, ET.Left[int]("no env"), ReadEither[string, int](ET.Left[lawEnv]("no env"))(ma))
	})
}

func TestMonadMorphisms_Success(t *testing.T) {
	f := func(n int) reader.Reader[lawEnv, string] {
		return func(e lawEnv) string { return strconv.Itoa(n * e.factor) }
	}

	t.Run("FromReader preserves Of and Chain", func(t *testing.T) {
		assert.Equal(t, Of[lawEnv, string](1)(sampleEnv), FromReader[string](reader.Of[lawEnv](1))(sampleEnv))
		ma := reader.Asks(factorOf)
		left := FromReader[string](reader.MonadChain(ma, f))
		right := MonadChain(FromReader[string](ma), F.Flow2(f, FromReader[string, lawEnv, string]))
		assert.Equal(t, left(sampleEnv), right(sampleEnv))
	})

	t.Run("FromEither preserves Of and Chain", func(t *testing.T) {
		g := func(n int) Either[string, string] { return ET.Right[string](strconv.Itoa(n)) }
		assert.Equal(t, Of[lawEnv, string](1)(sampleEnv), FromEither[lawEnv](ET.Of[string](1))(sampleEnv))
		for _, ma := range []Either[string, int]{ET.Right[string](2), ET.Left[int]("e")} {
			left := FromEither[lawEnv](ET.MonadChain(ma, g))
			right := MonadChain(FromEither[lawEnv](ma), F.Flow2(g, FromEither[lawEnv, string, string]))
			assert.Equal(t, left(sampleEnv), right(sampleEnv))
		}
	})

	t.Run("Right/RightReader/LeftReader", func(t *testing.T) {
		assert.Equal(t, Of[lawEnv, string](7)(sampleEnv), Right[lawEnv, string](7)(sampleEnv))
		assert.Equal(t, FromReader[string](reader.Asks(factorOf))(sampleEnv), RightReader[string](reader.Asks(factorOf))(sampleEnv))
		assert.Equal(t, ET.Left[int](3), LeftReader[int](reader.Asks(factorOf))(sampleEnv))
	})

	t.Run("FromOption and FromReaderOption", func(t *testing.T) {
		onNone := F.Constant("none")
		assert.Equal(t, ET.Right[string](1), FromOption[lawEnv, int](onNone)(O.Some(1))(sampleEnv))
		assert.Equal(t, ET.Left[int]("none"), FromOption[lawEnv, int](onNone)(O.None[int]())(sampleEnv))
		ro := func(e lawEnv) Option[int] { return O.Some(e.factor) }
		assert.Equal(t, ET.Right[string](3), FromReaderOption[lawEnv, int](onNone)(ro)(sampleEnv))
		assert.Equal(t, ET.Left[int]("none"), FromReaderOption[lawEnv, int](onNone)(reader.Of[lawEnv](O.None[int]()))(sampleEnv))
	})
}

func TestFoldBranches_Success(t *testing.T) {
	onLeft := func(e string) reader.Reader[lawEnv, string] { return reader.Of[lawEnv]("left " + e) }
	onRight := func(n int) reader.Reader[lawEnv, string] {
		return func(e lawEnv) string { return strconv.Itoa(n * e.factor) }
	}

	t.Run("Fold of Right hits the right branch", func(t *testing.T) {
		assert.Equal(t, "6", Fold(onLeft, onRight)(Right[lawEnv, string](2))(sampleEnv))
		assert.Equal(t, "6", MonadFold(Right[lawEnv, string](2), onLeft, onRight)(sampleEnv))
	})

	t.Run("Fold of Left hits the left branch", func(t *testing.T) {
		assert.Equal(t, "left e", Fold(onLeft, onRight)(Left[lawEnv, int]("e"))(sampleEnv))
		assert.Equal(t, "left e", MonadFold(Left[lawEnv, int]("e"), onLeft, onRight)(sampleEnv))
	})

	t.Run("GetOrElse branches", func(t *testing.T) {
		def := F.Constant1[string](reader.Asks(factorOf))
		assert.Equal(t, 1, GetOrElse(def)(Right[lawEnv, string](1))(sampleEnv))
		assert.Equal(t, 3, GetOrElse(def)(Left[lawEnv, int]("e"))(sampleEnv))
	})

	t.Run("OrElse branches", func(t *testing.T) {
		recover := func(e string) ReaderEither[lawEnv, int, int] { return Right[lawEnv, int](S.Size(e)) }
		assert.Equal(t, ET.Right[int](5), OrElse(recover)(Left[lawEnv, int]("abcde"))(sampleEnv))
		assert.Equal(t, ET.Right[int](1), OrElse(recover)(Right[lawEnv, string](1))(sampleEnv))
		assert.Equal(t, ET.Right[int](5), MonadChainLeft(Left[lawEnv, int]("abcde"), recover)(sampleEnv))
	})

	t.Run("BiMap and MapLeft", func(t *testing.T) {
		assert.Equal(t, ET.Left[string](1), BiMap[lawEnv](S.Size, strconv.Itoa)(Left[lawEnv, int]("e"))(sampleEnv))
		assert.Equal(t, ET.Right[int]("2"), MonadBiMap(Right[lawEnv, string](2), S.Size, strconv.Itoa)(sampleEnv))
		assert.Equal(t, ET.Left[int](2), MonadMapLeft(Left[lawEnv, int]("ab"), S.Size)(sampleEnv))
		assert.Equal(t, ET.Right[int](2), MonadMapLeft(Right[lawEnv, string](2), S.Size)(sampleEnv))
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
		f := func(s state) RE[int] {
			return Asks[string](func(e lawEnv) int { return e.factor + s.a })
		}
		start := Of[lawEnv, string](state{a: 1})
		bound := Bind(setA, f)(start)
		manual := MonadChain(start, func(s state) RE[state] {
			return MonadMap(f(s), func(a int) state { return setA(a)(s) })
		})
		assert.Equal(t, manual(sampleEnv), bound(sampleEnv))
		assert.Equal(t, ET.Right[string](state{a: 4}), bound(sampleEnv))
	})

	t.Run("Let matches manual Map", func(t *testing.T) {
		f := func(s state) string { return strconv.Itoa(s.a) }
		start := Of[lawEnv, string](state{a: 5})
		assert.Equal(t,
			MonadMap(start, func(s state) state { return setB(f(s))(s) })(sampleEnv),
			Let[lawEnv, string](setB, f)(start)(sampleEnv),
		)
	})

	t.Run("BindReaderK, BindEitherK, ApReaderS, ApEitherS", func(t *testing.T) {
		result := F.Pipe4(
			Do[lawEnv, string](state{}),
			BindReaderK[lawEnv, string](setA, F.Constant1[state](reader.Asks(factorOf))),
			BindEitherK[lawEnv](setB, func(s state) Either[string, string] { return ET.Right[string](strconv.Itoa(s.a)) }),
			ApReaderS[lawEnv, string](setA, reader.Asks(func(e lawEnv) int { return e.factor * 2 })),
			ApEitherS[lawEnv](setB, ET.Right[string]("x")),
		)
		assert.Equal(t, ET.Right[string](state{a: 6, b: "x"}), result(sampleEnv))
		assert.Equal(t, ET.Left[state]("e"), ApEitherS[lawEnv](setB, ET.Left[string]("e"))(Do[lawEnv, string](state{}))(sampleEnv))
	})

	t.Run("BindTo variants", func(t *testing.T) {
		toState := func(a int) state { return state{a: a} }
		assert.Equal(t, ET.Right[string](state{a: 3}), BindToReader[lawEnv, string](toState)(reader.Asks(factorOf))(sampleEnv))
		assert.Equal(t, ET.Right[string](state{a: 1}), BindToEither[lawEnv, string](toState)(ET.Right[string](1))(sampleEnv))
		assert.Equal(t, ET.Right[string](state{a: 2, b: "y"}), F.Pipe2(Of[lawEnv, string](2), BindTo[lawEnv, string](toState), LetTo[lawEnv, string](setB, "y"))(sampleEnv))
	})

	t.Run("Bind short-circuits on Left", func(t *testing.T) {
		result := Bind(setA, F.Constant1[state](Left[lawEnv, int]("e")))(Of[lawEnv, string](state{}))
		assert.Equal(t, ET.Left[state]("e"), result(sampleEnv))
	})

	t.Run("ChainFirst keeps the original value", func(t *testing.T) {
		result := MonadChainFirst(Of[lawEnv, string](1), F.Constant1[int](Of[lawEnv, string]("ignored")))
		assert.Equal(t, ET.Right[string](1), result(sampleEnv))
		failed := MonadChainFirst(Of[lawEnv, string](1), F.Constant1[int](Left[lawEnv, string]("e")))
		assert.Equal(t, ET.Left[int]("e"), failed(sampleEnv))
		assert.Equal(t, ET.Left[int]("e"), MonadChainFirstEitherK(Of[lawEnv, string](1), F.Constant1[int](ET.Left[string]("e")))(sampleEnv))
		assert.Equal(t, ET.Right[string](1), MonadTapEitherK(Of[lawEnv, string](1), F.Constant1[int](ET.Right[string]("x")))(sampleEnv))
	})

	t.Run("ChainOptionK, MonadChainEitherK and FromPredicate", func(t *testing.T) {
		onNone := F.Constant("none")
		assert.Equal(t, ET.Right[string](1), ChainOptionK[lawEnv, int, int](onNone)(O.Some[int])(Of[lawEnv, string](1))(sampleEnv))
		assert.Equal(t, ET.Left[int]("none"), ChainOptionK[lawEnv, int, int](onNone)(F.Constant1[int](O.None[int]()))(Of[lawEnv, string](1))(sampleEnv))
		assert.Equal(t, ET.Left[int]("e"), MonadChainEitherK(Of[lawEnv, string](1), F.Constant1[int](ET.Left[int]("e")))(sampleEnv))
		pred := FromPredicate[lawEnv](N.MoreThan(0), F.Constant1[int]("not positive"))
		assert.Equal(t, ET.Right[string](1), pred(1)(sampleEnv))
		assert.Equal(t, ET.Left[int]("not positive"), pred(0)(sampleEnv))
	})

	t.Run("MonadChainReaderK and MonadFlap", func(t *testing.T) {
		assert.Equal(t, ET.Right[string](3), MonadChainReaderK(Of[lawEnv, string](1), F.Constant1[int](reader.Asks(factorOf)))(sampleEnv))
		assert.Equal(t, ET.Right[string](2), MonadFlap(Of[lawEnv, string](N.Add(1)), 1)(sampleEnv))
	})

	t.Run("Alt laws", func(t *testing.T) {
		a := Left[lawEnv, int]("a")
		b := Left[lawEnv, int]("b")
		c := Right[lawEnv, string](2)
		left := MonadAlt(MonadAlt(a, F.Constant(b)), F.Constant(c))
		right := MonadAlt(a, func() RE[int] { return MonadAlt(b, F.Constant(c)) })
		assert.Equal(t, left(sampleEnv), right(sampleEnv))
		assert.Equal(t, ET.Left[int]("b"), MonadAlt(a, F.Constant(b))(sampleEnv))
	})
}
