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

package iooption_test

import (
	"strconv"
	"sync"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/io"
	IOO "github.com/IBM/fp-go/v2/iooption"
	IOOT "github.com/IBM/fp-go/v2/iooption/testing"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

// counted returns an IO that increments n each time it is executed
func counted[A any](n *int, a A) io.IO[A] {
	return func() A {
		countEffect(n)
		return a
	}
}

// logged returns an IOOption that appends name to log each time it is executed
func logged[A any](log *[]string, name string, a O.Option[A]) IOO.IOOption[A] {
	return func() O.Option[A] {
		recordEffect(log, name)
		return a
	}
}

func TestMonadLaws_Success(t *testing.T) {
	laws := IOOT.AssertLaws(t,
		EQ.FromStrictEquals[int](),
		EQ.FromStrictEquals[string](),
		EQ.FromStrictEquals[bool](),
		strconv.Itoa,
		func(s string) bool { return len(s) > 1 },
	)
	for i := range 20 {
		assert.True(t, laws(i*7))
	}
}

func TestMonadLaws_EdgeCases(t *testing.T) {
	t.Run("left identity", func(t *testing.T) {
		f := F.Flow2(O.FromPredicate(N.MoreThan(0)), IOO.FromOption[int])
		for i := range 4 {
			n := i - 2
			assert.Equal(t, f(n)(), IOO.Chain(f)(IOO.Of(n))())
		}
	})

	t.Run("right identity on None", func(t *testing.T) {
		assert.Equal(t, O.None[int](), IOO.Chain(IOO.Of[int])(IOO.None[int]())())
	})

	t.Run("associativity on None", func(t *testing.T) {
		f := F.Flow2(utils.Double, IOO.Of[int])
		g := F.Constant1[int](IOO.None[int]())
		left := F.Pipe2(IOO.Of(1), IOO.Chain(f), IOO.Chain(g))
		right := IOO.Chain(F.Flow2(f, IOO.Chain(g)))(IOO.Of(1))
		assert.Equal(t, left(), right())
	})

	t.Run("map equals chain of of", func(t *testing.T) {
		for _, fa := range []IOO.IOOption[int]{IOO.Of(3), IOO.None[int]()} {
			assert.Equal(t, IOO.Map(utils.Double)(fa)(), IOO.Chain(F.Flow2(utils.Double, IOO.Of[int]))(fa)())
		}
	})

	t.Run("ap consistent with chain", func(t *testing.T) {
		fabs := []IOO.IOOption[func(int) int]{IOO.Of(utils.Double), IOO.None[func(int) int]()}
		fas := []IOO.IOOption[int]{IOO.Of(3), IOO.None[int]()}
		for _, fab := range fabs {
			for _, fa := range fas {
				viaChain := IOO.Chain(func(f func(int) int) IOO.IOOption[int] {
					return IOO.Map(f)(fa)
				})(fab)
				assert.Equal(t, viaChain(), IOO.Ap[int](fa)(fab)())
				assert.Equal(t, viaChain(), IOO.ApSeq[int](fa)(fab)())
				assert.Equal(t, viaChain(), IOO.ApPar[int](fa)(fab)())
				assert.Equal(t, viaChain(), IOO.MonadAp(fab, fa)())
			}
		}
	})
}

func TestMorphisms_Success(t *testing.T) {
	f := F.Flow2(utils.Double, io.Of[int])

	t.Run("FromIO preserves Of", func(t *testing.T) {
		assert.Equal(t, IOO.Of(42)(), IOO.FromIO(io.Of(42))())
	})

	t.Run("FromIO preserves Chain", func(t *testing.T) {
		m := io.Of(21)
		assert.Equal(t,
			IOO.FromIO(io.Chain(f)(m))(),
			IOO.Chain(F.Flow2(f, IOO.FromIO[int]))(IOO.FromIO(m))(),
		)
	})

	t.Run("Some preserves Of and Chain", func(t *testing.T) {
		g := F.Flow2(utils.Double, O.Some[int])
		assert.Equal(t, IOO.Of(1)(), IOO.Some(1)())
		assert.Equal(t, IOO.MonadOf(1)(), IOO.Some(1)())
		assert.Equal(t, IOO.Some(O.Chain(g)(O.Some(4)))(), IOO.Some(IOO.Chain(F.Flow2(g, IOO.FromOption[int]))(IOO.Some(4))())())
	})

	t.Run("FromOption preserves Chain", func(t *testing.T) {
		g := O.FromPredicate(N.MoreThan(0))
		for _, o := range []O.Option[int]{O.Some(1), O.Some(-1), O.None[int]()} {
			assert.Equal(t,
				IOO.FromOption(O.Chain(g)(o))(),
				IOO.Chain(F.Flow2(g, IOO.FromOption[int]))(IOO.FromOption(o))(),
			)
		}
	})
}

func TestLaziness_Success(t *testing.T) {
	n := 0
	src := IOO.FromIO(counted(&n, 1))
	calls := 0
	f := func(a int) (int, bool) {
		countEffect(&calls)
		return a, true
	}

	ops := []IOO.IOOption[int]{
		src,
		IOO.Map(utils.Double)(src),
		IOO.MonadMap(src, utils.Double),
		IOO.Chain(IOO.Of[int])(src),
		IOO.MonadChain(src, IOO.Of[int]),
		IOO.ChainFirst(IOO.Of[int])(src),
		IOO.ChainIOK(io.Of[int])(src),
		IOO.ChainFirstIOK(io.Of[int])(src),
		IOO.ChainOptionK(O.Some[int])(src),
		IOO.Ap[int](src)(IOO.Of(utils.Double)),
		IOO.Alt(src)(IOO.None[int]()),
		IOO.MonadAlt(IOO.None[int](), src),
		IOO.Flatten(IOO.Of(src)),
		IOO.Bracket(src, IOO.Of[int], func(int, O.Option[int]) IOO.IOOption[int] { return src }),
		IOO.Optionize1(f)(1),
		IOO.Optionize2(func(a, _ int) (int, bool) { return f(a) })(1, 2),
		IOO.Optionize3(func(a, _, _ int) (int, bool) { return f(a) })(1, 2, 3),
		IOO.Optionize4(func(a, _, _, _ int) (int, bool) { return f(a) })(1, 2, 3, 4),
		IOO.Optionize0(func() (int, bool) { return f(1) })(),
	}
	folded := IOO.Fold(io.Of(0), io.Of[int])(src)

	assert.Equal(t, 0, n, "no IO must run at construction time")
	assert.Equal(t, 0, calls, "no optionized function must run at construction time")

	for _, op := range ops {
		assert.True(t, O.IsSome(op()))
	}
	assert.Equal(t, 1, folded())
	assert.Equal(t, 5, calls)
	assert.Equal(t, 16, n)

	t.Run("re-running re-executes the effect", func(t *testing.T) {
		before := n
		ops[1]()
		ops[1]()
		assert.Equal(t, before+2, n)
	})
}

func TestNoneShortCircuit_Failure(t *testing.T) {
	calls := 0
	k := func(a int) IOO.IOOption[int] {
		countEffect(&calls)
		return IOO.Of(a)
	}
	ik := func(a int) io.IO[int] {
		countEffect(&calls)
		return io.Of(a)
	}
	none := IOO.None[int]()

	results := []IOO.IOOption[int]{
		IOO.Map(func(a int) int { countEffect(&calls); return a })(none),
		IOO.Chain(k)(none),
		IOO.MonadChain(none, k),
		IOO.ChainFirst(k)(none),
		IOO.MonadChainFirst(none, k),
		IOO.ChainIOK(ik)(none),
		IOO.MonadChainIOK(none, ik),
		IOO.ChainFirstIOK(ik)(none),
		IOO.MonadChainFirstIOK(none, ik),
		IOO.TapIOK(ik)(none),
		IOO.ChainOptionK(func(a int) O.Option[int] { countEffect(&calls); return O.Some(a) })(none),
		IOO.Ap[int](IOO.Of(1))(IOO.None[func(int) int]()),
		IOO.Ap[int](none)(IOO.Of(utils.Double)),
		IOO.Bind(func(a int) func(int) int { return F.Constant1[int](a) }, k)(none),
		IOO.Flatten(IOO.None[IOO.IOOption[int]]()),
	}
	for _, r := range results {
		assert.Equal(t, O.None[int](), r())
	}
	assert.Equal(t, 0, calls)

	t.Run("None in the middle of a chain stops the chain", func(t *testing.T) {
		calls = 0
		r := F.Pipe3(
			IOO.Of(1),
			IOO.Chain(k),
			IOO.Chain(F.Constant1[int](none)),
			IOO.Chain(k),
		)
		assert.Equal(t, O.None[int](), r())
		assert.Equal(t, 1, calls)
	})
}

func TestAlt_Success(t *testing.T) {
	n := 0
	second := IOO.FromIO(counted(&n, 2))

	t.Run("Some ignores the alternative", func(t *testing.T) {
		assert.Equal(t, O.Some(1), IOO.Alt(second)(IOO.Of(1))())
		assert.Equal(t, O.Some(1), IOO.MonadAlt(IOO.Of(1), second)())
		assert.Equal(t, 0, n)
	})

	t.Run("None runs the alternative exactly once", func(t *testing.T) {
		assert.Equal(t, O.Some(2), IOO.Alt(second)(IOO.None[int]())())
		assert.Equal(t, 1, n)
		assert.Equal(t, O.Some(2), IOO.MonadAlt(IOO.None[int](), second)())
		assert.Equal(t, 2, n)
	})
}

func TestAlt_EdgeCases(t *testing.T) {
	t.Run("associativity", func(t *testing.T) {
		values := []IOO.IOOption[int]{IOO.Of(1), IOO.Of(2), IOO.None[int]()}
		for _, a := range values {
			for _, b := range values {
				for _, c := range values {
					left := IOO.Alt(c)(IOO.Alt(b)(a))
					right := IOO.Alt(IOO.Alt(c)(b))(a)
					assert.Equal(t, left(), right())
				}
			}
		}
	})

	t.Run("None is the identity", func(t *testing.T) {
		for _, a := range []IOO.IOOption[int]{IOO.Of(1), IOO.None[int]()} {
			assert.Equal(t, a(), IOO.Alt(IOO.None[int]())(a)())
			assert.Equal(t, a(), IOO.Alt(a)(IOO.None[int]())())
		}
	})
}

func TestFold_Success(t *testing.T) {
	onNoneRuns := 0
	onSomeCalls := 0
	onNone := counted(&onNoneRuns, "none")
	onSome := func(a int) io.IO[string] {
		onSomeCalls++
		return io.Of(strconv.Itoa(a))
	}

	t.Run("Some hits onSome", func(t *testing.T) {
		assert.Equal(t, "42", IOO.Fold(onNone, onSome)(IOO.Of(42))())
		assert.Equal(t, 0, onNoneRuns)
		assert.Equal(t, 1, onSomeCalls)
	})

	t.Run("None hits onNone", func(t *testing.T) {
		assert.Equal(t, "none", IOO.Fold(onNone, onSome)(IOO.None[int]())())
		assert.Equal(t, 1, onNoneRuns)
		assert.Equal(t, 1, onSomeCalls)
	})
}

func TestChainFirst_Success(t *testing.T) {
	t.Run("keeps the original value", func(t *testing.T) {
		assert.Equal(t, O.Some(1), IOO.ChainFirst(F.Constant1[int](IOO.Of("x")))(IOO.Of(1))())
		assert.Equal(t, O.Some(1), IOO.MonadChainFirst(IOO.Of(1), F.Constant1[int](IOO.Of("x")))())
		assert.Equal(t, O.Some(1), IOO.ChainFirstIOK(F.Constant1[int](io.Of("x")))(IOO.Of(1))())
		assert.Equal(t, O.Some(1), IOO.MonadTapIOK(IOO.Of(1), F.Constant1[int](io.Of("x")))())
	})

	t.Run("None from the side computation yields None", func(t *testing.T) {
		assert.Equal(t, O.None[int](), IOO.ChainFirst(F.Constant1[int](IOO.None[string]()))(IOO.Of(1))())
	})

	t.Run("ChainFirstConsumer passes the value to the consumer", func(t *testing.T) {
		var seen []int
		r := IOO.ChainFirstConsumer(func(a int) { recordEffect(&seen, a) })(IOO.Of(7))
		assert.Empty(t, seen)
		assert.Equal(t, O.Some(7), r())
		assert.Equal(t, []int{7}, seen)
	})

	t.Run("ChainConsumer yields Void", func(t *testing.T) {
		var seen []int
		r := IOO.ChainConsumer(func(a int) { recordEffect(&seen, a) })(IOO.Of(7))
		assert.Equal(t, O.Some(F.VOID), r())
		assert.Equal(t, []int{7}, seen)
	})
}

func TestEffects_Integration(t *testing.T) {
	t.Run("Chain runs effects once in order", func(t *testing.T) {
		var log []string
		r := F.Pipe2(
			logged(&log, "a", O.Some(1)),
			IOO.Chain(func(int) IOO.IOOption[int] { return logged(&log, "b", O.Some(2)) }),
			IOO.ChainFirst(func(int) IOO.IOOption[int] { return logged(&log, "c", O.Some(3)) }),
		)
		assert.Empty(t, log)
		assert.Equal(t, O.Some(2), r())
		assert.Equal(t, []string{"a", "b", "c"}, log)
	})

	t.Run("ApSeq runs the function first", func(t *testing.T) {
		var log []string
		r := IOO.ApSeq[int](logged(&log, "a", O.Some(1)))(logged(&log, "f", O.Some(utils.Double)))
		assert.Equal(t, O.Some(2), r())
		assert.Equal(t, []string{"f", "a"}, log)
	})

	t.Run("Alt runs first then second", func(t *testing.T) {
		var log []string
		r := IOO.Alt(logged(&log, "b", O.Some(2)))(logged(&log, "a", O.None[int]()))
		assert.Equal(t, O.Some(2), r())
		assert.Equal(t, []string{"a", "b"}, log)
	})

	t.Run("Bracket acquires, uses and releases once", func(t *testing.T) {
		for _, res := range []O.Option[int]{O.Some(1), O.None[int]()} {
			var log []string
			r := IOO.Bracket(
				logged(&log, "acquire", O.Some(0)),
				func(int) IOO.IOOption[int] { return logged(&log, "use", res) },
				func(_ int, b O.Option[int]) IOO.IOOption[int] {
					assert.Equal(t, res, b)
					return logged(&log, "release", O.Some(0))
				},
			)
			assert.Empty(t, log)
			assert.Equal(t, res, r())
			assert.Equal(t, []string{"acquire", "use", "release"}, log)
		}
	})

	t.Run("Bracket does not use or release when acquire is None", func(t *testing.T) {
		var log []string
		r := IOO.WithResource[int, int](
			logged(&log, "acquire", O.None[int]()),
			func(int) IOO.IOOption[int] { return logged(&log, "release", O.Some(0)) },
		)(func(int) IOO.IOOption[int] { return logged(&log, "use", O.Some(1)) })
		assert.Equal(t, O.None[int](), r())
		assert.Equal(t, []string{"acquire"}, log)
	})

	t.Run("Memoize runs the effect once", func(t *testing.T) {
		n := 0
		m := IOO.Memoize(IOO.FromIO(counted(&n, 1)))
		assert.Equal(t, 0, n)
		m()
		m()
		assert.Equal(t, 1, n)
	})

	t.Run("Defer creates a new computation each time", func(t *testing.T) {
		n := 0
		d := IOO.Defer(func() IOO.IOOption[int] {
			n++
			return IOO.Of(n)
		})
		assert.Equal(t, 0, n)
		assert.Equal(t, O.Some(1), d())
		assert.Equal(t, O.Some(2), d())
	})
}

func TestFromEither_Success(t *testing.T) {
	assert.Equal(t, O.Some(1), IOO.FromEither(E.Right[string](1))())
	assert.Equal(t, O.None[int](), IOO.FromEither(E.Left[int]("e"))())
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
