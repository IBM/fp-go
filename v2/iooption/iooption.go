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

package iooption

import (
	"time"

	ET "github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/parallel"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/option"
)

func Of[A any](r A) IOOption[A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() Option[A] { return option.Some(r) }
}

func Some[A any](r A) IOOption[A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() Option[A] { return option.Some(r) }
}

func None[A any]() IOOption[A] {
	// fused: optiont.None goes through the io.Of dictionary
	return func() Option[A] { return option.None[A]() }
}

func MonadOf[A any](r A) IOOption[A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func() Option[A] { return option.Some(r) }
}

func FromOption[A any](o Option[A]) IOOption[A] {
	return io.Of(o)
}

func ChainOptionK[A, B any](f func(A) Option[B]) Operator[A, B] {
	// fused: optiont.ChainOptionK builds a Fold and a Flow2 closure and an io.Of per run
	return func(ma IOOption[A]) IOOption[B] {
		return func() Option[B] {
			a, ok := option.Unwrap(ma())
			if !ok {
				return option.None[B]()
			}
			return f(a)
		}
	}
}

func MonadChainIOK[A, B any](ma IOOption[A], f io.Kleisli[A, B]) IOOption[B] {
	// fused: fromio.MonadChainIOK composes FromIO with f, one closure per run
	return func() Option[B] {
		a, ok := option.Unwrap(ma())
		if !ok {
			return option.None[B]()
		}
		return option.Some(f(a)())
	}
}

func ChainIOK[A, B any](f io.Kleisli[A, B]) Operator[A, B] {
	return func(ma IOOption[A]) IOOption[B] {
		return MonadChainIOK(ma, f)
	}
}

func FromIO[A any](mr IO[A]) IOOption[A] {
	// fused: optiont.OfF goes through the io.MonadMap dictionary
	return func() Option[A] { return option.Some(mr()) }
}

func MonadMap[A, B any](fa IOOption[A], f func(A) B) IOOption[B] {
	// fused: optiont.MonadMap builds an option.Map closure on top of io.MonadMap
	return func() Option[B] { return option.MonadMap(fa(), f) }
}

func Map[A, B any](f func(A) B) Operator[A, B] {
	return func(fa IOOption[A]) IOOption[B] {
		return MonadMap(fa, f)
	}
}

func MonadChain[A, B any](fa IOOption[A], f Kleisli[A, B]) IOOption[B] {
	// fused: optiont.MonadChain builds a Fold closure and an io.Of per None
	return func() Option[B] {
		a, ok := option.Unwrap(fa())
		if !ok {
			return option.None[B]()
		}
		return f(a)()
	}
}

func Chain[A, B any](f Kleisli[A, B]) Operator[A, B] {
	return func(fa IOOption[A]) IOOption[B] {
		return MonadChain(fa, f)
	}
}

// MonadAp runs mab on the calling goroutine and ma on a new one, like [io.MonadAp].
func MonadAp[B, A any](mab IOOption[func(A) B], ma IOOption[A]) IOOption[B] {
	// fused: optiont.MonadAp maps mab to a curried option.Ap first, one extra closure per run
	return func() Option[B] {
		fab, fa := parallel.Run(mab, ma)
		return option.MonadAp(fab, fa)
	}
}

func Ap[B, A any](ma IOOption[A]) Operator[func(A) B, B] {
	return func(mab IOOption[func(A) B]) IOOption[B] {
		return MonadAp(mab, ma)
	}
}

func ApSeq[B, A any](ma IOOption[A]) Operator[func(A) B, B] {
	// fused: optiont.Ap over io.ApSeq maps mab to a curried option.Ap, one extra closure per run
	return func(mab IOOption[func(A) B]) IOOption[B] {
		return func() Option[B] {
			fab := mab()
			return option.MonadAp(fab, ma())
		}
	}
}

func ApPar[B, A any](ma IOOption[A]) Operator[func(A) B, B] {
	return Ap[B](ma)
}

func Flatten[A any](mma IOOption[IOOption[A]]) IOOption[A] {
	return MonadChain(mma, function.Identity[IOOption[A]])
}

func Optionize0[A any](f func() (A, bool)) Lazy[IOOption[A]] {
	return function.Constant(option.Optionize0(f))
}

func Optionize1[T1, A any](f func(t1 T1) (A, bool)) Kleisli[T1, A] {
	return function.Bind1of1(option.Optionize1(f))
}

func Optionize2[T1, T2, A any](f func(t1 T1, t2 T2) (A, bool)) func(T1, T2) IOOption[A] {
	return function.Bind12of2(option.Optionize2(f))
}

func Optionize3[T1, T2, T3, A any](f func(t1 T1, t2 T2, t3 T3) (A, bool)) func(T1, T2, T3) IOOption[A] {
	return function.Bind123of3(option.Optionize3(f))
}

func Optionize4[T1, T2, T3, T4, A any](f func(t1 T1, t2 T2, t3 T3, t4 T4) (A, bool)) func(T1, T2, T3, T4) IOOption[A] {
	return function.Bind1234of4(option.Optionize4(f))
}

func Memoize[A any](ma IOOption[A]) IOOption[A] {
	return io.Memoize(ma)
}

// Fold convers an [IOOption] into an [IO]
func Fold[A, B any](onNone IO[B], onSome io.Kleisli[A, B]) func(IOOption[A]) IO[B] {
	// fused: optiont.MatchE builds an option.Fold closure on top of io.Chain
	return func(fa IOOption[A]) IO[B] {
		return func() B {
			a, ok := option.Unwrap(fa())
			if !ok {
				return onNone()
			}
			return onSome(a)()
		}
	}
}

// Defer creates an IO by creating a brand new IO via a generator function, each time
func Defer[A any](gen func() IOOption[A]) IOOption[A] {
	return io.Defer(gen)
}

// FromEither converts an [Either] into an [IOOption]
func FromEither[E, A any](e Either[E, A]) IOOption[A] {
	return function.Pipe2(
		e,
		ET.ToOption[E, A],
		FromOption[A],
	)
}

// MonadAlt identifies an associative operation on a type constructor
func MonadAlt[A any](first, second IOOption[A]) IOOption[A] {
	// fused: optiont.MonadAlt builds a Fold, a Flow2 and an io.Of closure per run
	return func() Option[A] {
		if o := first(); option.IsSome(o) {
			return o
		}
		return second()
	}
}

// Alt identifies an associative operation on a type constructor
func Alt[A any](second IOOption[A]) Operator[A, A] {
	return func(first IOOption[A]) IOOption[A] {
		return MonadAlt(first, second)
	}
}

// MonadChainFirst runs the monad returned by the function but returns the result of the original monad
func MonadChainFirst[A, B any](ma IOOption[A], f Kleisli[A, B]) IOOption[A] {
	// fused: chain.MonadChainFirst builds a MonadMap and a constant closure per run
	return func() Option[A] {
		o := ma()
		a, ok := option.Unwrap(o)
		if !ok {
			return o
		}
		if !option.IsSome(f(a)()) {
			return option.None[A]()
		}
		return o
	}
}

// ChainFirst runs the monad returned by the function but returns the result of the original monad
func ChainFirst[A, B any](f Kleisli[A, B]) Operator[A, A] {
	return func(ma IOOption[A]) IOOption[A] {
		return MonadChainFirst(ma, f)
	}
}

// MonadChainFirstIOK runs the monad returned by the function but returns the result of the original monad
func MonadChainFirstIOK[A, B any](first IOOption[A], f io.Kleisli[A, B]) IOOption[A] {
	// fused: fromio.MonadChainFirstIOK builds FromIO, MonadMap and constant closures per run
	return func() Option[A] {
		o := first()
		a, ok := option.Unwrap(o)
		if ok {
			f(a)()
		}
		return o
	}
}

// ChainFirstIOK runs the monad returned by the function but returns the result of the original monad
func ChainFirstIOK[A, B any](f io.Kleisli[A, B]) Operator[A, A] {
	return func(first IOOption[A]) IOOption[A] {
		return MonadChainFirstIOK(first, f)
	}
}

// MonadTapIOK is an alias for [MonadChainFirstIOK]. It executes an IO side
// effect for a Some value and returns the original IOOption unchanged.
func MonadTapIOK[A, B any](first IOOption[A], f io.Kleisli[A, B]) IOOption[A] {
	return MonadChainFirstIOK(first, f)
}

// TapIOK is an alias for [ChainFirstIOK]. It executes an IO side effect for a
// Some value and returns the original IOOption unchanged.
func TapIOK[A, B any](f io.Kleisli[A, B]) Operator[A, A] {
	return ChainFirstIOK(f)
}

// Delay creates an operation that passes in the value after some delay
func Delay[A any](delay time.Duration) Operator[A, A] {
	return io.Delay[Option[A]](delay)
}

// After creates an operation that passes after the given [time.Time]
func After[A any](timestamp time.Time) Operator[A, A] {
	return io.After[Option[A]](timestamp)
}
