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

package ioresult_test

// The operations of IOResult are fused into single closures for speed. These
// tests pin every fused implementation to the generic derivation it replaced
// (re-stated here), on success and failure inputs, comparing the results and
// the order of the side effects.

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	IOR "github.com/IBM/fp-go/v2/idiomatic/ioresult"
	"github.com/IBM/fp-go/v2/internal/apply"
	"github.com/IBM/fp-go/v2/internal/array"
	"github.com/IBM/fp-go/v2/internal/chain"
	"github.com/IBM/fp-go/v2/internal/fromio"
	"github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/record"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/monoid"
	N "github.com/IBM/fp-go/v2/number"
	L "github.com/IBM/fp-go/v2/optics/lens"
	"github.com/IBM/fp-go/v2/semigroup"
	"github.com/stretchr/testify/assert"
)

var (
	errLawA = errors.New("law a")
	errLawB = errors.New("law b")
)

// tracer records the side effects of a run; safe for the parallel operations.
type tracer struct {
	mu  sync.Mutex
	log []string
}

func (tr *tracer) add(s string) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.log = append(tr.log, s)
}

// ior is an IOResult that records name and returns (v, err).
func ior[A any](tr *tracer, name string, v A, err error) IOR.IOResult[A] {
	return func() (A, error) {
		tr.add(name)
		return v, err
	}
}

// outcome is the comparable result of a run.
type outcome[A any] struct {
	V   A
	Err error
	Log []string
}

func run[A any](m IOR.IOResult[A], tr *tracer, sorted bool) outcome[A] {
	v, err := m()
	log := slices.Clone(tr.log)
	if sorted {
		slices.Sort(log)
	}
	return outcome[A]{v, err, log}
}

// runBoth builds and runs the fused and the generic version against fresh
// tracers and compares values, errors and effect logs. For the parallel
// operations the logs are compared as sets (sorted), since the order of
// concurrent effects is not deterministic.
func runBoth[A any](t *testing.T, sorted bool, fused, generic func(tr *tracer) IOR.IOResult[A]) {
	t.Helper()
	tf, tg := &tracer{}, &tracer{}
	mf, mg := fused(tf), generic(tg)
	// building must not run anything that the generic version did not run
	assert.Equal(t, tg.log, tf.log, "build effects")
	assert.Equal(t, run(mg, tg, sorted), run(mf, tf, sorted))
}

// errs are the error inputs used for every operation.
var errs = []error{nil, errLawA}

// oldMonadApPar is the parallel Ap before fusing.
func oldMonadApPar[B, A any](mab IOR.IOResult[func(A) B], ma IOR.IOResult[A]) IOR.IOResult[B] {
	return func() (B, error) {
		var wg sync.WaitGroup
		wg.Add(1)
		var fab func(A) B
		var faberr error
		go func() {
			defer wg.Done()
			fab, faberr = mab()
		}()
		fa, faerr := ma()
		wg.Wait()
		if faberr != nil {
			var b B
			return b, faberr
		}
		if faerr != nil {
			var b B
			return b, faerr
		}
		return fab(fa), nil
	}
}

// oldMemoize is Memoize before fusing.
func oldMemoize[A any](ma IOR.IOResult[A]) IOR.IOResult[A] {
	var once sync.Once
	var fa A
	var faerr error
	gen := func() {
		fa, faerr = ma()
	}
	return func() (A, error) {
		once.Do(gen)
		return fa, faerr
	}
}

func TestFusedLaws_Constructors(t *testing.T) {
	runBoth(t, false, func(*tracer) IOR.IOResult[int] { return IOR.Of(1) }, func(*tracer) IOR.IOResult[int] { return IOR.Right(1) })
	runBoth(t, false, func(*tracer) IOR.IOResult[int] { return IOR.MonadOf(1) }, func(*tracer) IOR.IOResult[int] { return IOR.Right(1) })
	runBoth(t, false,
		func(tr *tracer) IOR.IOResult[F.Void] { return IOR.FromImpure(func() { tr.add("impure") }) },
		func(tr *tracer) IOR.IOResult[F.Void] {
			return F.Pipe2(func() { tr.add("impure") }, io.FromImpure, IOR.FromIO[F.Void])
		})
}

func TestFusedLaws_Map(t *testing.T) {
	for _, e := range errs {
		t.Run(fmt.Sprint(e), func(t *testing.T) {
			inc := func(tr *tracer) func(int) int { return func(n int) int { tr.add("f"); return n + 1 } }
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[int] { return IOR.Map(inc(tr))(ior(tr, "a", 1, e)) },
				func(tr *tracer) IOR.IOResult[int] {
					return F.Bind2nd(IOR.MonadMap[int, int], inc(tr))(ior(tr, "a", 1, e))
				})
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[string] { return IOR.MonadMapTo(ior(tr, "a", 1, e), "x") },
				func(tr *tracer) IOR.IOResult[string] {
					return IOR.MonadMap(ior(tr, "a", 1, e), F.Constant1[int]("x"))
				})
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[string] { return IOR.MapTo[int]("x")(ior(tr, "a", 1, e)) },
				func(tr *tracer) IOR.IOResult[string] {
					return IOR.Map(F.Constant1[int]("x"))(ior(tr, "a", 1, e))
				})
			wrap := func(tr *tracer) func(error) error {
				return func(err error) error { tr.add("l"); return fmt.Errorf("w: %w", err) }
			}
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[int] { return IOR.MapLeft[int](wrap(tr))(ior(tr, "a", 1, e)) },
				func(tr *tracer) IOR.IOResult[int] {
					return F.Bind2nd(IOR.MonadMapLeft[int], wrap(tr))(ior(tr, "a", 1, e))
				})
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[int] { return IOR.BiMap(wrap(tr), inc(tr))(ior(tr, "a", 1, e)) },
				func(tr *tracer) IOR.IOResult[int] {
					return F.Bind23of3(IOR.MonadBiMap[int, int])(wrap(tr), inc(tr))(ior(tr, "a", 1, e))
				})
			fab := func(tr *tracer) IOR.IOResult[func(int) int] { return ior(tr, "fab", inc(tr), e) }
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[int] { return IOR.MonadFlap(fab(tr), 2) },
				func(tr *tracer) IOR.IOResult[int] {
					return functor.MonadFlap(IOR.MonadMap[func(int) int, int], fab(tr), 2)
				})
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[int] { return IOR.Flap[int](2)(fab(tr)) },
				func(tr *tracer) IOR.IOResult[int] { return functor.Flap(IOR.Map[func(int) int, int], 2)(fab(tr)) })
		})
	}
}

func TestFusedLaws_Chain(t *testing.T) {
	for _, e1 := range errs {
		for _, e2 := range []error{nil, errLawB} {
			t.Run(fmt.Sprint(e1, e2), func(t *testing.T) {
				k := func(tr *tracer) IOR.Kleisli[int, string] {
					return func(n int) IOR.IOResult[string] { tr.add("k"); return ior(tr, "kb", strconv.Itoa(n), e2) }
				}
				ma := func(tr *tracer) IOR.IOResult[int] { return ior(tr, "a", 1, e1) }
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[string] { return IOR.Chain(k(tr))(ma(tr)) },
					func(tr *tracer) IOR.IOResult[string] { return F.Bind2nd(IOR.MonadChain[int, string], k(tr))(ma(tr)) })
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[int] { return IOR.MonadChainFirst(ma(tr), k(tr)) },
					func(tr *tracer) IOR.IOResult[int] {
						return chain.MonadChainFirst(IOR.MonadChain[int, int], IOR.MonadMap[string, int], ma(tr), k(tr))
					})
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[int] { return IOR.ChainFirst(k(tr))(ma(tr)) },
					func(tr *tracer) IOR.IOResult[int] {
						return chain.ChainFirst(IOR.Chain[int, int], IOR.Map[string, int], k(tr))(ma(tr))
					})
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[string] { return IOR.MonadChainTo(ma(tr), ior(tr, "b", "b", e2)) },
					func(tr *tracer) IOR.IOResult[string] {
						return IOR.MonadChain(ma(tr), F.Constant1[int](ior(tr, "b", "b", e2)))
					})
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[string] { return IOR.ChainTo[int](ior(tr, "b", "b", e2))(ma(tr)) },
					func(tr *tracer) IOR.IOResult[string] {
						return IOR.Chain(F.Constant1[int](ior(tr, "b", "b", e2)))(ma(tr))
					})
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[int] {
						return IOR.Flatten(IOR.MonadMap(ma(tr), func(n int) IOR.IOResult[int] { return ior(tr, "inner", n, e2) }))
					},
					func(tr *tracer) IOR.IOResult[int] {
						return IOR.MonadChain(IOR.MonadMap(ma(tr), func(n int) IOR.IOResult[int] { return ior(tr, "inner", n, e2) }), F.Identity[IOR.IOResult[int]])
					})
				ek := func(tr *tracer) either.Kleisli[error, int, string] {
					return func(n int) either.Either[error, string] {
						tr.add("ek")
						if e2 != nil {
							return either.Left[string](e2)
						}
						return either.Right[error](strconv.Itoa(n))
					}
				}
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[string] { return IOR.ChainEitherK(ek(tr))(ma(tr)) },
					func(tr *tracer) IOR.IOResult[string] {
						return F.Bind2nd(IOR.MonadChainEitherK[int, string], ek(tr))(ma(tr))
					})
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[int] { return IOR.ChainFirstEitherK(ek(tr))(ma(tr)) },
					func(tr *tracer) IOR.IOResult[int] {
						return F.Bind2nd(IOR.MonadChainFirstEitherK[int, string], ek(tr))(ma(tr))
					})
				rk := func(tr *tracer) func(int) (string, error) {
					return func(n int) (string, error) { tr.add("rk"); return strconv.Itoa(n), e2 }
				}
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[string] { return IOR.ChainResultK(rk(tr))(ma(tr)) },
					func(tr *tracer) IOR.IOResult[string] {
						return F.Bind2nd(IOR.MonadChainResultK[int, string], rk(tr))(ma(tr))
					})
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[int] { return IOR.ChainFirstResultK(rk(tr))(ma(tr)) },
					func(tr *tracer) IOR.IOResult[int] {
						return F.Bind2nd(IOR.MonadChainFirstResultK[int, string], rk(tr))(ma(tr))
					})
			})
		}
	}
}

func TestFusedLaws_ChainIOK(t *testing.T) {
	for _, e := range errs {
		t.Run(fmt.Sprint(e), func(t *testing.T) {
			ik := func(tr *tracer) io.Kleisli[int, string] {
				return func(n int) io.IO[string] {
					tr.add("k")
					return func() string { tr.add("io"); return strconv.Itoa(n) }
				}
			}
			ma := func(tr *tracer) IOR.IOResult[int] { return ior(tr, "a", 1, e) }
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[string] { return IOR.MonadChainIOK(ma(tr), ik(tr)) },
				func(tr *tracer) IOR.IOResult[string] {
					return fromio.MonadChainIOK(IOR.MonadChain[int, string], IOR.FromIO[string], ma(tr), ik(tr))
				})
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[string] { return IOR.ChainIOK(ik(tr))(ma(tr)) },
				func(tr *tracer) IOR.IOResult[string] {
					return fromio.ChainIOK(IOR.Chain[int, string], IOR.FromIO[string], ik(tr))(ma(tr))
				})
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[int] { return IOR.MonadChainFirstIOK(ma(tr), ik(tr)) },
				func(tr *tracer) IOR.IOResult[int] {
					return fromio.MonadChainFirstIOK(IOR.MonadChain[int, int], IOR.MonadMap[string, int], IOR.FromIO[string], ma(tr), ik(tr))
				})
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[int] { return IOR.ChainFirstIOK(ik(tr))(ma(tr)) },
				func(tr *tracer) IOR.IOResult[int] {
					return fromio.ChainFirstIOK(IOR.Chain[int, int], IOR.Map[string, int], IOR.FromIO[string], ik(tr))(ma(tr))
				})
		})
	}
}

func TestFusedLaws_LeftHandling(t *testing.T) {
	for _, e1 := range errs {
		for _, e2 := range []error{nil, errLawB} {
			t.Run(fmt.Sprint(e1, e2), func(t *testing.T) {
				ma := func(tr *tracer) IOR.IOResult[int] { return ior(tr, "a", 1, e1) }
				rec := func(tr *tracer) IOR.Kleisli[error, int] {
					return func(error) IOR.IOResult[int] { tr.add("rec"); return ior(tr, "r", 9, e2) }
				}
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[int] { return IOR.ChainLeft(rec(tr))(ma(tr)) },
					func(tr *tracer) IOR.IOResult[int] { return F.Bind2nd(IOR.MonadChainLeft[int], rec(tr))(ma(tr)) })
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[int] { return IOR.ChainFirstLeft[int](rec(tr))(ma(tr)) },
					func(tr *tracer) IOR.IOResult[int] {
						return F.Bind2nd(IOR.MonadChainFirstLeft[int, int], rec(tr))(ma(tr))
					})
				alt := func(tr *tracer) func() IOR.IOResult[int] {
					return func() IOR.IOResult[int] { tr.add("alt"); return ior(tr, "r", 9, e2) }
				}
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[int] { return IOR.Alt(alt(tr))(ma(tr)) },
					func(tr *tracer) IOR.IOResult[int] { return F.Bind2nd(IOR.MonadAlt[int], alt(tr))(ma(tr)) })
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[int] {
						return IOR.AltSemigroup[int]().Concat(ma(tr), ior(tr, "b", 2, e2))
					},
					func(tr *tracer) IOR.IOResult[int] {
						return semigroup.AltSemigroup(IOR.Alt[int]).Concat(ma(tr), ior(tr, "b", 2, e2))
					})
				onLeft := func(tr *tracer) func(error) io.IO[string] {
					return func(err error) io.IO[string] { tr.add("onLeft"); return io.Of(err.Error()) }
				}
				onRight := func(tr *tracer) io.Kleisli[int, string] {
					return func(n int) io.IO[string] { tr.add("onRight"); return io.Of(strconv.Itoa(n)) }
				}
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[string] {
						return IOR.FromIO(IOR.Fold(onLeft(tr), onRight(tr))(ma(tr)))
					},
					func(tr *tracer) IOR.IOResult[string] {
						return IOR.FromIO(F.Bind23of3(IOR.MonadFold[int, string])(onLeft(tr), onRight(tr))(ma(tr)))
					})
			})
		}
	}
}

func TestFusedLaws_Ap(t *testing.T) {
	for _, e1 := range errs {
		for _, e2 := range []error{nil, errLawB} {
			t.Run(fmt.Sprint(e1, e2), func(t *testing.T) {
				fab := func(tr *tracer) IOR.IOResult[func(int) string] { return ior(tr, "fab", strconv.Itoa, e1) }
				fa := func(tr *tracer) IOR.IOResult[int] { return ior(tr, "fa", 7, e2) }
				runBoth(t, true,
					func(tr *tracer) IOR.IOResult[string] { return IOR.MonadApPar(fab(tr), fa(tr)) },
					func(tr *tracer) IOR.IOResult[string] { return oldMonadApPar(fab(tr), fa(tr)) })
				runBoth(t, true,
					func(tr *tracer) IOR.IOResult[string] { return IOR.MonadAp(fab(tr), fa(tr)) },
					func(tr *tracer) IOR.IOResult[string] { return oldMonadApPar(fab(tr), fa(tr)) })
				runBoth(t, true,
					func(tr *tracer) IOR.IOResult[string] { return IOR.ApPar[string](fa(tr))(fab(tr)) },
					func(tr *tracer) IOR.IOResult[string] { return F.Bind2nd(oldMonadApPar[string, int], fa(tr))(fab(tr)) })
				runBoth(t, true,
					func(tr *tracer) IOR.IOResult[string] { return IOR.Ap[string](fa(tr))(fab(tr)) },
					func(tr *tracer) IOR.IOResult[string] { return F.Bind2nd(oldMonadApPar[string, int], fa(tr))(fab(tr)) })
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[string] { return IOR.ApSeq[string](fa(tr))(fab(tr)) },
					func(tr *tracer) IOR.IOResult[string] { return F.Bind2nd(IOR.MonadApSeq[string, int], fa(tr))(fab(tr)) })

				first := func(tr *tracer) IOR.IOResult[int] { return ior(tr, "first", 1, e1) }
				second := func(tr *tracer) IOR.IOResult[string] { return ior(tr, "second", "s", e2) }
				runBoth(t, true,
					func(tr *tracer) IOR.IOResult[int] { return IOR.MonadApFirst(first(tr), second(tr)) },
					func(tr *tracer) IOR.IOResult[int] {
						return apply.MonadApFirst(oldMonadApPar[int, string], IOR.MonadMap[int, func(string) int], first(tr), second(tr))
					})
				runBoth(t, true,
					func(tr *tracer) IOR.IOResult[int] { return IOR.ApFirst[int](second(tr))(first(tr)) },
					func(tr *tracer) IOR.IOResult[int] {
						return apply.ApFirst(IOR.Ap[int, string], IOR.Map[int, func(string) int], second(tr))(first(tr))
					})
				runBoth(t, true,
					func(tr *tracer) IOR.IOResult[string] { return IOR.MonadApSecond(first(tr), second(tr)) },
					func(tr *tracer) IOR.IOResult[string] {
						return apply.MonadApSecond(oldMonadApPar[string, string], IOR.MonadMap[int, func(string) string], first(tr), second(tr))
					})
				runBoth(t, true,
					func(tr *tracer) IOR.IOResult[string] { return IOR.ApSecond[int](second(tr))(first(tr)) },
					func(tr *tracer) IOR.IOResult[string] {
						return apply.ApSecond(IOR.Ap[string, string], IOR.Map[int, func(string) string], second(tr))(first(tr))
					})
			})
		}
	}
}

func TestFusedLaws_Memoize(t *testing.T) {
	for _, e := range errs {
		cf, cg := 0, 0
		counter := func(c *int) IOR.IOResult[int] { return func() (int, error) { *c++; return *c, e } }
		fused, generic := IOR.Memoize(counter(&cf)), oldMemoize(counter(&cg))
		assert.Equal(t, 0, cf)
		for range 3 {
			vf, ef := fused()
			vg, eg := generic()
			assert.Equal(t, vg, vf)
			assert.Equal(t, eg, ef)
		}
		assert.Equal(t, cg, cf)
		assert.Equal(t, 1, cf)
	}
}

type lawState struct {
	X, Y int
}

var (
	lawSetX = func(x int) func(lawState) lawState { return func(s lawState) lawState { s.X = x; return s } }
	lawLens = L.MakeLens(func(s lawState) int { return s.X }, func(s lawState, x int) lawState { s.X = x; return s })
)

func TestFusedLaws_DoNotation(t *testing.T) {
	for _, e1 := range errs {
		for _, e2 := range []error{nil, errLawB} {
			t.Run(fmt.Sprint(e1, e2), func(t *testing.T) {
				fs := func(tr *tracer) IOR.IOResult[lawState] { return ior(tr, "s", lawState{1, 2}, e1) }
				setter := func(tr *tracer) func(int) func(lawState) lawState {
					return func(x int) func(lawState) lawState { tr.add("set"); return lawSetX(x) }
				}
				k := func(tr *tracer) IOR.Kleisli[lawState, int] {
					return func(s lawState) IOR.IOResult[int] { tr.add("k"); return ior(tr, "kb", s.Y*10, e2) }
				}
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[lawState] { return IOR.Bind(setter(tr), k(tr))(fs(tr)) },
					func(tr *tracer) IOR.IOResult[lawState] {
						return chain.Bind(IOR.Chain[lawState, lawState], IOR.Map[int, lawState], setter(tr), k(tr))(fs(tr))
					})
				f := func(tr *tracer) func(lawState) int { return func(s lawState) int { tr.add("f"); return s.Y + 5 } }
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[lawState] { return IOR.Let(setter(tr), f(tr))(fs(tr)) },
					func(tr *tracer) IOR.IOResult[lawState] {
						return functor.Let(IOR.Map[lawState, lawState], setter(tr), f(tr))(fs(tr))
					})
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[lawState] { return IOR.LetTo(setter(tr), 42)(fs(tr)) },
					func(tr *tracer) IOR.IOResult[lawState] {
						return functor.LetTo(IOR.Map[lawState, lawState], setter(tr), 42)(fs(tr))
					})
				bindTo := func(tr *tracer) func(int) lawState {
					return func(x int) lawState { tr.add("to"); return lawState{X: x} }
				}
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[lawState] { return IOR.BindTo(bindTo(tr))(ior(tr, "a", 3, e1)) },
					func(tr *tracer) IOR.IOResult[lawState] {
						return chain.BindTo(IOR.Map[int, lawState], bindTo(tr))(ior(tr, "a", 3, e1))
					})
				runBoth(t, true,
					func(tr *tracer) IOR.IOResult[lawState] { return IOR.ApS(setter(tr), ior(tr, "t", 8, e2))(fs(tr)) },
					func(tr *tracer) IOR.IOResult[lawState] {
						return apply.ApS(IOR.Ap[lawState, int], IOR.Map[lawState, func(int) lawState], setter(tr), ior(tr, "t", 8, e2))(fs(tr))
					})
				lk := func(tr *tracer) IOR.Kleisli[int, int] {
					return func(x int) IOR.IOResult[int] { tr.add("lk"); return ior(tr, "lkb", x+100, e2) }
				}
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[lawState] { return IOR.BindL(lawLens, lk(tr))(fs(tr)) },
					func(tr *tracer) IOR.IOResult[lawState] {
						return IOR.Bind(lawLens.Set, F.Flow2(lawLens.Get, lk(tr)))(fs(tr))
					})
				lf := func(tr *tracer) func(int) int { return func(x int) int { tr.add("lf"); return x * 3 } }
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[lawState] { return IOR.LetL(lawLens, lf(tr))(fs(tr)) },
					func(tr *tracer) IOR.IOResult[lawState] {
						return IOR.Let(lawLens.Set, F.Flow2(lawLens.Get, lf(tr)))(fs(tr))
					})
			})
		}
	}
}

// failAt returns a Kleisli arrow that records its element, both when it is
// applied and when its IOResult runs, and fails for the element bad (for
// every even element if bad is negative).
func failAt(tr *tracer, bad int) IOR.Kleisli[int, string] {
	return func(n int) IOR.IOResult[string] {
		tr.add("build " + strconv.Itoa(n))
		var err error
		if n == bad || (bad < 0 && n%2 == 0) {
			err = fmt.Errorf("bad %d", n)
		}
		return ior(tr, "run "+strconv.Itoa(n), strconv.Itoa(n), err)
	}
}

func TestFusedLaws_TraverseArray(t *testing.T) {
	type traversal = func(IOR.Kleisli[int, string]) IOR.Kleisli[[]int, []string]
	par := func(f IOR.Kleisli[int, string]) IOR.Kleisli[[]int, []string] {
		return array.Traverse[[]int](IOR.Of[[]string], IOR.Map[[]string, func(string) []string], IOR.Ap[[]string, string], f)
	}
	parX := func(f IOR.Kleisli[int, string]) IOR.Kleisli[[]int, []string] {
		return array.Traverse[[]int](IOR.Of[[]string], IOR.Map[[]string, func(string) []string], IOR.ApPar[[]string, string], f)
	}
	seq := func(f IOR.Kleisli[int, string]) IOR.Kleisli[[]int, []string] {
		return array.Traverse[[]int](IOR.Of[[]string], IOR.Map[[]string, func(string) []string], IOR.ApSeq[[]string, string], f)
	}
	sequence := func(ap func(IOR.IOResult[string]) IOR.Operator[func(string) []string, []string]) func([]IOR.IOResult[string]) IOR.IOResult[[]string] {
		return array.Traverse[[]IOR.IOResult[string]](IOR.Of[[]string], IOR.Map[[]string, func(string) []string], ap, F.Identity[IOR.IOResult[string]])
	}
	cases := []struct {
		name            string
		fused, generic  traversal
		sorted          bool
		fusedI, generiI func(func(int, int) IOR.IOResult[string]) IOR.Kleisli[[]int, []string]
		fusedS, generiS func([]IOR.IOResult[string]) IOR.IOResult[[]string]
	}{
		{"default", IOR.TraverseArray[int, string], par, true,
			IOR.TraverseArrayWithIndex[int, string],
			func(f func(int, int) IOR.IOResult[string]) IOR.Kleisli[[]int, []string] {
				return array.TraverseWithIndex[[]int](IOR.Of[[]string], IOR.Map[[]string, func(string) []string], IOR.Ap[[]string, string], f)
			},
			IOR.SequenceArray[string], sequence(IOR.Ap[[]string, string])},
		{"par", IOR.TraverseArrayPar[int, string], parX, true,
			IOR.TraverseArrayWithIndexPar[int, string],
			func(f func(int, int) IOR.IOResult[string]) IOR.Kleisli[[]int, []string] {
				return array.TraverseWithIndex[[]int](IOR.Of[[]string], IOR.Map[[]string, func(string) []string], IOR.ApPar[[]string, string], f)
			},
			IOR.SequenceArrayPar[string], sequence(IOR.ApPar[[]string, string])},
		{"seq", IOR.TraverseArraySeq[int, string], seq, false,
			IOR.TraverseArrayWithIndexSeq[int, string],
			func(f func(int, int) IOR.IOResult[string]) IOR.Kleisli[[]int, []string] {
				return array.TraverseWithIndex[[]int](IOR.Of[[]string], IOR.Map[[]string, func(string) []string], IOR.ApSeq[[]string, string], f)
			},
			IOR.SequenceArraySeq[string], sequence(IOR.ApSeq[[]string, string])},
	}
	inputs := [][]int{nil, {}, {1}, {1, 2, 3, 4}}
	for _, c := range cases {
		for _, in := range inputs {
			for _, bad := range []int{0, 1, 2, 4, -1} {
				t.Run(fmt.Sprint(c.name, in, bad), func(t *testing.T) {
					// the build effects (f applied in order) are compared exactly
					runBoth(t, c.sorted,
						func(tr *tracer) IOR.IOResult[[]string] { return c.fused(failAt(tr, bad))(in) },
						func(tr *tracer) IOR.IOResult[[]string] { return c.generic(failAt(tr, bad))(in) })
					withIndex := func(tr *tracer) func(int, int) IOR.IOResult[string] {
						return func(i, n int) IOR.IOResult[string] { return failAt(tr, bad)(i*10 + n) }
					}
					runBoth(t, c.sorted,
						func(tr *tracer) IOR.IOResult[[]string] { return c.fusedI(withIndex(tr))(in) },
						func(tr *tracer) IOR.IOResult[[]string] { return c.generiI(withIndex(tr))(in) })
					elems := func(tr *tracer) []IOR.IOResult[string] {
						var ms []IOR.IOResult[string]
						for _, n := range in {
							ms = append(ms, failAt(tr, bad)(n))
						}
						return ms
					}
					runBoth(t, c.sorted,
						func(tr *tracer) IOR.IOResult[[]string] { return c.fusedS(elems(tr)) },
						func(tr *tracer) IOR.IOResult[[]string] { return c.generiS(elems(tr)) })
				})
			}
		}
	}
	t.Run("results are fresh per run and the input is snapshot", func(t *testing.T) {
		ms := []IOR.IOResult[int]{IOR.Of(1), IOR.Of(2)}
		for _, sq := range []func([]IOR.IOResult[int]) IOR.IOResult[[]int]{IOR.SequenceArray[int], IOR.SequenceArraySeq[int], IOR.SequenceArrayPar[int]} {
			in := slices.Clone(ms)
			m := sq(in)
			in[0] = IOR.Of(9)
			a, _ := m()
			b, _ := m()
			assert.Equal(t, []int{1, 2}, a)
			a[0] = 5
			assert.Equal(t, []int{1, 2}, b)
		}
	})
}

func TestFusedLaws_TraverseRecord(t *testing.T) {
	type traversal = func(IOR.Kleisli[int, string]) IOR.Kleisli[map[string]int, map[string]string]
	type traversalI = func(func(string, int) IOR.IOResult[string]) IOR.Kleisli[map[string]int, map[string]string]
	type sequence = func(map[string]IOR.IOResult[string]) IOR.IOResult[map[string]string]
	gen := func(ap func(IOR.IOResult[string]) IOR.Operator[func(string) map[string]string, map[string]string]) (traversal, traversalI, sequence) {
		tr := func(f IOR.Kleisli[int, string]) IOR.Kleisli[map[string]int, map[string]string] {
			return record.Traverse[map[string]int](IOR.Of[map[string]string], IOR.Map[map[string]string, func(string) map[string]string], ap, f)
		}
		tri := func(f func(string, int) IOR.IOResult[string]) IOR.Kleisli[map[string]int, map[string]string] {
			return record.TraverseWithIndex[map[string]int](IOR.Of[map[string]string], IOR.Map[map[string]string, func(string) map[string]string], ap, f)
		}
		sq := func(m map[string]IOR.IOResult[string]) IOR.IOResult[map[string]string] {
			return record.Traverse[map[string]IOR.IOResult[string]](IOR.Of[map[string]string], IOR.Map[map[string]string, func(string) map[string]string], ap, F.Identity[IOR.IOResult[string]])(m)
		}
		return tr, tri, sq
	}
	parT, parTI, parS := gen(IOR.Ap[map[string]string, string])
	seqT, seqTI, seqS := gen(IOR.ApSeq[map[string]string, string])
	cases := []struct {
		name            string
		fused, generic  traversal
		fusedI, generiI traversalI
		fusedS, generiS sequence
		sorted, sortedI bool
	}{
		{"default", IOR.TraverseRecord[string, int, string], parT, IOR.TraverseRecordWithIndex[string, int, string], parTI, IOR.SequenceRecord[string, string], parS, true, true},
		{"par", IOR.TraverseRecordPar[string, int, string], parT, IOR.TraverseRecordWithIndexPar[string, int, string], seqTI, IOR.SequenceRecordPar[string, string], parS, true, false},
		{"seq", IOR.TraverseRecordSeq[string, int, string], seqT, IOR.TraverseRecordWithIndexSeq[string, int, string], seqTI, IOR.SequenceRecordSeq[string, string], seqS, false, false},
	}
	// a single entry map keeps the iteration order (and therefore the build
	// order) deterministic; bigger maps are compared on the result only
	inputs := []map[string]int{nil, {}, {"a": 1}}
	for _, c := range cases {
		for _, in := range inputs {
			for _, bad := range []int{0, 1} {
				t.Run(fmt.Sprint(c.name, in, bad), func(t *testing.T) {
					runBoth(t, c.sorted,
						func(tr *tracer) IOR.IOResult[map[string]string] { return c.fused(failAt(tr, bad))(in) },
						func(tr *tracer) IOR.IOResult[map[string]string] { return c.generic(failAt(tr, bad))(in) })
					withKey := func(tr *tracer) func(string, int) IOR.IOResult[string] {
						return func(_ string, n int) IOR.IOResult[string] { return failAt(tr, bad)(n) }
					}
					runBoth(t, c.sortedI,
						func(tr *tracer) IOR.IOResult[map[string]string] { return c.fusedI(withKey(tr))(in) },
						func(tr *tracer) IOR.IOResult[map[string]string] { return c.generiI(withKey(tr))(in) })
					elems := func(tr *tracer) map[string]IOR.IOResult[string] {
						ms := make(map[string]IOR.IOResult[string])
						for k, n := range in {
							ms[k] = failAt(tr, bad)(n)
						}
						return ms
					}
					runBoth(t, c.sorted,
						func(tr *tracer) IOR.IOResult[map[string]string] { return c.fusedS(elems(tr)) },
						func(tr *tracer) IOR.IOResult[map[string]string] { return c.generiS(elems(tr)) })
				})
			}
		}
		t.Run(c.name+" larger maps", func(t *testing.T) {
			in := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4}
			f := F.Flow2(strconv.Itoa, IOR.Of[string])
			vf, ef := c.fused(f)(in)()
			vg, eg := c.generic(f)(in)()
			assert.Equal(t, vg, vf)
			assert.Equal(t, eg, ef)
			_, ef = c.fused(func(int) IOR.IOResult[string] { return IOR.Left[string](errLawA) })(in)()
			assert.Equal(t, errLawA, ef)
		})
		t.Run(c.name+" result map is shared between runs", func(t *testing.T) {
			// like the fold it replaces, the map is created when the traversal is built
			in := map[string]int{"a": 1, "b": 2}
			f := F.Flow2(strconv.Itoa, IOR.Of[string])
			for _, m := range []IOR.IOResult[map[string]string]{c.fused(f)(in), c.generic(f)(in)} {
				a, _ := m()
				b, _ := m()
				assert.Equal(t, fmt.Sprintf("%p", a), fmt.Sprintf("%p", b))
			}
		})
	}
}

func TestFusedLaws_Monoid(t *testing.T) {
	m := N.MonoidSum[int]()
	cases := []struct {
		name           string
		fused, generic IOR.Monoid[int]
		sorted         bool
	}{
		{"default", IOR.ApplicativeMonoid(m), monoid.ApplicativeMonoid(IOR.MonadOf[int], IOR.Map[int, func(int) int], IOR.Ap[int, int], m), true},
		{"par", IOR.ApplicativeMonoidPar(m), monoid.ApplicativeMonoid(IOR.MonadOf[int], IOR.Map[int, func(int) int], IOR.ApPar[int, int], m), true},
		{"seq", IOR.ApplicativeMonoidSeq(m), monoid.ApplicativeMonoid(IOR.MonadOf[int], IOR.Map[int, func(int) int], IOR.ApSeq[int, int], m), false},
	}
	for _, c := range cases {
		for _, e1 := range errs {
			for _, e2 := range []error{nil, errLawB} {
				t.Run(fmt.Sprint(c.name, e1, e2), func(t *testing.T) {
					runBoth(t, c.sorted,
						func(tr *tracer) IOR.IOResult[int] { return c.fused.Concat(ior(tr, "x", 1, e1), ior(tr, "y", 2, e2)) },
						func(tr *tracer) IOR.IOResult[int] { return c.generic.Concat(ior(tr, "x", 1, e1), ior(tr, "y", 2, e2)) })
				})
			}
		}
		vf, ef := c.fused.Empty()()
		vg, eg := c.generic.Empty()()
		assert.Equal(t, vg, vf)
		assert.Equal(t, eg, ef)
	}
}

func TestFusedLaws_Instances(t *testing.T) {
	for _, e := range errs {
		t.Run(fmt.Sprint(e), func(t *testing.T) {
			runBoth(t, false,
				func(*tracer) IOR.IOResult[int] { return IOR.Pointed[int]().Of(3) },
				func(*tracer) IOR.IOResult[int] { return IOR.Of(3) })
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[int] { return IOR.Functor[int, int]().Map(N.Add(1))(ior(tr, "a", 1, e)) },
				func(tr *tracer) IOR.IOResult[int] { return IOR.Map(N.Add(1))(ior(tr, "a", 1, e)) })
			k := func(tr *tracer) IOR.Kleisli[int, int] {
				return func(n int) IOR.IOResult[int] { return ior(tr, "k", n*2, e) }
			}
			for _, mo := range []func() interface {
				Of(int) IOR.IOResult[int]
				Map(func(int) int) IOR.Operator[int, int]
				Chain(IOR.Kleisli[int, int]) IOR.Operator[int, int]
			}{
				func() interface {
					Of(int) IOR.IOResult[int]
					Map(func(int) int) IOR.Operator[int, int]
					Chain(IOR.Kleisli[int, int]) IOR.Operator[int, int]
				} {
					return IOR.Monad[int, int]()
				},
				func() interface {
					Of(int) IOR.IOResult[int]
					Map(func(int) int) IOR.Operator[int, int]
					Chain(IOR.Kleisli[int, int]) IOR.Operator[int, int]
				} {
					return IOR.MonadSeq[int, int]()
				},
			} {
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[int] { return mo().Chain(k(tr))(mo().Of(1)) },
					func(tr *tracer) IOR.IOResult[int] { return IOR.Chain(k(tr))(IOR.Of(1)) })
				runBoth(t, false,
					func(tr *tracer) IOR.IOResult[int] { return mo().Map(N.Add(1))(ior(tr, "a", 1, e)) },
					func(tr *tracer) IOR.IOResult[int] { return IOR.Map(N.Add(1))(ior(tr, "a", 1, e)) })
			}
			fab := func(tr *tracer) IOR.IOResult[func(int) int] { return ior(tr, "fab", N.Add(1), e) }
			runBoth(t, true,
				func(tr *tracer) IOR.IOResult[int] { return IOR.MonadPar[int, int]().Ap(ior(tr, "a", 1, nil))(fab(tr)) },
				func(tr *tracer) IOR.IOResult[int] { return IOR.ApPar[int](ior(tr, "a", 1, nil))(fab(tr)) })
			runBoth(t, false,
				func(tr *tracer) IOR.IOResult[int] { return IOR.MonadSeq[int, int]().Ap(ior(tr, "a", 1, nil))(fab(tr)) },
				func(tr *tracer) IOR.IOResult[int] { return IOR.ApSeq[int](ior(tr, "a", 1, nil))(fab(tr)) })
		})
	}
}

// TestFusedLaws_ParallelLeftmostError makes the leftmost failure finish first,
// so that a "last error wins" implementation would be detected.
func TestFusedLaws_ParallelLeftmostError(t *testing.T) {
	pair := func() []IOR.IOResult[int] {
		done := make(chan struct{})
		first := func() (int, error) { defer close(done); return 0, errLawA }
		second := func() (int, error) { <-done; return 0, errLawB }
		return []IOR.IOResult[int]{first, second}
	}
	parGeneric := array.Traverse[[]IOR.IOResult[int]](IOR.Of[[]int], IOR.Map[[]int, func(int) []int], IOR.Ap[[]int, int], F.Identity[IOR.IOResult[int]])
	for _, sq := range []func([]IOR.IOResult[int]) IOR.IOResult[[]int]{IOR.SequenceArray[int], IOR.SequenceArrayPar[int], parGeneric} {
		_, err := sq(pair())()
		assert.Equal(t, errLawA, err)
	}
	ms := pair()
	_, err := IOR.TraverseArray(func(i int) IOR.IOResult[int] { return ms[i] })([]int{0, 1})()
	assert.Equal(t, errLawA, err)
	// Ap: the error of the function side (on the new goroutine) wins
	ms = pair()
	_, err = IOR.MonadApPar(IOR.MonadMap(ms[0], F.Constant1[int](N.Add(1))), ms[1])()
	assert.Equal(t, errLawA, err)
	ms = pair()
	_, err = oldMonadApPar(IOR.MonadMap(ms[0], F.Constant1[int](N.Add(1))), ms[1])()
	assert.Equal(t, errLawA, err)
	ms = pair()
	_, err = IOR.MonadApSecond(ms[0], ms[1])()
	assert.Equal(t, errLawA, err)
	ms = pair()
	_, err = IOR.ApS(lawSetX, ms[1])(IOR.MonadMap(ms[0], func(int) lawState { return lawState{} }))()
	assert.Equal(t, errLawA, err)
}
