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

// Package testing provides law test helpers for the idiomatic Result monad.
package testing

import (
	"testing"

	ET "github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	R "github.com/IBM/fp-go/v2/idiomatic/result"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
)

type hkt[A any] = ET.Either[error, A]

func eq[A any](eqa EQ.Eq[A]) EQ.Eq[hkt[A]] {
	return EQ.FromEquals(func(l, r hkt[A]) bool {
		return R.Eq(eqa)(ET.UnwrapError(l))(ET.UnwrapError(r))
	})
}

func of[A any](a A) hkt[A] {
	return ET.TryCatchError(R.Of(a))
}

func mmap[A, B any](fa hkt[A], f func(A) B) hkt[B] {
	return ET.TryCatchError(R.Map(f)(ET.UnwrapError(fa)))
}

func chain[A, B any](fa hkt[A], f func(A) hkt[B]) hkt[B] {
	return ET.TryCatchError(R.Chain(func(a A) (B, error) { return ET.UnwrapError(f(a)) })(ET.UnwrapError(fa)))
}

func ap[B, A any](fab hkt[func(A) B], fa hkt[A]) hkt[B] {
	return ET.TryCatchError(R.Ap[B](ET.UnwrapError(fa))(ET.UnwrapError(fab)))
}

// AssertLaws asserts the functor, apply, applicative, chain and monad laws for the idiomatic
// Result monad. The (value, error) tuples are boxed into an Either so that the generic law
// helpers can be used, all operations under test are the ones of the idiomatic result package.
func AssertLaws[A, B, C any](t *testing.T,
	eqa EQ.Eq[A],
	eqb EQ.Eq[B],
	eqc EQ.Eq[C],

	ab func(A) B,
	bc func(B) C,
) func(a A) bool {

	return L.AssertLaws(t,
		eq(eqa),
		eq(eqb),
		eq(eqc),

		of[A],
		of[B],
		of[C],

		of[func(A) A],
		of[func(A) B],
		of[func(B) C],
		of[func(func(A) B) B],

		mmap[A, A],
		mmap[A, B],
		mmap[A, C],
		mmap[B, C],

		mmap[func(B) C, func(func(A) B) func(A) C],

		chain[A, A],
		chain[A, B],
		chain[A, C],
		chain[B, C],

		ap[A, A],
		ap[B, A],
		ap[C, B],
		ap[C, A],

		ap[B, func(A) B],
		ap[func(A) C, func(A) B],

		ab,
		bc,
	)
}
