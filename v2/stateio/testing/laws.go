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

// Package testing provides law-based test helpers for the StateIO monad.
package testing

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/pair"
	SIO "github.com/IBM/fp-go/v2/stateio"
)

// Eq lifts equality predicates for the state S and the value A into an equality predicate
// for StateIO[S, A].
//
// Two computations are considered equal if, when run with the sample state s and their IO
// effects are executed, they produce equal final states and equal values.
//
// Type Parameters:
//   - S: The state type
//   - A: The value type
//
// Parameters:
//   - eqs: equality predicate for the state type
//   - eqa: equality predicate for the value type
//   - s: sample state used to run both computations
//
// Returns:
//   - EQ.Eq[SIO.StateIO[S, A]]: equality predicate for StateIO computations
func Eq[S, A any](eqs EQ.Eq[S], eqa EQ.Eq[A], s S) EQ.Eq[SIO.StateIO[S, A]] {
	return SIO.Eq[S, A](io.Eq(pair.Eq(eqs, eqa)))(s)
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for the StateIO monad,
// using the Pointed, Functor, Applicative and Monad instances of the stateio package.
//
// Computations are compared by running them with the sample state s.
//
// Parameters:
//   - t: testing instance
//   - eqs: equality predicate for the state type
//   - eqa, eqb, eqc: equality predicates for types A, B, and C
//   - ab: a function from A to B for testing
//   - bc: a function from B to C for testing
//   - s: sample state used to compare computations
//
// Returns a function that takes a value of type A and returns true if all laws hold.
func AssertLaws[S, A, B, C any](t *testing.T,
	eqs EQ.Eq[S],
	eqa EQ.Eq[A],
	eqb EQ.Eq[B],
	eqc EQ.Eq[C],

	ab func(A) B,
	bc func(B) C,

	s S,
) func(a A) bool {

	return L.MonadAssertLaws(t,
		Eq(eqs, eqa, s),
		Eq(eqs, eqb, s),
		Eq(eqs, eqc, s),

		SIO.Pointed[S, C](),
		SIO.Pointed[S, func(A) A](),
		SIO.Pointed[S, func(B) C](),
		SIO.Pointed[S, func(func(A) B) B](),

		SIO.Functor[S, func(B) C, func(func(A) B) func(A) C](),

		SIO.Applicative[S, func(A) B, B](),
		SIO.Applicative[S, func(A) B, func(A) C](),

		SIO.Monad[S, A, A](),
		SIO.Monad[S, A, B](),
		SIO.Monad[S, A, C](),
		SIO.Monad[S, B, C](),

		ab,
		bc,
	)
}
