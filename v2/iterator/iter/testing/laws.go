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

// Package testing provides law based test helpers for the iter monad.
package testing

import (
	"slices"
	"testing"

	RA "github.com/IBM/fp-go/v2/array"
	EQ "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/IBM/fp-go/v2/iterator/iter"
)

// Eq lifts an equality predicate for elements to an equality predicate for sequences.
//
// Two sequences are equal if they yield the same elements, compared with e, in the same order.
//
// Type Parameters:
//   - A: The element type
//
// Parameters:
//   - e: The equality predicate for the elements
//
// Returns:
//   - EQ.Eq[iter.Seq[A]]: An equality predicate that consumes both sequences
func Eq[A any](e EQ.Eq[A]) EQ.Eq[iter.Seq[A]] {
	return EQ.ContraMap(slices.Collect[A])(RA.Eq(e))
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for the iter monad.
//
// Type Parameters:
//   - A, B, C: The value types used by the laws
//
// Parameters:
//   - t: The test context
//   - eqa, eqb, eqc: Equality predicates for the values
//   - ab, bc: Functions composed by the laws
//
// Returns:
//   - func(a A) bool: A predicate that checks all laws for a given value
func AssertLaws[A, B, C any](t *testing.T,
	eqa EQ.Eq[A],
	eqb EQ.Eq[B],
	eqc EQ.Eq[C],

	ab func(A) B,
	bc func(B) C,
) func(a A) bool {

	return L.AssertLaws(t,
		Eq(eqa),
		Eq(eqb),
		Eq(eqc),

		iter.Of[A],
		iter.Of[B],
		iter.Of[C],

		iter.Of[func(A) A],
		iter.Of[func(A) B],
		iter.Of[func(B) C],
		iter.Of[func(func(A) B) B],

		iter.MonadMap[A, A],
		iter.MonadMap[A, B],
		iter.MonadMap[A, C],
		iter.MonadMap[B, C],

		iter.MonadMap[func(B) C, func(func(A) B) func(A) C],

		iter.MonadChain[A, A],
		iter.MonadChain[A, B],
		iter.MonadChain[A, C],
		iter.MonadChain[B, C],

		iter.MonadAp[A, A],
		iter.MonadAp[B, A],
		iter.MonadAp[C, B],
		iter.MonadAp[C, A],

		iter.MonadAp[B, func(A) B],
		iter.MonadAp[func(A) C, func(A) B],

		ab,
		bc,
	)
}
