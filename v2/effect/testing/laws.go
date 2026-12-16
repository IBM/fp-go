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

	RRIORT "github.com/IBM/fp-go/v2/context/readerreaderioresult/testing"
	E "github.com/IBM/fp-go/v2/effect"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
)

// Eq builds an equality for Effect values by providing the dependencies r, running
// both effects with the context ctx and comparing their results.
//
// Type Parameters:
//   - R: The dependency type of the effects
//   - A: The success value type
//
// Parameters:
//   - eqa: Equality of the success values
//   - r: The dependencies used to run the effects
//   - ctx: The context used to run the effects
//
// Returns:
//   - EQ.Eq[E.Effect[R, A]]: An equality that runs the effects
func Eq[R, A any](eqa EQ.Eq[A], r R, ctx context.Context) EQ.Eq[E.Effect[R, A]] {
	return RRIORT.Eq(eqa, r, ctx)
}

// monadMap is the uncurried form of E.Map required by the law helpers.
func monadMap[R, A, B any](fa E.Effect[R, A], f func(A) B) E.Effect[R, B] {
	return E.Map[R](f)(fa)
}

// monadChain is the uncurried form of E.Chain required by the law helpers.
func monadChain[R, A, B any](fa E.Effect[R, A], f E.Kleisli[R, A, B]) E.Effect[R, B] {
	return E.Chain(f)(fa)
}

// monadAp is the uncurried form of E.Ap required by the law helpers.
func monadAp[R, A, B any](fab E.Effect[R, func(A) B], fa E.Effect[R, A]) E.Effect[R, B] {
	return F.Pipe1(fab, E.Ap[B](fa))
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for the
// Effect monad, running the effects with the dependencies r and the context ctx.
//
// Type Parameters:
//   - R: The dependency type of the effects
//   - A, B, C: The value types used by the laws
//
// Parameters:
//   - t: The test
//   - eqa, eqb, eqc: Equalities of the value types
//   - ab, bc: Sample functions used by the composition laws
//   - r: The dependencies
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

		E.Of[R, A],
		E.Of[R, B],
		E.Of[R, C],

		E.Of[R, func(A) A],
		E.Of[R, func(A) B],
		E.Of[R, func(B) C],
		E.Of[R, func(func(A) B) B],

		monadMap[R, A, A],
		monadMap[R, A, B],
		monadMap[R, A, C],
		monadMap[R, B, C],

		monadMap[R, func(B) C, func(func(A) B) func(A) C],

		monadChain[R, A, A],
		monadChain[R, A, B],
		monadChain[R, A, C],
		monadChain[R, B, C],

		monadAp[R, A, A],
		monadAp[R, A, B],
		monadAp[R, B, C],
		monadAp[R, A, C],

		monadAp[R, func(A) B, B],
		monadAp[R, func(A) B, func(A) C],

		ab,
		bc,
	)
}
