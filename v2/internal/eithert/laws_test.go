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

package eithert

import (
	"strconv"
	"testing"

	ET "github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/identity"
	CL "github.com/IBM/fp-go/v2/internal/chain/testing"
	FL "github.com/IBM/fp-go/v2/internal/functor/testing"
	ML "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/io"
	"github.com/stretchr/testify/assert"
)

// ioE is the EitherT transformer instantiated with IO as the outer monad
type ioE[A any] = io.IO[ET.Either[string, A]]

// idE is the EitherT transformer instantiated with Identity as the outer monad
type idE[A any] = ET.Either[string, A]

func ioOf[A any](a A) ioE[A] {
	return Right(io.Of[ET.Either[string, A]], a)
}

func ioLeft[A any](e string) ioE[A] {
	return Left(io.Of[ET.Either[string, A]], e)
}

func ioMap[A, B any](fa ioE[A], f func(A) B) ioE[B] {
	return MonadMap(io.MonadMap[ET.Either[string, A], ET.Either[string, B]], fa, f)
}

func ioMapC[A, B any](f func(A) B) func(ioE[A]) ioE[B] {
	return Map(io.Map[ET.Either[string, A], ET.Either[string, B]], f)
}

func ioChain[A, B any](fa ioE[A], f func(A) ioE[B]) ioE[B] {
	return MonadChain(io.MonadChain[ET.Either[string, A], ET.Either[string, B]], io.Of[ET.Either[string, B]], fa, f)
}

func ioChainC[A, B any](f func(A) ioE[B]) func(ioE[A]) ioE[B] {
	return Chain(io.Chain[ET.Either[string, A], ET.Either[string, B]], io.Of[ET.Either[string, B]], f)
}

func ioAp[B, A any](fab ioE[func(A) B], fa ioE[A]) ioE[B] {
	return MonadAp(
		io.MonadAp[ET.Either[string, A], ET.Either[string, B]],
		io.MonadMap[ET.Either[string, func(A) B], func(ET.Either[string, A]) ET.Either[string, B]],
		fab, fa)
}

func ioApC[B, A any](fa ioE[A]) func(ioE[func(A) B]) ioE[B] {
	return Ap(
		io.Ap[ET.Either[string, B], ET.Either[string, A]],
		io.Map[ET.Either[string, func(A) B], func(ET.Either[string, A]) ET.Either[string, B]],
		fa)
}

func idOf[A any](a A) idE[A] {
	return Right(identity.Of[idE[A]], a)
}

func idMap[A, B any](fa idE[A], f func(A) B) idE[B] {
	return MonadMap(identity.MonadMap[idE[A], idE[B]], fa, f)
}

func idChain[A, B any](fa idE[A], f func(A) idE[B]) idE[B] {
	return MonadChain(identity.MonadChain[idE[A], idE[B]], identity.Of[idE[B]], fa, f)
}

func idAp[B, A any](fab idE[func(A) B], fa idE[A]) idE[B] {
	return MonadAp(
		identity.MonadAp[idE[B], idE[A]],
		identity.MonadMap[idE[func(A) B], func(idE[A]) idE[B]],
		fab, fa)
}

func ioEq[A comparable]() EQ.Eq[ioE[A]] {
	return io.Eq(ET.FromStrictEquals[string, A]())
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
	eqa := ET.FromStrictEquals[string, int]()
	eqb := ET.FromStrictEquals[string, string]()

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

func TestMonadLaws_Identity_MatchesEither(t *testing.T) {
	// over the identity monad the transformer collapses to plain Either
	for i := range 5 {
		assert.Equal(t, ET.MonadMap(ET.Of[string](i), strconv.Itoa), idMap(idOf(i), strconv.Itoa))
		assert.Equal(t, ET.MonadChain(ET.Of[string](i), F.Flow2(strconv.Itoa, ET.Of[string, string])), idChain(idOf(i), F.Flow2(strconv.Itoa, idOf[string])))
		assert.Equal(t, ET.Left[int]("e"), idMap(ET.Left[int]("e"), utils.Inc))
	}
}

func TestFunctorLaws_Left(t *testing.T) {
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
	assert.True(t, laws(ioLeft[int]("error")))
	assert.True(t, laws(ioOf(42)))
}

func TestChainLaws_Left(t *testing.T) {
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

	for _, fa := range []ioE[int]{ioLeft[int]("error"), ioOf(1), ioOf(-7)} {
		assert.True(t, assoc(fa))
		assert.True(t, rightIdentity(fa))
	}
}

func TestDerivedLaws(t *testing.T) {
	eqi := ioEq[int]()
	f := F.Flow2(utils.Double, ioOf[int])

	t.Run("Map equals Chain composed with Of", func(t *testing.T) {
		for _, fa := range []ioE[int]{ioLeft[int]("e"), ioOf(3)} {
			assert.True(t, eqi.Equals(ioMap(fa, utils.Double), ioChain(fa, f)))
		}
	})

	t.Run("Ap is consistent with Chain", func(t *testing.T) {
		fabs := []ioE[func(int) int]{ioOf(utils.Double), ioLeft[func(int) int]("ef")}
		fas := []ioE[int]{ioOf(3), ioLeft[int]("ea")}
		for _, fab := range fabs {
			for _, fa := range fas {
				viaChain := ioChain(fab, func(g func(int) int) ioE[int] { return ioMap(fa, g) })
				assert.True(t, eqi.Equals(viaChain, ioAp(fab, fa)))
			}
		}
	})

	t.Run("curried variants equal monadic variants", func(t *testing.T) {
		for _, fa := range []ioE[int]{ioLeft[int]("e"), ioOf(3)} {
			assert.True(t, eqi.Equals(ioMap(fa, utils.Inc), ioMapC(utils.Inc)(fa)))
			assert.True(t, eqi.Equals(ioChain(fa, f), ioChainC(f)(fa)))
			assert.True(t, eqi.Equals(ioAp(ioOf(utils.Inc), fa), ioApC[int](fa)(ioOf(utils.Inc))))
		}
	})
}

func TestRightF_MonadMorphism(t *testing.T) {
	eqi := ioEq[int]()
	lift := func(fa io.IO[int]) ioE[int] {
		return RightF(io.MonadMap[int, ET.Either[string, int]], fa)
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

	t.Run("Right equals RightF of Of", func(t *testing.T) {
		assert.True(t, eqi.Equals(Right(io.Of[ET.Either[string, int]], 7), lift(io.Of(7))))
	})

	t.Run("LeftF lifts into Left", func(t *testing.T) {
		left := LeftF(io.MonadMap[string, ET.Either[string, int]], io.Of("boom"))
		assert.Equal(t, ET.Left[int]("boom"), left())
	})
}
