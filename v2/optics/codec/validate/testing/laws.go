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

// Package testing provides law based test helpers for the validate package.
package testing

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	VD "github.com/IBM/fp-go/v2/optics/codec/validate"
	VT "github.com/IBM/fp-go/v2/optics/codec/validation/testing"
	"github.com/IBM/fp-go/v2/reader"
)

// monadChain is the uncurried form of VD.Chain required by the law helpers.
func monadChain[I, A, B any](fa VD.Validate[I, A], f VD.Kleisli[I, A, B]) VD.Validate[I, B] {
	return VD.Chain(f)(fa)
}

// Eq constructs an equality predicate for Validate values by running both validators
// against the sample input i and the sample context ctx and comparing the resulting validations.
//
// Type Parameters:
//   - I: The input type
//   - A: The value type
//
// Parameters:
//   - eqa: Equality for the success values
//   - i: The sample input used to run the validators
//   - ctx: The sample validation context used to run the validators
//
// Returns:
//   - EQ.Eq[VD.Validate[I, A]]: Equality on Validate values
func Eq[I, A any](eqa EQ.Eq[A], i I, ctx VD.Context) EQ.Eq[VD.Validate[I, A]] {
	return EQ.ContraMap(F.Flow2(
		reader.Read[VD.Decode[VD.Context, A]](i),
		reader.Read[VD.Validation[A]](ctx),
	))(VT.Eq(eqa))
}

// AssertLaws asserts the functor, applicative, chain and monad laws for Validate.
//
// Validators are compared by running them against the sample input i and context ctx.
//
// Type Parameters:
//   - I: The input type
//   - A, B, C: The value types used by the laws
//
// Parameters:
//   - t: The test context
//   - eqa, eqb, eqc: Equalities for the value types
//   - ab, bc: Sample functions used by the composition laws
//   - i: The sample input
//   - ctx: The sample validation context
//
// Returns:
//   - func(a A) bool: A predicate that checks all laws for a given value
func AssertLaws[I, A, B, C any](t *testing.T,
	eqa EQ.Eq[A],
	eqb EQ.Eq[B],
	eqc EQ.Eq[C],

	ab func(A) B,
	bc func(B) C,

	i I,
	ctx VD.Context,
) func(a A) bool {

	return L.AssertLaws(t,
		Eq(eqa, i, ctx),
		Eq(eqb, i, ctx),
		Eq(eqc, i, ctx),

		VD.Of[I, A],
		VD.Of[I, B],
		VD.Of[I, C],

		VD.Of[I, func(A) A],
		VD.Of[I, func(A) B],
		VD.Of[I, func(B) C],
		VD.Of[I, func(func(A) B) B],

		VD.MonadMap[I, A, A],
		VD.MonadMap[I, A, B],
		VD.MonadMap[I, A, C],
		VD.MonadMap[I, B, C],

		VD.MonadMap[I, func(B) C, func(func(A) B) func(A) C],

		monadChain[I, A, A],
		monadChain[I, A, B],
		monadChain[I, A, C],
		monadChain[I, B, C],

		VD.MonadAp[A, I, A],
		VD.MonadAp[B, I, A],
		VD.MonadAp[C, I, B],
		VD.MonadAp[C, I, A],

		VD.MonadAp[B, I, func(A) B],
		VD.MonadAp[func(A) C, I, func(A) B],

		ab,
		bc,
	)
}
