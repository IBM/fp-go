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

package optiont

import (
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/identity"
	CL "github.com/IBM/fp-go/v2/internal/chain/testing"
	FL "github.com/IBM/fp-go/v2/internal/functor/testing"
	ML "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/io"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

// ioO is the OptionT transformer instantiated with IO as the outer monad
type ioO[A any] = io.IO[O.Option[A]]

// idO is the OptionT transformer instantiated with Identity as the outer monad
type idO[A any] = O.Option[A]

func ioOf[A any](a A) ioO[A] {
	return Of(io.Of[O.Option[A]], a)
}

func ioNone[A any]() ioO[A] {
	return None(io.Of[O.Option[A]])
}

func ioMap[A, B any](fa ioO[A], f func(A) B) ioO[B] {
	return MonadMap(io.MonadMap[O.Option[A], O.Option[B]], fa, f)
}

func ioMapC[A, B any](f func(A) B) func(ioO[A]) ioO[B] {
	return Map(io.Map[O.Option[A], O.Option[B]], f)
}

func ioChain[A, B any](fa ioO[A], f func(A) ioO[B]) ioO[B] {
	return MonadChain(io.MonadChain[O.Option[A], O.Option[B]], io.Of[O.Option[B]], fa, f)
}

func ioChainC[A, B any](f func(A) ioO[B]) func(ioO[A]) ioO[B] {
	return Chain(io.Chain[O.Option[A], O.Option[B]], io.Of[O.Option[B]], f)
}

func ioAp[B, A any](fab ioO[func(A) B], fa ioO[A]) ioO[B] {
	return MonadAp(
		io.MonadAp[O.Option[A], O.Option[B]],
		io.MonadMap[O.Option[func(A) B], func(O.Option[A]) O.Option[B]],
		fab, fa)
}

func ioApC[B, A any](fa ioO[A]) func(ioO[func(A) B]) ioO[B] {
	return Ap(
		io.Ap[O.Option[B], O.Option[A]],
		io.Map[O.Option[func(A) B], func(O.Option[A]) O.Option[B]],
		fa)
}

func idOf[A any](a A) idO[A] {
	return Of(identity.Of[idO[A]], a)
}

func idMap[A, B any](fa idO[A], f func(A) B) idO[B] {
	return MonadMap(identity.MonadMap[idO[A], idO[B]], fa, f)
}

func idChain[A, B any](fa idO[A], f func(A) idO[B]) idO[B] {
	return MonadChain(identity.MonadChain[idO[A], idO[B]], identity.Of[idO[B]], fa, f)
}

func idAp[B, A any](fab idO[func(A) B], fa idO[A]) idO[B] {
	return MonadAp(
		identity.MonadAp[idO[B], idO[A]],
		identity.MonadMap[idO[func(A) B], func(idO[A]) idO[B]],
		fab, fa)
}

func ioEq[A comparable]() EQ.Eq[ioO[A]] {
	return io.Eq(O.FromStrictEquals[A]())
}

func TestMonadLaws_IO(t *testing.T) {
	laws := ML.AssertLaws(t,
		ioEq[int](),
		ioEq[string](),
		ioEq[int](),

		ioOf[int],
		ioOf[string],
		ioOf[int],

		ioOf[func(int) int],
		ioOf[func(int) string],
		ioOf[func(string) int],
		ioOf[func(func(int) string) string],

		ioMap[int, int],
		ioMap[int, string],
		ioMap[int, int],
		ioMap[string, int],

		ioMap[func(string) int, func(func(int) string) func(int) int],

		ioChain[int, int],
		ioChain[int, string],
		ioChain[int, int],
		ioChain[string, int],

		ioAp[int, int],
		ioAp[string, int],
		ioAp[int, string],
		ioAp[int, int],

		ioAp[string, func(int) string],
		ioAp[func(int) int, func(int) string],

		strconv.Itoa,
		utils.StringLen,
	)

	for i := range 10 {
		assert.True(t, laws(i))
	}
}

func TestMonadLaws_Identity(t *testing.T) {
	eqa := O.FromStrictEquals[int]()
	eqb := O.FromStrictEquals[string]()

	laws := ML.AssertLaws(t,
		eqa,
		eqb,
		eqa,

		idOf[int],
		idOf[string],
		idOf[int],

		idOf[func(int) int],
		idOf[func(int) string],
		idOf[func(string) int],
		idOf[func(func(int) string) string],

		idMap[int, int],
		idMap[int, string],
		idMap[int, int],
		idMap[string, int],

		idMap[func(string) int, func(func(int) string) func(int) int],

		idChain[int, int],
		idChain[int, string],
		idChain[int, int],
		idChain[string, int],

		idAp[int, int],
		idAp[string, int],
		idAp[int, string],
		idAp[int, int],

		idAp[string, func(int) string],
		idAp[func(int) int, func(int) string],

		strconv.Itoa,
		utils.StringLen,
	)

	for i := range 10 {
		assert.True(t, laws(i))
	}
}

func TestMonadLaws_Identity_MatchesOption(t *testing.T) {
	// over the identity monad the transformer collapses to plain Option
	for i := range 5 {
		assert.Equal(t, O.MonadMap(O.Of(i), strconv.Itoa), idMap(idOf(i), strconv.Itoa))
		assert.Equal(t, O.MonadChain(O.Of(i), F.Flow2(strconv.Itoa, O.Of[string])), idChain(idOf(i), F.Flow2(strconv.Itoa, idOf[string])))
		assert.Equal(t, O.None[int](), idMap(O.None[int](), utils.Inc))
	}
}

func TestFunctorLaws_None(t *testing.T) {
	laws := FL.AssertLaws(t,
		ioEq[int](),
		ioEq[int](),
		ioMap[int, int],
		ioMap[int, string],
		ioMap[int, int],
		ioMap[string, int],
		strconv.Itoa,
		utils.StringLen,
	)
	assert.True(t, laws(ioNone[int]()))
	assert.True(t, laws(ioOf(42)))
}

func TestChainLaws_None(t *testing.T) {
	assoc := CL.AssertAssociativity(t,
		ioEq[int](),
		ioOf[string],
		ioOf[int],
		ioChain[int, string],
		ioChain[int, int],
		ioChain[string, int],
		strconv.Itoa,
		utils.StringLen,
	)
	rightIdentity := ML.AssertRightIdentity(t, ioEq[int](), ioOf[int], ioChain[int, int])

	for _, fa := range []ioO[int]{ioNone[int](), ioOf(1), ioOf(-7)} {
		assert.True(t, assoc(fa))
		assert.True(t, rightIdentity(fa))
	}
}

func TestDerivedLaws(t *testing.T) {
	eqi := ioEq[int]()
	f := F.Flow2(utils.Double, ioOf[int])

	t.Run("Map equals Chain composed with Of", func(t *testing.T) {
		for _, fa := range []ioO[int]{ioNone[int](), ioOf(3)} {
			assert.True(t, eqi.Equals(ioMap(fa, utils.Double), ioChain(fa, f)))
		}
	})

	t.Run("Ap is consistent with Chain", func(t *testing.T) {
		fabs := []ioO[func(int) int]{ioOf(utils.Double), ioNone[func(int) int]()}
		fas := []ioO[int]{ioOf(3), ioNone[int]()}
		for _, fab := range fabs {
			for _, fa := range fas {
				viaChain := ioChain(fab, func(g func(int) int) ioO[int] { return ioMap(fa, g) })
				assert.True(t, eqi.Equals(viaChain, ioAp(fab, fa)))
			}
		}
	})

	t.Run("curried variants equal monadic variants", func(t *testing.T) {
		for _, fa := range []ioO[int]{ioNone[int](), ioOf(3)} {
			assert.True(t, eqi.Equals(ioMap(fa, utils.Inc), ioMapC(utils.Inc)(fa)))
			assert.True(t, eqi.Equals(ioChain(fa, f), ioChainC(f)(fa)))
			assert.True(t, eqi.Equals(ioAp(ioOf(utils.Inc), fa), ioApC[int](fa)(ioOf(utils.Inc))))
		}
	})
}

func TestOfF_MonadMorphism(t *testing.T) {
	eqi := ioEq[int]()
	lift := func(fa io.IO[int]) ioO[int] {
		return OfF(io.MonadMap[int, O.Option[int]], fa)
	}

	t.Run("preserves Of", func(t *testing.T) {
		for i := range 5 {
			assert.True(t, eqi.Equals(ioOf(i), lift(io.Of(i))))
		}
	})

	t.Run("preserves Chain", func(t *testing.T) {
		f := F.Flow2(utils.Double, io.Of[int])
		for i := range 5 {
			left := lift(io.MonadChain(io.Of(i), f))
			right := ioChain(lift(io.Of(i)), F.Flow2(f, lift))
			assert.True(t, eqi.Equals(left, right))
		}
	})

	t.Run("SomeF equals OfF", func(t *testing.T) {
		for i := range 5 {
			assert.True(t, eqi.Equals(lift(io.Of(i)), SomeF(io.MonadMap[int, O.Option[int]], io.Of(i))))
		}
	})
}
