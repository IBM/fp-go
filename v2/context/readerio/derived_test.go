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

package readerio

import (
	"context"
	"strconv"
	"testing"
	"time"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/retry"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

type lawsKey struct{}

// run executes a ReaderIO with a context carrying a sample value.
func run[A any](t *testing.T, rio ReaderIO[A]) A {
	return rio(context.WithValue(t.Context(), lawsKey{}, 10))()
}

// askN reads the sample value from the context.
func askN(ctx context.Context) int {
	return ctx.Value(lawsKey{}).(int)
}

func TestMonadLaws_Derived(t *testing.T) {
	f := func(n int) ReaderIO[int] {
		return FromReader(func(ctx context.Context) int { return n + askN(ctx) })
	}
	g := func(n int) ReaderIO[string] { return Of(strconv.Itoa(n)) }
	m := FromReader(askN)

	t.Run("Map equals Chain of Of", func(t *testing.T) {
		assert.Equal(t, run(t, Map(N.Mul(3))(m)), run(t, Chain(F.Flow2(N.Mul(3), Of[int]))(m)))
	})

	t.Run("Ap equals Chain/Map", func(t *testing.T) {
		fab := Of(N.Add(5))
		viaChain := MonadChain(fab, func(h func(int) int) ReaderIO[int] { return MonadMap(m, h) })
		assert.Equal(t, run(t, viaChain), run(t, MonadAp(fab, m)))
		assert.Equal(t, run(t, viaChain), run(t, Ap[int](m)(fab)))
		assert.Equal(t, run(t, viaChain), run(t, ApSeq[int](m)(fab)))
		assert.Equal(t, run(t, viaChain), run(t, ApPar[int](m)(fab)))
	})

	t.Run("Kleisli composition is associative", func(t *testing.T) {
		left := F.Pipe2(m, Chain(f), Chain(g))
		right := Chain(F.Flow2(f, Chain(g)))(m)
		assert.Equal(t, run(t, left), run(t, right))
	})

	t.Run("ChainFirst keeps value and runs effect", func(t *testing.T) {
		var seen []int
		eff := func(n int) ReaderIO[string] {
			return FromIO(func() string { recordEffect(&seen, n); return "" })
		}
		assert.Equal(t, 10, run(t, ChainFirst(eff)(m)))
		assert.Equal(t, []int{10}, seen)
	})

	t.Run("Flap equals Ap of Of", func(t *testing.T) {
		fab := Of(N.Mul(4))
		assert.Equal(t, run(t, Ap[int](Of(3))(fab)), run(t, Flap[int](3)(fab)))
	})
}

func TestMonadAp_Laziness(t *testing.T) {
	t.Run("no effect at construction, both effects run exactly once", func(t *testing.T) {
		fabCount, faCount := 0, 0
		fab := FromIO(func() func(int) int { fabCount++; return N.Add(1) })
		fa := FromIO(func() int { faCount++; return 1 })
		rio := MonadAp(fab, fa)
		assert.Equal(t, 0, fabCount+faCount)
		assert.Equal(t, 2, run(t, rio))
		assert.Equal(t, 1, fabCount)
		assert.Equal(t, 1, faCount)
	})

	t.Run("ApSeq runs the function effect before the value effect", func(t *testing.T) {
		var order []string
		fab := FromIO(func() func(int) int { recordEffect(&order, "fab"); return N.Add(1) })
		fa := FromIO(func() int { recordEffect(&order, "fa"); return 1 })
		assert.Equal(t, 2, run(t, ApSeq[int](fa)(fab)))
		assert.Equal(t, []string{"fab", "fa"}, order)
	})
}

func TestChainConsumer_Success(t *testing.T) {
	var seen []int
	consume := func(n int) { recordEffect(&seen, n) }

	t.Run("ChainConsumer consumes and returns Void", func(t *testing.T) {
		rio := ChainConsumer(consume)(Of(1))
		assert.Empty(t, seen)
		assert.Equal(t, F.VOID, run(t, rio))
		assert.Equal(t, []int{1}, seen)
	})

	t.Run("ChainFirstConsumer consumes and keeps the value", func(t *testing.T) {
		assert.Equal(t, 2, run(t, ChainFirstConsumer(consume)(Of(2))))
		assert.Equal(t, []int{1, 2}, seen)
	})
}

func TestSequenceReader_Success(t *testing.T) {
	ma := Of(reader.Asks(func(s string) int { return len(s) }))
	assert.Equal(t, 3, SequenceReader(ma)("abc")(t.Context())())
}

func TestTraverseReader_Success(t *testing.T) {
	f := func(n int) Reader[string, int] {
		return func(s string) int { return n + len(s) }
	}
	assert.Equal(t, 13, TraverseReader(f)(FromReader(askN))("abc")(context.WithValue(t.Context(), lawsKey{}, 10))())
}

func TestDelay_Success(t *testing.T) {
	start := time.Now()
	assert.Equal(t, 1, run(t, Delay[int](10*time.Millisecond)(Of(1))))
	assert.GreaterOrEqual(t, time.Since(start), 10*time.Millisecond)
}

func TestAfter_Success(t *testing.T) {
	assert.Equal(t, 1, run(t, After[context.Context, error, int](time.Time{})(Of(1))))
}

func TestBreakpoint_EdgeCases(t *testing.T) {
	t.Run("construction does not trap", func(t *testing.T) {
		assert.NotNil(t, Breakpoint[int]()(Of(1)))
	})
}

func TestTailRec_Success(t *testing.T) {
	sum := TailRec(func(n int) ReaderIO[Trampoline[int, int]] {
		return FromReader(func(ctx context.Context) Trampoline[int, int] {
			if n >= askN(ctx) {
				return tailrec.Land[int](n)
			}
			return tailrec.Bounce[int](n + 1)
		})
	})
	assert.Equal(t, 10, run(t, sum(0)))
	assert.Equal(t, 12, run(t, sum(12)))
}

func TestRetrying_Success(t *testing.T) {
	t.Run("retries until check passes", func(t *testing.T) {
		attempts := 0
		action := func(status retry.RetryStatus) ReaderIO[uint] {
			return FromIO(func() uint { attempts++; return status.IterNumber })
		}
		rio := Retrying(retry.LimitRetries(10), action, func(n uint) bool { return n < 3 })
		assert.Equal(t, 0, attempts)
		assert.Equal(t, uint(3), run(t, rio))
		assert.Equal(t, 4, attempts)
	})

	t.Run("stops at the policy limit", func(t *testing.T) {
		action := func(status retry.RetryStatus) ReaderIO[uint] {
			return Of(status.IterNumber)
		}
		rio := Retrying(retry.LimitRetries(2), action, F.Constant1[uint](true))
		assert.Equal(t, uint(2), run(t, rio))
	})
}

func TestFromLazy_EdgeCases(t *testing.T) {
	count := 0
	rio := FromLazy(io.FromImpure(func() { countEffect(&count) }))
	assert.Equal(t, 0, count)
	run(t, rio)
	run(t, rio)
	assert.Equal(t, 2, count)
}
