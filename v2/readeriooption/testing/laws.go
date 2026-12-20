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
	IOO "github.com/IBM/fp-go/v2/iooption"
	RIOO "github.com/IBM/fp-go/v2/readeriooption"
)

// Eq constructs an equality predicate for ReaderIOOption values by running both
// computations against the sample environment r, executing the resulting IO operations
// and comparing the resulting options.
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
//   - EQ.Eq[RIOO.ReaderIOOption[R, A]]: Equality on ReaderIOOption values
func Eq[R, A any](eqa EQ.Eq[A], r R) EQ.Eq[RIOO.ReaderIOOption[R, A]] {
	return EQ.ContraMap(RIOO.Read[A](r))(IOO.Eq(eqa))
}

// AssertLaws asserts the functor, applicative, chain and monad laws for the ReaderIOOption monad.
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

		RIOO.Of[R, A],
		RIOO.Of[R, B],
		RIOO.Of[R, C],

		RIOO.Of[R, func(A) A],
		RIOO.Of[R, func(A) B],
		RIOO.Of[R, func(B) C],
		RIOO.Of[R, func(func(A) B) B],

		RIOO.MonadMap[R, A, A],
		RIOO.MonadMap[R, A, B],
		RIOO.MonadMap[R, A, C],
		RIOO.MonadMap[R, B, C],

		RIOO.MonadMap[R, func(B) C, func(func(A) B) func(A) C],

		RIOO.MonadChain[R, A, A],
		RIOO.MonadChain[R, A, B],
		RIOO.MonadChain[R, A, C],
		RIOO.MonadChain[R, B, C],

		RIOO.MonadAp[R, A, A],
		RIOO.MonadAp[R, A, B],
		RIOO.MonadAp[R, B, C],
		RIOO.MonadAp[R, A, C],

		RIOO.MonadAp[R, func(A) B, B],
		RIOO.MonadAp[R, func(A) B, func(A) C],

		ab,
		bc,
	)
}
