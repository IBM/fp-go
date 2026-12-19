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
	"context"
	"testing"

	RIOR "github.com/IBM/fp-go/v2/context/readerioresult"
	RRIOR "github.com/IBM/fp-go/v2/context/readerreaderioresult"
	EQ "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	RES "github.com/IBM/fp-go/v2/result"
)

// Eq builds an equality for ReaderReaderIOResult values by running both computations
// with the outer environment r and the context ctx and comparing their results.
//
// Type Parameters:
//   - R: The outer environment type
//   - A: The success value type
//
// Parameters:
//   - eqa: Equality of the success values
//   - r: The outer environment used to run the computations
//   - ctx: The context used to run the computations
//
// Returns:
//   - EQ.Eq[RRIOR.ReaderReaderIOResult[R, A]]: An equality that runs the computations
func Eq[R, A any](eqa EQ.Eq[A], r R, ctx context.Context) EQ.Eq[RRIOR.ReaderReaderIOResult[R, A]] {
	return EQ.ContraMap(RRIOR.Read[A](r))(RIOR.Eq(RES.Eq(eqa))(ctx))
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for the
// ReaderReaderIOResult monad, running the computations with the outer environment r and the
// context ctx.
//
// Type Parameters:
//   - R: The outer environment type
//   - A, B, C: The value types used by the laws
//
// Parameters:
//   - t: The test
//   - eqa, eqb, eqc: Equalities of the value types
//   - ab, bc: Sample functions used by the composition laws
//   - r: The outer environment
//   - ctx: The context
//
// Returns:
//   - func(a A) bool: A function that checks all laws for a sample value
func AssertLaws[R, A, B, C any](t *testing.T,
	eqa EQ.Eq[A],
	eqb EQ.Eq[B],
	eqc EQ.Eq[C],

	ab func(A) B,
	bc func(B) C,

	r R,
	ctx context.Context,
) func(a A) bool {

	return L.AssertLaws(t,
		Eq(eqa, r, ctx),
		Eq(eqb, r, ctx),
		Eq(eqc, r, ctx),

		RRIOR.Of[R, A],
		RRIOR.Of[R, B],
		RRIOR.Of[R, C],

		RRIOR.Of[R, func(A) A],
		RRIOR.Of[R, func(A) B],
		RRIOR.Of[R, func(B) C],
		RRIOR.Of[R, func(func(A) B) B],

		RRIOR.MonadMap[R, A, A],
		RRIOR.MonadMap[R, A, B],
		RRIOR.MonadMap[R, A, C],
		RRIOR.MonadMap[R, B, C],

		RRIOR.MonadMap[R, func(B) C, func(func(A) B) func(A) C],

		RRIOR.MonadChain[R, A, A],
		RRIOR.MonadChain[R, A, B],
		RRIOR.MonadChain[R, A, C],
		RRIOR.MonadChain[R, B, C],

		RRIOR.MonadAp[R, A, A],
		RRIOR.MonadAp[R, A, B],
		RRIOR.MonadAp[R, B, C],
		RRIOR.MonadAp[R, A, C],

		RRIOR.MonadAp[R, func(A) B, B],
		RRIOR.MonadAp[R, func(A) B, func(A) C],

		ab,
		bc,
	)
}
