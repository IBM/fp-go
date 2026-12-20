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

package string

import (
	"testing"

	M "github.com/IBM/fp-go/v2/monoid"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	"github.com/IBM/fp-go/v2/ord"
	S "github.com/IBM/fp-go/v2/semigroup"
	G "github.com/IBM/fp-go/v2/string/generic"
	"github.com/stretchr/testify/assert"
)

var lawData = []string{"", "a", "bc", "def", "a,b", "äö"}

// assertAssociative checks the semigroup associativity law for all triples of data
func assertAssociative(t *testing.T, s S.Semigroup[string]) {
	t.Helper()
	for _, a := range lawData {
		for _, b := range lawData {
			for _, c := range lawData {
				assert.Equal(t, s.Concat(s.Concat(a, b), c), s.Concat(a, s.Concat(b, c)),
					"associativity for %q, %q, %q", a, b, c)
			}
		}
	}
}

// assertMonoidLaws checks associativity and left/right identity for all data
func assertMonoidLaws(t *testing.T, m M.Monoid[string]) {
	t.Helper()
	assertAssociative(t, m)
	assert.True(t, MT.AssertLaws(t, m)(lawData))
}

func TestMonoidLaws_Success(t *testing.T) {
	t.Run("Monoid", func(t *testing.T) {
		assertMonoidLaws(t, Monoid)
		assert.Equal(t, "", Monoid.Empty())
	})

	for _, middle := range []string{"", ",", ", ", "--"} {
		t.Run("IntersperseMonoid "+middle, func(t *testing.T) {
			assertMonoidLaws(t, IntersperseMonoid(middle))
			assert.Equal(t, "", IntersperseMonoid(middle).Empty())
		})
		t.Run("IntersperseSemigroup "+middle, func(t *testing.T) {
			assertAssociative(t, IntersperseSemigroup(middle))
		})
	}

	t.Run("Semigroup", func(t *testing.T) {
		assertAssociative(t, Semigroup)
	})
}

func TestMonoidLaws_Integration(t *testing.T) {
	t.Run("semigroups, monoids and operators agree", func(t *testing.T) {
		for _, a := range lawData {
			for _, b := range lawData {
				assert.Equal(t, a+b, Semigroup.Concat(a, b))
				assert.Equal(t, a+b, Monoid.Concat(a, b))
				assert.Equal(t, a+b, Prepend(a)(b))
				assert.Equal(t, a+b, Append(b)(a))
				assert.Equal(t, Intersperse(",")(a, b), IntersperseMonoid(",").Concat(a, b))
				assert.Equal(t, Intersperse(",")(a, b), IntersperseSemigroup(",").Concat(a, b))
			}
		}
	})

	t.Run("IntersperseMonoid with empty middle is Monoid", func(t *testing.T) {
		for _, a := range lawData {
			for _, b := range lawData {
				assert.Equal(t, Monoid.Concat(a, b), IntersperseMonoid("").Concat(a, b))
			}
		}
	})

	t.Run("ConcatAll of IntersperseMonoid equals Join", func(t *testing.T) {
		data := []string{"a", "b", "c"}
		assert.Equal(t, Join(", ")(data), M.ConcatAll(IntersperseMonoid(", "))(data))
		assert.Equal(t, "abc", M.ConcatAll(Monoid)(data))
	})
}

func TestEqOrdLaws_Success(t *testing.T) {
	t.Run("Eq, Equals and Ord are consistent", func(t *testing.T) {
		ordEq := ord.ToEq(Ord)
		for _, a := range lawData {
			for _, b := range lawData {
				assert.Equal(t, a == b, Eq(a, b))
				assert.Equal(t, Eq(a, b), Equals(a)(b))
				assert.Equal(t, Eq(a, b), Ord.Equals(a, b))
				assert.Equal(t, Eq(a, b), ordEq.Equals(a, b))
				assert.Equal(t, Eq(a, b), Ord.Compare(a, b) == 0)
				assert.Equal(t, Eq(a, b), Eq(b, a))
			}
		}
	})

	t.Run("Ord is antisymmetric and matches the native order", func(t *testing.T) {
		for _, a := range lawData {
			for _, b := range lawData {
				assert.Equal(t, -Ord.Compare(b, a), Ord.Compare(a, b))
				assert.Equal(t, a < b, Ord.Compare(a, b) < 0)
			}
		}
	})

	t.Run("Ord is compatible with concatenation of a common prefix", func(t *testing.T) {
		for _, p := range lawData {
			for _, a := range lawData {
				for _, b := range lawData {
					assert.Equal(t, Ord.Compare(a, b), Ord.Compare(Prepend(p)(a), Prepend(p)(b)))
				}
			}
		}
	})
}

func TestGenericConsistency_Success(t *testing.T) {
	t.Run("string functions agree with string/generic", func(t *testing.T) {
		for _, s := range lawData {
			assert.Equal(t, G.ToBytes(s), ToBytes(s))
			assert.Equal(t, G.ToRunes(s), ToRunes(s))
			assert.Equal(t, G.IsEmpty(s), IsEmpty(s))
			assert.Equal(t, G.IsNonEmpty(s), IsNonEmpty(s))
			assert.Equal(t, G.Size(s), Size(s))
		}
	})

	t.Run("IsEmpty and IsNonEmpty are complementary and match Monoid.Empty", func(t *testing.T) {
		for _, s := range lawData {
			assert.Equal(t, !IsEmpty(s), IsNonEmpty(s))
			assert.Equal(t, Eq(Monoid.Empty(), s), IsEmpty(s))
		}
	})

	t.Run("Size is a monoid homomorphism", func(t *testing.T) {
		for _, a := range lawData {
			for _, b := range lawData {
				assert.Equal(t, Size(a)+Size(b), Size(Monoid.Concat(a, b)))
			}
		}
		assert.Equal(t, 0, Size(Monoid.Empty()))
	})
}
