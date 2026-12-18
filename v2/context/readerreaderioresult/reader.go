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

package readerreaderioresult

import (
	"context"
	"time"

	RIOE "github.com/IBM/fp-go/v2/context/readerioresult"
	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/ioresult"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	RE "github.com/IBM/fp-go/v2/readereither"
	"github.com/IBM/fp-go/v2/readerio"
	"github.com/IBM/fp-go/v2/readeroption"
	RRIOE "github.com/IBM/fp-go/v2/readerreaderioeither"
	"github.com/IBM/fp-go/v2/result"
)

// FromReaderOption converts a ReaderOption to a ReaderReaderIOResult.
// If the option is None, it uses the provided onNone function to generate an error.
//
//go:inline
func FromReaderOption[R, A any](onNone Lazy[error]) Kleisli[R, ReaderOption[R, A], A] {
	return RRIOE.FromReaderOption[R, context.Context, A](onNone)
}

// FromReaderIOResult lifts a ReaderIOResult into a ReaderReaderIOResult.
// This adds an additional reader layer to the computation.
//
//go:inline
func FromReaderIOResult[R, A any](ma ReaderIOResult[R, A]) ReaderReaderIOResult[R, A] {
	return RRIOE.FromReaderIOEither[context.Context](ma)
}

// FromReaderIO lifts a ReaderIO into a ReaderReaderIOResult.
// The IO computation is wrapped in a Right (success) value.
//
//go:inline
func FromReaderIO[R, A any](ma ReaderIO[R, A]) ReaderReaderIOResult[R, A] {
	return RRIOE.FromReaderIO[context.Context, error](ma)
}

// RightReaderIO lifts a ReaderIO into a ReaderReaderIOResult as a Right (success) value.
// Alias for FromReaderIO.
//
//go:inline
func RightReaderIO[R, A any](ma ReaderIO[R, A]) ReaderReaderIOResult[R, A] {
	return RRIOE.RightReaderIO[context.Context, error](ma)
}

// LeftReaderIO lifts a ReaderIO that produces an error into a ReaderReaderIOResult as a Left (failure) value.
//
//go:inline
func LeftReaderIO[A, R any](me ReaderIO[R, error]) ReaderReaderIOResult[R, A] {
	return RRIOE.LeftReaderIO[context.Context, A](me)
}

// MonadMap applies a function to the value inside a ReaderReaderIOResult (Functor operation).
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadMap[R, A, B any](fa ReaderReaderIOResult[R, A], f func(A) B) ReaderReaderIOResult[R, B] {
	return RRIOE.MonadMap(fa, f)
}

// Map applies a function to the value inside a ReaderReaderIOResult (Functor operation).
// This is the curried version that returns an operator.
//
//go:inline
func Map[R, A, B any](f func(A) B) Operator[R, A, B] {
	return RRIOE.Map[R, context.Context, error](f)
}

// MonadMapTo replaces the value inside a ReaderReaderIOResult with a constant value.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadMapTo[R, A, B any](fa ReaderReaderIOResult[R, A], b B) ReaderReaderIOResult[R, B] {
	return RRIOE.MonadMapTo(fa, b)
}

// MapTo replaces the value inside a ReaderReaderIOResult with a constant value.
// This is the curried version that returns an operator.
//
//go:inline
func MapTo[R, A, B any](b B) Operator[R, A, B] {
	return RRIOE.MapTo[R, context.Context, error, A](b)
}

// cancelled is the result of a step that is skipped because ctx has been
// cancelled, as in context/readerioresult.WithContext. The fused steps below
// check ctx.Err() before a step is applied to ctx and again before its IO
// runs, and call this cold path only when it is set; the step itself is
// called in the fused body so that its closures do not escape.
func cancelled[A any](ctx context.Context) Result[A] {
	return either.Left[A](context.Cause(ctx))
}

// MonadChain sequences two computations, where the second depends on the result of the first (Monad operation).
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChain[R, A, B any](fa ReaderReaderIOResult[R, A], f Kleisli[R, A, B]) ReaderReaderIOResult[R, B] {
	// fused: readert.MonadChain over RIOE.MonadChain builds a Kleisli closure per environment and
	// the RIOE.WithContextK closures per run; like there, f(a)(r) is built when the IO runs and
	// ctx is checked before it is applied and before its IO runs
	return func(r R) ReaderIOResult[context.Context, B] {
		rioa := fa(r)
		return func(ctx context.Context) IOResult[B] {
			ioa := rioa(ctx)
			return func() Result[B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				riob := f(a)(r)
				if ctx.Err() != nil {
					return cancelled[B](ctx)
				}
				iob := riob(ctx)
				if ctx.Err() != nil {
					return cancelled[B](ctx)
				}
				return iob()
			}
		}
	}
}

// MonadChainFirst sequences two computations but returns the result of the first.
// Useful for performing side effects while preserving the original value.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainFirst[R, A, B any](fa ReaderReaderIOResult[R, A], f Kleisli[R, A, B]) ReaderReaderIOResult[R, A] {
	// fused: chain.MonadChainFirst over MonadChain and MonadMap builds a Map and a constant
	// closure per run; the cancellation checks of MonadChain stay, the Left of f(a) wins
	return func(r R) ReaderIOResult[context.Context, A] {
		rioa := fa(r)
		return func(ctx context.Context) IOResult[A] {
			ioa := rioa(ctx)
			return func() Result[A] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[A](e)
				}
				riob := f(a)(r)
				if ctx.Err() != nil {
					return cancelled[A](ctx)
				}
				iob := riob(ctx)
				if ctx.Err() != nil {
					return cancelled[A](ctx)
				}
				eb := iob()
				if either.IsLeft(eb) {
					_, e = either.Unwrap(eb)
					return either.Left[A](e)
				}
				return ea
			}
		}
	}
}

// withCause returns eb, or context.Cause(ctx) if ctx has been cancelled. It is the
// cancellation check that MonadChain applies to a step, for steps lifted from a value
// that is already computed.
func withCause[B any](ctx context.Context, eb Result[B]) Result[B] {
	if ctx.Err() != nil {
		return cancelled[B](ctx)
	}
	return eb
}

// MonadTap is an alias for MonadChainFirst.
// Executes a side effect while preserving the original value.
//
//go:inline
func MonadTap[R, A, B any](fa ReaderReaderIOResult[R, A], f Kleisli[R, A, B]) ReaderReaderIOResult[R, A] {
	return MonadChainFirst(fa, f)
}

// MonadChainEitherK chains a computation that returns an Either.
// The Either is automatically lifted into ReaderReaderIOResult.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainEitherK[R, A, B any](ma ReaderReaderIOResult[R, A], f either.Kleisli[error, A, B]) ReaderReaderIOResult[R, B] {
	// fused: fromeither.MonadChainEitherK lifts every result through FromEither and MonadChain,
	// several closures per run; like there, ctx is checked after f(a)
	return func(r R) ReaderIOResult[context.Context, B] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[B] {
			ioa := rioa(ctx)
			return func() Result[B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				return withCause(ctx, f(a))
			}
		}
	}
}

// ChainEitherK chains a computation that returns an Either.
// The Either is automatically lifted into ReaderReaderIOResult.
// This is the curried version that returns an operator.
//
//go:inline
func ChainEitherK[R, A, B any](f either.Kleisli[error, A, B]) Operator[R, A, B] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, B] {
		return MonadChainEitherK(ma, f)
	}
}

// ChainResultK chains a computation that returns a Result.
// The Result is automatically lifted into ReaderReaderIOResult.
// This is the curried version that returns an operator.
//
//go:inline
func ChainResultK[R, A, B any](f result.Kleisli[A, B]) Operator[R, A, B] {
	return ChainEitherK[R](f)
}

// MonadChainResultK is an alias for MonadChainEitherK with more explicit naming.
//
//go:inline
func MonadChainResultK[R, A, B any](ma ReaderReaderIOResult[R, A], f result.Kleisli[A, B]) ReaderReaderIOResult[R, B] {
	return MonadChainEitherK(ma, f)
}

// MonadChainFirstEitherK chains a computation that returns an Either but preserves the original value.
// Useful for validation or side effects that may fail.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainFirstEitherK[R, A, B any](ma ReaderReaderIOResult[R, A], f either.Kleisli[error, A, B]) ReaderReaderIOResult[R, A] {
	// fused: fromeither.MonadChainFirstEitherK lifts through FromEither and maps back, several
	// closures per run; like there, ctx is checked after f(a) and the Left of f(a) wins
	return func(r R) ReaderIOResult[context.Context, A] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[A] {
			ioa := rioa(ctx)
			return func() Result[A] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[A](e)
				}
				eb := withCause(ctx, f(a))
				if either.IsLeft(eb) {
					_, e = either.Unwrap(eb)
					return either.Left[A](e)
				}
				return ea
			}
		}
	}
}

// MonadTapEitherK is an alias for MonadChainFirstEitherK.
// Executes an Either-returning side effect while preserving the original value.
//
//go:inline
func MonadTapEitherK[R, A, B any](ma ReaderReaderIOResult[R, A], f either.Kleisli[error, A, B]) ReaderReaderIOResult[R, A] {
	return MonadChainFirstEitherK(ma, f)
}

// ChainFirstEitherK chains a computation that returns an Either but preserves the original value.
// This is the curried version that returns an operator.
//
//go:inline
func ChainFirstEitherK[R, A, B any](f either.Kleisli[error, A, B]) Operator[R, A, A] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, A] {
		return MonadChainFirstEitherK(ma, f)
	}
}

// TapEitherK is an alias for ChainFirstEitherK.
// Executes an Either-returning side effect while preserving the original value.
//
//go:inline
func TapEitherK[R, A, B any](f either.Kleisli[error, A, B]) Operator[R, A, A] {
	return ChainFirstEitherK[R](f)
}

// MonadChainFirstResultK is an alias for MonadChainFirstEitherK with more explicit naming.
//
//go:inline
func MonadChainFirstResultK[R, A, B any](ma ReaderReaderIOResult[R, A], f result.Kleisli[A, B]) ReaderReaderIOResult[R, A] {
	return MonadChainFirstEitherK(ma, f)
}

// ChainFirstResultK is an alias for ChainFirstEitherK with more explicit naming.
//
//go:inline
func ChainFirstResultK[R, A, B any](f result.Kleisli[A, B]) Operator[R, A, A] {
	return ChainFirstEitherK[R](f)
}

// MonadTapResultK is an alias for MonadTapEitherK with more explicit naming.
//
//go:inline
func MonadTapResultK[R, A, B any](ma ReaderReaderIOResult[R, A], f result.Kleisli[A, B]) ReaderReaderIOResult[R, A] {
	return MonadTapEitherK(ma, f)
}

// TapResultK is an alias for TapEitherK with more explicit naming.
//
//go:inline
func TapResultK[R, A, B any](f result.Kleisli[A, B]) Operator[R, A, A] {
	return TapEitherK[R](f)
}

// MonadChainReaderK chains a computation that returns a Reader.
// The Reader is automatically lifted into ReaderReaderIOResult.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainReaderK[R, A, B any](ma ReaderReaderIOResult[R, A], f reader.Kleisli[R, A, B]) ReaderReaderIOResult[R, B] {
	// fused: fromreader.MonadChainReaderK lifts every result through FromReader and MonadChain,
	// several closures per run; like there, f(a)(r) runs when the IO runs, then ctx is checked
	return func(r R) ReaderIOResult[context.Context, B] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[B] {
			ioa := rioa(ctx)
			return func() Result[B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				return withCause(ctx, either.Right[error](f(a)(r)))
			}
		}
	}
}

// ChainReaderK chains a computation that returns a Reader.
// The Reader is automatically lifted into ReaderReaderIOResult.
// This is the curried version that returns an operator.
//
//go:inline
func ChainReaderK[R, A, B any](f reader.Kleisli[R, A, B]) Operator[R, A, B] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, B] {
		return MonadChainReaderK(ma, f)
	}
}

// MonadChainFirstReaderK chains a computation that returns a Reader but preserves the original value.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainFirstReaderK[R, A, B any](ma ReaderReaderIOResult[R, A], f reader.Kleisli[R, A, B]) ReaderReaderIOResult[R, A] {
	// fused: fromreader.MonadChainFirstReaderK lifts through FromReader and MonadChainFirst,
	// several closures per run; like there, f(a)(r) runs when the IO runs, then ctx is checked
	return func(r R) ReaderIOResult[context.Context, A] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[A] {
			ioa := rioa(ctx)
			return func() Result[A] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[A](e)
				}
				f(a)(r)
				return withCause(ctx, ea)
			}
		}
	}
}

// MonadTapReaderK is an alias for MonadChainFirstReaderK.
// Executes a Reader-returning side effect while preserving the original value.
//
//go:inline
func MonadTapReaderK[R, A, B any](ma ReaderReaderIOResult[R, A], f reader.Kleisli[R, A, B]) ReaderReaderIOResult[R, A] {
	return MonadChainFirstReaderK(ma, f)
}

// ChainFirstReaderK chains a computation that returns a Reader but preserves the original value.
// This is the curried version that returns an operator.
//
//go:inline
func ChainFirstReaderK[R, A, B any](f reader.Kleisli[R, A, B]) Operator[R, A, A] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, A] {
		return MonadChainFirstReaderK(ma, f)
	}
}

// TapReaderK is an alias for ChainFirstReaderK.
// Executes a Reader-returning side effect while preserving the original value.
//
//go:inline
func TapReaderK[R, A, B any](f reader.Kleisli[R, A, B]) Operator[R, A, A] {
	return ChainFirstReaderK(f)
}

// MonadChainReaderIOK chains a computation that returns a ReaderIO.
// The ReaderIO is automatically lifted into ReaderReaderIOResult.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainReaderIOK[R, A, B any](ma ReaderReaderIOResult[R, A], f readerio.Kleisli[R, A, B]) ReaderReaderIOResult[R, B] {
	// fused: fromreader.MonadChainReaderK lifts every result through FromReaderIO and MonadChain,
	// several closures per run; like there, f(a)(r) is applied when the IO runs, and ctx is
	// checked before its IO runs
	return func(r R) ReaderIOResult[context.Context, B] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[B] {
			ioa := rioa(ctx)
			return func() Result[B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				iob := f(a)(r)
				if ctx.Err() != nil {
					return cancelled[B](ctx)
				}
				return either.Right[error](iob())
			}
		}
	}
}

// ChainReaderIOK chains a computation that returns a ReaderIO.
// The ReaderIO is automatically lifted into ReaderReaderIOResult.
// This is the curried version that returns an operator.
//
//go:inline
func ChainReaderIOK[R, A, B any](f readerio.Kleisli[R, A, B]) Operator[R, A, B] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, B] {
		return MonadChainReaderIOK(ma, f)
	}
}

// MonadChainFirstReaderIOK chains a computation that returns a ReaderIO but preserves the original value.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainFirstReaderIOK[R, A, B any](ma ReaderReaderIOResult[R, A], f readerio.Kleisli[R, A, B]) ReaderReaderIOResult[R, A] {
	// fused: fromreader.MonadChainFirstReaderK lifts through FromReaderIO and MonadChainFirst,
	// several closures per run; like there, f(a)(r) is applied when the IO runs, and ctx is
	// checked before its IO runs
	return func(r R) ReaderIOResult[context.Context, A] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[A] {
			ioa := rioa(ctx)
			return func() Result[A] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[A](e)
				}
				iob := f(a)(r)
				if ctx.Err() != nil {
					return cancelled[A](ctx)
				}
				iob()
				return ea
			}
		}
	}
}

// MonadTapReaderIOK is an alias for MonadChainFirstReaderIOK.
// Executes a ReaderIO-returning side effect while preserving the original value.
//
//go:inline
func MonadTapReaderIOK[R, A, B any](ma ReaderReaderIOResult[R, A], f readerio.Kleisli[R, A, B]) ReaderReaderIOResult[R, A] {
	return MonadChainFirstReaderIOK(ma, f)
}

// ChainFirstReaderIOK chains a computation that returns a ReaderIO but preserves the original value.
// This is the curried version that returns an operator.
//
//go:inline
func ChainFirstReaderIOK[R, A, B any](f readerio.Kleisli[R, A, B]) Operator[R, A, A] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, A] {
		return MonadChainFirstReaderIOK(ma, f)
	}
}

// TapReaderIOK is an alias for ChainFirstReaderIOK.
// Executes a ReaderIO-returning side effect while preserving the original value.
//
//go:inline
func TapReaderIOK[R, A, B any](f readerio.Kleisli[R, A, B]) Operator[R, A, A] {
	return ChainFirstReaderIOK(f)
}

// MonadChainReaderEitherK chains a computation that returns a ReaderEither.
// The ReaderEither is automatically lifted into ReaderReaderIOResult.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainReaderEitherK[R, A, B any](ma ReaderReaderIOResult[R, A], f RE.Kleisli[R, error, A, B]) ReaderReaderIOResult[R, B] {
	// fused: fromreader.MonadChainReaderK lifts every result through FromReaderEither and
	// MonadChain, several closures per run; like there, f(a)(r) runs when the IO runs, then
	// ctx is checked
	return func(r R) ReaderIOResult[context.Context, B] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[B] {
			ioa := rioa(ctx)
			return func() Result[B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				return withCause(ctx, f(a)(r))
			}
		}
	}
}

// ChainReaderEitherK chains a computation that returns a ReaderEither.
// The ReaderEither is automatically lifted into ReaderReaderIOResult.
// This is the curried version that returns an operator.
//
//go:inline
func ChainReaderEitherK[R, A, B any](f RE.Kleisli[R, error, A, B]) Operator[R, A, B] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, B] {
		return MonadChainReaderEitherK(ma, f)
	}
}

// MonadChainFirstReaderEitherK chains a computation that returns a ReaderEither but preserves the original value.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainFirstReaderEitherK[R, A, B any](ma ReaderReaderIOResult[R, A], f RE.Kleisli[R, error, A, B]) ReaderReaderIOResult[R, A] {
	// fused: fromreader.MonadChainFirstReaderK lifts through FromReaderEither and
	// MonadChainFirst, several closures per run; like there, f(a)(r) runs when the IO runs,
	// then ctx is checked, and the Left of f(a)(r) wins
	return func(r R) ReaderIOResult[context.Context, A] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[A] {
			ioa := rioa(ctx)
			return func() Result[A] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[A](e)
				}
				eb := withCause(ctx, f(a)(r))
				if either.IsLeft(eb) {
					_, e = either.Unwrap(eb)
					return either.Left[A](e)
				}
				return ea
			}
		}
	}
}

// MonadTapReaderEitherK is an alias for MonadChainFirstReaderEitherK.
// Executes a ReaderEither-returning side effect while preserving the original value.
//
//go:inline
func MonadTapReaderEitherK[R, A, B any](ma ReaderReaderIOResult[R, A], f RE.Kleisli[R, error, A, B]) ReaderReaderIOResult[R, A] {
	return MonadChainFirstReaderEitherK(ma, f)
}

// ChainFirstReaderEitherK chains a computation that returns a ReaderEither but preserves the original value.
// This is the curried version that returns an operator.
//
//go:inline
func ChainFirstReaderEitherK[R, A, B any](f RE.Kleisli[R, error, A, B]) Operator[R, A, A] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, A] {
		return MonadChainFirstReaderEitherK(ma, f)
	}
}

// TapReaderEitherK is an alias for ChainFirstReaderEitherK.
// Executes a ReaderEither-returning side effect while preserving the original value.
//
//go:inline
func TapReaderEitherK[R, A, B any](f RE.Kleisli[R, error, A, B]) Operator[R, A, A] {
	return ChainFirstReaderEitherK(f)
}

// ChainReaderOptionK chains a computation that returns a ReaderOption.
// If the option is None, it uses the provided onNone function to generate an error.
// Returns a function that takes a ReaderOption Kleisli and returns an operator.
//
//go:inline
func ChainReaderOptionK[R, A, B any](onNone Lazy[error]) func(readeroption.Kleisli[R, A, B]) Operator[R, A, B] {
	return RRIOE.ChainReaderOptionK[R, context.Context, A, B](onNone)
}

// ChainFirstReaderOptionK chains a computation that returns a ReaderOption but preserves the original value.
// If the option is None, it uses the provided onNone function to generate an error.
// Returns a function that takes a ReaderOption Kleisli and returns an operator.
func ChainFirstReaderOptionK[R, A, B any](onNone Lazy[error]) func(readeroption.Kleisli[R, A, B]) Operator[R, A, A] {
	return RRIOE.ChainFirstReaderOptionK[R, context.Context, A, B](onNone)
}

// TapReaderOptionK is an alias for ChainFirstReaderOptionK.
// Executes a ReaderOption-returning side effect while preserving the original value.
//
//go:inline
func TapReaderOptionK[R, A, B any](onNone Lazy[error]) func(readeroption.Kleisli[R, A, B]) Operator[R, A, A] {
	return ChainFirstReaderOptionK[R, A, B](onNone)
}

// MonadChainIOEitherK chains a computation that returns an IOEither.
// The IOEither is automatically lifted into ReaderReaderIOResult.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainIOEitherK[R, A, B any](ma ReaderReaderIOResult[R, A], f IOE.Kleisli[error, A, B]) ReaderReaderIOResult[R, B] {
	// fused: fromioeither.MonadChainIOEitherK lifts every result through FromIOEither and
	// MonadChain, several closures per run; like there, f(a) is built when the IO runs and
	// ctx is checked before it runs
	return func(r R) ReaderIOResult[context.Context, B] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[B] {
			ioa := rioa(ctx)
			return func() Result[B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				iob := f(a)
				if ctx.Err() != nil {
					return cancelled[B](ctx)
				}
				return iob()
			}
		}
	}
}

// ChainIOEitherK chains a computation that returns an IOEither.
// The IOEither is automatically lifted into ReaderReaderIOResult.
// This is the curried version that returns an operator.
//
//go:inline
func ChainIOEitherK[R, A, B any](f IOE.Kleisli[error, A, B]) Operator[R, A, B] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, B] {
		return MonadChainIOEitherK(ma, f)
	}
}

// MonadChainFirstIOEitherK chains a computation that returns an IOEither but preserves the original value.
// If the IOEither fails, its error replaces the original value.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainFirstIOEitherK[R, A, B any](ma ReaderReaderIOResult[R, A], f IOE.Kleisli[error, A, B]) ReaderReaderIOResult[R, A] {
	// fused: fromioeither.MonadChainFirstIOEitherK lifts through FromIOEither and maps back,
	// several closures per run; like there, f(a) is built when the IO runs, ctx is checked
	// before it runs and its Left wins
	return func(r R) ReaderIOResult[context.Context, A] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[A] {
			ioa := rioa(ctx)
			return func() Result[A] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[A](e)
				}
				iob := f(a)
				if ctx.Err() != nil {
					return cancelled[A](ctx)
				}
				eb := iob()
				if either.IsLeft(eb) {
					_, e = either.Unwrap(eb)
					return either.Left[A](e)
				}
				return ea
			}
		}
	}
}

// MonadTapIOEitherK is an alias for MonadChainFirstIOEitherK.
// Executes an IOEither-returning side effect while preserving the original value.
//
//go:inline
func MonadTapIOEitherK[R, A, B any](ma ReaderReaderIOResult[R, A], f IOE.Kleisli[error, A, B]) ReaderReaderIOResult[R, A] {
	return MonadChainFirstIOEitherK(ma, f)
}

// ChainFirstIOEitherK chains a computation that returns an IOEither but preserves the original value.
// If the IOEither fails, its error replaces the original value.
// This is the curried version that returns an operator.
//
//go:inline
func ChainFirstIOEitherK[R, A, B any](f IOE.Kleisli[error, A, B]) Operator[R, A, A] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, A] {
		return MonadChainFirstIOEitherK(ma, f)
	}
}

// TapIOEitherK is an alias for ChainFirstIOEitherK.
// Executes an IOEither-returning side effect while preserving the original value.
//
//go:inline
func TapIOEitherK[R, A, B any](f IOE.Kleisli[error, A, B]) Operator[R, A, A] {
	return ChainFirstIOEitherK[R](f)
}

// MonadChainIOResultK is an alias for MonadChainIOEitherK with more explicit naming.
// The IOResult is automatically lifted into ReaderReaderIOResult; if it fails,
// its error short-circuits the computation.
//
//go:inline
func MonadChainIOResultK[R, A, B any](ma ReaderReaderIOResult[R, A], f ioresult.Kleisli[A, B]) ReaderReaderIOResult[R, B] {
	return MonadChainIOEitherK(ma, f)
}

// ChainIOResultK is an alias for ChainIOEitherK with more explicit naming.
// The IOResult is automatically lifted into ReaderReaderIOResult; if it fails,
// its error short-circuits the computation.
//
//go:inline
func ChainIOResultK[R, A, B any](f ioresult.Kleisli[A, B]) Operator[R, A, B] {
	return ChainIOEitherK[R](f)
}

// MonadChainFirstIOResultK is an alias for MonadChainFirstIOEitherK with more explicit naming.
// If the IOResult fails, its error replaces the original value.
//
//go:inline
func MonadChainFirstIOResultK[R, A, B any](ma ReaderReaderIOResult[R, A], f ioresult.Kleisli[A, B]) ReaderReaderIOResult[R, A] {
	return MonadChainFirstIOEitherK(ma, f)
}

// MonadTapIOResultK is an alias for MonadTapIOEitherK with more explicit naming.
// Executes an IOResult-returning side effect while preserving the original value.
//
//go:inline
func MonadTapIOResultK[R, A, B any](ma ReaderReaderIOResult[R, A], f ioresult.Kleisli[A, B]) ReaderReaderIOResult[R, A] {
	return MonadTapIOEitherK(ma, f)
}

// ChainFirstIOResultK is an alias for ChainFirstIOEitherK with more explicit naming.
// If the IOResult fails, its error replaces the original value.
//
//go:inline
func ChainFirstIOResultK[R, A, B any](f ioresult.Kleisli[A, B]) Operator[R, A, A] {
	return ChainFirstIOEitherK[R](f)
}

// TapIOResultK is an alias for TapIOEitherK with more explicit naming.
// Executes an IOResult-returning side effect while preserving the original value.
//
//go:inline
func TapIOResultK[R, A, B any](f ioresult.Kleisli[A, B]) Operator[R, A, A] {
	return TapIOEitherK[R](f)
}

// MonadChainIOK chains a computation that returns an IO.
// The IO is automatically lifted into ReaderReaderIOResult.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainIOK[R, A, B any](ma ReaderReaderIOResult[R, A], f io.Kleisli[A, B]) ReaderReaderIOResult[R, B] {
	// fused: fromio.MonadChainIOK lifts every result through FromIO and MonadChain, several
	// closures per run; like there, f(a) is built when the IO runs and ctx is checked before
	// it runs
	return func(r R) ReaderIOResult[context.Context, B] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[B] {
			ioa := rioa(ctx)
			return func() Result[B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				iob := f(a)
				if ctx.Err() != nil {
					return cancelled[B](ctx)
				}
				return either.Right[error](iob())
			}
		}
	}
}

// ChainIOK chains a computation that returns an IO.
// The IO is automatically lifted into ReaderReaderIOResult.
// This is the curried version that returns an operator.
//
//go:inline
func ChainIOK[R, A, B any](f io.Kleisli[A, B]) Operator[R, A, B] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, B] {
		return MonadChainIOK(ma, f)
	}
}

// MonadChainFirstIOK chains a computation that returns an IO but preserves the original value.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainFirstIOK[R, A, B any](ma ReaderReaderIOResult[R, A], f io.Kleisli[A, B]) ReaderReaderIOResult[R, A] {
	// fused: fromio.MonadChainFirstIOK lifts through FromIO and maps back, several closures
	// per run; like there, f(a) is built when the IO runs and ctx is checked before it runs
	return func(r R) ReaderIOResult[context.Context, A] {
		rioa := ma(r)
		return func(ctx context.Context) IOResult[A] {
			ioa := rioa(ctx)
			return func() Result[A] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[A](e)
				}
				iob := f(a)
				if ctx.Err() != nil {
					return cancelled[A](ctx)
				}
				iob()
				return ea
			}
		}
	}
}

// MonadTapIOK is an alias for MonadChainFirstIOK.
// Executes an IO-returning side effect while preserving the original value.
//
//go:inline
func MonadTapIOK[R, A, B any](ma ReaderReaderIOResult[R, A], f io.Kleisli[A, B]) ReaderReaderIOResult[R, A] {
	return MonadChainFirstIOK(ma, f)
}

// ChainFirstIOK chains a computation that returns an IO but preserves the original value.
// This is the curried version that returns an operator.
//
//go:inline
func ChainFirstIOK[R, A, B any](f io.Kleisli[A, B]) Operator[R, A, A] {
	return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, A] {
		return MonadChainFirstIOK(ma, f)
	}
}

// TapIOK is an alias for ChainFirstIOK.
// Executes an IO-returning side effect while preserving the original value.
//
//go:inline
func TapIOK[R, A, B any](f io.Kleisli[A, B]) Operator[R, A, A] {
	return ChainFirstIOK[R](f)
}

// ChainOptionK chains a computation that returns an Option.
// If the option is None, it uses the provided onNone function to generate an error.
// Returns a function that takes an Option Kleisli and returns an operator.
//
//go:inline
func ChainOptionK[R, A, B any](onNone Lazy[error]) func(option.Kleisli[A, B]) Operator[R, A, B] {
	// fused: fromeither.ChainOptionK composes FromOptionK, Bind1st and Bind2nd, several closures
	// per run; like there, f(a) and onNone run when the IO runs, then ctx is checked
	return func(f option.Kleisli[A, B]) Operator[R, A, B] {
		return func(ma ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, B] {
			return func(r R) ReaderIOResult[context.Context, B] {
				rioa := ma(r)
				return func(ctx context.Context) IOResult[B] {
					ioa := rioa(ctx)
					return func() Result[B] {
						ea := ioa()
						a, e := either.Unwrap(ea)
						if either.IsLeft(ea) {
							return either.Left[B](e)
						}
						return withCause(ctx, either.FromOption[B](onNone)(f(a)))
					}
				}
			}
		}
	}
}

// MonadAp applies a function wrapped in a ReaderReaderIOResult to a value wrapped in a ReaderReaderIOResult (Applicative operation).
// This is the monadic version that takes both computations as parameters.
//
//go:inline
func MonadAp[R, A, B any](fab ReaderReaderIOResult[R, func(A) B], fa ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, B] {
	// fused: readert.MonadAp calls RIOE.MonadAp through a function value; fab and fa get the
	// outer environment in this order, then the context-aware parallel Ap of
	// context/readerioresult (sub-context, cancellation) runs unchanged
	return func(r R) ReaderIOResult[context.Context, B] {
		return RIOE.MonadAp(fab(r), fa(r))
	}
}

// MonadApSeq is like MonadAp but evaluates effects sequentially.
//
//go:inline
func MonadApSeq[R, A, B any](fab ReaderReaderIOResult[R, func(A) B], fa ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, B] {
	return RRIOE.MonadApSeq(fab, fa)
}

// MonadApPar is like MonadAp but evaluates effects in parallel.
//
//go:inline
func MonadApPar[R, A, B any](fab ReaderReaderIOResult[R, func(A) B], fa ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, B] {
	// fused: see MonadAp
	return func(r R) ReaderIOResult[context.Context, B] {
		return RIOE.MonadApPar(fab(r), fa(r))
	}
}

// Ap applies a function wrapped in a ReaderReaderIOResult to a value wrapped in a ReaderReaderIOResult.
// This is the curried version that returns an operator.
//
//go:inline
func Ap[B, R, A any](fa ReaderReaderIOResult[R, A]) Operator[R, func(A) B, B] {
	// fused: readert.Ap over RIOE.Ap builds a Bind2nd closure per outer environment; like
	// there, fa gets the outer environment before fab
	return func(fab ReaderReaderIOResult[R, func(A) B]) ReaderReaderIOResult[R, B] {
		return func(r R) ReaderIOResult[context.Context, B] {
			rioa := fa(r)
			return RIOE.MonadAp(fab(r), rioa)
		}
	}
}

// Chain sequences two computations, where the second depends on the result of the first (Monad operation).
// This is the curried version that returns an operator.
//
//go:inline
func Chain[R, A, B any](f Kleisli[R, A, B]) Operator[R, A, B] {
	return func(fa ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, B] {
		return MonadChain(fa, f)
	}
}

// ChainFirst sequences two computations but returns the result of the first.
// This is the curried version that returns an operator.
//
//go:inline
func ChainFirst[R, A, B any](f Kleisli[R, A, B]) Operator[R, A, A] {
	return func(fa ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, A] {
		return MonadChainFirst(fa, f)
	}
}

// Tap is an alias for ChainFirst.
// Executes a side effect while preserving the original value.
//
//go:inline
func Tap[R, A, B any](f Kleisli[R, A, B]) Operator[R, A, A] {
	return ChainFirst(f)
}

// Right creates a ReaderReaderIOResult that succeeds with the given value.
// This is the success constructor for the Result type.
//
//go:inline
func Right[R, A any](a A) ReaderReaderIOResult[R, A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func(R) ReaderIOResult[context.Context, A] {
		return func(context.Context) IOResult[A] {
			return func() Result[A] { return either.Right[error](a) }
		}
	}
}

// Left creates a ReaderReaderIOResult that fails with the given error.
// This is the failure constructor for the Result type.
//
//go:inline
func Left[R, A any](e error) ReaderReaderIOResult[R, A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func(R) ReaderIOResult[context.Context, A] {
		return func(context.Context) IOResult[A] {
			return func() Result[A] { return either.Left[A](e) }
		}
	}
}

// Of creates a ReaderReaderIOResult that succeeds with the given value (Pointed operation).
// Alias for Right.
//
//go:inline
func Of[R, A any](a A) ReaderReaderIOResult[R, A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func(R) ReaderIOResult[context.Context, A] {
		return func(context.Context) IOResult[A] {
			return func() Result[A] { return either.Right[error](a) }
		}
	}
}

// Flatten removes one level of nesting from a nested ReaderReaderIOResult.
// Converts ReaderReaderIOResult[R, ReaderReaderIOResult[R, A]] to ReaderReaderIOResult[R, A].
//
//go:inline
func Flatten[R, A any](mma ReaderReaderIOResult[R, ReaderReaderIOResult[R, A]]) ReaderReaderIOResult[R, A] {
	return MonadChain(mma, function.Identity[ReaderReaderIOResult[R, A]])
}

// FlattenIO runs the IO action produced by a ReaderReaderIOResult and succeeds with its value.
// Converts ReaderReaderIOResult[R, IO[A]] to ReaderReaderIOResult[R, A].
//
// See Also:
//   - ChainIOK: FlattenIO is ChainIOK with the identity function
//   - FlattenIOResult: Similar but the IO action may fail
//
//go:inline
func FlattenIO[R, A any](mma ReaderReaderIOResult[R, IO[A]]) ReaderReaderIOResult[R, A] {
	return RRIOE.FlattenIO(mma)
}

// FlattenIOResult runs the IOResult produced by a ReaderReaderIOResult.
// Converts ReaderReaderIOResult[R, IOResult[A]] to ReaderReaderIOResult[R, A];
// a failed IOResult fails the computation.
//
// See Also:
//   - ChainIOResultK: FlattenIOResult is ChainIOResultK with the identity function
//   - FlattenIO: Similar but the IO action cannot fail
//
//go:inline
func FlattenIOResult[R, A any](mma ReaderReaderIOResult[R, IOResult[A]]) ReaderReaderIOResult[R, A] {
	return RRIOE.FlattenIOEither(mma)
}

// FromEither lifts an Either into a ReaderReaderIOResult.
//
//go:inline
func FromEither[R, A any](t Either[error, A]) ReaderReaderIOResult[R, A] {
	return RRIOE.FromEither[R, context.Context](t)
}

// FromResult lifts a Result into a ReaderReaderIOResult.
// Alias for FromEither since Result is Either[error, A].
//
//go:inline
func FromResult[R, A any](t Result[A]) ReaderReaderIOResult[R, A] {
	return FromEither[R](t)
}

// RightReader lifts a Reader into a ReaderReaderIOResult as a Right (success) value.
//
//go:inline
func RightReader[R, A any](ma Reader[R, A]) ReaderReaderIOResult[R, A] {
	return RRIOE.RightReader[context.Context, error](ma)
}

// LeftReader lifts a Reader that produces an error into a ReaderReaderIOResult as a Left (failure) value.
//
//go:inline
func LeftReader[A, R any](ma Reader[R, error]) ReaderReaderIOResult[R, A] {
	return RRIOE.LeftReader[context.Context, A](ma)
}

// FromReader lifts a Reader into a ReaderReaderIOResult.
// The Reader's result is wrapped in a Right (success) value.
//
//go:inline
func FromReader[R, A any](ma Reader[R, A]) ReaderReaderIOResult[R, A] {
	return RRIOE.FromReader[context.Context, error](ma)
}

// FromReaderResult lifts a ReaderResult into a ReaderReaderIOResult.
// Alias for FromReaderEither since ReaderResult is ReaderEither[R, error, A].
//
//go:inline
func FromReaderResult[R, A any](ma ReaderResult[R, A]) ReaderReaderIOResult[R, A] {
	return FromReaderEither(ma)
}

// RightIO lifts an IO into a ReaderReaderIOResult as a Right (success) value.
//
//go:inline
func RightIO[R, A any](ma IO[A]) ReaderReaderIOResult[R, A] {
	return RRIOE.RightIO[R, context.Context, error](ma)
}

// LeftIO lifts an IO that produces an error into a ReaderReaderIOResult as a Left (failure) value.
//
//go:inline
func LeftIO[R, A any](ma IO[error]) ReaderReaderIOResult[R, A] {
	return RRIOE.LeftIO[R, context.Context, A](ma)
}

// FromIO lifts an IO into a ReaderReaderIOResult.
// The IO's result is wrapped in a Right (success) value.
//
//go:inline
func FromIO[R, A any](ma IO[A]) ReaderReaderIOResult[R, A] {
	return RRIOE.FromIO[R, context.Context, error](ma)
}

// FromIOEither lifts an IOEither into a ReaderReaderIOResult.
//
//go:inline
func FromIOEither[R, A any](ma IOEither[error, A]) ReaderReaderIOResult[R, A] {
	return RRIOE.FromIOEither[R, context.Context](ma)
}

// FromIOResult lifts an IOResult into a ReaderReaderIOResult.
// Alias for FromIOEither since IOResult is IOEither[error, A].
//
//go:inline
func FromIOResult[R, A any](ma IOResult[A]) ReaderReaderIOResult[R, A] {
	return FromIOEither[R](ma)
}

// FromReaderEither lifts a ReaderEither into a ReaderReaderIOResult.
//
//go:inline
func FromReaderEither[R, A any](ma RE.ReaderEither[R, error, A]) ReaderReaderIOResult[R, A] {
	return RRIOE.FromReaderEither[R, context.Context](ma)
}

// Ask retrieves the outer environment R.
// Returns a ReaderReaderIOResult that succeeds with the environment value.
//
//go:inline
func Ask[R any]() ReaderReaderIOResult[R, R] {
	return RRIOE.Ask[R, context.Context, error]()
}

// Identity is the identity arrow of the ReaderReaderIOResult category: it
// hands back the outer environment R unchanged, performs no I/O and always
// succeeds. It is the point from which every environment projection is
// derived, and rewiring it turns it into an accessor:
//
//	Map(g)(Identity[R]())        == Asks(g)
//	Local[R1](f)(Identity[R1]()) == Asks(f)
//
// Identity is a semantic alias for [Ask]. Prefer [Ask] when the intent is
// "read the environment", and Identity when the intent is "the arrow that
// changes nothing", for example as the neutral branch of a conditional
// pipeline.
//
// Type Parameters:
//   - R: the outer environment type
//
// Returns:
//   - ReaderReaderIOResult[R, R]: a computation that succeeds with its own environment
//
// See Also:
//   - [Ask]: identical behaviour, named for the reader monad
//   - [Asks]: projects a value out of the environment
//   - [Local]: rewires the environment an arrow consumes
//
//go:inline
func Identity[R any]() ReaderReaderIOResult[R, R] {
	return Ask[R]()
}

// Asks retrieves a value derived from the outer environment R using the provided function.
//
//go:inline
func Asks[R, A any](r Reader[R, A]) ReaderReaderIOResult[R, A] {
	return RRIOE.Asks[context.Context, error](r)
}

// FromOption converts an Option to a ReaderReaderIOResult.
// If the option is None, it uses the provided onNone function to generate an error.
// Returns a function that takes an Option and returns a ReaderReaderIOResult.
//
//go:inline
func FromOption[R, A any](onNone Lazy[error]) func(Option[A]) ReaderReaderIOResult[R, A] {
	return RRIOE.FromOption[R, context.Context, A](onNone)
}

// FromPredicate creates a ReaderReaderIOResult from a predicate.
// If the predicate returns true, the value is wrapped in Right.
// If false, onFalse is called to generate an error wrapped in Left.
//
//go:inline
func FromPredicate[R, A any](pred func(A) bool, onFalse func(A) error) Kleisli[R, A, A] {
	return RRIOE.FromPredicate[R, context.Context](pred, onFalse)
}

// MonadAlt provides alternative/fallback behavior.
// If the first computation fails, it tries the second (lazy-evaluated).
// This is the monadic version that takes both computations as parameters.
//
//go:inline
func MonadAlt[R, A any](first ReaderReaderIOResult[R, A], second Lazy[ReaderReaderIOResult[R, A]]) ReaderReaderIOResult[R, A] {
	return RRIOE.MonadAlt(first, second)
}

// Alt provides alternative/fallback behavior.
// If the first computation fails, it tries the second (lazy-evaluated).
// This is the curried version that returns an operator.
//
//go:inline
func Alt[R, A any](second Lazy[ReaderReaderIOResult[R, A]]) Operator[R, A, A] {
	return RRIOE.Alt(second)
}

// MonadFlap applies a value to a function wrapped in a ReaderReaderIOResult.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadFlap[R, B, A any](fab ReaderReaderIOResult[R, func(A) B], a A) ReaderReaderIOResult[R, B] {
	return RRIOE.MonadFlap(fab, a)
}

// Flap applies a value to a function wrapped in a ReaderReaderIOResult.
// This is the curried version that returns an operator.
//
//go:inline
func Flap[R, B, A any](a A) Operator[R, func(A) B, B] {
	return RRIOE.Flap[R, context.Context, error, B](a)
}

// MonadMapLeft transforms the error value if the computation fails.
// Has no effect if the computation succeeds.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadMapLeft[R, A any](fa ReaderReaderIOResult[R, A], f Endomorphism[error]) ReaderReaderIOResult[R, A] {
	return RRIOE.MonadMapLeft(fa, f)
}

// MapLeft transforms the error value if the computation fails.
// Has no effect if the computation succeeds.
// This is the curried version that returns an operator.
//
//go:inline
func MapLeft[R, A any](f Endomorphism[error]) Operator[R, A, A] {
	return RRIOE.MapLeft[R, context.Context, A](f)
}

// Read provides a specific outer environment value to a computation.
// Converts ReaderReaderIOResult[R, A] to ReaderIOResult[context.Context, A].
//
//go:inline
func Read[A, R any](r R) func(ReaderReaderIOResult[R, A]) ReaderIOResult[context.Context, A] {
	return RRIOE.Read[context.Context, error, A](r)
}

// ReadIOEither provides an outer environment value from an IOEither to a computation.
//
//go:inline
func ReadIOEither[A, R any](rio IOEither[error, R]) func(ReaderReaderIOResult[R, A]) ReaderIOResult[context.Context, A] {
	return RRIOE.ReadIOEither[A, R, context.Context](rio)
}

// ReadIO provides an outer environment value from an IO to a computation.
//
//go:inline
func ReadIO[A, R any](rio IO[R]) func(ReaderReaderIOResult[R, A]) ReaderIOResult[context.Context, A] {
	return RRIOE.ReadIO[context.Context, error, A](rio)
}

// MonadChainLeft handles errors by chaining a recovery computation.
// If the computation fails, the error is passed to f for recovery.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainLeft[R, A any](fa ReaderReaderIOResult[R, A], f Kleisli[R, error, A]) ReaderReaderIOResult[R, A] {
	return RRIOE.MonadChainLeft(fa, f)
}

// ChainLeft handles errors by chaining a recovery computation.
// If the computation fails, the error is passed to f for recovery.
// This is the curried version that returns an operator.
//
//go:inline
func ChainLeft[R, A any](f Kleisli[R, error, A]) func(ReaderReaderIOResult[R, A]) ReaderReaderIOResult[R, A] {
	return RRIOE.ChainLeft(f)
}

// Delay adds a time delay before executing the computation.
// Useful for rate limiting, retry backoff, or scheduled execution.
//
//go:inline
func Delay[R, A any](delay time.Duration) Operator[R, A, A] {
	return reader.Map[R](RIOE.Delay[A](delay))
}

// Defer delays the evaluation of a ReaderReaderIOResult computation.
// The computation is not evaluated until the returned function is called.
// Useful for lazy evaluation and avoiding stack overflow in recursive scenarios.
//
//go:inline
func Defer[R, A any](fa Lazy[ReaderReaderIOResult[R, A]]) ReaderReaderIOResult[R, A] {
	return RRIOE.Defer(fa)
}

// ChainFirstLeft chains a computation on the error path but preserves the original value.
// If the computation succeeds, the original value is returned unchanged.
// If it fails, the error handler f is executed, and its result determines the final outcome.
// This is the curried version that returns an operator.
//
//go:inline
func ChainFirstLeft[A, R, B any](f Kleisli[R, error, B]) Operator[R, A, A] {
	return RRIOE.ChainFirstLeft[A](f)
}

// MonadChainFirstLeft chains a computation on the error path but preserves the original value.
// If the computation succeeds, the original value is returned unchanged.
// If it fails, the error handler f is executed, and its result determines the final outcome.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainFirstLeft[R, A, B any](ma ReaderReaderIOResult[R, A], f Kleisli[R, error, B]) ReaderReaderIOResult[R, A] {
	return RRIOE.MonadChainFirstLeft(ma, f)
}

// TapLeft is an alias for ChainFirstLeft.
// Executes a side effect on the error path while preserving the original value or error.
//
//go:inline
func TapLeft[A, R, B any](f Kleisli[R, error, B]) Operator[R, A, A] {
	return RRIOE.TapLeft[A](f)
}

// MonadTapLeft is an alias for MonadChainFirstLeft.
// Executes a side effect on the error path while preserving the original value or error.
//
//go:inline
func MonadTapLeft[R, A, B any](ma ReaderReaderIOResult[R, A], f Kleisli[R, error, B]) ReaderReaderIOResult[R, A] {
	return RRIOE.MonadTapLeft(ma, f)
}

// ChainFirstLeftIOK chains an IO computation on the error path but preserves the original value.
// The IO computation is automatically lifted into ReaderReaderIOResult.
// This is the curried version that returns an operator.
//
//go:inline
func ChainFirstLeftIOK[A, R, B any](f io.Kleisli[error, B]) Operator[R, A, A] {
	return RRIOE.ChainFirstLeftIOK[A, R, context.Context](f)
}

// MonadChainFirstLeftIOK chains an IO computation on the error path but preserves the original value.
// The IO computation is automatically lifted into ReaderReaderIOResult.
// This is the monadic version that takes the computation as the first parameter.
//
//go:inline
func MonadChainFirstLeftIOK[R, A, B any](ma ReaderReaderIOResult[R, A], f io.Kleisli[error, B]) ReaderReaderIOResult[R, A] {
	return RRIOE.MonadChainFirstLeftIOK(ma, f)
}

// TapLeftIOK is an alias for ChainFirstLeftIOK.
// Executes an IO side effect on the error path while preserving the original value or error.
//
//go:inline
func TapLeftIOK[A, R, B any](f io.Kleisli[error, B]) Operator[R, A, A] {
	return RRIOE.TapLeftIOK[A, R, context.Context](f)
}

// MonadTapLeftIOK is an alias for MonadChainFirstLeftIOK.
// Executes an IO side effect on the error path while preserving the original value or error.
//
//go:inline
func MonadTapLeftIOK[R, A, B any](ma ReaderReaderIOResult[R, A], f io.Kleisli[error, B]) ReaderReaderIOResult[R, A] {
	return RRIOE.MonadTapLeftIOK(ma, f)
}
