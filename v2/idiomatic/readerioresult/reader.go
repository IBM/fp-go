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

package readerioresult

import (
	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/idiomatic/ioresult"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerio"
)

// FromIOResult lifts an IOResult into a ReaderIOResult context.
// The resulting computation ignores the environment parameter and directly executes the IOResult.
//
// Type Parameters:
//   - R: The type of the environment (ignored by the computation)
//   - A: The type of the success value
//
// Parameters:
//   - ma: The IOResult to lift
//
// Returns:
//   - A ReaderIOResult that executes the IOResult regardless of the environment
//
// Example:
//
//	ioResult := func() (int, error) { return 42, nil }
//	readerIOResult := FromIOResult[Config](ioResult)
//	result, err := readerIOResult(cfg)() // Returns 42, nil
//
//go:inline
func FromIOResult[R, A any](ma IOResult[A]) ReaderIOResult[R, A] {
	return reader.Of[R](ma)
}

// RightIO lifts an IO computation into a ReaderIOResult as a successful value.
// The IO computation always succeeds, so it's wrapped in the Right (success) side.
//
// Type Parameters:
//   - R: The type of the environment (ignored by the computation)
//   - A: The type of the value produced by the IO
//
// Parameters:
//   - ma: The IO computation to lift
//
// Returns:
//   - A ReaderIOResult that executes the IO and wraps the result as a success
//
// Example:
//
//	getCurrentTime := func() time.Time { return time.Now() }
//	readerIOResult := RightIO[Config](getCurrentTime)
//	result, err := readerIOResult(cfg)() // Returns current time, nil
func RightIO[R, A any](ma IO[A]) ReaderIOResult[R, A] {
	return FromIOResult[R](ioresult.RightIO(ma))
}

// LeftIO lifts an IO computation that produces an error into a ReaderIOResult as a failure.
// The IO computation produces an error, which is wrapped in the Left (error) side.
//
// Type Parameters:
//   - R: The type of the environment (ignored by the computation)
//   - A: The type of the success value (never produced)
//
// Parameters:
//   - ma: The IO computation that produces an error
//
// Returns:
//   - A ReaderIOResult that executes the IO and wraps the error as a failure
//
// Example:
//
//	getError := func() error { return errors.New("something went wrong") }
//	readerIOResult := LeftIO[Config, int](getError)
//	_, err := readerIOResult(cfg)() // Returns error
func LeftIO[R, A any](ma IO[error]) ReaderIOResult[R, A] {
	return FromIOResult[R](ioresult.LeftIO[A](ma))
}

// FromIO lifts an IO computation into a ReaderIOResult context.
// This is an alias for RightIO - the IO computation always succeeds.
//
// Type Parameters:
//   - R: The type of the environment (ignored by the computation)
//   - E: Unused type parameter (kept for compatibility)
//   - A: The type of the value produced by the IO
//
// Parameters:
//   - ma: The IO computation to lift
//
// Returns:
//   - A ReaderIOResult that executes the IO and wraps the result as a success
//
//go:inline
func FromIO[R, E, A any](ma IO[A]) ReaderIOResult[R, A] {
	return RightIO[R](ma)
}

// FromReaderIO lifts a ReaderIO into a ReaderIOResult context.
// The ReaderIO computation always succeeds, so it's wrapped in the Right (success) side.
// This is an alias for RightReaderIO.
//
// Type Parameters:
//   - R: The type of the environment
//   - A: The type of the value produced
//
// Parameters:
//   - ma: The ReaderIO to lift
//
// Returns:
//   - A ReaderIOResult that executes the ReaderIO and wraps the result as a success
//
// Example:
//
//	getConfigValue := func(cfg Config) func() int {
//	    return func() int { return cfg.Timeout }
//	}
//	readerIOResult := FromReaderIO(getConfigValue)
//	result, err := readerIOResult(cfg)() // Returns cfg.Timeout, nil
//
//go:inline
func FromReaderIO[R, A any](ma ReaderIO[R, A]) ReaderIOResult[R, A] {
	return RightReaderIO(ma)
}

// RightReaderIO lifts a ReaderIO into a ReaderIOResult as a successful value.
// The ReaderIO computation always succeeds, so it's wrapped in the Right (success) side.
//
// Type Parameters:
//   - R: The type of the environment
//   - A: The type of the value produced
//
// Parameters:
//   - ma: The ReaderIO to lift
//
// Returns:
//   - A ReaderIOResult that executes the ReaderIO and wraps the result as a success
//
// Example:
//
//	logMessage := func(cfg Config) func() string {
//	    return func() string {
//	        log.Printf("Processing with timeout: %d", cfg.Timeout)
//	        return "logged"
//	    }
//	}
//	readerIOResult := RightReaderIO(logMessage)
func RightReaderIO[R, A any](ma ReaderIO[R, A]) ReaderIOResult[R, A] {
	// fused: function.Flow2 calls ioresult.FromIO through a function value
	return func(r R) IOResult[A] {
		io := ma(r)
		return func() (A, error) { return io(), nil }
	}
}

// MonadMap transforms the success value of a ReaderIOResult using the provided function.
// If the computation fails, the error is propagated unchanged.
//
// Type Parameters:
//   - R: The type of the environment
//   - A: The input type
//   - B: The output type
//
// Parameters:
//   - fa: The ReaderIOResult to transform
//   - f: The transformation function
//
// Returns:
//   - A new ReaderIOResult with the transformed value
//
// Example:
//
//	getValue := Right[Config](10)
//	doubled := MonadMap(getValue, N.Mul(2))
//	result, err := doubled(cfg)() // Returns 20, nil
func MonadMap[R, A, B any](fa ReaderIOResult[R, A], f func(A) B) ReaderIOResult[R, B] {
	// fused: function.Flow2 with ioresult.Map costs a Bind2nd and a Flow2 closure;
	// fa is applied to the environment eagerly, f when the IO runs
	return func(r R) IOResult[B] {
		io := fa(r)
		return func() (B, error) {
			a, err := io()
			if err != nil {
				var b B
				return b, err
			}
			return f(a), nil
		}
	}
}

// Map transforms the success value of a ReaderIOResult using the provided function.
// This is the curried version of MonadMap, useful for composition in pipelines.
//
// Type Parameters:
//   - R: The type of the environment
//   - A: The input type
//   - B: The output type
//
// Parameters:
//   - f: The transformation function
//
// Returns:
//   - A function that transforms a ReaderIOResult
//
// Example:
//
//	double := Map[Config](N.Mul(2))
//	getValue := Right[Config](10)
//	result := F.Pipe1(getValue, double)
//	value, err := result(cfg)() // Returns 20, nil
func Map[R, A, B any](f func(A) B) Operator[R, A, B] {
	return func(ri ReaderIOResult[R, A]) ReaderIOResult[R, B] {
		return MonadMap(ri, f)
	}
}

// MonadMapTo replaces the success value with a constant value.
// Useful when you want to discard the result but keep the effect.
func MonadMapTo[R, A, B any](fa ReaderIOResult[R, A], b B) ReaderIOResult[R, B] {
	// fused: MonadMap with function.Constant1 costs a second closure
	return func(r R) IOResult[B] {
		io := fa(r)
		return func() (B, error) {
			if _, err := io(); err != nil {
				var zero B
				return zero, err
			}
			return b, nil
		}
	}
}

// MapTo returns a function that replaces the success value with a constant.
// This is the curried version of MonadMapTo.
func MapTo[R, A, B any](b B) Operator[R, A, B] {
	return func(fa ReaderIOResult[R, A]) ReaderIOResult[R, B] {
		return MonadMapTo(fa, b)
	}
}

//go:inline
func MonadChain[R, A, B any](fa ReaderIOResult[R, A], f Kleisli[R, A, B]) ReaderIOResult[R, B] {
	// fused: ioresult.Chain costs a Bind2nd closure and a closure capturing r per
	// reader application; fa is applied to the environment eagerly, f(a) when the IO runs
	return func(r R) IOResult[B] {
		io := fa(r)
		return func() (B, error) {
			a, err := io()
			if err != nil {
				var b B
				return b, err
			}
			return f(a)(r)()
		}
	}
}

//go:inline
func MonadChainFirst[R, A, B any](fa ReaderIOResult[R, A], f Kleisli[R, A, B]) ReaderIOResult[R, A] {
	// fused: chain.MonadChainFirst builds a Map and a Constant1 closure per run
	return func(r R) IOResult[A] {
		io := fa(r)
		return func() (A, error) {
			a, err := io()
			if err != nil {
				var zero A
				return zero, err
			}
			if _, err = f(a)(r)(); err != nil {
				var zero A
				return zero, err
			}
			return a, nil
		}
	}
}

//go:inline
func MonadTap[R, A, B any](fa ReaderIOResult[R, A], f Kleisli[R, A, B]) ReaderIOResult[R, A] {
	return MonadChainFirst(fa, f)
}

// MonadChainEitherK chains a computation that returns an Either into a ReaderIOResult.
// The Either is automatically lifted into the ReaderIOResult context.
//
//go:inline
func MonadChainEitherK[R, A, B any](ma ReaderIOResult[R, A], f either.Kleisli[error, A, B]) ReaderIOResult[R, B] {
	// fused: fromeither.MonadChainEitherK composes f with FromEither per run
	return func(r R) IOResult[B] {
		io := ma(r)
		return func() (B, error) {
			a, err := io()
			if err != nil {
				var b B
				return b, err
			}
			return either.Unwrap(f(a))
		}
	}
}

// ChainEitherK returns a function that chains an Either-returning function into ReaderIOResult.
// This is the curried version of MonadChainEitherK.
//
//go:inline
func ChainEitherK[R, A, B any](f either.Kleisli[error, A, B]) Operator[R, A, B] {
	return func(ma ReaderIOResult[R, A]) ReaderIOResult[R, B] {
		return MonadChainEitherK(ma, f)
	}
}

// MonadChainFirstEitherK chains an Either-returning computation but keeps the original value.
// Useful for validation or side effects that return Either.
//
//go:inline
func MonadChainFirstEitherK[R, A, B any](ma ReaderIOResult[R, A], f either.Kleisli[error, A, B]) ReaderIOResult[R, A] {
	// fused: fromeither.MonadChainFirstEitherK builds Flow2, Chain and Map closures per run
	return func(r R) IOResult[A] {
		io := ma(r)
		return func() (A, error) {
			a, err := io()
			if err != nil {
				var zero A
				return zero, err
			}
			if _, err = either.Unwrap(f(a)); err != nil {
				var zero A
				return zero, err
			}
			return a, nil
		}
	}
}

//go:inline
func MonadTapEitherK[R, A, B any](ma ReaderIOResult[R, A], f either.Kleisli[error, A, B]) ReaderIOResult[R, A] {
	return MonadChainFirstEitherK(ma, f)
}

// ChainFirstEitherK returns a function that chains an Either computation while preserving the original value.
// This is the curried version of MonadChainFirstEitherK.
//
//go:inline
func ChainFirstEitherK[R, A, B any](f either.Kleisli[error, A, B]) Operator[R, A, A] {
	return func(ma ReaderIOResult[R, A]) ReaderIOResult[R, A] {
		return MonadChainFirstEitherK(ma, f)
	}
}

//go:inline
func TapEitherK[R, A, B any](f either.Kleisli[error, A, B]) Operator[R, A, A] {
	return ChainFirstEitherK[R](f)
}

// MonadChainReaderK chains a Reader-returning computation into a ReaderIOResult.
// The Reader is automatically lifted into the ReaderIOResult context.
//
//go:inline
func MonadChainReaderK[R, A, B any](ma ReaderIOResult[R, A], f reader.Kleisli[R, A, B]) ReaderIOResult[R, B] {
	// fused: fromreader.MonadChainReaderK builds a FromReader closure per run;
	// f(a) is applied to the environment when the IO runs
	return func(r R) IOResult[B] {
		io := ma(r)
		return func() (B, error) {
			a, err := io()
			if err != nil {
				var b B
				return b, err
			}
			return f(a)(r), nil
		}
	}
}

// ChainReaderK returns a function that chains a Reader-returning function into ReaderIOResult.
// This is the curried version of MonadChainReaderK.
//
//go:inline
func ChainReaderK[R, A, B any](f reader.Kleisli[R, A, B]) Operator[R, A, B] {
	return func(ma ReaderIOResult[R, A]) ReaderIOResult[R, B] {
		return MonadChainReaderK(ma, f)
	}
}

//go:inline
func MonadChainFirstReaderK[R, A, B any](ma ReaderIOResult[R, A], f reader.Kleisli[R, A, B]) ReaderIOResult[R, A] {
	// fused: fromreader.MonadChainFirstReaderK builds FromReader and Map closures per run
	return func(r R) IOResult[A] {
		io := ma(r)
		return func() (A, error) {
			a, err := io()
			if err != nil {
				var zero A
				return zero, err
			}
			f(a)(r)
			return a, nil
		}
	}
}

//go:inline
func MonadTapReaderK[R, A, B any](ma ReaderIOResult[R, A], f reader.Kleisli[R, A, B]) ReaderIOResult[R, A] {
	return MonadChainFirstReaderK(ma, f)
}

// ChainReaderK returns a function that chains a Reader-returning function into ReaderIOResult.
// This is the curried version of MonadChainReaderK.
//
//go:inline
func ChainFirstReaderK[R, A, B any](f reader.Kleisli[R, A, B]) Operator[R, A, A] {
	return func(ma ReaderIOResult[R, A]) ReaderIOResult[R, A] {
		return MonadChainFirstReaderK(ma, f)
	}
}

//go:inline
func TapReaderK[R, A, B any](f reader.Kleisli[R, A, B]) Operator[R, A, A] {
	return ChainFirstReaderK(f)
}

//go:inline
func MonadChainReaderIOK[R, A, B any](ma ReaderIOResult[R, A], f readerio.Kleisli[R, A, B]) ReaderIOResult[R, B] {
	// fused: fromreader.MonadChainReaderK builds a FromReaderIO closure per run;
	// f(a) is applied to the environment and executed when the IO runs
	return func(r R) IOResult[B] {
		io := ma(r)
		return func() (B, error) {
			a, err := io()
			if err != nil {
				var b B
				return b, err
			}
			return f(a)(r)(), nil
		}
	}
}

//go:inline
func ChainReaderIOK[R, A, B any](f readerio.Kleisli[R, A, B]) Operator[R, A, B] {
	return func(ma ReaderIOResult[R, A]) ReaderIOResult[R, B] {
		return MonadChainReaderIOK(ma, f)
	}
}

//go:inline
func MonadChainFirstReaderIOK[R, A, B any](ma ReaderIOResult[R, A], f readerio.Kleisli[R, A, B]) ReaderIOResult[R, A] {
	// fused: fromreader.MonadChainFirstReaderK builds FromReaderIO and Map closures per run
	return func(r R) IOResult[A] {
		io := ma(r)
		return func() (A, error) {
			a, err := io()
			if err != nil {
				var zero A
				return zero, err
			}
			f(a)(r)()
			return a, nil
		}
	}
}

//go:inline
func MonadTapReaderIOK[R, A, B any](ma ReaderIOResult[R, A], f readerio.Kleisli[R, A, B]) ReaderIOResult[R, A] {
	return MonadChainFirstReaderIOK(ma, f)
}

//go:inline
func ChainFirstReaderIOK[R, A, B any](f readerio.Kleisli[R, A, B]) Operator[R, A, A] {
	return func(ma ReaderIOResult[R, A]) ReaderIOResult[R, A] {
		return MonadChainFirstReaderIOK(ma, f)
	}
}

//go:inline
func TapReaderIOK[R, A, B any](f readerio.Kleisli[R, A, B]) Operator[R, A, A] {
	return ChainFirstReaderIOK(f)
}

// MonadChainIOK chains an IO-returning computation into a ReaderIOResult.
// The IO is automatically lifted into the ReaderIOResult context (always succeeds).
//
//go:inline
func MonadChainIOK[R, A, B any](ma ReaderIOResult[R, A], f io.Kleisli[A, B]) ReaderIOResult[R, B] {
	// fused: fromio.MonadChainIOK composes f with FromIO per run
	return func(r R) IOResult[B] {
		mio := ma(r)
		return func() (B, error) {
			a, err := mio()
			if err != nil {
				var b B
				return b, err
			}
			return f(a)(), nil
		}
	}
}

// ChainIOK returns a function that chains an IO-returning function into ReaderIOResult.
// This is the curried version of MonadChainIOK.
//
//go:inline
func ChainIOK[R, A, B any](f io.Kleisli[A, B]) Operator[R, A, B] {
	return func(ma ReaderIOResult[R, A]) ReaderIOResult[R, B] {
		return MonadChainIOK(ma, f)
	}
}

// MonadChainFirstIOK chains an IO computation but keeps the original value.
// Useful for performing IO side effects while preserving the original value.
//
//go:inline
func MonadChainFirstIOK[R, A, B any](ma ReaderIOResult[R, A], f io.Kleisli[A, B]) ReaderIOResult[R, A] {
	// fused: fromio.MonadChainFirstIOK builds Flow2, FromIO and Map closures per run
	return func(r R) IOResult[A] {
		mio := ma(r)
		return func() (A, error) {
			a, err := mio()
			if err != nil {
				var zero A
				return zero, err
			}
			f(a)()
			return a, nil
		}
	}
}

//go:inline
func MonadTapIOK[R, A, B any](ma ReaderIOResult[R, A], f io.Kleisli[A, B]) ReaderIOResult[R, A] {
	return MonadChainFirstIOK(ma, f)
}

// ChainFirstIOK returns a function that chains an IO computation while preserving the original value.
// This is the curried version of MonadChainFirstIOK.
//
//go:inline
func ChainFirstIOK[R, A, B any](f io.Kleisli[A, B]) Operator[R, A, A] {
	return func(ma ReaderIOResult[R, A]) ReaderIOResult[R, A] {
		return MonadChainFirstIOK(ma, f)
	}
}

//go:inline
func TapIOK[R, A, B any](f io.Kleisli[A, B]) Operator[R, A, A] {
	return ChainFirstIOK[R](f)
}

// MonadAp applies a function wrapped in a context to a value wrapped in a context.
// Both computations are executed (default behavior may be sequential or parallel depending on implementation).
//
//go:inline
func MonadAp[R, A, B any](fab ReaderIOResult[R, func(A) B], fa ReaderIOResult[R, A]) ReaderIOResult[R, B] {
	return func(r R) IOResult[B] {
		return ioresult.MonadAp(fab(r), fa(r))
	}
}

// MonadApSeq applies a function in a context to a value in a context, executing them sequentially.
//
//go:inline
func MonadApSeq[R, A, B any](fab ReaderIOResult[R, func(A) B], fa ReaderIOResult[R, A]) ReaderIOResult[R, B] {
	return func(r R) IOResult[B] {
		return ioresult.MonadApSeq(fab(r), fa(r))
	}
}

// MonadApPar applies a function in a context to a value in a context, executing them in parallel.
//
//go:inline
func MonadApPar[R, A, B any](fab ReaderIOResult[R, func(A) B], fa ReaderIOResult[R, A]) ReaderIOResult[R, B] {
	return func(r R) IOResult[B] {
		return ioresult.MonadApPar(fab(r), fa(r))
	}
}

// Ap returns a function that applies a function in a context to a value in a context.
// This is the curried version of MonadAp.
func Ap[B, R, A any](fa ReaderIOResult[R, A]) func(fab ReaderIOResult[R, func(A) B]) ReaderIOResult[R, B] {
	return func(fab ReaderIOResult[R, func(A) B]) ReaderIOResult[R, B] {
		return MonadAp(fab, fa)
	}
}

// Chain returns a function that sequences computations where the second depends on the first.
// This is the curried version of MonadChain.
//
//go:inline
func Chain[R, A, B any](f Kleisli[R, A, B]) Operator[R, A, B] {
	return func(fa ReaderIOResult[R, A]) ReaderIOResult[R, B] {
		return MonadChain(fa, f)
	}
}

// ChainFirst returns a function that sequences computations but keeps the first result.
// This is the curried version of MonadChainFirst.
//
//go:inline
func ChainFirst[R, A, B any](f Kleisli[R, A, B]) Operator[R, A, A] {
	return func(fa ReaderIOResult[R, A]) ReaderIOResult[R, A] {
		return MonadChainFirst(fa, f)
	}
}

//go:inline
func Tap[R, A, B any](f Kleisli[R, A, B]) Operator[R, A, A] {
	return ChainFirst(f)
}

// Right creates a successful ReaderIOResult with the given value.
//
//go:inline
func Right[R, A any](a A) ReaderIOResult[R, A] {
	// fused: reader.Of(ioresult.Right(a)) as literals; the IO is built once and shared by every run
	io := func() (A, error) { return a, nil }
	return func(R) IOResult[A] { return io }
}

// Left creates a failed ReaderIOResult with the given error.
//
//go:inline
func Left[R, A any](e error) ReaderIOResult[R, A] {
	// fused: reader.Of(ioresult.Left[A](e)) as literals; the IO is built once and shared by every run
	io := func() (A, error) {
		var zero A
		return zero, e
	}
	return func(R) IOResult[A] { return io }
}

// Of creates a successful ReaderIOResult with the given value.
// This is the pointed functor operation, lifting a pure value into the ReaderIOResult context.
func Of[R, A any](a A) ReaderIOResult[R, A] {
	// fused: reader.Of(ioresult.Right(a)) as literals; the IO is built once and shared by every run
	io := func() (A, error) { return a, nil }
	return func(R) IOResult[A] { return io }
}

// Flatten removes one level of nesting from a nested ReaderIOResult.
// Converts ReaderIOResult[R, ReaderIOResult[R, A]] to ReaderIOResult[R, A].
func Flatten[R, A any](mma ReaderIOResult[R, ReaderIOResult[R, A]]) ReaderIOResult[R, A] {
	// fused: MonadChain with function.Identity calls an instantiated generic function value
	return func(r R) IOResult[A] {
		io := mma(r)
		return func() (A, error) {
			ma, err := io()
			if err != nil {
				var a A
				return a, err
			}
			return ma(r)()
		}
	}
}

// FromEither lifts an Either into a ReaderIOResult context.
// The Either value is independent of any context or IO effects.
func FromEither[R, A any](t either.Either[error, A]) ReaderIOResult[R, A] {
	// fused: unwrapping eagerly captures the value and the error instead of the wider Either
	a, err := either.Unwrap(t)
	return func(R) IOResult[A] {
		return func() (A, error) { return a, err }
	}
}

// RightReader lifts a Reader into a ReaderIOResult, placing the result in the Right side.
func RightReader[R, A any](ma Reader[R, A]) ReaderIOResult[R, A] {
	// fused: function.Flow2 calls ioresult.Right through a function value;
	// ma is applied to the environment eagerly, like the Flow2 it replaces
	return func(r R) IOResult[A] {
		a := ma(r)
		return func() (A, error) { return a, nil }
	}
}

// LeftReader lifts a Reader into a ReaderIOResult, placing the result in the Left (error) side.
func LeftReader[A, R any](ma Reader[R, error]) ReaderIOResult[R, A] {
	// fused: function.Flow2 calls ioresult.Left through a function value;
	// ma is applied to the environment eagerly, like the Flow2 it replaces
	return func(r R) IOResult[A] {
		e := ma(r)
		return func() (A, error) {
			var a A
			return a, e
		}
	}
}

// FromReader lifts a Reader into a ReaderIOResult context.
// The Reader result is placed in the Right side (success).
func FromReader[R, A any](ma Reader[R, A]) ReaderIOResult[R, A] {
	return RightReader(ma)
}

// Ask returns a ReaderIOResult that retrieves the current context.
// Useful for accessing configuration or dependencies.
//
//go:inline
func Ask[R any]() ReaderIOResult[R, R] {
	// fused: fromreader.Ask wraps reader.Ask with FromReader at run time; this literal captures nothing
	return func(r R) IOResult[R] {
		return func() (R, error) { return r, nil }
	}
}

// Asks returns a ReaderIOResult that retrieves a value derived from the context.
// This is useful for extracting specific fields from a configuration object.
//
//go:inline
func Asks[R, A any](r Reader[R, A]) ReaderIOResult[R, A] {
	return RightReader(r)
}

// MonadFlap applies a value to a function wrapped in a context.
// This is the reverse of Ap - the value is fixed and the function varies.
//
//go:inline
func MonadFlap[R, B, A any](fab ReaderIOResult[R, func(A) B], a A) ReaderIOResult[R, B] {
	// fused: functor.MonadFlap builds a flap closure and passes MonadMap as a function value
	return func(r R) IOResult[B] {
		io := fab(r)
		return func() (B, error) {
			f, err := io()
			if err != nil {
				var b B
				return b, err
			}
			return f(a), nil
		}
	}
}

// Flap returns a function that applies a fixed value to a function in a context.
// This is the curried version of MonadFlap.
//
//go:inline
func Flap[R, B, A any](a A) func(ReaderIOResult[R, func(A) B]) ReaderIOResult[R, B] {
	return func(fab ReaderIOResult[R, func(A) B]) ReaderIOResult[R, B] {
		return MonadFlap(fab, a)
	}
}

// Local runs a computation with a modified context.
// The function f transforms the context before passing it to the computation.
// This is similar to Contravariant's contramap operation.
//
//go:inline
func Local[A, R1, R2 any](f func(R2) R1) func(ReaderIOResult[R1, A]) ReaderIOResult[R2, A] {
	// fused: reader.Local goes through Bind1st and Flow2 as function values
	return func(ri ReaderIOResult[R1, A]) ReaderIOResult[R2, A] {
		return func(r R2) IOResult[A] { return ri(f(r)) }
	}
}

// Read executes a ReaderIOResult by providing it with a concrete environment value.
// This function "runs" the reader computation by supplying the required environment,
// converting a ReaderIOResult into an IOResult that can be executed.
//
// This is the fundamental way to execute a ReaderIOResult computation - you provide
// the environment it needs, and get back an IOResult that can be run.
//
// Type Parameters:
//   - A: The type of the success value
//   - R: The type of the environment/context
//
// Parameters:
//   - r: The environment value to provide to the computation
//
// Returns:
//   - A function that takes a ReaderIOResult and returns an IOResult
//
// Example:
//
//	// Define a computation that needs configuration
//	computation := func(cfg Config) IOResult[string] {
//	    return func() (string, error) {
//	        return fmt.Sprintf("Value: %d", cfg.Value), nil
//	    }
//	}
//
//	// Provide the configuration and execute
//	cfg := Config{Value: 42}
//	result := Read[string](cfg)(computation)
//	value, err := result() // Returns "Value: 42", nil
//
//go:inline
func Read[A, R any](r R) func(ReaderIOResult[R, A]) IOResult[A] {
	return reader.Read[IOResult[A]](r)
}

// ReadIO executes a ReaderIOResult by providing it with an environment value wrapped in IO.
// This is useful when the environment itself needs to be computed or retrieved through an IO operation.
// The IO effect is executed first to obtain the environment, then that environment is provided
// to the ReaderIOResult computation.
//
// This allows for dynamic environment resolution where the configuration or context is not
// immediately available but must be computed or fetched.
//
// Type Parameters:
//   - A: The type of the success value
//   - R: The type of the environment/context
//
// Parameters:
//   - r: An IO operation that produces the environment value
//
// Returns:
//   - A function that takes a ReaderIOResult and returns an IOResult
//
// Example:
//
//	// Environment that needs to be loaded
//	loadConfig := func() Config {
//	    // Simulate loading config from file or environment
//	    return Config{Value: 42}
//	}
//
//	// Computation that needs the config
//	computation := func(cfg Config) IOResult[string] {
//	    return func() (string, error) {
//	        return fmt.Sprintf("Loaded: %d", cfg.Value), nil
//	    }
//	}
//
//	// Load config and execute computation
//	result := ReadIO[string](loadConfig)(computation)
//	value, err := result() // Loads config, then returns "Loaded: 42", nil
func ReadIO[A, R any](r IO[R]) func(ReaderIOResult[R, A]) IOResult[A] {
	return func(ri ReaderIOResult[R, A]) IOResult[A] {
		return func() (A, error) {
			return ri(r())()
		}
	}
}

// ReadIOResult executes a ReaderIOResult by providing it with an environment value wrapped in IOResult.
// This is the most flexible variant, allowing the environment itself to be the result of a computation
// that may fail. If the environment computation fails, the entire computation fails without executing
// the ReaderIOResult.
//
// This is useful when the environment must be validated, loaded from external sources, or computed
// in a way that might fail. The error from environment resolution is propagated as the final error.
//
// Type Parameters:
//   - A: The type of the success value
//   - R: The type of the environment/context
//
// Parameters:
//   - r: An IOResult operation that produces the environment value or an error
//
// Returns:
//   - A function that takes a ReaderIOResult and returns an IOResult
//
// Example:
//
//	// Environment that might fail to load
//	loadConfig := func() (Config, error) {
//	    cfg, err := os.ReadFile("config.json")
//	    if err != nil {
//	        return Config{}, fmt.Errorf("failed to load config: %w", err)
//	    }
//	    return parseConfig(cfg)
//	}
//
//	// Computation that needs the config
//	computation := func(cfg Config) IOResult[string] {
//	    return func() (string, error) {
//	        return fmt.Sprintf("Using: %d", cfg.Value), nil
//	    }
//	}
//
//	// Try to load config and execute computation
//	result := ReadIOResult[string](loadConfig)(computation)
//	value, err := result() // Returns error if config loading fails
//
//go:inline
func ReadIOResult[A, R any](r IOResult[R]) func(ReaderIOResult[R, A]) IOResult[A] {
	// fused: function.Flow2 of ioresult.Chain and Read builds a Bind2nd closure per call
	return func(ri ReaderIOResult[R, A]) IOResult[A] {
		return func() (A, error) {
			env, err := r()
			if err != nil {
				var a A
				return a, err
			}
			return ri(env)()
		}
	}
}
