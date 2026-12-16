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

package eq_test

import (
	"strings"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	EQT "github.com/IBM/fp-go/v2/eq/testing"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/stretchr/testify/assert"
)

var (
	ints    = []int{-3, -1, 0, 1, 2, 2, 7}
	strs    = []string{"", "a", "A", "ab", "AB", "abc", "b"}
	ignCase = EQ.FromEquals(strings.EqualFold)
	byLen   = EQ.ContraMap[int](func(s string) int { return len(s) })(EQ.FromStrictEquals[int]())
)

// forAll3 runs law on every triple of the given values.
func forAll3[A any](data []A, law func(x, y, z A) bool) {
	for _, x := range data {
		for _, y := range data {
			for _, z := range data {
				law(x, y, z)
			}
		}
	}
}

// assertSameEq asserts that two Eq instances agree on every pair of values.
func assertSameEq[A any](t *testing.T, expected, actual EQ.Eq[A], data []A) {
	t.Helper()
	for _, x := range data {
		for _, y := range data {
			assert.Equal(t, expected.Equals(x, y), actual.Equals(x, y), "%v, %v", x, y)
		}
	}
}

func TestEqLaws_Success(t *testing.T) {
	t.Run("FromStrictEquals", func(t *testing.T) {
		forAll3(ints, EQT.AssertLaws(t, EQ.FromStrictEquals[int]()))
	})
	t.Run("FromEquals", func(t *testing.T) {
		forAll3(strs, EQT.AssertLaws(t, ignCase))
	})
	t.Run("Empty", func(t *testing.T) {
		forAll3(strs, EQT.AssertLaws(t, EQ.Empty[string]()))
	})
	t.Run("ContraMap preserves laws", func(t *testing.T) {
		forAll3(strs, EQT.AssertLaws(t, byLen))
	})
	t.Run("Semigroup concat preserves laws", func(t *testing.T) {
		forAll3(strs, EQT.AssertLaws(t, EQ.Semigroup[string]().Concat(ignCase, byLen)))
	})
	t.Run("testing.Eq", func(t *testing.T) {
		forAll3(strs, EQT.AssertLaws(t, EQT.Eq[string]()))
	})
}

func TestEqLaws_Failure(t *testing.T) {
	t.Run("non-reflexive instance is detected", func(t *testing.T) {
		mt := new(testing.T)
		assert.False(t, EQT.AssertLaws(mt, EQ.FromEquals(func(x, y int) bool { return x != y }))(1, 1, 1))
		assert.True(t, mt.Failed())
	})
	t.Run("non-symmetric instance is detected", func(t *testing.T) {
		mt := new(testing.T)
		assert.False(t, EQT.AssertLaws(mt, EQ.FromEquals(func(x, y int) bool { return x <= y }))(1, 2, 3))
		assert.True(t, mt.Failed())
	})
	t.Run("non-transitive instance is detected", func(t *testing.T) {
		mt := new(testing.T)
		near := EQ.FromEquals(func(x, y int) bool { return x-y <= 1 && y-x <= 1 })
		assert.False(t, EQT.AssertLaws(mt, near)(1, 2, 3))
		assert.True(t, mt.Failed())
	})
}

func TestContraMapLaws_Success(t *testing.T) {
	t.Run("identity", func(t *testing.T) {
		assertSameEq(t, ignCase, EQ.ContraMap[string](F.Identity[string])(ignCase), strs)
	})
	t.Run("composition", func(t *testing.T) {
		f := strings.ToUpper
		g := strings.TrimSpace
		assertSameEq(t,
			EQ.ContraMap[string](F.Flow2(g, f))(ignCase),
			EQ.ContraMap[string](g)(EQ.ContraMap[string](f)(ignCase)),
			strs,
		)
	})
}

func TestEqSemigroupLaws_Success(t *testing.T) {
	s := EQ.Semigroup[string]()
	m := EQ.Monoid[string]()
	strict := EQ.FromStrictEquals[string]()
	eqs := []EQ.Eq[string]{ignCase, byLen, strict, EQ.Empty[string]()}

	t.Run("associativity", func(t *testing.T) {
		for _, a := range eqs {
			for _, b := range eqs {
				for _, c := range eqs {
					assertSameEq(t, s.Concat(s.Concat(a, b), c), s.Concat(a, s.Concat(b, c)), strs)
				}
			}
		}
	})
	t.Run("monoid identity", func(t *testing.T) {
		for _, a := range eqs {
			assertSameEq(t, a, m.Concat(a, m.Empty()), strs)
			assertSameEq(t, a, m.Concat(m.Empty(), a), strs)
		}
	})
	t.Run("concat is conjunction", func(t *testing.T) {
		for _, x := range strs {
			for _, y := range strs {
				assert.Equal(t, ignCase.Equals(x, y) && byLen.Equals(x, y), s.Concat(ignCase, byLen).Equals(x, y))
			}
		}
	})
}

func TestEquals_Integration(t *testing.T) {
	t.Run("curried Equals agrees with method", func(t *testing.T) {
		curried := EQ.Equals(ignCase)
		for _, x := range strs {
			for _, y := range strs {
				assert.Equal(t, ignCase.Equals(x, y), curried(x)(y))
			}
		}
	})
}
