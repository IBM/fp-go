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

package array_test

import (
	"errors"
	"fmt"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/array"
	M "github.com/IBM/fp-go/v2/monoid"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func traverseOption[A, B any](f func(A) O.Option[B]) func([]A) O.Option[[]B] {
	return INTA.Traverse[[]A](O.Of[[]B], O.Map[[]B, func(B) []B], O.Ap[[]B, B], f)
}

func traverseOptionWithIndex[A, B any](f func(int, A) O.Option[B]) func([]A) O.Option[[]B] {
	return INTA.TraverseWithIndex[[]A](O.Of[[]B], O.Map[[]B, func(B) []B], O.Ap[[]B, B], f)
}

func traverseEither[A, B any](f func(A) E.Either[error, B]) func([]A) E.Either[error, []B] {
	return INTA.Traverse[[]A](E.Of[error, []B], E.Map[error, []B, func(B) []B], E.Ap[[]B, error, B], f)
}

func sequenceOption[A any](as []O.Option[A]) O.Option[[]A] {
	m := O.ApplicativeMonoid(M.MakeMonoid(INTA.Concat[[]A], nil))
	return INTA.MonadSequence(O.Map(INTA.Of[[]A, A]), m.Empty, m.Concat, as)
}

func positive(n int) O.Option[int] {
	return O.FromPredicate(N.MoreThan(0))(n)
}

func TestTraverse_Success(t *testing.T) {
	t.Run("preserves order", func(t *testing.T) {
		assert.Equal(t, O.Of([]int{2, 4, 6}), traverseOption(F.Flow2(positive, O.Map(N.Mul(2))))([]int{1, 2, 3}))
	})

	t.Run("monad and curried variants agree", func(t *testing.T) {
		as := []int{1, 2, 3}
		assert.Equal(t,
			traverseOption(positive)(as),
			INTA.MonadTraverse(O.Of[[]int], O.Map[[]int, func(int) []int], O.Ap[[]int, int], as, positive),
		)
		assert.Equal(t,
			traverseOption(positive)(as),
			INTA.MakeTraversable[[]int, []int](O.Of[[]int], O.Map[[]int, func(int) []int], O.Ap[[]int, int])(positive)(as),
		)
	})

	t.Run("with index", func(t *testing.T) {
		f := func(i int, s string) O.Option[string] { return O.Of(fmt.Sprintf("%d:%s", i, s)) }
		as := []string{"a", "b", "c"}
		assert.Equal(t, O.Of([]string{"0:a", "1:b", "2:c"}), traverseOptionWithIndex(f)(as))
		assert.Equal(t, traverseOptionWithIndex(f)(as),
			INTA.MonadTraverseWithIndex(O.Of[[]string], O.Map[[]string, func(string) []string], O.Ap[[]string, string], as, f))
	})

	t.Run("calls f once per element in order", func(t *testing.T) {
		var calls []int
		f := func(i int, a int) O.Option[int] {
			calls = append(calls, i)
			return O.Of(a)
		}
		traverseOptionWithIndex(f)([]int{5, 6, 7})
		assert.Equal(t, []int{0, 1, 2}, calls)
	})
}

func TestTraverse_Failure(t *testing.T) {
	t.Run("none short-circuits the result", func(t *testing.T) {
		assert.Equal(t, O.None[[]int](), traverseOption(positive)([]int{1, -2, 3}))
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
		assert.Equal(t, E.Left[[]int](err1), traverseEither(f)([]int{0, 1, 2, 3}))
	})
}

func TestTraverse_EdgeCases(t *testing.T) {
	t.Run("empty input yields of nil", func(t *testing.T) {
		assert.Equal(t, O.Of[[]int](nil), traverseOption(positive)(nil))
		assert.Equal(t, O.Of[[]int](nil), traverseOption(positive)([]int{}))
		assert.Equal(t, O.Of[[]string](nil), traverseOptionWithIndex(func(int, string) O.Option[string] { return O.None[string]() })(nil))
	})
}

func TestTraverse_Laws(t *testing.T) {
	inputs := [][]int{nil, {1}, {1, 2, 3}, {3, 2, 1, 0}}

	t.Run("traverse with of equals of", func(t *testing.T) {
		for _, as := range inputs[1:] {
			assert.Equal(t, O.Of(as), traverseOption(O.Of[int])(as))
			assert.Equal(t, E.Of[error](as), traverseEither(E.Of[error, int])(as))
		}
	})

	t.Run("sequence equals traverse identity", func(t *testing.T) {
		seqs := [][]O.Option[int]{nil, {O.Of(1)}, {O.Of(1), O.Of(2), O.Of(3)}, {O.Of(1), O.None[int](), O.Of(3)}}
		for _, as := range seqs {
			assert.Equal(t, traverseOption(F.Identity[O.Option[int]])(as), sequenceOption(as))
		}
	})
}

func TestSequence_Success(t *testing.T) {
	m := O.ApplicativeMonoid(M.MakeMonoid(INTA.Concat[[]int], nil))
	as := []O.Option[int]{O.Of(1), O.Of(2), O.Of(3), O.Of(4), O.Of(5)}
	exp := O.Of([]int{1, 2, 3, 4, 5})

	assert.Equal(t, exp, INTA.Sequence[[]O.Option[int]](O.Map(INTA.Of[[]int, int]), m.Empty, m.Concat)(as))
	assert.Equal(t, exp, INTA.SequenceSegment(O.Map(INTA.Of[[]int, int]), m.Empty(), m.Concat)(as))
	assert.Equal(t, O.Of([]int{2, 3}), INTA.MonadSequenceSegment(O.Map(INTA.Of[[]int, int]), m.Empty, m.Concat, as, 1, 3))
	assert.Equal(t, O.None[[]int](), sequenceOption([]O.Option[int]{O.Of(1), O.None[int]()}))
	assert.Equal(t, O.Of[[]int](nil), INTA.SequenceSegment(O.Map(INTA.Of[[]int, int]), m.Empty(), m.Concat)(nil))
}

func TestSequenceSegment_Order(t *testing.T) {
	// the divide-and-conquer strategy must combine segments left to right
	concat := func(l, r string) string { return "(" + l + r + ")" }
	as := []string{"a", "b", "c", "d", "e"}
	exp := INTA.MonadSequenceSegment(F.Identity[string], F.Constant(""), concat, as, 0, len(as))
	assert.Equal(t, "((ab)(c(de)))", exp)
	assert.Equal(t, exp, INTA.SequenceSegment(F.Identity[string], "", concat)(as))
	assert.Equal(t, exp, INTA.MonadSequence(F.Identity[string], F.Constant(""), concat, as))
}

func TestTraverseReduce_Success(t *testing.T) {
	sum := func(acc, n int) int { return acc + n }
	of, mp, ap := O.Of[int], O.Map[int, func(int) int], O.Ap[int, int]

	assert.Equal(t, O.Of(6), INTA.TraverseReduce[[]int](of, mp, ap, positive, sum, 0)([]int{1, 2, 3}))
	assert.Equal(t, O.Of(6), INTA.MonadTraverseReduce(of, mp, ap, []int{1, 2, 3}, positive, sum, 0))
	assert.Equal(t, O.None[int](), INTA.TraverseReduce[[]int](of, mp, ap, positive, sum, 0)([]int{1, -2, 3}))
	assert.Equal(t, O.Of(10), INTA.TraverseReduce[[]int](of, mp, ap, positive, sum, 10)(nil))

	withIndex := func(i, n int) O.Option[int] { return O.Of(i * n) }
	// 0*1 + 1*2 + 2*3
	assert.Equal(t, O.Of(8), INTA.TraverseReduceWithIndex[[]int](of, mp, ap, withIndex, sum, 0)([]int{1, 2, 3}))
	assert.Equal(t, O.Of(8), INTA.MonadTraverseReduceWithIndex(of, mp, ap, []int{1, 2, 3}, withIndex, sum, 0))
}
