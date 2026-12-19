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

	ET "github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
)

// Eq constructs an equality predicate for ReaderIOEither values by running both
// computations against the sample environment r and comparing the resulting eithers.
//
// Type Parameters:
//   - R: The environment type
//   - E: The error type
//   - A: The value type
//
// Parameters:
//   - eqe: Equality for the error values
//   - eqa: Equality for the success values
//   - r: The sample environment used to run the computations
//
// Returns:
//   - EQ.Eq[RIOE.ReaderIOEither[R, E, A]]: Equality on ReaderIOEither values
func Eq[R, E, A any](eqe EQ.Eq[E], eqa EQ.Eq[A], r R) EQ.Eq[RIOE.ReaderIOEither[R, E, A]] {
	return RIOE.Eq[R](ET.Eq(eqe, eqa))(r)
}

// AssertLaws asserts the functor, applicative, chain and monad laws for the ReaderIOEither monad.
//
// Computations are compared by running them against the sample environment r.
//
// Type Parameters:
//   - R: The environment type
//   - E: The error type
//   - A, B, C: The value types used by the laws
//
// Parameters:
//   - t: The test context
//   - eqe: Equality for the error type
//   - eqa, eqb, eqc: Equalities for the value types
//   - ab, bc: Sample functions used by the composition laws
//   - r: The sample environment
//
// Returns:
//   - func(a A) bool: A predicate that checks all laws for a given value
func AssertLaws[R, E, A, B, C any](t *testing.T,
	eqe EQ.Eq[E],
	eqa EQ.Eq[A],
	eqb EQ.Eq[B],
	eqc EQ.Eq[C],

	ab func(A) B,
	bc func(B) C,

	r R,
) func(a A) bool {

	return L.AssertLaws(t,
		Eq(eqe, eqa, r),
		Eq(eqe, eqb, r),
		Eq(eqe, eqc, r),

		RIOE.Of[R, E, A],
		RIOE.Of[R, E, B],
		RIOE.Of[R, E, C],

		RIOE.Of[R, E, func(A) A],
		RIOE.Of[R, E, func(A) B],
		RIOE.Of[R, E, func(B) C],
		RIOE.Of[R, E, func(func(A) B) B],

		RIOE.MonadMap[R, E, A, A],
		RIOE.MonadMap[R, E, A, B],
		RIOE.MonadMap[R, E, A, C],
		RIOE.MonadMap[R, E, B, C],

		RIOE.MonadMap[R, E, func(B) C, func(func(A) B) func(A) C],

		RIOE.MonadChain[R, E, A, A],
		RIOE.MonadChain[R, E, A, B],
		RIOE.MonadChain[R, E, A, C],
		RIOE.MonadChain[R, E, B, C],

		RIOE.MonadAp[R, E, A, A],
		RIOE.MonadAp[R, E, A, B],
		RIOE.MonadAp[R, E, B, C],
		RIOE.MonadAp[R, E, A, C],

		RIOE.MonadAp[R, E, func(A) B, B],
		RIOE.MonadAp[R, E, func(A) B, func(A) C],

		ab,
		bc,
	)
}
