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

package monoid_test

import (
	"strings"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/lazy"
	M "github.com/IBM/fp-go/v2/monoid"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	O "github.com/IBM/fp-go/v2/option"
	ST "github.com/IBM/fp-go/v2/semigroup/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

var (
	strData  = []string{"", "a", "bc", "def"}
	intSum   = M.MakeMonoid(func(a, b int) int { return a + b }, 0)
	intSlice = M.MakeMonoid(func(a, b []int) []int { return append(append([]int{}, a...), b...) }, nil)
)

func TestMonoidLaws_Success(t *testing.T) {
	t.Run("MakeMonoid", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, intSum)([]int{-2, 0, 1, 5}))
		assert.True(t, MT.AssertLaws(t, S.Monoid)(strData))
	})
	t.Run("VoidMonoid", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, M.VoidMonoid())([]M.Void{F.VOID}))
	})
	t.Run("Reverse", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, M.Reverse(S.Monoid))(strData))
	})
	t.Run("ApplicativeMonoid with Option", func(t *testing.T) {
		m := M.ApplicativeMonoid(O.Of[string], O.Map[string, func(string) string], O.Ap[string, string], S.Monoid)
		assert.True(t, MT.AssertLaws(t, m)([]O.Option[string]{O.None[string](), O.Some(""), O.Some("a"), O.Some("bc")}))
	})
	t.Run("ApplicativeMonoid with Either", func(t *testing.T) {
		m := M.ApplicativeMonoid(E.Of[string, string], E.Map[string, string, func(string) string], E.Ap[string, string, string], S.Monoid)
		assert.True(t, MT.AssertLaws(t, m)([]E.Either[string, string]{E.Left[string]("e1"), E.Left[string]("e2"), E.Right[string]("a"), E.Right[string]("bc")}))
	})
	t.Run("AltMonoid with Option", func(t *testing.T) {
		m := M.AltMonoid(O.None[string], O.Alt[string])
		assert.True(t, MT.AssertLaws(t, m)([]O.Option[string]{O.None[string](), O.Some(""), O.Some("a"), O.Some("bc")}))
	})
	t.Run("AlternativeMonoid with Option", func(t *testing.T) {
		m := M.AlternativeMonoid(O.Of[string], O.Map[string, func(string) string], O.Ap[string, string], O.Alt[string], S.Monoid)
		// identity only holds for Some values (None combined with the empty value Some("") falls back to Some(""))
		assert.True(t, MT.AssertLaws(t, m)([]O.Option[string]{O.Some(""), O.Some("a"), O.Some("bc")}))
		assert.True(t, ST.AssertAssociativity(t, m)([]O.Option[string]{O.None[string](), O.Some("a"), O.Some("bc")}))
	})
	t.Run("ToSemigroup", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, M.ToSemigroup(S.Monoid))(strData))
	})
}

func TestMonoidLaws_Failure(t *testing.T) {
	t.Run("wrong identity is detected", func(t *testing.T) {
		mt := &testing.T{}
		assert.False(t, MT.AssertLaws(mt, M.MakeMonoid(func(a, b int) int { return a + b }, 1))([]int{1, 2}))
		assert.True(t, mt.Failed())
	})
	t.Run("non associative operation is detected", func(t *testing.T) {
		mt := &testing.T{}
		// 0 is a two sided identity, but subtraction of non zero values is not associative
		op := func(a, b int) int {
			if a == 0 || b == 0 {
				return a + b
			}
			return a - b
		}
		assert.False(t, MT.AssertLaws(mt, M.MakeMonoid(op, 0))([]int{1, 2, 3}))
		assert.True(t, mt.Failed())
	})
}

func TestReverse_Integration(t *testing.T) {
	t.Run("swaps arguments and keeps empty", func(t *testing.T) {
		r := M.Reverse(S.Monoid)
		assert.Equal(t, "ba", r.Concat("a", "b"))
		assert.Equal(t, "", r.Empty())
	})
	t.Run("ConcatAll of Reverse folds in reverse order", func(t *testing.T) {
		assert.Equal(t, "cba", M.ConcatAll(M.Reverse(S.Monoid))([]string{"a", "b", "c"}))
	})
}

func TestFunctionMonoid_Laws(t *testing.T) {
	m := M.FunctionMonoid[string](S.Monoid)
	fs := []func(string) string{m.Empty(), strings.ToUpper, strings.ToLower, S.Format[string]("<%s>")}
	inputs := []string{"", "aB", "xyz"}

	t.Run("identity pointwise", func(t *testing.T) {
		for _, f := range fs {
			for _, x := range inputs {
				assert.Equal(t, f(x), m.Concat(m.Empty(), f)(x))
				assert.Equal(t, f(x), m.Concat(f, m.Empty())(x))
			}
		}
	})

	t.Run("associativity pointwise", func(t *testing.T) {
		for _, f := range fs {
			for _, g := range fs {
				for _, h := range fs {
					l, r := m.Concat(m.Concat(f, g), h), m.Concat(f, m.Concat(g, h))
					for _, x := range inputs {
						assert.Equal(t, l(x), r(x))
					}
				}
			}
		}
	})

	t.Run("empty is the constant empty value", func(t *testing.T) {
		assert.Equal(t, "", m.Empty()("anything"))
	})
}

func TestConcatAll_Success(t *testing.T) {
	t.Run("combines left to right", func(t *testing.T) {
		assert.Equal(t, "abc", M.ConcatAll(S.Monoid)([]string{"a", "b", "c"}))
		assert.Equal(t, "ab", M.ConcatAll(S.Monoid)([]string{"a", "b"}))
	})
	t.Run("Fold agrees with ConcatAll", func(t *testing.T) {
		for _, data := range [][]string{nil, {"a"}, {"a", "b"}, {"a", "b", "c", "d"}} {
			assert.Equal(t, M.ConcatAll(S.Monoid)(data), M.Fold(S.Monoid)(data))
		}
	})
	t.Run("GenericConcatAll on custom slice type", func(t *testing.T) {
		type strs []string
		assert.Equal(t, "abc", M.GenericConcatAll[strs](S.Monoid)(strs{"a", "b", "c"}))
	})
}

func TestConcatAll_EdgeCases(t *testing.T) {
	t.Run("empty input returns Empty", func(t *testing.T) {
		assert.Equal(t, 0, M.ConcatAll(intSum)(nil))
		assert.Equal(t, 0, M.Fold(intSum)([]int{}))
		assert.Equal(t, "", M.ConcatAll(S.Monoid)(nil))
	})

	t.Run("AltMonoid evaluates fzero once at construction", func(t *testing.T) {
		calls := 0
		m := M.AltMonoid(func() O.Option[int] { calls++; return O.None[int]() }, O.Alt[int])
		assert.Equal(t, 1, calls)
		assert.Equal(t, O.None[int](), M.ConcatAll(m)(nil))
		assert.Equal(t, 1, calls)
	})

	t.Run("single element is returned without calling Concat", func(t *testing.T) {
		calls := 0
		m := M.MakeMonoid(func(a, b []int) []int { calls++; return intSlice.Concat(a, b) }, nil)
		single := []int{1, 2}
		result := M.ConcatAll(m)([][]int{single})
		assert.Equal(t, 0, calls)
		assert.Same(t, &single[0], &result[0])
	})

	t.Run("does not start with Empty for non-empty input", func(t *testing.T) {
		m := M.MakeMonoid(S.Monoid.Concat, "<empty>")
		assert.Equal(t, "ab", M.ConcatAll(m)([]string{"a", "b"}))
		assert.Equal(t, "<empty>", M.ConcatAll(m)(nil))
	})

	t.Run("Concat called n-1 times", func(t *testing.T) {
		for n := range 5 {
			calls := 0
			m := M.MakeMonoid(func(a, b int) int { calls++; return a + b }, 0)
			data := make([]int, n+1)
			M.ConcatAll(m)(data)
			assert.Equal(t, n, calls)
		}
	})

	t.Run("lazy default for empty Option fold", func(t *testing.T) {
		m := M.AltMonoid(lazy.Of(O.Some(42)), O.Alt[int])
		assert.Equal(t, O.Some(42), M.Fold(m)(nil))
	})
}
