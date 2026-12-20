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
	CT "github.com/IBM/fp-go/v2/internal/chain/testing"
	"github.com/IBM/fp-go/v2/internal/monad"
	"github.com/IBM/fp-go/v2/internal/utils"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type optMonad[A, B any] = monad.Monad[A, B, O.Option[A], O.Option[B], O.Option[func(A) B]]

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

var eqi = O.FromStrictEquals[int]()

func chainLaws(t *testing.T, chainac optMonad[int, int]) func(O.Option[int]) bool {
	return CT.ChainAssertLaws(t, eqi, eqi,
		O.Pointed[string](),
		O.Pointed[int](),
		O.Pointed[func(int) string](),
		O.Pointed[func(string) int](),
		O.Functor[int, int](),
		O.Functor[func(string) int, func(func(int) string) func(int) int](),
		O.Monad[int, string](),
		chainac,
		O.Monad[string, int](),
		O.Monad[func(int) string, func(int) int](),
		strconv.Itoa, utils.StringLen)
}

func deprecatedChainLaws(t *testing.T, chainac func(O.Option[int], func(int) O.Option[int]) O.Option[int]) func(O.Option[int]) bool {
	return CT.AssertLaws(t, eqi, eqi,
		O.Of[string],
		O.Of[int],
		O.Of[func(int) string],
		O.Of[func(string) int],
		O.MonadMap[int, int],
		O.MonadMap[int, string],
		O.MonadMap[int, int],
		O.MonadMap[string, int],
		O.MonadMap[func(string) int, func(func(int) string) func(int) int],
		O.MonadChain[int, string],
		chainac,
		O.MonadChain[string, int],
		O.MonadAp[string, int],
		O.MonadAp[int, string],
		O.MonadAp[int, int],
		O.MonadAp[func(int) int, func(int) string],
		strconv.Itoa, utils.StringLen)
}

func TestChainLaws_Success(t *testing.T) {
	t.Run("ChainAssertLaws holds for option", func(t *testing.T) {
		laws := chainLaws(t, O.Monad[int, int]())
		assert.True(t, laws(O.Some(12)))
		assert.True(t, laws(O.None[int]()))
	})

	t.Run("AssertLaws holds for option", func(t *testing.T) {
		laws := deprecatedChainLaws(t, O.MonadChain[int, int])
		assert.True(t, laws(O.Some(12)))
		assert.True(t, laws(O.None[int]()))
	})
}

func TestChainLaws_Failure(t *testing.T) {
	t.Run("associativity violation is reported", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return CT.ChainAssertAssociativity(mt, eqi,
				O.Pointed[string](),
				O.Pointed[int](),
				O.Monad[int, string](),
				badChain[int, int]{O.Monad[int, int]()},
				O.Monad[string, int](),
				strconv.Itoa, utils.StringLen)(O.Some(1))
		})
		assertViolated(t, func(mt *testing.T) bool {
			return CT.AssertAssociativity(mt, eqi,
				O.Of[string],
				O.Of[int],
				O.MonadChain[int, string],
				badMonadChain[int, int],
				O.MonadChain[string, int],
				strconv.Itoa, utils.StringLen)(O.Some(1))
		})
	})

	t.Run("AssertLaws reports violations", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return chainLaws(mt, badChain[int, int]{O.Monad[int, int]()})(O.Some(1))
		})
		assertViolated(t, func(mt *testing.T) bool {
			return deprecatedChainLaws(mt, badMonadChain[int, int])(O.Some(1))
		})
	})
}
