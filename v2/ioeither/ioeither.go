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

package ioeither

import (
	"sync"
	"time"

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/internal/parallel"
	"github.com/IBM/fp-go/v2/io"
	G "github.com/IBM/fp-go/v2/ioeither/generic"
	IOO "github.com/IBM/fp-go/v2/iooption"
	"github.com/IBM/fp-go/v2/lazy"
	O "github.com/IBM/fp-go/v2/option"
	R "github.com/IBM/fp-go/v2/reader"
)

type (
	IO[A any]        = io.IO[A]
	Either[E, A any] = either.Either[E, A]

	// IOEither represents a synchronous computation that may fail
	// refer to [https://andywhite.xyz/posts/2021-01-27-rte-foundations/#ioeitherlte-agt] for more details
	IOEither[E, A any] = IO[Either[E, A]]

	Kleisli[E, A, B any]  = R.Reader[A, IOEither[E, B]]
	Operator[E, A, B any] = Kleisli[E, IOEither[E, A], B]
)

// Left constructs an [IOEither] that represents a failure with an error value of type E
func Left[A, E any](l E) IOEither[E, A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() Either[E, A] { return either.Left[A](l) }
}

// Right constructs an [IOEither] that represents a successful computation with a value of type A
func Right[E, A any](r A) IOEither[E, A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() Either[E, A] { return either.Right[E](r) }
}

// Of constructs an [IOEither] that represents a successful computation with a value of type A.
// This is an alias for [Right] and is the canonical way to lift a pure value into the IOEither context.
func Of[E, A any](r A) IOEither[E, A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() Either[E, A] { return either.Right[E](r) }
}

// MonadOf is an alias for [Of], provided for consistency with monad naming conventions
func MonadOf[E, A any](r A) IOEither[E, A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() Either[E, A] { return either.Right[E](r) }
}

// LeftIO constructs an [IOEither] from an [IO] that produces an error value
func LeftIO[A, E any](ml IO[E]) IOEither[E, A] {
	// fused: eithert.LeftF passes an instantiated generic function value to io.MonadMap
	return func() Either[E, A] {
		return either.Left[A](ml())
	}
}

// RightIO constructs an [IOEither] from an [IO] that produces a success value
func RightIO[E, A any](mr IO[A]) IOEither[E, A] {
	// fused: eithert.RightF passes an instantiated generic function value to io.MonadMap
	return func() Either[E, A] {
		return either.Right[E](mr())
	}
}

// FromEither lifts an [Either] value into the [IOEither] context
func FromEither[E, A any](e Either[E, A]) IOEither[E, A] {
	return io.Of(e)
}

func FromOption[A, E any](onNone func() E) func(o O.Option[A]) IOEither[E, A] {
	// fused: fromeither.FromOption composes with F.Flow2; the option is
	// converted (and onNone called) when the function is applied, as before
	return func(o O.Option[A]) IOEither[E, A] {
		return FromEither(either.FromOption[A](onNone)(o))
	}
}

func FromIOOption[A, E any](onNone func() E) func(o IOO.IOOption[A]) IOEither[E, A] {
	return io.Map(either.FromOption[A](onNone))
}

func ChainOptionK[A, B, E any](onNone func() E) func(func(A) O.Option[B]) Operator[E, A, B] {
	return func(f func(A) O.Option[B]) Operator[E, A, B] {
		return func(ma IOEither[E, A]) IOEither[E, B] {
			return monadChainOptionK(ma, onNone, f)
		}
	}
}

// monadChainOptionK is the fused body of [ChainOptionK].
// fused: fromeither.ChainOptionK layers F.Flow2, F.Bind1st and F.Bind2nd closures
func monadChainOptionK[A, B, E any](ma IOEither[E, A], onNone func() E, f func(A) O.Option[B]) IOEither[E, B] {
	return func() Either[E, B] {
		return either.MonadChainOptionK(onNone, ma(), f)
	}
}

func MonadChainIOK[E, A, B any](ma IOEither[E, A], f io.Kleisli[A, B]) IOEither[E, B] {
	// fused: fromio.MonadChainIOK composes f with FromIO per run
	return func() Either[E, B] {
		ea := ma()
		a, e := either.Unwrap(ea)
		if either.IsLeft(ea) {
			return either.Left[B](e)
		}
		return either.Right[E](f(a)())
	}
}

func ChainIOK[E, A, B any](f io.Kleisli[A, B]) Operator[E, A, B] {
	return func(ma IOEither[E, A]) IOEither[E, B] {
		return MonadChainIOK(ma, f)
	}
}

func ChainLazyK[E, A, B any](f func(A) lazy.Lazy[B]) Operator[E, A, B] {
	return ChainIOK[E](f)
}

// FromIO creates an [IOEither] from an [IO] instance, invoking [IO] for each invocation of [IOEither]
func FromIO[E, A any](mr IO[A]) IOEither[E, A] {
	return RightIO[E](mr)
}

// FromLazy creates an [IOEither] from a [Lazy] instance, invoking [Lazy] for each invocation of [IOEither]
func FromLazy[E, A any](mr lazy.Lazy[A]) IOEither[E, A] {
	return FromIO[E](mr)
}

// MonadMap applies a function to the value inside a successful [IOEither], leaving errors unchanged
func MonadMap[E, A, B any](fa IOEither[E, A], f func(A) B) IOEither[E, B] {
	// direct closure: the eithert/io composition allocates per call and per run
	return func() Either[E, B] {
		return either.MonadMap(fa(), f)
	}
}

// Map returns a function that applies a transformation to the value inside a successful [IOEither]
func Map[E, A, B any](f func(A) B) Operator[E, A, B] {
	return func(fa IOEither[E, A]) IOEither[E, B] {
		return MonadMap(fa, f)
	}
}

// MonadMapTo replaces the value inside a successful [IOEither] with a constant value
func MonadMapTo[E, A, B any](fa IOEither[E, A], b B) IOEither[E, B] {
	// fused: MonadMap with F.Constant1 costs a second closure
	return func() Either[E, B] {
		return either.MonadMapTo(fa(), b)
	}
}

// MapTo returns a function that replaces the value inside a successful [IOEither] with a constant value
func MapTo[E, A, B any](b B) Operator[E, A, B] {
	return func(fa IOEither[E, A]) IOEither[E, B] {
		return MonadMapTo(fa, b)
	}
}

// MonadChain sequences two [IOEither] computations, where the second depends on the result of the first
func MonadChain[E, A, B any](fa IOEither[E, A], f Kleisli[E, A, B]) IOEither[E, B] {
	// direct closure: the eithert/io composition allocates per call and per run
	return func() Either[E, B] {
		ea := fa()
		a, e := either.Unwrap(ea)
		if either.IsLeft(ea) {
			return either.Left[B](e)
		}
		return f(a)()
	}
}

// Chain returns a function that sequences two [IOEither] computations
func Chain[E, A, B any](f Kleisli[E, A, B]) Operator[E, A, B] {
	return func(fa IOEither[E, A]) IOEither[E, B] {
		return MonadChain(fa, f)
	}
}

func MonadChainEitherK[E, A, B any](ma IOEither[E, A], f either.Kleisli[E, A, B]) IOEither[E, B] {
	// fused: fromeither.MonadChainEitherK composes f with FromEither per run
	return func() Either[E, B] {
		return either.MonadChain(ma(), f)
	}
}

func ChainEitherK[E, A, B any](f either.Kleisli[E, A, B]) Operator[E, A, B] {
	return func(ma IOEither[E, A]) IOEither[E, B] {
		return MonadChainEitherK(ma, f)
	}
}

// MonadAp applies a function wrapped in an [IOEither] to a value wrapped in an [IOEither]
func MonadAp[B, E, A any](mab IOEither[E, func(A) B], ma IOEither[E, A]) IOEither[E, B] {
	// io.MonadAp is parallel
	return MonadApPar(mab, ma)
}

// Ap applies a function wrapped in an [IOEither] to a value wrapped in an [IOEither].
// This is an alias of [ApPar] which applies the function and value in parallel.
func Ap[B, E, A any](ma IOEither[E, A]) Operator[E, func(A) B, B] {
	return func(mab IOEither[E, func(A) B]) IOEither[E, B] {
		return MonadAp(mab, ma)
	}
}

// MonadApPar applies a function wrapped in an [IOEither] to a value wrapped in an [IOEither] in parallel
func MonadApPar[B, E, A any](mab IOEither[E, func(A) B], ma IOEither[E, A]) IOEither[E, B] {
	// fused: eithert.MonadAp over io.MonadApPar adds a Map closure and a curried
	// either.Ap closure per run; mab runs on the calling goroutine, ma on a new one
	return func() Either[E, B] {
		fab, fa := parallel.Run(mab, ma)
		return either.MonadAp(fab, fa)
	}
}

// ApPar applies a function wrapped in an [IOEither] to a value wrapped in an [IOEither] in parallel
func ApPar[B, E, A any](ma IOEither[E, A]) Operator[E, func(A) B, B] {
	return func(mab IOEither[E, func(A) B]) IOEither[E, B] {
		return MonadApPar(mab, ma)
	}
}

// MonadApSeq applies a function wrapped in an [IOEither] to a value wrapped in an [IOEither] sequentially
func MonadApSeq[B, E, A any](mab IOEither[E, func(A) B], ma IOEither[E, A]) IOEither[E, B] {
	// fused: eithert.MonadAp over io.MonadApSeq adds a Map closure and a curried
	// either.Ap closure per run; both effects always run, mab first
	return func() Either[E, B] {
		fab := mab()
		return either.MonadAp(fab, ma())
	}
}

// ApSeq applies a function wrapped in an [IOEither] to a value wrapped in an [IOEither] sequentially
func ApSeq[B, E, A any](ma IOEither[E, A]) func(IOEither[E, func(A) B]) IOEither[E, B] {
	return func(mab IOEither[E, func(A) B]) IOEither[E, B] {
		return MonadApSeq(mab, ma)
	}
}

// Flatten removes one level of nesting from a nested [IOEither]
func Flatten[E, A any](mma IOEither[E, IOEither[E, A]]) IOEither[E, A] {
	// fused: MonadChain with function.Identity costs an instantiated generic function value
	return func() Either[E, A] {
		emma := mma()
		ma, e := either.Unwrap(emma)
		if either.IsLeft(emma) {
			return either.Left[A](e)
		}
		return ma()
	}
}

// TryCatch executes a function that may throw an error and converts it to an [IOEither]
func TryCatch[E, A any](f func() (A, error), onThrow func(error) E) IOEither[E, A] {
	return func() Either[E, A] {
		a, err := f()
		return either.TryCatch(a, err, onThrow)
	}
}

// TryCatchError executes a function that may throw an error and converts it to an [IOEither] with error type error
func TryCatchError[A any](f func() (A, error)) IOEither[error, A] {
	return func() Either[error, A] {
		return either.TryCatchError(f())
	}
}

// Memoize caches the result of an [IOEither] computation so it's only executed once
func Memoize[E, A any](ma IOEither[E, A]) IOEither[E, A] {
	// fused: same sync.Once scheme as io.Memoize, small enough to inline, with
	// the once and the result in one heap object instead of two
	s := new(memoState[E, A])
	return func() Either[E, A] {
		s.once.Do(func() { s.result = ma() })
		return s.result
	}
}

// memoState is the shared state of a [Memoize]d computation.
type memoState[E, A any] struct {
	once   sync.Once
	result Either[E, A]
}

// MonadMapLeft applies a function to the error value of a failed [IOEither], leaving successful values unchanged
func MonadMapLeft[A, E1, E2 any](fa IOEither[E1, A], f func(E1) E2) IOEither[E2, A] {
	// fused: eithert.MonadMapLeft goes through functor.MonadMap and io.MonadMap
	return func() Either[E2, A] {
		return either.MonadMapLeft(fa(), f)
	}
}

// MapLeft returns a function that applies a transformation to the error value of a failed [IOEither]
func MapLeft[A, E1, E2 any](f func(E1) E2) func(IOEither[E1, A]) IOEither[E2, A] {
	return func(fa IOEither[E1, A]) IOEither[E2, A] {
		return MonadMapLeft(fa, f)
	}
}

// MonadBiMap applies one function to the error value and another to the success value of an [IOEither]
func MonadBiMap[E1, E2, A, B any](fa IOEither[E1, A], f func(E1) E2, g func(A) B) IOEither[E2, B] {
	// fused: eithert.MonadBiMap builds an either.BiMap closure
	return func() Either[E2, B] {
		return either.MonadBiMap(fa(), f, g)
	}
}

// BiMap returns a function that maps a pair of functions over the two type arguments of the bifunctor
func BiMap[E1, E2, A, B any](f func(E1) E2, g func(A) B) func(IOEither[E1, A]) IOEither[E2, B] {
	return func(fa IOEither[E1, A]) IOEither[E2, B] {
		return MonadBiMap(fa, f, g)
	}
}

// Fold converts an [IOEither] into an [IO] by providing handlers for both the error and success cases
func Fold[E, A, B any](onLeft func(E) IO[B], onRight io.Kleisli[A, B]) func(IOEither[E, A]) IO[B] {
	return func(ma IOEither[E, A]) IO[B] {
		return MonadFold(ma, onLeft, onRight)
	}
}

// GetOrElse extracts the value from a successful [IOEither] or computes a default value from the error
func GetOrElse[E, A any](onLeft func(E) IO[A]) func(IOEither[E, A]) IO[A] {
	// direct closure: the eithert/io composition allocates per call and per run
	return func(ma IOEither[E, A]) IO[A] {
		return func() A {
			ea := ma()
			a, e := either.Unwrap(ea)
			if either.IsLeft(ea) {
				return onLeft(e)()
			}
			return a
		}
	}
}

// GetOrElseOf extracts the value from a successful [IOEither] or computes a default value from the error
func GetOrElseOf[E, A any](onLeft func(E) A) func(IOEither[E, A]) IO[A] {
	// fused: eithert.GetOrElseOf composes onLeft with io.Of and binds io.MonadChain
	return func(ma IOEither[E, A]) IO[A] {
		return func() A {
			ea := ma()
			a, e := either.Unwrap(ea)
			if either.IsLeft(ea) {
				return onLeft(e)
			}
			return a
		}
	}
}

// MonadChainTo sequences two [IOEither] computations, discarding the result of the first
func MonadChainTo[A, E, B any](fa IOEither[E, A], fb IOEither[E, B]) IOEither[E, B] {
	// fused: MonadChain with F.Constant1 costs a second closure
	return func() Either[E, B] {
		ea := fa()
		_, e := either.Unwrap(ea)
		if either.IsLeft(ea) {
			return either.Left[B](e)
		}
		return fb()
	}
}

// ChainTo returns a function that sequences two [IOEither] computations, discarding the result of the first
func ChainTo[A, E, B any](fb IOEither[E, B]) Operator[E, A, B] {
	return func(fa IOEither[E, A]) IOEither[E, B] {
		return MonadChainTo(fa, fb)
	}
}

// MonadChainToIO sequences an [IOEither] with an [IO], discarding the result of the first
func MonadChainToIO[E, A, B any](fa IOEither[E, A], fb IO[B]) IOEither[E, B] {
	return MonadChainTo(fa, FromIO[E](fb))
}

// ChainToIO returns a function that sequences an [IOEither] with an [IO], discarding the result of the first
func ChainToIO[E, A, B any](fb IO[B]) Operator[E, A, B] {
	return ChainTo[A](FromIO[E](fb))
}

// MonadChainFirst executes a side-effecting [IOEither] computation but returns the original value
func MonadChainFirst[E, A, B any](ma IOEither[E, A], f Kleisli[E, A, B]) IOEither[E, A] {
	// direct closure: chain.MonadChainFirst allocates per run
	return func() Either[E, A] {
		ea := ma()
		a, _ := either.Unwrap(ea)
		if either.IsLeft(ea) {
			return ea
		}
		eb := f(a)()
		_, e := either.Unwrap(eb)
		if either.IsLeft(eb) {
			return either.Left[A](e)
		}
		return ea
	}
}

// MonadTap is an alias for [MonadChainFirst], executing a side effect while preserving the original value
func MonadTap[E, A, B any](ma IOEither[E, A], f Kleisli[E, A, B]) IOEither[E, A] {
	return MonadChainFirst(ma, f)
}

// ChainFirst returns a function that executes a side-effecting [IOEither] computation but returns the original value
func ChainFirst[E, A, B any](f Kleisli[E, A, B]) Operator[E, A, A] {
	return func(ma IOEither[E, A]) IOEither[E, A] {
		return MonadChainFirst(ma, f)
	}
}

// Tap is an alias for [ChainFirst], executing a side effect while preserving the original value
func Tap[E, A, B any](f Kleisli[E, A, B]) Operator[E, A, A] {
	return ChainFirst(f)
}

// MonadChainFirstEitherK executes a side-effecting [Either] computation but returns the original [IOEither] value
func MonadChainFirstEitherK[A, E, B any](ma IOEither[E, A], f either.Kleisli[E, A, B]) IOEither[E, A] {
	// fused: fromeither.MonadChainFirstEitherK builds Flow2, Chain and Map closures per run
	return func() Either[E, A] {
		return either.MonadChainFirst(ma(), f)
	}
}

// ChainFirstEitherK returns a function that executes a side-effecting [Either] computation but returns the original value
func ChainFirstEitherK[A, E, B any](f either.Kleisli[E, A, B]) Operator[E, A, A] {
	return func(ma IOEither[E, A]) IOEither[E, A] {
		return MonadChainFirstEitherK(ma, f)
	}
}

// MonadChainFirstIOK executes a side-effecting [IO] computation but returns the original [IOEither] value
func MonadChainFirstIOK[E, A, B any](ma IOEither[E, A], f io.Kleisli[A, B]) IOEither[E, A] {
	// fused: fromio.MonadChainFirstIOK builds Flow2, Chain and Map closures per run
	return func() Either[E, A] {
		ea := ma()
		a, _ := either.Unwrap(ea)
		if either.IsRight(ea) {
			f(a)()
		}
		return ea
	}
}

// ChainFirstIOK returns a function that executes a side-effecting [IO] computation but returns the original value
func ChainFirstIOK[E, A, B any](f io.Kleisli[A, B]) Operator[E, A, A] {
	return func(ma IOEither[E, A]) IOEither[E, A] {
		return MonadChainFirstIOK(ma, f)
	}
}

// MonadTapEitherK is an alias for [MonadChainFirstEitherK], executing an [Either] side effect while preserving the original value
func MonadTapEitherK[A, E, B any](ma IOEither[E, A], f either.Kleisli[E, A, B]) IOEither[E, A] {
	return MonadChainFirstEitherK(ma, f)
}

// TapEitherK is an alias for [ChainFirstEitherK], executing an [Either] side effect while preserving the original value
func TapEitherK[A, E, B any](f either.Kleisli[E, A, B]) Operator[E, A, A] {
	return ChainFirstEitherK(f)
}

// MonadTapIOK is an alias for [MonadChainFirstIOK], executing an [IO] side effect while preserving the original value
func MonadTapIOK[E, A, B any](ma IOEither[E, A], f io.Kleisli[A, B]) IOEither[E, A] {
	return MonadChainFirstIOK(ma, f)
}

// TapIOK is an alias for [ChainFirstIOK], executing an [IO] side effect while preserving the original value
func TapIOK[E, A, B any](f io.Kleisli[A, B]) Operator[E, A, A] {
	return ChainFirstIOK[E](f)
}

// MonadFold eliminates an [IOEither] by providing handlers for both error and success cases, returning an [IO]
func MonadFold[E, A, B any](ma IOEither[E, A], onLeft func(E) IO[B], onRight io.Kleisli[A, B]) IO[B] {
	// direct closure: the eithert/io composition allocates per call and per run
	return func() B {
		ea := ma()
		a, e := either.Unwrap(ea)
		if either.IsLeft(ea) {
			return onLeft(e)()
		}
		return onRight(a)()
	}
}

// WithResource constructs a function that safely manages a resource with automatic cleanup.
// It creates a resource, operates on it, and ensures the resource is released even if an error occurs.
// If both the operation and the release fail, the error of the operation is reported.
func WithResource[A, E, R, ANY any](onCreate IOEither[E, R], onRelease Kleisli[E, R, ANY]) Kleisli[E, Kleisli[E, R, A], A] {
	return func(use Kleisli[E, R, A]) IOEither[E, A] {
		return withResource(onCreate, onRelease, use)
	}
}

// withResource is the fused body of [WithResource]: the same steps as
// [Bracket] with a release that, after a failed operation, reports the error
// of the operation instead of the error of the release.
// fused: Bind13of3 over Bracket plus a MapLeft closure per run
func withResource[A, E, R, ANY any](onCreate IOEither[E, R], onRelease Kleisli[E, R, ANY], use Kleisli[E, R, A]) IOEither[E, A] {
	return func() Either[E, A] {
		er := onCreate()
		r, e := either.Unwrap(er)
		if either.IsLeft(er) {
			return either.Left[A](e)
		}
		res := use(r)()
		rel := onRelease(r)()
		_, re := either.Unwrap(rel)
		if either.IsLeft(rel) && either.IsRight(res) {
			return either.Left[A](re)
		}
		return res
	}
}

// Swap exchanges the error and success type parameters of an [IOEither]
func Swap[E, A any](val IOEither[E, A]) IOEither[A, E] {
	// fused: MonadFold over Right and Left passes instantiated generic function values
	return func() Either[A, E] {
		return either.Swap(val())
	}
}

// FromImpure converts a side effect without a return value into an [IOEither] that returns any
func FromImpure[E any](f func()) IOEither[E, Void] {
	return FromIO[E](io.FromImpure(f))
}

// Defer creates an [IOEither] by lazily evaluating a generator function each time the [IOEither] is executed
func Defer[E, A any](gen lazy.Lazy[IOEither[E, A]]) IOEither[E, A] {
	return io.Defer(gen)
}

// MonadAlt provides an alternative [IOEither] computation if the first one fails
func MonadAlt[E, A any](first IOEither[E, A], second lazy.Lazy[IOEither[E, A]]) IOEither[E, A] {
	// direct closure: the eithert/io composition allocates per call and per run
	return func() Either[E, A] {
		ea := first()
		if either.IsLeft(ea) {
			return second()()
		}
		return ea
	}
}

// Alt returns a function that provides an alternative [IOEither] computation if the first one fails
func Alt[E, A any](second lazy.Lazy[IOEither[E, A]]) Operator[E, A, A] {
	return func(first IOEither[E, A]) IOEither[E, A] {
		return MonadAlt(first, second)
	}
}

// MonadFlap applies a value to a function wrapped in an [IOEither]
func MonadFlap[E, B, A any](fab IOEither[E, func(A) B], a A) IOEither[E, B] {
	// fused: functor.MonadFlap builds a second closure
	return func() Either[E, B] {
		return either.MonadFlap(fab(), a)
	}
}

// Flap returns a function that applies a value to a function wrapped in an [IOEither]
func Flap[E, B, A any](a A) Operator[E, func(A) B, B] {
	return func(fab IOEither[E, func(A) B]) IOEither[E, B] {
		return MonadFlap(fab, a)
	}
}

// ToIOOption converts an [IOEither] to an [IOO.IOOption], discarding error information
func ToIOOption[E, A any](ioe IOEither[E, A]) IOO.IOOption[A] {
	// fused: G.ToIOOption passes an instantiated generic function value to io.MonadMap
	return func() O.Option[A] {
		return either.ToOption(ioe())
	}
}

// Delay creates an operator that delays the execution of an [IOEither] by the specified duration
func Delay[E, A any](delay time.Duration) Operator[E, A, A] {
	return G.Delay[IOEither[E, A]](delay)
}

// After creates an operator that delays the execution of an [IOEither] until the specified time
func After[E, A any](timestamp time.Time) Operator[E, A, A] {
	return G.After[IOEither[E, A]](timestamp)
}

// MonadChainLeft chains a computation on the left (error) side of an [IOEither].
// If the input is a Left value, it applies the function f to transform the error and potentially
// change the error type from EA to EB. If the input is a Right value, it passes through unchanged.
//
// Note: MonadChainLeft is identical to [OrElse] - both provide the same functionality for error recovery.
//
// This is useful for error recovery or error transformation scenarios where you want to handle
// errors by performing another computation that may also fail.
//
// Parameters:
//   - fa: The input [IOEither] that may contain an error of type EA
//   - f: A function that takes an error of type EA and returns an [IOEither] with error type EB
//
// Returns:
//   - An [IOEither] with the potentially transformed error type EB
//
// Example:
//
//	// Recover from a specific error by trying an alternative computation
//	result := MonadChainLeft(
//	    Left[int]("network error"),
//	    func(err string) IOEither[string, int] {
//	        if err == "network error" {
//	            return Right[string](42) // recover with default value
//	        }
//	        return Left[int]("unrecoverable: " + err)
//	    },
//	)
func MonadChainLeft[EA, EB, A any](fa IOEither[EA, A], f Kleisli[EB, EA, A]) IOEither[EB, A] {
	// direct closure: the eithert/io composition allocates per call and per run
	return func() Either[EB, A] {
		ea := fa()
		a, e := either.Unwrap(ea)
		if either.IsLeft(ea) {
			return f(e)()
		}
		return either.Right[EB](a)
	}
}

// ChainLeft is the curried version of [MonadChainLeft].
// It returns a function that chains a computation on the left (error) side of an [IOEither].
//
// Note: ChainLeft is identical to [OrElse] - both provide the same functionality for error recovery.
//
// This is particularly useful in functional composition pipelines where you want to handle
// errors by performing another computation that may also fail.
//
// Parameters:
//   - f: A function that takes an error of type EA and returns an [IOEither] with error type EB
//
// Returns:
//   - A function that transforms an [IOEither] with error type EA to one with error type EB
//
// Example:
//
//	// Create a reusable error handler
//	recoverFromNetworkError := ChainLeft(func(err string) IOEither[string, int] {
//	    if strings.Contains(err, "network") {
//	        return Right[string](0) // return default value
//	    }
//	    return Left[int](err) // propagate other errors
//	})
//
//	result := F.Pipe1(
//	    Left[int]("network timeout"),
//	    recoverFromNetworkError,
//	)
func ChainLeft[EA, EB, A any](f Kleisli[EB, EA, A]) func(IOEither[EA, A]) IOEither[EB, A] {
	return func(fa IOEither[EA, A]) IOEither[EB, A] {
		return MonadChainLeft(fa, f)
	}
}

// MonadChainFirstLeft chains a computation on the left (error) side but always returns the original error.
// If the input is a Left value, it applies the function f to the error and executes the resulting computation,
// but always returns the original Left error regardless of what f returns (Left or Right).
// If the input is a Right value, it passes through unchanged without calling f.
//
// This is useful for side effects on errors (like logging or metrics) where you want to perform an action
// when an error occurs but always propagate the original error, ensuring the error path is preserved.
//
// Parameters:
//   - ma: The input [IOEither] that may contain an error of type EA
//   - f: A function that takes an error of type EA and returns an [IOEither] (typically for side effects)
//
// Returns:
//   - An [IOEither] with the original error preserved if input was Left, or the original Right value
//
// Example:
//
//	// Log errors but always preserve the original error
//	result := MonadChainFirstLeft(
//	    Left[int]("database error"),
//	    func(err string) IOEither[string, int] {
//	        return FromIO[string](func() int {
//	            log.Printf("Error occurred: %s", err)
//	            return 0
//	        })
//	    },
//	)
//	// result will always be Left("database error"), even though f returns Right
func MonadChainFirstLeft[A, EA, EB, B any](ma IOEither[EA, A], f Kleisli[EB, EA, B]) IOEither[EA, A] {
	// fused: eithert.MonadChainFirstLeft builds Fold, Flow2 and Constant1 closures per run;
	// the result of f is ignored, the original value is returned
	return func() Either[EA, A] {
		ea := ma()
		_, e := either.Unwrap(ea)
		if either.IsLeft(ea) {
			f(e)()
		}
		return ea
	}
}

func MonadTapLeft[A, EA, EB, B any](ma IOEither[EA, A], f Kleisli[EB, EA, B]) IOEither[EA, A] {
	return MonadChainFirstLeft(ma, f)
}

// ChainFirstLeft is the curried version of [MonadChainFirstLeft].
// It returns a function that chains a computation on the left (error) side while always preserving the original error.
//
// This is particularly useful for adding error handling side effects (like logging, metrics, or notifications)
// in a functional pipeline. The original error is always returned regardless of what f returns (Left or Right),
// ensuring the error path is preserved.
//
// Parameters:
//   - f: A function that takes an error of type EA and returns an [IOEither] (typically for side effects)
//
// Returns:
//   - An [Operator] that performs the side effect but always returns the original error if input was Left
//
// Example:
//
//	// Create a reusable error logger
//	logError := ChainFirstLeft(func(err string) IOEither[any, int] {
//	    return FromIO[any](func() int {
//	        log.Printf("Error: %s", err)
//	        return 0
//	    })
//	})
//
//	result := F.Pipe1(
//	    Left[int]("validation failed"),
//	    logError, // logs the error
//	)
//	// result is always Left("validation failed"), even though f returns Right
func ChainFirstLeft[A, EA, EB, B any](f Kleisli[EB, EA, B]) Operator[EA, A, A] {
	return func(ma IOEither[EA, A]) IOEither[EA, A] {
		return MonadChainFirstLeft(ma, f)
	}
}

func TapLeft[A, EA, EB, B any](f Kleisli[EB, EA, B]) Operator[EA, A, A] {
	return ChainFirstLeft[A](f)
}

// OrElse recovers from a Left (error) by providing an alternative computation.
// If the IOEither is Right, it returns the value unchanged.
// If the IOEither is Left, it applies the provided function to the error value,
// which returns a new IOEither that replaces the original.
//
// Note: OrElse is identical to [ChainLeft] - both provide the same functionality for error recovery.
//
// This is useful for error recovery, fallback logic, or chaining alternative IO computations.
// The error type can be widened from E1 to E2, allowing transformation of error types.
//
// Example:
//
//	// Recover from specific errors with fallback IO operations
//	recover := ioeither.OrElse(func(err error) ioeither.IOEither[error, int] {
//	    if err.Error() == "not found" {
//	        return ioeither.Right[error](0) // default value
//	    }
//	    return ioeither.Left[int](err) // propagate other errors
//	})
//	result := recover(ioeither.Left[int](errors.New("not found"))) // Right(0)
//	result := recover(ioeither.Right[error](42)) // Right(42) - unchanged
func OrElse[E1, E2, A any](onLeft Kleisli[E2, E1, A]) Kleisli[E2, IOEither[E1, A], A] {
	return ChainLeft(onLeft)
}

// executes a breakpoint trap
func Breakpoint[E, A any]() Operator[E, A, A] {
	return io.Breakpoint[Either[E, A]]()
}
