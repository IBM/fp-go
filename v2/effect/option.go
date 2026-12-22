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
	"github.com/IBM/fp-go/v2/context/readerreaderioresult"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/readeroption"
)

// FromOption converts an Option into an effect.
//
// Some(a) becomes an effect that succeeds with a; None becomes an effect that fails with
// the error produced by onNone.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the optional value
//
// Parameters:
//   - onNone: Produces the error for None
//
// Returns:
//   - func(Option[A]) Effect[C, A]: A function from an Option to an effect
//
// See Also:
//   - ChainOptionK: Chains a function that returns an Option
//   - FromPredicate: Fails if a predicate does not hold
//
//go:inline
func FromOption[C, A any](onNone Lazy[error]) func(Option[A]) Effect[C, A] {
	return readerreaderioresult.FromOption[C, A](onNone)
}

// FromPredicate builds an effect that succeeds with its input if the predicate holds and
// fails with the error produced by onFalse otherwise.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//
// Parameters:
//   - pred: The predicate the value must satisfy
//   - onFalse: Produces the error for a value that does not satisfy the predicate
//
// Returns:
//   - Kleisli[C, A, A]: A function from a value to an effect
//
// See Also:
//   - Filter: Applies a predicate to the value of an effect
//   - FromOption: Converts an Option into an effect
//
//go:inline
func FromPredicate[C, A any](pred Predicate[A], onFalse func(A) error) Kleisli[C, A, A] {
	return readerreaderioresult.FromPredicate[C](pred, onFalse)
}

// ChainOptionK chains a function that returns an Option.
//
// If the function returns None, the effect fails with the error produced by onNone.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the input value
//   - B: The type of the optional output value
//
// Parameters:
//   - onNone: Produces the error for None
//
// Returns:
//   - func(option.Kleisli[A, B]) Operator[C, A, B]: A function from the Option function to an operator
//
// See Also:
//   - ChainOptionIK: The idiomatic version for functions that return (B, bool)
//   - FromOption: Converts an Option into an effect
//
//go:inline
func ChainOptionK[C, A, B any](onNone Lazy[error]) func(option.Kleisli[A, B]) Operator[C, A, B] {
	return readerreaderioresult.ChainOptionK[C, A, B](onNone)
}

// FromReaderOption converts a ReaderOption into an effect.
//
// The ReaderOption reads the dependencies. If it returns None, the effect fails with the
// error produced by onNone.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the optional value
//
// Parameters:
//   - onNone: Produces the error for None
//
// Returns:
//   - Kleisli[C, readeroption.ReaderOption[C, A], A]: A function from a ReaderOption to an effect
//
// See Also:
//   - ChainReaderOptionK: Chains a function that returns a ReaderOption
//
//go:inline
func FromReaderOption[C, A any](onNone Lazy[error]) Kleisli[C, readeroption.ReaderOption[C, A], A] {
	return readerreaderioresult.FromReaderOption[C, A](onNone)
}

// ChainReaderOptionK chains a function that returns a ReaderOption.
//
// If the ReaderOption returns None, the effect fails with the error produced by onNone.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the input value
//   - B: The type of the optional output value
//
// Parameters:
//   - onNone: Produces the error for None
//
// Returns:
//   - func(readeroption.Kleisli[C, A, B]) Operator[C, A, B]: A function from the ReaderOption function to an operator
//
// See Also:
//   - ChainFirstReaderOptionK: Keeps the original value
//
//go:inline
func ChainReaderOptionK[C, A, B any](onNone Lazy[error]) func(readeroption.Kleisli[C, A, B]) Operator[C, A, B] {
	return readerreaderioresult.ChainReaderOptionK[C, A, B](onNone)
}

// ChainFirstReaderOptionK runs a function that returns a ReaderOption and keeps the
// original value.
//
// If the ReaderOption returns None, the effect fails with the error produced by onNone.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded optional value
//
// Parameters:
//   - onNone: Produces the error for None
//
// Returns:
//   - func(readeroption.Kleisli[C, A, B]) Operator[C, A, A]: A function from the ReaderOption function to an operator
//
// See Also:
//   - ChainReaderOptionK: Produces the optional value
//   - TapReaderOptionK: An alias
//
//go:inline
func ChainFirstReaderOptionK[C, A, B any](onNone Lazy[error]) func(readeroption.Kleisli[C, A, B]) Operator[C, A, A] {
	return readerreaderioresult.ChainFirstReaderOptionK[C, A, B](onNone)
}

// TapReaderOptionK is an alias for ChainFirstReaderOptionK.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded optional value
//
// Parameters:
//   - onNone: Produces the error for None
//
// Returns:
//   - func(readeroption.Kleisli[C, A, B]) Operator[C, A, A]: A function from the ReaderOption function to an operator
//
// See Also:
//   - ChainFirstReaderOptionK: Identical behaviour
//
//go:inline
func TapReaderOptionK[C, A, B any](onNone Lazy[error]) func(readeroption.Kleisli[C, A, B]) Operator[C, A, A] {
	return readerreaderioresult.TapReaderOptionK[C, A, B](onNone)
}
