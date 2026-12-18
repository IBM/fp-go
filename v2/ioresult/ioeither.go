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

package ioresult

import (
	"time"

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/function"
	IOI "github.com/IBM/fp-go/v2/idiomatic/ioresult"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	IOO "github.com/IBM/fp-go/v2/iooption"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/result"
)

func fromIOResultKleisliI[A, B any](f IOI.Kleisli[A, B]) Kleisli[A, B] {
	return function.Flow2(f, TryCatchError[B])
}

func Left[A any](l error) IOResult[A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() Result[A] { return either.Left[A](l) }
}

func Right[A any](r A) IOResult[A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() Result[A] { return either.Right[error](r) }
}

func Of[A any](r A) IOResult[A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() Result[A] { return either.Right[error](r) }
}

func MonadOf[A any](r A) IOResult[A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() Result[A] { return either.Right[error](r) }
}

func LeftIO[A any](ml IO[error]) IOResult[A] {
	return ioeither.LeftIO[A](ml)
}

func RightIO[A any](mr IO[A]) IOResult[A] {
	return ioeither.RightIO[error](mr)
}

func FromEither[A any](e Result[A]) IOResult[A] {
	return ioeither.FromEither(e)
}

func FromResult[A any](e Result[A]) IOResult[A] {
	return ioeither.FromEither(e)
}

func FromEitherI[A any](a A, err error) IOResult[A] {
	return FromEither(result.TryCatchError(a, err))
}

func FromResultI[A any](a A, err error) IOResult[A] {
	return FromEitherI(a, err)
}

func FromOption[A any](onNone func() error) func(o O.Option[A]) IOResult[A] {
	return ioeither.FromOption[A](onNone)
}

func FromIOOption[A any](onNone func() error) func(o IOO.IOOption[A]) IOResult[A] {
	return ioeither.FromIOOption[A](onNone)
}

func ChainOptionK[A, B any](onNone func() error) func(O.Kleisli[A, B]) Operator[A, B] {
	return ioeither.ChainOptionK[A, B](onNone)
}

func MonadChainIOK[A, B any](ma IOResult[A], f io.Kleisli[A, B]) IOResult[B] {
	return ioeither.MonadChainIOK(ma, f)
}

func ChainIOK[A, B any](f io.Kleisli[A, B]) Operator[A, B] {
	return ioeither.ChainIOK[error](f)
}

func ChainLazyK[A, B any](f func(A) Lazy[B]) Operator[A, B] {
	return ioeither.ChainLazyK[error](f)
}

// FromIO creates an [IOResult] from an [IO] instance, invoking [IO] for each invocation of [IOResult]
func FromIO[A any](mr IO[A]) IOResult[A] {
	return ioeither.FromIO[error](mr)
}

// FromLazy creates an [IOResult] from a [Lazy] instance, invoking [Lazy] for each invocation of [IOResult]
func FromLazy[A any](mr Lazy[A]) IOResult[A] {
	return ioeither.FromLazy[error](mr)
}

func MonadMap[A, B any](fa IOResult[A], f func(A) B) IOResult[B] {
	return ioeither.MonadMap(fa, f)
}

func Map[A, B any](f func(A) B) Operator[A, B] {
	return ioeither.Map[error](f)
}

func MonadMapTo[A, B any](fa IOResult[A], b B) IOResult[B] {
	return ioeither.MonadMapTo(fa, b)
}

func MapTo[A, B any](b B) Operator[A, B] {
	return ioeither.MapTo[error, A](b)
}

func MonadChain[A, B any](fa IOResult[A], f Kleisli[A, B]) IOResult[B] {
	return ioeither.MonadChain(fa, f)
}

func Chain[A, B any](f Kleisli[A, B]) Operator[A, B] {
	return ioeither.Chain(f)
}

func MonadChainI[A, B any](fa IOResult[A], f IOI.Kleisli[A, B]) IOResult[B] {
	return ioeither.MonadChain(fa, fromIOResultKleisliI(f))
}

func ChainI[A, B any](f IOI.Kleisli[A, B]) Operator[A, B] {
	return ioeither.Chain(fromIOResultKleisliI(f))
}

func MonadChainEitherK[A, B any](ma IOResult[A], f result.Kleisli[A, B]) IOResult[B] {
	return ioeither.MonadChainEitherK(ma, f)
}

func MonadChainResultK[A, B any](ma IOResult[A], f result.Kleisli[A, B]) IOResult[B] {
	return ioeither.MonadChainEitherK(ma, f)
}

func ChainEitherK[A, B any](f result.Kleisli[A, B]) Operator[A, B] {
	return ioeither.ChainEitherK(f)
}

func ChainResultK[A, B any](f result.Kleisli[A, B]) Operator[A, B] {
	return ioeither.ChainEitherK(f)
}

func MonadAp[B, A any](mab IOResult[func(A) B], ma IOResult[A]) IOResult[B] {
	return ioeither.MonadAp(mab, ma)
}

// Ap is an alias of [ApPar]
func Ap[B, A any](ma IOResult[A]) Operator[func(A) B, B] {
	return ioeither.Ap[B](ma)
}

func MonadApPar[B, A any](mab IOResult[func(A) B], ma IOResult[A]) IOResult[B] {
	return ioeither.MonadApPar(mab, ma)
}

// ApPar applies function and value in parallel
func ApPar[B, A any](ma IOResult[A]) Operator[func(A) B, B] {
	return ioeither.ApPar[B](ma)
}

func MonadApSeq[B, A any](mab IOResult[func(A) B], ma IOResult[A]) IOResult[B] {
	return ioeither.MonadApSeq(mab, ma)
}

// ApSeq applies function and value sequentially
func ApSeq[B, A any](ma IOResult[A]) func(IOResult[func(A) B]) IOResult[B] {
	return ioeither.ApSeq[B](ma)
}

func Flatten[A any](mma IOResult[IOResult[A]]) IOResult[A] {
	return ioeither.Flatten(mma)
}

func TryCatch[A any](f func() (A, error), onThrow Endomorphism[error]) IOResult[A] {
	return ioeither.TryCatch(f, onThrow)
}

func TryCatchError[A any](f func() (A, error)) IOResult[A] {
	return ioeither.TryCatchError(f)
}

func Memoize[A any](ma IOResult[A]) IOResult[A] {
	return ioeither.Memoize(ma)
}

func MonadMapLeft[A, E any](fa IOResult[A], f func(error) E) ioeither.IOEither[E, A] {
	return ioeither.MonadMapLeft(fa, f)
}

func MapLeft[A, E any](f func(error) E) func(IOResult[A]) ioeither.IOEither[E, A] {
	return ioeither.MapLeft[A](f)
}

func MonadBiMap[E, A, B any](fa IOResult[A], f func(error) E, g func(A) B) ioeither.IOEither[E, B] {
	return ioeither.MonadBiMap(fa, f, g)
}

// BiMap maps a pair of functions over the two type arguments of the bifunctor.
func BiMap[E, A, B any](f func(error) E, g func(A) B) func(IOResult[A]) ioeither.IOEither[E, B] {
	return ioeither.BiMap(f, g)
}

// Fold converts an IOResult into an IO
func Fold[A, B any](onLeft func(error) IO[B], onRight io.Kleisli[A, B]) func(IOResult[A]) IO[B] {
	return ioeither.Fold(onLeft, onRight)
}

// GetOrElse extracts the value or maps the error
func GetOrElse[A any](onLeft func(error) IO[A]) func(IOResult[A]) IO[A] {
	return ioeither.GetOrElse(onLeft)
}

func GetOrElseOf[A any](onLeft func(error) A) func(IOResult[A]) IO[A] {
	return ioeither.GetOrElseOf(onLeft)
}

// MonadChainTo composes to the second monad ignoring the return value of the first
func MonadChainTo[A, B any](fa IOResult[A], fb IOResult[B]) IOResult[B] {
	return ioeither.MonadChainTo(fa, fb)
}

// ChainTo composes to the second [IOResult] monad ignoring the return value of the first
func ChainTo[A, B any](fb IOResult[B]) Operator[A, B] {
	return ioeither.ChainTo[A](fb)
}

// MonadChainFirst runs the [IOResult] monad returned by the function but returns the result of the original monad
func MonadChainFirst[A, B any](ma IOResult[A], f Kleisli[A, B]) IOResult[A] {
	return ioeither.MonadChainFirst(ma, f)
}

func MonadTap[A, B any](ma IOResult[A], f Kleisli[A, B]) IOResult[A] {
	return ioeither.MonadTap(ma, f)
}

// ChainFirst runs the [IOResult] monad returned by the function but returns the result of the original monad
func ChainFirst[A, B any](f Kleisli[A, B]) Operator[A, A] {
	return ioeither.ChainFirst(f)
}

func Tap[A, B any](f Kleisli[A, B]) Operator[A, A] {
	return ioeither.Tap(f)
}

func MonadChainFirstEitherK[A, B any](ma IOResult[A], f result.Kleisli[A, B]) IOResult[A] {
	return ioeither.MonadChainFirstEitherK(ma, f)
}

func MonadTapEitherK[A, B any](ma IOResult[A], f result.Kleisli[A, B]) IOResult[A] {
	return ioeither.MonadTapEitherK(ma, f)
}

func MonadChainFirstResultK[A, B any](ma IOResult[A], f result.Kleisli[A, B]) IOResult[A] {
	return ioeither.MonadChainFirstEitherK(ma, f)
}

func MonadTapResultK[A, B any](ma IOResult[A], f result.Kleisli[A, B]) IOResult[A] {
	return ioeither.MonadTapEitherK(ma, f)
}

func ChainFirstEitherK[A, B any](f result.Kleisli[A, B]) Operator[A, A] {
	return ioeither.ChainFirstEitherK(f)
}

func TapEitherK[A, B any](f result.Kleisli[A, B]) Operator[A, A] {
	return ioeither.TapEitherK(f)
}

// ChainFirstResultK is an alias for ChainFirstEitherK with more explicit naming.
func ChainFirstResultK[A, B any](f result.Kleisli[A, B]) Operator[A, A] {
	return ioeither.ChainFirstEitherK(f)
}

// TapResultK is an alias for TapEitherK with more explicit naming.
func TapResultK[A, B any](f result.Kleisli[A, B]) Operator[A, A] {
	return ioeither.TapEitherK(f)
}

// MonadChainFirstIOK runs [IO] the monad returned by the function but returns the result of the original monad
func MonadChainFirstIOK[A, B any](ma IOResult[A], f io.Kleisli[A, B]) IOResult[A] {
	return ioeither.MonadChainFirstIOK(ma, f)
}

func MonadTapIOK[A, B any](ma IOResult[A], f io.Kleisli[A, B]) IOResult[A] {
	return ioeither.MonadTapIOK(ma, f)
}

// ChainFirstIOK runs the [IO] monad returned by the function but returns the result of the original monad
func ChainFirstIOK[A, B any](f io.Kleisli[A, B]) Operator[A, A] {
	return ioeither.ChainFirstIOK[error](f)
}

func TapIOK[A, B any](f io.Kleisli[A, B]) Operator[A, A] {
	return ioeither.TapIOK[error](f)
}

func MonadFold[A, B any](ma IOResult[A], onLeft func(error) IO[B], onRight io.Kleisli[A, B]) IO[B] {
	return ioeither.MonadFold(ma, onLeft, onRight)
}

// WithResource constructs a function that creates a resource, then operates on it and then releases the resource
func WithResource[A, R, ANY any](onCreate IOResult[R], onRelease Kleisli[R, ANY]) Kleisli[Kleisli[R, A], A] {
	return ioeither.WithResource[A](onCreate, onRelease)
}

// Swap changes the order of type parameters
func Swap[A any](val IOResult[A]) ioeither.IOEither[A, error] {
	return ioeither.Swap(val)
}

// FromImpure converts a side effect without a return value into a side effect that returns any
func FromImpure[E any](f func()) IOResult[Void] {
	return ioeither.FromImpure[error](f)
}

// Defer creates an IO by creating a brand new IO via a generator function, each time
func Defer[A any](gen Lazy[IOResult[A]]) IOResult[A] {
	return ioeither.Defer(gen)
}

// MonadAlt identifies an associative operation on a type constructor
func MonadAlt[A any](first IOResult[A], second Lazy[IOResult[A]]) IOResult[A] {
	return ioeither.MonadAlt(first, second)
}

// Alt identifies an associative operation on a type constructor
func Alt[A any](second Lazy[IOResult[A]]) Operator[A, A] {
	return ioeither.Alt(second)
}

func MonadFlap[B, A any](fab IOResult[func(A) B], a A) IOResult[B] {
	return ioeither.MonadFlap(fab, a)
}

func Flap[B, A any](a A) Operator[func(A) B, B] {
	return ioeither.Flap[error, B](a)
}

// ToIOOption converts an [IOResult] to an [IOO.IOOption]
func ToIOOption[A any](ioe IOResult[A]) IOO.IOOption[A] {
	return ioeither.ToIOOption(ioe)
}

// Delay creates an operation that passes in the value after some delay
func Delay[A any](delay time.Duration) Operator[A, A] {
	return ioeither.Delay[error, A](delay)
}

// After creates an operation that passes after the given [time.Time]
func After[A any](timestamp time.Time) Operator[A, A] {
	return ioeither.After[error, A](timestamp)
}

func MonadChainLeft[A any](fa IOResult[A], f Kleisli[error, A]) IOResult[A] {
	return ioeither.MonadChainLeft(fa, f)
}

func ChainLeft[A any](f Kleisli[error, A]) Operator[A, A] {
	return ioeither.ChainLeft(f)
}

func MonadChainFirstLeft[A, B any](fa IOResult[A], f Kleisli[error, B]) IOResult[A] {
	return ioeither.MonadChainFirstLeft(fa, f)
}

func MonadTapLeft[A, B any](fa IOResult[A], f Kleisli[error, B]) IOResult[A] {
	return ioeither.MonadTapLeft(fa, f)
}

func ChainFirstLeft[A, B any](f Kleisli[error, B]) Operator[A, A] {
	return ioeither.ChainFirstLeft[A](f)
}

func TapLeft[A, B any](f Kleisli[error, B]) Operator[A, A] {
	return ioeither.TapLeft[A](f)
}

// OrElse recovers from a Left (error) by providing an alternative computation.
// If the IOResult is Right, it returns the value unchanged.
// If the IOResult is Left, it applies the provided function to the error value,
// which returns a new IOResult that replaces the original.
//
// This is useful for error recovery, fallback logic, or chaining alternative computations
// in IO contexts. Since IOResult is specialized for error type, the error type remains error.
//
// Example:
//
//	// Recover from specific errors with fallback IO operations
//	recover := ioresult.OrElse(func(err error) ioresult.IOResult[int] {
//	    if err.Error() == "not found" {
//	        return ioresult.Right[int](0) // default value
//	    }
//	    return ioresult.Left[int](err) // propagate other errors
//	})
//	result := recover(ioresult.Left[int](errors.New("not found"))) // Right(0)
//	result := recover(ioresult.Right[int](42)) // Right(42) - unchanged
func OrElse[A any](onLeft Kleisli[error, A]) Operator[A, A] {
	return ioeither.OrElse(onLeft)
}

// executes a breakpoint trap
func Breakpoint[A any]() Operator[A, A] {
	return ioeither.Breakpoint[error, A]()
}
