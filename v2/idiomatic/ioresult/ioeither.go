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
	"sync"
	"time"

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/idiomatic/result"
	"github.com/IBM/fp-go/v2/io"
	RES "github.com/IBM/fp-go/v2/result"
)

// Left creates an IOResult that represents a failed computation with the given error.
// When executed, it returns the zero value for type A and the provided error.
func Left[A any](l error) IOResult[A] {
	return func() (A, error) {
		return result.Left[A](l)
	}
}

// Right creates an IOResult that represents a successful computation with the given value.
// When executed, it returns the provided value and nil error.
func Right[A any](r A) IOResult[A] {
	return func() (A, error) {
		return result.Of(r)
	}
}

// Of creates an IOResult that represents a successful computation with the given value.
// This is an alias for Right and is the Pointed functor implementation.
//
//go:inline
func Of[A any](r A) IOResult[A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() (A, error) {
		return r, nil
	}
}

// MonadOf is a monadic constructor that wraps a value in an IOResult.
// This is an alias for Of and provides the standard monad interface.
//
//go:inline
func MonadOf[A any](r A) IOResult[A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() (A, error) {
		return r, nil
	}
}

// LeftIO creates an IOResult from an IO computation that produces an error.
// The error from the IO is used as the Left value.
func LeftIO[A any](ml IO[error]) IOResult[A] {
	return func() (a A, e error) {
		e = ml()
		return
	}
}

// RightIO creates an IOResult from an IO computation that produces a value.
// The IO is executed and its result is wrapped in a successful IOResult.
func RightIO[A any](mr IO[A]) IOResult[A] {
	return func() (A, error) {
		return result.Of(mr())
	}
}

// FromEither converts an Either (Result[A]) to an IOResult.
// Either's Left becomes an error, Either's Right becomes a successful value.
func FromEither[A any](e Result[A]) IOResult[A] {
	return func() (A, error) {
		return RES.Unwrap(e)
	}
}

// FromResult converts a (value, error) tuple to an IOResult.
// This is the primary way to convert Go's standard error handling pattern to IOResult.
func FromResult[A any](a A, err error) IOResult[A] {
	return func() (A, error) {
		return a, err
	}
}

// FromOption converts an Option (represented as value, bool) to an IOResult.
// If the bool is true, the value is wrapped in a successful IOResult.
// If the bool is false, onNone is called to generate the error.
func FromOption[A any](onNone Lazy[error]) func(A, bool) IOResult[A] {
	return func(a A, ok bool) IOResult[A] {
		return func() (A, error) {
			if ok {
				return result.Of(a)
			}
			return result.Left[A](onNone())
		}
	}
}

// ChainOptionK chains a function that returns an Option (value, bool).
// The None case (false) is converted to an error using onNone.
func ChainOptionK[A, B any](onNone Lazy[error]) func(func(A) (B, bool)) Operator[A, B] {
	return func(f func(A) (B, bool)) Operator[A, B] {
		return func(i IOResult[A]) IOResult[B] {
			return func() (B, error) {
				a, err := i()
				if err != nil {
					return result.Left[B](err)
				}
				b, ok := f(a)
				if ok {
					return result.Of(b)
				}
				return result.Left[B](onNone())
			}
		}
	}
}

// MonadChainIOK chains an IO kleisli function to an IOResult.
// If the IOResult fails, the function is not executed. Otherwise, the IO is executed and wrapped.
func MonadChainIOK[A, B any](ma IOResult[A], f io.Kleisli[A, B]) IOResult[B] {
	// fused: fromio.MonadChainIOK composes f with FromIO per run
	return func() (B, error) {
		a, err := ma()
		if err != nil {
			return result.Left[B](err)
		}
		return result.Of(f(a)())
	}
}

// ChainIOK returns an operator that chains an IO kleisli function to an IOResult.
// The IO computation is wrapped in a successful IOResult context.
//
//go:inline
func ChainIOK[A, B any](f io.Kleisli[A, B]) Operator[A, B] {
	return func(ma IOResult[A]) IOResult[B] {
		return MonadChainIOK(ma, f)
	}
}

// ChainLazyK returns an operator that chains a lazy computation to an IOResult.
// This is an alias for ChainIOK since Lazy and IO are equivalent.
//
//go:inline
func ChainLazyK[A, B any](f func(A) Lazy[B]) Operator[A, B] {
	return ChainIOK(f)
}

// FromIO converts an IO computation to an IOResult that always succeeds.
// This is an alias for RightIO.
//
//go:inline
func FromIO[A any](mr IO[A]) IOResult[A] {
	return RightIO(mr)
}

// FromLazy converts a lazy computation to an IOResult that always succeeds.
// This is an alias for FromIO since Lazy and IO are equivalent.
//
//go:inline
func FromLazy[A any](mr Lazy[A]) IOResult[A] {
	return FromIO(mr)
}

// MonadMap transforms the value inside an IOResult using the given function.
// If the IOResult is a Left (error), the function is not applied.
func MonadMap[A, B any](fa IOResult[A], f func(A) B) IOResult[B] {
	return func() (B, error) {
		a, err := fa()
		if err != nil {
			return result.Left[B](err)
		}
		return result.Of(f(a))
	}
}

// Map returns an operator that transforms values using the given function.
// This is the Functor map operation for IOResult.
func Map[A, B any](f func(A) B) Operator[A, B] {
	return func(fa IOResult[A]) IOResult[B] {
		return MonadMap(fa, f)
	}
}

// MonadMapTo replaces the value in an IOResult with a constant value.
// If the IOResult is an error, the error is preserved.
//
//go:inline
func MonadMapTo[A, B any](fa IOResult[A], b B) IOResult[B] {
	// fused: MonadMap with function.Constant1 costs a second closure
	return func() (B, error) {
		_, err := fa()
		if err != nil {
			return result.Left[B](err)
		}
		return result.Of(b)
	}
}

// MapTo returns an operator that replaces the value with a constant.
// This is useful for discarding the result while keeping the computational context.
//
//go:inline
func MapTo[A, B any](b B) Operator[A, B] {
	return func(fa IOResult[A]) IOResult[B] {
		return MonadMapTo(fa, b)
	}
}

// MonadChain chains a kleisli function that depends on the current value.
// This is the Monad bind operation for IOResult.
func MonadChain[A, B any](fa IOResult[A], f Kleisli[A, B]) IOResult[B] {
	return func() (B, error) {
		a, err := fa()
		if err != nil {
			return result.Left[B](err)
		}
		return f(a)()
	}
}

// Chain returns an operator that chains a kleisli function.
// This enables dependent computations where the next step depends on the previous result.
//
//go:inline
func Chain[A, B any](f Kleisli[A, B]) Operator[A, B] {
	return func(fa IOResult[A]) IOResult[B] {
		return MonadChain(fa, f)
	}
}

// MonadChainEitherK chains a function that returns an Either.
// The Either is converted to IOResult: Left becomes error, Right becomes success.
func MonadChainEitherK[A, B any](ma IOResult[A], f either.Kleisli[error, A, B]) IOResult[B] {
	return func() (B, error) {
		a, err := ma()
		if err != nil {
			return result.Left[B](err)
		}
		return either.Unwrap(f(a))
	}
}

// ChainEitherK returns an operator that chains a function returning Either.
// Either's Left becomes an error, Right becomes a successful value.
//
//go:inline
func ChainEitherK[A, B any](f either.Kleisli[error, A, B]) Operator[A, B] {
	return func(ma IOResult[A]) IOResult[B] {
		return MonadChainEitherK(ma, f)
	}
}

// MonadChainResultK chains a function that returns a (value, error) tuple.
// This allows chaining standard Go functions that return errors.
func MonadChainResultK[A, B any](ma IOResult[A], f result.Kleisli[A, B]) IOResult[B] {
	return func() (B, error) {
		a, err := ma()
		if err != nil {
			return result.Left[B](err)
		}
		return f(a)
	}
}

// ChainResultK returns an operator that chains a function returning (value, error).
// This enables integration with standard Go error handling patterns.
//
//go:inline
func ChainResultK[A, B any](f result.Kleisli[A, B]) Operator[A, B] {
	return func(ma IOResult[A]) IOResult[B] {
		return MonadChainResultK(ma, f)
	}
}

// MonadAp applies a function wrapped in IOResult to a value wrapped in IOResult.
// This is the Applicative apply operation. It uses the parallel version (MonadApPar).
//
//go:inline
func MonadAp[B, A any](mab IOResult[func(A) B], ma IOResult[A]) IOResult[B] {
	return MonadApPar(mab, ma)
}

// Ap returns an operator that applies a function in IOResult context.
// This enables applicative-style programming with IOResult values.
//
//go:inline
func Ap[B, A any](ma IOResult[A]) Operator[func(A) B, B] {
	return func(mab IOResult[func(A) B]) IOResult[B] {
		return MonadApPar(mab, ma)
	}
}

// parSlot holds the outcome of the IOResult that a parallel Ap runs on a new goroutine.
type parSlot[A any] struct {
	wg    sync.WaitGroup
	first IOResult[A]
	a     A
	err   error
}

func (p *parSlot[A]) run() {
	defer p.wg.Done()
	p.a, p.err = p.first()
}

// runPar runs first on a new goroutine and second on the calling one and
// returns both outcomes once both have finished.
func runPar[A, B any](first IOResult[A], second IOResult[B]) (A, error, B, error) {
	// one heap slot instead of a captured WaitGroup, value and error
	// and first lives in the slot, so the goroutine closure only captures p
	p := &parSlot[A]{first: first}
	p.wg.Add(1)
	go p.run()
	b, berr := second()
	p.wg.Wait()
	return p.a, p.err, b, berr
}

// MonadApPar applies a function to a value, executing both in parallel.
// Both IOResults are executed concurrently for better performance.
func MonadApPar[B, A any](mab IOResult[func(A) B], ma IOResult[A]) IOResult[B] {
	// fused: one heap slot for the goroutine instead of three captured variables;
	// mab runs on a new goroutine, ma on the calling one, the error of mab wins
	return func() (B, error) {
		fab, faberr, fa, faerr := runPar(mab, ma)

		if faberr != nil {
			return result.Left[B](faberr)
		}
		if faerr != nil {
			return result.Left[B](faerr)
		}

		return result.Of(fab(fa))
	}
}

// ApPar returns an operator that applies a function to a value in parallel.
// This is the operator form of MonadApPar.
//
//go:inline
func ApPar[B, A any](ma IOResult[A]) Operator[func(A) B, B] {
	return func(mab IOResult[func(A) B]) IOResult[B] {
		return MonadApPar(mab, ma)
	}
}

// MonadApSeq applies a function to a value sequentially.
// The function IOResult is executed first, then the value IOResult.
func MonadApSeq[B, A any](mab IOResult[func(A) B], ma IOResult[A]) IOResult[B] {
	return func() (B, error) {
		fab, err := mab()
		if err != nil {
			return result.Left[B](err)
		}

		fa, err := ma()
		if err != nil {
			return result.Left[B](err)
		}

		return result.Of(fab(fa))
	}
}

// ApSeq returns an operator that applies a function to a value sequentially.
// This is the operator form of MonadApSeq.
//
//go:inline
func ApSeq[B, A any](ma IOResult[A]) func(IOResult[func(A) B]) IOResult[B] {
	return func(mab IOResult[func(A) B]) IOResult[B] {
		return MonadApSeq(mab, ma)
	}
}

// Flatten removes one level of nesting from a nested IOResult.
// This is equivalent to joining or flattening the structure: IOResult[IOResult[A]] -> IOResult[A].
//
//go:inline
func Flatten[A any](mma IOResult[IOResult[A]]) IOResult[A] {
	// fused: MonadChain with function.Identity costs an instantiated generic function value
	return func() (A, error) {
		ma, err := mma()
		if err != nil {
			return result.Left[A](err)
		}
		return ma()
	}
}

// memoState is the shared state of a Memoize'd computation.
type memoState[A any] struct {
	once sync.Once
	a    A
	err  error
}

// Memoize caches the result of an IOResult so it only executes once.
// Subsequent calls return the cached result without re-executing the computation.
func Memoize[A any](ma IOResult[A]) IOResult[A] {
	// sync.Once instead of sync.OnceValues: OnceValues re-panics on every later call if ma panics
	// fused: the once and the result in one heap object instead of three captured variables and a callback
	s := new(memoState[A])
	return func() (A, error) {
		s.once.Do(func() { s.a, s.err = ma() })
		return s.a, s.err
	}
}

// MonadMapLeft transforms the error value using the given function.
// The success value is left unchanged.
func MonadMapLeft[A any](fa IOResult[A], f Endomorphism[error]) IOResult[A] {
	return func() (A, error) {
		a, err := fa()
		if err != nil {
			return result.Left[A](f(err))
		}
		return result.Of(a)
	}
}

// MapLeft returns an operator that transforms the error using the given function.
// This is useful for error wrapping or enrichment.
//
//go:inline
func MapLeft[A any](f Endomorphism[error]) Operator[A, A] {
	return func(fa IOResult[A]) IOResult[A] {
		return MonadMapLeft(fa, f)
	}
}

// MonadBiMap transforms both the error (left) and success (right) values.
func MonadBiMap[A, B any](fa IOResult[A], f Endomorphism[error], g func(A) B) IOResult[B] {
	return func() (B, error) {
		a, err := fa()
		if err != nil {
			return result.Left[B](f(err))
		}
		return result.Of(g(a))
	}
}

// BiMap returns an operator that transforms both error and success values.
// This is the Bifunctor map operation for IOResult.
//
//go:inline
func BiMap[A, B any](f Endomorphism[error], g func(A) B) Operator[A, B] {
	return func(fa IOResult[A]) IOResult[B] {
		return MonadBiMap(fa, f, g)
	}
}

// Fold returns a function that handles both error and success cases, converting to IO.
// This is the operator form of MonadFold for pattern matching on IOResult.
//
//go:inline
func Fold[A, B any](onLeft func(error) IO[B], onRight io.Kleisli[A, B]) func(IOResult[A]) IO[B] {
	return func(ma IOResult[A]) IO[B] {
		return MonadFold(ma, onLeft, onRight)
	}
}

// GetOrElse extracts the value from an IOResult, using a default IO for error cases.
// This converts an IOResult to an IO that cannot fail.
func GetOrElse[A any](onLeft func(error) IO[A]) func(IOResult[A]) IO[A] {
	return func(fa IOResult[A]) IO[A] {
		return func() A {
			a, err := fa()
			if err != nil {
				return onLeft(err)()
			}
			return a
		}
	}
}

// MonadChainTo chains two IOResults, discarding the first value if successful.
// This is useful for sequencing computations where only the second result matters.
//
//go:inline
func MonadChainTo[A, B any](fa IOResult[A], fb IOResult[B]) IOResult[B] {
	// fused: MonadChain with function.Constant1 costs a second closure
	return func() (B, error) {
		_, err := fa()
		if err != nil {
			return result.Left[B](err)
		}
		return fb()
	}
}

// ChainTo returns an operator that sequences two computations, keeping only the second result.
// This is the operator form of MonadChainTo.
//
//go:inline
func ChainTo[A, B any](fb IOResult[B]) Operator[A, B] {
	return func(fa IOResult[A]) IOResult[B] {
		return MonadChainTo(fa, fb)
	}
}

// MonadChainFirst chains a computation but returns the original value if both succeed.
// If either computation fails, the error is returned.
func MonadChainFirst[A, B any](ma IOResult[A], f Kleisli[A, B]) IOResult[A] {
	// fused: chain.MonadChainFirst builds a Map and a Constant1 closure per run
	return func() (A, error) {
		a, err := ma()
		if err != nil {
			return result.Left[A](err)
		}
		_, err = f(a)()
		if err != nil {
			return result.Left[A](err)
		}
		return result.Of(a)
	}
}

// MonadTap executes a side effect but returns the original value.
// This is an alias for MonadChainFirst, useful for logging or side effects.
//
//go:inline
func MonadTap[A, B any](ma IOResult[A], f Kleisli[A, B]) IOResult[A] {
	return MonadChainFirst(ma, f)
}

// ChainFirst returns an operator that runs a computation for side effects but keeps the original value.
// This is useful for operations like validation or logging.
//
//go:inline
func ChainFirst[A, B any](f Kleisli[A, B]) Operator[A, A] {
	return func(ma IOResult[A]) IOResult[A] {
		return MonadChainFirst(ma, f)
	}
}

// Tap returns an operator that executes side effects while preserving the original value.
// This is an alias for ChainFirst.
//
//go:inline
func Tap[A, B any](f Kleisli[A, B]) Operator[A, A] {
	return ChainFirst(f)
}

// MonadChainFirstEitherK runs an Either computation for side effects but returns the original value.
// The Either computation must succeed for the original value to be returned.
func MonadChainFirstEitherK[A, B any](ma IOResult[A], f either.Kleisli[error, A, B]) IOResult[A] {
	return func() (A, error) {
		a, err := ma()
		if err != nil {
			return result.Left[A](err)
		}
		_, err = either.Unwrap(f(a))
		if err != nil {
			return result.Left[A](err)
		}
		return result.Of(a)
	}
}

// ChainFirstEitherK returns an operator that runs an Either computation for side effects.
// This is useful for validation that may fail.
//
//go:inline
func ChainFirstEitherK[A, B any](f either.Kleisli[error, A, B]) Operator[A, A] {
	return func(ma IOResult[A]) IOResult[A] {
		return MonadChainFirstEitherK(ma, f)
	}
}

// MonadChainFirstResultK runs a Result computation for side effects but returns the original value.
// The Result computation must succeed for the original value to be returned.
func MonadChainFirstResultK[A, B any](ma IOResult[A], f result.Kleisli[A, B]) IOResult[A] {
	return func() (A, error) {
		a, err := ma()
		if err != nil {
			return result.Left[A](err)
		}
		_, err = f(a)
		if err != nil {
			return result.Left[A](err)
		}
		return result.Of(a)
	}
}

// ChainFirstResultK returns an operator that runs a Result computation for side effects.
// This integrates with standard Go error-returning functions.
//
//go:inline
func ChainFirstResultK[A, B any](f result.Kleisli[A, B]) Operator[A, A] {
	return func(ma IOResult[A]) IOResult[A] {
		return MonadChainFirstResultK(ma, f)
	}
}

// MonadChainFirstIOK runs an IO computation for side effects but returns the original value.
// The IO computation always succeeds, so errors from the original IOResult are preserved.
func MonadChainFirstIOK[A, B any](ma IOResult[A], f io.Kleisli[A, B]) IOResult[A] {
	// fused: fromio.MonadChainFirstIOK builds Flow2, Map and Constant1 closures per run
	return func() (A, error) {
		a, err := ma()
		if err != nil {
			return result.Left[A](err)
		}
		f(a)()
		return result.Of(a)
	}
}

// ChainFirstIOK returns an operator that runs an IO computation for side effects.
// This is useful for operations like logging that cannot fail.
//
//go:inline
func ChainFirstIOK[A, B any](f io.Kleisli[A, B]) Operator[A, A] {
	return func(ma IOResult[A]) IOResult[A] {
		return MonadChainFirstIOK(ma, f)
	}
}

// MonadTapEitherK executes an Either computation for side effects.
// This is an alias for MonadChainFirstEitherK.
//
//go:inline
func MonadTapEitherK[A, B any](ma IOResult[A], f either.Kleisli[error, A, B]) IOResult[A] {
	return MonadChainFirstEitherK(ma, f)
}

// TapEitherK returns an operator that executes an Either computation for side effects.
// This is an alias for ChainFirstEitherK.
//
//go:inline
func TapEitherK[A, B any](f either.Kleisli[error, A, B]) Operator[A, A] {
	return ChainFirstEitherK(f)
}

// MonadTapResultK executes a Result computation for side effects.
// This is an alias for MonadChainFirstResultK.
//
//go:inline
func MonadTapResultK[A, B any](ma IOResult[A], f result.Kleisli[A, B]) IOResult[A] {
	return MonadChainFirstResultK(ma, f)
}

// TapResultK returns an operator that executes a Result computation for side effects.
// This is an alias for ChainFirstResultK.
//
//go:inline
func TapResultK[A, B any](f result.Kleisli[A, B]) Operator[A, A] {
	return ChainFirstResultK(f)
}

// MonadTapIOK executes an IO computation for side effects.
// This is an alias for MonadChainFirstIOK.
//
//go:inline
func MonadTapIOK[A, B any](ma IOResult[A], f io.Kleisli[A, B]) IOResult[A] {
	return MonadChainFirstIOK(ma, f)
}

// TapIOK returns an operator that executes an IO computation for side effects.
// This is an alias for ChainFirstIOK.
//
//go:inline
func TapIOK[A, B any](f io.Kleisli[A, B]) Operator[A, A] {
	return ChainFirstIOK(f)
}

// MonadFold handles both error and success cases explicitly, converting to an IO.
// This is useful for pattern matching on the IOResult.
func MonadFold[A, B any](ma IOResult[A], onLeft func(error) IO[B], onRight io.Kleisli[A, B]) IO[B] {
	return func() B {
		a, err := ma()
		if err != nil {
			return onLeft(err)()
		}
		return onRight(a)()
	}
}

// WithResource constructs a bracket pattern for resource management.
// It ensures resources are properly acquired, used, and released even if errors occur.
// The release function is always called, similar to defer. It is the Bracket whose
// release step ignores the outcome of the use step.
func WithResource[A, R, ANY any](
	onCreate IOResult[R],
	onRelease Kleisli[R, ANY],
) Kleisli[Kleisli[R, A], A] {
	// direct closure: Bind13of3(Bracket) allocates per run
	return func(k Kleisli[R, A]) IOResult[A] {
		return func() (A, error) {
			r, rerr := onCreate()
			if rerr != nil {
				return result.Left[A](rerr)
			}
			a, aerr := k(r)()
			_, nerr := onRelease(r)()
			if aerr != nil {
				return result.Left[A](aerr)
			}
			if nerr != nil {
				return result.Left[A](nerr)
			}
			return result.Of(a)
		}
	}
}

// FromImpure converts an impure side-effecting function into an IOResult.
// The function is executed when the IOResult runs, and always succeeds with nil.
func FromImpure(f func()) IOResult[Void] {
	// fused: io.FromImpure plus FromIO costs two closures
	return func() (Void, error) {
		f()
		return function.VOID, nil
	}
}

// Defer defers the creation of an IOResult until it is executed.
// This allows lazy evaluation of the IOResult itself.
func Defer[A any](gen Lazy[IOResult[A]]) IOResult[A] {
	return func() (A, error) {
		return gen()()
	}
}

// MonadAlt tries the first IOResult, and if it fails, tries the second.
// This provides a fallback mechanism for error recovery.
func MonadAlt[A any](first IOResult[A], second Lazy[IOResult[A]]) IOResult[A] {
	return func() (A, error) {
		a, err := first()
		if err != nil {
			return second()()
		}
		return result.Of(a)
	}
}

// Alt returns an operator that provides a fallback for error recovery.
// This identifies an associative operation on a type constructor for the Alternative instance.
func Alt[A any](second Lazy[IOResult[A]]) Operator[A, A] {
	return func(first IOResult[A]) IOResult[A] {
		return MonadAlt(first, second)
	}
}

// MonadFlap applies a fixed argument to a function inside an IOResult.
// This is the reverse of Ap: the function is wrapped and the argument is fixed.
//
//go:inline
func MonadFlap[B, A any](fab IOResult[func(A) B], a A) IOResult[B] {
	// fused: functor.MonadFlap builds a second closure
	return func() (B, error) {
		f, err := fab()
		if err != nil {
			return result.Left[B](err)
		}
		return result.Of(f(a))
	}
}

// Flap returns an operator that applies a fixed argument to a wrapped function.
// This is useful for partial application with wrapped functions.
//
//go:inline
func Flap[B, A any](a A) Operator[func(A) B, B] {
	return func(fab IOResult[func(A) B]) IOResult[B] {
		return MonadFlap(fab, a)
	}
}

// Delay creates an operator that delays execution by the specified duration.
// The IOResult is executed after waiting for the given duration.
func Delay[A any](delay time.Duration) Operator[A, A] {
	return func(fa IOResult[A]) IOResult[A] {
		return func() (A, error) {
			time.Sleep(delay)
			return fa()
		}
	}
}

// After creates an operator that delays execution until the specified timestamp.
// If the timestamp is in the past, the IOResult executes immediately.
func After[A any](timestamp time.Time) Operator[A, A] {
	return func(fa IOResult[A]) IOResult[A] {
		return func() (A, error) {
			// check if we need to wait
			current := time.Now()
			if current.Before(timestamp) {
				time.Sleep(timestamp.Sub(current))
			}
			return fa()
		}
	}
}

// MonadChainLeft handles the error case by chaining to a new computation.
// If the IOResult succeeds, it passes through unchanged.
func MonadChainLeft[A any](fa IOResult[A], f Kleisli[error, A]) IOResult[A] {
	return func() (A, error) {
		a, err := fa()
		if err != nil {
			return f(err)()
		}
		return result.Of(a)
	}
}

// ChainLeft returns an operator that handles errors with a recovery computation.
// This enables error recovery and transformation.
//
//go:inline
func ChainLeft[A any](f Kleisli[error, A]) Operator[A, A] {
	return func(fa IOResult[A]) IOResult[A] {
		return MonadChainLeft(fa, f)
	}
}

// MonadChainFirstLeft runs a computation on the error but always returns the original error.
// This is useful for side effects like logging errors without recovery.
func MonadChainFirstLeft[A, B any](ma IOResult[A], f Kleisli[error, B]) IOResult[A] {
	return func() (A, error) {
		a, err := ma()
		if err != nil {
			_, _ = f(err)()
			return result.Left[A](err)
		}
		return result.Of(a)
	}
}

// MonadTapLeft executes a side effect on errors without changing the error.
// This is an alias for MonadChainFirstLeft, useful for error logging.
//
//go:inline
func MonadTapLeft[A, B any](ma IOResult[A], f Kleisli[error, B]) IOResult[A] {
	return MonadChainFirstLeft(ma, f)
}

// ChainFirstLeft returns an operator that runs a computation on errors for side effects.
// The original error is always preserved.
func ChainFirstLeft[A, B any](f Kleisli[error, B]) Operator[A, A] {
	return func(ma IOResult[A]) IOResult[A] {
		return MonadChainFirstLeft(ma, f)
	}
}

// TapLeft returns an operator that executes side effects on errors.
// This is an alias for ChainFirstLeft.
//
//go:inline
func TapLeft[A, B any](f Kleisli[error, B]) Operator[A, A] {
	return ChainFirstLeft[A](f)
}
