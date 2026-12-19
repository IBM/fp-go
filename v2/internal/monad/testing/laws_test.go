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
	"github.com/IBM/fp-go/v2/internal/monad"
	MT "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/IBM/fp-go/v2/internal/utils"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type optMonad[A, B any] = monad.Monad[A, B, O.Option[A], O.Option[B], O.Option[func(A) B]]

// badOf violates the monad identity laws by never wrapping a value
type badOf[A, B any] struct{ optMonad[A, B] }

func (badOf[A, B]) Of(A) O.Option[A] {
	return O.None[A]()
}

// badChain violates the chain laws by discarding every result of Chain
type badChain[A, B any] struct{ optMonad[A, B] }

func (badChain[A, B]) Chain(func(A) O.Option[B]) func(O.Option[A]) O.Option[B] {
	return F.Constant1[O.Option[A]](O.None[B]())
}

func badMonadChain[A, B any](O.Option[A], func(A) O.Option[B]) O.Option[B] {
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

func monadLaws(t *testing.T, mab optMonad[int, string]) func(int) bool {
	return MT.MonadAssertLaws(t, eqi, eqs, eqi,
		O.Pointed[int](),
		O.Pointed[func(int) int](),
		O.Pointed[func(string) int](),
		O.Pointed[func(func(int) string) string](),
		O.Functor[func(string) int, func(func(int) string) func(int) int](),
		O.Monad[func(int) string, string](),
		O.Monad[func(int) string, func(int) int](),
		O.Monad[int, int](),
		mab,
		O.Monad[int, int](),
		O.Monad[string, int](),
		strconv.Itoa, utils.StringLen)
}

func deprecatedMonadLaws(t *testing.T, chainab func(O.Option[int], func(int) O.Option[string]) O.Option[string]) func(int) bool {
	return MT.AssertLaws(t, eqi, eqs, eqi,
		O.Of[int],
		O.Of[string],
		O.Of[int],
		O.Of[func(int) int],
		O.Of[func(int) string],
		O.Of[func(string) int],
		O.Of[func(func(int) string) string],
		O.MonadMap[int, int],
		O.MonadMap[int, string],
		O.MonadMap[int, int],
		O.MonadMap[string, int],
		O.MonadMap[func(string) int, func(func(int) string) func(int) int],
		O.MonadChain[int, int],
		chainab,
		O.MonadChain[int, int],
		O.MonadChain[string, int],
		O.MonadAp[int, int],
		O.MonadAp[string, int],
		O.MonadAp[int, string],
		O.MonadAp[int, int],
		O.MonadAp[string, func(int) string],
		O.MonadAp[func(int) int, func(int) string],
		strconv.Itoa, utils.StringLen)
}

func TestMonadLaws_Success(t *testing.T) {
	t.Run("MonadAssertLaws holds for option", func(t *testing.T) {
		assert.True(t, monadLaws(t, O.Monad[int, string]())(12))
	})

	t.Run("AssertLaws holds for option", func(t *testing.T) {
		assert.True(t, deprecatedMonadLaws(t, O.MonadChain[int, string])(12))
	})

	t.Run("MonadAssertAssociativity holds for option", func(t *testing.T) {
		laws := MT.MonadAssertAssociativity(t, eqi, O.Pointed[string](), O.Pointed[int](), O.Monad[int, string](), O.Monad[int, int](), O.Monad[string, int](), strconv.Itoa, utils.StringLen)
		assert.True(t, laws(O.Some(12)))
		assert.True(t, laws(O.None[int]()))
	})

	MT.TestMonadLaws(t, "Option", []int{0, 1, 42},
		eqi, eqs, eqi,
		O.Pointed[int](),
		O.Pointed[func(int) int](),
		O.Pointed[func(string) int](),
		O.Pointed[func(func(int) string) string](),
		O.Functor[func(string) int, func(func(int) string) func(int) int](),
		O.Monad[func(int) string, string](),
		O.Monad[func(int) string, func(int) int](),
		O.Monad[int, int](),
		O.Monad[int, string](),
		O.Monad[int, int](),
		O.Monad[string, int](),
		strconv.Itoa, utils.StringLen)
}

func TestMonadLaws_Failure(t *testing.T) {
	t.Run("left identity violation is reported", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return MT.MonadAssertLeftIdentity(mt, eqs, O.Pointed[string](), badOf[int, string]{O.Monad[int, string]()}, strconv.Itoa)(1)
		})
		assertViolated(t, func(mt *testing.T) bool {
			return MT.AssertLeftIdentity(mt, eqs, badOf[int, int]{}.Of, O.Of[string], O.MonadChain[int, string], strconv.Itoa)(1)
		})
	})

	t.Run("right identity violation is reported", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return MT.MonadAssertRightIdentity(mt, eqi, badOf[int, int]{O.Monad[int, int]()})(O.Some(1))
		})
		assertViolated(t, func(mt *testing.T) bool {
			return MT.AssertRightIdentity(mt, eqi, badOf[int, int]{}.Of, O.MonadChain[int, int])(O.Some(1))
		})
	})

	t.Run("associativity violation is reported", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return MT.MonadAssertAssociativity(mt, eqi, O.Pointed[string](), O.Pointed[int](), O.Monad[int, string](), badChain[int, int]{O.Monad[int, int]()}, O.Monad[string, int](), strconv.Itoa, utils.StringLen)(O.Some(1))
		})
	})

	t.Run("AssertLaws reports violations", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return monadLaws(mt, badOf[int, string]{O.Monad[int, string]()})(1)
		})
		assertViolated(t, func(mt *testing.T) bool {
			return deprecatedMonadLaws(mt, badMonadChain[int, string])(1)
		})
	})
}
