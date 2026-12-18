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

package readerresult_test

// Law tests pinning the fused operators to the generic derivations they
// replaced: same results and the same effects in the same phase (building
// the computation or applying the environment), for succeeding and failing
// inputs. Every computation is run twice to catch state captured at build time.

import (
	"errors"
	"fmt"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	RR "github.com/IBM/fp-go/v2/idiomatic/readerresult"
	AP "github.com/IBM/fp-go/v2/internal/apply"
	"github.com/IBM/fp-go/v2/internal/array"
	C "github.com/IBM/fp-go/v2/internal/chain"
	FE "github.com/IBM/fp-go/v2/internal/fromeither"
	FR "github.com/IBM/fp-go/v2/internal/fromreader"
	FC "github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/reader"
	RES "github.com/IBM/fp-go/v2/result"
	T "github.com/IBM/fp-go/v2/tuple"
	"github.com/stretchr/testify/assert"
)

var (
	fzErr  = errors.New("fz")
	fzErr2 = errors.New("fz2")
	fzOks  = []bool{true, false}
)

type fzRR[A any] = RR.ReaderResult[int, A]

// fzLog records the order of side effects of a law run.
type fzLog struct{ log []string }

func (e *fzLog) add(s string) { e.log = append(e.log, s) }

// fzSrc logs when applied to the environment and returns a, or (a, fzErr) on failure.
func fzSrc[A any](e *fzLog, name string, ok bool, a A) fzRR[A] {
	return func(r int) (A, error) {
		e.add(fmt.Sprintf("%s.r%d", name, r))
		if ok {
			return a, nil
		}
		return a, fzErr
	}
}

func (e *fzLog) kleisli(name string, ok bool) RR.Kleisli[int, int, int] {
	return func(a int) fzRR[int] {
		e.add(fmt.Sprintf("%s.k%d", name, a))
		return fzSrc(e, name, ok, a*10)
	}
}

// failAt is a Kleisli arrow that fails for the element n.
func (e *fzLog) failAt(n int) RR.Kleisli[int, int, int] {
	return func(a int) fzRR[int] {
		e.add(fmt.Sprintf("f.k%d", a))
		return fzSrc(e, fmt.Sprintf("f%d", a), a != n, a*10)
	}
}

func (e *fzLog) setter(t int) func(int) [2]int {
	e.add(fmt.Sprintf("set%d", t))
	return func(s int) [2]int {
		e.add(fmt.Sprintf("set%d.%d", t, s))
		return [2]int{s, t}
	}
}

type fzOutcome struct {
	A   any
	Err error
}

// fzRun builds a computation and runs it twice, recording build and run effects.
func fzRun[A any](build func(e *fzLog) fzRR[A]) ([]fzOutcome, []string) {
	e := &fzLog{}
	ma := build(e)
	e.add("built")
	var out []fzOutcome
	for _, r := range []int{3, 4} {
		a, err := ma(r)
		out = append(out, fzOutcome{a, err})
		e.add("ran")
	}
	return out, e.log
}

func fzAssert[A any](t *testing.T, name string, got, want func(e *fzLog) fzRR[A]) {
	t.Helper()
	wo, wl := fzRun(want)
	go_, gl := fzRun(got)
	assert.Equal(t, wo, go_, name)
	assert.Equal(t, wl, gl, name)
}

type fzLaw = [2]func(e *fzLog) fzRR[int]
type fzLawS = [2]func(e *fzLog) fzRR[[2]int]
type fzLawA = [2]func(e *fzLog) fzRR[[]int]

// old derivations, restated from the bodies the fused operators replaced

func oldChain[A, B any](f RR.Kleisli[int, A, B]) RR.Operator[int, A, B] {
	return F.Bind2nd(RR.MonadChain[int, A, B], f)
}

func oldAp[B, A any](fa fzRR[A]) RR.Operator[int, func(A) B, B] {
	return F.Bind2nd(RR.MonadAp[B, int, A], fa)
}

func oldFromEither[A any](e RES.Result[A]) fzRR[A] {
	return func(_ int) (A, error) {
		return RES.Unwrap(e)
	}
}

func oldBindTo[S1, T any](setter func(T) S1) RR.Operator[int, T, S1] {
	return C.BindTo(RR.Map[int, T, S1], setter)
}

func oldApS[S1, S2, T any](setter func(T) func(S1) S2, fa fzRR[T]) RR.Operator[int, S1, S2] {
	return AP.ApS(oldAp[S2, T], RR.Map[int, S1, func(T) S2], setter, fa)
}

func fzResult(ok bool, a int) RES.Result[int] {
	if ok {
		return RES.Of(a)
	}
	return RES.Left[int](fzErr2)
}

func TestFusedLaws_Operators(t *testing.T) {
	wrap := func(err error) error { return fmt.Errorf("w: %w", err) }
	inc := func(a int) int { return a + 1 }
	for _, ok1 := range fzOks {
		for _, ok2 := range fzOks {
			name := fmt.Sprint(ok1, ok2)
			eitherK := func(e *fzLog) RES.Kleisli[int, int] {
				return func(a int) RES.Result[int] { e.add(fmt.Sprintf("ek%d", a)); return fzResult(ok2, a*2) }
			}
			resultK := func(e *fzLog) func(int) (int, error) {
				return func(a int) (int, error) { e.add(fmt.Sprintf("rk%d", a)); return RES.Unwrap(fzResult(ok2, a*2)) }
			}
			errK := func(e *fzLog) RR.Kleisli[int, error, int] {
				return func(err error) fzRR[int] { e.add(fmt.Sprintf("ek%v", err)); return fzSrc(e, "h", ok2, 7) }
			}
			second := func(e *fzLog) func() fzRR[int] {
				return func() fzRR[int] { e.add("second"); return fzSrc(e, "b", ok2, 2) }
			}
			pairs := map[string]fzLaw{
				"Chain": {
					func(e *fzLog) fzRR[int] { return RR.Chain(e.kleisli("f", ok2))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[int] { return oldChain(e.kleisli("f", ok2))(fzSrc(e, "a", ok1, 1)) },
				},
				"Ap": {
					func(e *fzLog) fzRR[int] { return RR.Ap[int](fzSrc(e, "a", ok2, 1))(fzSrc(e, "f", ok1, inc)) },
					func(e *fzLog) fzRR[int] { return oldAp[int](fzSrc(e, "a", ok2, 1))(fzSrc(e, "f", ok1, inc)) },
				},
				"ChainEitherK": {
					func(e *fzLog) fzRR[int] { return RR.ChainEitherK[int](eitherK(e))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[int] {
						return F.Bind2nd(RR.MonadChainEitherK[int, int, int], eitherK(e))(fzSrc(e, "a", ok1, 1))
					},
				},
				"ChainReaderK": {
					func(e *fzLog) fzRR[int] { return RR.ChainReaderK[int](resultK(e))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[int] {
						return F.Bind2nd(RR.MonadChainReaderK[int, int, int], resultK(e))(fzSrc(e, "a", ok1, 1))
					},
				},
				"MapLeft": {
					func(e *fzLog) fzRR[int] { return RR.MapLeft[int, int](wrap)(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[int] { return F.Bind2nd(RR.MonadMapLeft[int, int], wrap)(fzSrc(e, "a", ok1, 1)) },
				},
				"Alt": {
					func(e *fzLog) fzRR[int] { return RR.Alt(second(e))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[int] { return F.Bind2nd(RR.MonadAlt[int, int], second(e))(fzSrc(e, "a", ok1, 1)) },
				},
				"ChainFirstLeft": {
					func(e *fzLog) fzRR[int] { return RR.ChainFirstLeft[int](errK(e))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[int] {
						return F.Bind2nd(RR.MonadChainFirstLeft[int, int, int], errK(e))(fzSrc(e, "a", ok1, 1))
					},
				},
				"GetOrElse": {
					func(e *fzLog) fzRR[int] {
						g := RR.GetOrElse(func(err error) reader.Reader[int, int] {
							e.add("onLeft")
							return func(r int) int { return -r }
						})(fzSrc(e, "a", ok1, 1))
						return func(r int) (int, error) { return g(r), nil }
					},
					func(e *fzLog) fzRR[int] {
						g := RR.Fold(func(err error) reader.Reader[int, int] {
							e.add("onLeft")
							return func(r int) int { return -r }
						}, reader.Of[int, int])(fzSrc(e, "a", ok1, 1))
						return func(r int) (int, error) { return g(r), nil }
					},
				},
				"Flatten": {
					func(e *fzLog) fzRR[int] { return RR.Flatten(fzSrc(e, "a", ok1, fzSrc(e, "b", ok2, 2))) },
					func(e *fzLog) fzRR[int] {
						return RR.MonadChain(fzSrc(e, "a", ok1, fzSrc(e, "b", ok2, 2)), F.Identity[fzRR[int]])
					},
				},
				"MonadFlap": {
					func(e *fzLog) fzRR[int] { return RR.MonadFlap(fzSrc(e, "f", ok1, inc), 4) },
					func(e *fzLog) fzRR[int] {
						return FC.MonadFlap(RR.MonadMap[int, func(int) int, int], fzSrc(e, "f", ok1, inc), 4)
					},
				},
				"Flap": {
					func(e *fzLog) fzRR[int] { return RR.Flap[int, int](4)(fzSrc(e, "f", ok1, inc)) },
					func(e *fzLog) fzRR[int] { return FC.Flap(RR.Map[int, func(int) int, int], 4)(fzSrc(e, "f", ok1, inc)) },
				},
				"FromEither": {
					func(*fzLog) fzRR[int] { return RR.FromEither[int](fzResult(ok1, 5)) },
					func(*fzLog) fzRR[int] { return oldFromEither(fzResult(ok1, 5)) },
				},
				"Ask": {
					func(*fzLog) fzRR[int] { return RR.Ask[int]() },
					func(*fzLog) fzRR[int] { return FR.Ask(RR.FromReader[int, int])() },
				},
				"Asks": {
					func(e *fzLog) fzRR[int] { return RR.Asks(func(r int) int { e.add("asks"); return r * 2 }) },
					func(e *fzLog) fzRR[int] {
						return FR.Asks(RR.FromReader[int, int])(func(r int) int { e.add("asks"); return r * 2 })
					},
				},
			}
			for op, p := range pairs {
				fzAssert(t, op+" "+name, p[0], p[1])
			}
		}
	}
}

func TestFusedLaws_Bind(t *testing.T) {
	for _, ok1 := range fzOks {
		for _, ok2 := range fzOks {
			name := fmt.Sprint(ok1, ok2)
			readerK := func(e *fzLog) reader.Kleisli[int, int, int] {
				return func(s int) reader.Reader[int, int] {
					e.add(fmt.Sprintf("rk%d", s))
					return func(r int) int { e.add(fmt.Sprintf("rk.r%d", r)); return s + r }
				}
			}
			eitherK := func(e *fzLog) RES.Kleisli[int, int] {
				return func(s int) RES.Result[int] { e.add(fmt.Sprintf("ek%d", s)); return fzResult(ok2, s*2) }
			}
			resultK := func(e *fzLog) func(int) (int, error) {
				return func(s int) (int, error) { e.add(fmt.Sprintf("rk%d", s)); return RES.Unwrap(fzResult(ok2, s*2)) }
			}
			letF := func(e *fzLog) func(int) int {
				return func(s int) int { e.add(fmt.Sprintf("let%d", s)); return s * 3 }
			}
			pairs := map[string]fzLawS{
				"Bind": {
					func(e *fzLog) fzRR[[2]int] { return RR.Bind(e.setter, e.kleisli("f", ok2))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[[2]int] {
						return C.Bind(oldChain[int, [2]int], RR.Map[int, int, [2]int], e.setter, e.kleisli("f", ok2))(fzSrc(e, "a", ok1, 1))
					},
				},
				"Let": {
					func(e *fzLog) fzRR[[2]int] { return RR.Let[int](e.setter, letF(e))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[[2]int] {
						return FC.Let(RR.Map[int, int, [2]int], e.setter, letF(e))(fzSrc(e, "a", ok1, 1))
					},
				},
				"LetTo": {
					func(e *fzLog) fzRR[[2]int] { return RR.LetTo[int](e.setter, 9)(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[[2]int] {
						return FC.LetTo(RR.Map[int, int, [2]int], e.setter, 9)(fzSrc(e, "a", ok1, 1))
					},
				},
				"BindTo": {
					func(e *fzLog) fzRR[[2]int] { return RR.BindTo[int](e.setter(0))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[[2]int] { return oldBindTo(e.setter(0))(fzSrc(e, "a", ok1, 1)) },
				},
				"ApS": {
					func(e *fzLog) fzRR[[2]int] { return RR.ApS(e.setter, fzSrc(e, "b", ok2, 2))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[[2]int] { return oldApS(e.setter, fzSrc(e, "b", ok2, 2))(fzSrc(e, "a", ok1, 1)) },
				},
				"BindReaderK": {
					func(e *fzLog) fzRR[[2]int] { return RR.BindReaderK(e.setter, readerK(e))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[[2]int] {
						return FR.BindReaderK(oldChain[int, [2]int], RR.Map[int, int, [2]int], RR.FromReader[int, int], e.setter, readerK(e))(fzSrc(e, "a", ok1, 1))
					},
				},
				"BindEitherK": {
					func(e *fzLog) fzRR[[2]int] { return RR.BindEitherK[int](e.setter, eitherK(e))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[[2]int] {
						return FE.BindEitherK(oldChain[int, [2]int], RR.Map[int, int, [2]int], oldFromEither[int], e.setter, eitherK(e))(fzSrc(e, "a", ok1, 1))
					},
				},
				"BindResultK": {
					func(e *fzLog) fzRR[[2]int] { return RR.BindResultK[int](e.setter, resultK(e))(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[[2]int] {
						f := resultK(e)
						return C.Bind(oldChain[int, [2]int], RR.Map[int, int, [2]int], e.setter, func(s1 int) fzRR[int] {
							return RR.FromResult[int](f(s1))
						})(fzSrc(e, "a", ok1, 1))
					},
				},
				"BindToReader": {
					func(e *fzLog) fzRR[[2]int] {
						return RR.BindToReader[int](e.setter(0))(func(r int) int { e.add("rd"); return r })
					},
					func(e *fzLog) fzRR[[2]int] {
						return F.Flow2(RR.FromReader[int, int], oldBindTo[[2]int](e.setter(0)))(func(r int) int { e.add("rd"); return r })
					},
				},
				"BindToEither": {
					func(e *fzLog) fzRR[[2]int] { return RR.BindToEither[int](e.setter(0))(fzResult(ok1, 5)) },
					func(e *fzLog) fzRR[[2]int] {
						return F.Flow2(oldFromEither[int], oldBindTo[[2]int](e.setter(0)))(fzResult(ok1, 5))
					},
				},
				"BindToResult": {
					func(e *fzLog) fzRR[[2]int] {
						return RR.BindToResult[int](e.setter(0))(RES.Unwrap(fzResult(ok1, 5)))
					},
					func(e *fzLog) fzRR[[2]int] {
						bt := oldBindTo[[2]int](e.setter(0))
						return bt(RR.FromResult[int](RES.Unwrap(fzResult(ok1, 5))))
					},
				},
				"ApReaderS": {
					func(e *fzLog) fzRR[[2]int] {
						return RR.ApReaderS(e.setter, func(r int) int { e.add("rd"); return r })(fzSrc(e, "a", ok1, 1))
					},
					func(e *fzLog) fzRR[[2]int] {
						return oldApS(e.setter, RR.FromReader(func(r int) int { e.add("rd"); return r }))(fzSrc(e, "a", ok1, 1))
					},
				},
				"ApResultS": {
					func(e *fzLog) fzRR[[2]int] {
						return RR.ApResultS[int](e.setter)(RES.Unwrap(fzResult(ok2, 5)))(fzSrc(e, "a", ok1, 1))
					},
					func(e *fzLog) fzRR[[2]int] {
						return oldApS(e.setter, RR.FromResult[int](RES.Unwrap(fzResult(ok2, 5))))(fzSrc(e, "a", ok1, 1))
					},
				},
				"ApEitherS": {
					func(e *fzLog) fzRR[[2]int] {
						return RR.ApEitherS[int](e.setter, fzResult(ok2, 5))(fzSrc(e, "a", ok1, 1))
					},
					func(e *fzLog) fzRR[[2]int] {
						return oldApS(e.setter, oldFromEither(fzResult(ok2, 5)))(fzSrc(e, "a", ok1, 1))
					},
				},
			}
			for op, p := range pairs {
				fzAssert(t, op+" "+name, p[0], p[1])
			}
		}
	}
}

func TestFusedLaws_Array(t *testing.T) {
	inputs := [][]int{nil, {}, {1}, {1, 2, 3}}
	for _, as := range inputs {
		for _, fail := range []int{0, 1, 2, 3} {
			name := fmt.Sprint(as, fail)
			pairs := map[string]fzLawA{
				"TraverseArray": {
					func(e *fzLog) fzRR[[]int] { return RR.TraverseArray(e.failAt(fail))(as) },
					func(e *fzLog) fzRR[[]int] {
						return array.Traverse[[]int](RR.Of[int, []int], RR.Map[int, []int, func(int) []int], oldAp[[]int, int], e.failAt(fail))(as)
					},
				},
				"MonadTraverseArray": {
					func(e *fzLog) fzRR[[]int] { return RR.MonadTraverseArray(as, e.failAt(fail)) },
					func(e *fzLog) fzRR[[]int] {
						return array.MonadTraverse(RR.Of[int, []int], RR.Map[int, []int, func(int) []int], oldAp[[]int, int], as, e.failAt(fail))
					},
				},
				"TraverseArrayWithIndex": {
					func(e *fzLog) fzRR[[]int] {
						return RR.TraverseArrayWithIndex(func(i, a int) fzRR[int] { return e.failAt(fail)(a + i) })(as)
					},
					func(e *fzLog) fzRR[[]int] {
						return array.TraverseWithIndex[[]int](RR.Of[int, []int], RR.Map[int, []int, func(int) []int], oldAp[[]int, int],
							func(i, a int) fzRR[int] { return e.failAt(fail)(a + i) })(as)
					},
				},
				"SequenceArray": {
					func(e *fzLog) fzRR[[]int] {
						ma := make([]fzRR[int], len(as))
						for i, a := range as {
							ma[i] = e.failAt(fail)(a)
						}
						s := RR.SequenceArray(ma)
						if len(ma) > 0 {
							ma[0] = RR.Of[int](-1)
						}
						return s
					},
					func(e *fzLog) fzRR[[]int] {
						ma := make([]fzRR[int], len(as))
						for i, a := range as {
							ma[i] = e.failAt(fail)(a)
						}
						s := array.MonadTraverse(RR.Of[int, []int], RR.Map[int, []int, func(int) []int], oldAp[[]int, int], ma, F.Identity[fzRR[int]])
						if len(ma) > 0 {
							ma[0] = RR.Of[int](-1)
						}
						return s
					},
				},
			}
			for op, p := range pairs {
				fzAssert(t, op+" "+name, p[0], p[1])
			}
		}
	}
}

func TestFusedLaws_ArrayEmptyIsNil(t *testing.T) {
	for _, as := range [][]int{nil, {}} {
		bs, err := RR.TraverseArray(func(a int) fzRR[int] { return RR.Of[int](a) })(as)(0)
		assert.NoError(t, err)
		assert.Nil(t, bs)
		bs, err = RR.SequenceArray([]fzRR[int]{})(0)
		assert.NoError(t, err)
		assert.Nil(t, bs)
	}
}

func TestFusedLaws_SequenceT(t *testing.T) {
	for _, ok1 := range fzOks {
		for _, ok2 := range fzOks {
			for _, ok3 := range fzOks {
				name := fmt.Sprint(ok1, ok2, ok3)
				fzAssert(t, "SequenceT1 "+name,
					func(e *fzLog) fzRR[T.Tuple1[int]] { return RR.SequenceT1(fzSrc(e, "a", ok1, 1)) },
					func(e *fzLog) fzRR[T.Tuple1[int]] {
						return AP.SequenceT1(RR.Map[int, int, T.Tuple1[int]], fzSrc(e, "a", ok1, 1))
					})
				fzAssert(t, "SequenceT2 "+name,
					func(e *fzLog) fzRR[T.Tuple2[int, string]] {
						return RR.SequenceT2(fzSrc(e, "a", ok1, 1), fzSrc(e, "b", ok2, "b"))
					},
					func(e *fzLog) fzRR[T.Tuple2[int, string]] {
						return AP.SequenceT2(
							RR.Map[int, int, func(string) T.Tuple2[int, string]],
							oldAp[T.Tuple2[int, string], string],
							fzSrc(e, "a", ok1, 1), fzSrc(e, "b", ok2, "b"))
					})
				fzAssert(t, "SequenceT3 "+name,
					func(e *fzLog) fzRR[T.Tuple3[int, string, bool]] {
						return RR.SequenceT3(fzSrc(e, "a", ok1, 1), fzSrc(e, "b", ok2, "b"), fzSrc(e, "c", ok3, true))
					},
					func(e *fzLog) fzRR[T.Tuple3[int, string, bool]] {
						return AP.SequenceT3(
							RR.Map[int, int, func(string) func(bool) T.Tuple3[int, string, bool]],
							oldAp[func(bool) T.Tuple3[int, string, bool], string],
							oldAp[T.Tuple3[int, string, bool], bool],
							fzSrc(e, "a", ok1, 1), fzSrc(e, "b", ok2, "b"), fzSrc(e, "c", ok3, true))
					})
				for _, ok4 := range fzOks {
					fzAssert(t, "SequenceT4 "+name+fmt.Sprint(ok4),
						func(e *fzLog) fzRR[T.Tuple4[int, string, bool, float64]] {
							return RR.SequenceT4(fzSrc(e, "a", ok1, 1), fzSrc(e, "b", ok2, "b"), fzSrc(e, "c", ok3, true), fzSrc(e, "d", ok4, 1.5))
						},
						func(e *fzLog) fzRR[T.Tuple4[int, string, bool, float64]] {
							return AP.SequenceT4(
								RR.Map[int, int, func(string) func(bool) func(float64) T.Tuple4[int, string, bool, float64]],
								oldAp[func(bool) func(float64) T.Tuple4[int, string, bool, float64], string],
								oldAp[func(float64) T.Tuple4[int, string, bool, float64], bool],
								oldAp[T.Tuple4[int, string, bool, float64], float64],
								fzSrc(e, "a", ok1, 1), fzSrc(e, "b", ok2, "b"), fzSrc(e, "c", ok3, true), fzSrc(e, "d", ok4, 1.5))
						})
				}
			}
		}
	}
}
