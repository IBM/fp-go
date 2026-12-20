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

package semigroup_test

import (
	"strings"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/semigroup"
	ST "github.com/IBM/fp-go/v2/semigroup/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

var strings3 = []string{"", "a", "bc", "def"}

func TestSemigroupLaws_Success(t *testing.T) {
	t.Run("MakeSemigroup", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, semigroup.MakeSemigroup(S.Monoid.Concat))(strings3))
	})
	t.Run("First", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, semigroup.First[string]())(strings3))
	})
	t.Run("Last", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, semigroup.Last[string]())(strings3))
	})
	t.Run("Reverse", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, semigroup.Reverse[string](S.Monoid))(strings3))
	})
	t.Run("Reverse of Reverse", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, semigroup.Reverse(semigroup.Reverse[string](S.Monoid)))(strings3))
	})
	t.Run("ApplySemigroup with Option", func(t *testing.T) {
		sg := semigroup.ApplySemigroup(O.Map[string, func(string) string], O.Ap[string, string], S.Monoid)
		assert.True(t, ST.AssertLaws(t, sg)([]O.Option[string]{O.None[string](), O.Some("a"), O.Some("bc"), O.Some("")}))
	})
	t.Run("ApplySemigroup with Either", func(t *testing.T) {
		sg := semigroup.ApplySemigroup(E.Map[string, string, func(string) string], E.Ap[string, string, string], S.Monoid)
		assert.True(t, ST.AssertLaws(t, sg)([]E.Either[string, string]{E.Left[string]("e1"), E.Left[string]("e2"), E.Right[string]("a"), E.Right[string]("bc")}))
	})
	t.Run("AltSemigroup with Option", func(t *testing.T) {
		sg := semigroup.AltSemigroup(O.Alt[string])
		assert.True(t, ST.AssertLaws(t, sg)([]O.Option[string]{O.None[string](), O.Some("a"), O.Some("bc")}))
	})
	t.Run("ToMagma preserves concat", func(t *testing.T) {
		m := semigroup.ToMagma[string](S.Monoid)
		assert.Equal(t, "ab", m.Concat("a", "b"))
	})
}

func TestSemigroupLaws_Failure(t *testing.T) {
	t.Run("subtraction is not associative", func(t *testing.T) {
		sub := semigroup.MakeSemigroup(func(a, b int) int { return a - b })
		mt := &testing.T{}
		assert.False(t, ST.AssertAssociativity(mt, sub)([]int{1, 2, 3}))
		assert.True(t, mt.Failed())
	})
}

func TestReverse_EdgeCases(t *testing.T) {
	t.Run("swaps arguments", func(t *testing.T) {
		assert.Equal(t, "ba", semigroup.Reverse[string](S.Monoid).Concat("a", "b"))
	})
	t.Run("reverse of First is Last", func(t *testing.T) {
		for _, x := range strings3 {
			for _, y := range strings3 {
				assert.Equal(t, semigroup.Last[string]().Concat(x, y), semigroup.Reverse(semigroup.First[string]()).Concat(x, y))
			}
		}
	})
	t.Run("double reverse is identity", func(t *testing.T) {
		rr := semigroup.Reverse(semigroup.Reverse[string](S.Monoid))
		assert.Equal(t, "ab", rr.Concat("a", "b"))
	})
}

func TestFunctionSemigroup_Laws(t *testing.T) {
	sg := semigroup.FunctionSemigroup[string](S.Monoid)
	fs := []func(string) string{strings.ToUpper, strings.ToLower, S.Format[string]("<%s>")}
	inputs := []string{"", "aB", "xyz"}

	t.Run("associativity pointwise", func(t *testing.T) {
		for _, f := range fs {
			for _, g := range fs {
				for _, h := range fs {
					l, r := sg.Concat(sg.Concat(f, g), h), sg.Concat(f, sg.Concat(g, h))
					for _, x := range inputs {
						assert.Equal(t, l(x), r(x))
					}
				}
			}
		}
	})

	t.Run("combines results in argument order", func(t *testing.T) {
		assert.Equal(t, "ABab", sg.Concat(strings.ToUpper, strings.ToLower)("aB"))
	})

	t.Run("calls each function exactly once per invocation", func(t *testing.T) {
		count := 0
		f := func(s string) int { count++; return len(s) }
		combined := semigroup.FunctionSemigroup[string](N.SemigroupSum[int]()).Concat(f, f)
		assert.Equal(t, 0, count)
		assert.Equal(t, 6, combined("abc"))
		assert.Equal(t, 2, count)
	})
}

func TestConcatAll_EdgeCases(t *testing.T) {
	sum := N.SemigroupSum[int]()

	t.Run("empty input returns the initial value", func(t *testing.T) {
		assert.Equal(t, 10, semigroup.ConcatAll(sum)(10)(nil))
		assert.Equal(t, 10, semigroup.MonadConcatAll(sum)([]int{}, 10))
	})

	t.Run("folds left to right starting with the initial value", func(t *testing.T) {
		assert.Equal(t, "xabc", semigroup.ConcatAll[string](S.Monoid)("x")([]string{"a", "b", "c"}))
		assert.Equal(t, "xabc", semigroup.MonadConcatAll[string](S.Monoid)([]string{"a", "b", "c"}, "x"))
	})

	t.Run("generic variants on custom slice types", func(t *testing.T) {
		type strs []string
		assert.Equal(t, "xab", semigroup.GenericConcatAll[strs, string](S.Monoid)("x")(strs{"a", "b"}))
		assert.Equal(t, "xab", semigroup.GenericMonadConcatAll[strs, string](S.Monoid)(strs{"a", "b"}, "x"))
	})
}
