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
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerio"
	"github.com/IBM/fp-go/v2/readerresult"
)

// MonadChainReaderK chains a function that returns a Reader of the dependencies.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the input value
//   - B: The type of the output value
//
// Parameters:
//   - ma: The effect to chain
//   - f: The function that returns a Reader
//
// Returns:
//   - Effect[C, B]: An effect that produces the value of the Reader
//
// See Also:
//   - ChainReaderK: The curried form
//
//go:inline
func MonadChainReaderK[C, A, B any](ma Effect[C, A], f reader.Kleisli[C, A, B]) Effect[C, B] {
	return readerreaderioresult.MonadChainReaderK(ma, f)
}

// MonadChainFirstReaderK runs a function that returns a Reader of the dependencies and
// keeps the original value.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - ma: The effect to chain
//   - f: The function that returns a Reader
//
// Returns:
//   - Effect[C, A]: An effect that produces the value of ma
//
// See Also:
//   - ChainFirstReaderK: The curried form
//
//go:inline
func MonadChainFirstReaderK[C, A, B any](ma Effect[C, A], f reader.Kleisli[C, A, B]) Effect[C, A] {
	return readerreaderioresult.MonadChainFirstReaderK(ma, f)
}

// MonadTapReaderK is an alias for MonadChainFirstReaderK.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - ma: The effect to chain
//   - f: The function that returns a Reader
//
// Returns:
//   - Effect[C, A]: An effect that produces the value of ma
//
// See Also:
//   - TapReaderK: The curried form
//
//go:inline
func MonadTapReaderK[C, A, B any](ma Effect[C, A], f reader.Kleisli[C, A, B]) Effect[C, A] {
	return readerreaderioresult.MonadTapReaderK(ma, f)
}

// ChainFirstReaderK runs a function that returns a Reader of the dependencies and keeps
// the original value.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - f: The function that returns a Reader
//
// Returns:
//   - Operator[C, A, A]: A function that runs the Reader and keeps the original value
//
// See Also:
//   - ChainReaderK: Produces the value of the Reader
//   - TapReaderK: An alias
//
//go:inline
func ChainFirstReaderK[C, A, B any](f reader.Kleisli[C, A, B]) Operator[C, A, A] {
	return readerreaderioresult.ChainFirstReaderK(f)
}

// TapReaderK is an alias for ChainFirstReaderK.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - f: The function that returns a Reader
//
// Returns:
//   - Operator[C, A, A]: A function that runs the Reader and keeps the original value
//
// See Also:
//   - ChainFirstReaderK: Identical behaviour
//
//go:inline
func TapReaderK[C, A, B any](f reader.Kleisli[C, A, B]) Operator[C, A, A] {
	return readerreaderioresult.TapReaderK(f)
}

// MonadChainReaderIOK chains a function that returns a ReaderIO of the dependencies.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the input value
//   - B: The type of the output value
//
// Parameters:
//   - ma: The effect to chain
//   - f: The function that returns a ReaderIO
//
// Returns:
//   - Effect[C, B]: An effect that produces the value of the ReaderIO
//
// See Also:
//   - ChainReaderIOK: The curried form
//
//go:inline
func MonadChainReaderIOK[C, A, B any](ma Effect[C, A], f readerio.Kleisli[C, A, B]) Effect[C, B] {
	return readerreaderioresult.MonadChainReaderIOK(ma, f)
}

// MonadChainFirstReaderIOK runs a function that returns a ReaderIO of the dependencies
// and keeps the original value.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - ma: The effect to chain
//   - f: The function that returns a ReaderIO
//
// Returns:
//   - Effect[C, A]: An effect that produces the value of ma
//
// See Also:
//   - ChainFirstReaderIOK: The curried form
//
//go:inline
func MonadChainFirstReaderIOK[C, A, B any](ma Effect[C, A], f readerio.Kleisli[C, A, B]) Effect[C, A] {
	return readerreaderioresult.MonadChainFirstReaderIOK(ma, f)
}

// MonadTapReaderIOK is an alias for MonadChainFirstReaderIOK.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - ma: The effect to chain
//   - f: The function that returns a ReaderIO
//
// Returns:
//   - Effect[C, A]: An effect that produces the value of ma
//
// See Also:
//   - TapReaderIOK: The curried form
//
//go:inline
func MonadTapReaderIOK[C, A, B any](ma Effect[C, A], f readerio.Kleisli[C, A, B]) Effect[C, A] {
	return readerreaderioresult.MonadTapReaderIOK(ma, f)
}

// ChainFirstReaderIOK runs a function that returns a ReaderIO of the dependencies and
// keeps the original value.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - f: The function that returns a ReaderIO
//
// Returns:
//   - Operator[C, A, A]: A function that runs the ReaderIO and keeps the original value
//
// See Also:
//   - ChainReaderIOK: Produces the value of the ReaderIO
//   - TapReaderIOK: An alias
//
//go:inline
func ChainFirstReaderIOK[C, A, B any](f readerio.Kleisli[C, A, B]) Operator[C, A, A] {
	return readerreaderioresult.ChainFirstReaderIOK(f)
}

// TapReaderIOK is an alias for ChainFirstReaderIOK.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - f: The function that returns a ReaderIO
//
// Returns:
//   - Operator[C, A, A]: A function that runs the ReaderIO and keeps the original value
//
// See Also:
//   - ChainFirstReaderIOK: Identical behaviour
//
//go:inline
func TapReaderIOK[C, A, B any](f readerio.Kleisli[C, A, B]) Operator[C, A, A] {
	return readerreaderioresult.TapReaderIOK(f)
}

// MonadChainReaderResultK chains a function that returns a ReaderResult of the
// dependencies. A failure of the ReaderResult is the failure of the effect.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the input value
//   - B: The type of the output value
//
// Parameters:
//   - ma: The effect to chain
//   - f: The function that returns a ReaderResult
//
// Returns:
//   - Effect[C, B]: An effect that produces the value of the ReaderResult
//
// See Also:
//   - ChainReaderResultK: The curried form
//
//go:inline
func MonadChainReaderResultK[C, A, B any](ma Effect[C, A], f readerresult.Kleisli[C, A, B]) Effect[C, B] {
	return readerreaderioresult.MonadChainReaderEitherK(ma, f)
}

// ChainReaderResultK chains a function that returns a ReaderResult of the dependencies.
// A failure of the ReaderResult is the failure of the effect.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the input value
//   - B: The type of the output value
//
// Parameters:
//   - f: The function that returns a ReaderResult
//
// Returns:
//   - Operator[C, A, B]: A function that chains the ReaderResult
//
// See Also:
//   - ChainReaderResultIK: The idiomatic version for functions that return (B, error)
//   - ChainFirstReaderResultK: Keeps the original value
//
//go:inline
func ChainReaderResultK[C, A, B any](f readerresult.Kleisli[C, A, B]) Operator[C, A, B] {
	return readerreaderioresult.ChainReaderEitherK(f)
}

// MonadChainFirstReaderResultK runs a function that returns a ReaderResult of the
// dependencies and keeps the original value. A failure of the ReaderResult is the
// failure of the effect.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - ma: The effect to chain
//   - f: The function that returns a ReaderResult
//
// Returns:
//   - Effect[C, A]: An effect that produces the value of ma
//
// See Also:
//   - ChainFirstReaderResultK: The curried form
//
//go:inline
func MonadChainFirstReaderResultK[C, A, B any](ma Effect[C, A], f readerresult.Kleisli[C, A, B]) Effect[C, A] {
	return readerreaderioresult.MonadChainFirstReaderEitherK(ma, f)
}

// MonadTapReaderResultK is an alias for MonadChainFirstReaderResultK.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - ma: The effect to chain
//   - f: The function that returns a ReaderResult
//
// Returns:
//   - Effect[C, A]: An effect that produces the value of ma
//
// See Also:
//   - TapReaderResultK: The curried form
//
//go:inline
func MonadTapReaderResultK[C, A, B any](ma Effect[C, A], f readerresult.Kleisli[C, A, B]) Effect[C, A] {
	return readerreaderioresult.MonadTapReaderEitherK(ma, f)
}

// ChainFirstReaderResultK runs a function that returns a ReaderResult of the
// dependencies and keeps the original value. A failure of the ReaderResult is the
// failure of the effect.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - f: The function that returns a ReaderResult
//
// Returns:
//   - Operator[C, A, A]: A function that runs the ReaderResult and keeps the original value
//
// See Also:
//   - ChainReaderResultK: Produces the value of the ReaderResult
//   - TapReaderResultK: An alias
//
//go:inline
func ChainFirstReaderResultK[C, A, B any](f readerresult.Kleisli[C, A, B]) Operator[C, A, A] {
	return readerreaderioresult.ChainFirstReaderEitherK(f)
}

// TapReaderResultK is an alias for ChainFirstReaderResultK.
//
// Type Parameters:
//   - C: The dependencies required by the effect
//   - A: The type of the value
//   - B: The type of the discarded value
//
// Parameters:
//   - f: The function that returns a ReaderResult
//
// Returns:
//   - Operator[C, A, A]: A function that runs the ReaderResult and keeps the original value
//
// See Also:
//   - ChainFirstReaderResultK: Identical behaviour
//
//go:inline
func TapReaderResultK[C, A, B any](f readerresult.Kleisli[C, A, B]) Operator[C, A, A] {
	return readerreaderioresult.TapReaderEitherK(f)
}
