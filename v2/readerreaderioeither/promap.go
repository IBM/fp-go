// Copyright (c) 2025 IBM Corp.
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

package readerreaderioeither

import (
	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerioeither"
)

// Local changes the outer environment of a ReaderReaderIOEither using a pure function.
//
//go:inline
func Local[C, E, A, R1, R2 any](f func(R2) R1) func(ReaderReaderIOEither[R1, C, E, A]) ReaderReaderIOEither[R2, C, E, A] {
	return reader.Local[ReaderIOEither[C, E, A]](f)
}

// LocalIOK changes the outer environment of a ReaderReaderIOEither using an IO computation.
// The IO runs every time the resulting computation is executed, before the original computation.
//
//go:inline
func LocalIOK[C, E, A, R1, R2 any](f io.Kleisli[R2, R1]) func(ReaderReaderIOEither[R1, C, E, A]) ReaderReaderIOEither[R2, C, E, A] {
	return LocalReaderIOEitherK[A](F.Flow2(f, readerioeither.FromIO[C, E, R1]))
}

// LocalIOEitherK changes the outer environment of a ReaderReaderIOEither using an IOEither computation.
// If the IOEither fails, the original computation is not executed.
//
//go:inline
func LocalIOEitherK[C, A, R1, R2, E any](f ioeither.Kleisli[E, R2, R1]) func(ReaderReaderIOEither[R1, C, E, A]) ReaderReaderIOEither[R2, C, E, A] {
	return LocalReaderIOEitherK[A](F.Flow2(f, readerioeither.FromIOEither[C, E, R1]))
}

// LocalEitherK changes the outer environment of a ReaderReaderIOEither using an Either-returning function.
// If the Either is Left, the original computation is not executed.
//
//go:inline
func LocalEitherK[C, A, R1, R2, E any](f either.Kleisli[E, R2, R1]) func(ReaderReaderIOEither[R1, C, E, A]) ReaderReaderIOEither[R2, C, E, A] {
	return LocalReaderIOEitherK[A](F.Flow2(f, readerioeither.FromEither[C, E, R1]))
}

// LocalReaderIOEitherK changes the outer environment of a ReaderReaderIOEither using a ReaderIOEither
// computation that has access to the inner environment. If it fails, the original computation is not executed.
//
//go:inline
func LocalReaderIOEitherK[A, C, E, R1, R2 any](f readerioeither.Kleisli[C, E, R2, R1]) func(ReaderReaderIOEither[R1, C, E, A]) ReaderReaderIOEither[R2, C, E, A] {
	return F.Flow2(
		readerioeither.Chain[C, E, R1, A],
		reader.Local[ReaderIOEither[C, E, A]](f),
	)
}

// LocalReaderK changes the outer environment of a ReaderReaderIOEither using a Reader on the inner environment.
//
//go:inline
func LocalReaderK[E, A, C, R1, R2 any](f reader.Kleisli[C, R2, R1]) func(ReaderReaderIOEither[R1, C, E, A]) ReaderReaderIOEither[R2, C, E, A] {
	return LocalReaderIOEitherK[A](F.Flow2(f, readerioeither.FromReader[E, C, R1]))
}

// LocalReaderReaderIOEitherK changes the outer environment of a ReaderReaderIOEither using a
// ReaderReaderIOEither computation that itself reads the new outer environment.
//
//go:inline
func LocalReaderReaderIOEitherK[A, C, E, R1, R2 any](f Kleisli[R2, C, E, R2, R1]) func(ReaderReaderIOEither[R1, C, E, A]) ReaderReaderIOEither[R2, C, E, A] {
	return LocalReaderIOEitherK[A](reader.AsksReader(f))
}
