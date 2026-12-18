// Copyright (c) 2024 - 2025 IBM Corp.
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

package statereaderioresult

import (
	"context"

	RIORES "github.com/IBM/fp-go/v2/context/readerioresult"
	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/result"
	SRIOE "github.com/IBM/fp-go/v2/statereaderioeither"
)

// cancelCause is the result of a continuation that is not run because ctx is
// done.
//
// The generic derivations of Chain, Ap, Bind, ApS, ChainLeft and ChainFirstLeft
// went through RIORES.MonadChain and RIORES.WithContextK, so every continuation
// m is wrapped in RIORES.WithContext: m is built from the state first, then, if
// ctx is done before m is applied to ctx or before the IO of m runs, the
// continuation yields context.Cause(ctx) instead. The fused bodies spell these
// two checks out inline in their IO (a helper taking m is too expensive to
// inline because of the interface calls, and the reader and IO of m would then
// escape) and call cancelCause once for the cold path, which keeps each IO
// within the inlining budget for closures.
func cancelCause[A any](ctx context.Context) Result[A] {
	return result.Left[A](context.Cause(ctx))
}

// Left creates a StateReaderIOResult that represents a failed computation with the given error.
// The error value is immediately available and does not depend on state or context.
//
// Example:
//
//	result := statereaderioresult.Left[AppState, string](errors.New("validation failed"))
//	// Returns a failed computation that ignores state and context
func Left[S, A any](e error) StateReaderIOResult[S, A] {
	return SRIOE.Left[S, context.Context, A](e)
}

// Right creates a StateReaderIOResult that represents a successful computation with the given value.
// The value is wrapped and the state is passed through unchanged.
//
// Example:
//
//	result := statereaderioresult.Right[AppState](42)
//	// Returns a successful computation containing 42
func Right[S, A any](a A) StateReaderIOResult[S, A] {
	return SRIOE.Right[S, context.Context, error](a)
}

// Of creates a StateReaderIOResult that represents a successful computation with the given value.
// This is the monadic return/pure operation for StateReaderIOResult.
// Equivalent to [Right].
//
// Example:
//
//	result := statereaderioresult.Of[AppState](42)
//	// Returns a successful computation containing 42
func Of[S, A any](a A) StateReaderIOResult[S, A] {
	return Right[S](a)
}

// MonadMap transforms the success value of a StateReaderIOResult using the provided function.
// If the computation fails, the error is propagated unchanged.
// The state is threaded through the computation.
// This is the functor map operation.
//
// Example:
//
//	result := statereaderioresult.MonadMap(
//	    statereaderioresult.Of[AppState](21),
//	    N.Mul(2),
//	) // Result contains 42
func MonadMap[S, A, B any](fa StateReaderIOResult[S, A], f func(A) B) StateReaderIOResult[S, B] {
	return SRIOE.MonadMap(fa, f)
}

// Map is the curried version of [MonadMap].
// Returns a function that transforms a StateReaderIOResult.
//
// Example:
//
//	double := statereaderioresult.Map[AppState](N.Mul(2))
//	result := function.Pipe1(statereaderioresult.Of[AppState](21), double)
func Map[S, A, B any](f func(A) B) Operator[S, A, B] {
	return SRIOE.Map[S, context.Context, error](f)
}

// MonadChain sequences two computations, passing the result of the first to a function
// that produces the second computation. This is the monadic bind operation.
// The state is threaded through both computations.
//
// Example:
//
//	result := statereaderioresult.MonadChain(
//	    statereaderioresult.Of[AppState](5),
//	    func(x int) statereaderioresult.StateReaderIOResult[AppState, string] {
//	        return statereaderioresult.Of[AppState](fmt.Sprintf("value: %d", x))
//	    },
//	)
func MonadChain[S, A, B any](fa StateReaderIOResult[S, A], f Kleisli[S, A, B]) StateReaderIOResult[S, B] {
	// fused: statet.MonadChain over RIORES.MonadChain builds closures per run; unlike
	// SRIOE.MonadChain the continuation keeps the cancellation check of RIORES.WithContextK.
	// Measured: either.MonadChain instead of the field-level branch doubles ns/op of
	// BenchmarkHot_Chain_Exec/Build (6.9 -> 13.7 ns, benchstat p=0.002)
	return func(s S) ReaderIOResult[Pair[S, B]] {
		m := fa(s)
		return func(ctx context.Context) IOResult[Pair[S, B]] {
			ioe := m(ctx)
			return func() Result[Pair[S, B]] {
				ep := ioe()
				p, e := either.Unwrap(ep)
				if either.IsLeft(ep) {
					return result.Left[Pair[S, B]](e)
				}
				next := f(pair.Tail(p))(pair.Head(p))
				// nested checks with one cold call keep this IO within the closure inlining budget
				if ctx.Err() == nil {
					if io := next(ctx); ctx.Err() == nil {
						return io()
					}
				}
				return cancelCause[Pair[S, B]](ctx)
			}
		}
	}
}

// Chain is the curried version of [MonadChain].
// Returns a function that sequences computations.
//
// Example:
//
//	stringify := statereaderioresult.Chain[AppState](func(x int) statereaderioresult.StateReaderIOResult[AppState, string] {
//	    return statereaderioresult.Of[AppState](fmt.Sprintf("%d", x))
//	})
//	result := function.Pipe1(statereaderioresult.Of[AppState](42), stringify)
func Chain[S, A, B any](f Kleisli[S, A, B]) Operator[S, A, B] {
	return func(fa StateReaderIOResult[S, A]) StateReaderIOResult[S, B] {
		return MonadChain(fa, f)
	}
}

// Flatten removes one level of nesting from a StateReaderIOResult that produces
// another StateReaderIOResult. The state produced by the outer computation is
// passed to the inner one; a failure of either computation fails the result.
//
// Type Parameters:
//   - S: The state type
//   - A: The value type of the inner computation
//
// Parameters:
//   - mma: A StateReaderIOResult whose value is itself a StateReaderIOResult
//
// Returns:
//   - StateReaderIOResult[S, A]: The flattened computation
//
// See Also:
//   - Chain: Flatten is Chain with the identity function
//
//go:inline
func Flatten[S, A any](mma StateReaderIOResult[S, StateReaderIOResult[S, A]]) StateReaderIOResult[S, A] {
	return MonadChain(mma, function.Identity[StateReaderIOResult[S, A]])
}

// MonadAp applies a function wrapped in a StateReaderIOResult to a value wrapped in a StateReaderIOResult.
// If either the function or the value fails, the error is propagated.
// The state is threaded through both computations sequentially.
// This is the applicative apply operation.
//
// Example:
//
//	fab := statereaderioresult.Of[AppState](N.Mul(2))
//	fa := statereaderioresult.Of[AppState](21)
//	result := statereaderioresult.MonadAp(fab, fa) // Result contains 42
func MonadAp[B, S, A any](fab StateReaderIOResult[S, func(A) B], fa StateReaderIOResult[S, A]) StateReaderIOResult[S, B] {
	// fused: statet.MonadAp over RIORES.MonadChain builds closures per run; unlike
	// SRIOE.MonadAp running fa keeps the cancellation check of RIORES.WithContextK.
	// Measured: either.MonadChain/MonadMap instead of the field-level branches doubles
	// ns/op of BenchmarkHot_Ap_Exec (10.5 -> 23.2 ns, benchstat p=0.002)
	return func(s S) ReaderIOResult[Pair[S, B]] {
		mab := fab(s)
		return func(ctx context.Context) IOResult[Pair[S, B]] {
			ioab := mab(ctx)
			return func() Result[Pair[S, B]] {
				eab := ioab()
				ab, e := either.Unwrap(eab)
				if either.IsLeft(eab) {
					return result.Left[Pair[S, B]](e)
				}
				next := fa(pair.Head(ab))
				// nested checks with one cold call keep this IO within the closure inlining budget
				if ctx.Err() == nil {
					if io := next(ctx); ctx.Err() == nil {
						ea := io()
						p, e := either.Unwrap(ea)
						if either.IsLeft(ea) {
							return result.Left[Pair[S, B]](e)
						}
						return result.Of(pair.MakePair(pair.Head(p), pair.Tail(ab)(pair.Tail(p))))
					}
				}
				return cancelCause[Pair[S, B]](ctx)
			}
		}
	}
}

// Ap is the curried version of [MonadAp].
// Returns a function that applies a wrapped function to the given wrapped value.
func Ap[B, S, A any](fa StateReaderIOResult[S, A]) Operator[S, func(A) B, B] {
	return func(fab StateReaderIOResult[S, func(A) B]) StateReaderIOResult[S, B] {
		return MonadAp(fab, fa)
	}
}

// FromReaderIOResult lifts a ReaderIOResult into a StateReaderIOResult.
// The state is passed through unchanged.
//
// Example:
//
//	riores := readerioresult.Of(42)
//	result := statereaderioresult.FromReaderIOResult[AppState](riores)
func FromReaderIOResult[S, A any](fa ReaderIOResult[A]) StateReaderIOResult[S, A] {
	return SRIOE.FromReaderIOEither[S](fa)
}

// FromIOResult lifts an IOResult into a StateReaderIOResult.
// The state is passed through unchanged and the context is ignored.
func FromIOResult[S, A any](fa IOResult[A]) StateReaderIOResult[S, A] {
	return SRIOE.FromIOEither[S, context.Context](fa)
}

// FromState lifts a State computation into a StateReaderIOResult.
// The computation cannot fail (uses the error type).
func FromState[S, A any](sa State[S, A]) StateReaderIOResult[S, A] {
	return SRIOE.FromState[context.Context, error](sa)
}

// FromIO lifts an IO computation into a StateReaderIOResult.
// The state is passed through unchanged and the context is ignored.
func FromIO[S, A any](fa IO[A]) StateReaderIOResult[S, A] {
	return SRIOE.FromIO[S, context.Context, error](fa)
}

// FromReader lifts a Reader on context.Context into a StateReaderIOResult.
// The computation cannot fail and the state is passed through unchanged.
func FromReader[S, A any](fa Reader[context.Context, A]) StateReaderIOResult[S, A] {
	return SRIOE.FromReader[S, error](fa)
}

// FromReaderIO lifts a ReaderIO on context.Context into a StateReaderIOResult.
// The computation cannot fail and the state is passed through unchanged.
func FromReaderIO[S, A any](fa RIORES.ReaderIO[A]) StateReaderIOResult[S, A] {
	return SRIOE.FromReaderIO[S, error](fa)
}

// FromReaderResult lifts a ReaderResult on context.Context into a StateReaderIOResult.
// A failed result fails the computation; the state is passed through unchanged.
func FromReaderResult[S, A any](fa RIORES.ReaderResult[A]) StateReaderIOResult[S, A] {
	return SRIOE.FromReaderEither[S](fa)
}

// FromResult lifts a Result into a StateReaderIOResult.
// The state is passed through unchanged and the context is ignored.
//
// Example:
//
//	result := statereaderioresult.FromResult[AppState](result.Of(42))
func FromResult[S, A any](ma Result[A]) StateReaderIOResult[S, A] {
	return SRIOE.FromEither[S, context.Context](ma)
}

// Combinators

// Local runs a computation with a modified context.
// The function f transforms the context before passing it to the computation,
// returning both a new context and a CancelFunc that should be called to release resources.
//
// This is useful for:
//   - Adding values to the context
//   - Setting timeouts or deadlines
//   - Modifying context metadata
//
// The CancelFunc is automatically called after the computation completes to ensure proper cleanup.
//
// Type Parameters:
//   - S: The state type
//   - A: The result type
//   - R: The input environment type that f transforms into context.Context
//
// Parameters:
//   - f: Function to transform the input environment R into context.Context, returning a new context and CancelFunc
//
// Returns:
//   - A Kleisli arrow that takes a StateReaderIOResult[S, A] and returns a StateReaderIOEither[S, R, error, A]
//
// Note: When R is context.Context, the return type simplifies to func(StateReaderIOResult[S, A]) StateReaderIOResult[S, A]
//
// Example:
//
//	// Add a timeout to a specific operation
//	withTimeout := statereaderioresult.Local[AppState, Data, context.Context](
//	    func(ctx context.Context) pair.Pair[context.CancelFunc, context.Context] {
//	        newCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
//	        return pair.MakePair(cancel, newCtx)
//	    },
//	)
//	result := withTimeout(computation)
func Local[S, A, R any](f pair.Kleisli[context.CancelFunc, R, context.Context]) SRIOE.Kleisli[S, R, error, StateReaderIOResult[S, A], A] {
	return func(ma StateReaderIOResult[S, A]) SRIOE.StateReaderIOEither[S, R, error, A] {
		return function.Flow2(ma, RIORES.Local[Pair[S, A]](f))
	}
}

// Asks creates a computation that derives a value from the context.
// The function receives the context and returns a StateReaderIOResult.
//
// Example:
//
//	getDeadline := statereaderioresult.Asks[AppState, string](
//	    func(ctx context.Context) statereaderioresult.StateReaderIOResult[AppState, string] {
//	        if deadline, ok := ctx.Deadline(); ok {
//	            return statereaderioresult.Of[AppState](deadline.String())
//	        }
//	        return statereaderioresult.Left[AppState, string](errors.New("no deadline"))
//	    },
//	)
//
// To read a single context value, prefer [AskValue].
func Asks[S, A any](f func(context.Context) StateReaderIOResult[S, A]) StateReaderIOResult[S, A] {
	return SRIOE.Asks(f)
}

// FromResultK lifts a Result-returning function into a Kleisli arrow for StateReaderIOResult.
//
// Example:
//
//	validate := func(x int) result.Result[int] {
//	    if x > 0 { return result.Of(x) }
//	    return result.Error[int](errors.New("negative"))
//	}
//	kleisli := statereaderioresult.FromResultK[AppState](validate)
func FromResultK[S, A, B any](f func(A) Result[B]) Kleisli[S, A, B] {
	return SRIOE.FromEitherK[S, context.Context](f)
}

// FromIOK lifts an IO-returning function into a Kleisli arrow for StateReaderIOResult.
func FromIOK[S, A, B any](f func(A) IO[B]) Kleisli[S, A, B] {
	return SRIOE.FromIOK[S, context.Context, error](f)
}

// FromIOResultK lifts an IOResult-returning function into a Kleisli arrow for StateReaderIOResult.
func FromIOResultK[S, A, B any](f func(A) IOResult[B]) Kleisli[S, A, B] {
	return SRIOE.FromIOEitherK[S, context.Context](f)
}

// FromReaderIOResultK lifts a ReaderIOResult-returning function into a Kleisli arrow for StateReaderIOResult.
func FromReaderIOResultK[S, A, B any](f func(A) ReaderIOResult[B]) Kleisli[S, A, B] {
	return SRIOE.FromReaderIOEitherK[S](f)
}

// MonadChainReaderIOResultK chains a StateReaderIOResult with a ReaderIOResult-returning function.
func MonadChainReaderIOResultK[S, A, B any](ma StateReaderIOResult[S, A], f func(A) ReaderIOResult[B]) StateReaderIOResult[S, B] {
	return MonadChain(ma, FromReaderIOResultK[S](f))
}

// ChainReaderIOResultK is the curried version of [MonadChainReaderIOResultK].
func ChainReaderIOResultK[S, A, B any](f func(A) ReaderIOResult[B]) Operator[S, A, B] {
	return Chain(FromReaderIOResultK[S](f))
}

// MonadChainIOResultK chains a StateReaderIOResult with an IOResult-returning function.
func MonadChainIOResultK[S, A, B any](ma StateReaderIOResult[S, A], f func(A) IOResult[B]) StateReaderIOResult[S, B] {
	return MonadChain(ma, FromIOResultK[S](f))
}

// ChainIOResultK is the curried version of [MonadChainIOResultK].
func ChainIOResultK[S, A, B any](f func(A) IOResult[B]) Operator[S, A, B] {
	return Chain(FromIOResultK[S](f))
}

// MonadChainResultK chains a StateReaderIOResult with a Result-returning function.
func MonadChainResultK[S, A, B any](ma StateReaderIOResult[S, A], f func(A) Result[B]) StateReaderIOResult[S, B] {
	return MonadChain(ma, FromResultK[S](f))
}

// ChainResultK is the curried version of [MonadChainResultK].
func ChainResultK[S, A, B any](f func(A) Result[B]) Operator[S, A, B] {
	return Chain(FromResultK[S](f))
}

// MonadChainIOK chains a StateReaderIOResult with an IO-returning function.
// The IO cannot fail; the state is passed through unchanged.
func MonadChainIOK[S, A, B any](ma StateReaderIOResult[S, A], f func(A) IO[B]) StateReaderIOResult[S, B] {
	return MonadChain(ma, FromIOK[S](f))
}

// ChainIOK is the curried version of [MonadChainIOK].
func ChainIOK[S, A, B any](f func(A) IO[B]) Operator[S, A, B] {
	return Chain(FromIOK[S](f))
}
