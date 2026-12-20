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

package generic_test

import (
	"testing"

	AR "github.com/IBM/fp-go/v2/array"
	C "github.com/IBM/fp-go/v2/constant"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	I "github.com/IBM/fp-go/v2/identity"
	N "github.com/IBM/fp-go/v2/number"
	G "github.com/IBM/fp-go/v2/optics/traversal/generic"
	TT "github.com/IBM/fp-go/v2/optics/traversal/testing"
	"github.com/stretchr/testify/assert"
)

type (
	ints = []int
	tr   = G.Traversal[ints, int, ints, int]
)

var (
	eqInts  = AR.Eq(EQ.FromStrictEquals[int]())
	samples = []ints{nil, {}, {1}, {-1, 2, -3, 4}}

	// each modifies every element of an array
	each = G.FromTraversable[tr](AR.MonadMap[int, int])

	// first modifies the first element of an array
	first tr = func(f func(int) int) func(ints) ints {
		return func(as ints) ints {
			if len(as) == 0 {
				return as
			}
			return append(ints{f(as[0])}, as[1:]...)
		}
	}

	constEach = G.FromTraversable[G.Traversal[ints, int, C.Const[ints, ints], C.Const[ints, int]]](
		func(as ints, f func(int) C.Const[ints, int]) C.Const[ints, ints] {
			return C.Make[ints, ints](AR.Flatten(AR.MonadMap(as, F.Flow2(f, C.Unwrap[ints, int]))))
		},
	)
)

func TestFromTraversable_Success(t *testing.T) {
	assert.Equal(t, ints{2, 4}, each(N.Mul(2))(ints{1, 2}))
}

func TestCompose_Success(t *testing.T) {
	nested := G.FromTraversable[G.Traversal[[]ints, ints, []ints, ints]](AR.MonadMap[ints, ints])
	composed := G.Compose[tr, G.Traversal[[]ints, ints, []ints, ints], G.Traversal[[]ints, int, []ints, int]](each)(nested)
	assert.Equal(t, []ints{{2}, {4, 6}}, composed(N.Mul(2))([]ints{{1}, {2, 3}}))
}

func TestFoldMap_Success(t *testing.T) {
	assert.Equal(t, ints{10, 20}, G.FoldMap[ints](F.Flow2(N.Mul(10), AR.Of[int]))(constEach)(ints{1, 2}))
	assert.Equal(t, ints{1, 2}, G.GetAll[ints](ints{1, 2})(constEach))
	assert.Equal(t, ints{1}, G.Fold(G.Traversal[ints, ints, C.Const[ints, ints], C.Const[ints, ints]](F.Identity[func(ints) C.Const[ints, ints]]))(ints{1}))
}

func TestFoldMap_EdgeCases(t *testing.T) {
	assert.Empty(t, G.GetAll[ints](ints{})(constEach))
}

func TestFilter_Success(t *testing.T) {
	positive := G.Filter[ints, ints](I.Of[int], I.Map[int, int])(N.MoreThan(0))(each)
	assert.Equal(t, ints{-1, 4, -3, 8}, positive(N.Mul(2))(ints{-1, 2, -3, 4}))
}

func TestMonoid_Success(t *testing.T) {
	m := G.Monoid[ints, int, ints, int](I.Of[ints], I.Chain[ints, ints])
	t.Run("Empty is the identity", func(t *testing.T) {
		assert.Equal(t, ints{1, 2}, m.Empty()(N.Mul(2))(ints{1, 2}))
	})
	t.Run("Concat applies right then left", func(t *testing.T) {
		assert.Equal(t, ints{4, 4}, m.Concat(each, first)(N.Mul(2))(ints{1, 2}))
		assert.Equal(t, ints{4, 4}, G.Concat[int, int](I.Chain[ints, ints])(first, each)(N.Mul(2))(ints{1, 2}))
	})
	t.Run("Empty with explicit types", func(t *testing.T) {
		assert.Equal(t, ints{1}, G.Empty[int, int](I.Of[ints])(N.Mul(2))(ints{1}))
	})
}

func TestMonoid_Laws(t *testing.T) {
	m := G.Monoid[ints, int, ints, int](I.Of[ints], I.Chain[ints, ints])
	eqTr := func(l, r tr) bool {
		for _, s := range samples {
			if !eqInts.Equals(l(N.Mul(2))(s), r(N.Mul(2))(s)) || !eqInts.Equals(l(N.Add(3))(s), r(N.Add(3))(s)) {
				return false
			}
		}
		return true
	}
	trs := []tr{each, first, m.Empty()}
	for _, a := range trs {
		assert.True(t, eqTr(m.Concat(a, m.Empty()), a), "right identity")
		assert.True(t, eqTr(m.Concat(m.Empty(), a), a), "left identity")
		for _, b := range trs {
			for _, c := range trs {
				assert.True(t, eqTr(m.Concat(m.Concat(a, b), c), m.Concat(a, m.Concat(b, c))), "associativity")
			}
		}
	}
}

func TestTraversal_Laws(t *testing.T) {
	positive := G.Filter[ints, ints](I.Of[int], I.Map[int, int])(N.MoreThan(0))(each)
	m := G.Monoid[ints, int, ints, int](I.Of[ints], I.Chain[ints, ints])
	for _, x := range []tr{each, first, positive, m.Empty()} {
		laws := TT.AssertLaws[ints, int](t, eqInts)(x)
		for _, s := range samples {
			assert.True(t, laws(s, N.Mul(2), N.Add(1)))
		}
	}
}
