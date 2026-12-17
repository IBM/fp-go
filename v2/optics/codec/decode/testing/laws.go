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

// Package testing provides law based test helpers for the decode package.
package testing

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	D "github.com/IBM/fp-go/v2/optics/codec/decode"
	VT "github.com/IBM/fp-go/v2/optics/codec/validation/testing"
	"github.com/IBM/fp-go/v2/reader"
)

// Eq constructs an equality predicate for Decode values by running both decoders
// against the sample input i and comparing the resulting validations.
//
// Type Parameters:
//   - I: The input type
//   - A: The value type
//
// Parameters:
//   - eqa: Equality for the success values
//   - i: The sample input used to run the decoders
//
// Returns:
//   - EQ.Eq[D.Decode[I, A]]: Equality on Decode values
func Eq[I, A any](eqa EQ.Eq[A], i I) EQ.Eq[D.Decode[I, A]] {
	return EQ.ContraMap(reader.Read[D.Validation[A]](i))(VT.Eq(eqa))
}

// AssertLaws asserts the functor, applicative, chain and monad laws for Decode.
//
// Decoders are compared by running them against the sample input i.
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
) func(a A) bool {

	return L.AssertLaws(t,
		Eq(eqa, i),
		Eq(eqb, i),
		Eq(eqc, i),

		D.Of[I, A],
		D.Of[I, B],
		D.Of[I, C],

		D.Of[I, func(A) A],
		D.Of[I, func(A) B],
		D.Of[I, func(B) C],
		D.Of[I, func(func(A) B) B],

		D.MonadMap[I, A, A],
		D.MonadMap[I, A, B],
		D.MonadMap[I, A, C],
		D.MonadMap[I, B, C],

		D.MonadMap[I, func(B) C, func(func(A) B) func(A) C],

		D.MonadChain[I, A, A],
		D.MonadChain[I, A, B],
		D.MonadChain[I, A, C],
		D.MonadChain[I, B, C],

		D.MonadAp[A, I, A],
		D.MonadAp[B, I, A],
		D.MonadAp[C, I, B],
		D.MonadAp[C, I, A],

		D.MonadAp[B, I, func(A) B],
		D.MonadAp[func(A) C, I, func(A) B],

		ab,
		bc,
	)
}
