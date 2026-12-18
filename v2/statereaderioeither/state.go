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

package statereaderioeither

import (
	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/readerio"
	"github.com/IBM/fp-go/v2/readerioeither"
)

// Left creates a StateReaderIOEither that represents a failed computation with the given error.
// The error value is immediately available and does not depend on state or context.
//
// Example:
//
//	result := statereaderioeither.Left[AppState, Config, string](errors.New("validation failed"))
//	// Returns a failed computation that ignores state and context
func Left[S, R, A, E any](e E) StateReaderIOEither[S, R, E, A] {
	// fused: the Left is shared by every run, as readerioeither.Left built once
	l := either.Left[Pair[S, A]](e)
	ioe := func() Either[E, Pair[S, A]] { return l }
	rioe := func(R) IOEither[E, Pair[S, A]] { return ioe }
	return func(S) ReaderIOEither[R, E, Pair[S, A]] { return rioe }
}

// Right creates a StateReaderIOEither that represents a successful computation with the given value.
// The value is wrapped and the state is passed through unchanged.
//
// Example:
//
//	result := statereaderioeither.Right[AppState, Config, error](42)
//	// Returns a successful computation containing 42
func Right[S, R, E, A any](a A) StateReaderIOEither[S, R, E, A] {
	// fused: statet.Of goes through Flow2, Bind2nd and readerioeither.Of
	return func(s S) ReaderIOEither[R, E, Pair[S, A]] {
		return func(R) IOEither[E, Pair[S, A]] {
			return func() Either[E, Pair[S, A]] {
				return either.Right[E](pair.MakePair(s, a))
			}
		}
	}
}

// Of creates a StateReaderIOEither that represents a successful computation with the given value.
// This is the monadic return/pure operation for StateReaderIOEither.
// Equivalent to [Right].
//
// Example:
//
//	result := statereaderioeither.Of[AppState, Config, error](42)
//	// Returns a successful computation containing 42
func Of[S, R, E, A any](a A) StateReaderIOEither[S, R, E, A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func(s S) ReaderIOEither[R, E, Pair[S, A]] {
		return func(R) IOEither[E, Pair[S, A]] {
			return func() Either[E, Pair[S, A]] {
				return either.Right[E](pair.MakePair(s, a))
			}
		}
	}
}

// MonadMap transforms the success value of a StateReaderIOEither using the provided function.
// If the computation fails, the error is propagated unchanged.
// The state is threaded through the computation.
// This is the functor map operation.
//
// Example:
//
//	result := statereaderioeither.MonadMap(
//	    statereaderioeither.Of[AppState, Config, error](21),
//	    N.Mul(2),
//	) // Result contains 42
func MonadMap[S, R, E, A, B any](fa StateReaderIOEither[S, R, E, A], f func(A) B) StateReaderIOEither[S, R, E, B] {
	// fused: statet.MonadMap goes through readerioeither.MonadMap and pair.Map closures
	return func(s S) ReaderIOEither[R, E, Pair[S, B]] {
		m := fa(s)
		return func(r R) IOEither[E, Pair[S, B]] {
			ioe := m(r)
			return func() Either[E, Pair[S, B]] {
				return either.MonadMap(ioe(), func(p Pair[S, A]) Pair[S, B] {
					return pair.MakePair(pair.Head(p), f(pair.Tail(p)))
				})
			}
		}
	}
}

// Map is the curried version of [MonadMap].
// Returns a function that transforms a StateReaderIOEither.
//
// Example:
//
//	double := statereaderioeither.Map[AppState, Config, error](N.Mul(2))
//	result := function.Pipe1(statereaderioeither.Of[AppState, Config, error](21), double)
func Map[S, R, E, A, B any](f func(A) B) Operator[S, R, E, A, B] {
	return func(fa StateReaderIOEither[S, R, E, A]) StateReaderIOEither[S, R, E, B] {
		return MonadMap(fa, f)
	}
}

// MonadChain sequences two computations, passing the result of the first to a function
// that produces the second computation. This is the monadic bind operation.
// The state is threaded through both computations.
//
// Example:
//
//	result := statereaderioeither.MonadChain(
//	    statereaderioeither.Of[AppState, Config, error](5),
//	    func(x int) statereaderioeither.StateReaderIOEither[AppState, Config, error, string] {
//	        return statereaderioeither.Of[AppState, Config, error](fmt.Sprintf("value: %d", x))
//	    },
//	)
func MonadChain[S, R, E, A, B any](fa StateReaderIOEither[S, R, E, A], f Kleisli[S, R, E, A, B]) StateReaderIOEither[S, R, E, B] {
	// fused: statet.MonadChain goes through readerioeither.MonadChain and a continuation closure
	return func(s S) ReaderIOEither[R, E, Pair[S, B]] {
		m := fa(s)
		return func(r R) IOEither[E, Pair[S, B]] {
			ioe := m(r)
			return func() Either[E, Pair[S, B]] {
				return either.MonadChain(ioe(), func(p Pair[S, A]) Either[E, Pair[S, B]] {
					return f(pair.Tail(p))(pair.Head(p))(r)()
				})
			}
		}
	}
}

// Chain is the curried version of [MonadChain].
// Returns a function that sequences computations.
//
// Example:
//
//	stringify := statereaderioeither.Chain(func(x int) statereaderioeither.StateReaderIOEither[AppState, Config, error, string] {
//	    return statereaderioeither.Of[AppState, Config, error](fmt.Sprintf("%d", x))
//	})
//	result := function.Pipe1(statereaderioeither.Of[AppState, Config, error](42), stringify)
func Chain[S, R, E, A, B any](f Kleisli[S, R, E, A, B]) Operator[S, R, E, A, B] {
	return func(fa StateReaderIOEither[S, R, E, A]) StateReaderIOEither[S, R, E, B] {
		return MonadChain(fa, f)
	}
}

// Flatten removes one level of nesting from a StateReaderIOEither that produces
// another StateReaderIOEither. The state produced by the outer computation is
// passed to the inner one; a failure of either computation fails the result.
//
// Type Parameters:
//   - S: The state type
//   - R: The context type
//   - E: The error type
//   - A: The value type of the inner computation
//
// Parameters:
//   - mma: A StateReaderIOEither whose value is itself a StateReaderIOEither
//
// Returns:
//   - StateReaderIOEither[S, R, E, A]: The flattened computation
//
// See Also:
//   - Chain: Flatten is Chain with the identity function
//
//go:inline
func Flatten[S, R, E, A any](mma StateReaderIOEither[S, R, E, StateReaderIOEither[S, R, E, A]]) StateReaderIOEither[S, R, E, A] {
	return MonadChain(mma, function.Identity[StateReaderIOEither[S, R, E, A]])
}

// MonadAp applies a function wrapped in a StateReaderIOEither to a value wrapped in a StateReaderIOEither.
// If either the function or the value fails, the error is propagated.
// The state is threaded through both computations sequentially.
// This is the applicative apply operation.
//
// Example:
//
//	fab := statereaderioeither.Of[AppState, Config, error](N.Mul(2))
//	fa := statereaderioeither.Of[AppState, Config, error](21)
//	result := statereaderioeither.MonadAp(fab, fa) // Result contains 42
func MonadAp[B, S, R, E, A any](fab StateReaderIOEither[S, R, E, func(A) B], fa StateReaderIOEither[S, R, E, A]) StateReaderIOEither[S, R, E, B] {
	// fused: statet.MonadAp builds a readerioeither.MonadMap and a pair.Map closure per run;
	// same order: fab runs on s, fa runs on the state produced by fab, both with r
	return func(s S) ReaderIOEither[R, E, Pair[S, B]] {
		mab := fab(s)
		return func(r R) IOEither[E, Pair[S, B]] {
			ioab := mab(r)
			return func() Either[E, Pair[S, B]] {
				eab := ioab()
				ab, e := either.Unwrap(eab)
				if either.IsLeft(eab) {
					return either.Left[Pair[S, B]](e)
				}
				ea := fa(pair.Head(ab))(r)()
				p, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[Pair[S, B]](e)
				}
				return either.Right[E](pair.MakePair(pair.Head(p), pair.Tail(ab)(pair.Tail(p))))
			}
		}
	}
}

// Ap is the curried version of [MonadAp].
// Returns a function that applies a wrapped function to the given wrapped value.
func Ap[B, S, R, E, A any](fa StateReaderIOEither[S, R, E, A]) Operator[S, R, E, func(A) B, B] {
	return func(fab StateReaderIOEither[S, R, E, func(A) B]) StateReaderIOEither[S, R, E, B] {
		return MonadAp(fab, fa)
	}
}

// FromReaderIOEither lifts a ReaderIOEither into a StateReaderIOEither.
// The state is passed through unchanged.
//
// Example:
//
//	rioe := readerioeither.Of[Config, error](42)
//	result := statereaderioeither.FromReaderIOEither[AppState](rioe)
func FromReaderIOEither[S, R, E, A any](fa ReaderIOEither[R, E, A]) StateReaderIOEither[S, R, E, A] {
	// fused: statet.FromF builds a readerioeither.MonadMap and a Bind1st closure per run
	return func(s S) ReaderIOEither[R, E, Pair[S, A]] {
		return func(r R) IOEither[E, Pair[S, A]] {
			ioe := fa(r)
			return func() Either[E, Pair[S, A]] {
				return withState(s, ioe())
			}
		}
	}
}

// FromReaderEither lifts a ReaderEither into a StateReaderIOEither.
// The state is passed through unchanged.
func FromReaderEither[S, R, E, A any](fa ReaderEither[R, E, A]) StateReaderIOEither[S, R, E, A] {
	// fused: FromReaderIOEither of readerioeither.FromReaderEither adds a Flow2 and a map per run;
	// fa runs when r is applied, as before
	return func(s S) ReaderIOEither[R, E, Pair[S, A]] {
		return func(r R) IOEither[E, Pair[S, A]] {
			ea := fa(r)
			return func() Either[E, Pair[S, A]] {
				return withState(s, ea)
			}
		}
	}
}

// FromIOEither lifts an IOEither into a StateReaderIOEither.
// The state is passed through unchanged and the context is ignored.
func FromIOEither[S, R, E, A any](fa IOEither[E, A]) StateReaderIOEither[S, R, E, A] {
	// fused: FromReaderIOEither of readerioeither.FromIOEither adds a map closure per run
	return func(s S) ReaderIOEither[R, E, Pair[S, A]] {
		return func(R) IOEither[E, Pair[S, A]] {
			return func() Either[E, Pair[S, A]] {
				return withState(s, fa())
			}
		}
	}
}

// FromState lifts a State computation into a StateReaderIOEither.
// The computation cannot fail (uses the error type parameter).
func FromState[R, E, S, A any](sa State[S, A]) StateReaderIOEither[S, R, E, A] {
	// fused: statet.FromState composes sa with readerioeither.Of; sa runs when s is applied, as before
	return func(s S) ReaderIOEither[R, E, Pair[S, A]] {
		ep := either.Right[E](sa(s))
		return func(R) IOEither[E, Pair[S, A]] {
			return func() Either[E, Pair[S, A]] {
				return ep
			}
		}
	}
}

// FromIO lifts an IO computation into a StateReaderIOEither.
// The state is passed through unchanged and the context is ignored.
func FromIO[S, R, E, A any](fa IO[A]) StateReaderIOEither[S, R, E, A] {
	// fused: FromReaderIOEither of readerioeither.FromIO adds a map closure per run
	return func(s S) ReaderIOEither[R, E, Pair[S, A]] {
		return func(R) IOEither[E, Pair[S, A]] {
			return func() Either[E, Pair[S, A]] {
				return either.Right[E](pair.MakePair(s, fa()))
			}
		}
	}
}

// FromReader lifts a Reader into a StateReaderIOEither.
// The state is passed through unchanged.
func FromReader[S, E, R, A any](fa Reader[R, A]) StateReaderIOEither[S, R, E, A] {
	// fused: FromReaderIOEither of readerioeither.FromReader adds a Flow2 and a map per run;
	// fa runs when r is applied, as before
	return func(s S) ReaderIOEither[R, E, Pair[S, A]] {
		return func(r R) IOEither[E, Pair[S, A]] {
			a := fa(r)
			return func() Either[E, Pair[S, A]] {
				return either.Right[E](pair.MakePair(s, a))
			}
		}
	}
}

// FromReaderIO lifts a ReaderIO into a StateReaderIOEither.
// The computation cannot fail and the state is passed through unchanged.
func FromReaderIO[S, E, R, A any](fa readerio.ReaderIO[R, A]) StateReaderIOEither[S, R, E, A] {
	// fused: FromReaderIOEither of readerioeither.FromReaderIO adds two map closures per run;
	// fa is applied to r when r is applied, its IO runs with the result, as before
	return func(s S) ReaderIOEither[R, E, Pair[S, A]] {
		return func(r R) IOEither[E, Pair[S, A]] {
			ioa := fa(r)
			return func() Either[E, Pair[S, A]] {
				return either.Right[E](pair.MakePair(s, ioa()))
			}
		}
	}
}

// FromEither lifts an Either into a StateReaderIOEither.
// The state is passed through unchanged and the context is ignored.
//
// Example:
//
//	result := statereaderioeither.FromEither[AppState, Config](either.Right[error](42))
func FromEither[S, R, E, A any](ma Either[E, A]) StateReaderIOEither[S, R, E, A] {
	// fused: MonadFold into Left or Right is too large to inline, so its closures escape
	return func(s S) ReaderIOEither[R, E, Pair[S, A]] {
		return func(R) IOEither[E, Pair[S, A]] {
			return func() Either[E, Pair[S, A]] {
				return withState(s, ma)
			}
		}
	}
}

// withState pairs the value of a successful Either with the state s.
func withState[S, E, A any](s S, ea Either[E, A]) Either[E, Pair[S, A]] {
	a, e := either.Unwrap(ea)
	if either.IsLeft(ea) {
		return either.Left[Pair[S, A]](e)
	}
	return either.Right[E](pair.MakePair(s, a))
}

// Combinators

// Local runs a computation with a modified context.
// The function f transforms the context before passing it to the computation.
//
// Example:
//
//	// Modify config before running computation
//	withTimeout := statereaderioeither.Local[AppState, error, int](
//	    func(cfg Config) Config { return Config{...cfg, Timeout: 60} }
//	)
//	result := withTimeout(computation)
func Local[S, E, A, B, R1, R2 any](f func(R2) R1) func(StateReaderIOEither[S, R1, E, A]) StateReaderIOEither[S, R2, E, A] {
	// fused: Flow2 with readerioeither.Local builds two closures per run;
	// ma is applied to s when s is applied, f to r2 when r2 is applied, as before
	return func(ma StateReaderIOEither[S, R1, E, A]) StateReaderIOEither[S, R2, E, A] {
		return func(s S) ReaderIOEither[R2, E, Pair[S, A]] {
			m := ma(s)
			return func(r2 R2) IOEither[E, Pair[S, A]] {
				return m(f(r2))
			}
		}
	}
}

// Asks creates a computation that derives a value from the context.
// The function receives the context and returns a StateReaderIOEither.
//
// Example:
//
//	getTimeout := statereaderioeither.Asks[AppState, Config, error, int](
//	    func(cfg Config) statereaderioeither.StateReaderIOEither[AppState, Config, error, int] {
//	        return statereaderioeither.Of[AppState, Config, error](cfg.Timeout)
//	    },
//	)
func Asks[
	S, R, E, A any,
](f func(R) StateReaderIOEither[S, R, E, A]) StateReaderIOEither[S, R, E, A] {
	// direct closures: Flow2(Flip(f), reader.Flatten) allocates two closures per run
	return func(s S) ReaderIOEither[R, E, Pair[S, A]] {
		return func(r R) IOEither[E, Pair[S, A]] {
			return f(r)(s)(r)
		}
	}
}

// FromEitherK lifts an Either-returning function into a Kleisli arrow for StateReaderIOEither.
//
// Example:
//
//	validate := func(x int) either.Either[error, int] {
//	    if x > 0 { return either.Right[error](x) }
//	    return either.Left[int](errors.New("negative"))
//	}
//	kleisli := statereaderioeither.FromEitherK[AppState, Config](validate)
func FromEitherK[S, R, E, A, B any](f either.Kleisli[E, A, B]) Kleisli[S, R, E, A, B] {
	return function.Flow2(
		f,
		FromEither[S, R, E, B],
	)
}

// FromIOK lifts an IO-returning function into a Kleisli arrow for StateReaderIOEither.
func FromIOK[S, R, E, A, B any](f func(A) IO[B]) Kleisli[S, R, E, A, B] {
	return function.Flow2(
		f,
		FromIO[S, R, E, B],
	)
}

// FromIOEitherK lifts an IOEither-returning function into a Kleisli arrow for StateReaderIOEither.
func FromIOEitherK[
	S, R, E, A, B any,
](f ioeither.Kleisli[E, A, B]) Kleisli[S, R, E, A, B] {
	return function.Flow2(
		f,
		FromIOEither[S, R, E, B],
	)
}

// FromReaderIOEitherK lifts a ReaderIOEither-returning function into a Kleisli arrow for StateReaderIOEither.
func FromReaderIOEitherK[S, R, E, A, B any](f readerioeither.Kleisli[R, E, A, B]) Kleisli[S, R, E, A, B] {
	return function.Flow2(
		f,
		FromReaderIOEither[S, R, E, B],
	)
}

// MonadChainReaderIOEitherK chains a StateReaderIOEither with a ReaderIOEither-returning function.
func MonadChainReaderIOEitherK[S, R, E, A, B any](ma StateReaderIOEither[S, R, E, A], f readerioeither.Kleisli[R, E, A, B]) StateReaderIOEither[S, R, E, B] {
	// fused: MonadChain with FromReaderIOEitherK lifts the result of f per run
	return func(s S) ReaderIOEither[R, E, Pair[S, B]] {
		m := ma(s)
		return func(r R) IOEither[E, Pair[S, B]] {
			ioe := m(r)
			return func() Either[E, Pair[S, B]] {
				ep := ioe()
				p, e := either.Unwrap(ep)
				if either.IsLeft(ep) {
					return either.Left[Pair[S, B]](e)
				}
				return withState(pair.Head(p), f(pair.Tail(p))(r)())
			}
		}
	}
}

// ChainReaderIOEitherK is the curried version of [MonadChainReaderIOEitherK].
func ChainReaderIOEitherK[S, R, E, A, B any](f readerioeither.Kleisli[R, E, A, B]) Operator[S, R, E, A, B] {
	return func(ma StateReaderIOEither[S, R, E, A]) StateReaderIOEither[S, R, E, B] {
		return MonadChainReaderIOEitherK(ma, f)
	}
}

// MonadChainIOEitherK chains a StateReaderIOEither with an IOEither-returning function.
func MonadChainIOEitherK[S, R, E, A, B any](ma StateReaderIOEither[S, R, E, A], f ioeither.Kleisli[E, A, B]) StateReaderIOEither[S, R, E, B] {
	// fused: MonadChain with FromIOEitherK lifts the result of f per run
	return func(s S) ReaderIOEither[R, E, Pair[S, B]] {
		m := ma(s)
		return func(r R) IOEither[E, Pair[S, B]] {
			ioe := m(r)
			return func() Either[E, Pair[S, B]] {
				ep := ioe()
				p, e := either.Unwrap(ep)
				if either.IsLeft(ep) {
					return either.Left[Pair[S, B]](e)
				}
				return withState(pair.Head(p), f(pair.Tail(p))())
			}
		}
	}
}

// ChainIOEitherK is the curried version of [MonadChainIOEitherK].
func ChainIOEitherK[S, R, E, A, B any](f ioeither.Kleisli[E, A, B]) Operator[S, R, E, A, B] {
	return func(ma StateReaderIOEither[S, R, E, A]) StateReaderIOEither[S, R, E, B] {
		return MonadChainIOEitherK(ma, f)
	}
}

// MonadChainIOK chains a StateReaderIOEither with an IO-returning function.
// The IO cannot fail; the state is passed through unchanged.
func MonadChainIOK[S, R, E, A, B any](ma StateReaderIOEither[S, R, E, A], f func(A) IO[B]) StateReaderIOEither[S, R, E, B] {
	// fused: MonadChain with FromIOK lifts the result of f per run
	return func(s S) ReaderIOEither[R, E, Pair[S, B]] {
		m := ma(s)
		return func(r R) IOEither[E, Pair[S, B]] {
			ioe := m(r)
			return func() Either[E, Pair[S, B]] {
				ep := ioe()
				p, e := either.Unwrap(ep)
				if either.IsLeft(ep) {
					return either.Left[Pair[S, B]](e)
				}
				return either.Right[E](pair.MakePair(pair.Head(p), f(pair.Tail(p))()))
			}
		}
	}
}

// ChainIOK is the curried version of [MonadChainIOK].
func ChainIOK[S, R, E, A, B any](f func(A) IO[B]) Operator[S, R, E, A, B] {
	return func(ma StateReaderIOEither[S, R, E, A]) StateReaderIOEither[S, R, E, B] {
		return MonadChainIOK(ma, f)
	}
}

// MonadChainEitherK chains a StateReaderIOEither with an Either-returning function.
func MonadChainEitherK[S, R, E, A, B any](ma StateReaderIOEither[S, R, E, A], f either.Kleisli[E, A, B]) StateReaderIOEither[S, R, E, B] {
	// fused: MonadChain with FromEitherK lifts the result of f per run
	return func(s S) ReaderIOEither[R, E, Pair[S, B]] {
		m := ma(s)
		return func(r R) IOEither[E, Pair[S, B]] {
			ioe := m(r)
			return func() Either[E, Pair[S, B]] {
				ep := ioe()
				p, e := either.Unwrap(ep)
				if either.IsLeft(ep) {
					return either.Left[Pair[S, B]](e)
				}
				return withState(pair.Head(p), f(pair.Tail(p)))
			}
		}
	}
}

// ChainEitherK is the curried version of [MonadChainEitherK].
func ChainEitherK[S, R, E, A, B any](f either.Kleisli[E, A, B]) Operator[S, R, E, A, B] {
	return func(ma StateReaderIOEither[S, R, E, A]) StateReaderIOEither[S, R, E, B] {
		return MonadChainEitherK(ma, f)
	}
}
