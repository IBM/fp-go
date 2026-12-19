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

package generic

import (
	"errors"
	"strconv"
	"sync"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	S "github.com/IBM/fp-go/v2/string"
	T "github.com/IBM/fp-go/v2/tuple"
	"github.com/stretchr/testify/assert"
)

type (
	ioe[A any]  = func() E.Either[string, A]
	rioe[A any] = func(int) func() E.Either[string, A]
	rio[A any]  = func(int) func() A
)

func right[A any](a A) rioe[A] { return Of[rioe[A]](a) }

func left[A any](e string) rioe[A] { return Left[rioe[A]](e) }

func ask() rioe[int] { return Ask[rioe[int]]() }

func half(n int) rioe[int] {
	return F.Ternary(func(n int) bool { return n%2 == 0 }, F.Flow2(N.Div(2), right[int]), F.Constant1[int](left[int]("odd")))(n)
}

func samples() []rioe[int] { return []rioe[int]{right(1), ask(), left[int]("e")} }

const env = 4

func run[A any](m rioe[A]) E.Either[string, A] { return m(env)() }

func TestConstructors_Success(t *testing.T) {
	assert.Equal(t, E.Right[string](1), run(MakeReader[rioe[int]](right(1))))
	assert.Equal(t, E.Right[string](1), run(Right[rioe[int]](1)))
	assert.Equal(t, E.Left[int]("e"), run(ThrowError[rioe[int]]("e")))
	assert.Equal(t, E.Right[string](2), run(FromIOEither[rioe[int]](ioe[int](func() E.Either[string, int] { return E.Right[string](2) }))))
	assert.Equal(t, E.Left[int]("x"), run(FromEither[rioe[int]](E.Left[int]("x"))))
	assert.Equal(t, E.Right[string](env), run(RightReader[func(int) int, rioe[int]](F.Identity[int])))
	assert.Equal(t, E.Left[int]("x"), run(LeftReader[func(int) string, rioe[int]](F.Constant1[int]("x"))))
	assert.Equal(t, E.Right[string](env+1), run(FromReader[func(int) int, rioe[int]](N.Add(1))))
	riof := func(a int) rio[int] { return func(r int) func() int { return lazy.Of(a + r) } }
	assert.Equal(t, E.Right[string](env+2), run(MonadFromReaderIO[rioe[int]](2, riof)))
	assert.Equal(t, E.Right[string](env+3), run(FromReaderIO[rioe[int]](riof)(3)))
	assert.Equal(t, E.Right[string](env), run(RightReaderIO[rioe[int]](riof(0))))
	assert.Equal(t, E.Left[int]("x"), run(LeftReaderIO[rioe[int]](rio[string](func(int) func() string { return lazy.Of("x") }))))
	assert.Equal(t, E.Right[string](5), run(RightIO[rioe[int]](lazy.Of(5))))
	assert.Equal(t, E.Left[int]("x"), run(LeftIO[rioe[int]](lazy.Of("x"))))
	assert.Equal(t, E.Right[string](6), run(FromIO[rioe[int]](lazy.Of(6))))
	assert.Equal(t, E.Left[int]("x"), run(FromReaderEither[func(int) E.Either[string, int], rioe[int]](F.Constant1[int](E.Left[int]("x")))))
	assert.Equal(t, E.Right[string](env*2), run(Asks[func(int) int, rioe[int]](N.Mul(2))))
	assert.Equal(t, E.Right[string](1), run(FromOption[rioe[int]](lazy.Of("none"))(O.Some(1))))
	assert.Equal(t, E.Left[int]("none"), run(FromOption[rioe[int]](lazy.Of("none"))(O.None[int]())))
	pos := FromPredicate[rioe[int]](N.MoreThan(0), F.Flow2(strconv.Itoa, S.Prepend("bad:")))
	assert.Equal(t, E.Right[string](1), run(pos(1)))
	assert.Equal(t, E.Left[int]("bad:-1"), run(pos(-1)))
	tc := TryCatch[rioe[int]](func(r int) func() (int, error) {
		return func() (int, error) {
			if r < 0 {
				return 0, errors.New("neg")
			}
			return r, nil
		}
	}, error.Error)
	assert.Equal(t, E.Right[string](env), run(tc))
	assert.Equal(t, E.Left[int]("neg"), tc(-1)())
}

func TestFunctorMonad_Success(t *testing.T) {
	for _, m := range samples() {
		assert.Equal(t, run(m), run(MonadChain(m, right[int])))
		assert.Equal(t, run(MonadMap[rioe[int], rioe[int]](m, N.Mul(3))), run(MonadChain(m, F.Flow2(N.Mul(3), right[int]))))
		assert.Equal(t, run(MonadMap[rioe[int], rioe[int]](m, N.Mul(3))), run(Map[rioe[int], rioe[int]](N.Mul(3))(m)))
		assert.Equal(t, run(MonadMapTo[rioe[int], rioe[string]](m, "x")), run(MapTo[rioe[int], rioe[string]]("x")(m)))
		assert.Equal(t, run(MonadChain(m, half)), run(Chain[rioe[int]](half)(m)))
		assert.Equal(t, run(MonadChainFirst(m, half)), run(ChainFirst[rioe[int]](half)(m)))
		assert.Equal(t, run(MonadChain(MonadChain(m, half), half)), run(MonadChain(m, F.Flow2(half, Chain[rioe[int]](half)))))
		assert.Equal(t, run(Flatten[rioe[int], func(int) func() E.Either[string, rioe[int]]](MonadMap[rioe[int], func(int) func() E.Either[string, rioe[int]]](m, half))), run(MonadChain(m, half)))

		fab := MonadMap[rioe[int], rioe[func(int) int]](m, N.Add[int])
		for _, fa := range samples() {
			expected := run(MonadChain(fab, func(f func(int) int) rioe[int] { return MonadMap[rioe[int], rioe[int]](fa, f) }))
			assert.Equal(t, expected, run(MonadAp[rioe[int], rioe[int]](fab, fa)))
			assert.Equal(t, expected, run(Ap[rioe[int], rioe[int], rioe[func(int) int]](fa)(fab)))
			assert.Equal(t, expected, run(MonadApSeq[rioe[int], rioe[int]](fab, fa)))
			assert.Equal(t, expected, run(ApSeq[rioe[int], rioe[int], rioe[func(int) int]](fa)(fab)))
			assert.Equal(t, expected, run(MonadApPar[rioe[int], rioe[int]](fab, fa)))
			assert.Equal(t, expected, run(ApPar[rioe[int], rioe[int], rioe[func(int) int]](fa)(fab)))
		}
		assert.Equal(t, run(MonadMap[rioe[int], rioe[int]](m, N.Add(5))), run(MonadFlap[rioe[func(int) int], rioe[int]](fab, 5)))
		assert.Equal(t, run(MonadMap[rioe[int], rioe[int]](m, N.Add(5))), run(Flap[rioe[func(int) int], rioe[int]](5)(fab)))
	}

	mo := Monad[int, string, int, int, rioe[int], rioe[int], rioe[func(int) int]]()
	assert.Equal(t, E.Right[string](2), run(mo.Map(N.Add(1))(mo.Of(1))))
	assert.Equal(t, E.Right[string](1), run(mo.Chain(half)(mo.Of(2))))
	assert.Equal(t, E.Right[string](3), run(mo.Ap(mo.Of(2))(Of[rioe[func(int) int]](N.Add(1)))))
	assert.Equal(t, E.Right[string](1), run(Pointed[int, string, int, rioe[int]]().Of(1)))
	assert.Equal(t, E.Right[string](2), run(Functor[int, string, int, int, rioe[int], rioe[int]]().Map(N.Add(1))(right(1))))
}

func TestKleisliVariants_Success(t *testing.T) {
	ek := func(n int) E.Either[string, string] { return E.Of[string](strconv.Itoa(n)) }
	iok := func(n int) func() string { return lazy.Of(strconv.Itoa(n)) }
	ioek := func(n int) ioe[string] { return F.Constant(E.Of[string](strconv.Itoa(n))) }
	rk := func(n int) func(int) int { return N.Add(n) }
	riok := func(n int) rio[int] { return func(r int) func() int { return lazy.Of(n * r) } }
	optk := func(n int) O.Option[int] {
		return F.Ternary(N.MoreThan(1), O.Some[int], F.Constant1[int](O.None[int]()))(n)
	}

	for _, m := range samples() {
		str := MonadMap[rioe[int], rioe[string]](m, strconv.Itoa)
		assert.Equal(t, run(str), run(MonadChainEitherK[rioe[int], rioe[string]](m, ek)))
		assert.Equal(t, run(str), run(ChainEitherK[rioe[int], rioe[string]](ek)(m)))
		assert.Equal(t, run(m), run(MonadChainFirstEitherK(m, ek)))
		assert.Equal(t, run(m), run(ChainFirstEitherK[rioe[int]](ek)(m)))
		assert.Equal(t, run(m), run(MonadChainFirstIOK(m, iok)))
		assert.Equal(t, run(m), run(ChainFirstIOK[rioe[int]](iok)(m)))
		assert.Equal(t, run(str), run(MonadChainIOK[rioe[int], rioe[string]](m, iok)))
		assert.Equal(t, run(str), run(ChainIOK[rioe[int], rioe[string]](iok)(m)))
		assert.Equal(t, run(str), run(MonadChainIOEitherK[rioe[int], rioe[string]](m, ioek)))
		assert.Equal(t, run(str), run(ChainIOEitherK[rioe[int], rioe[string]](ioek)(m)))
		plusEnv := MonadMap[rioe[int], rioe[int]](m, N.Add(env))
		assert.Equal(t, run(plusEnv), run(MonadChainReaderK[rioe[int], rioe[int]](m, rk)))
		assert.Equal(t, run(plusEnv), run(ChainReaderK[rioe[int], rioe[int]](rk)(m)))
		timesEnv := MonadMap[rioe[int], rioe[int]](m, N.Mul(env))
		assert.Equal(t, run(timesEnv), run(MonadChainReaderIOK[rioe[int], rioe[int]](m, riok)))
		assert.Equal(t, run(timesEnv), run(ChainReaderIOK[rioe[int], rioe[int]](riok)(m)))
		assert.Equal(t, run(MonadChain(m, F.Flow2(optk, FromOption[rioe[int]](lazy.Of("none"))))), run(ChainOptionK[rioe[int], rioe[int]](lazy.Of("none"))(optk)(m)))
	}
}

func TestErrorChannel_Success(t *testing.T) {
	onLeft := func(e string) rio[string] { return func(int) func() string { return lazy.Of("L:" + e) } }
	onRight := func(a int) rio[string] { return func(int) func() string { return lazy.Of("R:" + strconv.Itoa(a)) } }
	fold := Fold[rio[string], rioe[int]](onLeft, onRight)
	assert.Equal(t, "R:1", fold(right(1))(env)())
	assert.Equal(t, "L:e", fold(left[int]("e"))(env)())

	def := func(string) rio[int] { return func(int) func() int { return lazy.Of(0) } }
	assert.Equal(t, 1, GetOrElse[rio[int], rioe[int]](def)(right(1))(env)())
	assert.Equal(t, 0, GetOrElse[rio[int], rioe[int]](def)(left[int]("e"))(env)())

	type rioeI[A any] = func(int) func() E.Either[int, A]
	recover := func(e string) rioeI[int] { return Of[rioeI[int]](len(e)) }
	assert.Equal(t, E.Right[int](3), OrElse[rioe[int], rioeI[int]](recover)(left[int]("abc"))(env)())
	assert.Equal(t, E.Right[int](1), OrElse[rioe[int], rioeI[int]](recover)(right(1))(env)())

	orl := func(e string) func(int) func() int { return func(int) func() int { return lazy.Of(len(e)) } }
	assert.Equal(t, E.Left[int](2), OrLeft[rioe[int], func(int) func() int, rioeI[int]](orl)(left[int]("ab"))(env)())
	assert.Equal(t, E.Right[int](1), OrLeft[rioe[int], func(int) func() int, rioeI[int]](orl)(right(1))(env)())

	for _, m := range samples() {
		bm := MonadBiMap[rioe[int], func(int) func() E.Either[int, string]](m, S.Size, strconv.Itoa)
		assert.Equal(t, bm(env)(), BiMap[rioe[int], func(int) func() E.Either[int, string]](S.Size, strconv.Itoa)(m)(env)())
		assert.Equal(t, MonadMapLeft[rioe[int], rioeI[int]](m, S.Size)(env)(), MapLeft[rioe[int], rioeI[int]](S.Size)(m)(env)())
		sw := Swap[rioe[int], func(int) func() E.Either[int, string]](m)(env)()
		assert.Equal(t, E.Swap(run(m)), sw)
		alt := func() rioe[int] { return right(9) }
		assert.Equal(t, run(MonadAlt(m, alt)), run(Alt(alt)(m)))
		assert.Equal(t, F.Ternary(E.IsLeft[string, int], F.Constant1[E.Either[string, int]](E.Right[string](9)), F.Identity[E.Either[string, int]])(run(m)), run(Alt(alt)(m)))
	}
}

func TestReaderOps_Success(t *testing.T) {
	count := 0
	d := Defer(func() rioe[int] { countEffect(&count); return right(count) })
	assert.Equal(t, 0, count)
	assert.Equal(t, E.Right[string](1), run(d))
	assert.Equal(t, E.Right[string](2), run(d))

	runs := 0
	mem := Memoize(rioe[int](func(r int) func() E.Either[string, int] {
		return func() E.Either[string, int] { countEffect(&runs); return E.Right[string](r) }
	}))
	assert.Equal(t, E.Right[string](1), mem(1)())
	assert.Equal(t, E.Right[string](1), mem(2)())
	assert.Equal(t, 1, runs)

	loc := Local[rioe[int], func(string) func() E.Either[string, int]](S.Size)(ask())
	assert.Equal(t, E.Right[string](3), loc("abc")())
}

func TestDoNotation_Success(t *testing.T) {
	set := F.Curry2(func(b, a int) [2]int { return [2]int{a, b} })
	type rioeP = rioe[[2]int]
	for _, m := range samples() {
		manual := MonadChain(m, func(a int) rioeP {
			return MonadMap[rioe[int], rioeP](half(a), func(b int) [2]int { return set(b)(a) })
		})
		assert.Equal(t, run(manual), run(Bind[rioe[int], rioeP, rioe[int]](set, half)(m)))
		assert.Equal(t, run(MonadMap[rioe[int], rioeP](m, func(a int) [2]int { return set(a * 2)(a) })), run(Let[rioe[int], rioeP](set, N.Mul(2))(m)))
		assert.Equal(t, run(MonadMap[rioe[int], rioeP](m, func(a int) [2]int { return set(5)(a) })), run(LetTo[rioe[int], rioeP](set, 5)(m)))
		assert.Equal(t, run(MonadMap[rioe[int], rioeP](m, func(a int) [2]int { return set(a)(0) })), run(BindTo[rioeP, rioe[int]](func(a int) [2]int { return set(a)(0) })(m)))
		assert.Equal(t, run(Bind[rioe[int], rioeP, rioe[int]](set, F.Constant1[int](ask()))(m)), run(ApS[rioe[func(int) [2]int], rioe[int], rioeP](set, ask())(m)))
	}
	assert.Equal(t, E.Right[string](3), run(Do[rioe[int]](3)))
}

func TestTraverseSequence_Success(t *testing.T) {
	as := []int{2, 4}
	assert.Equal(t, E.Right[string]([]int{2, 4}), run(MonadTraverseArray[rioe[int], rioe[[]int]](as, right[int])))
	assert.Equal(t, E.Right[string]([]int{1, 2}), run(TraverseArray[rioe[int], rioe[[]int], ioe[int], ioe[[]int], []int](half)(as)))
	assert.Equal(t, E.Left[[]int]("odd"), run(TraverseArray[rioe[int], rioe[[]int], ioe[int], ioe[[]int], []int](half)([]int{2, 3})))
	assert.Equal(t, E.Right[string]([]int{2, 5}), run(TraverseArrayWithIndex[rioe[int], rioe[[]int], ioe[int], ioe[[]int], []int](func(i, a int) rioe[int] { return right(i + a) })(as)))
	assert.Equal(t, E.Right[string]([]int{1, env}), run(SequenceArray[rioe[int], rioe[[]int]]([]rioe[int]{right(1), ask()})))

	rec := map[string]int{"a": 2}
	assert.Equal(t, E.Right[string](map[string]int{"a": 2}), run(MonadTraverseRecord[rioe[int], rioe[map[string]int]](rec, right[int])))
	assert.Equal(t, E.Right[string](map[string]int{"a": 1}), run(TraverseRecord[rioe[int], rioe[map[string]int], ioe[int], ioe[map[string]int], map[string]int](half)(rec)))
	assert.Equal(t, E.Right[string](map[string]string{"a": "a2"}), run(TraverseRecordWithIndex[rioe[string], rioe[map[string]string], ioe[string], ioe[map[string]string], map[string]int](func(k string, a int) rioe[string] { return right(k + strconv.Itoa(a)) })(rec)))
	assert.Equal(t, E.Right[string](map[string]int{"a": env}), run(SequenceRecord[rioe[int], rioe[map[string]int]](map[string]rioe[int]{"a": ask()})))

	assert.Equal(t, E.Right[string](T.MakeTuple1(1)), run(SequenceT1[rioe[int], rioe[T.Tuple1[int]]](right(1))))
	assert.Equal(t, E.Right[string](T.MakeTuple2(1, "b")), run(SequenceT2[rioe[int], rioe[string], rioe[T.Tuple2[int, string]]](right(1), right("b"))))
	assert.Equal(t, E.Right[string](T.MakeTuple3(1, "b", true)), run(SequenceT3[rioe[int], rioe[string], rioe[bool], rioe[T.Tuple3[int, string, bool]]](right(1), right("b"), right(true))))
	assert.Equal(t, E.Right[string](T.MakeTuple4(1, "b", true, env)), run(SequenceT4[rioe[int], rioe[string], rioe[bool], rioe[int], rioe[T.Tuple4[int, string, bool, int]]](right(1), right("b"), right(true), ask())))
	assert.Equal(t, E.Left[T.Tuple2[int, string]]("e"), run(SequenceT2[rioe[int], rioe[string], rioe[T.Tuple2[int, string]]](right(1), left[string]("e"))))
}

func TestBracket_Success(t *testing.T) {
	var events []string
	acquire := rioe[int](func(r int) func() E.Either[string, int] {
		return func() E.Either[string, int] { recordEffect(&events, "acquire"); return E.Right[string](r) }
	})
	release := func(a int, res E.Either[string, string]) rioe[int] {
		return func(int) func() E.Either[string, int] {
			return func() E.Either[string, int] { recordEffect(&events, "release"); return E.Right[string](a) }
		}
	}
	ok := Bracket[rioe[int], rioe[string], rioe[int]](acquire, F.Flow2(strconv.Itoa, right[string]), release)
	assert.Empty(t, events)
	assert.Equal(t, E.Right[string]("4"), run(ok))
	assert.Equal(t, []string{"acquire", "release"}, events)

	events = nil
	ko := Bracket[rioe[int], rioe[string], rioe[int]](acquire, F.Constant1[int](left[string]("use")), release)
	assert.Equal(t, E.Left[string]("use"), run(ko))
	assert.Equal(t, []string{"acquire", "release"}, events)
}

func TestEitherize_Success(t *testing.T) {
	f0 := Eitherize0[rioe2[int]](func(r int) (int, error) { return r, nil })
	assert.Equal(t, E.Right[error](env), f0()(env)())
	assert.Equal(t, 4, F.Pipe1(Uneitherize0[rioe2[int], func(int) (int, error)](f0), func(f func(int) (int, error)) int { v, _ := f(env); return v }))
	f1 := Eitherize1[rioe2[int]](func(r, a int) (int, error) { return r + a, nil })
	assert.Equal(t, E.Right[error](env+1), f1(1)(env)())
	f2 := Eitherize2[rioe2[int]](func(r, a, b int) (int, error) { return 0, errors.New("x") })
	assert.True(t, E.IsLeft(f2(1, 2)(env)()))
}

type rioe2[A any] = func(int) func() E.Either[error, A]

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
