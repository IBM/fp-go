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

package number

import (
	"testing"

	M "github.com/IBM/fp-go/v2/monoid"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	"github.com/IBM/fp-go/v2/ord"
	S "github.com/IBM/fp-go/v2/semigroup"
	"github.com/stretchr/testify/assert"
)

// assertAssociative checks the semigroup associativity law for all triples of data
func assertAssociative[A any](t *testing.T, s S.Semigroup[A], data []A) {
	t.Helper()
	for _, a := range data {
		for _, b := range data {
			for _, c := range data {
				assert.Equal(t, s.Concat(s.Concat(a, b), c), s.Concat(a, s.Concat(b, c)),
					"associativity for %v, %v, %v", a, b, c)
			}
		}
	}
}

// assertMonoidLaws checks associativity and left/right identity for all data
func assertMonoidLaws[A any](t *testing.T, m M.Monoid[A], data []A) {
	t.Helper()
	assertAssociative[A](t, m, data)
	assert.True(t, MT.AssertLaws(t, m)(data))
}

func TestMonoidLaws_Success(t *testing.T) {
	t.Run("MonoidSum int", func(t *testing.T) {
		assertMonoidLaws(t, MonoidSum[int](), []int{-100, -1, 0, 1, 2, 42, 1000})
	})
	t.Run("MonoidSum int8 with overflow", func(t *testing.T) {
		assertMonoidLaws(t, MonoidSum[int8](), []int8{-128, -1, 0, 1, 64, 127})
	})
	t.Run("MonoidSum uint", func(t *testing.T) {
		assertMonoidLaws(t, MonoidSum[uint](), []uint{0, 1, 7, 1 << 40})
	})
	t.Run("MonoidSum float64", func(t *testing.T) {
		assertMonoidLaws(t, MonoidSum[float64](), []float64{-2.5, -0.5, 0, 0.25, 1, 8})
	})
	t.Run("MonoidSum complex128", func(t *testing.T) {
		assertMonoidLaws(t, MonoidSum[complex128](), []complex128{0, 1 + 2i, -0.5i, 3})
	})
	t.Run("MonoidProduct int", func(t *testing.T) {
		assertMonoidLaws(t, MonoidProduct[int](), []int{-5, -1, 0, 1, 2, 10, 42})
	})
	t.Run("MonoidProduct float64", func(t *testing.T) {
		assertMonoidLaws(t, MonoidProduct[float64](), []float64{-2, -0.5, 0, 0.25, 1, 4})
	})
	t.Run("MonoidProduct complex128", func(t *testing.T) {
		assertMonoidLaws(t, MonoidProduct[complex128](), []complex128{0, 1, 1i, 2 - 1i})
	})
	t.Run("SemigroupSum string", func(t *testing.T) {
		assertAssociative(t, SemigroupSum[string](), []string{"", "a", "bc", "def"})
	})
}

func TestMonoidLaws_Integration(t *testing.T) {
	t.Run("monoid empty elements", func(t *testing.T) {
		assert.Equal(t, 0, MonoidSum[int]().Empty())
		assert.Equal(t, 1, MonoidProduct[int]().Empty())
		assert.Equal(t, 0.0, MonoidSum[float64]().Empty())
		assert.Equal(t, 1.0, MonoidProduct[float64]().Empty())
	})

	t.Run("ConcatAll folds with the monoid", func(t *testing.T) {
		assert.Equal(t, 10, M.ConcatAll(MonoidSum[int]())([]int{1, 2, 3, 4}))
		assert.Equal(t, 24, M.ConcatAll(MonoidProduct[int]())([]int{1, 2, 3, 4}))
		assert.Equal(t, 0, M.ConcatAll(MonoidSum[int]())(nil))
		assert.Equal(t, 1, M.ConcatAll(MonoidProduct[int]())(nil))
	})

	t.Run("product distributes over sum", func(t *testing.T) {
		data := []int{-3, 0, 1, 7}
		for _, a := range data {
			for _, b := range data {
				for _, c := range data {
					assert.Equal(t, Prod(a, Sum(b, c)), Sum(Prod(a, b), Prod(a, c)))
				}
			}
		}
	})
}

func TestDerivedOperations_Success(t *testing.T) {
	data := []int{-7, -1, 1, 3, 12}

	t.Run("curried operators agree with the binary ones", func(t *testing.T) {
		for _, a := range data {
			for _, b := range data {
				assert.Equal(t, Sum(a, b), Add(b)(a))
				assert.Equal(t, MagmaSub[int]().Concat(a, b), Sub(b)(a))
				assert.Equal(t, Prod(a, b), Mul(b)(a))
				assert.Equal(t, MagmaDiv[int]().Concat(a, b), Div(b)(a))
				assert.Equal(t, a%b, Mod(b)(a))
			}
		}
	})

	t.Run("Sub inverts Add and Inc is Add one", func(t *testing.T) {
		for _, a := range data {
			for _, b := range data {
				assert.Equal(t, a, Sub(b)(Add(b)(a)))
			}
			assert.Equal(t, Add(1)(a), Inc(a))
		}
	})

	t.Run("division and modulo are consistent", func(t *testing.T) {
		for _, a := range data {
			for _, b := range data {
				assert.Equal(t, a, Sum(Prod(Div(b)(a), b), Mod(b)(a)))
			}
		}
	})

	t.Run("SemigroupSum and SemigroupProduct agree with Sum and Prod", func(t *testing.T) {
		for _, a := range data {
			for _, b := range data {
				assert.Equal(t, Sum(a, b), SemigroupSum[int]().Concat(a, b))
				assert.Equal(t, Prod(a, b), SemigroupProduct[int]().Concat(a, b))
			}
		}
	})
}

func TestOrdConsistency_Success(t *testing.T) {
	o := ord.FromStrictCompare[int]()
	data := []int{-3, -1, 0, 1, 2, 5}

	t.Run("MoreThan and LessThan agree with Ord", func(t *testing.T) {
		for _, a := range data {
			for _, b := range data {
				assert.Equal(t, ord.Gt(o)(a)(b), MoreThan(a)(b))
				assert.Equal(t, ord.Lt(o)(a)(b), LessThan(a)(b))
				assert.Equal(t, MoreThan(a)(b), LessThan(b)(a))
			}
		}
	})

	t.Run("Min and Max agree with Ord and are associative", func(t *testing.T) {
		for _, a := range data {
			for _, b := range data {
				assert.Equal(t, ord.Min(o)(a, b), Min(a, b))
				assert.Equal(t, ord.Max(o)(a, b), Max(a, b))
			}
		}
		assertAssociative(t, S.MakeSemigroup(Min[int]), data)
		assertAssociative(t, S.MakeSemigroup(Max[int]), data)
	})
}

func TestOrdConsistency_EdgeCases(t *testing.T) {
	t.Run("MoreThan and LessThan are false for equal values", func(t *testing.T) {
		assert.False(t, MoreThan(1.5)(1.5))
		assert.False(t, LessThan(1.5)(1.5))
	})

	t.Run("Magmas are not associative", func(t *testing.T) {
		sub := MagmaSub[int]()
		div := MagmaDiv[float64]()
		assert.NotEqual(t, sub.Concat(sub.Concat(10, 4), 3), sub.Concat(10, sub.Concat(4, 3)))
		assert.NotEqual(t, div.Concat(div.Concat(16, 4), 2), div.Concat(16, div.Concat(4, 2)))
	})
}
