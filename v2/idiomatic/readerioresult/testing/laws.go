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
	"github.com/IBM/fp-go/v2/idiomatic/ioresult"
	RIOR "github.com/IBM/fp-go/v2/idiomatic/readerioresult"
	"github.com/IBM/fp-go/v2/idiomatic/result"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
)

// Eq constructs an equality predicate for ReaderIOResult values that compares the
// results obtained by running both computations with the sample environment r and
// executing their IO effects.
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
//   - EQ.Eq[RIOR.ReaderIOResult[R, A]]: equality of the results for environment r
func Eq[R, A any](eqa EQ.Eq[A], r R) EQ.Eq[RIOR.ReaderIOResult[R, A]] {
	return EQ.ContraMap(RIOR.Read[A](r))(ioresult.Eq(result.Eq(eqa)))
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for the
// ReaderIOResult monad. Computations are compared by running them with the sample
// environment r.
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

		RIOR.Of[R, A],
		RIOR.Of[R, B],
		RIOR.Of[R, C],

		RIOR.Of[R, func(A) A],
		RIOR.Of[R, func(A) B],
		RIOR.Of[R, func(B) C],
		RIOR.Of[R, func(func(A) B) B],

		RIOR.MonadMap[R, A, A],
		RIOR.MonadMap[R, A, B],
		RIOR.MonadMap[R, A, C],
		RIOR.MonadMap[R, B, C],

		RIOR.MonadMap[R, func(B) C, func(func(A) B) func(A) C],

		RIOR.MonadChain[R, A, A],
		RIOR.MonadChain[R, A, B],
		RIOR.MonadChain[R, A, C],
		RIOR.MonadChain[R, B, C],

		RIOR.MonadAp[R, A, A],
		RIOR.MonadAp[R, A, B],
		RIOR.MonadAp[R, B, C],
		RIOR.MonadAp[R, A, C],

		RIOR.MonadAp[R, func(A) B, B],
		RIOR.MonadAp[R, func(A) B, func(A) C],

		ab,
		bc,
	)
}
