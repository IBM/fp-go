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

package readerreaderioeither

import (
	"time"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	RE "github.com/IBM/fp-go/v2/readereither"
	"github.com/IBM/fp-go/v2/readerio"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
	"github.com/IBM/fp-go/v2/readeroption"
)

// FromReaderOption converts a ReaderOption to a ReaderReaderIOEither.
// If the ReaderOption is None, the provided function is called to produce the error.
//
//go:inline
func FromReaderOption[R, C, A, E any](onNone Lazy[E]) Kleisli[R, C, E, ReaderOption[R, A], A] {
	return reader.Map[R](RIOE.FromOption[C, A](onNone))
}

// FromReaderIOEither lifts a ReaderIOEither into a ReaderReaderIOEither context.
//
//go:inline
func FromReaderIOEither[C, E, R, A any](ma ReaderIOEither[R, E, A]) ReaderReaderIOEither[R, C, E, A] {
	// fused: reader.MonadMap with RIOE.FromIOEither calls the lift through a function value;
	// ma is applied when the outer environment is supplied
	return func(r R) ReaderIOEither[C, E, A] {
		ioe := ma(r)
		return func(C) IOEither[E, A] {
			return ioe
		}
	}
}

// FromReaderIO lifts a ReaderIO into a ReaderReaderIOEither, placing the result in the Right side.
//
//go:inline
func FromReaderIO[C, E, R, A any](ma ReaderIO[R, A]) ReaderReaderIOEither[R, C, E, A] {
	return RightReaderIO[C, E](ma)
}

// RightReaderIO lifts a ReaderIO into a ReaderReaderIOEither, placing the result in the Right side.
//
//go:inline
func RightReaderIO[C, E, R, A any](ma ReaderIO[R, A]) ReaderReaderIOEither[R, C, E, A] {
	// fused: reader.MonadMap with RIOE.RightIO calls the lift through a function value;
	// ma is applied when the outer environment is supplied
	return func(r R) ReaderIOEither[C, E, A] {
		ioa := ma(r)
		return func(C) IOEither[E, A] {
			return IOE.RightIO[E](ioa)
		}
	}
}

// LeftReaderIO lifts a ReaderIO into a ReaderReaderIOEither, placing the result in the Left (error) side.
//
//go:inline
func LeftReaderIO[C, A, R, E any](me ReaderIO[R, E]) ReaderReaderIOEither[R, C, E, A] {
	// fused: reader.MonadMap with RIOE.LeftIO calls the lift through a function value;
	// me is applied when the outer environment is supplied
	return func(r R) ReaderIOEither[C, E, A] {
		ioe := me(r)
		return func(C) IOEither[E, A] {
			return IOE.LeftIO[A](ioe)
		}
	}
}

// MonadMap applies a function to the value inside a ReaderReaderIOEither context.
// If the computation is successful (Right), the function is applied to the value.
//
//go:inline
func MonadMap[R, C, E, A, B any](fa ReaderReaderIOEither[R, C, E, A], f func(A) B) ReaderReaderIOEither[R, C, E, B] {
	// fused: reader.MonadMap with RIOE.Map builds an operator closure per call;
	// fa is applied to both environments eagerly, f runs when the IO runs
	return func(r R) ReaderIOEither[C, E, B] {
		rioa := fa(r)
		return func(c C) IOEither[E, B] {
			ioa := rioa(c)
			return func() Either[E, B] {
				return either.MonadMap(ioa(), f)
			}
		}
	}
}

// Map returns a function that applies a transformation to the success value.
// This is the curried version of MonadMap.
//
//go:inline
func Map[R, C, E, A, B any](f func(A) B) Operator[R, C, E, A, B] {
	return func(fa ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
		return MonadMap(fa, f)
	}
}

// MonadMapTo replaces the success value with a constant value.
//
//go:inline
func MonadMapTo[R, C, E, A, B any](fa ReaderReaderIOEither[R, C, E, A], b B) ReaderReaderIOEither[R, C, E, B] {
	// fused: reader.MonadMap with RIOE.MapTo builds an operator closure per call
	return func(r R) ReaderIOEither[C, E, B] {
		rioa := fa(r)
		return func(c C) IOEither[E, B] {
			return IOE.MonadMapTo(rioa(c), b)
		}
	}
}

// MapTo returns a function that replaces the success value with a constant.
// This is the curried version of MonadMapTo.
//
//go:inline
func MapTo[R, C, E, A, B any](b B) Operator[R, C, E, A, B] {
	return func(fa ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
		return MonadMapTo(fa, b)
	}
}

// MonadChain sequences two computations where the second depends on the result of the first.
//
//go:inline
func MonadChain[R, C, E, A, B any](fa ReaderReaderIOEither[R, C, E, A], f Kleisli[R, C, E, A, B]) ReaderReaderIOEither[R, C, E, B] {
	// fused: readert.MonadChain over RIOE.MonadChain builds a Kleisli closure per environment
	// and an Either fold per run; fa is applied to both environments eagerly, f(a) is applied
	// to them when the IO runs
	return func(r R) ReaderIOEither[C, E, B] {
		rioa := fa(r)
		return func(c C) IOEither[E, B] {
			ioa := rioa(c)
			return func() Either[E, B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				return f(a)(r)(c)()
			}
		}
	}
}

// MonadChainFirst sequences two computations but keeps the result of the first.
// Useful for performing side effects while preserving the original value.
//
//go:inline
func MonadChainFirst[R, C, E, A, B any](fa ReaderReaderIOEither[R, C, E, A], f Kleisli[R, C, E, A, B]) ReaderReaderIOEither[R, C, E, A] {
	// fused: readert.MonadChainFirst over RIOE.MonadChainFirst builds a Kleisli, a Map and a
	// constant closure per run; the Left of f(a) wins over the original Right
	return func(r R) ReaderIOEither[C, E, A] {
		rioa := fa(r)
		return func(c C) IOEither[E, A] {
			ioa := rioa(c)
			return func() Either[E, A] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return ea
				}
				eb := f(a)(r)(c)()
				if either.IsLeft(eb) {
					_, e = either.Unwrap(eb)
					return either.Left[A](e)
				}
				return ea
			}
		}
	}
}

// MonadTap is an alias for MonadChainFirst, executing a side effect while preserving the original value.
//
//go:inline
func MonadTap[R, C, E, A, B any](fa ReaderReaderIOEither[R, C, E, A], f Kleisli[R, C, E, A, B]) ReaderReaderIOEither[R, C, E, A] {
	return MonadChainFirst(fa, f)
}

// MonadChainEitherK chains a computation that returns an Either into a ReaderReaderIOEither.
//
//go:inline
func MonadChainEitherK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f either.Kleisli[E, A, B]) ReaderReaderIOEither[R, C, E, B] {
	// fused: fromeither.MonadChainEitherK lifts every result through FromEither, three closures per run
	return func(r R) ReaderIOEither[C, E, B] {
		rioa := ma(r)
		return func(c C) IOEither[E, B] {
			return IOE.MonadChainEitherK(rioa(c), f)
		}
	}
}

// ChainEitherK returns a function that chains an Either-returning function into ReaderReaderIOEither.
// This is the curried version of MonadChainEitherK.
//
//go:inline
func ChainEitherK[R, C, E, A, B any](f either.Kleisli[E, A, B]) Operator[R, C, E, A, B] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
		return MonadChainEitherK(ma, f)
	}
}

// MonadChainFirstEitherK chains an Either-returning computation but keeps the original value.
//
//go:inline
func MonadChainFirstEitherK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f either.Kleisli[E, A, B]) ReaderReaderIOEither[R, C, E, A] {
	// fused: fromeither.MonadChainFirstEitherK lifts through FromEither and maps back, several closures per run
	return func(r R) ReaderIOEither[C, E, A] {
		rioa := ma(r)
		return func(c C) IOEither[E, A] {
			return IOE.MonadChainFirstEitherK(rioa(c), f)
		}
	}
}

// MonadTapEitherK is an alias for MonadChainFirstEitherK, executing an Either side effect while preserving the original value.
//
//go:inline
func MonadTapEitherK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f either.Kleisli[E, A, B]) ReaderReaderIOEither[R, C, E, A] {
	return MonadChainFirstEitherK(ma, f)
}

// ChainFirstEitherK returns a function that chains an Either computation while preserving the original value.
// This is the curried version of MonadChainFirstEitherK.
//
//go:inline
func ChainFirstEitherK[R, C, E, A, B any](f either.Kleisli[E, A, B]) Operator[R, C, E, A, A] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, A] {
		return MonadChainFirstEitherK(ma, f)
	}
}

// TapEitherK is an alias for ChainFirstEitherK, executing an Either side effect while preserving the original value.
//
//go:inline
func TapEitherK[R, C, E, A, B any](f either.Kleisli[E, A, B]) Operator[R, C, E, A, A] {
	return ChainFirstEitherK[R, C](f)
}

// MonadChainReaderK chains a Reader-returning computation into a ReaderReaderIOEither.
//
//go:inline
func MonadChainReaderK[C, E, R, A, B any](ma ReaderReaderIOEither[R, C, E, A], f reader.Kleisli[R, A, B]) ReaderReaderIOEither[R, C, E, B] {
	// fused: fromreader.MonadChainReaderK lifts every result through FromReader, several closures per run;
	// f(a) is applied to the outer environment when the IO runs
	return func(r R) ReaderIOEither[C, E, B] {
		rioa := ma(r)
		return func(c C) IOEither[E, B] {
			ioa := rioa(c)
			return func() Either[E, B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				return either.Right[E](f(a)(r))
			}
		}
	}
}

// ChainReaderK returns a function that chains a Reader-returning function into ReaderReaderIOEither.
// This is the curried version of MonadChainReaderK.
//
//go:inline
func ChainReaderK[C, E, R, A, B any](f reader.Kleisli[R, A, B]) Operator[R, C, E, A, B] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
		return MonadChainReaderK[C, E](ma, f)
	}
}

// MonadChainFirstReaderK chains a Reader computation but keeps the original value.
//
//go:inline
func MonadChainFirstReaderK[C, E, R, A, B any](ma ReaderReaderIOEither[R, C, E, A], f reader.Kleisli[R, A, B]) ReaderReaderIOEither[R, C, E, A] {
	// fused: fromreader.MonadChainFirstReaderK lifts through FromReader and ChainFirst, several closures per run
	return func(r R) ReaderIOEither[C, E, A] {
		rioa := ma(r)
		return func(c C) IOEither[E, A] {
			ioa := rioa(c)
			return func() Either[E, A] {
				ea := ioa()
				a, _ := either.Unwrap(ea)
				if either.IsRight(ea) {
					f(a)(r)
				}
				return ea
			}
		}
	}
}

// MonadTapReaderK is an alias for MonadChainFirstReaderK, executing a Reader side effect while preserving the original value.
//
//go:inline
func MonadTapReaderK[C, E, R, A, B any](ma ReaderReaderIOEither[R, C, E, A], f reader.Kleisli[R, A, B]) ReaderReaderIOEither[R, C, E, A] {
	return MonadChainFirstReaderK(ma, f)
}

// ChainFirstReaderK returns a function that chains a Reader computation while preserving the original value.
// This is the curried version of MonadChainFirstReaderK.
//
//go:inline
func ChainFirstReaderK[C, E, R, A, B any](f reader.Kleisli[R, A, B]) Operator[R, C, E, A, A] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, A] {
		return MonadChainFirstReaderK[C, E](ma, f)
	}
}

// TapReaderK is an alias for ChainFirstReaderK, executing a Reader side effect while preserving the original value.
//
//go:inline
func TapReaderK[C, E, R, A, B any](f reader.Kleisli[R, A, B]) Operator[R, C, E, A, A] {
	return ChainFirstReaderK[C, E](f)
}

// MonadChainReaderIOK chains a ReaderIO-returning computation into a ReaderReaderIOEither.
//
//go:inline
func MonadChainReaderIOK[C, E, R, A, B any](ma ReaderReaderIOEither[R, C, E, A], f readerio.Kleisli[R, A, B]) ReaderReaderIOEither[R, C, E, B] {
	// fused: fromreader.MonadChainReaderK lifts every result through FromReaderIO, several closures per run;
	// f(a) is applied to the outer environment and run when the IO runs
	return func(r R) ReaderIOEither[C, E, B] {
		rioa := ma(r)
		return func(c C) IOEither[E, B] {
			ioa := rioa(c)
			return func() Either[E, B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				return either.Right[E](f(a)(r)())
			}
		}
	}
}

// ChainReaderIOK returns a function that chains a ReaderIO-returning function into ReaderReaderIOEither.
// This is the curried version of MonadChainReaderIOK.
//
//go:inline
func ChainReaderIOK[C, E, R, A, B any](f readerio.Kleisli[R, A, B]) Operator[R, C, E, A, B] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
		return MonadChainReaderIOK[C, E](ma, f)
	}
}

// MonadChainFirstReaderIOK chains a ReaderIO computation but keeps the original value.
//
//go:inline
func MonadChainFirstReaderIOK[C, E, R, A, B any](ma ReaderReaderIOEither[R, C, E, A], f readerio.Kleisli[R, A, B]) ReaderReaderIOEither[R, C, E, A] {
	// fused: fromreader.MonadChainFirstReaderK lifts through FromReaderIO and ChainFirst, several closures per run
	return func(r R) ReaderIOEither[C, E, A] {
		rioa := ma(r)
		return func(c C) IOEither[E, A] {
			ioa := rioa(c)
			return func() Either[E, A] {
				ea := ioa()
				a, _ := either.Unwrap(ea)
				if either.IsRight(ea) {
					f(a)(r)()
				}
				return ea
			}
		}
	}
}

// MonadTapReaderIOK is an alias for MonadChainFirstReaderIOK, executing a ReaderIO side effect while preserving the original value.
//
//go:inline
func MonadTapReaderIOK[C, E, R, A, B any](ma ReaderReaderIOEither[R, C, E, A], f readerio.Kleisli[R, A, B]) ReaderReaderIOEither[R, C, E, A] {
	return MonadChainFirstReaderIOK(ma, f)
}

// ChainFirstReaderIOK returns a function that chains a ReaderIO computation while preserving the original value.
// This is the curried version of MonadChainFirstReaderIOK.
//
//go:inline
func ChainFirstReaderIOK[C, E, R, A, B any](f readerio.Kleisli[R, A, B]) Operator[R, C, E, A, A] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, A] {
		return MonadChainFirstReaderIOK[C, E](ma, f)
	}
}

// TapReaderIOK is an alias for ChainFirstReaderIOK, executing a ReaderIO side effect while preserving the original value.
//
//go:inline
func TapReaderIOK[C, E, R, A, B any](f readerio.Kleisli[R, A, B]) Operator[R, C, E, A, A] {
	return ChainFirstReaderIOK[C, E](f)
}

// MonadChainReaderEitherK chains a ReaderEither-returning computation into a ReaderReaderIOEither.
//
//go:inline
func MonadChainReaderEitherK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f RE.Kleisli[R, E, A, B]) ReaderReaderIOEither[R, C, E, B] {
	// fused: fromreader.MonadChainReaderK lifts every result through FromReaderEither, several closures per run
	return func(r R) ReaderIOEither[C, E, B] {
		rioa := ma(r)
		return func(c C) IOEither[E, B] {
			ioa := rioa(c)
			return func() Either[E, B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				return f(a)(r)
			}
		}
	}
}

// ChainReaderEitherK returns a function that chains a ReaderEither-returning function into ReaderReaderIOEither.
// This is the curried version of MonadChainReaderEitherK.
//
//go:inline
func ChainReaderEitherK[C, E, R, A, B any](f RE.Kleisli[R, E, A, B]) Operator[R, C, E, A, B] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
		return MonadChainReaderEitherK(ma, f)
	}
}

// ChainReaderIOEitherK returns a function that chains a ReaderIOEither-returning function into ReaderReaderIOEither.
//
//go:inline
func ChainReaderIOEitherK[C, R, E, A, B any](f RIOE.Kleisli[R, E, A, B]) Operator[R, C, E, A, B] {
	// fused: fromreader.ChainReaderK lifts every result through FromReaderIOEither, several closures per run
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
		return func(r R) ReaderIOEither[C, E, B] {
			rioa := ma(r)
			return func(c C) IOEither[E, B] {
				ioa := rioa(c)
				return func() Either[E, B] {
					ea := ioa()
					a, e := either.Unwrap(ea)
					if either.IsLeft(ea) {
						return either.Left[B](e)
					}
					return f(a)(r)()
				}
			}
		}
	}
}

// MonadChainFirstReaderEitherK chains a ReaderEither computation but keeps the original value.
//
//go:inline
func MonadChainFirstReaderEitherK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f RE.Kleisli[R, E, A, B]) ReaderReaderIOEither[R, C, E, A] {
	// fused: fromreader.MonadChainFirstReaderK lifts through FromReaderEither and ChainFirst, several closures per run
	return func(r R) ReaderIOEither[C, E, A] {
		rioa := ma(r)
		return func(c C) IOEither[E, A] {
			ioa := rioa(c)
			return func() Either[E, A] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return ea
				}
				eb := f(a)(r)
				if either.IsLeft(eb) {
					_, e = either.Unwrap(eb)
					return either.Left[A](e)
				}
				return ea
			}
		}
	}
}

// MonadTapReaderEitherK is an alias for MonadChainFirstReaderEitherK, executing a ReaderEither side effect while preserving the original value.
//
//go:inline
func MonadTapReaderEitherK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f RE.Kleisli[R, E, A, B]) ReaderReaderIOEither[R, C, E, A] {
	return MonadChainFirstReaderEitherK(ma, f)
}

// ChainFirstReaderEitherK returns a function that chains a ReaderEither computation while preserving the original value.
// This is the curried version of MonadChainFirstReaderEitherK.
//
//go:inline
func ChainFirstReaderEitherK[C, E, R, A, B any](f RE.Kleisli[R, E, A, B]) Operator[R, C, E, A, A] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, A] {
		return MonadChainFirstReaderEitherK(ma, f)
	}
}

// TapReaderEitherK is an alias for ChainFirstReaderEitherK, executing a ReaderEither side effect while preserving the original value.
//
//go:inline
func TapReaderEitherK[C, E, R, A, B any](f RE.Kleisli[R, E, A, B]) Operator[R, C, E, A, A] {
	return ChainFirstReaderEitherK[C](f)
}

// ChainReaderOptionK returns a function that chains a ReaderOption-returning function into ReaderReaderIOEither.
// If the ReaderOption is None, the provided error function is called.
func ChainReaderOptionK[R, C, A, B, E any](onNone Lazy[E]) func(readeroption.Kleisli[R, A, B]) Operator[R, C, E, A, B] {
	// fused: fromreader.ChainReaderK lifts every result through FromReaderOption, several closures per run;
	// onNone is called when the IO runs and f(a) yields None
	return func(f readeroption.Kleisli[R, A, B]) Operator[R, C, E, A, B] {
		return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
			return func(r R) ReaderIOEither[C, E, B] {
				rioa := ma(r)
				return func(c C) IOEither[E, B] {
					ioa := rioa(c)
					return func() Either[E, B] {
						ea := ioa()
						a, e := either.Unwrap(ea)
						if either.IsLeft(ea) {
							return either.Left[B](e)
						}
						return either.FromOption[B](onNone)(f(a)(r))
					}
				}
			}
		}
	}
}

// ChainFirstReaderOptionK chains a ReaderOption computation while preserving the original value.
// If the ReaderOption is None, the provided error function is called.
func ChainFirstReaderOptionK[R, C, A, B, E any](onNone Lazy[E]) func(readeroption.Kleisli[R, A, B]) Operator[R, C, E, A, A] {
	// fused: fromreader.ChainFirstReaderK lifts through FromReaderOption and ChainFirst, several closures per run
	return func(f readeroption.Kleisli[R, A, B]) Operator[R, C, E, A, A] {
		return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, A] {
			return func(r R) ReaderIOEither[C, E, A] {
				rioa := ma(r)
				return func(c C) IOEither[E, A] {
					ioa := rioa(c)
					return func() Either[E, A] {
						ea := ioa()
						a, _ := either.Unwrap(ea)
						if either.IsLeft(ea) {
							return ea
						}
						if option.IsNone(f(a)(r)) {
							return either.Left[A](onNone())
						}
						return ea
					}
				}
			}
		}
	}
}

// TapReaderOptionK is an alias for ChainFirstReaderOptionK, executing a ReaderOption side effect while preserving the original value.
//
//go:inline
func TapReaderOptionK[R, C, A, B, E any](onNone Lazy[E]) func(readeroption.Kleisli[R, A, B]) Operator[R, C, E, A, A] {
	return ChainFirstReaderOptionK[R, C, A, B](onNone)
}

// MonadChainIOEitherK chains an IOEither-returning computation into a ReaderReaderIOEither.
//
//go:inline
func MonadChainIOEitherK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f IOE.Kleisli[E, A, B]) ReaderReaderIOEither[R, C, E, B] {
	// fused: fromioeither.MonadChainIOEitherK lifts every result through FromIOEither, several closures per run
	return func(r R) ReaderIOEither[C, E, B] {
		rioa := ma(r)
		return func(c C) IOEither[E, B] {
			ioa := rioa(c)
			return func() Either[E, B] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return either.Left[B](e)
				}
				return f(a)()
			}
		}
	}
}

// ChainIOEitherK returns a function that chains an IOEither-returning function into ReaderReaderIOEither.
// This is the curried version of MonadChainIOEitherK.
//
//go:inline
func ChainIOEitherK[R, C, E, A, B any](f IOE.Kleisli[E, A, B]) Operator[R, C, E, A, B] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
		return MonadChainIOEitherK(ma, f)
	}
}

// MonadChainFirstIOEitherK chains an IOEither computation while preserving the original value.
// If the IOEither fails, its error replaces the original value.
//
//go:inline
func MonadChainFirstIOEitherK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f IOE.Kleisli[E, A, B]) ReaderReaderIOEither[R, C, E, A] {
	// fused: fromioeither.MonadChainFirstIOEitherK lifts through FromIOEither and maps back, several closures per run
	return func(r R) ReaderIOEither[C, E, A] {
		rioa := ma(r)
		return func(c C) IOEither[E, A] {
			ioa := rioa(c)
			return func() Either[E, A] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return ea
				}
				eb := f(a)()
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
//
//go:inline
func MonadTapIOEitherK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f IOE.Kleisli[E, A, B]) ReaderReaderIOEither[R, C, E, A] {
	return MonadChainFirstIOEitherK(ma, f)
}

// ChainFirstIOEitherK returns a function that chains an IOEither computation while preserving the original value.
// If the IOEither fails, its error replaces the original value.
// This is the curried version of MonadChainFirstIOEitherK.
//
//go:inline
func ChainFirstIOEitherK[R, C, E, A, B any](f IOE.Kleisli[E, A, B]) Operator[R, C, E, A, A] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, A] {
		return MonadChainFirstIOEitherK(ma, f)
	}
}

// TapIOEitherK is an alias for ChainFirstIOEitherK.
//
//go:inline
func TapIOEitherK[R, C, E, A, B any](f IOE.Kleisli[E, A, B]) Operator[R, C, E, A, A] {
	return ChainFirstIOEitherK[R, C](f)
}

// MonadChainIOK chains an IO-returning computation into a ReaderReaderIOEither.
//
//go:inline
func MonadChainIOK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f io.Kleisli[A, B]) ReaderReaderIOEither[R, C, E, B] {
	// fused: fromio.MonadChainIOK lifts every result through FromIO, several closures per run
	return func(r R) ReaderIOEither[C, E, B] {
		rioa := ma(r)
		return func(c C) IOEither[E, B] {
			return IOE.MonadChainIOK(rioa(c), f)
		}
	}
}

// ChainIOK returns a function that chains an IO-returning function into ReaderReaderIOEither.
// This is the curried version of MonadChainIOK.
//
//go:inline
func ChainIOK[R, C, E, A, B any](f io.Kleisli[A, B]) Operator[R, C, E, A, B] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
		return MonadChainIOK(ma, f)
	}
}

// MonadChainFirstIOK chains an IO computation but keeps the original value.
//
//go:inline
func MonadChainFirstIOK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f io.Kleisli[A, B]) ReaderReaderIOEither[R, C, E, A] {
	// fused: fromio.MonadChainFirstIOK lifts through FromIO and maps back, several closures per run
	return func(r R) ReaderIOEither[C, E, A] {
		rioa := ma(r)
		return func(c C) IOEither[E, A] {
			return IOE.MonadChainFirstIOK(rioa(c), f)
		}
	}
}

// MonadTapIOK is an alias for MonadChainFirstIOK, executing an IO side effect while preserving the original value.
//
//go:inline
func MonadTapIOK[R, C, E, A, B any](ma ReaderReaderIOEither[R, C, E, A], f io.Kleisli[A, B]) ReaderReaderIOEither[R, C, E, A] {
	return MonadChainFirstIOK(ma, f)
}

// ChainFirstIOK returns a function that chains an IO computation while preserving the original value.
// This is the curried version of MonadChainFirstIOK.
//
//go:inline
func ChainFirstIOK[R, C, E, A, B any](f io.Kleisli[A, B]) Operator[R, C, E, A, A] {
	return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, A] {
		return MonadChainFirstIOK(ma, f)
	}
}

// TapIOK is an alias for ChainFirstIOK, executing an IO side effect while preserving the original value.
//
//go:inline
func TapIOK[R, C, E, A, B any](f io.Kleisli[A, B]) Operator[R, C, E, A, A] {
	return ChainFirstIOK[R, C, E](f)
}

// ChainOptionK returns a function that chains an Option-returning function into ReaderReaderIOEither.
// If the Option is None, the provided error function is called.
//
//go:inline
func ChainOptionK[R, C, A, B, E any](onNone Lazy[E]) func(option.Kleisli[A, B]) Operator[R, C, E, A, B] {
	// fused: fromeither.ChainOptionK composes FromOptionK, Bind1st and Bind2nd, several closures per run;
	// onNone is called when the IO runs and f(a) yields None
	return func(f option.Kleisli[A, B]) Operator[R, C, E, A, B] {
		return func(ma ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
			return func(r R) ReaderIOEither[C, E, B] {
				rioa := ma(r)
				return func(c C) IOEither[E, B] {
					ioa := rioa(c)
					return func() Either[E, B] {
						ea := ioa()
						a, e := either.Unwrap(ea)
						if either.IsLeft(ea) {
							return either.Left[B](e)
						}
						return either.FromOption[B](onNone)(f(a))
					}
				}
			}
		}
	}
}

// MonadAp applies a function wrapped in a context to a value wrapped in a context.
//
//go:inline
func MonadAp[R, C, E, A, B any](fab ReaderReaderIOEither[R, C, E, func(A) B], fa ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
	// fused: readert.MonadAp over RIOE.MonadAp maps fab to a curried either.Ap first, several closures per run;
	// fab and fa are applied to each environment in this order, IOE.MonadAp runs fab on the
	// calling goroutine and fa on a new one
	return func(r R) ReaderIOEither[C, E, B] {
		riofab, rioa := fab(r), fa(r)
		return func(c C) IOEither[E, B] {
			return IOE.MonadAp(riofab(c), rioa(c))
		}
	}
}

// MonadApSeq applies a function in a context to a value in a context, executing them sequentially.
//
//go:inline
func MonadApSeq[R, C, E, A, B any](fab ReaderReaderIOEither[R, C, E, func(A) B], fa ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
	// fused: see MonadAp; the effects run sequentially, fab first
	return func(r R) ReaderIOEither[C, E, B] {
		riofab, rioa := fab(r), fa(r)
		return func(c C) IOEither[E, B] {
			return IOE.MonadApSeq(riofab(c), rioa(c))
		}
	}
}

// MonadApPar applies a function in a context to a value in a context, executing them in parallel.
//
//go:inline
func MonadApPar[R, C, E, A, B any](fab ReaderReaderIOEither[R, C, E, func(A) B], fa ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
	// fused: see MonadAp
	return func(r R) ReaderIOEither[C, E, B] {
		riofab, rioa := fab(r), fa(r)
		return func(c C) IOEither[E, B] {
			return IOE.MonadApPar(riofab(c), rioa(c))
		}
	}
}

// Ap returns a function that applies a function in a context to a value in a context.
// This is the curried version of MonadAp.
//
//go:inline
func Ap[B, R, C, E, A any](fa ReaderReaderIOEither[R, C, E, A]) Operator[R, C, E, func(A) B, B] {
	// fused: readert.Ap over RIOE.Ap maps fab to a curried either.Ap first, several closures per run;
	// like readert.Ap fa gets the outer environment before fab, the inner environment is
	// applied to fab first, IOE.MonadAp runs fab on the calling goroutine and fa on a new one
	return func(fab ReaderReaderIOEither[R, C, E, func(A) B]) ReaderReaderIOEither[R, C, E, B] {
		return func(r R) ReaderIOEither[C, E, B] {
			rioa := fa(r)
			riofab := fab(r)
			return func(c C) IOEither[E, B] {
				return IOE.MonadAp(riofab(c), rioa(c))
			}
		}
	}
}

// Chain returns a function that sequences computations where the second depends on the first.
// This is the curried version of MonadChain.
//
//go:inline
func Chain[R, C, E, A, B any](f Kleisli[R, C, E, A, B]) Operator[R, C, E, A, B] {
	return func(fa ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, B] {
		return MonadChain(fa, f)
	}
}

// ChainFirst returns a function that sequences computations but keeps the first result.
// This is the curried version of MonadChainFirst.
//
//go:inline
func ChainFirst[R, C, E, A, B any](f Kleisli[R, C, E, A, B]) Operator[R, C, E, A, A] {
	return func(fa ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, A] {
		return MonadChainFirst(fa, f)
	}
}

// Tap is an alias for ChainFirst, executing a side effect while preserving the original value.
//
//go:inline
func Tap[R, C, E, A, B any](f Kleisli[R, C, E, A, B]) Operator[R, C, E, A, A] {
	return ChainFirst(f)
}

// Right creates a successful ReaderReaderIOEither with the given value.
//
//go:inline
func Right[R, C, E, A any](a A) ReaderReaderIOEither[R, C, E, A] {
	// fused: reader.Of over RIOE.Right goes through the readerio.Of dictionary;
	// nested literal closures inline at the call site
	return func(R) ReaderIOEither[C, E, A] {
		return func(C) IOEither[E, A] {
			return func() Either[E, A] { return either.Right[E](a) }
		}
	}
}

// Left creates a failed ReaderReaderIOEither with the given error.
//
//go:inline
func Left[R, C, A, E any](e E) ReaderReaderIOEither[R, C, E, A] {
	// fused: reader.Of over RIOE.Left goes through the readerio.Of dictionary;
	// nested literal closures inline at the call site
	return func(R) ReaderIOEither[C, E, A] {
		return func(C) IOEither[E, A] {
			return func() Either[E, A] { return either.Left[A](e) }
		}
	}
}

// Of creates a successful ReaderReaderIOEither with the given value.
// This is the pointed functor operation.
//
//go:inline
func Of[R, C, E, A any](a A) ReaderReaderIOEither[R, C, E, A] {
	// fused: a literal instead of delegating, one call level less keeps Kleisli arrows that return it inlinable
	return func(R) ReaderIOEither[C, E, A] {
		return func(C) IOEither[E, A] {
			return func() Either[E, A] { return either.Right[E](a) }
		}
	}
}

// Flatten removes one level of nesting from a nested ReaderReaderIOEither.
//
//go:inline
func Flatten[R, C, E, A any](mma ReaderReaderIOEither[R, C, E, ReaderReaderIOEither[R, C, E, A]]) ReaderReaderIOEither[R, C, E, A] {
	// fused: MonadChain with F.Identity calls the identity through a function value
	return func(r R) ReaderIOEither[C, E, A] {
		riomma := mma(r)
		return func(c C) IOEither[E, A] {
			iomma := riomma(c)
			return func() Either[E, A] {
				emma := iomma()
				ma, e := either.Unwrap(emma)
				if either.IsLeft(emma) {
					return either.Left[A](e)
				}
				return ma(r)(c)()
			}
		}
	}
}

// FlattenIO runs the IO action produced by a ReaderReaderIOEither and succeeds with its value.
// Converts ReaderReaderIOEither[R, C, E, IO[A]] to ReaderReaderIOEither[R, C, E, A].
//
// See Also:
//   - ChainIOK: FlattenIO is ChainIOK with the identity function
//   - FlattenIOEither: Similar but the IO action may fail
//
//go:inline
func FlattenIO[R, C, E, A any](mma ReaderReaderIOEither[R, C, E, IO[A]]) ReaderReaderIOEither[R, C, E, A] {
	// fused: MonadChainIOK with F.Identity calls the identity through a function value
	return func(r R) ReaderIOEither[C, E, A] {
		riomma := mma(r)
		return func(c C) IOEither[E, A] {
			iomma := riomma(c)
			return func() Either[E, A] {
				emma := iomma()
				ma, e := either.Unwrap(emma)
				if either.IsLeft(emma) {
					return either.Left[A](e)
				}
				return either.Right[E](ma())
			}
		}
	}
}

// FlattenIOEither runs the IOEither produced by a ReaderReaderIOEither.
// Converts ReaderReaderIOEither[R, C, E, IOEither[E, A]] to ReaderReaderIOEither[R, C, E, A];
// a failed IOEither fails the computation.
//
// See Also:
//   - ChainIOEitherK: FlattenIOEither is ChainIOEitherK with the identity function
//   - FlattenIO: Similar but the IO action cannot fail
//
//go:inline
func FlattenIOEither[R, C, E, A any](mma ReaderReaderIOEither[R, C, E, IOEither[E, A]]) ReaderReaderIOEither[R, C, E, A] {
	// fused: MonadChainIOEitherK with F.Identity calls the identity through a function value
	return func(r R) ReaderIOEither[C, E, A] {
		riomma := mma(r)
		return func(c C) IOEither[E, A] {
			iomma := riomma(c)
			return func() Either[E, A] {
				emma := iomma()
				ma, e := either.Unwrap(emma)
				if either.IsLeft(emma) {
					return either.Left[A](e)
				}
				return ma()
			}
		}
	}
}

// FromEither lifts an Either into a ReaderReaderIOEither context.
//
//go:inline
func FromEither[R, C, E, A any](t Either[E, A]) ReaderReaderIOEither[R, C, E, A] {
	// fused: reader.Of over RIOE.FromEither goes through the readerio.Of dictionary
	return func(R) ReaderIOEither[C, E, A] {
		return func(C) IOEither[E, A] {
			return func() Either[E, A] { return t }
		}
	}
}

// RightReader lifts a Reader into a ReaderReaderIOEither, placing the result in the Right side.
//
//go:inline
func RightReader[C, E, R, A any](ma Reader[R, A]) ReaderReaderIOEither[R, C, E, A] {
	// fused: reader.MonadMap with RIOE.Right calls the lift through a function value;
	// ma is applied when the outer environment is supplied
	return func(r R) ReaderIOEither[C, E, A] {
		a := ma(r)
		return func(C) IOEither[E, A] {
			return IOE.Right[E](a)
		}
	}
}

// LeftReader lifts a Reader into a ReaderReaderIOEither, placing the result in the Left (error) side.
//
//go:inline
func LeftReader[C, A, R, E any](ma Reader[R, E]) ReaderReaderIOEither[R, C, E, A] {
	// fused: reader.MonadMap with RIOE.Left calls the lift through a function value;
	// ma is applied when the outer environment is supplied
	return func(r R) ReaderIOEither[C, E, A] {
		e := ma(r)
		return func(C) IOEither[E, A] {
			return IOE.Left[A](e)
		}
	}
}

// FromReader lifts a Reader into a ReaderReaderIOEither context.
//
//go:inline
func FromReader[C, E, R, A any](ma Reader[R, A]) ReaderReaderIOEither[R, C, E, A] {
	return RightReader[C, E](ma)
}

// RightIO lifts an IO into a ReaderReaderIOEither, placing the result in the Right side.
//
//go:inline
func RightIO[R, C, E, A any](ma IO[A]) ReaderReaderIOEither[R, C, E, A] {
	// fused: reader.Of over RIOE.RightIO goes through function.Pipe2
	return func(R) ReaderIOEither[C, E, A] {
		return func(C) IOEither[E, A] {
			return IOE.RightIO[E](ma)
		}
	}
}

// LeftIO lifts an IO into a ReaderReaderIOEither, placing the result in the Left (error) side.
//
//go:inline
func LeftIO[R, C, A, E any](ma IO[E]) ReaderReaderIOEither[R, C, E, A] {
	// fused: reader.Of over RIOE.LeftIO goes through function.Pipe2
	return func(R) ReaderIOEither[C, E, A] {
		return func(C) IOEither[E, A] {
			return IOE.LeftIO[A](ma)
		}
	}
}

// FromIO lifts an IO into a ReaderReaderIOEither context.
//
//go:inline
func FromIO[R, C, E, A any](ma IO[A]) ReaderReaderIOEither[R, C, E, A] {
	return RightIO[R, C, E](ma)
}

// FromIOEither lifts an IOEither into a ReaderReaderIOEither context.
//
//go:inline
func FromIOEither[R, C, E, A any](ma IOEither[E, A]) ReaderReaderIOEither[R, C, E, A] {
	return func(R) ReaderIOEither[C, E, A] {
		return func(C) IOEither[E, A] {
			return ma
		}
	}
}

// FromReaderEither lifts a ReaderEither into a ReaderReaderIOEither context.
//
//go:inline
func FromReaderEither[R, C, E, A any](ma RE.ReaderEither[R, E, A]) ReaderReaderIOEither[R, C, E, A] {
	// fused: reader.MonadMap with RIOE.FromEither calls the lift through a function value;
	// ma is applied when the outer environment is supplied
	return func(r R) ReaderIOEither[C, E, A] {
		ea := ma(r)
		return func(C) IOEither[E, A] {
			return IOE.FromEither(ea)
		}
	}
}

// Ask returns a ReaderReaderIOEither that retrieves the outer context.
//
//go:inline
func Ask[R, C, E any]() ReaderReaderIOEither[R, C, E, R] {
	// fused: fromreader.Ask goes through FromReader with function.Identity
	return func(r R) ReaderIOEither[C, E, R] {
		return func(C) IOEither[E, R] {
			return IOE.Right[E](r)
		}
	}
}

// Asks returns a ReaderReaderIOEither that retrieves a value derived from the outer context.
//
//go:inline
func Asks[C, E, R, A any](r Reader[R, A]) ReaderReaderIOEither[R, C, E, A] {
	return FromReader[C, E](r)
}

// FromOption converts an Option to a ReaderReaderIOEither.
// If the Option is None, the provided function is called to produce the error.
//
//go:inline
func FromOption[R, C, A, E any](onNone Lazy[E]) func(Option[A]) ReaderReaderIOEither[R, C, E, A] {
	// fused: fromeither.FromOption composes with F.Flow2; the option is converted
	// (and onNone called) when the function is applied, as before
	return func(o Option[A]) ReaderReaderIOEither[R, C, E, A] {
		return FromEither[R, C](either.FromOption[A](onNone)(o))
	}
}

// FromPredicate creates a ReaderReaderIOEither from a predicate.
// If the predicate returns false, the onFalse function is called to produce the error.
//
//go:inline
func FromPredicate[R, C, E, A any](pred func(A) bool, onFalse func(A) E) func(A) ReaderReaderIOEither[R, C, E, A] {
	// fused: fromeither.FromPredicate composes with F.Flow2; pred and onFalse are called
	// when the function is applied, as before
	return func(a A) ReaderReaderIOEither[R, C, E, A] {
		return FromEither[R, C](either.FromPredicate(pred, onFalse)(a))
	}
}

// MonadAlt tries the first computation, and if it fails, tries the second.
//
//go:inline
func MonadAlt[R, C, E, A any](first ReaderReaderIOEither[R, C, E, A], second Lazy[ReaderReaderIOEither[R, C, E, A]]) ReaderReaderIOEither[R, C, E, A] {
	// fused: readert.MonadAlt over RIOE.MonadAlt builds a lazy closure per environment and an Either
	// fold per run; second is evaluated and applied to both environments only when first fails
	return func(r R) ReaderIOEither[C, E, A] {
		riofirst := first(r)
		return func(c C) IOEither[E, A] {
			iofirst := riofirst(c)
			return func() Either[E, A] {
				if ea := iofirst(); either.IsRight(ea) {
					return ea
				}
				return second()(r)(c)()
			}
		}
	}
}

// Alt returns a function that tries an alternative computation if the first fails.
// This is the curried version of MonadAlt.
//
//go:inline
func Alt[R, C, E, A any](second Lazy[ReaderReaderIOEither[R, C, E, A]]) Operator[R, C, E, A, A] {
	return func(first ReaderReaderIOEither[R, C, E, A]) ReaderReaderIOEither[R, C, E, A] {
		return MonadAlt(first, second)
	}
}

// MonadFlap applies a value to a function wrapped in a context.
//
//go:inline
func MonadFlap[R, C, E, B, A any](fab ReaderReaderIOEither[R, C, E, func(A) B], a A) ReaderReaderIOEither[R, C, E, B] {
	// fused: functor.MonadFlap builds a second closure on top of MonadMap
	return func(r R) ReaderIOEither[C, E, B] {
		riofab := fab(r)
		return func(c C) IOEither[E, B] {
			return IOE.MonadFlap(riofab(c), a)
		}
	}
}

// Flap returns a function that applies a fixed value to a function in a context.
// This is the curried version of MonadFlap.
//
//go:inline
func Flap[R, C, E, B, A any](a A) Operator[R, C, E, func(A) B, B] {
	return func(fab ReaderReaderIOEither[R, C, E, func(A) B]) ReaderReaderIOEither[R, C, E, B] {
		return MonadFlap(fab, a)
	}
}

// MonadMapLeft applies a function to the error value, leaving success unchanged.
//
//go:inline
func MonadMapLeft[R, C, E1, E2, A any](fa ReaderReaderIOEither[R, C, E1, A], f func(E1) E2) ReaderReaderIOEither[R, C, E2, A] {
	// fused: reader.MonadMap with RIOE.MapLeft builds an operator closure per call
	return func(r R) ReaderIOEither[C, E2, A] {
		rioa := fa(r)
		return func(c C) IOEither[E2, A] {
			return IOE.MonadMapLeft(rioa(c), f)
		}
	}
}

// MapLeft returns a function that transforms the error channel.
// This is the curried version of MonadMapLeft.
//
//go:inline
func MapLeft[R, C, A, E1, E2 any](f func(E1) E2) func(ReaderReaderIOEither[R, C, E1, A]) ReaderReaderIOEither[R, C, E2, A] {
	return func(fa ReaderReaderIOEither[R, C, E1, A]) ReaderReaderIOEither[R, C, E2, A] {
		return MonadMapLeft(fa, f)
	}
}

// Read executes a ReaderReaderIOEither by providing a concrete outer environment value.
//
//go:inline
func Read[C, E, A, R any](r R) func(ReaderReaderIOEither[R, C, E, A]) ReaderIOEither[C, E, A] {
	return reader.Read[ReaderIOEither[C, E, A]](r)
}

// ReadIOEither executes a ReaderReaderIOEither by providing an outer environment obtained from an IOEither.
//
//go:inline
func ReadIOEither[A, R, C, E any](rio IOEither[E, R]) func(ReaderReaderIOEither[R, C, E, A]) ReaderIOEither[C, E, A] {
	return F.Flow2(
		F.Flip[R, C, IOEither[E, A]],
		reader.Map[C](F.Flow2(
			ioeither.Chain[E, R, A],
			reader.Read[IOEither[E, A]](rio),
		)),
	)
}

// ReadIO executes a ReaderReaderIOEither by providing an outer environment obtained from an IO.
//
//go:inline
func ReadIO[C, E, A, R any](rio IO[R]) func(ReaderReaderIOEither[R, C, E, A]) ReaderIOEither[C, E, A] {
	return F.Flow2(
		F.Flip[R, C, IOEither[E, A]],
		reader.Map[C](F.Flow2(
			io.Chain[R, Either[E, A]],
			reader.Read[IOEither[E, A]](rio),
		)),
	)
}

// MonadChainLeft chains a computation on the error channel, allowing error recovery or transformation.
//
//go:inline
func MonadChainLeft[R, C, EA, EB, A any](fa ReaderReaderIOEither[R, C, EA, A], f Kleisli[R, C, EB, EA, A]) ReaderReaderIOEither[R, C, EB, A] {
	// fused: readert.MonadChain over RIOE.MonadChainLeft builds a Kleisli closure per environment;
	// f(e) is applied to both environments when the IO runs
	return func(r R) ReaderIOEither[C, EB, A] {
		rioa := fa(r)
		return func(c C) IOEither[EB, A] {
			ioa := rioa(c)
			return func() Either[EB, A] {
				ea := ioa()
				a, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					return f(e)(r)(c)()
				}
				return either.Right[EB](a)
			}
		}
	}
}

// ChainLeft returns a function that chains a computation on the error channel.
// This is the curried version of MonadChainLeft.
//
//go:inline
func ChainLeft[R, C, EA, EB, A any](f Kleisli[R, C, EB, EA, A]) func(ReaderReaderIOEither[R, C, EA, A]) ReaderReaderIOEither[R, C, EB, A] {
	return func(fa ReaderReaderIOEither[R, C, EA, A]) ReaderReaderIOEither[R, C, EB, A] {
		return MonadChainLeft(fa, f)
	}
}

// Delay creates an operation that passes in the value after some delay.
//
//go:inline
func Delay[R, C, E, A any](delay time.Duration) Operator[R, C, E, A, A] {
	return reader.Map[R](RIOE.Delay[C, E, A](delay))
}

// After creates an operation that passes after the given time.Time.
//
//go:inline
func After[R, C, E, A any](timestamp time.Time) Operator[R, C, E, A, A] {
	return reader.Map[R](RIOE.After[C, E, A](timestamp))
}

// Defer creates a ReaderReaderIOEither lazily via a generator function.
// The generator is called each time the ReaderReaderIOEither is executed.
func Defer[R, C, E, A any](fa Lazy[ReaderReaderIOEither[R, C, E, A]]) ReaderReaderIOEither[R, C, E, A] {
	return F.Flow3(
		io.Flap[ReaderIOEither[C, E, A], R],
		reader.Read[Lazy[ReaderIOEither[C, E, A]]](fa),
		RIOE.Defer[C, E, A],
	)
}

// ChainFirstLeft chains a computation that depends on the Left value (error) but
// discards its result, preserving the original Left value.
//
// This is useful for performing side effects or additional computations when an
// error occurs, while maintaining the original error in the result. The function
// executes only when the input is Left (error case).
//
// Type Parameters:
//   - A: Success value type
//   - R: Outer reader environment type
//   - C: Inner reader environment type
//   - EA: Original error type
//   - EB: Error type of the chained computation
//   - B: Type of the chained computation's success value (discarded)
//
// Parameters:
//   - f: Kleisli arrow that takes the error and returns a new ReaderReaderIOEither computation
//
// Returns:
//   - An operator that transforms a ReaderReaderIOEither, executing f on Left values
//
// Example:
//
//	type OuterCfg struct{ AppName string }
//	type InnerCfg struct{ LogLevel string }
//
//	logError := func(err error) ReaderReaderIOEither[OuterCfg, InnerCfg, error, F.Void] {
//	    return func(outer OuterCfg) ReaderIOEither[InnerCfg, error, F.Void] {
//	        return func(inner InnerCfg) func() IOE.IOEither[error, F.Void] {
//	            return func() IOE.IOEither[error, F.Void] {
//	                fmt.Printf("[%s][%s] Error: %v\n", outer.AppName, inner.LogLevel, err)
//	                return IOE.Of[error](F.VOID)
//	            }
//	        }
//	    }
//	}
//
//	computation := F.Pipe1(
//	    Left[OuterCfg, InnerCfg, int](errors.New("validation failed")),
//	    ChainFirstLeft[int](logError),
//	)
//
//	result := computation(OuterCfg{AppName: "MyApp"})(InnerCfg{LogLevel: "ERROR"})()
//	// Logs: [MyApp][ERROR] Error: validation failed
//	// Returns: Left(validation failed)
//
// See Also:
//   - ChainFirst: Chains on Right values instead of Left
//   - TapLeft: Alias for ChainFirstLeft
func ChainFirstLeft[A, R, C, EA, EB, B any](f Kleisli[R, C, EB, EA, B]) Operator[R, C, EA, A, A] {
	return func(ma ReaderReaderIOEither[R, C, EA, A]) ReaderReaderIOEither[R, C, EA, A] {
		return MonadChainFirstLeft(ma, f)
	}
}

// MonadChainFirstLeft is the monadic version of ChainFirstLeft.
//
// Chains a computation that depends on the Left value (error) but discards its
// result, preserving the original Left value. This is the uncurried version that
// takes both the ReaderReaderIOEither and the function as parameters.
//
// Type Parameters:
//   - R: Outer reader environment type
//   - C: Inner reader environment type
//   - EA: Original error type
//   - EB: Error type of the chained computation
//   - A: Success value type
//   - B: Type of the chained computation's success value (discarded)
//
// Parameters:
//   - ma: The input ReaderReaderIOEither computation
//   - f: Kleisli arrow that takes the error and returns a new ReaderReaderIOEither computation
//
// Returns:
//   - A ReaderReaderIOEither that executes f on Left values but preserves the original error
//
// Example:
//
//	type OuterCfg struct{ RetryCount int }
//	type InnerCfg struct{ Timeout time.Duration }
//
//	incrementRetry := func(err error) ReaderReaderIOEither[OuterCfg, InnerCfg, error, F.Void] {
//	    return func(outer OuterCfg) ReaderIOEither[InnerCfg, error, F.Void] {
//	        return func(inner InnerCfg) func() IOE.IOEither[error, F.Void] {
//	            return func() IOE.IOEither[error, F.Void] {
//	                outer.RetryCount++
//	                return IOE.Of[error](F.VOID)
//	            }
//	        }
//	    }
//	}
//
//	failedOp := Left[OuterCfg, InnerCfg, string](errors.New("network timeout"))
//	result := MonadChainFirstLeft(failedOp, incrementRetry)
//	// Increments retry count but returns: Left(network timeout)
//
// See Also:
//   - ChainFirstLeft: Curried version
//   - MonadChainFirst: Chains on Right values instead of Left
func MonadChainFirstLeft[R, C, EA, EB, A, B any](ma ReaderReaderIOEither[R, C, EA, A], f Kleisli[R, C, EB, EA, B]) ReaderReaderIOEither[R, C, EA, A] {
	// fused: readert.MonadChainFirst over RIOE.MonadChainFirstLeft builds a Kleisli, a Map and a
	// constant closure per run; the original Left is kept whatever f(e) yields
	return func(r R) ReaderIOEither[C, EA, A] {
		rioa := ma(r)
		return func(c C) IOEither[EA, A] {
			ioa := rioa(c)
			return func() Either[EA, A] {
				ea := ioa()
				_, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					f(e)(r)(c)()
				}
				return ea
			}
		}
	}
}

// TapLeft is an alias for ChainFirstLeft.
//
// Chains a computation that depends on the Left value (error) but discards its
// result, preserving the original Left value. The name "Tap" emphasizes the
// side-effect nature of the operation.
//
// This is useful for logging, metrics, or other side effects when an error occurs,
// without modifying the error value itself.
//
// Type Parameters:
//   - A: Success value type
//   - R: Outer reader environment type
//   - C: Inner reader environment type
//   - EA: Original error type
//   - EB: Error type of the chained computation
//   - B: Type of the chained computation's success value (discarded)
//
// Parameters:
//   - f: Kleisli arrow that takes the error and returns a new ReaderReaderIOEither computation
//
// Returns:
//   - An operator that transforms a ReaderReaderIOEither, executing f on Left values
//
// Example:
//
//	type OuterMetrics struct{ ErrorCount int }
//	type InnerMetrics struct{ LastError time.Time }
//
//	recordError := func(err error) ReaderReaderIOEither[OuterMetrics, InnerMetrics, error, F.Void] {
//	    return func(outer OuterMetrics) ReaderIOEither[InnerMetrics, error, F.Void] {
//	        return func(inner InnerMetrics) func() IOE.IOEither[error, F.Void] {
//	            return func() IOE.IOEither[error, F.Void] {
//	                outer.ErrorCount++
//	                inner.LastError = time.Now()
//	                return IOE.Of[error](F.VOID)
//	            }
//	        }
//	    }
//	}
//
//	pipeline := F.Pipe1(
//	    Left[OuterMetrics, InnerMetrics, int](errors.New("database error")),
//	    TapLeft[int](recordError),
//	)
//
//	result := pipeline(OuterMetrics{})(InnerMetrics{})()
//	// Increments error count and records timestamp
//	// Returns: Left(database error)
//
// See Also:
//   - ChainFirstLeft: The underlying implementation
//   - Tap: Taps on Right values instead of Left
func TapLeft[A, R, C, EA, EB, B any](f Kleisli[R, C, EB, EA, B]) Operator[R, C, EA, A, A] {
	return ChainFirstLeft[A](f)
}

// MonadTapLeft is the monadic version of TapLeft.
//
// Chains a computation that depends on the Left value (error) but discards its
// result, preserving the original Left value. This is the uncurried version that
// takes both the ReaderReaderIOEither and the function as parameters. The name "Tap"
// emphasizes the side-effect nature of the operation.
//
// Type Parameters:
//   - R: Outer reader environment type
//   - C: Inner reader environment type
//   - EA: Original error type
//   - EB: Error type of the chained computation
//   - A: Success value type
//   - B: Type of the chained computation's success value (discarded)
//
// Parameters:
//   - ma: The input ReaderReaderIOEither computation
//   - f: Kleisli arrow that takes the error and returns a new ReaderReaderIOEither computation
//
// Returns:
//   - A ReaderReaderIOEither that executes f on Left values but preserves the original error
//
// Example:
//
//	type OuterLogger struct{ Prefix string }
//	type InnerLogger struct{ Verbose bool }
//
//	logFailure := func(err error) ReaderReaderIOEither[OuterLogger, InnerLogger, error, F.Void] {
//	    return func(outer OuterLogger) ReaderIOEither[InnerLogger, error, F.Void] {
//	        return func(inner InnerLogger) func() IOE.IOEither[error, F.Void] {
//	            return func() IOE.IOEither[error, F.Void] {
//	                if inner.Verbose {
//	                    fmt.Printf("%s: %v\n", outer.Prefix, err)
//	                }
//	                return IOE.Of[error](F.VOID)
//	            }
//	        }
//	    }
//	}
//
//	operation := Left[OuterLogger, InnerLogger, int](errors.New("parse error"))
//	result := MonadTapLeft(operation, logFailure)
//	// Logs the error with prefix if verbose mode is enabled
//	// Returns: Left(parse error)
//
// See Also:
//   - TapLeft: Curried version
//   - MonadTap: Taps on Right values instead of Left
func MonadTapLeft[R, C, EA, EB, A, B any](ma ReaderReaderIOEither[R, C, EA, A], f Kleisli[R, C, EB, EA, B]) ReaderReaderIOEither[R, C, EA, A] {
	return MonadChainFirstLeft(ma, f)
}

// ChainFirstLeftIOK chains an IO computation that depends on the Left value (error)
// but discards its result, preserving the original Left value.
//
// This is useful for performing IO side effects (like logging to a file or sending
// metrics) when an error occurs, while maintaining the original error in the result.
// The IO computation executes only when the input is Left (error case).
//
// Type Parameters:
//   - A: Success value type
//   - R: Outer reader environment type
//   - C: Inner reader environment type
//   - EA: Error type
//   - B: Type of the IO computation's result (discarded)
//
// Parameters:
//   - f: IO Kleisli arrow that takes the error and returns an IO computation
//
// Returns:
//   - An operator that transforms a ReaderReaderIOEither, executing f on Left values
//
// Example:
//
//	logToFile := func(err error) io.IO[F.Void] {
//	    return func() F.Void {
//	        log.Printf("Error occurred: %v\n", err)
//	        return F.VOID
//	    }
//	}
//
//	computation := F.Pipe1(
//	    Left[OuterCfg, InnerCfg, int](errors.New("database error")),
//	    ChainFirstLeftIOK[int, OuterCfg, InnerCfg](logToFile),
//	)
//
//	result := computation(OuterCfg{})(InnerCfg{})()
//	// Logs: Error occurred: database error
//	// Returns: Left(database error)
//
// See Also:
//   - ChainFirstLeft: Chains ReaderReaderIOEither computations on Left values
//   - TapLeftIOK: Alias for ChainFirstLeftIOK
func ChainFirstLeftIOK[A, R, C, EA, B any](f io.Kleisli[EA, B]) Operator[R, C, EA, A, A] {
	return func(ma ReaderReaderIOEither[R, C, EA, A]) ReaderReaderIOEither[R, C, EA, A] {
		return MonadChainFirstLeftIOK[R, C](ma, f)
	}
}

// MonadChainFirstLeftIOK is the monadic version of ChainFirstLeftIOK.
//
// Chains an IO computation that depends on the Left value (error) but discards its
// result, preserving the original Left value. This is the uncurried version that
// takes both the ReaderReaderIOEither and the IO function as parameters.
//
// Type Parameters:
//   - R: Outer reader environment type
//   - C: Inner reader environment type
//   - EA: Error type
//   - A: Success value type
//   - B: Type of the IO computation's result (discarded)
//
// Parameters:
//   - ma: The input ReaderReaderIOEither computation
//   - f: IO Kleisli arrow that takes the error and returns an IO computation
//
// Returns:
//   - A ReaderReaderIOEither that executes f on Left values but preserves the original error
//
// Example:
//
//	incrementCounter := func(err error) io.IO[F.Void] {
//	    return func() F.Void {
//	        errorCounter++
//	        return F.VOID
//	    }
//	}
//
//	failedOp := Left[OuterCfg, InnerCfg, string](errors.New("timeout"))
//	result := MonadChainFirstLeftIOK(failedOp, incrementCounter)
//	// Increments counter but returns: Left(timeout)
//
// See Also:
//   - ChainFirstLeftIOK: Curried version
//   - MonadChainFirstLeft: Chains ReaderReaderIOEither computations on Left values
func MonadChainFirstLeftIOK[R, C, EA, A, B any](ma ReaderReaderIOEither[R, C, EA, A], f io.Kleisli[EA, B]) ReaderReaderIOEither[R, C, EA, A] {
	// fused: MonadChainFirstLeft with F.Flow2(f, FromIO) builds a FromIO closure per run
	return func(r R) ReaderIOEither[C, EA, A] {
		rioa := ma(r)
		return func(c C) IOEither[EA, A] {
			ioa := rioa(c)
			return func() Either[EA, A] {
				ea := ioa()
				_, e := either.Unwrap(ea)
				if either.IsLeft(ea) {
					f(e)()
				}
				return ea
			}
		}
	}
}

// TapLeftIOK is an alias for ChainFirstLeftIOK.
//
// Chains an IO computation that depends on the Left value (error) but discards its
// result, preserving the original Left value. The name "Tap" emphasizes the
// side-effect nature of the IO operation.
//
// This is useful for IO side effects like logging to files, sending metrics to
// external services, or updating counters when an error occurs, without modifying
// the error value itself.
//
// Type Parameters:
//   - A: Success value type
//   - R: Outer reader environment type
//   - C: Inner reader environment type
//   - EA: Error type
//   - B: Type of the IO computation's result (discarded)
//
// Parameters:
//   - f: IO Kleisli arrow that takes the error and returns an IO computation
//
// Returns:
//   - An operator that transforms a ReaderReaderIOEither, executing f on Left values
//
// Example:
//
//	sendAlert := func(err error) io.IO[F.Void] {
//	    return func() F.Void {
//	        alertService.Send("Critical error: " + err.Error())
//	        return F.VOID
//	    }
//	}
//
//	pipeline := F.Pipe1(
//	    Left[OuterCfg, InnerCfg, int](errors.New("critical failure")),
//	    TapLeftIOK[int, OuterCfg, InnerCfg](sendAlert),
//	)
//
//	result := pipeline(OuterCfg{})(InnerCfg{})()
//	// Sends alert to external service
//	// Returns: Left(critical failure)
//
// See Also:
//   - ChainFirstLeftIOK: The underlying implementation
//   - TapLeft: Taps with ReaderReaderIOEither computations
func TapLeftIOK[A, R, C, EA, B any](f io.Kleisli[EA, B]) Operator[R, C, EA, A, A] {
	return ChainFirstLeftIOK[A, R, C](f)
}

// MonadTapLeftIOK is the monadic version of TapLeftIOK.
//
// Chains an IO computation that depends on the Left value (error) but discards its
// result, preserving the original Left value. This is the uncurried version that
// takes both the ReaderReaderIOEither and the IO function as parameters. The name
// "Tap" emphasizes the side-effect nature of the IO operation.
//
// Type Parameters:
//   - R: Outer reader environment type
//   - C: Inner reader environment type
//   - EA: Error type
//   - A: Success value type
//   - B: Type of the IO computation's result (discarded)
//
// Parameters:
//   - ma: The input ReaderReaderIOEither computation
//   - f: IO Kleisli arrow that takes the error and returns an IO computation
//
// Returns:
//   - A ReaderReaderIOEither that executes f on Left values but preserves the original error
//
// Example:
//
//	writeToLog := func(err error) io.IO[F.Void] {
//	    return func() F.Void {
//	        logFile.WriteString(fmt.Sprintf("[ERROR] %v\n", err))
//	        return F.VOID
//	    }
//	}
//
//	operation := Left[OuterCfg, InnerCfg, int](errors.New("parse error"))
//	result := MonadTapLeftIOK(operation, writeToLog)
//	// Writes error to log file
//	// Returns: Left(parse error)
//
// See Also:
//   - TapLeftIOK: Curried version
//   - MonadTapLeft: Taps with ReaderReaderIOEither computations
func MonadTapLeftIOK[R, C, EA, A, B any](ma ReaderReaderIOEither[R, C, EA, A], f io.Kleisli[EA, B]) ReaderReaderIOEither[R, C, EA, A] {
	return MonadChainFirstLeftIOK(ma, f)
}
