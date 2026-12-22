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

import (
	"context"

	"github.com/IBM/fp-go/v2/context/readerreaderioresult"
	"github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/eithert"
	"github.com/IBM/fp-go/v2/internal/readert"
	"github.com/IBM/fp-go/v2/readerio"
)

// monadChainResult sequences an effect with a function of its outcome, success or failure.
func monadChainResult[C, A, B any](fa Effect[C, A], f func(Result[A]) Effect[C, B]) Effect[C, B] {
	return readert.MonadChain(readerio.MonadChain[context.Context, Result[A], Result[B]], fa, f)
}

// MonadMapLeft transforms the error of a failed effect. A success is left unchanged.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the success value
//
// Parameters:
//   - fa: The effect whose error is transformed
//   - f: The function applied to the error
//
// Returns:
//   - Effect[C, A]: An effect that fails with f applied to the error of fa
//
// See Also:
//   - MapLeft: The curried form
//
//go:inline
func MonadMapLeft[C, A any](fa Effect[C, A], f Endomorphism[error]) Effect[C, A] {
	return readerreaderioresult.MonadMapLeft(fa, f)
}

// MapLeft transforms the error of a failed effect. A success is left unchanged.
//
// This corresponds to Effect.mapError in effect-ts.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the success value
//
// Parameters:
//   - f: The function applied to the error
//
// Returns:
//   - Operator[C, A, A]: A function that transforms the error of an effect
//
// See Also:
//   - MonadMapLeft: The uncurried form
//   - MapErrorAs: Transforms only errors of a specific type
//
//go:inline
func MapLeft[C, A any](f Endomorphism[error]) Operator[C, A, A] {
	return readerreaderioresult.MapLeft[C, A](f)
}

// MonadFold handles both outcomes of an effect with an effectful handler.
//
// If fa succeeds, onRight receives its value; if it fails, onLeft receives its error.
// A failure of the handler is the failure of the result.
//
// A cancellation of the context.Context is a failure like any other and also reaches
// the handler, unlike in effect-ts. See "Errors and Cancellation" in the package
// documentation.
//
// Type Parameters:
//   - C: The dependencies required by the effects
//   - A: The type of the value produced by fa
//   - B: The type of the value produced by the handlers
//
// Parameters:
//   - fa: The effect whose outcome is handled
//   - onLeft: The handler for a failure
//   - onRight: The handler for a success
//
// Returns:
//   - Effect[C, B]: The effect produced by the handler for the outcome of fa
//
// See Also:
//   - Fold: The curried form
//
//go:inline
func MonadFold[C, A, B any](fa Effect[C, A], onLeft Kleisli[C, error, B], onRight Kleisli[C, A, B]) Effect[C, B] {
	return Fold(onLeft, onRight)(fa)
}

// Fold handles both outcomes of an effect with an effectful handler.
//
// If the effect succeeds, onRight receives its value; if it fails, onLeft receives its
// error. A failure of the handler is the failure of the result. Unlike Chain followed by
// ChainLeft, a failure of onRight is not passed to onLeft. This corresponds to
// Effect.matchEffect in effect-ts.
//
// A cancellation of the context.Context is a failure like any other and also reaches
// the handler, unlike in effect-ts. See "Errors and Cancellation" in the package
// documentation.
//
// Type Parameters:
//   - C: The dependencies required by the effects
//   - A: The type of the value produced by the effect
//   - B: The type of the value produced by the handlers
//
// Parameters:
//   - onLeft: The handler for a failure
//   - onRight: The handler for a success
//
// Returns:
//   - Operator[C, A, B]: A function from an effect to the effect produced by the handler
//
// See Also:
//   - MonadFold: The uncurried form
//   - GetOrElse: Recovers from a failure with a pure value
//   - ChainLeft: Recovers from a failure and keeps a success unchanged
func Fold[C, A, B any](onLeft Kleisli[C, error, B], onRight Kleisli[C, A, B]) Operator[C, A, B] {
	return eithert.MatchE(monadChainResult[C, A, B], onLeft, onRight)
}

// GetOrElse recovers from a failure with a value computed from the error.
//
// A success is left unchanged. The resulting effect does not fail. This corresponds to
// Effect.orElseSucceed and Effect.catchAll with a succeeding handler in effect-ts.
//
// A cancellation of the context.Context is a failure like any other and also reaches
// the handler, unlike in effect-ts. See "Errors and Cancellation" in the package
// documentation.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the success value
//
// Parameters:
//   - onLeft: The function that computes the fallback value from the error
//
// Returns:
//   - Operator[C, A, A]: A function that replaces a failure by the fallback value
//
// See Also:
//   - OrElse: Recovers with an effect that may fail
//   - Fold: Handles both outcomes
func GetOrElse[C, A any](onLeft func(error) A) Operator[C, A, A] {
	return Fold(function.Flow2(onLeft, Of[C, A]), Of[C, A])
}

// OrElse recovers from a failure with an effect computed from the error.
//
// A success is left unchanged. If the recovery effect fails, its error is the error of
// the result. This is an alias for ChainLeft and corresponds to Effect.catchAll in
// effect-ts.
//
// A cancellation of the context.Context is a failure like any other and also reaches
// the handler, unlike in effect-ts. See "Errors and Cancellation" in the package
// documentation.
//
// Type Parameters:
//   - C: The dependencies required by the effects
//   - A: The type of the success value
//
// Parameters:
//   - onLeft: The function that produces the recovery effect from the error
//
// Returns:
//   - Operator[C, A, A]: A function that recovers from a failure
//
// See Also:
//   - ChainLeft: Identical behaviour
//   - GetOrElse: Recovers with a pure value
//   - Alt: Recovers with an effect that does not depend on the error
//
//go:inline
func OrElse[C, A any](onLeft Kleisli[C, error, A]) Operator[C, A, A] {
	return ChainLeft(onLeft)
}
