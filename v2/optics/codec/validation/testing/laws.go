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

// Package testing provides law based test helpers for the validation package.
package testing

import (
	"reflect"
	"testing"

	ET "github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	V "github.com/IBM/fp-go/v2/optics/codec/validation"
)

// ErrorsEq returns an equality predicate for validation errors based on deep structural equality.
//
// Returns:
//   - EQ.Eq[V.Errors]: Equality on validation errors
func ErrorsEq() EQ.Eq[V.Errors] {
	return EQ.FromEquals(func(x, y V.Errors) bool { return reflect.DeepEqual(x, y) })
}

// Eq constructs an equality predicate for Validation values, comparing errors structurally
// and success values with eqa.
//
// Type Parameters:
//   - A: The value type
//
// Parameters:
//   - eqa: Equality for the success values
//
// Returns:
//   - EQ.Eq[V.Validation[A]]: Equality on Validation values
func Eq[A any](eqa EQ.Eq[A]) EQ.Eq[V.Validation[A]] {
	return ET.Eq(ErrorsEq(), eqa)
}

// AssertLaws asserts the functor, applicative, chain and monad laws for Validation.
//
// Type Parameters:
//   - A, B, C: The value types used by the laws
//
// Parameters:
//   - t: The test context
//   - eqa, eqb, eqc: Equalities for the value types
//   - ab, bc: Sample functions used by the composition laws
//
// Returns:
//   - func(a A) bool: A predicate that checks all laws for a given value
func AssertLaws[A, B, C any](t *testing.T,
	eqa EQ.Eq[A],
	eqb EQ.Eq[B],
	eqc EQ.Eq[C],

	ab func(A) B,
	bc func(B) C,
) func(a A) bool {

	return L.AssertLaws(t,
		Eq(eqa),
		Eq(eqb),
		Eq(eqc),

		V.Of[A],
		V.Of[B],
		V.Of[C],

		V.Of[func(A) A],
		V.Of[func(A) B],
		V.Of[func(B) C],
		V.Of[func(func(A) B) B],

		V.MonadMap[A, A],
		V.MonadMap[A, B],
		V.MonadMap[A, C],
		V.MonadMap[B, C],

		V.MonadMap[func(B) C, func(func(A) B) func(A) C],

		V.MonadChain[A, A],
		V.MonadChain[A, B],
		V.MonadChain[A, C],
		V.MonadChain[B, C],

		V.MonadAp[A, A],
		V.MonadAp[B, A],
		V.MonadAp[C, B],
		V.MonadAp[C, A],

		V.MonadAp[B, func(A) B],
		V.MonadAp[func(A) C, func(A) B],

		ab,
		bc,
	)
}
