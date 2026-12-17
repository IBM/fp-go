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

package either

// MonadExtend applies a function to an Either value, where the function receives the entire Either as input.
// This is the Extend (or Comonad) operation that allows computations to depend on the context.
//
// If the Either is Left, it returns Left unchanged without applying the function.
// If the Either is Right, it applies the function to the entire Either and wraps the result in a Right.
//
// Type Parameters:
//   - E: The error type (Left channel)
//   - A: The input value type (Right channel)
//   - B: The output value type
//
// Parameters:
//   - fa: The Either value to extend
//   - f: Function that takes the entire Either[E, A] and produces a value of type B
//
// Returns:
//   - Either[E, B]: Left if input was Left, otherwise Right containing the result of f(fa)
//
//go:inline
func MonadExtend[E, A, B any](fa Either[E, A], f func(Either[E, A]) B) Either[E, B] {
	_, e := Unwrap(fa)
	if IsLeft(fa) {
		return Left[B](e)
	}
	return Right[E](f(fa))
}

// Extend is the curried version of [MonadExtend].
// It returns a function that applies the given function to an Either value.
//
// Type Parameters:
//   - E: The error type (Left channel)
//   - A: The input value type (Right channel)
//   - B: The output value type
//
// Parameters:
//   - f: Function that takes the entire Either[E, A] and produces a value of type B
//
// Returns:
//   - Operator[E, A, B]: A function that transforms Either[E, A] to Either[E, B]
//
//go:inline
func Extend[E, A, B any](f func(Either[E, A]) B) Operator[E, A, B] {
	return func(fa Either[E, A]) Either[E, B] {
		return MonadExtend(fa, f)
	}
}
