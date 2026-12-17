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

package ioresult

import (
	"errors"
	"strconv"
	"sync"
	"testing"

	"github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/io"
	IORT "github.com/IBM/fp-go/v2/ioresult/testing"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

var errLaws = errors.New("laws")

// counter returns an IOResult that counts its executions and succeeds with a.
func counter[A any](calls *int, a A) IOResult[A] {
	return func() Result[A] {
		countEffect(calls)
		return result.Of(a)
	}
}

func TestMonadLaws_Success(t *testing.T) {
	t.Run("functor, apply, applicative, chain and monad laws", func(t *testing.T) {
		laws := IORT.AssertLaws(t,
			eq.FromStrictEquals[int](),
			eq.FromStrictEquals[string](),
			eq.FromStrictEquals[int](),
			strconv.Itoa,
			utils.StringLen,
		)
		for i := range 5 {
			assert.True(t, laws(i))
		}
	})
}

func TestDerivedLaws_Success(t *testing.T) {
	eqi := FromStrictEquals[int]()
	k := F.Flow2(utils.Double, Of[int])
	h := F.Flow2(N.Add(1), Of[int])

	t.Run("left identity", func(t *testing.T) {
		assert.True(t, eqi.Equals(Chain(k)(Of(3)), k(3)))
	})

	t.Run("right identity", func(t *testing.T) {
		for _, s := range samples() {
			assert.True(t, eqi.Equals(Chain(Of[int])(s), s))
		}
	})

	t.Run("associativity", func(t *testing.T) {
		for _, s := range samples() {
			assert.True(t, eqi.Equals(
				F.Pipe2(s, Chain(k), Chain(h)),
				Chain(F.Flow2(k, Chain(h)))(s),
			))
		}
	})

	t.Run("Map equals Chain of Of", func(t *testing.T) {
		for _, s := range samples() {
			assert.True(t, eqi.Equals(Map(utils.Double)(s), Chain(F.Flow2(utils.Double, Of[int]))(s)))
		}
	})

	t.Run("Ap consistent with Chain", func(t *testing.T) {
		fabs := []IOResult[func(int) int]{Of(utils.Double), Left[func(int) int](errLaws)}
		for _, fab := range fabs {
			for _, s := range samples() {
				viaChain := Chain(func(f func(int) int) IOResult[int] { return Map(f)(s) })(fab)
				assert.True(t, eqi.Equals(Ap[int](s)(fab), viaChain))
				assert.True(t, eqi.Equals(ApSeq[int](s)(fab), viaChain))
			}
		}
	})

	t.Run("ChainFirst keeps original value", func(t *testing.T) {
		assert.Equal(t, result.Of(21), ChainFirst(F.Flow2(strconv.Itoa, Of[string]))(Of(21))())
	})

	t.Run("ApFirst and ApSecond choose correctly", func(t *testing.T) {
		assert.Equal(t, result.Of(1), ApFirst[int](Of("b"))(Of(1))())
		assert.Equal(t, result.Of("b"), ApSecond[int](Of("b"))(Of(1))())
	})

	t.Run("Bind and Let match manual equivalents", func(t *testing.T) {
		setter := F.Curry2(func(b int, a int) int { return a*10 + b })
		assert.True(t, eqi.Equals(Bind(setter, k)(Of(2)), Of(24)))
		assert.True(t, eqi.Equals(Let(setter, utils.Double)(Of(2)), Of(24)))
	})

	t.Run("Fold hits the right branch", func(t *testing.T) {
		fold := Fold(F.Constant1[error](io.Of("left")), F.Flow2(strconv.Itoa, io.Of[string]))
		assert.Equal(t, "1", fold(Of(1))())
		assert.Equal(t, "left", fold(Left[int](errLaws))())
	})

	t.Run("Alt is associative with Left as left identity", func(t *testing.T) {
		for _, a := range samples() {
			for _, b := range samples() {
				for _, c := range samples() {
					sg := AltSemigroup[int]()
					assert.True(t, eqi.Equals(sg.Concat(sg.Concat(a, b), c), sg.Concat(a, sg.Concat(b, c))))
				}
			}
			assert.True(t, eqi.Equals(Alt(F.Constant(a))(Left[int](errLaws)), a))
		}
	})
}

func TestLaziness_EdgeCases(t *testing.T) {
	t.Run("construction does not run effects", func(t *testing.T) {
		calls := 0
		fa := counter(&calls, 1)
		k := func(a int) IOResult[int] { return counter(&calls, a) }
		_ = F.Pipe5(
			fa,
			Map(utils.Double),
			Chain(k),
			ChainFirst(k),
			ApFirst[int](fa),
			Alt(F.Constant(fa)),
		)
		_ = Bracket(fa, k, func(int, Result[int]) IOResult[int] { return fa })
		_ = WithResource[int](fa, k)(k)
		_ = TraverseArray(k)([]int{1, 2, 3})
		_ = Memoize(fa)
		_ = Defer(func() IOResult[int] { countEffect(&calls); return fa })
		assert.Equal(t, 0, calls)
	})
}

func TestShortCircuit_Failure(t *testing.T) {
	t.Run("Left skips subsequent computations", func(t *testing.T) {
		calls := 0
		k := func(a int) IOResult[int] { return counter(&calls, a) }
		res := F.Pipe4(
			Left[int](errLaws),
			Chain(k),
			ChainFirst(k),
			ChainIOK(func(a int) IO[int] { countEffect(&calls); return io.Of(a) }),
			Map(func(a int) int { countEffect(&calls); return a }),
		)()
		assert.Equal(t, result.Left[int](errLaws), res)
		assert.Equal(t, 0, calls)
	})

	t.Run("TraverseArraySeq is applicative: runs every effect, then yields the first Left", func(t *testing.T) {
		calls := 0
		k := func(a int) IOResult[int] {
			return func() Result[int] {
				countEffect(&calls)
				return F.Ternary(N.MoreThan(1), F.Constant1[int](result.Left[int](errLaws)), result.Of[int])(a)
			}
		}
		assert.Equal(t, result.Left[[]int](errLaws), TraverseArraySeq(k)([]int{1, 2, 3, 4})())
		assert.Equal(t, 4, calls)
	})
}

func TestResourceRelease_Integration(t *testing.T) {
	t.Run("Bracket releases on success and failure", func(t *testing.T) {
		for _, use := range []Kleisli[int, int]{Of[int], F.Constant1[int](Left[int](errLaws))} {
			released := 0
			var seen Result[int]
			res := Bracket(Of(1), use, func(_ int, r Result[int]) IOResult[int] {
				released++
				seen = r
				return Of(0)
			})()
			assert.Equal(t, 1, released)
			assert.Equal(t, res, seen)
		}
	})

	t.Run("Bracket does not release when acquire fails", func(t *testing.T) {
		released := 0
		res := Bracket(Left[int](errLaws), Of[int], func(int, Result[int]) IOResult[int] {
			released++
			return Of(0)
		})()
		assert.Equal(t, result.Left[int](errLaws), res)
		assert.Equal(t, 0, released)
	})

	t.Run("WithResource releases exactly once", func(t *testing.T) {
		for _, use := range []Kleisli[int, int]{Of[int], F.Constant1[int](Left[int](errLaws))} {
			released := 0
			release := func(int) IOResult[int] { released++; return Of(0) }
			_ = WithResource[int](Of(1), release)(use)()
			assert.Equal(t, 1, released)
		}
	})
}

func TestEffectsRunOnce_Integration(t *testing.T) {
	t.Run("each run executes the effect exactly once", func(t *testing.T) {
		calls := 0
		fa := F.Pipe2(counter(&calls, 1), Map(utils.Double), Chain(F.Flow2(N.Add(1), Of[int])))
		for i := range 3 {
			assert.Equal(t, result.Of(3), fa())
			assert.Equal(t, i+1, calls)
		}
	})

	t.Run("Memoize runs the effect only once", func(t *testing.T) {
		calls := 0
		fa := Memoize(counter(&calls, 1))
		for range 3 {
			assert.Equal(t, result.Of(1), fa())
		}
		assert.Equal(t, 1, calls)
	})

	t.Run("ApSeq runs function then value effects in order", func(t *testing.T) {
		var order []string
		fab := func() Result[func(int) int] { recordEffect(&order, "f"); return result.Of(utils.Double) }
		fa := func() Result[int] { recordEffect(&order, "a"); return result.Of(2) }
		assert.Equal(t, result.Of(4), ApSeq[int](fa)(fab)())
		assert.Equal(t, []string{"f", "a"}, order)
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
