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

package nonempty

import (
	"slices"
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	MT "github.com/IBM/fp-go/v2/internal/monad/testing"
	S "github.com/IBM/fp-go/v2/semigroup"
	ST "github.com/IBM/fp-go/v2/semigroup/testing"
	STR "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func neaEq[A any](e EQ.Eq[A]) EQ.Eq[NonEmptyArray[A]] {
	return EQ.FromEquals(func(l, r NonEmptyArray[A]) bool { return slices.EqualFunc(l, r, e.Equals) })
}

var lawInputs = []NonEmptyArray[int]{Of(1), From(1, 2), From(3, 1, 2), From(5, 4, 3, 2, 1)}

func TestMonadLaws_Success(t *testing.T) {
	laws := MT.AssertLaws(t,
		neaEq(EQ.FromStrictEquals[int]()),
		neaEq(EQ.FromStrictEquals[string]()),
		neaEq(EQ.FromStrictEquals[bool]()),
		Of[int],
		Of[string],
		Of[bool],
		Of[func(int) int],
		Of[func(int) string],
		Of[func(string) bool],
		Of[func(func(int) string) string],
		MonadMap[int, int],
		MonadMap[int, string],
		MonadMap[int, bool],
		MonadMap[string, bool],
		MonadMap[func(string) bool, func(func(int) string) func(int) bool],
		MonadChain[int, int],
		MonadChain[int, string],
		MonadChain[int, bool],
		MonadChain[string, bool],
		MonadAp[int, int],
		MonadAp[string, int],
		MonadAp[bool, string],
		MonadAp[bool, int],
		MonadAp[string, func(int) string],
		MonadAp[func(int) bool, func(int) string],
		strconv.Itoa,
		STR.IsNonEmpty,
	)
	for i := range 5 {
		assert.True(t, laws(i))
	}

	t.Run("associativity with multi-valued kleislis", func(t *testing.T) {
		f := func(n int) NonEmptyArray[int] { return From(n, n+1) }
		g := func(n int) NonEmptyArray[string] { return From(strconv.Itoa(n), "x") }
		for _, as := range lawInputs {
			assert.Equal(t, MonadChain(MonadChain(as, f), g), MonadChain(as, F.Flow2(f, Chain(g))))
		}
	})
}

func TestHeadTailOfLaws_Success(t *testing.T) {
	for i := range 5 {
		assert.Equal(t, i, Head(Of(i)))
		assert.Equal(t, i, Last(Of(i)))
		assert.Equal(t, i, Extract(Of(i)))
		assert.Empty(t, Tail(Of(i)))
		assert.Equal(t, Of(i), From(i))
	}
	for _, as := range lawInputs {
		assert.Equal(t, as, From(Head(as), Tail(as)...))
		assert.Equal(t, as, Prepend(Head(as))(Tail(as)))
		assert.Equal(t, First(as), Head(as))
		assert.Equal(t, as[len(as)-1], Last(as))
		assert.Equal(t, len(as), Size(as))
	}
}

func TestSemigroupLaws_Success(t *testing.T) {
	sg := S.MakeSemigroup(func(l, r NonEmptyArray[int]) NonEmptyArray[int] { return From(Head(l), slices.Concat(Tail(l), r)...) })

	t.Run("concatenation is associative", func(t *testing.T) {
		assert.True(t, ST.AssertLaws(t, sg)(lawInputs))
	})

	t.Run("Fold is a semigroup homomorphism", func(t *testing.T) {
		str := S.MakeSemigroup(func(l, r string) string { return l + r })
		fold := FoldMap[int](str)(strconv.Itoa)
		for _, l := range lawInputs {
			for _, r := range lawInputs {
				assert.Equal(t, str.Concat(fold(l), fold(r)), fold(sg.Concat(l, r)))
			}
		}
	})

	t.Run("Fold equals FoldMap of Identity equals Reduce", func(t *testing.T) {
		sum := S.MakeSemigroup(func(l, r int) int { return l + r })
		for _, as := range lawInputs {
			assert.Equal(t, Fold(sum)(as), FoldMap[int](sum)(F.Identity[int])(as))
			assert.Equal(t, Fold(sum)(as), Reduce(sum.Concat, 0)(as))
			assert.Equal(t, Reduce(sum.Concat, 0)(as), ReduceRight(sum.Concat, 0)(as))
		}
	})
}

func TestFold_EdgeCases(t *testing.T) {
	var log []string
	sg := S.MakeSemigroup(func(l, r string) string {
		log = append(log, "concat("+l+","+r+")")
		return l + r
	})
	f := func(a int) string {
		s := strconv.Itoa(a)
		log = append(log, "f("+s+")")
		return s
	}

	FoldMap[int](sg)(f)(From(1, 2, 3))
	assert.Equal(t, []string{"f(1)", "f(2)", "concat(1,2)", "f(3)", "concat(12,3)"}, log)

	log = nil
	FoldMap[int](sg)(f)(Of(1))
	assert.Equal(t, []string{"f(1)"}, log)

	log = nil
	Fold(sg)(From("a", "b", "c"))
	assert.Equal(t, []string{"concat(a,b)", "concat(ab,c)"}, log)

	t.Run("From copies the variadic data", func(t *testing.T) {
		rest := []int{2, 3}
		as := From(1, rest...)
		rest[0] = 99
		assert.Equal(t, From(1, 2, 3), as)
		assert.Equal(t, 1, cap(From(1)))
		assert.Equal(t, 3, cap(as))
	})

	t.Run("Extend over suffixes", func(t *testing.T) {
		assert.Equal(t, From(3, 2, 1), Extend(Size[int])(From(7, 8, 9)))
	})
}
