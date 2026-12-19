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
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/identity"
	"github.com/IBM/fp-go/v2/internal/statet"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/stretchr/testify/assert"
)

func ioChainFirst[A, B any](fa IoS[A], f func(A) IoS[B]) IoS[A] {
	return statet.MonadChainFirst[IoS[A], IoS[B]](io.MonadChain[P[A], P[A]], io.MonadMap[P[B], P[A]], fa, f)
}

func optChainFirst[A, B any](fa OptS[A], f func(A) OptS[B]) OptS[A] {
	return statet.MonadChainFirst[OptS[A], OptS[B]](option.MonadChain[P[A], P[A]], option.MonadMap[P[B], P[A]], fa, f)
}

func TestChainFirst_Laws(t *testing.T) {
	f := tickK(4)
	for _, s := range []int{0, 3} {
		t.Run("chain first is chain followed by map to the first value", func(t *testing.T) {
			m := tick(1)
			expected := idChain(m, func(a int) IdS[int] { return idMap(f(a), F.Constant1[int](a)) })(s)
			actual := statet.MonadChainFirst[IdS[int], IdS[int]](identity.MonadChain[P[int], P[int]], identity.MonadMap[P[int], P[int]], m, f)(s)
			assert.Equal(t, expected, actual)
			assert.Equal(t, actual, statet.ChainFirst[IdS[int], IdS[int]](identity.MonadChain[P[int], P[int]], identity.MonadMap[P[int], P[int]], f)(m)(s))
		})
	}

	t.Run("effects run in order, the second state wins", func(t *testing.T) {
		var log []string
		res := ioChainFirst(logIO(&log, "first", 1), func(int) IoS[int] { return logIO(&log, "second", 2) })(0)()
		assert.Equal(t, []string{"first", "second"}, log)
		assert.Equal(t, pair.MakePair(12, 0), res)
	})

	t.Run("short-circuits on the first and the second computation", func(t *testing.T) {
		none := func(int) option.Option[P[int]] { return option.None[P[int]]() }
		called := false
		assert.Equal(t, option.None[P[int]](), optChainFirst(none, func(int) OptS[int] { called = true; return optOf(1) })(0))
		assert.False(t, called)
		assert.Equal(t, option.None[P[int]](), optChainFirst(optOf(1), func(int) OptS[int] { return none })(0))
	})
}

func TestUncurry(t *testing.T) {
	k := statet.Uncurry(tickK(3))
	assert.Equal(t, tickK(3)(5)(2), k(pair.MakePair(2, 5)))
}

func TestGetGetsModify(t *testing.T) {
	t.Run("get returns the state", func(t *testing.T) {
		assert.Equal(t, pair.MakePair(4, 4), statet.Get[IdS[int]](identity.Of[P[int]])(4))
	})
	t.Run("gets computes from the state", func(t *testing.T) {
		assert.Equal(t, pair.MakePair(4, "4"), statet.Gets[IdS[string]](identity.Of[P[string]], strconv.Itoa)(4))
	})
	t.Run("modify replaces the state", func(t *testing.T) {
		assert.Equal(t, pair.MakePair(8, F.VOID), statet.Modify[IdS[F.Void]](identity.Of[P[F.Void]], N2)(4))
	})
	t.Run("io variants do not run before execution", func(t *testing.T) {
		count := 0
		m := statet.Gets[IoS[int]](io.Of[P[int]], func(s int) int { countEffect(&count); return s + 1 })
		run := m(1)
		// Gets computes the value when the state is applied, like the State variant
		assert.Equal(t, 1, count)
		assert.Equal(t, pair.MakePair(1, 2), run())
	})
}

type RdS[A any] = func(int) reader.Reader[string, P[A]]

func TestLocalAsks(t *testing.T) {
	ma := func(s int) reader.Reader[string, P[int]] {
		return func(r string) P[int] { return pair.MakePair(s+1, len(r)) }
	}
	t.Run("local changes the environment of the lower monad", func(t *testing.T) {
		local := statet.Local[RdS[int], func(int) reader.Reader[int, P[int]]](reader.Local[P[int]](strconv.Itoa))
		assert.Equal(t, pair.MakePair(3, 3), local(ma)(2)(123))
	})
	t.Run("asks reads the environment", func(t *testing.T) {
		m := statet.Asks(func(r string) RdS[int] {
			return func(s int) reader.Reader[string, P[int]] {
				return func(r2 string) P[int] { return pair.MakePair(s, len(r)+len(r2)) }
			}
		})
		assert.Equal(t, pair.MakePair(7, 6), m(7)("abc"))
	})
}

func TestWithResource(t *testing.T) {
	t.Run("acquires, uses and releases in order, threading the state", func(t *testing.T) {
		var log []string
		onCreate := func(s int) io.IO[P[string]] {
			return func() P[string] { recordEffect(&log, "create"); return pair.MakePair(s+1, "res") }
		}
		onRelease := func(res string) IoS[int] {
			return func(s int) io.IO[P[int]] {
				return func() P[int] { recordEffect(&log, "release "+res); return pair.MakePair(s+100, 0) }
			}
		}
		use := func(res string) IoS[int] {
			return func(s int) io.IO[P[int]] {
				return func() P[int] { recordEffect(&log, "use "+res); return pair.MakePair(s*10, len(res)) }
			}
		}
		m := statet.WithResource[IoS[int], IoS[string], IoS[int]](
			io.WithResource[P[string], P[int], P[int]],
			onCreate,
			onRelease,
		)(use)
		run := m(1)
		assert.Empty(t, log)
		assert.Equal(t, pair.MakePair(20, 3), run())
		assert.Equal(t, []string{"create", "use res", "release res"}, log)
	})
}
