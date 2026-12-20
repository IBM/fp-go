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
	RIO "github.com/IBM/fp-go/v2/readerio"
)

// Eq lifts an equality predicate for A into an equality predicate for ReaderIO[R, A].
//
// Two computations are considered equal if they produce equal values when run with the
// sample environment r and their IO effects are executed.
//
// Type Parameters:
//   - R: The environment type
//   - A: The result type
//
// Parameters:
//   - eqa: equality predicate for the result type
//   - r: sample environment used to run both computations
//
// Returns:
//   - EQ.Eq[RIO.ReaderIO[R, A]]: equality predicate for ReaderIO computations
func Eq[R, A any](eqa EQ.Eq[A], r R) EQ.Eq[RIO.ReaderIO[R, A]] {
	return RIO.Eq[R](eqa)(r)
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for the ReaderIO monad.
//
// Computations are compared by running them with the sample environment r.
//
// Parameters:
//   - t: testing instance
//   - eqa, eqb, eqc: equality predicates for types A, B, and C
//   - ab: a function from A to B for testing
//   - bc: a function from B to C for testing
//   - r: sample environment used to compare computations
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

		RIO.Of[R, A],
		RIO.Of[R, B],
		RIO.Of[R, C],

		RIO.Of[R, func(A) A],
		RIO.Of[R, func(A) B],
		RIO.Of[R, func(B) C],
		RIO.Of[R, func(func(A) B) B],

		RIO.MonadMap[R, A, A],
		RIO.MonadMap[R, A, B],
		RIO.MonadMap[R, A, C],
		RIO.MonadMap[R, B, C],

		RIO.MonadMap[R, func(B) C, func(func(A) B) func(A) C],

		RIO.MonadChain[R, A, A],
		RIO.MonadChain[R, A, B],
		RIO.MonadChain[R, A, C],
		RIO.MonadChain[R, B, C],

		RIO.MonadAp[A, R, A],
		RIO.MonadAp[B, R, A],
		RIO.MonadAp[C, R, B],
		RIO.MonadAp[C, R, A],

		RIO.MonadAp[B, R, func(A) B],
		RIO.MonadAp[func(A) C, R, func(A) B],

		ab,
		bc,
	)
}
