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

	RIO "github.com/IBM/fp-go/v2/context/readerio"
	EQ "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	RIOT "github.com/IBM/fp-go/v2/readerio/testing"
)

// Eq lifts an equality predicate for A into an equality predicate for ReaderIO[A].
//
// Two computations are considered equal if they produce equal values when run with the
// sample context ctx and their IO effects are executed.
func Eq[A any](eqa EQ.Eq[A], ctx context.Context) EQ.Eq[RIO.ReaderIO[A]] {
	return RIOT.Eq(eqa, ctx)
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for the
// context-specialised ReaderIO monad.
//
// Computations are compared by running them with the sample context ctx.
//
// Parameters:
//   - t: testing instance
//   - eqa, eqb, eqc: equality predicates for types A, B, and C
//   - ab: a function from A to B for testing
//   - bc: a function from B to C for testing
//   - ctx: sample context used to compare computations
//
// Returns a function that takes a value of type A and returns true if all laws hold.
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

		RIO.Of[A],
		RIO.Of[B],
		RIO.Of[C],

		RIO.Of[func(A) A],
		RIO.Of[func(A) B],
		RIO.Of[func(B) C],
		RIO.Of[func(func(A) B) B],

		RIO.MonadMap[A, A],
		RIO.MonadMap[A, B],
		RIO.MonadMap[A, C],
		RIO.MonadMap[B, C],

		RIO.MonadMap[func(B) C, func(func(A) B) func(A) C],

		RIO.MonadChain[A, A],
		RIO.MonadChain[A, B],
		RIO.MonadChain[A, C],
		RIO.MonadChain[B, C],

		RIO.MonadAp[A, A],
		RIO.MonadAp[B, A],
		RIO.MonadAp[C, B],
		RIO.MonadAp[C, A],

		RIO.MonadAp[B, func(A) B],
		RIO.MonadAp[func(A) C, func(A) B],

		ab,
		bc,
	)
}
