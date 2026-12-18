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

	"github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/idiomatic/ioresult"
	RIOR "github.com/IBM/fp-go/v2/idiomatic/readerioresult"
	"github.com/IBM/fp-go/v2/internal/functor"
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
			pairs := map[string][2]law{}
			for op, p := range pairs {
				assertLaw(t, op+" "+name, p[0], p[1])
			}
		}
	}
}

func TestFusedLaws_Left(t *testing.T) {
	for _, ok1 := range bools {
		for _, ok2 := range bools {
			name := fmt.Sprint(ok1, ok2)
			pairs := map[string][2]law{}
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
		pairs := map[string][2]law{}
		for op, p := range pairs {
			assertLaw(t, op+" "+name, p[0], p[1])
		}
	}
}

func TestFusedLaws_Environment(t *testing.T) {
	for _, ok1 := range bools {
		for _, ok2 := range bools {
			name := fmt.Sprint(ok1, ok2)
			pairs := map[string][2]law{}
			for op, p := range pairs {
				assertLaw(t, op+" "+name, p[0], p[1])
			}
		}
	}
}
