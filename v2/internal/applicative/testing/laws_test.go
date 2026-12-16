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

package testing_test

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/applicative"
	LT "github.com/IBM/fp-go/v2/internal/applicative/testing"
	"github.com/IBM/fp-go/v2/internal/monad"
	"github.com/IBM/fp-go/v2/internal/utils"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type (
	optMonad[A, B any]       = monad.Monad[A, B, O.Option[A], O.Option[B], O.Option[func(A) B]]
	optApplicative[A, B any] = applicative.Applicative[A, B, O.Option[A], O.Option[B], O.Option[func(A) B]]
)

// badAp violates the applicative laws by discarding every result of Ap
type badAp[A, B any] struct{ optMonad[A, B] }

func (badAp[A, B]) Ap(O.Option[A]) func(O.Option[func(A) B]) O.Option[B] {
	return F.Constant1[O.Option[func(A) B]](O.None[B]())
}

// badPointed violates the applicative laws by never wrapping a value
type badPointed[A any] struct{}

func (badPointed[A]) Of(A) O.Option[A] {
	return O.None[A]()
}

func badMonadAp[B, A any](O.Option[func(A) B], O.Option[A]) O.Option[B] {
	return O.None[B]()
}

// assertViolated checks that a law reports a violation on a mock test
func assertViolated(t *testing.T, law func(*testing.T) bool) {
	mt := new(testing.T)
	assert.False(t, law(mt))
	assert.True(t, mt.Failed())
}

var (
	eqi = O.FromStrictEquals[int]()
	eqs = O.FromStrictEquals[string]()
)

func applicativeLaws(t *testing.T, fapaa optApplicative[int, int]) func(int) bool {
	return LT.ApplicativeAssertLaws(t, eqi, eqs, eqi,
		O.Pointed[string](),
		O.Pointed[func(int) int](),
		O.Pointed[func(string) int](),
		O.Pointed[func(func(int) string) string](),
		O.Functor[int, int](),
		O.Functor[func(string) int, func(func(int) string) func(int) int](),
		fapaa,
		O.Monad[int, string](),
		O.Monad[string, int](),
		O.Monad[int, int](),
		O.Monad[func(int) string, string](),
		O.Monad[func(int) string, func(int) int](),
		strconv.Itoa, utils.StringLen)
}

func deprecatedApplicativeLaws(t *testing.T, fapaa func(O.Option[func(int) int], O.Option[int]) O.Option[int]) func(int) bool {
	return LT.AssertLaws(t, eqi, eqs, eqi,
		O.Of[int],
		O.Of[string],
		O.Of[func(int) int],
		O.Of[func(int) string],
		O.Of[func(string) int],
		O.Of[func(func(int) string) string],
		O.MonadMap[int, int],
		O.MonadMap[int, string],
		O.MonadMap[int, int],
		O.MonadMap[string, int],
		O.MonadMap[func(string) int, func(func(int) string) func(int) int],
		fapaa,
		O.MonadAp[string, int],
		O.MonadAp[int, string],
		O.MonadAp[int, int],
		O.MonadAp[string, func(int) string],
		O.MonadAp[func(int) int, func(int) string],
		strconv.Itoa, utils.StringLen)
}

func TestApplicativeLaws_Success(t *testing.T) {
	t.Run("ApplicativeAssertLaws holds for option", func(t *testing.T) {
		assert.True(t, applicativeLaws(t, O.Monad[int, int]())(12))
	})

	t.Run("AssertLaws holds for option", func(t *testing.T) {
		assert.True(t, deprecatedApplicativeLaws(t, O.MonadAp[int, int])(12))
	})
}

func TestApplicativeLaws_Failure(t *testing.T) {
	t.Run("identity violation is reported", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return LT.ApplicativeAssertIdentity(mt, eqi, badAp[int, int]{O.Monad[int, int]()}, O.Pointed[func(int) int]())(O.Some(1))
		})
		assertViolated(t, func(mt *testing.T) bool {
			return LT.AssertIdentity(mt, eqi, O.Of[func(int) int], badMonadAp[int, int])(O.Some(1))
		})
	})

	t.Run("homomorphism violation is reported", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return LT.ApplicativeAssertHomomorphism(mt, eqs, O.Monad[int, string](), badPointed[string]{}, O.Pointed[func(int) string](), strconv.Itoa)(1)
		})
		assertViolated(t, func(mt *testing.T) bool {
			return LT.AssertHomomorphism(mt, eqs, O.Of[int], badPointed[string]{}.Of, O.Of[func(int) string], O.MonadAp[string, int], strconv.Itoa)(1)
		})
	})

	t.Run("interchange violation is reported", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return LT.ApplicativeAssertInterchange(mt, eqs, badAp[int, string]{O.Monad[int, string]()}, O.Monad[func(int) string, string](), O.Pointed[func(func(int) string) string](), strconv.Itoa)(1)
		})
		assertViolated(t, func(mt *testing.T) bool {
			return LT.AssertInterchange(mt, eqs, O.Of[int], O.Of[func(int) string], O.Of[func(func(int) string) string], badMonadAp[string, int], O.MonadAp[string, func(int) string], strconv.Itoa)(1)
		})
	})

	t.Run("AssertLaws reports violations", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return applicativeLaws(mt, badAp[int, int]{O.Monad[int, int]()})(1)
		})
		assertViolated(t, func(mt *testing.T) bool {
			return deprecatedApplicativeLaws(mt, badMonadAp[int, int])(1)
		})
	})
}
