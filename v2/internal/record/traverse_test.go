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

package record_test

import (
	"errors"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTR "github.com/IBM/fp-go/v2/internal/record"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type (
	MA = map[string]int
	MS = map[string]string
)

func positive(n int) O.Option[int] {
	return O.FromPredicate(N.MoreThan(0))(n)
}

func traverseOption[A, B any](f func(A) O.Option[B]) func(map[string]A) O.Option[map[string]B] {
	return INTR.Traverse[map[string]A](O.Of[map[string]B], O.Map[map[string]B, func(B) map[string]B], O.Ap[map[string]B, B], f)
}

func traverseEither[A, B any](f func(A) E.Either[error, B]) func(map[string]A) E.Either[error, map[string]B] {
	return INTR.Traverse[map[string]A](E.Of[error, map[string]B], E.Map[error, map[string]B, func(B) map[string]B], E.Ap[map[string]B, error, B], f)
}

func TestTraverse_Success(t *testing.T) {
	of, mp, ap := O.Of[MA], O.Map[MA, func(int) MA], O.Ap[MA, int]
	in := MA{"a": 1, "b": 2, "c": 3}
	double := F.Flow2(positive, O.Map(N.Mul(2)))

	t.Run("maps every value by key", func(t *testing.T) {
		assert.Equal(t, O.Of(MA{"a": 2, "b": 4, "c": 6}), traverseOption(double)(in))
	})

	t.Run("monad, curried and traversable variants agree", func(t *testing.T) {
		exp := traverseOption(double)(in)
		assert.Equal(t, exp, INTR.MonadTraverse(of, mp, ap, in, double))
		assert.Equal(t, exp, INTR.MakeTraversable[MA, MA](of, mp, ap)(double)(in))
	})

	t.Run("with index receives keys", func(t *testing.T) {
		f := func(k string, n int) O.Option[string] { return O.Of(k + "=" + string(rune('0'+n))) }
		ofs, mps, aps := O.Of[MS], O.Map[MS, func(string) MS], O.Ap[MS, string]
		exp := O.Of(MS{"a": "a=1", "b": "b=2", "c": "c=3"})
		assert.Equal(t, exp, INTR.TraverseWithIndex[MA](ofs, mps, aps, f)(in))
		assert.Equal(t, exp, INTR.MonadTraverseWithIndex(ofs, mps, aps, in, f))
	})

	t.Run("calls f once per entry", func(t *testing.T) {
		calls := map[string]int{}
		f := func(k string, n int) O.Option[int] {
			calls[k]++
			return O.Of(n)
		}
		INTR.TraverseWithIndex[MA](of, mp, ap, f)(in)
		assert.Equal(t, MA{"a": 1, "b": 1, "c": 1}, calls)
	})
}

func TestTraverse_Failure(t *testing.T) {
	t.Run("none short-circuits the result", func(t *testing.T) {
		assert.Equal(t, O.None[MA](), traverseOption(positive)(MA{"a": 1, "b": -2, "c": 3}))
	})

	t.Run("left is propagated", func(t *testing.T) {
		err := errors.New("boom")
		f := func(n int) E.Either[error, int] {
			if n == 2 {
				return E.Left[int](err)
			}
			return E.Of[error](n)
		}
		assert.Equal(t, E.Left[MA](err), traverseEither(f)(MA{"a": 1, "b": 2, "c": 3}))
	})
}

func TestTraverse_EdgeCases(t *testing.T) {
	t.Run("empty input yields of empty non-nil map", func(t *testing.T) {
		for _, in := range []MA{nil, {}} {
			res := traverseOption(positive)(in)
			assert.Equal(t, O.Of(MA{}), res)
			m, _ := O.Unwrap(res)
			assert.NotNil(t, m)
		}
	})
}

func TestTraverse_Laws(t *testing.T) {
	of, mp, ap := O.Of[MA], O.Map[MA, func(int) MA], O.Ap[MA, int]
	inputs := []MA{{"a": 1}, {"a": 1, "b": 2, "c": 3}}

	t.Run("traverse with of equals of", func(t *testing.T) {
		for _, in := range inputs {
			assert.Equal(t, O.Of(in), traverseOption(O.Of[int])(in))
			assert.Equal(t, E.Of[error](in), traverseEither(E.Of[error, int])(in))
		}
	})

	t.Run("sequence equals traverse identity", func(t *testing.T) {
		seqs := []map[string]O.Option[int]{{}, {"a": O.Of(1), "b": O.Of(2)}, {"a": O.Of(1), "b": O.None[int]()}}
		for _, in := range seqs {
			assert.Equal(t, traverseOption(F.Identity[O.Option[int]])(in), INTR.Sequence[MA](of, mp, ap, in))
		}
	})
}

func TestReduce_Success(t *testing.T) {
	in := MA{"a": 1, "b": 2, "c": 3}
	sum := func(acc, n int) int { return acc + n }

	assert.Equal(t, 6, INTR.Reduce(in, sum, 0))
	assert.Equal(t, 6, INTR.ReduceRef(in, func(acc int, n *int) int { return acc + *n }, 0))
	keys := func(k string, acc int, _ int) int { return acc + len(k) }
	assert.Equal(t, 3, INTR.ReduceWithIndex(in, keys, 0))
	assert.Equal(t, 9, INTR.ReduceRefWithIndex(in, func(k string, acc int, n *int) int { return acc + len(k) + *n }, 0))
}
