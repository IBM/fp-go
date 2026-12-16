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
	AT "github.com/IBM/fp-go/v2/internal/apply/testing"
	"github.com/IBM/fp-go/v2/internal/monad"
	"github.com/IBM/fp-go/v2/internal/utils"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type optMonad[A, B any] = monad.Monad[A, B, O.Option[A], O.Option[B], O.Option[func(A) B]]

// badAp violates the apply laws by discarding every result of Ap
type badAp[A, B any] struct{ optMonad[A, B] }

func (badAp[A, B]) Ap(O.Option[A]) func(O.Option[func(A) B]) O.Option[B] {
	return F.Constant1[O.Option[func(A) B]](O.None[B]())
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

var eqi = O.FromStrictEquals[int]()

func TestApplyLaws_Success(t *testing.T) {
	t.Run("ApplyAssertLaws holds for option", func(t *testing.T) {
		laws := AT.ApplyAssertLaws(t, eqi, eqi,
			O.Pointed[func(int) string](),
			O.Pointed[func(string) int](),
			O.Functor[int, int](),
			O.Functor[func(string) int, func(func(int) string) func(int) int](),
			O.Monad[int, string](),
			O.Monad[string, int](),
			O.Monad[int, int](),
			O.Monad[func(int) string, func(int) int](),
			strconv.Itoa, utils.StringLen)
		assert.True(t, laws(O.Some(12)))
		assert.True(t, laws(O.None[int]()))
	})

	t.Run("AssertLaws holds for option", func(t *testing.T) {
		laws := AT.AssertLaws(t, eqi, eqi,
			O.Of[func(int) string],
			O.Of[func(string) int],
			O.MonadMap[int, int],
			O.MonadMap[int, string],
			O.MonadMap[int, int],
			O.MonadMap[string, int],
			O.MonadMap[func(string) int, func(func(int) string) func(int) int],
			O.MonadAp[string, int],
			O.MonadAp[int, string],
			O.MonadAp[int, int],
			O.MonadAp[func(int) int, func(int) string],
			strconv.Itoa, utils.StringLen)
		assert.True(t, laws(O.Some(12)))
		assert.True(t, laws(O.None[int]()))
	})
}

func TestApplyLaws_Failure(t *testing.T) {
	t.Run("associative composition violation is reported", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return AT.ApplyAssertAssociativeComposition(mt, eqi,
				O.Pointed[func(int) string](),
				O.Pointed[func(string) int](),
				O.Functor[func(string) int, func(func(int) string) func(int) int](),
				O.Monad[int, string](),
				O.Monad[string, int](),
				badAp[int, int]{O.Monad[int, int]()},
				O.Monad[func(int) string, func(int) int](),
				strconv.Itoa, utils.StringLen)(O.Some(1))
		})
		assertViolated(t, func(mt *testing.T) bool {
			return AT.AssertAssociativeComposition(mt, eqi,
				O.Of[func(int) string],
				O.Of[func(string) int],
				O.MonadMap[func(string) int, func(func(int) string) func(int) int],
				O.MonadAp[string, int],
				O.MonadAp[int, string],
				badMonadAp[int, int],
				O.MonadAp[func(int) int, func(int) string],
				strconv.Itoa, utils.StringLen)(O.Some(1))
		})
	})

	t.Run("AssertLaws reports violations", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return AT.ApplyAssertLaws(mt, eqi, eqi,
				O.Pointed[func(int) string](),
				O.Pointed[func(string) int](),
				O.Functor[int, int](),
				O.Functor[func(string) int, func(func(int) string) func(int) int](),
				O.Monad[int, string](),
				O.Monad[string, int](),
				badAp[int, int]{O.Monad[int, int]()},
				O.Monad[func(int) string, func(int) int](),
				strconv.Itoa, utils.StringLen)(O.Some(1))
		})
		assertViolated(t, func(mt *testing.T) bool {
			return AT.AssertLaws(mt, eqi, eqi,
				O.Of[func(int) string],
				O.Of[func(string) int],
				O.MonadMap[int, int],
				O.MonadMap[int, string],
				O.MonadMap[int, int],
				O.MonadMap[string, int],
				O.MonadMap[func(string) int, func(func(int) string) func(int) int],
				O.MonadAp[string, int],
				O.MonadAp[int, string],
				badMonadAp[int, int],
				O.MonadAp[func(int) int, func(int) string],
				strconv.Itoa, utils.StringLen)(O.Some(1))
		})
	})
}
