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

package result

import (
	"errors"
	"strconv"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/internal/utils"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/stretchr/testify/assert"
)

// characterisation tests: every function of result must behave exactly like
// the corresponding function of either specialised to error.

var errDelegation = errors.New("delegation")

func delegationInputs() []Result[int] {
	return []Result[int]{Right(-1), Right(0), Right(42), Left[int](errDelegation)}
}

type delegationState struct {
	X int
}

var delegationLens = common.MakeLens(
	func(s delegationState) int { return s.X },
	func(s delegationState, x int) delegationState { s.X = x; return s },
)

func TestDelegation_Success(t *testing.T) {
	positive := func(n int) Result[int] {
		if n > 0 {
			return Right(n * 2)
		}
		return Left[int](errDelegation)
	}

	t.Run("core", func(t *testing.T) {
		for _, r := range delegationInputs() {
			assert.Equal(t, either.Map[error](N.Mul(2))(r), Map(N.Mul(2))(r))
			assert.Equal(t, either.Chain(positive)(r), Chain(positive)(r))
			assert.Equal(t, either.ChainFirst(positive)(r), ChainFirst(positive)(r))
			assert.Equal(t, either.MonadAp(Right(strconv.Itoa), r), MonadAp(Right(strconv.Itoa), r))
			assert.Equal(t, either.Fold(error.Error, strconv.Itoa)(r), Fold(error.Error, strconv.Itoa)(r))
			assert.Equal(t, either.ToOption(r), ToOption(r))
			assert.Equal(t, either.Swap(r), Swap(r))
			assert.Equal(t, either.TraverseArray(positive)([]int{1, 2}), TraverseArray(positive)([]int{1, 2}))
			assert.Equal(t, either.SequenceArray([]Result[int]{r, Right(1)}), SequenceArray([]Result[int]{r, Right(1)}))
		}
	})

	t.Run("InstanceOf", func(t *testing.T) {
		toInt := either.ToType[int](func(v any) error { return errDelegation })
		for _, v := range []any{1, "a", nil, 2.5} {
			assert.Equal(t, IsRight(toInt(v)), IsRight(InstanceOf[int](v)))
			assert.Equal(t, ToOption(toInt(v)), ToOption(InstanceOf[int](v)))
		}
		assert.Equal(t, "expected int, got string", ToError(InstanceOf[int]("a")).Error())
		assert.Equal(t, "expected <nil>, got int", ToError(InstanceOf[error](1)).Error())
		assert.Equal(t, "expected int, got <nil>", ToError(InstanceOf[int](nil)).Error())
		assert.Equal(t, Right[any](1), InstanceOf[any](1))
	})

	t.Run("lens bindings", func(t *testing.T) {
		for _, r := range delegationInputs() {
			s := Map(func(x int) delegationState { return delegationState{x} })(r)
			assert.Equal(t, either.ApSL(delegationLens, r)(Right(delegationState{7})), ApSL(delegationLens, r)(Right(delegationState{7})))
			assert.Equal(t, either.ApSL(delegationLens, Right(3))(s), ApSL(delegationLens, Right(3))(s))
			assert.Equal(t, either.BindL(delegationLens, positive)(s), BindL(delegationLens, positive)(s))
			assert.Equal(t, either.LetL[error](delegationLens, utils.Inc)(s), LetL(delegationLens, utils.Inc)(s))
			assert.Equal(t, either.LetToL[error](delegationLens, 5)(s), LetToL(delegationLens, 5)(s))
		}
	})

	t.Run("type class instances", func(t *testing.T) {
		ef, rf := either.Functor[error, int, string](), Functor[int, string]()
		em, rm := either.Monad[error, int, string](), Monad[int, string]()
		for _, r := range delegationInputs() {
			assert.Equal(t, ef.Map(strconv.Itoa)(r), rf.Map(strconv.Itoa)(r))
			assert.Equal(t, em.Map(strconv.Itoa)(r), rm.Map(strconv.Itoa)(r))
			assert.Equal(t, em.Chain(kleisliToString(positive))(r), rm.Chain(kleisliToString(positive))(r))
			assert.Equal(t, em.Ap(r)(Right(strconv.Itoa)), rm.Ap(r)(Right(strconv.Itoa)))
			assert.Equal(t, em.Ap(r)(Left[func(int) string](errDelegation)), rm.Ap(r)(Left[func(int) string](errDelegation)))
		}
		assert.Equal(t, em.Of(1), rm.Of(1))
		assert.Equal(t, either.Pointed[error, int]().Of(1), Pointed[int]().Of(1))
	})
}

func TestDelegation_Failure(t *testing.T) {
	t.Run("ChainFirstLeft", func(t *testing.T) {
		replace := func(e error) Result[string] { return Left[string](errors.New("replaced " + e.Error())) }
		recover := func(e error) Result[string] { return Right(e.Error()) }
		for _, r := range delegationInputs() {
			for _, g := range []Kleisli[error, string]{replace, recover} {
				calls := 0
				f := func(e error) Result[string] { calls++; return g(e) }
				assert.Equal(t, r, ChainFirstLeft[int](f)(r))
				assert.Equal(t, r, MonadChainFirstLeft(r, f))
				assert.Equal(t, r, TapLeft[int](f)(r))
				assert.Equal(t, r, MonadTapLeft(r, f))
				assert.Equal(t, 4*either.MonadFold(r, F.Constant1[error](1), F.Constant1[int](0)), calls)
			}
		}
	})
}

// kleisliToString maps a Kleisli arrow to one producing strings, used to fit the Monad[int, string] instance.
func kleisliToString(f Kleisli[int, int]) Kleisli[int, string] {
	return func(n int) Result[string] { return Map(strconv.Itoa)(f(n)) }
}
