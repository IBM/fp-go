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

package iter_test

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTI "github.com/IBM/fp-go/v2/internal/iter"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type Seq[A any] = INTI.Seq[A]

func positive(n int) O.Option[int] {
	return O.FromPredicate(N.MoreThan(0))(n)
}

func traverseOption[A, B any](f func(A) O.Option[B]) func(Seq[A]) O.Option[Seq[B]] {
	return INTI.Traverse[Seq[A]](O.Map[B, Seq[B]], O.Of[Seq[B]], O.Map[Seq[B], func(Seq[B]) Seq[B]], O.Ap[Seq[B], Seq[B]], f)
}

func traverseEither[A, B any](f func(A) E.Either[error, B]) func(Seq[A]) E.Either[error, Seq[B]] {
	return INTI.Traverse[Seq[A]](E.Map[error, B, Seq[B]], E.Of[error, Seq[B]], E.Map[error, Seq[B], func(Seq[B]) Seq[B]], E.Ap[Seq[B], error, Seq[B]], f)
}

func monadTraverseOption[A, B any](as Seq[A], f func(A) O.Option[B]) O.Option[Seq[B]] {
	return INTI.MonadTraverse(O.MonadMap[B, Seq[B]], O.Of[Seq[B]], O.MonadMap[Seq[B], func(Seq[B]) Seq[B]], O.MonadAp[Seq[B], Seq[B]], as, f)
}

// collect turns an optional sequence into an optional slice for comparison
func collect[A any](o O.Option[Seq[A]]) O.Option[[]A] {
	return O.Map(slices.Collect[A])(o)
}

func collectE[A any](e E.Either[error, Seq[A]]) E.Either[error, []A] {
	return E.Map[error](slices.Collect[A])(e)
}

func TestTraverse_Success(t *testing.T) {
	double := F.Flow2(positive, O.Map(N.Mul(2)))
	in := INTI.From(1, 2, 3)

	t.Run("preserves order", func(t *testing.T) {
		assert.Equal(t, O.Of([]int{2, 4, 6}), collect(traverseOption(double)(in)))
	})

	t.Run("monad variant agrees", func(t *testing.T) {
		assert.Equal(t, collect(traverseOption(double)(in)), collect(monadTraverseOption(in, double)))
	})

	t.Run("with index", func(t *testing.T) {
		m := O.ApplicativeMonoid(INTI.Monoid[Seq[string]]())
		fof := O.Map(INTI.Of[Seq[string]])
		f := func(i int, s string) O.Option[string] { return O.Of(fmt.Sprintf("%d:%s", i, s)) }
		abc := INTI.From("a", "b", "c")
		exp := O.Of([]string{"0:a", "1:b", "2:c"})
		assert.Equal(t, exp, collect(INTI.TraverseWithIndex[Seq[string]](fof, m, f)(abc)))
		assert.Equal(t, exp, collect(INTI.MonadTraverseWithIndex(fof, m, abc, f)))
	})

	t.Run("traversal is evaluated eagerly", func(t *testing.T) {
		var calls []int
		f := func(n int) O.Option[int] {
			recordEffect(&calls, n)
			return O.Of(n)
		}
		res := traverseOption(f)(in)
		assert.Equal(t, []int{1, 2, 3}, calls)
		collect(res)
		assert.Equal(t, []int{1, 2, 3}, calls)
	})
}

func TestTraverse_Failure(t *testing.T) {
	t.Run("none short-circuits the result", func(t *testing.T) {
		assert.Equal(t, O.None[Seq[int]](), traverseOption(positive)(INTI.From(1, -2, 3)))
		assert.Equal(t, O.None[Seq[int]](), monadTraverseOption(INTI.From(1, -2, 3), positive))
	})

	t.Run("first left wins", func(t *testing.T) {
		err1, err2 := errors.New("e1"), errors.New("e2")
		f := func(n int) E.Either[error, int] {
			switch n {
			case 1:
				return E.Left[int](err1)
			case 3:
				return E.Left[int](err2)
			}
			return E.Of[error](n)
		}
		assert.Equal(t, E.Left[[]int](err1), collectE(traverseEither(f)(INTI.From(0, 1, 2, 3))))
	})
}

func TestTraverse_EdgeCases(t *testing.T) {
	t.Run("empty input yields of empty sequence", func(t *testing.T) {
		assert.Equal(t, O.Of[[]int](nil), collect(traverseOption(positive)(INTI.From[int]())))
		assert.Equal(t, O.Of[[]int](nil), collect(monadTraverseOption(INTI.From[int](), positive)))
	})
}

func TestTraverse_Laws(t *testing.T) {
	inputs := [][]int{nil, {1}, {1, 2, 3}}

	t.Run("traverse with of equals of", func(t *testing.T) {
		for _, as := range inputs {
			assert.Equal(t, O.Of(as), collect(traverseOption(O.Of[int])(INTI.From(as...))))
			assert.Equal(t, E.Of[error](as), collectE(traverseEither(E.Of[error, int])(INTI.From(as...))))
		}
	})

	t.Run("sequence equals traverse identity", func(t *testing.T) {
		m := O.ApplicativeMonoid(INTI.Monoid[Seq[int]]())
		fof := O.Map(INTI.Of[Seq[int]])
		seqs := [][]O.Option[int]{nil, {O.Of(1), O.Of(2)}, {O.Of(1), O.None[int](), O.Of(3)}}
		for _, as := range seqs {
			exp := collect(traverseOption(F.Identity[O.Option[int]])(INTI.From(as...)))
			assert.Equal(t, exp, collect(INTI.MonadSequence(fof, m, INTI.From(as...))))
			assert.Equal(t, exp, collect(INTI.Sequence[Seq[O.Option[int]]](fof, m)(INTI.From(as...))))
		}
	})
}

func TestTraverseReduce_Success(t *testing.T) {
	sum := func(acc, n int) int { return acc + n }
	of, mp, ap := O.Of[int], O.Map[int, func(int) int], O.Ap[int, int]
	type L = func() O.Option[int]

	t.Run("reduces lazily", func(t *testing.T) {
		calls := 0
		f := func(n int) O.Option[int] {
			countEffect(&calls)
			return positive(n)
		}
		lazy := INTI.TraverseReduce[L, Seq[int]](of, mp, ap, f, sum, 0)(INTI.From(1, 2, 3))
		assert.Equal(t, 0, calls)
		assert.Equal(t, O.Of(6), lazy())
		assert.Equal(t, 3, calls)
	})

	t.Run("variants", func(t *testing.T) {
		assert.Equal(t, O.Of(6), INTI.MonadTraverseReduce[L](of, mp, ap, INTI.From(1, 2, 3), positive, sum, 0)())
		assert.Equal(t, O.None[int](), INTI.MonadTraverseReduce[L](of, mp, ap, INTI.From(1, -2, 3), positive, sum, 0)())
		assert.Equal(t, O.Of(5), INTI.MonadTraverseReduce[L](of, mp, ap, INTI.From[int](), positive, sum, 5)())

		withIndex := func(i, n int) O.Option[int] { return O.Of(i * n) }
		assert.Equal(t, O.Of(8), INTI.TraverseReduceWithIndex[L, Seq[int]](of, mp, ap, withIndex, sum, 0)(INTI.From(1, 2, 3))())
		assert.Equal(t, O.Of(8), INTI.MonadTraverseReduceWithIndex[L](of, mp, ap, INTI.From(1, 2, 3), withIndex, sum, 0)())
	})
}

func TestIter_Success(t *testing.T) {
	type L = func() int
	in := INTI.From(1, 2, 3)

	assert.Equal(t, 6, INTI.MonadReduce[L](in, func(acc, n int) int { return acc + n }, 0)())
	assert.Equal(t, 8, INTI.MonadReduceWithIndex[L](in, func(i, acc, n int) int { return acc + i*n }, 0)())
	assert.Equal(t, []int{1, 2, 3, 1, 2, 3}, slices.Collect(INTI.Concat(in, in)))
	assert.Equal(t, []int{1, 2, 3, 4}, slices.Collect(INTI.MonadAppend(in, 4)))
	assert.Equal(t, []int{1, 2, 3, 4}, slices.Collect(INTI.Append[Seq[int]](4)(in)))
	assert.Equal(t, []int{0, 1, 2, 3}, slices.Collect(INTI.Prepend[Seq[int]](0)(in)))
	assert.Equal(t, []int{42}, slices.Collect(INTI.Of[Seq[int]](42)))
	assert.Empty(t, slices.Collect(INTI.Empty[Seq[int]]()))
	assert.Equal(t, []int{1, 2, 3}, INTI.ToArray[Seq[int], []int](in))
	assert.Equal(t, []int{2, 4, 6}, INTI.MapToArray[Seq[int], []int](N.Mul(2))(in))
	assert.Equal(t, []int{0, 2, 6}, INTI.MapToArrayWithIndex[Seq[int], []int](func(i, n int) int { return i * n })(in))
	assert.Nil(t, INTI.ToArray[Seq[int], []int](INTI.From[int]()))

	m := INTI.Monoid[Seq[int]]()
	assert.Equal(t, []int{1, 2, 3}, slices.Collect(m.Concat(m.Empty(), in)))
}

func TestConcat_EdgeCases(t *testing.T) {
	t.Run("stops early in left", func(t *testing.T) {
		var got []int
		for n := range INTI.Concat(INTI.From(1, 2), INTI.From(3, 4)) {
			got = append(got, n)
			if n == 1 {
				break
			}
		}
		assert.Equal(t, []int{1}, got)
	})

	t.Run("stops early in right", func(t *testing.T) {
		var got []int
		for n := range INTI.Concat(INTI.From(1, 2), INTI.From(3, 4)) {
			got = append(got, n)
			if n == 3 {
				break
			}
		}
		assert.Equal(t, []int{1, 2, 3}, got)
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
