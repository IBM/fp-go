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
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	RRIOE "github.com/IBM/fp-go/v2/readerreaderioeither"
)

// Eq constructs an equality predicate for ReaderReaderIOEither values by running both
// computations with the sample outer environment r and inner environment c and comparing
// the resulting eithers.
//
// Type Parameters:
//   - R: The outer environment type
//   - C: The inner environment type
//   - E: The error type
//   - A: The value type
//
// Parameters:
//   - eqe: Equality for the error values
//   - eqa: Equality for the success values
//   - r: The sample outer environment used to run the computations
//   - c: The sample inner environment used to run the computations
//
// Returns:
//   - EQ.Eq[RRIOE.ReaderReaderIOEither[R, C, E, A]]: Equality on ReaderReaderIOEither values
func Eq[R, C, E, A any](eqe EQ.Eq[E], eqa EQ.Eq[A], r R, c C) EQ.Eq[RRIOE.ReaderReaderIOEither[R, C, E, A]] {
	return EQ.ContraMap(func(ma RRIOE.ReaderReaderIOEither[R, C, E, A]) ET.Either[E, A] {
		return F.Pipe1(ma, RRIOE.Read[C, E, A](r))(c)()
	})(ET.Eq(eqe, eqa))
}

// AssertLaws asserts the functor, applicative, chain and monad laws for the
// ReaderReaderIOEither monad.
//
// Computations are compared by running them with the sample environments r and c.
//
// Type Parameters:
//   - R: The outer environment type
//   - C: The inner environment type
//   - E: The error type
//   - A, B, D: The value types used by the laws
//
// Parameters:
//   - t: The test context
//   - eqe: Equality for the error type
//   - eqa, eqb, eqd: Equalities for the value types
//   - ab, bd: Sample functions used by the composition laws
//   - r: The sample outer environment
//   - c: The sample inner environment
//
// Returns:
//   - func(a A) bool: A predicate that checks all laws for a given value
func AssertLaws[R, C, E, A, B, D any](t *testing.T,
	eqe EQ.Eq[E],
	eqa EQ.Eq[A],
	eqb EQ.Eq[B],
	eqd EQ.Eq[D],

	ab func(A) B,
	bd func(B) D,

	r R,
	c C,
) func(a A) bool {

	return L.AssertLaws(t,
		Eq(eqe, eqa, r, c),
		Eq(eqe, eqb, r, c),
		Eq(eqe, eqd, r, c),

		RRIOE.Of[R, C, E, A],
		RRIOE.Of[R, C, E, B],
		RRIOE.Of[R, C, E, D],

		RRIOE.Of[R, C, E, func(A) A],
		RRIOE.Of[R, C, E, func(A) B],
		RRIOE.Of[R, C, E, func(B) D],
		RRIOE.Of[R, C, E, func(func(A) B) B],

		RRIOE.MonadMap[R, C, E, A, A],
		RRIOE.MonadMap[R, C, E, A, B],
		RRIOE.MonadMap[R, C, E, A, D],
		RRIOE.MonadMap[R, C, E, B, D],

		RRIOE.MonadMap[R, C, E, func(B) D, func(func(A) B) func(A) D],

		RRIOE.MonadChain[R, C, E, A, A],
		RRIOE.MonadChain[R, C, E, A, B],
		RRIOE.MonadChain[R, C, E, A, D],
		RRIOE.MonadChain[R, C, E, B, D],

		RRIOE.MonadAp[R, C, E, A, A],
		RRIOE.MonadAp[R, C, E, A, B],
		RRIOE.MonadAp[R, C, E, B, D],
		RRIOE.MonadAp[R, C, E, A, D],

		RRIOE.MonadAp[R, C, E, func(A) B, B],
		RRIOE.MonadAp[R, C, E, func(A) B, func(A) D],

		ab,
		bd,
	)
}
