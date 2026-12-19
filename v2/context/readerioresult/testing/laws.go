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

// Package testing provides law helpers for the context-specialised ReaderIOResult monad.
package testing

import (
	"context"
	"testing"

	RIOR "github.com/IBM/fp-go/v2/context/readerioresult"
	EQ "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/IBM/fp-go/v2/result"
)

// Eq constructs an equality predicate for ReaderIOResult values that compares the
// results obtained by running both computations with the sample context ctx and
// executing their IO effects.
//
// Type Parameters:
//   - A: the success value type
//
// Parameters:
//   - eqa: equality predicate for the success values
//   - ctx: the sample context used to run the computations
//
// Returns:
//   - EQ.Eq[RIOR.ReaderIOResult[A]]: equality of the results for context ctx
func Eq[A any](eqa EQ.Eq[A], ctx context.Context) EQ.Eq[RIOR.ReaderIOResult[A]] {
	return RIOR.Eq(result.Eq(eqa))(ctx)
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for the
// context-specialised ReaderIOResult monad, using its default (parallel) Ap.
// Computations are compared by running them with the sample context ctx.
//
// Type Parameters:
//   - A, B, C: the value types used by the laws
//
// Parameters:
//   - t: the test context
//   - eqa, eqb, eqc: equality predicates for the value types
//   - ab, bc: functions used by the composition laws
//   - ctx: the sample context
//
// Returns:
//   - func(a A) bool: a predicate that checks all laws for the value a
func AssertLaws[A, B, C any](t *testing.T,
	eqa EQ.Eq[A],
	eqb EQ.Eq[B],
	eqc EQ.Eq[C],

	ab func(A) B,
	bc func(B) C,

	ctx context.Context,
) func(a A) bool {

	return L.AssertLaws(t,
		Eq(eqa, ctx),
		Eq(eqb, ctx),
		Eq(eqc, ctx),

		RIOR.Of[A],
		RIOR.Of[B],
		RIOR.Of[C],

		RIOR.Of[func(A) A],
		RIOR.Of[func(A) B],
		RIOR.Of[func(B) C],
		RIOR.Of[func(func(A) B) B],

		RIOR.MonadMap[A, A],
		RIOR.MonadMap[A, B],
		RIOR.MonadMap[A, C],
		RIOR.MonadMap[B, C],

		RIOR.MonadMap[func(B) C, func(func(A) B) func(A) C],

		RIOR.MonadChain[A, A],
		RIOR.MonadChain[A, B],
		RIOR.MonadChain[A, C],
		RIOR.MonadChain[B, C],

		RIOR.MonadAp[A, A],
		RIOR.MonadAp[B, A],
		RIOR.MonadAp[C, B],
		RIOR.MonadAp[C, A],

		RIOR.MonadAp[B, func(A) B],
		RIOR.MonadAp[func(A) C, func(A) B],

		ab,
		bc,
	)
}
