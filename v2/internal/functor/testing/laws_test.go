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
	FT "github.com/IBM/fp-go/v2/internal/functor/testing"
	"github.com/IBM/fp-go/v2/internal/utils"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

// badFunctor violates the functor laws by discarding every value
type badFunctor[A, B any] struct{}

func (badFunctor[A, B]) Map(func(A) B) func(O.Option[A]) O.Option[B] {
	return F.Constant1[O.Option[A]](O.None[B]())
}

func badMap[A, B any](O.Option[A], func(A) B) O.Option[B] {
	return O.None[B]()
}

// assertViolated checks that a law reports a violation on a mock test
func assertViolated(t *testing.T, law func(*testing.T) bool) {
	mt := new(testing.T)
	assert.False(t, law(mt))
	assert.True(t, mt.Failed())
}

var eqi = O.FromStrictEquals[int]()

func TestFunctorLaws_Success(t *testing.T) {
	t.Run("FunctorAssertLaws holds for option", func(t *testing.T) {
		laws := FT.FunctorAssertLaws(t, eqi, eqi, O.Functor[int, int](), O.Functor[int, string](), O.Functor[int, int](), O.Functor[string, int](), strconv.Itoa, utils.StringLen)
		assert.True(t, laws(O.Some(12)))
		assert.True(t, laws(O.None[int]()))
	})

	t.Run("AssertLaws holds for option", func(t *testing.T) {
		laws := FT.AssertLaws(t, eqi, eqi, O.MonadMap[int, int], O.MonadMap[int, string], O.MonadMap[int, int], O.MonadMap[string, int], strconv.Itoa, utils.StringLen)
		assert.True(t, laws(O.Some(12)))
		assert.True(t, laws(O.None[int]()))
	})
}

func TestFunctorLaws_Failure(t *testing.T) {
	t.Run("identity violation is reported", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return FT.FunctorAssertIdentity(mt, eqi, badFunctor[int, int]{})(O.Some(1))
		})
		assertViolated(t, func(mt *testing.T) bool {
			return FT.AssertIdentity(mt, eqi, badMap[int, int])(O.Some(1))
		})
	})

	t.Run("composition violation is reported", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return FT.FunctorAssertComposition(mt, eqi, O.Functor[int, string](), badFunctor[int, int]{}, O.Functor[string, int](), strconv.Itoa, utils.StringLen)(O.Some(1))
		})
		assertViolated(t, func(mt *testing.T) bool {
			return FT.AssertComposition(mt, eqi, O.MonadMap[int, string], badMap[int, int], O.MonadMap[string, int], strconv.Itoa, utils.StringLen)(O.Some(1))
		})
	})

	t.Run("AssertLaws reports violations", func(t *testing.T) {
		assertViolated(t, func(mt *testing.T) bool {
			return FT.FunctorAssertLaws(mt, eqi, eqi, badFunctor[int, int]{}, O.Functor[int, string](), O.Functor[int, int](), O.Functor[string, int](), strconv.Itoa, utils.StringLen)(O.Some(1))
		})
		assertViolated(t, func(mt *testing.T) bool {
			return FT.AssertLaws(mt, eqi, eqi, badMap[int, int], O.MonadMap[int, string], O.MonadMap[int, int], O.MonadMap[string, int], strconv.Itoa, utils.StringLen)(O.Some(1))
		})
	})
}
