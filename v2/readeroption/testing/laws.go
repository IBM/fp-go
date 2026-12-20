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

package testing

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	O "github.com/IBM/fp-go/v2/option"
	RO "github.com/IBM/fp-go/v2/readeroption"
)

// Eq constructs an equality predicate for ReaderOption values by running both
// computations against the sample environment r and comparing the resulting options.
//
// Type Parameters:
//   - R: The environment type
//   - A: The value type
//
// Parameters:
//   - eqa: Equality for the contained values
//   - r: The sample environment used to run the computations
//
// Returns:
//   - EQ.Eq[RO.ReaderOption[R, A]]: Equality on ReaderOption values
func Eq[R, A any](eqa EQ.Eq[A], r R) EQ.Eq[RO.ReaderOption[R, A]] {
	return EQ.ContraMap(RO.Read[A](r))(O.Eq(eqa))
}

// AssertLaws asserts the functor, applicative, chain and monad laws for the ReaderOption monad.
//
// Computations are compared by running them against the sample environment r.
//
// Type Parameters:
//   - R: The environment type
//   - A, B, C: The value types used by the laws
//
// Parameters:
//   - t: The test context
//   - eqa, eqb, eqc: Equalities for the value types
//   - ab, bc: Sample functions used by the composition laws
//   - r: The sample environment
//
// Returns:
//   - func(a A) bool: A predicate that checks all laws for a given value
func AssertLaws[R, A, B, C any](t *testing.T,
	eqa EQ.Eq[A],
	eqb EQ.Eq[B],
	eqc EQ.Eq[C],

	ab func(A) B,
	bc func(B) C,

	r R,
) func(a A) bool {

	return L.AssertLaws(t,
		Eq(eqa, r),
		Eq(eqb, r),
		Eq(eqc, r),

		RO.Of[R, A],
		RO.Of[R, B],
		RO.Of[R, C],

		RO.Of[R, func(A) A],
		RO.Of[R, func(A) B],
		RO.Of[R, func(B) C],
		RO.Of[R, func(func(A) B) B],

		RO.MonadMap[R, A, A],
		RO.MonadMap[R, A, B],
		RO.MonadMap[R, A, C],
		RO.MonadMap[R, B, C],

		RO.MonadMap[R, func(B) C, func(func(A) B) func(A) C],

		RO.MonadChain[R, A, A],
		RO.MonadChain[R, A, B],
		RO.MonadChain[R, A, C],
		RO.MonadChain[R, B, C],

		RO.MonadAp[R, A, A],
		RO.MonadAp[R, A, B],
		RO.MonadAp[R, B, C],
		RO.MonadAp[R, A, C],

		RO.MonadAp[R, func(A) B, B],
		RO.MonadAp[R, func(A) B, func(A) C],

		ab,
		bc,
	)
}
