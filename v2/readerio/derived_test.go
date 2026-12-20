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
	"sync"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	N "github.com/IBM/fp-go/v2/number"
	T "github.com/IBM/fp-go/v2/tuple"
	"github.com/stretchr/testify/assert"
)

type point struct {
	X int
}

var pointX = L.MakeLens(
	func(p point) int { return p.X },
	func(p point, x int) point { p.X = x; return p },
)

func TestApFirstApSecond_Success(t *testing.T) {
	t.Run("ApFirst keeps the first value and runs both effects in order", func(t *testing.T) {
		tr := &tracer{}
		assert.Equal(t, 1, ApFirst[int](probe(tr, "b", "x"))(probe(tr, "a", 1))(0)())
		assert.Equal(t, 1, MonadApFirst(probe(tr, "a", 1), probe(tr, "b", "x"))(0)())
		assert.ElementsMatch(t, []string{"a:r", "a:io", "b:r", "b:io", "a:r", "a:io", "b:r", "b:io"}, tr.get())
	})

	t.Run("ApSecond keeps the second value", func(t *testing.T) {
		tr := &tracer{}
		assert.Equal(t, "x", ApSecond[int](probe(tr, "b", "x"))(probe(tr, "a", 1))(0)())
		assert.Equal(t, "x", MonadApSecond(probe(tr, "a", 1), probe(tr, "b", "x"))(0)())
		assert.Len(t, tr.get(), 8)
	})
}

func TestLensDoNotation_Success(t *testing.T) {
	start := Of[int](point{X: 1})

	t.Run("ApSL sets the focus", func(t *testing.T) {
		assert.Equal(t, point{X: 5}, ApSL(pointX, Ask[int]())(start)(5)())
	})

	t.Run("BindL passes the focus to f", func(t *testing.T) {
		assert.Equal(t, point{X: 6}, BindL(pointX, F.Flow2(N.Add(5), Of[int, int]))(start)(0)())
	})

	t.Run("LetL and LetToL update the focus", func(t *testing.T) {
		assert.Equal(t, point{X: 2}, LetL[int](pointX, N.Inc[int])(start)(0)())
		assert.Equal(t, point{X: 9}, LetToL[int](pointX, 9)(start)(0)())
		assert.Equal(t, point{X: 9}, LetTo[int](pointX.Set, 9)(start)(0)())
	})
}

func TestBracket_Success(t *testing.T) {
	t.Run("acquire, use and release run in order", func(t *testing.T) {
		tr := &tracer{}
		res := Bracket(
			probe(tr, "acquire", 2),
			kprobe(tr, "use", N.Mul(3)),
			func(a, b int) ReaderIO[int, int] { return probe(tr, "release", a+b) },
		)(0)()
		assert.Equal(t, 6, res)
		assert.Equal(t, []string{
			"acquire:r", "acquire:io", "use:f", "use:r", "use:io", "release:r", "release:io",
		}, tr.get())
	})

	t.Run("WithResource releases after use", func(t *testing.T) {
		tr := &tracer{}
		res := WithResource[int, int, string](probe(tr, "create", 4), kprobe(tr, "release", N.Inc[int]))(kprobe(tr, "use", strconv.Itoa))(0)()
		assert.Equal(t, "4", res)
		assert.Equal(t, []string{"create:r", "create:io", "use:f", "use:r", "use:io", "release:f", "release:r", "release:io"}, tr.get())
	})
}

func TestConsumer_Success(t *testing.T) {
	var seen []int
	consume := func(a int) { recordEffect(&seen, a) }

	assert.Equal(t, F.VOID, ChainConsumer[int](consume)(Of[int](1))(0)())
	assert.Equal(t, 2, ChainFirstConsumer[int](consume)(Of[int](2))(0)())
	assert.Equal(t, []int{1, 2}, seen)
}

func TestFlipTraverse_Success(t *testing.T) {
	t.Run("Traverse swaps the environments", func(t *testing.T) {
		f := func(a int) ReaderIO[string, int] {
			return Asks(F.Flow2(S2Len, N.Add(a)))
		}
		assert.Equal(t, 5, Traverse[int](f)(Asks(N.Mul(2)))("abc")(1)())
	})

	t.Run("TraverseReader swaps the environments", func(t *testing.T) {
		f := func(a int) Reader[string, int] { return F.Flow2(S2Len, N.Add(a)) }
		assert.Equal(t, 5, TraverseReader[int](f)(Asks(N.Mul(2)))("abc")(1)())
	})
}

// S2Len returns the length of a string.
func S2Len(s string) int { return len(s) }

func TestFrom_Success(t *testing.T) {
	assert.Equal(t, 1, From0[func(int) IO[int]](Asks(N.Inc[int]))()(0)())
	assert.Equal(t, 3, From1[func(int, int) IO[int]](func(r, a int) IO[int] { return Of[int](r + a)(r) })(2)(1)())
	assert.Equal(t, 6, From2[func(int, int, int) IO[int]](func(r, a, b int) IO[int] { return Of[int](r + a + b)(r) })(2, 3)(1)())
	assert.Equal(t, 10, From3[func(int, int, int, int) IO[int]](func(r, a, b, c int) IO[int] { return Of[int](r + a + b + c)(r) })(2, 3, 4)(1)())
}

func TestPromap_Success(t *testing.T) {
	assert.Equal(t, "8", Promap(N.Mul(2), strconv.Itoa)(Ask[int]())(4)())
}

func TestSequenceT_Success(t *testing.T) {
	r := Ask[int]()
	assert.Equal(t, T.MakeTuple1(1), SequenceT1(r)(1)())
	assert.Equal(t, T.MakeTuple2(1, "a"), SequenceT2(r, Of[int]("a"))(1)())
	assert.Equal(t, T.MakeTuple3(1, "a", true), SequenceT3(r, Of[int]("a"), Of[int](true))(1)())
	assert.Equal(t, T.MakeTuple4(1, "a", true, 2), SequenceT4(r, Of[int]("a"), Of[int](true), Asks(N.Inc[int]))(1)())
}

func TestWithLock_Success(t *testing.T) {
	tr := &tracer{}
	lock := func() context.CancelFunc {
		tr.add("lock")
		return func() { tr.add("unlock") }
	}
	assert.Equal(t, 1, WithLock[int, int](lock)(probe(tr, "a", 1))(0)())
	assert.Equal(t, []string{"a:r", "lock", "a:io", "unlock"}, tr.get())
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
