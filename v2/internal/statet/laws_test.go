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

package statet_test

import (
	"strconv"
	"sync"
	"testing"

	"github.com/IBM/fp-go/v2/eq"
	"github.com/IBM/fp-go/v2/identity"
	ML "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/IBM/fp-go/v2/internal/statet"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/stretchr/testify/assert"
)

// P is the pair of the final state (int) and a value
type P[A any] = pair.Pair[int, A]

// IdS is StateT over the identity monad, i.e. the plain State monad
type IdS[A any] = func(int) P[A]

// IoS is StateT over IO
type IoS[A any] = func(int) io.IO[P[A]]

// OptS is StateT over Option
type OptS[A any] = func(int) option.Option[P[A]]

func idOf[A any](a A) IdS[A] { return statet.Of[IdS[A]](identity.Of[P[A]], a) }

func idMap[A, B any](fa IdS[A], f func(A) B) IdS[B] {
	return statet.MonadMap[IdS[A], IdS[B]](identity.MonadMap[P[A], P[B]], fa, f)
}

func idMapC[A, B any](f func(A) B) func(IdS[A]) IdS[B] {
	return statet.Map[IdS[A], IdS[B]](identity.Map[P[A], P[B]], f)
}

func idChain[A, B any](fa IdS[A], f func(A) IdS[B]) IdS[B] {
	return statet.MonadChain[IdS[A], IdS[B]](identity.MonadChain[P[A], P[B]], fa, f)
}

func idChainC[A, B any](f func(A) IdS[B]) func(IdS[A]) IdS[B] {
	return statet.Chain[IdS[A], IdS[B]](identity.Chain[P[A], P[B]], f)
}

func idAp[A, B any](fab IdS[func(A) B], fa IdS[A]) IdS[B] {
	return statet.MonadAp[IdS[A], IdS[B]](identity.MonadMap[P[A], P[B]], identity.MonadChain[P[func(A) B], P[B]], fab, fa)
}

func idApC[A, B any](fa IdS[A]) func(IdS[func(A) B]) IdS[B] {
	return statet.Ap[IdS[A], IdS[B], IdS[func(A) B]](identity.Map[P[A], P[B]], identity.Chain[P[func(A) B], P[B]], fa)
}

func idEq[A comparable](s int) eq.Eq[IdS[A]] {
	return eq.FromEquals(func(x, y IdS[A]) bool { return x(s) == y(s) })
}

func ioOf[A any](a A) IoS[A] { return statet.Of[IoS[A]](io.Of[P[A]], a) }

func ioMap[A, B any](fa IoS[A], f func(A) B) IoS[B] {
	return statet.MonadMap[IoS[A], IoS[B]](io.MonadMap[P[A], P[B]], fa, f)
}

func ioChain[A, B any](fa IoS[A], f func(A) IoS[B]) IoS[B] {
	return statet.MonadChain[IoS[A], IoS[B]](io.MonadChain[P[A], P[B]], fa, f)
}

func ioChainC[A, B any](f func(A) IoS[B]) func(IoS[A]) IoS[B] {
	return statet.Chain[IoS[A], IoS[B]](io.Chain[P[A], P[B]], f)
}

func ioAp[A, B any](fab IoS[func(A) B], fa IoS[A]) IoS[B] {
	return statet.MonadAp[IoS[A], IoS[B]](io.MonadMap[P[A], P[B]], io.MonadChain[P[func(A) B], P[B]], fab, fa)
}

func ioApC[A, B any](fa IoS[A]) func(IoS[func(A) B]) IoS[B] {
	return statet.Ap[IoS[A], IoS[B], IoS[func(A) B]](io.Map[P[A], P[B]], io.Chain[P[func(A) B], P[B]], fa)
}

func ioFromIO[A any](fa io.IO[A]) IoS[A] {
	return statet.FromF[IoS[A]](io.MonadMap[A, P[A]], fa)
}

func ioFromState[A any](sa IdS[A]) IoS[A] {
	return statet.FromState[IoS[A]](io.Of[P[A]], sa)
}

func ioEq[A comparable](s int) eq.Eq[IoS[A]] {
	return eq.FromEquals(func(x, y IoS[A]) bool { return x(s)() == y(s)() })
}

func optOf[A any](a A) OptS[A] { return statet.Of[OptS[A]](option.Of[P[A]], a) }

func optMap[A, B any](fa OptS[A], f func(A) B) OptS[B] {
	return statet.MonadMap[OptS[A], OptS[B]](option.MonadMap[P[A], P[B]], fa, f)
}

func optChain[A, B any](fa OptS[A], f func(A) OptS[B]) OptS[B] {
	return statet.MonadChain[OptS[A], OptS[B]](option.MonadChain[P[A], P[B]], fa, f)
}

func optAp[A, B any](fab OptS[func(A) B], fa OptS[A]) OptS[B] {
	return statet.MonadAp[OptS[A], OptS[B]](option.MonadMap[P[A], P[B]], option.MonadChain[P[func(A) B], P[B]], fab, fa)
}

func optApC[A, B any](fa OptS[A]) func(OptS[func(A) B]) OptS[B] {
	return statet.Ap[OptS[A], OptS[B], OptS[func(A) B]](option.Map[P[A], P[B]], option.Chain[P[func(A) B], P[B]], fa)
}

func optFromOption[A any](fa option.Option[A]) OptS[A] {
	return statet.FromF[OptS[A]](option.MonadMap[A, P[A]], fa)
}

func optEq[A comparable](s int) eq.Eq[OptS[A]] {
	return eq.FromEquals(func(x, y OptS[A]) bool { return x(s) == y(s) })
}

var (
	ab = strconv.Itoa
	bc = func(s string) bool { return len(s)%2 == 0 }
)

func TestMonadLaws_Identity(t *testing.T) {
	for _, s := range []int{0, 1, 42} {
		laws := ML.AssertLaws(t,
			idEq[int](s), idEq[string](s), idEq[bool](s),
			idOf[int], idOf[string], idOf[bool],
			idOf[func(int) int], idOf[func(int) string], idOf[func(string) bool], idOf[func(func(int) string) string],
			idMap[int, int], idMap[int, string], idMap[int, bool], idMap[string, bool],
			idMap[func(string) bool, func(func(int) string) func(int) bool],
			idChain[int, int], idChain[int, string], idChain[int, bool], idChain[string, bool],
			idAp[int, int], idAp[int, string], idAp[string, bool], idAp[int, bool],
			idAp[func(int) string, string], idAp[func(int) string, func(int) bool],
			ab, bc,
		)
		for _, a := range []int{0, 7, 123} {
			assert.True(t, laws(a))
		}
	}
}

func TestMonadLaws_IO(t *testing.T) {
	for _, s := range []int{0, 1, 42} {
		laws := ML.AssertLaws(t,
			ioEq[int](s), ioEq[string](s), ioEq[bool](s),
			ioOf[int], ioOf[string], ioOf[bool],
			ioOf[func(int) int], ioOf[func(int) string], ioOf[func(string) bool], ioOf[func(func(int) string) string],
			ioMap[int, int], ioMap[int, string], ioMap[int, bool], ioMap[string, bool],
			ioMap[func(string) bool, func(func(int) string) func(int) bool],
			ioChain[int, int], ioChain[int, string], ioChain[int, bool], ioChain[string, bool],
			ioAp[int, int], ioAp[int, string], ioAp[string, bool], ioAp[int, bool],
			ioAp[func(int) string, string], ioAp[func(int) string, func(int) bool],
			ab, bc,
		)
		for _, a := range []int{0, 7, 123} {
			assert.True(t, laws(a))
		}
	}
}

func TestMonadLaws_Option(t *testing.T) {
	for _, s := range []int{0, 1, 42} {
		laws := ML.AssertLaws(t,
			optEq[int](s), optEq[string](s), optEq[bool](s),
			optOf[int], optOf[string], optOf[bool],
			optOf[func(int) int], optOf[func(int) string], optOf[func(string) bool], optOf[func(func(int) string) string],
			optMap[int, int], optMap[int, string], optMap[int, bool], optMap[string, bool],
			optMap[func(string) bool, func(func(int) string) func(int) bool],
			optChain[int, int], optChain[int, string], optChain[int, bool], optChain[string, bool],
			optAp[int, int], optAp[int, string], optAp[string, bool], optAp[int, bool],
			optAp[func(int) string, string], optAp[func(int) string, func(int) bool],
			ab, bc,
		)
		for _, a := range []int{0, 7, 123} {
			assert.True(t, laws(a))
		}
	}
}

// tick appends the digit d to the state and returns the previous state
func tick(d int) IdS[int] {
	return func(s int) P[int] { return pair.MakePair(s*10+d, s) }
}

// tickK is a stateful Kleisli arrow that appends d and adds the input to the previous state
func tickK(d int) func(int) IdS[int] {
	return func(a int) IdS[int] {
		return func(s int) P[int] { return pair.MakePair(s*10+d, s+a) }
	}
}

func TestStatefulMonadLaws_Identity(t *testing.T) {
	f := tickK(1)
	g := tickK(2)
	m := tick(3)
	for _, s := range []int{0, 5, 9} {
		t.Run("left identity", func(t *testing.T) {
			for _, a := range []int{0, 4} {
				assert.Equal(t, f(a)(s), idChain(idOf[int](a), f)(s))
			}
		})
		t.Run("right identity", func(t *testing.T) {
			assert.Equal(t, m(s), idChain(m, idOf[int])(s))
		})
		t.Run("associativity", func(t *testing.T) {
			assert.Equal(t,
				idChain(idChain(m, f), g)(s),
				idChain(m, func(a int) IdS[int] { return idChain(f(a), g) })(s),
			)
		})
		t.Run("functor identity", func(t *testing.T) {
			assert.Equal(t, m(s), idMap(m, identity.Of[int])(s))
		})
		t.Run("functor composition", func(t *testing.T) {
			assert.Equal(t,
				idMap(idMap(m, ab), bc)(s),
				idMap(m, func(a int) bool { return bc(ab(a)) })(s),
			)
		})
		t.Run("map is chain of of", func(t *testing.T) {
			assert.Equal(t,
				idMap(m, ab)(s),
				idChain(m, func(a int) IdS[string] { return idOf(ab(a)) })(s),
			)
		})
		t.Run("ap is consistent with chain", func(t *testing.T) {
			fab := idMap(tick(7), func(x int) func(int) int { return func(y int) int { return x*100 + y } })
			assert.Equal(t,
				idChain(fab, func(h func(int) int) IdS[int] { return idMap(m, h) })(s),
				idAp(fab, m)(s),
			)
		})
	}
}

func TestStateThreading_Success(t *testing.T) {
	t.Run("chain runs the first computation before the second", func(t *testing.T) {
		res := idChain(tick(1), func(a int) IdS[int] { return tick(2) })(0)
		assert.Equal(t, pair.MakePair(12, 1), res)
	})

	t.Run("ap runs the function before the value", func(t *testing.T) {
		fab := idMap(tick(1), func(a int) func(int) int { return func(b int) int { return a*100 + b } })
		assert.Equal(t, pair.MakePair(12, 1), idAp(fab, tick(2))(0))
		assert.Equal(t, pair.MakePair(12, 1), idApC[int, int](tick(2))(fab)(0))
	})

	t.Run("of and map keep the state", func(t *testing.T) {
		assert.Equal(t, pair.MakePair(5, "x"), idOf("x")(5))
		assert.Equal(t, pair.MakePair(51, "5"), idMap(tick(1), ab)(5))
	})

	t.Run("curried variants match monadic variants", func(t *testing.T) {
		for _, s := range []int{0, 3} {
			assert.Equal(t, idMap(tick(1), ab)(s), idMapC(ab)(tick(1))(s))
			assert.Equal(t, idChain(tick(1), tickK(2))(s), idChainC(tickK(2))(tick(1))(s))
			fab := idOf(ab)
			assert.Equal(t, idAp(fab, tick(4))(s), idApC[int, string](tick(4))(fab)(s))
		}
	})
}

// logIO creates an IO based StateT that records its execution in log
func logIO(log *[]string, name string, d int) IoS[int] {
	return func(s int) io.IO[P[int]] {
		return func() P[int] {
			recordEffect(log, name)
			return pair.MakePair(s*10+d, s)
		}
	}
}

func TestIO_EffectOrder(t *testing.T) {
	t.Run("chain", func(t *testing.T) {
		var log []string
		res := ioChain(logIO(&log, "first", 1), func(int) IoS[int] { return logIO(&log, "second", 2) })(0)()
		assert.Equal(t, []string{"first", "second"}, log)
		assert.Equal(t, pair.MakePair(12, 1), res)
	})

	t.Run("curried chain", func(t *testing.T) {
		var log []string
		res := ioChainC(func(int) IoS[int] { return logIO(&log, "second", 2) })(logIO(&log, "first", 1))(0)()
		assert.Equal(t, []string{"first", "second"}, log)
		assert.Equal(t, pair.MakePair(12, 1), res)
	})

	t.Run("ap", func(t *testing.T) {
		var log []string
		fab := ioMap(logIO(&log, "fab", 1), func(a int) func(int) int { return func(b int) int { return a + b } })
		res := ioAp(fab, logIO(&log, "fa", 2))(0)()
		assert.Equal(t, []string{"fab", "fa"}, log)
		assert.Equal(t, pair.MakePair(12, 1), res)
	})

	t.Run("curried ap", func(t *testing.T) {
		var log []string
		fab := ioMap(logIO(&log, "fab", 1), func(a int) func(int) int { return func(b int) int { return a + b } })
		res := ioApC[int, int](logIO(&log, "fa", 2))(fab)(0)()
		assert.Equal(t, []string{"fab", "fa"}, log)
		assert.Equal(t, pair.MakePair(12, 1), res)
	})
}

func TestIO_Laziness(t *testing.T) {
	t.Run("nothing runs at construction or when the state is supplied", func(t *testing.T) {
		var log []string
		m := logIO(&log, "m", 1)
		comp := ioAp(
			ioOf(N2),
			ioChain(ioMap(m, ab), func(string) IoS[int] { return logIO(&log, "k", 2) }),
		)
		run := comp(0)
		assert.Empty(t, log)
		assert.Equal(t, pair.MakePair(12, 2), run())
		assert.Equal(t, []string{"m", "k"}, log)
		// each run executes the effects again, exactly once
		run()
		assert.Equal(t, []string{"m", "k", "m", "k"}, log)
	})

	t.Run("FromF does not run the IO before execution", func(t *testing.T) {
		count := 0
		fa := func() int { countEffect(&count); return count }
		lifted := ioFromIO(fa)
		run := lifted(3)
		assert.Equal(t, 0, count)
		assert.Equal(t, pair.MakePair(3, 1), run())
		assert.Equal(t, 1, count)
	})
}

// N2 doubles an int
func N2(a int) int { return a * 2 }

func TestFromF_MonadMorphism(t *testing.T) {
	f := func(a int) io.IO[string] { return io.Of(ab(a * 3)) }
	for _, s := range []int{0, 8} {
		for _, a := range []int{1, 5} {
			t.Run("preserves of", func(t *testing.T) {
				assert.True(t, ioEq[int](s).Equals(ioOf(a), ioFromIO(io.Of(a))))
			})
			t.Run("preserves chain", func(t *testing.T) {
				m := io.Of(a)
				assert.True(t, ioEq[string](s).Equals(
					ioFromIO(io.MonadChain(m, f)),
					ioChain(ioFromIO(m), func(x int) IoS[string] { return ioFromIO(f(x)) }),
				))
			})
		}
	}

	t.Run("option preserves none", func(t *testing.T) {
		assert.Equal(t, option.None[P[int]](), optFromOption(option.None[int]())(1))
		assert.Equal(t, option.Some(pair.MakePair(1, 2)), optFromOption(option.Some(2))(1))
	})
}

func TestFromState_MonadMorphism(t *testing.T) {
	f := tickK(4)
	idS := func(a int) IdS[int] { return idOf(a) }
	for _, s := range []int{0, 8} {
		t.Run("preserves of", func(t *testing.T) {
			assert.True(t, ioEq[int](s).Equals(ioOf(3), ioFromState(idS(3))))
		})
		t.Run("preserves chain", func(t *testing.T) {
			assert.True(t, ioEq[int](s).Equals(
				ioFromState(idChain(tick(1), f)),
				ioChain(ioFromState(tick(1)), func(a int) IoS[int] { return ioFromState(f(a)) }),
			))
		})
		t.Run("keeps the state transition", func(t *testing.T) {
			assert.Equal(t, tick(9)(s), ioFromState(tick(9))(s)())
		})
	}
}

func TestOption_ShortCircuit(t *testing.T) {
	none := func(int) option.Option[P[int]] { return option.None[P[int]]() }

	t.Run("chain does not call the continuation on none", func(t *testing.T) {
		called := false
		res := optChain(none, func(int) OptS[int] { called = true; return optOf(1) })(0)
		assert.Equal(t, option.None[P[int]](), res)
		assert.False(t, called)
	})

	t.Run("ap does not run the value on a failed function", func(t *testing.T) {
		called := false
		fa := func(s int) option.Option[P[int]] { called = true; return option.Some(pair.MakePair(s, s)) }
		fab := func(int) option.Option[P[func(int) int]] { return option.None[P[func(int) int]]() }
		assert.Equal(t, option.None[P[int]](), optAp(fab, fa)(0))
		assert.Equal(t, option.None[P[int]](), optApC[int, int](fa)(fab)(0))
		assert.False(t, called)
	})

	t.Run("ap fails if the value fails", func(t *testing.T) {
		assert.Equal(t, option.None[P[int]](), optAp(optOf(N2), none)(0))
	})

	t.Run("map keeps none", func(t *testing.T) {
		assert.Equal(t, option.None[P[string]](), optMap(none, ab)(0))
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
