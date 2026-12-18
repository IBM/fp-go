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

package readerioresult_test

// Law tests pinning the fused operators to the generic derivations they
// replaced, including the order of side effects.

import (
	"errors"
	"fmt"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/idiomatic/ioresult"
	RIOR "github.com/IBM/fp-go/v2/idiomatic/readerioresult"
	"github.com/IBM/fp-go/v2/internal/chain"
	"github.com/IBM/fp-go/v2/internal/fromeither"
	"github.com/IBM/fp-go/v2/internal/fromio"
	"github.com/IBM/fp-go/v2/internal/fromreader"
	"github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/readert"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerio"
	"github.com/stretchr/testify/assert"
)

var (
	errLaw  = errors.New("law")
	errLaw2 = errors.New("law2")
)

// effects records the order of side effects of a law run.
type effects struct{ log []string }

func (e *effects) add(s string) { e.log = append(e.log, s) }

// src builds a computation that logs when applied to the environment and when run.
func (e *effects) src(name string, ok bool, a int) RIOR.ReaderIOResult[int, int] {
	return func(r int) ioresult.IOResult[int] {
		e.add(fmt.Sprintf("%s.r%d", name, r))
		return func() (int, error) {
			e.add(name + ".io")
			if ok {
				return a + r, nil
			}
			return a, errLaw
		}
	}
}

func (e *effects) kleisli(name string, ok bool) RIOR.Kleisli[int, int, int] {
	return func(a int) RIOR.ReaderIOResult[int, int] {
		e.add(fmt.Sprintf("%s.k%d", name, a))
		return e.src(name, ok, a*10)
	}
}

type outcome struct {
	A   any
	Err error
	Log []string
}

// lawRun builds and runs a computation, recording build, reader and IO effects separately.
func lawRun[A any](build func(e *effects) RIOR.ReaderIOResult[int, A]) outcome {
	e := &effects{}
	ma := build(e)
	e.add("built")
	io := ma(3)
	e.add("applied")
	a, err := io()
	return outcome{a, err, e.log}
}

func assertLaw[A any](t *testing.T, name string, got, want func(e *effects) RIOR.ReaderIOResult[int, A]) {
	t.Helper()
	assert.Equal(t, lawRun(want), lawRun(got), name)
}

var bools = []bool{true, false}

type rior[A any] = RIOR.ReaderIOResult[int, A]

// srcA is the generic form of src, returning a fixed value or (a, errLaw).
func srcA[A any](e *effects, name string, ok bool, a A) rior[A] {
	return func(r int) ioresult.IOResult[A] {
		e.add(fmt.Sprintf("%s.r%d", name, r))
		return func() (A, error) {
			e.add(name + ".io")
			if ok {
				return a, nil
			}
			return a, errLaw
		}
	}
}

// pure builds a computation that logs only when applied to the environment, safe for parallel IO.
func pure[A any](e *effects, name string, ok bool, a A, err error) rior[A] {
	return func(r int) ioresult.IOResult[A] {
		e.add(fmt.Sprintf("%s.r%d", name, r))
		return func() (A, error) {
			if ok {
				return a, nil
			}
			return a, err
		}
	}
}

func (e *effects) errK(name string, ok bool) RIOR.Kleisli[int, error, int] {
	return func(err error) rior[int] {
		e.add(fmt.Sprintf("%s.k%v", name, err))
		return e.src(name, ok, 7)
	}
}

func (e *effects) eitherK(name string, ok bool) either.Kleisli[error, int, int] {
	return func(a int) either.Either[error, int] {
		e.add(fmt.Sprintf("%s.k%d", name, a))
		if ok {
			return either.Right[error](a * 2)
		}
		return either.Left[int](errLaw2)
	}
}

func (e *effects) readerK(name string) reader.Kleisli[int, int, int] {
	return func(a int) reader.Reader[int, int] {
		e.add(fmt.Sprintf("%s.k%d", name, a))
		return func(r int) int {
			e.add(fmt.Sprintf("%s.r%d", name, r))
			return a*10 + r
		}
	}
}

func (e *effects) readerIOK(name string) readerio.Kleisli[int, int, int] {
	return func(a int) readerio.ReaderIO[int, int] {
		e.add(fmt.Sprintf("%s.k%d", name, a))
		return func(r int) io.IO[int] {
			e.add(fmt.Sprintf("%s.r%d", name, r))
			return func() int {
				e.add(name + ".io")
				return a*10 + r
			}
		}
	}
}

func (e *effects) ioK(name string) io.Kleisli[int, int] {
	return func(a int) io.IO[int] {
		e.add(fmt.Sprintf("%s.k%d", name, a))
		return func() int {
			e.add(name + ".io")
			return a * 10
		}
	}
}

// old derivations, restated from the bodies the fused operators replaced

func oldMonadMap[A, B any](fa rior[A], f func(A) B) rior[B] {
	return function.Flow2(fa, ioresult.Map(f))
}

func oldMap[A, B any](f func(A) B) RIOR.Operator[int, A, B] {
	mp := ioresult.Map(f)
	return func(ri rior[A]) rior[B] {
		return function.Flow2(ri, mp)
	}
}

func oldMonadChain[A, B any](fa rior[A], f RIOR.Kleisli[int, A, B]) rior[B] {
	return func(r int) ioresult.IOResult[B] {
		return function.Pipe1(
			fa(r),
			ioresult.Chain(func(a A) ioresult.IOResult[B] {
				return f(a)(r)
			}),
		)
	}
}

func oldChain[A, B any](f RIOR.Kleisli[int, A, B]) RIOR.Operator[int, A, B] {
	return function.Bind2nd(oldMonadChain[A, B], f)
}

func oldMonadChainFirst[A, B any](fa rior[A], f RIOR.Kleisli[int, A, B]) rior[A] {
	return chain.MonadChainFirst(oldMonadChain[A, A], oldMonadMap[B, A], fa, f)
}

func oldChainFirst[A, B any](f RIOR.Kleisli[int, A, B]) RIOR.Operator[int, A, A] {
	return chain.ChainFirst(oldChain[A, A], oldMap[B, A], f)
}

func oldFromEither[A any](t either.Either[error, A]) rior[A] {
	return func(r int) ioresult.IOResult[A] {
		return func() (A, error) {
			return either.Unwrap(t)
		}
	}
}

func oldRightReader[A any](ma reader.Reader[int, A]) rior[A] {
	return function.Flow2(ma, ioresult.Right[A])
}

func oldLeftReader[A any](ma reader.Reader[int, error]) rior[A] {
	return function.Flow2(ma, ioresult.Left[A])
}

func oldFromReaderIO[A any](ma readerio.ReaderIO[int, A]) rior[A] {
	return function.Flow2(ma, ioresult.FromIO[A])
}

func oldFromIO[A any](ma io.IO[A]) rior[A] {
	return function.Pipe2(ma, ioresult.RightIO[A], RIOR.FromIOResult[int, A])
}

func oldLeftIO[A any](ma io.IO[error]) rior[A] {
	return function.Pipe2(ma, ioresult.LeftIO[A], RIOR.FromIOResult[int, A])
}

type law = func(e *effects) rior[int]

func TestFusedLaws_Map(t *testing.T) {
	double := func(a int) int { return a * 2 }
	for _, ok := range bools {
		name := fmt.Sprint(ok)
		assertLaw(t, "MonadMap "+name,
			func(e *effects) rior[int] { return RIOR.MonadMap(e.src("a", ok, 1), double) },
			func(e *effects) rior[int] { return oldMonadMap(e.src("a", ok, 1), double) })
		assertLaw(t, "Map "+name,
			func(e *effects) rior[int] { return RIOR.Map[int](double)(e.src("a", ok, 1)) },
			func(e *effects) rior[int] { return oldMap(double)(e.src("a", ok, 1)) })
		assertLaw(t, "MonadMapTo "+name,
			func(e *effects) rior[int] { return RIOR.MonadMapTo(e.src("a", ok, 1), 9) },
			func(e *effects) rior[int] { return oldMonadMap(e.src("a", ok, 1), function.Constant1[int](9)) })
		assertLaw(t, "MapTo "+name,
			func(e *effects) rior[int] { return RIOR.MapTo[int, int](9)(e.src("a", ok, 1)) },
			func(e *effects) rior[int] { return oldMap(function.Constant1[int](9))(e.src("a", ok, 1)) })
		assertLaw(t, "MonadFlap "+name,
			func(e *effects) rior[int] { return RIOR.MonadFlap(srcA(e, "f", ok, double), 4) },
			func(e *effects) rior[int] {
				return functor.MonadFlap(oldMonadMap[func(int) int, int], srcA(e, "f", ok, double), 4)
			})
		assertLaw(t, "Flap "+name,
			func(e *effects) rior[int] { return RIOR.Flap[int, int](4)(srcA(e, "f", ok, double)) },
			func(e *effects) rior[int] {
				return functor.Flap(oldMap[func(int) int, int], 4)(srcA(e, "f", ok, double))
			})
	}
}

func TestFusedLaws_Chain(t *testing.T) {
	for _, ok1 := range bools {
		for _, ok2 := range bools {
			name := fmt.Sprint(ok1, ok2)
			pairs := map[string][2]law{
				"MonadChain": {
					func(e *effects) rior[int] { return RIOR.MonadChain(e.src("a", ok1, 1), e.kleisli("f", ok2)) },
					func(e *effects) rior[int] { return oldMonadChain(e.src("a", ok1, 1), e.kleisli("f", ok2)) },
				},
				"Chain": {
					func(e *effects) rior[int] { return RIOR.Chain(e.kleisli("f", ok2))(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] { return oldChain(e.kleisli("f", ok2))(e.src("a", ok1, 1)) },
				},
				"MonadChainFirst": {
					func(e *effects) rior[int] { return RIOR.MonadChainFirst(e.src("a", ok1, 1), e.kleisli("f", ok2)) },
					func(e *effects) rior[int] { return oldMonadChainFirst(e.src("a", ok1, 1), e.kleisli("f", ok2)) },
				},
				"ChainFirst": {
					func(e *effects) rior[int] { return RIOR.ChainFirst(e.kleisli("f", ok2))(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] { return oldChainFirst(e.kleisli("f", ok2))(e.src("a", ok1, 1)) },
				},
				"Flatten": {
					func(e *effects) rior[int] { return RIOR.Flatten(srcA(e, "a", ok1, e.src("b", ok2, 2))) },
					func(e *effects) rior[int] {
						return oldMonadChain(srcA(e, "a", ok1, e.src("b", ok2, 2)), function.Identity[rior[int]])
					},
				},
			}
			for op, p := range pairs {
				assertLaw(t, op+" "+name, p[0], p[1])
			}
		}
	}
}

func TestFusedLaws_ChainK(t *testing.T) {
	for _, ok1 := range bools {
		for _, ok2 := range bools {
			name := fmt.Sprint(ok1, ok2)
			pairs := map[string][2]law{
				"MonadChainEitherK": {
					func(e *effects) rior[int] { return RIOR.MonadChainEitherK(e.src("a", ok1, 1), e.eitherK("f", ok2)) },
					func(e *effects) rior[int] {
						return fromeither.MonadChainEitherK(oldMonadChain[int, int], oldFromEither[int], e.src("a", ok1, 1), e.eitherK("f", ok2))
					},
				},
				"ChainEitherK": {
					func(e *effects) rior[int] { return RIOR.ChainEitherK[int](e.eitherK("f", ok2))(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] {
						return fromeither.ChainEitherK(oldChain[int, int], oldFromEither[int], e.eitherK("f", ok2))(e.src("a", ok1, 1))
					},
				},
				"MonadChainFirstEitherK": {
					func(e *effects) rior[int] {
						return RIOR.MonadChainFirstEitherK(e.src("a", ok1, 1), e.eitherK("f", ok2))
					},
					func(e *effects) rior[int] {
						return fromeither.MonadChainFirstEitherK(oldMonadChain[int, int], oldMonadMap[int, int], oldFromEither[int], e.src("a", ok1, 1), e.eitherK("f", ok2))
					},
				},
				"ChainFirstEitherK": {
					func(e *effects) rior[int] {
						return RIOR.ChainFirstEitherK[int](e.eitherK("f", ok2))(e.src("a", ok1, 1))
					},
					func(e *effects) rior[int] {
						return fromeither.ChainFirstEitherK(oldChain[int, int], oldMap[int, int], oldFromEither[int], e.eitherK("f", ok2))(e.src("a", ok1, 1))
					},
				},
				"MonadChainReaderK": {
					func(e *effects) rior[int] { return RIOR.MonadChainReaderK(e.src("a", ok1, 1), e.readerK("f")) },
					func(e *effects) rior[int] {
						return fromreader.MonadChainReaderK(oldMonadChain[int, int], oldRightReader[int], e.src("a", ok1, 1), e.readerK("f"))
					},
				},
				"ChainReaderK": {
					func(e *effects) rior[int] { return RIOR.ChainReaderK(e.readerK("f"))(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] {
						return fromreader.ChainReaderK(oldChain[int, int], oldRightReader[int], e.readerK("f"))(e.src("a", ok1, 1))
					},
				},
				"MonadChainFirstReaderK": {
					func(e *effects) rior[int] { return RIOR.MonadChainFirstReaderK(e.src("a", ok1, 1), e.readerK("f")) },
					func(e *effects) rior[int] {
						return fromreader.MonadChainFirstReaderK(oldMonadChainFirst[int, int], oldRightReader[int], e.src("a", ok1, 1), e.readerK("f"))
					},
				},
				"ChainFirstReaderK": {
					func(e *effects) rior[int] { return RIOR.ChainFirstReaderK(e.readerK("f"))(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] {
						return fromreader.ChainFirstReaderK(oldChainFirst[int, int], oldRightReader[int], e.readerK("f"))(e.src("a", ok1, 1))
					},
				},
				"MonadChainReaderIOK": {
					func(e *effects) rior[int] { return RIOR.MonadChainReaderIOK(e.src("a", ok1, 1), e.readerIOK("f")) },
					func(e *effects) rior[int] {
						return fromreader.MonadChainReaderK(oldMonadChain[int, int], oldFromReaderIO[int], e.src("a", ok1, 1), e.readerIOK("f"))
					},
				},
				"ChainReaderIOK": {
					func(e *effects) rior[int] { return RIOR.ChainReaderIOK(e.readerIOK("f"))(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] {
						return fromreader.ChainReaderK(oldChain[int, int], oldFromReaderIO[int], e.readerIOK("f"))(e.src("a", ok1, 1))
					},
				},
				"MonadChainFirstReaderIOK": {
					func(e *effects) rior[int] { return RIOR.MonadChainFirstReaderIOK(e.src("a", ok1, 1), e.readerIOK("f")) },
					func(e *effects) rior[int] {
						return fromreader.MonadChainFirstReaderK(oldMonadChainFirst[int, int], oldFromReaderIO[int], e.src("a", ok1, 1), e.readerIOK("f"))
					},
				},
				"ChainFirstReaderIOK": {
					func(e *effects) rior[int] { return RIOR.ChainFirstReaderIOK(e.readerIOK("f"))(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] {
						return fromreader.ChainFirstReaderK(oldChainFirst[int, int], oldFromReaderIO[int], e.readerIOK("f"))(e.src("a", ok1, 1))
					},
				},
				"MonadChainIOK": {
					func(e *effects) rior[int] { return RIOR.MonadChainIOK(e.src("a", ok1, 1), e.ioK("f")) },
					func(e *effects) rior[int] {
						return fromio.MonadChainIOK(oldMonadChain[int, int], oldFromIO[int], e.src("a", ok1, 1), e.ioK("f"))
					},
				},
				"ChainIOK": {
					func(e *effects) rior[int] { return RIOR.ChainIOK[int](e.ioK("f"))(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] {
						return fromio.ChainIOK(oldChain[int, int], oldFromIO[int], e.ioK("f"))(e.src("a", ok1, 1))
					},
				},
				"MonadChainFirstIOK": {
					func(e *effects) rior[int] { return RIOR.MonadChainFirstIOK(e.src("a", ok1, 1), e.ioK("f")) },
					func(e *effects) rior[int] {
						return fromio.MonadChainFirstIOK(oldMonadChain[int, int], oldMonadMap[int, int], oldFromIO[int], e.src("a", ok1, 1), e.ioK("f"))
					},
				},
				"ChainFirstIOK": {
					func(e *effects) rior[int] { return RIOR.ChainFirstIOK[int](e.ioK("f"))(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] {
						return fromio.ChainFirstIOK(oldChain[int, int], oldMap[int, int], oldFromIO[int], e.ioK("f"))(e.src("a", ok1, 1))
					},
				},
			}
			for op, p := range pairs {
				assertLaw(t, op+" "+name, p[0], p[1])
			}
		}
	}
}

func TestFusedLaws_Left(t *testing.T) {
	wrap := func(err error) error { return fmt.Errorf("w: %w", err) }
	for _, ok1 := range bools {
		for _, ok2 := range bools {
			name := fmt.Sprint(ok1, ok2)
			pairs := map[string][2]law{
				"MonadChainLeft": {
					func(e *effects) rior[int] { return RIOR.MonadChainLeft(e.src("a", ok1, 1), e.errK("f", ok2)) },
					func(e *effects) rior[int] {
						return readert.MonadChain[rior[int], rior[int]](ioresult.MonadChainLeft[int], e.src("a", ok1, 1), e.errK("f", ok2))
					},
				},
				"ChainLeft": {
					func(e *effects) rior[int] { return RIOR.ChainLeft(e.errK("f", ok2))(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] {
						return readert.Chain[rior[int], rior[int]](ioresult.ChainLeft[int], e.errK("f", ok2))(e.src("a", ok1, 1))
					},
				},
				"MonadMapLeft": {
					func(e *effects) rior[int] { return RIOR.MonadMapLeft(e.src("a", ok1, 1), wrap) },
					func(e *effects) rior[int] {
						return readert.MonadMap[rior[int], rior[int]](ioresult.MonadMapLeft[int], e.src("a", ok1, 1), wrap)
					},
				},
				"MapLeft": {
					func(e *effects) rior[int] { return RIOR.MapLeft[int, int](wrap)(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] {
						return readert.Map[rior[int], rior[int], int](ioresult.MapLeft[int], wrap)(e.src("a", ok1, 1))
					},
				},
				"MonadChainFirstLeft": {
					func(e *effects) rior[int] { return RIOR.MonadChainFirstLeft(e.src("a", ok1, 1), e.errK("f", ok2)) },
					func(e *effects) rior[int] {
						return readert.MonadChainFirst[rior[int], rior[int]](ioresult.MonadChainFirstLeft[int, int], e.src("a", ok1, 1), e.errK("f", ok2))
					},
				},
				"ChainFirstLeft": {
					func(e *effects) rior[int] { return RIOR.ChainFirstLeft[int](e.errK("f", ok2))(e.src("a", ok1, 1)) },
					func(e *effects) rior[int] {
						return readert.ChainFirst[rior[int], rior[int]](ioresult.ChainFirstLeft[int, int], e.errK("f", ok2))(e.src("a", ok1, 1))
					},
				},
			}
			for op, p := range pairs {
				assertLaw(t, op+" "+name, p[0], p[1])
			}
		}
	}
}

func TestFusedLaws_Ap(t *testing.T) {
	inc := func(a int) int { return a + 1 }
	for _, ok1 := range bools {
		for _, ok2 := range bools {
			name := fmt.Sprint(ok1, ok2)
			assertLaw(t, "Ap "+name,
				func(e *effects) rior[int] {
					return RIOR.Ap[int](pure(e, "a", ok2, 1, errLaw2))(pure(e, "f", ok1, inc, errLaw))
				},
				func(e *effects) rior[int] {
					return function.Bind2nd(RIOR.MonadAp[int, int, int], pure(e, "a", ok2, 1, errLaw2))(pure(e, "f", ok1, inc, errLaw))
				})
		}
	}
}

func TestFusedLaws_Constructors(t *testing.T) {
	for _, ok := range bools {
		name := fmt.Sprint(ok)
		var ei either.Either[error, int]
		if ok {
			ei = either.Right[error](5)
		} else {
			ei = either.Left[int](errLaw)
		}
		rd := func(e *effects) reader.Reader[int, int] {
			return func(r int) int { e.add(fmt.Sprintf("rd.r%d", r)); return r * 2 }
		}
		rio := func(e *effects) readerio.ReaderIO[int, int] {
			return func(r int) io.IO[int] {
				e.add(fmt.Sprintf("rio.r%d", r))
				return func() int { e.add("rio.io"); return r * 2 }
			}
		}
		mio := func(e *effects) io.IO[int] { return func() int { e.add("io"); return 6 } }
		eio := func(e *effects) io.IO[error] { return func() error { e.add("io"); return errLaw } }
		pairs := map[string][2]law{
			"FromEither": {
				func(*effects) rior[int] { return RIOR.FromEither[int](ei) },
				func(*effects) rior[int] { return oldFromEither[int](ei) },
			},
			"RightReader": {
				func(e *effects) rior[int] { return RIOR.RightReader(rd(e)) },
				func(e *effects) rior[int] { return oldRightReader(rd(e)) },
			},
			"FromReader": {
				func(e *effects) rior[int] { return RIOR.FromReader(rd(e)) },
				func(e *effects) rior[int] { return oldRightReader(rd(e)) },
			},
			"LeftReader": {
				func(e *effects) rior[int] {
					return RIOR.LeftReader[int](func(r int) error { e.add("lr"); return errLaw })
				},
				func(e *effects) rior[int] {
					return oldLeftReader[int](func(r int) error { e.add("lr"); return errLaw })
				},
			},
			"Asks": {
				func(e *effects) rior[int] { return RIOR.Asks(rd(e)) },
				func(e *effects) rior[int] { return fromreader.Asks(oldRightReader[int])(rd(e)) },
			},
			"Ask": {
				func(*effects) rior[int] { return RIOR.Ask[int]() },
				func(*effects) rior[int] { return fromreader.Ask(oldRightReader[int])() },
			},
			"RightReaderIO": {
				func(e *effects) rior[int] { return RIOR.RightReaderIO(rio(e)) },
				func(e *effects) rior[int] { return oldFromReaderIO(rio(e)) },
			},
			"FromReaderIO": {
				func(e *effects) rior[int] { return RIOR.FromReaderIO(rio(e)) },
				func(e *effects) rior[int] { return oldFromReaderIO(rio(e)) },
			},
			"RightIO": {
				func(e *effects) rior[int] { return RIOR.RightIO[int](mio(e)) },
				func(e *effects) rior[int] { return oldFromIO(mio(e)) },
			},
			"FromIO": {
				func(e *effects) rior[int] { return RIOR.FromIO[int, error](mio(e)) },
				func(e *effects) rior[int] { return oldFromIO(mio(e)) },
			},
			"LeftIO": {
				func(e *effects) rior[int] { return RIOR.LeftIO[int, int](eio(e)) },
				func(e *effects) rior[int] { return oldLeftIO[int](eio(e)) },
			},
		}
		for op, p := range pairs {
			assertLaw(t, op+" "+name, p[0], p[1])
		}
	}
}

func TestFusedLaws_Environment(t *testing.T) {
	for _, ok1 := range bools {
		for _, ok2 := range bools {
			name := fmt.Sprint(ok1, ok2)
			envIO := func(e *effects) ioresult.IOResult[int] {
				return func() (int, error) {
					e.add("env.io")
					if ok1 {
						return 8, nil
					}
					return 8, errLaw2
				}
			}
			f := func(e *effects) func(int) int {
				return func(r int) int { e.add(fmt.Sprintf("local%d", r)); return r + 100 }
			}
			g := func(a int) int { return a * 3 }
			pairs := map[string][2]law{
				"Local": {
					func(e *effects) rior[int] { return RIOR.Local[int](f(e))(e.src("a", ok2, 1)) },
					func(e *effects) rior[int] { return reader.Local[ioresult.IOResult[int]](f(e))(e.src("a", ok2, 1)) },
				},
				"ProMap": {
					func(e *effects) rior[int] { return RIOR.ProMap(f(e), g)(e.src("a", ok2, 1)) },
					func(e *effects) rior[int] { return reader.ProMap(f(e), ioresult.Map(g))(e.src("a", ok2, 1)) },
				},
				"ReadIOResult": {
					func(e *effects) rior[int] {
						return func(int) ioresult.IOResult[int] {
							return RIOR.ReadIOResult[int](envIO(e))(e.src("a", ok2, 1))
						}
					},
					func(e *effects) rior[int] {
						return func(int) ioresult.IOResult[int] {
							return function.Flow2(ioresult.Chain[int, int], RIOR.Read[int](envIO(e)))(e.src("a", ok2, 1))
						}
					},
				},
			}
			for op, p := range pairs {
				assertLaw(t, op+" "+name, p[0], p[1])
			}
		}
	}
}

func TestFusedLaws_Flip(t *testing.T) {
	for _, ok1 := range bools {
		for _, ok2 := range bools {
			name := fmt.Sprint(ok1, ok2)
			pairs := map[string][2]law{
				"Sequence": {
					func(e *effects) rior[int] { return RIOR.Sequence(srcA(e, "a", ok1, e.src("b", ok2, 2)))(5) },
					func(e *effects) rior[int] {
						return readert.Sequence(ioresult.Chain[rior[int], int], srcA(e, "a", ok1, e.src("b", ok2, 2)))(5)
					},
				},
				"SequenceReader": {
					func(e *effects) rior[int] {
						return RIOR.SequenceReader(srcA(e, "a", ok1, reader.Reader[int, int](e.readerK("b")(2))))(5)
					},
					func(e *effects) rior[int] {
						return readert.SequenceReader(ioresult.Map[reader.Reader[int, int], int], srcA(e, "a", ok1, reader.Reader[int, int](e.readerK("b")(2))))(5)
					},
				},
				"Traverse": {
					func(e *effects) rior[int] { return RIOR.Traverse[int](e.kleisli("f", ok2))(e.src("a", ok1, 1))(5) },
					func(e *effects) rior[int] {
						return readert.Traverse[rior[int]](ioresult.Map[int, rior[int]], ioresult.Chain[rior[int], int], e.kleisli("f", ok2))(e.src("a", ok1, 1))(5)
					},
				},
				"TraverseReader": {
					func(e *effects) rior[int] { return RIOR.TraverseReader[int](e.readerK("f"))(e.src("a", ok1, 1))(5) },
					func(e *effects) rior[int] {
						return readert.TraverseReader[rior[int]](ioresult.Map[int, reader.Reader[int, int]], ioresult.Map[reader.Reader[int, int], int], e.readerK("f"))(e.src("a", ok1, 1))(5)
					},
				},
			}
			for op, p := range pairs {
				assertLaw(t, op+" "+name, p[0], p[1])
			}
		}
	}
}
