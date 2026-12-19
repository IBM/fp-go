// Copyright (c) 2024 - 2025 IBM Corp.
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

package io

import (
	"github.com/IBM/fp-go/v2/internal/monad"
)

type (
	// ioMonad implements the Pointed, Functor, Applicative and Monad type classes for IO.
	ioMonad[A, B any] struct{}

	// IOMonad represents the monad type class for IO.
	// A monad combines the capabilities of Functor, Applicative, and Pointed
	// with the ability to chain computations (Chain/FlatMap).
	IOMonad[A, B any] = monad.Monad[A, B, IO[A], IO[B], IO[func(A) B]]
)

// Of lifts a pure value into the IO context.
// This is the pointed functor operation that wraps a value in an IO computation.
//
// Example:
//
//	app := io.Applicative[int, string]()
//	ioValue := app.Of(42) // IO[int] that returns 42
//	result := ioValue()   // 42
func (o *ioMonad[A, B]) Of(a A) IO[A] {
	return Of(a)
}

// Map transforms the result of an IO computation by applying a function to it.
// This is the functor operation that allows mapping over wrapped values.
//
// Example:
//
//	app := io.Applicative[int, string]()
//	double := N.Mul(2)
//	ioValue := app.Of(21)
//	doubled := app.Map(double)(ioValue)
//	result := doubled() // 42
func (o *ioMonad[A, B]) Map(f func(A) B) Operator[A, B] {
	return Map(f)
}

// Ap applies a wrapped function to a wrapped value, both in the IO context.
// This operation uses parallel execution by default, running the function and
// value computations concurrently for better performance.
//
// The Ap operation is useful for applying multi-argument functions in a curried
// fashion within the IO context.
//
// Example:
//
//	app := io.Applicative[int, int]()
//	add := func(a int) func(int) int {
//		return func(b int) int { return a + b }
//	}
//	ioFunc := app.Of(add(10))  // IO[func(int) int]
//	ioValue := app.Of(32)      // IO[int]
//	result := app.Ap(ioValue)(ioFunc)
//	value := result() // 42
func (o *ioMonad[A, B]) Ap(fa IO[A]) Operator[func(A) B, B] {
	return Ap[B](fa)
}

// Chain sequences an IO computation with a function that returns the next IO computation.
func (o *ioMonad[A, B]) Chain(f Kleisli[A, B]) Operator[A, B] {
	return Chain(f)
}

// Monad returns an instance of the Monad type class for IO.
// This provides a structured way to access monadic operations (Of, Map, Chain, Ap)
// for IO computations.
//
// Example:
//
//	m := io.Monad[int, string]()
//	result := m.Chain(func(n int) io.IO[string] {
//	    return io.Of(strconv.Itoa(n))
//	})(m.Of(42))
func Monad[A, B any]() IOMonad[A, B] {
	return &ioMonad[A, B]{}
}
