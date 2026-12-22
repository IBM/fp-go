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

package effect

import "github.com/IBM/fp-go/v2/context/readerreaderioresult"

// MonadMap transforms the success value of an effect with a pure function.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the input value
//   - B: The type of the output value
//
// Parameters:
//   - fa: The effect to transform
//   - f: The function applied to the success value
//
// Returns:
//   - Effect[C, B]: An effect that produces f applied to the value of fa
//
// See Also:
//   - Map: The curried form
//
//go:inline
func MonadMap[C, A, B any](fa Effect[C, A], f func(A) B) Effect[C, B] {
	return readerreaderioresult.MonadMap(fa, f)
}

// MonadMapTo replaces the success value of an effect with a constant.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the discarded value
//   - B: The type of the constant
//
// Parameters:
//   - fa: The effect whose value is replaced
//   - b: The constant value
//
// Returns:
//   - Effect[C, B]: An effect that runs fa and produces b if fa succeeds
//
// See Also:
//   - MapTo: The curried form
//
//go:inline
func MonadMapTo[C, A, B any](fa Effect[C, A], b B) Effect[C, B] {
	return readerreaderioresult.MonadMapTo(fa, b)
}

// MapTo replaces the success value of an effect with a constant.
//
// The effect still runs and its failure is kept; only the success value is replaced.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the discarded value
//   - B: The type of the constant
//
// Parameters:
//   - b: The constant value
//
// Returns:
//   - Operator[C, A, B]: A function that replaces the success value with b
//
// See Also:
//   - MonadMapTo: The uncurried form
//   - Map: Transforms the value with a function
//
//go:inline
func MapTo[C, A, B any](b B) Operator[C, A, B] {
	return readerreaderioresult.MapTo[C, A](b)
}

// MonadChain sequences two effects, where the second depends on the value of the first.
//
// Type Parameters:
//   - C: The dependencies required by the effects
//   - A: The type of the value produced by fa
//   - B: The type of the value produced by f
//
// Parameters:
//   - fa: The first effect
//   - f: The function that produces the second effect from the value of fa
//
// Returns:
//   - Effect[C, B]: An effect that runs fa, then the effect produced by f
//
// See Also:
//   - Chain: The curried form
//
//go:inline
func MonadChain[C, A, B any](fa Effect[C, A], f Kleisli[C, A, B]) Effect[C, B] {
	return readerreaderioresult.MonadChain(fa, f)
}

// MonadChainFirst sequences two effects and keeps the value of the first.
//
// Type Parameters:
//   - C: The dependencies required by the effects
//   - A: The type of the value produced by fa
//   - B: The type of the discarded value produced by f
//
// Parameters:
//   - fa: The first effect
//   - f: The function that produces the second effect from the value of fa
//
// Returns:
//   - Effect[C, A]: An effect that runs both effects and produces the value of fa
//
// See Also:
//   - ChainFirst: The curried form
//   - MonadTap: An alias
//
//go:inline
func MonadChainFirst[C, A, B any](fa Effect[C, A], f Kleisli[C, A, B]) Effect[C, A] {
	return readerreaderioresult.MonadChainFirst(fa, f)
}

// MonadTap is an alias for MonadChainFirst.
//
// Type Parameters:
//   - C: The dependencies required by the effects
//   - A: The type of the value produced by fa
//   - B: The type of the discarded value produced by f
//
// Parameters:
//   - fa: The first effect
//   - f: The function that produces the side effect from the value of fa
//
// Returns:
//   - Effect[C, A]: An effect that runs both effects and produces the value of fa
//
// See Also:
//   - Tap: The curried form
//
//go:inline
func MonadTap[C, A, B any](fa Effect[C, A], f Kleisli[C, A, B]) Effect[C, A] {
	return readerreaderioresult.MonadTap(fa, f)
}

// MonadAp applies the function produced by fab to the value produced by fa.
//
// Both effects run in parallel, like Ap. If one of them fails, the other one is cancelled.
//
// Type Parameters:
//   - C: The dependencies required by the effects
//   - A: The type of the argument
//   - B: The type of the result
//
// Parameters:
//   - fab: The effect that produces the function
//   - fa: The effect that produces the argument
//
// Returns:
//   - Effect[C, B]: An effect that produces the function applied to the argument
//
// See Also:
//   - Ap: The curried form
//   - MonadApSeq: Runs the effects one after the other
//   - MonadApPar: Runs the effects in parallel
//
//go:inline
func MonadAp[C, A, B any](fab Effect[C, func(A) B], fa Effect[C, A]) Effect[C, B] {
	return readerreaderioresult.MonadAp(fab, fa)
}

// MonadApSeq applies the function produced by fab to the value produced by fa, running
// fab first and fa afterwards.
//
// A failure of the function effect does not stop fa: both effects always run, and the
// result fails with the first error. See "Traversal" in the package documentation.
//
// Type Parameters:
//   - C: The dependencies required by the effects
//   - A: The type of the argument
//   - B: The type of the result
//
// Parameters:
//   - fab: The effect that produces the function
//   - fa: The effect that produces the argument
//
// Returns:
//   - Effect[C, B]: An effect that produces the function applied to the argument
//
// See Also:
//   - ApSeq: The curried form
//
//go:inline
func MonadApSeq[C, A, B any](fab Effect[C, func(A) B], fa Effect[C, A]) Effect[C, B] {
	return readerreaderioresult.MonadApSeq(fab, fa)
}

// MonadApPar applies the function produced by fab to the value produced by fa, running
// both effects in parallel. If one of them fails, the other one is cancelled.
//
// Type Parameters:
//   - C: The dependencies required by the effects
//   - A: The type of the argument
//   - B: The type of the result
//
// Parameters:
//   - fab: The effect that produces the function
//   - fa: The effect that produces the argument
//
// Returns:
//   - Effect[C, B]: An effect that produces the function applied to the argument
//
// See Also:
//   - ApPar: The curried form
//
//go:inline
func MonadApPar[C, A, B any](fab Effect[C, func(A) B], fa Effect[C, A]) Effect[C, B] {
	return readerreaderioresult.MonadApPar(fab, fa)
}

// MonadFlap applies the function produced by an effect to a fixed value.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - B: The type of the result
//   - A: The type of the fixed value
//
// Parameters:
//   - fab: The effect that produces the function
//   - a: The value the function is applied to
//
// Returns:
//   - Effect[C, B]: An effect that produces the function applied to a
//
// See Also:
//   - Flap: The curried form
//
//go:inline
func MonadFlap[C, B, A any](fab Effect[C, func(A) B], a A) Effect[C, B] {
	return readerreaderioresult.MonadFlap(fab, a)
}

// Flap applies the function produced by an effect to a fixed value.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - B: The type of the result
//   - A: The type of the fixed value
//
// Parameters:
//   - a: The value the function is applied to
//
// Returns:
//   - Operator[C, func(A) B, B]: A function from an effect of a function to an effect of its result
//
// See Also:
//   - MonadFlap: The uncurried form
//   - Ap: Applies a function to the value of an effect
//
//go:inline
func Flap[C, B, A any](a A) Operator[C, func(A) B, B] {
	return readerreaderioresult.Flap[C, B](a)
}
