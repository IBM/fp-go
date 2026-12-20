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

// Package testing provides law-based test helpers for the context/readerresult package.
package testing

import (
	"context"
	"testing"

	RR "github.com/IBM/fp-go/v2/context/readerresult"
	EQ "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/IBM/fp-go/v2/result"
)

// Eq constructs an equality predicate for ReaderResult values by running both
// computations with the given context and comparing the resulting Results.
func Eq[A any](eqa EQ.Eq[A], ctx context.Context) EQ.Eq[RR.ReaderResult[A]] {
	return EQ.ContraMap(RR.Read[A](ctx))(result.Eq(eqa))
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for
// the context/readerresult monad, evaluating all computations with ctx.
// The returned predicate checks the laws for a given value of type A.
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

		RR.Of[A],
		RR.Of[B],
		RR.Of[C],

		RR.Of[func(A) A],
		RR.Of[func(A) B],
		RR.Of[func(B) C],
		RR.Of[func(func(A) B) B],

		RR.MonadMap[A, A],
		RR.MonadMap[A, B],
		RR.MonadMap[A, C],
		RR.MonadMap[B, C],

		RR.MonadMap[func(B) C, func(func(A) B) func(A) C],

		RR.MonadChain[A, A],
		RR.MonadChain[A, B],
		RR.MonadChain[A, C],
		RR.MonadChain[B, C],

		RR.MonadAp[A, A],
		RR.MonadAp[A, B],
		RR.MonadAp[B, C],
		RR.MonadAp[A, C],

		RR.MonadAp[func(A) B, B],
		RR.MonadAp[func(A) B, func(A) C],

		ab,
		bc,
	)
}
