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

// Do creates an empty context of type S to be used with the Bind operation.
// This is the starting point for do-notation style composition.
func Do[S any](
	empty S,
) S {
	return empty
}

// Bind attaches the result of a computation to a context S1 to produce a context S2.
// This enables sequential composition where each step can depend on the results of previous steps.
//
// The setter function takes the result of the computation and returns a function that
// updates the context from S1 to S2.
func Bind[S1, S2, T any](
	setter func(T) func(S1) S2,
	f func(S1) T,
) func(S1) S2 {
	// fused: chain.Bind builds Flip, Flow2 and Pipe closures per call
	return func(s1 S1) S2 {
		return setter(f(s1))(s1)
	}
}

// Let attaches the result of a computation to a context S1 to produce a context S2.
// Similar to Bind, but uses the Functor's Map operation instead of the Monad's Chain.
// This is useful when you want to add a computed value to the context without needing
// the full power of monadic composition.
func Let[S1, S2, T any](
	key func(T) func(S1) S2,
	f func(S1) T,
) func(S1) S2 {
	// fused: functor.Let goes through Map as a function value
	return func(s1 S1) S2 {
		return key(f(s1))(s1)
	}
}

// LetTo attaches a constant value to a context S1 to produce a context S2.
// This is a specialized version of Let that doesn't require a computation function,
// useful when you want to add a known value to the context.
func LetTo[S1, S2, B any](
	key func(B) func(S1) S2,
	b B,
) func(S1) S2 {
	return key(b)
}

// BindTo initializes a new state S1 from a value T.
// This is typically used as the first operation in a do-notation chain to convert
// a plain value into a context that can be used with subsequent Bind operations.
func BindTo[S1, T any](
	setter func(T) S1,
) func(T) S1 {
	return setter
}

// ApS attaches a value to a context S1 to produce a context S2 by considering
// the context and the value concurrently (using Applicative rather than Monad).
// This allows independent computations to be combined without one depending on the result of the other.
//
// Unlike Bind, which sequences operations, ApS can be used when operations are independent
// and can conceptually run in parallel.
func ApS[S1, S2, T any](
	setter func(T) func(S1) S2,
	fa T,
) func(S1) S2 {
	// fused: apply.ApS builds Flip, Flow2 and Ap closures per call
	return func(s1 S1) S2 {
		return setter(fa)(s1)
	}
}
