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
	RD "github.com/IBM/fp-go/v2/reader"
)

// Eq lifts an equality predicate for A into an equality predicate for Reader[R, A].
//
// Two readers are considered equal if they produce equal values when run with the
// sample environment r.
//
// Type Parameters:
//   - R: The environment type
//   - A: The result type
//
// Parameters:
//   - eqa: equality predicate for the result type
//   - r: sample environment used to run both readers
//
// Returns:
//   - EQ.Eq[RD.Reader[R, A]]: equality predicate for readers
func Eq[R, A any](eqa EQ.Eq[A], r R) EQ.Eq[RD.Reader[R, A]] {
	return EQ.ContraMap(RD.Read[A](r))(eqa)
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for the Reader monad.
//
// Readers are compared by running them with the sample environment r.
//
// Parameters:
//   - t: testing instance
//   - eqa, eqb, eqc: equality predicates for types A, B, and C
//   - ab: a function from A to B for testing
//   - bc: a function from B to C for testing
//   - r: sample environment used to compare readers
//
// Returns a function that takes a value of type A and returns true if all laws hold.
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

		RD.Of[R, A],
		RD.Of[R, B],
		RD.Of[R, C],

		RD.Of[R, func(A) A],
		RD.Of[R, func(A) B],
		RD.Of[R, func(B) C],
		RD.Of[R, func(func(A) B) B],

		RD.MonadMap[R, A, A],
		RD.MonadMap[R, A, B],
		RD.MonadMap[R, A, C],
		RD.MonadMap[R, B, C],

		RD.MonadMap[R, func(B) C, func(func(A) B) func(A) C],

		RD.MonadChain[R, A, A],
		RD.MonadChain[R, A, B],
		RD.MonadChain[R, A, C],
		RD.MonadChain[R, B, C],

		RD.MonadAp[A, R, A],
		RD.MonadAp[B, R, A],
		RD.MonadAp[C, R, B],
		RD.MonadAp[C, R, A],

		RD.MonadAp[B, R, func(A) B],
		RD.MonadAp[func(A) C, R, func(A) B],

		ab,
		bc,
	)
}
