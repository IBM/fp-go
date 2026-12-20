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

package readeriooption

import (
	"strconv"
	"sync"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/iooption"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

type lawEnv struct {
	factor int
}

var sampleEnv = lawEnv{factor: 3}

// tracedReader returns a ReaderIOOption that logs "<name>:reader" when the environment is
// supplied and "<name>:io" when the IO is executed.
func tracedReader[A any](log *[]string, name string, result Option[A]) ReaderIOOption[lawEnv, A] {
	return func(lawEnv) IOOption[A] {
		recordEffect(log, name+":reader")
		return func() Option[A] {
			recordEffect(log, name+":io")
			return result
		}
	}
}

// countingIO returns a ReaderIOOption whose IO increments the counter every time it runs.
func countingIO[A any](counter *int, result Option[A]) ReaderIOOption[lawEnv, A] {
	return func(lawEnv) IOOption[A] {
		return func() Option[A] {
			countEffect(counter)
			return result
		}
	}
}

func run[A any](ma ReaderIOOption[lawEnv, A]) Option[A] {
	return ma(sampleEnv)()
}

func TestLaziness_Success(t *testing.T) {
	t.Run("combinators do not run effects at construction time", func(t *testing.T) {
		counter := 0
		ma := countingIO(&counter, O.Some(1))
		kleisli := F.Constant1[int](countingIO(&counter, O.Some(2)))

		chained := F.Pipe5(
			ma,
			Map[lawEnv](N.Add(1)),
			Chain(kleisli),
			Alt(F.Constant(countingIO(&counter, O.Some(3)))),
			ChainOptionK[lawEnv](O.Some[int]),
			Bind(F.Constant1[int](F.Identity[int]), kleisli),
		)
		assert.Equal(t, 0, counter)

		io := chained(sampleEnv)
		assert.Equal(t, 0, counter)

		assert.Equal(t, O.Some(2), io())
		assert.Equal(t, 3, counter)
	})

	t.Run("Ap and Flap do not run effects at construction time", func(t *testing.T) {
		counter := 0
		fab := countingIO(&counter, O.Some(N.Add(1)))
		applied := F.Pipe1(fab, Ap[int](countingIO(&counter, O.Some(1))))
		monadApplied := MonadAp(fab, countingIO(&counter, O.Some(1)))
		flapped := F.Pipe1(fab, Flap[lawEnv, int](1))
		assert.Equal(t, 0, counter)
		assert.Equal(t, O.Some(2), run(applied))
		assert.Equal(t, O.Some(2), run(monadApplied))
		assert.Equal(t, O.Some(2), run(flapped))
		assert.Equal(t, 5, counter)
	})

	t.Run("effects run once per execution", func(t *testing.T) {
		counter := 0
		mapped := F.Pipe2(countingIO(&counter, O.Some(1)), Map[lawEnv](N.Add(1)), Chain(Some[lawEnv, int]))
		io := mapped(sampleEnv)
		for i := range 3 {
			io()
			assert.Equal(t, i+1, counter)
		}
	})
}

func TestEvaluationOrder_Success(t *testing.T) {
	t.Run("Chain runs the first IO before creating the continuation", func(t *testing.T) {
		var log []string
		ma := tracedReader(&log, "a", O.Some(1))
		result := MonadChain(ma, func(int) ReaderIOOption[lawEnv, int] {
			recordEffect(&log, "k")
			return tracedReader(&log, "b", O.Some(2))
		})
		io := result(sampleEnv)
		assert.Equal(t, []string{"a:reader"}, log)
		assert.Equal(t, O.Some(2), io())
		assert.Equal(t, []string{"a:reader", "a:io", "k", "b:reader", "b:io"}, log)
	})

	t.Run("MonadAp supplies the environment to fab before fa", func(t *testing.T) {
		var log []string
		fab := tracedReader(&log, "fab", O.Some(N.Add(1)))
		fa := tracedReader(&log, "fa", O.Some(1))
		io := MonadAp(fab, fa)(sampleEnv)
		assert.Equal(t, []string{"fab:reader", "fa:reader"}, log)
		assert.Equal(t, O.Some(2), io())
		assert.ElementsMatch(t, []string{"fab:reader", "fa:reader", "fab:io", "fa:io"}, log)
	})

	t.Run("Ap supplies the environment to fab before fa", func(t *testing.T) {
		var log []string
		fab := tracedReader(&log, "fab", O.Some(N.Add(1)))
		fa := tracedReader(&log, "fa", O.Some(1))
		io := Ap[int](fa)(fab)(sampleEnv)
		assert.Equal(t, []string{"fab:reader", "fa:reader"}, log)
		assert.Equal(t, O.Some(2), io())
		assert.ElementsMatch(t, []string{"fa:reader", "fab:reader", "fab:io", "fa:io"}, log)
	})

	t.Run("Alt creates the alternative only when the first IO yields None", func(t *testing.T) {
		var log []string
		second := func() ReaderIOOption[lawEnv, int] {
			recordEffect(&log, "second")
			return tracedReader(&log, "b", O.Some(2))
		}
		io := MonadAlt(tracedReader(&log, "a", O.None[int]()), second)(sampleEnv)
		assert.Equal(t, []string{"a:reader"}, log)
		assert.Equal(t, O.Some(2), io())
		assert.Equal(t, []string{"a:reader", "a:io", "second", "b:reader", "b:io"}, log)
	})

	t.Run("MonadFold evaluates the branch after running the IO", func(t *testing.T) {
		var log []string
		onNone := func(lawEnv) func() string {
			recordEffect(&log, "none:reader")
			return func() string { return "none" }
		}
		onSome := func(n int) ReaderIO[lawEnv, string] {
			return func(lawEnv) func() string {
				recordEffect(&log, "some:reader")
				return func() string { return strconv.Itoa(n) }
			}
		}
		io := MonadFold(tracedReader(&log, "a", O.None[int]()), onNone, onSome)(sampleEnv)
		assert.Equal(t, []string{"a:reader"}, log)
		assert.Equal(t, "none", io())
		assert.Equal(t, []string{"a:reader", "a:io", "none:reader"}, log)
	})
}

func TestShortCircuit_Failure(t *testing.T) {
	t.Run("Chain does not call the continuation on None", func(t *testing.T) {
		called := false
		result := MonadChain(None[lawEnv, int](), func(int) ReaderIOOption[lawEnv, int] {
			called = true
			return Some[lawEnv](1)
		})
		assert.Equal(t, O.None[int](), run(result))
		assert.False(t, called)
	})

	t.Run("Map does not call the function on None", func(t *testing.T) {
		called := false
		result := Map[lawEnv](func(n int) int { called = true; return n })(None[lawEnv, int]())
		assert.Equal(t, O.None[int](), run(result))
		assert.False(t, called)
	})

	t.Run("Alt does not evaluate the alternative on Some", func(t *testing.T) {
		counter := 0
		result := Alt(func() ReaderIOOption[lawEnv, int] { countEffect(&counter); return Some[lawEnv](2) })(Some[lawEnv](1))
		assert.Equal(t, O.Some(1), run(result))
		assert.Equal(t, 0, counter)
	})

	t.Run("ChainOptionK does not call the function on None", func(t *testing.T) {
		called := false
		result := MonadChainOptionK(None[lawEnv, int](), func(n int) Option[int] { called = true; return O.Some(n) })
		assert.Equal(t, O.None[int](), run(result))
		assert.False(t, called)
	})

	t.Run("Ap with None yields None", func(t *testing.T) {
		assert.Equal(t, O.None[int](), run(Ap[int](Some[lawEnv](1))(None[lawEnv, func(int) int]())))
		assert.Equal(t, O.None[int](), run(Ap[int](None[lawEnv, int]())(Some[lawEnv](N.Add(1)))))
	})
}

func TestMonadMorphisms_Success(t *testing.T) {
	f := func(n int) reader.Reader[lawEnv, string] {
		return func(e lawEnv) string { return strconv.Itoa(n * e.factor) }
	}

	t.Run("FromReader preserves Of", func(t *testing.T) {
		assert.Equal(t, run(Of[lawEnv](1)), run(FromReader(reader.Of[lawEnv](1))))
	})

	t.Run("FromReader preserves Chain", func(t *testing.T) {
		ma := reader.Asks(func(e lawEnv) int { return e.factor })
		left := FromReader(reader.MonadChain(ma, f))
		right := MonadChain(FromReader(ma), F.Flow2(f, FromReader[lawEnv, string]))
		assert.Equal(t, run(left), run(right))
	})

	t.Run("FromOption preserves Of and Chain", func(t *testing.T) {
		g := func(n int) Option[string] { return O.Some(strconv.Itoa(n)) }
		assert.Equal(t, run(Of[lawEnv](1)), run(FromOption[lawEnv](O.Of(1))))
		for _, ma := range []Option[int]{O.Some(2), O.None[int]()} {
			left := FromOption[lawEnv](O.MonadChain(ma, g))
			right := MonadChain(FromOption[lawEnv](ma), F.Flow2(g, FromOption[lawEnv, string]))
			assert.Equal(t, run(left), run(right))
		}
	})

	t.Run("Some equals Of and SomeReader equals FromReader", func(t *testing.T) {
		assert.Equal(t, run(Of[lawEnv](7)), run(Some[lawEnv](7)))
		r := reader.Asks(func(e lawEnv) int { return e.factor })
		assert.Equal(t, run(FromReader(r)), run(SomeReader(r)))
	})
}

func TestFoldBranches_Success(t *testing.T) {
	onNone := reader.Of[lawEnv]("none")
	onSome := func(n int) reader.Reader[lawEnv, string] {
		return func(e lawEnv) string { return strconv.Itoa(n * e.factor) }
	}

	t.Run("Fold of Some hits the some branch", func(t *testing.T) {
		assert.Equal(t, "6", Fold(onNone, onSome)(reader.Of[lawEnv](O.Some(2)))(sampleEnv))
	})

	t.Run("Fold of None hits the none branch", func(t *testing.T) {
		assert.Equal(t, "none", Fold(onNone, onSome)(reader.Of[lawEnv](O.None[int]()))(sampleEnv))
	})

	t.Run("GetOrElse branches", func(t *testing.T) {
		def := reader.Asks(func(e lawEnv) int { return e.factor })
		assert.Equal(t, 1, GetOrElse(def)(reader.Of[lawEnv](O.Some(1)))(sampleEnv))
		assert.Equal(t, 3, GetOrElse(def)(reader.Of[lawEnv](O.None[int]()))(sampleEnv))
	})
}

func TestDerivedOps_Success(t *testing.T) {
	type state struct {
		a int
		b string
	}
	setA := func(a int) func(state) state { return func(s state) state { s.a = a; return s } }
	setB := func(b string) func(state) state { return func(s state) state { s.b = b; return s } }
	lensA := L.MakeLens(func(s state) int { return s.a }, func(s state, a int) state { s.a = a; return s })

	t.Run("Bind matches manual Chain/Map", func(t *testing.T) {
		f := func(s state) ReaderIOOption[lawEnv, int] {
			return Asks(func(e lawEnv) int { return e.factor + s.a })
		}
		start := Of[lawEnv](state{a: 1})
		manual := MonadChain(start, func(s state) ReaderIOOption[lawEnv, state] {
			return MonadMap(f(s), func(a int) state { return setA(a)(s) })
		})
		assert.Equal(t, run(manual), run(Bind(setA, f)(start)))
		assert.Equal(t, O.Some(state{a: 4}), run(Bind(setA, f)(start)))
	})

	t.Run("Let matches manual Map", func(t *testing.T) {
		f := func(s state) string { return strconv.Itoa(s.a) }
		start := Of[lawEnv](state{a: 5})
		assert.Equal(t,
			run(MonadMap(start, func(s state) state { return setB(f(s))(s) })),
			run(Let[lawEnv](setB, f)(start)),
		)
	})

	t.Run("lens variants match their setter counterparts", func(t *testing.T) {
		start := Of[lawEnv](state{a: 2, b: "x"})
		assert.Equal(t, O.Some(state{a: 7, b: "x"}), run(ApSL(lensA, Some[lawEnv](7))(start)))
		assert.Equal(t, O.Some(state{a: 6, b: "x"}), run(BindL(lensA, func(a int) ReaderIOOption[lawEnv, int] {
			return Asks(func(e lawEnv) int { return a * e.factor })
		})(start)))
		assert.Equal(t, O.Some(state{a: 3, b: "x"}), run(LetL[lawEnv](lensA, N.Add(1))(start)))
		assert.Equal(t, O.Some(state{a: 9, b: "x"}), run(LetToL[lawEnv](lensA, 9)(start)))
		assert.Equal(t, O.None[state](), run(ApSL(lensA, None[lawEnv, int]())(start)))
	})

	t.Run("LetTo, BindTo and ApS", func(t *testing.T) {
		result := F.Pipe2(
			Some[lawEnv](2),
			BindTo[lawEnv](func(a int) state { return state{a: a} }),
			LetTo[lawEnv](setB, "x"),
		)
		assert.Equal(t, O.Some(state{a: 2, b: "x"}), run(result))
		assert.Equal(t, O.Some(state{a: 9}), run(ApS(setA, Some[lawEnv](9))(Do[lawEnv](state{}))))
		assert.Equal(t, O.None[state](), run(ApS(setA, None[lawEnv, int]())(Do[lawEnv](state{}))))
	})

	t.Run("Flatten equals Chain(Identity)", func(t *testing.T) {
		mma := Of[lawEnv](Asks(func(e lawEnv) int { return e.factor }))
		assert.Equal(t, run(MonadChain(mma, F.Identity[ReaderIOOption[lawEnv, int]])), run(Flatten(mma)))
	})

	t.Run("Flap equals Map with application", func(t *testing.T) {
		fab := Some[lawEnv](N.Mul(2))
		assert.Equal(t, O.Some(6), run(MonadFlap(fab, 3)))
		assert.Equal(t, run(MonadFlap(fab, 3)), run(Flap[lawEnv, int](3)(fab)))
	})

	t.Run("Alt laws", func(t *testing.T) {
		a := None[lawEnv, int]()
		b := Some[lawEnv](1)
		c := Some[lawEnv](2)
		left := MonadAlt(MonadAlt(a, F.Constant(b)), F.Constant(c))
		right := MonadAlt(a, func() ReaderIOOption[lawEnv, int] { return MonadAlt(b, F.Constant(c)) })
		assert.Equal(t, run(left), run(right))
		assert.Equal(t, O.Some(2), run(MonadAlt(None[lawEnv, int](), F.Constant(c))))
		assert.Equal(t, O.Some(1), run(Alt(F.Constant(c))(b)))
		assert.Equal(t, O.None[int](), run(MonadAlt(a, F.Constant(a))))
	})

	t.Run("Promap equals ProMap", func(t *testing.T) {
		ma := Asks(func(e lawEnv) int { return e.factor })
		toEnv := func(n int) lawEnv { return lawEnv{factor: n} }
		assert.Equal(t, O.Some("5"), Promap(toEnv, strconv.Itoa)(ma)(5)())
		assert.Equal(t, ProMap(toEnv, strconv.Itoa)(ma)(5)(), Promap(toEnv, strconv.Itoa)(ma)(5)())
	})

	t.Run("Read runs with the given environment", func(t *testing.T) {
		ma := Asks(func(e lawEnv) int { return e.factor })
		assert.Equal(t, O.Some(3), Read[int](sampleEnv)(ma)())
		assert.Equal(t, iooption.Of(4)(), Read[int](lawEnv{factor: 4})(ma)())
	})
}

func TestTailRec_Success(t *testing.T) {
	t.Run("sums using the environment without growing the stack", func(t *testing.T) {
		step := func(n int) ReaderIOOption[lawEnv, tailrec.Trampoline[int, int]] {
			return Asks(func(e lawEnv) tailrec.Trampoline[int, int] {
				if n >= 100000*e.factor {
					return tailrec.Land[int](n)
				}
				return tailrec.Bounce[int](n + e.factor)
			})
		}
		assert.Equal(t, O.Some(300000), run(TailRec(step)(0)))
	})

	t.Run("lands immediately", func(t *testing.T) {
		step := func(n int) ReaderIOOption[lawEnv, tailrec.Trampoline[int, string]] {
			return Of[lawEnv](tailrec.Land[int](strconv.Itoa(n)))
		}
		assert.Equal(t, O.Some("7"), run(TailRec(step)(7)))
	})
}

func TestTailRec_Failure(t *testing.T) {
	t.Run("stops with None", func(t *testing.T) {
		calls := 0
		step := func(n int) ReaderIOOption[lawEnv, tailrec.Trampoline[int, int]] {
			countEffect(&calls)
			if n == 3 {
				return None[lawEnv, tailrec.Trampoline[int, int]]()
			}
			return Of[lawEnv](tailrec.Bounce[int](n + 1))
		}
		assert.Equal(t, O.None[int](), run(TailRec(step)(0)))
		assert.Equal(t, 4, calls)
	})

	t.Run("initial None", func(t *testing.T) {
		step := F.Constant1[int](None[lawEnv, tailrec.Trampoline[int, int]]())
		assert.Equal(t, O.None[int](), run(TailRec(step)(0)))
	})
}

func TestTailRec_EdgeCases(t *testing.T) {
	t.Run("the first step is created on Kleisli application, the IO runs lazily", func(t *testing.T) {
		var log []string
		step := func(n int) ReaderIOOption[lawEnv, tailrec.Trampoline[int, int]] {
			recordEffect(&log, "step"+strconv.Itoa(n))
			return func(lawEnv) IOOption[tailrec.Trampoline[int, int]] {
				recordEffect(&log, "reader"+strconv.Itoa(n))
				return func() Option[tailrec.Trampoline[int, int]] {
					recordEffect(&log, "io"+strconv.Itoa(n))
					if n == 1 {
						return O.Some(tailrec.Land[int](n))
					}
					return O.Some(tailrec.Bounce[int](n + 1))
				}
			}
		}
		rio := TailRec(step)(0)
		assert.Equal(t, []string{"step0"}, log)
		io := rio(sampleEnv)
		assert.Equal(t, []string{"step0", "reader0"}, log)
		assert.Equal(t, O.Some(1), io())
		assert.Equal(t, []string{"step0", "reader0", "io0", "step1", "reader1", "io1"}, log)
		assert.Equal(t, O.Some(1), io())
		assert.Equal(t, []string{"step0", "reader0", "io0", "step1", "reader1", "io1", "io0", "step1", "reader1", "io1"}, log)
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
