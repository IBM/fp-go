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

package identity

import (
	"github.com/IBM/fp-go/v2/function"
)

// MonadAp applies a function to a value in the Identity monad context.
// Since Identity has no computational context, this is just function application.
//
// This is the uncurried version of Ap.
//
// Implements the Fantasy Land Apply specification:
// https://github.com/fantasyland/fantasy-land?tab=readme-ov-file#apply
func MonadAp[B, A any](fab func(A) B, fa A) B {
	return fab(fa)
}

// Ap applies a wrapped function to a wrapped value.
// Returns a function that takes a function and applies the value to it.
//
// This is the curried version of MonadAp, useful for composition with Pipe.
//
// Implements the Fantasy Land Apply specification:
// https://github.com/fantasyland/fantasy-land?tab=readme-ov-file#apply
func Ap[B, A any](fa A) Operator[func(A) B, B] {
	// fused: function.Bind2nd goes through MonadAp as a function value
	return func(fab func(A) B) B { return fab(fa) }
}

// MonadMap transforms a value using a function in the Identity monad context.
// Since Identity has no computational context, this is just function application.
//
// This is the uncurried version of Map.
//
// Implements the Fantasy Land Functor specification:
// https://github.com/fantasyland/fantasy-land?tab=readme-ov-file#functor
func MonadMap[A, B any](fa A, f func(A) B) B {
	return f(fa)
}

// Map transforms a value using a function.
// Returns the function itself since Identity adds no context.
//
// This is the curried version of MonadMap, useful for composition with Pipe.
//
// Implements the Fantasy Land Functor specification:
// https://github.com/fantasyland/fantasy-land?tab=readme-ov-file#functor
func Map[A, B any](f func(A) B) Operator[A, B] {
	return f
}

// MonadMapTo replaces a value with a constant, ignoring the input.
//
// This is the uncurried version of MapTo.
func MonadMapTo[A, B any](_ A, b B) B {
	return b
}

// MapTo replaces any value with a constant value.
// Returns a function that ignores its input and returns the constant.
//
// This is the curried version of MonadMapTo, useful for composition with Pipe.
func MapTo[A, B any](b B) func(A) B {
	return function.Constant1[A](b)
}

// Of wraps a value in the Identity monad.
// Since Identity has no computational context, this is just the identity function.
//
// This is the Pointed/Applicative "pure" operation.
//
// Implements the Fantasy Land Applicative specification:
// https://github.com/fantasyland/fantasy-land?tab=readme-ov-file#applicative
//
//go:inline
func Of[A any](a A) A {
	return a
}

// MonadChain applies a Kleisli arrow to a value in the Identity monad context.
// Since Identity has no computational context, this is just function application.
//
// This is the uncurried version of Chain, also known as "bind" or "flatMap".
//
// Implements the Fantasy Land Chain specification:
// https://github.com/fantasyland/fantasy-land?tab=readme-ov-file#chain
func MonadChain[A, B any](ma A, f Kleisli[A, B]) B {
	return f(ma)
}

// Chain applies a Kleisli arrow to a value.
// Returns the function itself since Identity adds no context.
//
// This is the curried version of MonadChain, also known as "bind" or "flatMap".
// Useful for composition with Pipe.
//
// Implements the Fantasy Land Chain specification:
// https://github.com/fantasyland/fantasy-land?tab=readme-ov-file#chain
//
//go:inline
func Chain[A, B any](f Kleisli[A, B]) Operator[A, B] {
	return f
}

// MonadChainFirst executes a computation for its effect but returns the original value.
// Useful for side effects like logging while preserving the original value.
//
// This is the uncurried version of ChainFirst.
func MonadChainFirst[A, B any](fa A, f Kleisli[A, B]) A {
	// fused: chain.MonadChainFirst builds a Kleisli and a Constant1 closure
	f(fa)
	return fa
}

// ChainFirst executes a computation for its effect but returns the original value.
// Useful for side effects like logging while preserving the original value.
//
// This is the curried version of MonadChainFirst, useful for composition with Pipe.
func ChainFirst[A, B any](f Kleisli[A, B]) Operator[A, A] {
	// fused: chain.ChainFirst builds a Kleisli and a Constant1 closure per call
	return func(fa A) A {
		f(fa)
		return fa
	}
}

// MonadFlap applies a value to a function, flipping the normal application order.
// Instead of applying a function to a value, it applies a value to a function.
//
// This is the uncurried version of Flap.
func MonadFlap[B, A any](fab func(A) B, a A) B {
	// fused: functor.MonadFlap builds a flap closure
	return fab(a)
}

// Flap applies a value to a function, flipping the normal application order.
// Returns a function that takes a function and applies the value to it.
//
// This is the curried version of MonadFlap, useful for composition with Pipe.
// Useful when you have a value and want to apply it to multiple functions.
//
//go:inline
func Flap[B, A any](a A) Operator[func(A) B, B] {
	// fused: functor.Flap goes through Map as a function value
	return func(fab func(A) B) B { return fab(a) }
}

// Extract extracts the value from the Identity monad.
// Since Identity has no computational context, this is just the identity function.
//
// This is the Comonad "extract" operation.
//
// Implements the Fantasy Land Comonad specification:
// https://github.com/fantasyland/fantasy-land?tab=readme-ov-file#comonad
//
//go:inline
func Extract[A any](a A) A {
	return a
}

// Extend extends a computation over the Identity monad.
// Since Identity has no computational context, this is just function application.
//
// This is the Comonad "extend" operation, also known as "cobind".
//
// Implements the Fantasy Land Extend specification:
// https://github.com/fantasyland/fantasy-land?tab=readme-ov-file#extend
//
//go:inline
func Extend[A, B any](f func(A) B) Operator[A, B] {
	return f
}
