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

package readeriooption_test

import (
	"strconv"
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	M "github.com/IBM/fp-go/v2/monoid"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	RIOO "github.com/IBM/fp-go/v2/readeriooption"
	RIOOT "github.com/IBM/fp-go/v2/readeriooption/testing"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func TestMonadLaws_Success(t *testing.T) {
	t.Run("monad laws hold with a sample environment", func(t *testing.T) {
		laws := RIOOT.AssertLaws(t,
			EQ.FromStrictEquals[int](),
			EQ.FromStrictEquals[string](),
			EQ.FromStrictEquals[int](),
			strconv.Itoa,
			S.Size,
			"env",
		)
		for i := range 5 {
			assert.True(t, laws(i))
		}
	})
}

func TestMonadLaws_Failure(t *testing.T) {
	eq := RIOOT.Eq(EQ.FromStrictEquals[int](), "env")
	none := RIOO.None[string, int]()
	f := func(n int) RIOO.ReaderIOOption[string, int] { return RIOO.Of[string](n + 1) }

	t.Run("Chain with None is None (left zero)", func(t *testing.T) {
		assert.True(t, eq.Equals(none, RIOO.MonadChain(none, f)))
	})

	t.Run("Map == Chain . Of on None", func(t *testing.T) {
		assert.True(t, eq.Equals(
			RIOO.MonadMap(none, N.Add(1)),
			RIOO.MonadChain(none, F.Flow2(N.Add(1), RIOO.Of[string, int])),
		))
	})

	t.Run("Ap consistent with Chain", func(t *testing.T) {
		fabs := []RIOO.ReaderIOOption[string, func(int) int]{RIOO.Of[string](N.Add(1)), RIOO.None[string, func(int) int]()}
		fas := []RIOO.ReaderIOOption[string, int]{RIOO.Of[string](2), none}
		for _, fab := range fabs {
			for _, fa := range fas {
				viaChain := RIOO.MonadChain(fab, func(g func(int) int) RIOO.ReaderIOOption[string, int] {
					return RIOO.MonadMap(fa, g)
				})
				assert.True(t, eq.Equals(viaChain, RIOO.MonadAp(fab, fa)))
			}
		}
	})
}

func TestMonoidLaws_Success(t *testing.T) {
	eq := RIOOT.Eq(EQ.FromStrictEquals[int](), "env")
	values := A.From(RIOO.Of[string](1), RIOO.None[string, int](), RIOO.Of[string](3))

	assertMonoidLaws := func(t *testing.T, m M.Monoid[RIOO.ReaderIOOption[string, int]], identityValues []RIOO.ReaderIOOption[string, int]) {
		for _, x := range identityValues {
			assert.True(t, eq.Equals(x, m.Concat(m.Empty(), x)), "left identity")
			assert.True(t, eq.Equals(x, m.Concat(x, m.Empty())), "right identity")
		}
		for _, x := range values {
			for _, y := range values {
				for _, z := range values {
					assert.True(t, eq.Equals(m.Concat(m.Concat(x, y), z), m.Concat(x, m.Concat(y, z))), "associativity")
				}
			}
		}
	}

	t.Run("AltMonoid", func(t *testing.T) {
		assertMonoidLaws(t, RIOO.AltMonoid[string, int](), values)
		assert.True(t, eq.Equals(RIOO.Of[string](1), RIOO.AltMonoid[string, int]().Concat(values[0], values[2])))
	})

	t.Run("ApplicativeMonoid", func(t *testing.T) {
		assertMonoidLaws(t, RIOO.ApplicativeMonoid[string](N.MonoidSum[int]()), values)
	})

	t.Run("AlternativeMonoid", func(t *testing.T) {
		// the empty element Of(0) replaces None, so identity only holds for Some values
		assertMonoidLaws(t, RIOO.AlternativeMonoid[string](N.MonoidSum[int]()), A.From(values[0], values[2]))
		m := RIOO.AlternativeMonoid[string](N.MonoidSum[int]())
		assert.True(t, eq.Equals(RIOO.Of[string](0), m.Concat(m.Empty(), values[1])))
	})
}

func TestTraversable_Success(t *testing.T) {
	eq := RIOOT.Eq(A.Eq(EQ.FromStrictEquals[int]()), "env")
	input := A.From(1, 2, 3)

	t.Run("traverse with Of is Of", func(t *testing.T) {
		assert.True(t, eq.Equals(RIOO.Of[string](input), RIOO.TraverseArray(RIOO.Of[string, int])(input)))
	})

	t.Run("traverse short-circuits on None", func(t *testing.T) {
		f := func(n int) RIOO.ReaderIOOption[string, int] {
			return RIOO.FromOption[string](O.FromPredicate(N.LessThan(3))(n))
		}
		assert.True(t, eq.Equals(RIOO.None[string, []int](), RIOO.TraverseArray(f)(input)))
	})

	t.Run("TraverseArrayWithIndex with Of is Of", func(t *testing.T) {
		withIndex := RIOO.TraverseArrayWithIndex(func(_ int, n int) RIOO.ReaderIOOption[string, int] { return RIOO.Of[string](n) })
		assert.True(t, eq.Equals(RIOO.Of[string](input), withIndex(input)))
	})
}
