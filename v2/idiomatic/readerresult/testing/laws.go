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

// Package testing provides law test helpers for the idiomatic ReaderResult monad.
package testing

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	RR "github.com/IBM/fp-go/v2/idiomatic/readerresult"
	"github.com/IBM/fp-go/v2/idiomatic/result"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
)

// Eq constructs an equality predicate for ReaderResult values that compares the
// (value, error) tuples obtained by running both computations with the sample environment r.
//
// Type Parameters:
//   - R: the environment type
//   - A: the success value type
//
// Parameters:
//   - eqa: equality predicate for the success values
//   - r: the sample environment used to run the computations
//
// Returns:
//   - EQ.Eq[RR.ReaderResult[R, A]]: equality of the results for environment r
func Eq[R, A any](eqa EQ.Eq[A], r R) EQ.Eq[RR.ReaderResult[R, A]] {
	eqr := result.Eq(eqa)
	return EQ.FromEquals(func(x, y RR.ReaderResult[R, A]) bool {
		return eqr(x(r))(y(r))
	})
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for the
// idiomatic ReaderResult monad. Computations are compared by running them with the
// sample environment r.
//
// Type Parameters:
//   - R: the environment type
//   - A, B, C: the value types used by the laws
//
// Parameters:
//   - t: the test context
//   - eqa, eqb, eqc: equality predicates for the value types
//   - ab, bc: functions used by the composition laws
//   - r: the sample environment
//
// Returns:
//   - func(a A) bool: a predicate that checks all laws for the value a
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

		RR.Of[R, A],
		RR.Of[R, B],
		RR.Of[R, C],

		RR.Of[R, func(A) A],
		RR.Of[R, func(A) B],
		RR.Of[R, func(B) C],
		RR.Of[R, func(func(A) B) B],

		RR.MonadMap[R, A, A],
		RR.MonadMap[R, A, B],
		RR.MonadMap[R, A, C],
		RR.MonadMap[R, B, C],

		RR.MonadMap[R, func(B) C, func(func(A) B) func(A) C],

		RR.MonadChain[R, A, A],
		RR.MonadChain[R, A, B],
		RR.MonadChain[R, A, C],
		RR.MonadChain[R, B, C],

		RR.MonadAp[A, R, A],
		RR.MonadAp[B, R, A],
		RR.MonadAp[C, R, B],
		RR.MonadAp[C, R, A],

		RR.MonadAp[B, R, func(A) B],
		RR.MonadAp[func(A) C, R, func(A) B],

		ab,
		bc,
	)
}
