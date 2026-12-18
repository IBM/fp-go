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

package readeriooption_test

// The operations of ReaderIOOption are fused into direct closures for speed.
// These tests pin every fused implementation to the generic derivation it
// replaced (optiont instantiated with readerio, plus the chain, apply,
// functor, fromreader, fromoption and array type classes in internal/), so
// that the two cannot drift apart: same results for Some and None inputs and
// several environments, and the same order of effects in each phase
// (building the computation, applying the environment, running the IO).

import (
	"slices"
	"strconv"
	"sync"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	INTFO "github.com/IBM/fp-go/v2/internal/fromoption"
	INTFR "github.com/IBM/fp-go/v2/internal/fromreader"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	INTO "github.com/IBM/fp-go/v2/internal/optiont"
	"github.com/IBM/fp-go/v2/iooption"
	"github.com/IBM/fp-go/v2/lazy"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerio"
	RIOO "github.com/IBM/fp-go/v2/readeriooption"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

type (
	rioo[A any]  = RIOO.ReaderIOOption[int, A]
	eff[A any]   = func(int) func() A
	pinFn        = func(int) int
	pinSetterFn  = func(int) func(hotState) hotState
	pinTramp     = tailrec.Trampoline[int, int]
	pinKleisli   = func(int) rioo[int]
	pinSource    = func(*tracer) rioo[int]
	pinKleisliTr = func(*tracer) pinKleisli
)

// generic derivations, optiont instantiated with readerio (the baseline forms)

func gOf[A any](a A) rioo[A] { return INTO.Of(readerio.Of[int, O.Option[A]], a) }

func gNone[A any]() rioo[A] { return INTO.None(readerio.Of[int, O.Option[A]]) }

func gFromOption[A any](o O.Option[A]) rioo[A] { return readerio.Of[int](o) }

func gSomeReader[A any](r func(int) A) rioo[A] { return F.Flow2(r, iooption.Some[A]) }

func gMonadMap[A, B any](fa rioo[A], f func(A) B) rioo[B] {
	return INTO.MonadMap(readerio.MonadMap[int, O.Option[A], O.Option[B]], fa, f)
}

func gMap[A, B any](f func(A) B) func(rioo[A]) rioo[B] {
	return INTO.Map(readerio.Map[int, O.Option[A], O.Option[B]], f)
}

func gMonadChain[A, B any](ma rioo[A], f func(A) rioo[B]) rioo[B] {
	return INTO.MonadChain(readerio.MonadChain[int, O.Option[A], O.Option[B]], readerio.Of[int, O.Option[B]], ma, f)
}

func gChain[A, B any](f func(A) rioo[B]) func(rioo[A]) rioo[B] {
	return INTO.Chain(readerio.Chain[int, O.Option[A], O.Option[B]], readerio.Of[int, O.Option[B]], f)
}

func gMonadAp[A, B any](fab rioo[func(A) B], fa rioo[A]) rioo[B] {
	return INTO.MonadAp(
		readerio.MonadAp[O.Option[B], int, O.Option[A]],
		readerio.MonadMap[int, O.Option[func(A) B], func(O.Option[A]) O.Option[B]],
		fab, fa)
}

func gAp[B, A any](fa rioo[A]) func(rioo[func(A) B]) rioo[B] {
	return INTO.Ap(
		readerio.Ap[O.Option[B], int, O.Option[A]],
		readerio.Map[int, O.Option[func(A) B], func(O.Option[A]) O.Option[B]],
		fa)
}

func gMonadAlt[A any](first rioo[A], second func() rioo[A]) rioo[A] {
	return INTO.MonadAlt(readerio.Of[int, O.Option[A]], readerio.MonadChain[int, O.Option[A], O.Option[A]], first, second)
}

func gAlt[A any](second func() rioo[A]) func(rioo[A]) rioo[A] {
	return INTO.Alt(readerio.Of[int, O.Option[A]], readerio.Chain[int, O.Option[A], O.Option[A]], second)
}

// tracer records the order in which traced effects happen. It is guarded by
// a mutex because the parallel operations log from several goroutines.
type tracer struct {
	mu  sync.Mutex
	log []string
}

func (t *tracer) add(s string) {
	t.mu.Lock()
	t.log = append(t.log, s)
	t.mu.Unlock()
}

func (t *tracer) snapshot() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.log)
}

// opt returns a ReaderIOOption that logs when the environment is applied and
// when the IO runs; it yields Some(a+r) if ok and None otherwise.
func (t *tracer) opt(name string, a int, ok bool) rioo[int] {
	return func(r int) func() O.Option[int] {
		t.add(name + "@r")
		return func() O.Option[int] {
			t.add(name)
			if ok {
				return O.Some(a + r)
			}
			return O.None[int]()
		}
	}
}

func (t *tracer) some(name string, a int) rioo[int] { return t.opt(name, a, true) }

func (t *tracer) none(name string) rioo[int] { return t.opt(name, 0, false) }

// rio is a traced plain ReaderIO, used for the handlers of MonadFold.
func (t *tracer) rio(name string, a int) readerio.ReaderIO[int, int] {
	return func(r int) func() int {
		t.add(name + "@r")
		return func() int {
			t.add(name)
			return a + r
		}
	}
}

// rd is a traced Reader of an Option, used as input of Fold and GetOrElse.
func (t *tracer) rd(name string, a int, ok bool) reader.Reader[int, O.Option[int]] {
	return func(r int) O.Option[int] {
		t.add(name + "@r")
		if ok {
			return O.Some(a + r)
		}
		return O.None[int]()
	}
}

// liftR turns a Reader into the effect shape of the harness; its effects
// happen in the reader phase.
func liftR[A any](rd reader.Reader[int, A]) eff[A] {
	return func(r int) func() A {
		a := rd(r)
		return func() A { return a }
	}
}

var pinEnvs = []int{0, 7, 100}

type phases struct {
	build, reader, run []string
}

func trace[A any](tr *tracer, env int, mk func(tr *tracer) eff[A]) (A, phases) {
	m := mk(tr)
	b := tr.snapshot()
	i := m(env)
	r := tr.snapshot()[len(b):]
	a := i()
	return a, phases{build: b, reader: r, run: tr.snapshot()[len(b)+len(r):]}
}

// runBoth compares result and effect order of the fused and the generic
// version for several environments. With parallel set the effects of the run
// phase happen concurrently, so only their multiset is compared.
func runBoth[A any](t *testing.T, parallel bool, fused, generic func(tr *tracer) eff[A]) {
	t.Helper()
	for _, env := range pinEnvs {
		af, pf := trace(&tracer{}, env, fused)
		ag, pg := trace(&tracer{}, env, generic)
		assert.Equal(t, ag, af, "result, env %d", env)
		assert.Equal(t, pg.build, pf.build, "build phase, env %d", env)
		assert.Equal(t, pg.reader, pf.reader, "reader phase, env %d", env)
		if parallel {
			slices.Sort(pf.run)
			slices.Sort(pg.run)
		}
		assert.Equal(t, pg.run, pf.run, "run phase, env %d", env)
	}
}

// sources are the inputs every unary operation is checked with.
var sources = map[string]pinSource{
	"Some": func(tr *tracer) rioo[int] { return tr.some("fa", 1) },
	"None": func(tr *tracer) rioo[int] { return tr.none("fa") },
}

// kleislis succeed, fail, or depend on the (environment dependent) value.
var kleislis = map[string]pinKleisliTr{
	"KSome": func(tr *tracer) pinKleisli {
		return func(a int) rioo[int] { return tr.some("k"+strconv.Itoa(a), a) }
	},
	"KNone": func(tr *tracer) pinKleisli {
		return func(a int) rioo[int] { return tr.none("k" + strconv.Itoa(a)) }
	},
	"KOdd": func(tr *tracer) pinKleisli {
		return func(a int) rioo[int] { return tr.opt("k"+strconv.Itoa(a), a, a%2 == 1) }
	},
}

func TestFusedLaws_Constructors(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		runBoth(t, false,
			func(*tracer) rioo[int] { return RIOO.Of[int](7) },
			func(*tracer) rioo[int] { return gOf(7) })
	})
	t.Run("Some", func(t *testing.T) {
		runBoth(t, false,
			func(*tracer) rioo[int] { return RIOO.Some[int](7) },
			func(*tracer) rioo[int] { return gOf(7) })
	})
	t.Run("None", func(t *testing.T) {
		runBoth(t, false,
			func(*tracer) rioo[int] { return RIOO.None[int, int]() },
			func(*tracer) rioo[int] { return gNone[int]() })
	})
	t.Run("FromOption", func(t *testing.T) {
		for _, o := range []O.Option[int]{O.Some(3), O.None[int]()} {
			runBoth(t, false,
				func(*tracer) rioo[int] { return RIOO.FromOption[int](o) },
				func(*tracer) rioo[int] { return gFromOption(o) })
		}
	})
	rd := func(tr *tracer) func(int) string {
		return func(r int) string {
			tr.add("rd")
			return strconv.Itoa(r)
		}
	}
	t.Run("SomeReader", func(t *testing.T) {
		runBoth(t, false,
			func(tr *tracer) rioo[string] { return RIOO.SomeReader(rd(tr)) },
			func(tr *tracer) rioo[string] { return gSomeReader(rd(tr)) })
	})
	t.Run("FromReader", func(t *testing.T) {
		runBoth(t, false,
			func(tr *tracer) rioo[string] { return RIOO.FromReader(rd(tr)) },
			func(tr *tracer) rioo[string] { return gSomeReader(rd(tr)) })
	})
	t.Run("Ask", func(t *testing.T) {
		runBoth(t, false,
			func(*tracer) rioo[int] { return RIOO.Ask[int]() },
			func(*tracer) rioo[int] { return INTFR.Ask(gSomeReader[int])() })
	})
	t.Run("Asks", func(t *testing.T) {
		runBoth(t, false,
			func(tr *tracer) rioo[string] { return RIOO.Asks(rd(tr)) },
			func(tr *tracer) rioo[string] { return INTFR.Asks(gSomeReader[string])(rd(tr)) })
	})
}

func TestFusedLaws_Functor(t *testing.T) {
	for name, src := range sources {
		t.Run("MonadMap/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) rioo[string] { return RIOO.MonadMap(src(tr), strconv.Itoa) },
				func(tr *tracer) rioo[string] { return gMonadMap(src(tr), strconv.Itoa) })
		})
		t.Run("Map/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) rioo[string] { return RIOO.Map[int](strconv.Itoa)(src(tr)) },
				func(tr *tracer) rioo[string] { return gMap(strconv.Itoa)(src(tr)) })
		})
	}
	add := F.Curry2(func(a, b int) int { return a*10 + b })
	fabs := map[string]func(*tracer) rioo[pinFn]{
		"Some": func(tr *tracer) rioo[pinFn] { return gMap(add)(tr.some("fab", 2)) },
		"None": func(tr *tracer) rioo[pinFn] { return gMap(add)(tr.none("fab")) },
	}
	for name, fab := range fabs {
		t.Run("MonadFlap/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) rioo[int] { return RIOO.MonadFlap(fab(tr), 3) },
				func(tr *tracer) rioo[int] { return INTF.MonadFlap(gMonadMap[pinFn, int], fab(tr), 3) })
		})
		t.Run("Flap/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) rioo[int] { return RIOO.Flap[int, int](3)(fab(tr)) },
				func(tr *tracer) rioo[int] { return INTF.Flap(gMap[pinFn, int], 3)(fab(tr)) })
		})
	}
}

func TestFusedLaws_Chain(t *testing.T) {
	for sname, src := range sources {
		for kname, k := range kleislis {
			t.Run("MonadChain/"+sname+"/"+kname, func(t *testing.T) {
				runBoth(t, false,
					func(tr *tracer) rioo[int] { return RIOO.MonadChain(src(tr), k(tr)) },
					func(tr *tracer) rioo[int] { return gMonadChain(src(tr), k(tr)) })
			})
			t.Run("Chain/"+sname+"/"+kname, func(t *testing.T) {
				runBoth(t, false,
					func(tr *tracer) rioo[int] { return RIOO.Chain(k(tr))(src(tr)) },
					func(tr *tracer) rioo[int] { return gChain(k(tr))(src(tr)) })
			})
			t.Run("Flatten/"+sname+"/"+kname, func(t *testing.T) {
				mma := func(tr *tracer) rioo[rioo[int]] { return gMap(k(tr))(src(tr)) }
				runBoth(t, false,
					func(tr *tracer) rioo[int] { return RIOO.Flatten(mma(tr)) },
					func(tr *tracer) rioo[int] { return gMonadChain(mma(tr), F.Identity[rioo[int]]) })
			})
		}
		optK := func(tr *tracer) func(int) O.Option[int] {
			return func(a int) O.Option[int] {
				tr.add("optK" + strconv.Itoa(a))
				if a%2 == 1 {
					return O.Some(a * 3)
				}
				return O.None[int]()
			}
		}
		t.Run("MonadChainOptionK/"+sname, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) rioo[int] { return RIOO.MonadChainOptionK(src(tr), optK(tr)) },
				func(tr *tracer) rioo[int] {
					return INTFO.MonadChainOptionK(gMonadChain[int, int], gFromOption[int], src(tr), optK(tr))
				})
		})
		t.Run("ChainOptionK/"+sname, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) rioo[int] { return RIOO.ChainOptionK[int](optK(tr))(src(tr)) },
				func(tr *tracer) rioo[int] {
					return INTFO.ChainOptionK(gChain[int, int], gFromOption[int], optK(tr))(src(tr))
				})
		})
	}
	step := func(noneAt int) func(tr *tracer) func(int) rioo[pinTramp] {
		return func(tr *tracer) func(int) rioo[pinTramp] {
			return func(n int) rioo[pinTramp] {
				tr.add("step" + strconv.Itoa(n))
				return gMap(func(x int) pinTramp {
					if n <= 0 {
						return tailrec.Land[int](x)
					}
					return tailrec.Bounce[int](n - 1)
				})(tr.opt("s"+strconv.Itoa(n), n, n != noneAt))
			}
		}
	}
	var rec func(f func(int) rioo[pinTramp]) func(int) rioo[int]
	rec = func(f func(int) rioo[pinTramp]) func(int) rioo[int] {
		return func(a int) rioo[int] {
			return gMonadChain(f(a), func(t pinTramp) rioo[int] {
				if t.Landed {
					return gOf(t.Land)
				}
				return rec(f)(t.Bounce)
			})
		}
	}
	for _, noneAt := range []int{-1, 0, 1, 3} {
		t.Run("TailRec/noneAt"+strconv.Itoa(noneAt), func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) rioo[int] { return RIOO.TailRec(step(noneAt)(tr))(3) },
				func(tr *tracer) rioo[int] { return rec(step(noneAt)(tr))(3) })
		})
	}
}

func TestFusedLaws_Apply(t *testing.T) {
	add := F.Curry2(func(a, b int) int { return a*1000 + b })
	fabs := map[string]func(*tracer) rioo[pinFn]{
		"Some": func(tr *tracer) rioo[pinFn] { return gMap(add)(tr.some("fab", 1)) },
		"None": func(tr *tracer) rioo[pinFn] { return gMap(add)(tr.none("fab")) },
	}
	fas := map[string]pinSource{
		"Some": func(tr *tracer) rioo[int] { return tr.some("fa", 2) },
		"None": func(tr *tracer) rioo[int] { return tr.none("fa") },
	}
	for fname, fab := range fabs {
		for aname, fa := range fas {
			t.Run("MonadAp/"+fname+"/"+aname, func(t *testing.T) {
				runBoth(t, true,
					func(tr *tracer) rioo[int] { return RIOO.MonadAp(fab(tr), fa(tr)) },
					func(tr *tracer) rioo[int] { return gMonadAp(fab(tr), fa(tr)) })
			})
			t.Run("Ap/"+fname+"/"+aname, func(t *testing.T) {
				runBoth(t, true,
					func(tr *tracer) rioo[int] { return RIOO.Ap[int](fa(tr))(fab(tr)) },
					func(tr *tracer) rioo[int] { return gAp[int](fa(tr))(fab(tr)) })
			})
		}
	}
}

func TestFusedLaws_Alt(t *testing.T) {
	seconds := map[string]func(*tracer) func() rioo[int]{
		"Some": func(tr *tracer) func() rioo[int] {
			return func() rioo[int] {
				tr.add("second")
				return tr.some("snd", 5)
			}
		},
		"None": func(tr *tracer) func() rioo[int] {
			return func() rioo[int] {
				tr.add("second")
				return tr.none("snd")
			}
		},
	}
	for fname, first := range sources {
		for sname, second := range seconds {
			t.Run("MonadAlt/"+fname+"/"+sname, func(t *testing.T) {
				runBoth(t, false,
					func(tr *tracer) rioo[int] { return RIOO.MonadAlt(first(tr), second(tr)) },
					func(tr *tracer) rioo[int] { return gMonadAlt(first(tr), second(tr)) })
			})
			t.Run("Alt/"+fname+"/"+sname, func(t *testing.T) {
				runBoth(t, false,
					func(tr *tracer) rioo[int] { return RIOO.Alt(second(tr))(first(tr)) },
					func(tr *tracer) rioo[int] { return gAlt(second(tr))(first(tr)) })
			})
		}
	}
}

func TestFusedLaws_Fold(t *testing.T) {
	onNoneR := func(tr *tracer) reader.Reader[int, string] {
		return func(r int) string {
			tr.add("onNone@r")
			return "none" + strconv.Itoa(r)
		}
	}
	onSomeR := func(tr *tracer) func(int) reader.Reader[int, string] {
		return func(a int) reader.Reader[int, string] {
			return func(r int) string {
				tr.add("onSome@r")
				return strconv.Itoa(a*1000 + r)
			}
		}
	}
	defR := func(tr *tracer) reader.Reader[int, int] {
		return func(r int) int {
			tr.add("default@r")
			return -r
		}
	}
	for _, ok := range []bool{true, false} {
		name := "None"
		if ok {
			name = "Some"
		}
		t.Run("Fold/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) eff[string] {
					return liftR(F.Pipe1(tr.rd("fa", 1, ok), RIOO.Fold(onNoneR(tr), onSomeR(tr))))
				},
				func(tr *tracer) eff[string] {
					return liftR(F.Pipe1(tr.rd("fa", 1, ok),
						INTO.MatchE(reader.Chain[int, O.Option[int], string], lazy.Of(onNoneR(tr)), onSomeR(tr))))
				})
		})
		t.Run("GetOrElse/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) eff[int] {
					return liftR(F.Pipe1(tr.rd("fa", 1, ok), RIOO.GetOrElse(defR(tr))))
				},
				func(tr *tracer) eff[int] {
					return liftR(F.Pipe1(tr.rd("fa", 1, ok),
						INTO.GetOrElse(reader.Chain[int, O.Option[int], int], lazy.Of(defR(tr)), reader.Of[int, int])))
				})
		})
	}
	onSomeRIO := func(tr *tracer) func(int) readerio.ReaderIO[int, int] {
		return func(a int) readerio.ReaderIO[int, int] { return tr.rio("onSome", a*1000) }
	}
	for name, src := range sources {
		t.Run("MonadFold/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) eff[int] { return RIOO.MonadFold(src(tr), tr.rio("onNone", -1), onSomeRIO(tr)) },
				func(tr *tracer) eff[int] {
					return INTO.MonadMatchE(src(tr), readerio.MonadChain[int, O.Option[int], int], lazy.Of(tr.rio("onNone", -1)), onSomeRIO(tr))
				})
		})
	}
}

func TestFusedLaws_Do(t *testing.T) {
	starts := map[string]func(*tracer) rioo[hotState]{
		"Some": func(tr *tracer) rioo[hotState] {
			return gMap(func(x int) hotState { return hotState{X: x} })(tr.some("s", 1))
		},
		"None": func(tr *tracer) rioo[hotState] {
			return gMap(func(x int) hotState { return hotState{X: x} })(tr.none("s"))
		},
	}
	kSs := map[string]func(*tracer) func(hotState) rioo[int]{
		"KSome": func(tr *tracer) func(hotState) rioo[int] {
			return func(s hotState) rioo[int] { return tr.some("k", s.X) }
		},
		"KNone": func(tr *tracer) func(hotState) rioo[int] {
			return func(hotState) rioo[int] { return tr.none("k") }
		},
	}
	f := func(s hotState) int { return s.X * 2 }
	for sname, start := range starts {
		for kname, kS := range kSs {
			t.Run("Bind/"+sname+"/"+kname, func(t *testing.T) {
				runBoth(t, false,
					func(tr *tracer) rioo[hotState] { return RIOO.Bind(pinSetterFn(hotSetY), kS(tr))(start(tr)) },
					func(tr *tracer) rioo[hotState] {
						return INTC.Bind(gChain[hotState, hotState], gMap[int, hotState], pinSetterFn(hotSetY), kS(tr))(start(tr))
					})
			})
		}
		t.Run("Let/"+sname, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) rioo[hotState] { return RIOO.Let[int](hotSetY, f)(start(tr)) },
				func(tr *tracer) rioo[hotState] { return INTF.Let(gMap[hotState, hotState], hotSetY, f)(start(tr)) })
		})
		t.Run("LetTo/"+sname, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) rioo[hotState] { return RIOO.LetTo[int](hotSetY, 9)(start(tr)) },
				func(tr *tracer) rioo[hotState] { return INTF.LetTo(gMap[hotState, hotState], hotSetY, 9)(start(tr)) })
		})
		for aname, fa := range sources {
			t.Run("ApS/"+sname+"/"+aname, func(t *testing.T) {
				runBoth(t, true,
					func(tr *tracer) rioo[hotState] { return RIOO.ApS(hotSetY, fa(tr))(start(tr)) },
					func(tr *tracer) rioo[hotState] {
						return INTA.ApS(gAp[hotState, int], gMap[hotState, func(int) hotState], hotSetY, fa(tr))(start(tr))
					})
			})
		}
	}
	setter := func(x int) hotState { return hotState{Y: x} }
	for name, src := range sources {
		t.Run("BindTo/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(tr *tracer) rioo[hotState] { return RIOO.BindTo[int](setter)(src(tr)) },
				func(tr *tracer) rioo[hotState] { return INTC.BindTo(gMap[int, hotState], setter)(src(tr)) })
		})
	}
}

func TestFusedLaws_Traverse(t *testing.T) {
	// element 3 (or index 2) yields None
	k := func(tr *tracer) func(int) rioo[int] {
		return func(a int) rioo[int] {
			tr.add("f" + strconv.Itoa(a))
			return tr.opt("e"+strconv.Itoa(a), a, a != 3)
		}
	}
	kI := func(tr *tracer) func(int, int) rioo[int] {
		return func(i, a int) rioo[int] {
			tr.add("f" + strconv.Itoa(i))
			return tr.opt("e"+strconv.Itoa(i), i*a, i != 2)
		}
	}
	for _, in := range [][]int{nil, {}, {1}, {3}, {1, 2}, {1, 2, 4, 5}, {1, 2, 3, 4, 5}} {
		t.Run("TraverseArray", func(t *testing.T) {
			runBoth(t, true,
				func(tr *tracer) rioo[[]int] { return RIOO.TraverseArray(k(tr))(in) },
				func(tr *tracer) rioo[[]int] {
					return INTAR.Traverse[[]int](gOf[[]int], gMap[[]int, func(int) []int], gAp[[]int, int], k(tr))(in)
				})
		})
		t.Run("TraverseArrayWithIndex", func(t *testing.T) {
			runBoth(t, true,
				func(tr *tracer) rioo[[]int] { return RIOO.TraverseArrayWithIndex(kI(tr))(in) },
				func(tr *tracer) rioo[[]int] {
					return INTAR.TraverseWithIndex[[]int](gOf[[]int], gMap[[]int, func(int) []int], gAp[[]int, int], kI(tr))(in)
				})
		})
	}
	t.Run("TraverseArray empty is Some(nil)", func(t *testing.T) {
		for _, in := range [][]int{nil, {}} {
			assert.Equal(t, O.Some[[]int](nil), RIOO.TraverseArray(hotK)(in)(1)())
		}
	})
}
