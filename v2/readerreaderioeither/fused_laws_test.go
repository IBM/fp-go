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

package readerreaderioeither_test

// The operations of ReaderReaderIOEither are fused into direct closures for
// speed. These tests pin every fused implementation to the generic ReaderT
// derivation in internal/readert (and the type classes in internal/)
// instantiated with readerioeither, so that the two cannot drift apart: same
// final Either, and the same effects in the same order when the computation
// is built, when the outer environment is applied, when the inner
// environment is applied and when the resulting IO runs.

import (
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	INTFE "github.com/IBM/fp-go/v2/internal/fromeither"
	INTFIO "github.com/IBM/fp-go/v2/internal/fromio"
	INTFIOE "github.com/IBM/fp-go/v2/internal/fromioeither"
	INTFR "github.com/IBM/fp-go/v2/internal/fromreader"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/readert"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readereither"
	"github.com/IBM/fp-go/v2/readerio"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
	"github.com/IBM/fp-go/v2/readeroption"
	RRIOE "github.com/IBM/fp-go/v2/readerreaderioeither"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

type (
	pinR   = string
	pinC   = string
	pinErr = string

	pinRR[A any]  = RRIOE.ReaderReaderIOEither[pinR, pinC, pinErr, A]
	pinRIO[A any] = RIOE.ReaderIOEither[pinC, pinErr, A]
	pinE[A any]   = either.Either[pinErr, A]
	pinFn         = func(int) int
)

var (
	pinOuters = []pinR{"r", "rr"}
	pinInners = []pinC{"c", "ccc"}
)

// pinTracer records when a step is applied to the outer environment ("r:"),
// to the inner environment ("c:") and when its IO runs ("io:"). It is guarded
// by a mutex because the parallel operations log from several goroutines.
type pinTracer struct {
	mu  sync.Mutex
	log []string
}

func (tr *pinTracer) add(s string) {
	tr.mu.Lock()
	tr.log = append(tr.log, s)
	tr.mu.Unlock()
}

func (tr *pinTracer) snapshot() []string {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return slices.Clone(tr.log)
}

// stepE logs every phase; a Right value depends on both environments
func (tr *pinTracer) stepE(m string, ea pinE[int]) pinRR[int] {
	return func(r pinR) pinRIO[int] {
		tr.add("r:" + m + "@" + r)
		return func(c pinC) ioeither.IOEither[pinErr, int] {
			tr.add("c:" + m + "@" + c)
			return func() pinE[int] {
				tr.add("io:" + m)
				return either.MonadMap(ea, func(a int) int { return a*100 + len(r)*10 + len(c) })
			}
		}
	}
}

func (tr *pinTracer) step(m string, a int) pinRR[int] { return tr.stepE(m, either.Right[pinErr](a)) }

func (tr *pinTracer) fail(m string) pinRR[int] { return tr.stepE(m, either.Left[int]("err:"+m)) }

func (tr *pinTracer) input(name string) pinRR[int] {
	if name == "right" {
		return tr.step("a", 3)
	}
	return tr.fail("a")
}

func (tr *pinTracer) io(m string, a int) io.IO[int] {
	return func() int {
		tr.add("io:" + m)
		return a
	}
}

func (tr *pinTracer) ioe(m string, ea pinE[int]) ioeither.IOEither[pinErr, int] {
	return func() pinE[int] {
		tr.add("io:" + m)
		return ea
	}
}

func (tr *pinTracer) rd(m string, a int) reader.Reader[pinR, int] {
	return func(r pinR) int {
		tr.add("r:" + m + "@" + r)
		return a + len(r)
	}
}

func (tr *pinTracer) rio(m string, a int) readerio.ReaderIO[pinR, int] {
	return func(r pinR) io.IO[int] {
		tr.add("r:" + m + "@" + r)
		return tr.io(m, a+len(r))
	}
}

func (tr *pinTracer) re(m string, ea pinE[int]) readereither.ReaderEither[pinR, pinErr, int] {
	return func(r pinR) pinE[int] {
		tr.add("r:" + m + "@" + r)
		return either.MonadMap(ea, func(a int) int { return a + len(r) })
	}
}

func (tr *pinTracer) rioe(m string, ea pinE[int]) RIOE.ReaderIOEither[pinR, pinErr, int] {
	return func(r pinR) ioeither.IOEither[pinErr, int] {
		tr.add("r:" + m + "@" + r)
		return tr.ioe(m, either.MonadMap(ea, func(a int) int { return a + len(r) }))
	}
}

func (tr *pinTracer) ro(m string, some bool) readeroption.ReaderOption[pinR, int] {
	return func(r pinR) option.Option[int] {
		tr.add("r:" + m + "@" + r)
		if some {
			return option.Some(len(r))
		}
		return option.None[int]()
	}
}

func (tr *pinTracer) onNone() pinErr {
	tr.add("onNone")
	return "none"
}

// generic ReaderT operations instantiated with readerioeither

func gLift[A any](m pinRIO[A]) pinRR[A] { return reader.Of[pinR](m) }

func gOf[A any](a A) pinRR[A] { return readert.MonadOf[pinRR[A]](RIOE.Of[pinC, pinErr, A], a) }

func gMonadMap[A, B any](fa pinRR[A], f func(A) B) pinRR[B] {
	return readert.MonadMap[pinRR[A], pinRR[B]](RIOE.MonadMap[pinC, pinErr, A, B], fa, f)
}

func gMap[A, B any](f func(A) B) func(pinRR[A]) pinRR[B] {
	return readert.Map[pinRR[A], pinRR[B]](RIOE.Map[pinC, pinErr, A, B], f)
}

func gMonadChain[A, B any](fa pinRR[A], f func(A) pinRR[B]) pinRR[B] {
	return readert.MonadChain(RIOE.MonadChain[pinC, pinErr, A, B], fa, f)
}

func gChain[A, B any](f func(A) pinRR[B]) func(pinRR[A]) pinRR[B] {
	return readert.Chain[pinRR[A]](RIOE.Chain[pinC, pinErr, A, B], f)
}

func gMonadChainFirst[A, B any](fa pinRR[A], f func(A) pinRR[B]) pinRR[A] {
	return readert.MonadChainFirst(RIOE.MonadChainFirst[pinC, pinErr, A, B], fa, f)
}

func gChainFirst[A, B any](f func(A) pinRR[B]) func(pinRR[A]) pinRR[A] {
	return readert.ChainFirst[pinRR[A]](RIOE.ChainFirst[pinC, pinErr, A, B], f)
}

func gMonadAp[A, B any](fab pinRR[func(A) B], fa pinRR[A]) pinRR[B] {
	return readert.MonadAp[pinRR[A], pinRR[B], pinRR[func(A) B], pinR, A](RIOE.MonadAp[pinC, pinErr, A, B], fab, fa)
}

func gAp[A, B any](fa pinRR[A]) func(pinRR[func(A) B]) pinRR[B] {
	return readert.Ap[pinRR[A], pinRR[B], pinRR[func(A) B], pinR, A](RIOE.Ap[B, pinC, pinErr, A], fa)
}

func gMonadChainLeft(fa pinRR[int], f func(pinErr) pinRR[int]) pinRR[int] {
	return readert.MonadChain(RIOE.MonadChainLeft[pinC, pinErr, pinErr, int], fa, f)
}

func gMonadChainFirstLeft(fa pinRR[int], f func(pinErr) pinRR[int]) pinRR[int] {
	return readert.MonadChainFirst(RIOE.MonadChainFirstLeft[int, pinC, pinErr, pinErr, int], fa, f)
}

func gFromReader[A any](rd reader.Reader[pinR, A]) pinRR[A] {
	return readert.MonadFromReader[reader.Reader[pinR, A], pinRR[A]](RIOE.Of[pinC, pinErr, A], rd)
}

func gFromEither[A any](e pinE[A]) pinRR[A] { return gLift(RIOE.FromEither[pinC](e)) }

func gFromIO[A any](i io.IO[A]) pinRR[A] { return gLift(RIOE.FromIO[pinC, pinErr](i)) }

func gFromIOEither[A any](i ioeither.IOEither[pinErr, A]) pinRR[A] {
	return gLift(RIOE.FromIOEither[pinC](i))
}

func gFromReaderIO[A any](m readerio.ReaderIO[pinR, A]) pinRR[A] {
	return reader.MonadMap(m, RIOE.FromIO[pinC, pinErr, A])
}

func gFromReaderEither[A any](m readereither.ReaderEither[pinR, pinErr, A]) pinRR[A] {
	return reader.MonadMap(m, RIOE.FromEither[pinC, pinErr, A])
}

func gFromReaderIOEither[A any](m RIOE.ReaderIOEither[pinR, pinErr, A]) pinRR[A] {
	return reader.MonadMap(m, RIOE.FromIOEither[pinC, pinErr, A])
}

func gFromReaderOption[A any](onNone func() pinErr) func(readeroption.ReaderOption[pinR, A]) pinRR[A] {
	return func(m readeroption.ReaderOption[pinR, A]) pinRR[A] {
		return reader.MonadMap(m, RIOE.FromOption[pinC, A](onNone))
	}
}

// runBoth builds the fused and the generic version against fresh tracers and
// compares the effects in every phase and the final result, for several
// outer and inner environments. With par set the effects of the run phase
// happen concurrently, so only their multiset is compared. The IO is run
// twice to check that it can be reused.
func runBoth[A any](t *testing.T, par bool, fused, generic func(tr *pinTracer) pinRR[A]) {
	t.Helper()
	for _, r := range pinOuters {
		for _, c := range pinInners {
			tf, tg := &pinTracer{}, &pinTracer{}
			mf, mg := fused(tf), generic(tg)
			assert.Equal(t, tg.snapshot(), tf.snapshot(), "effects at build time")
			rf, rg := mf(r), mg(r)
			assert.Equal(t, tg.snapshot(), tf.snapshot(), "effects when the outer environment %q is applied", r)
			iof, iog := rf(c), rg(c)
			assert.Equal(t, tg.snapshot(), tf.snapshot(), "effects when the inner environment %q is applied", c)
			for range 2 {
				nf, ng := len(tf.snapshot()), len(tg.snapshot())
				ef, eg := iof(), iog()
				assert.Equal(t, eg, ef, "result for %q, %q", r, c)
				lf, lg := tf.snapshot()[nf:], tg.snapshot()[ng:]
				if par {
					slices.Sort(lf)
					slices.Sort(lg)
				}
				assert.Equal(t, lg, lf, "effects when the IO runs for %q, %q", r, c)
			}
		}
	}
}

var pinInputNames = []string{"right", "left"}

// runInputs runs runBoth for a Right and a Left input
func runInputs[A any](t *testing.T, par bool, fused, generic func(tr *pinTracer, in pinRR[int]) pinRR[A]) {
	t.Helper()
	for _, name := range pinInputNames {
		t.Run(name, func(t *testing.T) {
			runBoth(t, par,
				func(tr *pinTracer) pinRR[A] { return fused(tr, tr.input(name)) },
				func(tr *pinTracer) pinRR[A] { return generic(tr, tr.input(name)) })
		})
	}
}

// pinKs are Kleislis that succeed and fail
var pinKs = map[string]func(tr *pinTracer) func(int) pinRR[int]{
	"right": func(tr *pinTracer) func(int) pinRR[int] {
		return func(a int) pinRR[int] { return tr.step("k"+strconv.Itoa(a), a*2) }
	},
	"left": func(tr *pinTracer) func(int) pinRR[int] {
		return func(a int) pinRR[int] { return tr.fail("k" + strconv.Itoa(a)) }
	},
}

// pinEas map a value to a Right or a Left
var pinEas = map[string]func(int) pinE[int]{
	"right": either.Right[pinErr, int],
	"left":  func(a int) pinE[int] { return either.Left[int]("k" + strconv.Itoa(a)) },
}

func TestFusedLaws_Constructors(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		runBoth(t, false,
			func(*pinTracer) pinRR[int] { return RRIOE.Of[pinR, pinC, pinErr](3) },
			func(*pinTracer) pinRR[int] { return gOf(3) })
	})
	t.Run("Right", func(t *testing.T) {
		runBoth(t, false,
			func(*pinTracer) pinRR[int] { return RRIOE.Right[pinR, pinC, pinErr](3) },
			func(*pinTracer) pinRR[int] { return gOf(3) })
	})
	t.Run("Do", func(t *testing.T) {
		runBoth(t, false,
			func(*pinTracer) pinRR[pinAcc] { return RRIOE.Do[pinR, pinC, pinErr](pinAcc{X: 4}) },
			func(*pinTracer) pinRR[pinAcc] { return gOf(pinAcc{X: 4}) })
	})
	t.Run("Left", func(t *testing.T) {
		runBoth(t, false,
			func(*pinTracer) pinRR[int] { return RRIOE.Left[pinR, pinC, int](pinErr("e")) },
			func(*pinTracer) pinRR[int] { return gLift(RIOE.Left[pinC, int](pinErr("e"))) })
	})
	for _, name := range pinInputNames {
		ea := pinEas[name](3)
		t.Run("FromEither/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(*pinTracer) pinRR[int] { return RRIOE.FromEither[pinR, pinC](ea) },
				func(*pinTracer) pinRR[int] { return gFromEither(ea) })
		})
		t.Run("FromIOEither/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(tr *pinTracer) pinRR[int] { return RRIOE.FromIOEither[pinR, pinC](tr.ioe("x", ea)) },
				func(tr *pinTracer) pinRR[int] { return gFromIOEither(tr.ioe("x", ea)) })
		})
		t.Run("FromReaderEither/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(tr *pinTracer) pinRR[int] { return RRIOE.FromReaderEither[pinR, pinC](tr.re("x", ea)) },
				func(tr *pinTracer) pinRR[int] { return gFromReaderEither(tr.re("x", ea)) })
		})
		t.Run("FromReaderIOEither/"+name, func(t *testing.T) {
			runBoth(t, false,
				func(tr *pinTracer) pinRR[int] { return RRIOE.FromReaderIOEither[pinC](tr.rioe("x", ea)) },
				func(tr *pinTracer) pinRR[int] { return gFromReaderIOEither(tr.rioe("x", ea)) })
		})
	}
	t.Run("RightIO", func(t *testing.T) {
		runBoth(t, false,
			func(tr *pinTracer) pinRR[int] { return RRIOE.RightIO[pinR, pinC, pinErr](tr.io("x", 3)) },
			func(tr *pinTracer) pinRR[int] { return gFromIO(tr.io("x", 3)) })
	})
	t.Run("FromIO", func(t *testing.T) {
		runBoth(t, false,
			func(tr *pinTracer) pinRR[int] { return RRIOE.FromIO[pinR, pinC, pinErr](tr.io("x", 3)) },
			func(tr *pinTracer) pinRR[int] { return gFromIO(tr.io("x", 3)) })
	})
	t.Run("LeftIO", func(t *testing.T) {
		le := func(tr *pinTracer) io.IO[pinErr] {
			return func() pinErr {
				tr.add("io:x")
				return "e"
			}
		}
		runBoth(t, false,
			func(tr *pinTracer) pinRR[int] { return RRIOE.LeftIO[pinR, pinC, int](le(tr)) },
			func(tr *pinTracer) pinRR[int] { return gLift(RIOE.LeftIO[pinC, int](le(tr))) })
	})
	t.Run("RightReader", func(t *testing.T) {
		runBoth(t, false,
			func(tr *pinTracer) pinRR[int] { return RRIOE.RightReader[pinC, pinErr](tr.rd("x", 3)) },
			func(tr *pinTracer) pinRR[int] { return gFromReader(tr.rd("x", 3)) })
	})
	t.Run("FromReader", func(t *testing.T) {
		runBoth(t, false,
			func(tr *pinTracer) pinRR[int] { return RRIOE.FromReader[pinC, pinErr](tr.rd("x", 3)) },
			func(tr *pinTracer) pinRR[int] { return gFromReader(tr.rd("x", 3)) })
	})
	t.Run("LeftReader", func(t *testing.T) {
		le := func(tr *pinTracer) reader.Reader[pinR, pinErr] {
			return func(r pinR) pinErr {
				tr.add("r:x@" + r)
				return "e" + r
			}
		}
		runBoth(t, false,
			func(tr *pinTracer) pinRR[int] { return RRIOE.LeftReader[pinC, int](le(tr)) },
			func(tr *pinTracer) pinRR[int] { return reader.MonadMap(le(tr), RIOE.Left[pinC, int, pinErr]) })
	})
	t.Run("RightReaderIO", func(t *testing.T) {
		runBoth(t, false,
			func(tr *pinTracer) pinRR[int] { return RRIOE.RightReaderIO[pinC, pinErr](tr.rio("x", 3)) },
			func(tr *pinTracer) pinRR[int] { return gFromReaderIO(tr.rio("x", 3)) })
	})
	t.Run("FromReaderIO", func(t *testing.T) {
		runBoth(t, false,
			func(tr *pinTracer) pinRR[int] { return RRIOE.FromReaderIO[pinC, pinErr](tr.rio("x", 3)) },
			func(tr *pinTracer) pinRR[int] { return gFromReaderIO(tr.rio("x", 3)) })
	})
	t.Run("LeftReaderIO", func(t *testing.T) {
		le := func(tr *pinTracer) readerio.ReaderIO[pinR, pinErr] {
			return readerio.MonadMap(tr.rio("x", 3), strconv.Itoa)
		}
		runBoth(t, false,
			func(tr *pinTracer) pinRR[int] { return RRIOE.LeftReaderIO[pinC, int](le(tr)) },
			func(tr *pinTracer) pinRR[int] { return reader.MonadMap(le(tr), RIOE.LeftIO[pinC, int, pinErr]) })
	})
	t.Run("Ask", func(t *testing.T) {
		runBoth(t, false,
			func(*pinTracer) pinRR[pinR] { return RRIOE.Ask[pinR, pinC, pinErr]() },
			func(*pinTracer) pinRR[pinR] { return INTFR.Ask(gFromReader[pinR])() })
	})
	t.Run("Asks", func(t *testing.T) {
		runBoth(t, false,
			func(tr *pinTracer) pinRR[int] { return RRIOE.Asks[pinC, pinErr](tr.rd("x", 3)) },
			func(tr *pinTracer) pinRR[int] { return INTFR.Asks(gFromReader[int])(tr.rd("x", 3)) })
	})
	for _, o := range []option.Option[int]{option.Some(3), option.None[int]()} {
		t.Run("FromOption", func(t *testing.T) {
			runBoth(t, false,
				func(tr *pinTracer) pinRR[int] { return RRIOE.FromOption[pinR, pinC, int](tr.onNone)(o) },
				func(tr *pinTracer) pinRR[int] { return INTFE.FromOption(gFromEither[int], tr.onNone)(o) })
		})
	}
	for _, a := range []int{1, 3} {
		t.Run("FromPredicate", func(t *testing.T) {
			pred := func(tr *pinTracer) func(int) bool {
				return func(a int) bool {
					tr.add("pred")
					return a > 2
				}
			}
			onFalse := func(tr *pinTracer) func(int) pinErr {
				return func(a int) pinErr {
					tr.add("onFalse")
					return "small" + strconv.Itoa(a)
				}
			}
			runBoth(t, false,
				func(tr *pinTracer) pinRR[int] { return RRIOE.FromPredicate[pinR, pinC](pred(tr), onFalse(tr))(a) },
				func(tr *pinTracer) pinRR[int] {
					return INTFE.FromPredicate(gFromEither[int], pred(tr), onFalse(tr))(a)
				})
		})
	}
}

func TestFusedLaws_Functor(t *testing.T) {
	t.Run("MonadMap", func(t *testing.T) {
		runInputs(t, false,
			func(_ *pinTracer, in pinRR[int]) pinRR[string] { return RRIOE.MonadMap(in, strconv.Itoa) },
			func(_ *pinTracer, in pinRR[int]) pinRR[string] { return gMonadMap(in, strconv.Itoa) })
	})
	t.Run("Map", func(t *testing.T) {
		runInputs(t, false,
			func(_ *pinTracer, in pinRR[int]) pinRR[string] {
				return RRIOE.Map[pinR, pinC, pinErr](strconv.Itoa)(in)
			},
			func(_ *pinTracer, in pinRR[int]) pinRR[string] { return gMap(strconv.Itoa)(in) })
	})
	t.Run("MonadMapTo", func(t *testing.T) {
		runInputs(t, false,
			func(_ *pinTracer, in pinRR[int]) pinRR[string] { return RRIOE.MonadMapTo(in, "x") },
			func(_ *pinTracer, in pinRR[int]) pinRR[string] { return gMonadMap(in, F.Constant1[int]("x")) })
	})
	t.Run("MapTo", func(t *testing.T) {
		runInputs(t, false,
			func(_ *pinTracer, in pinRR[int]) pinRR[string] {
				return RRIOE.MapTo[pinR, pinC, pinErr, int]("x")(in)
			},
			func(_ *pinTracer, in pinRR[int]) pinRR[string] { return gMap(F.Constant1[int]("x"))(in) })
	})
	mapLeft := func(e pinErr) pinErr { return "mapped:" + e }
	t.Run("MonadMapLeft", func(t *testing.T) {
		runInputs(t, false,
			func(_ *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadMapLeft(in, mapLeft) },
			func(_ *pinTracer, in pinRR[int]) pinRR[int] {
				return reader.MonadMap(in, RIOE.MapLeft[pinC, int](mapLeft))
			})
	})
	t.Run("MapLeft", func(t *testing.T) {
		runInputs(t, false,
			func(_ *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MapLeft[pinR, pinC, int](mapLeft)(in) },
			func(_ *pinTracer, in pinRR[int]) pinRR[int] {
				return reader.Map[pinR](RIOE.MapLeft[pinC, int](mapLeft))(in)
			})
	})
	add := F.Curry2(func(a, b int) int { return a*1000 + b })
	t.Run("MonadFlap", func(t *testing.T) {
		runInputs(t, false,
			func(_ *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadFlap(gMonadMap(in, add), 7) },
			func(_ *pinTracer, in pinRR[int]) pinRR[int] {
				return INTF.MonadFlap(gMonadMap[pinFn, int], gMonadMap(in, add), 7)
			})
	})
	t.Run("Flap", func(t *testing.T) {
		runInputs(t, false,
			func(_ *pinTracer, in pinRR[int]) pinRR[int] {
				return RRIOE.Flap[pinR, pinC, pinErr, int](7)(gMonadMap(in, add))
			},
			func(_ *pinTracer, in pinRR[int]) pinRR[int] {
				return INTF.Flap(gMap[pinFn, int], 7)(gMonadMap(in, add))
			})
	})
}

func TestFusedLaws_Chain(t *testing.T) {
	for _, kn := range pinInputNames {
		k := pinKs[kn]
		t.Run("MonadChain/k="+kn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChain(in, k(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return gMonadChain(in, k(tr)) })
		})
		t.Run("Chain/k="+kn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.Chain(k(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return gChain(k(tr))(in) })
		})
		t.Run("MonadChainFirst/k="+kn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChainFirst(in, k(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return gMonadChainFirst(in, k(tr)) })
		})
		t.Run("ChainFirst/k="+kn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.ChainFirst(k(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return gChainFirst(k(tr))(in) })
			// the generic type class derivation via Chain and Map
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.ChainFirst(k(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTC.ChainFirst(gChain[int, int], gMap[int, int], k(tr))(in)
				})
		})
		t.Run("Flatten/k="+kn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.Flatten(gMonadMap(in, k(tr))) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return gMonadChain(gMonadMap(in, k(tr)), F.Identity[pinRR[int]])
				})
		})
	}

	t.Run("FlattenIO", func(t *testing.T) {
		mma := func(tr *pinTracer, in pinRR[int]) pinRR[io.IO[int]] {
			return gMonadMap(in, func(a int) io.IO[int] { return tr.io("k"+strconv.Itoa(a), a*2) })
		}
		runInputs(t, false,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.FlattenIO(mma(tr, in)) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFIO.MonadChainIOK(gMonadChain[io.IO[int], int], gFromIO[int], mma(tr, in), F.Identity[io.IO[int]])
			})
	})

	for _, kn := range pinInputNames {
		ea := pinEas[kn]
		t.Run("FlattenIOEither/k="+kn, func(t *testing.T) {
			mma := func(tr *pinTracer, in pinRR[int]) pinRR[ioeither.IOEither[pinErr, int]] {
				return gMonadMap(in, func(a int) ioeither.IOEither[pinErr, int] { return tr.ioe("k"+strconv.Itoa(a), ea(a)) })
			}
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.FlattenIOEither(mma(tr, in)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFIOE.MonadChainIOEitherK(gMonadChain[ioeither.IOEither[pinErr, int], int], gFromIOEither[int],
						mma(tr, in), F.Identity[ioeither.IOEither[pinErr, int]])
				})
		})

		ek := func(a int) pinE[string] { return either.MonadMap(ea(a), strconv.Itoa) }
		t.Run("ChainEitherK/k="+kn, func(t *testing.T) {
			gen := func(_ *pinTracer, in pinRR[int]) pinRR[string] {
				return INTFE.MonadChainEitherK(gMonadChain[int, string], gFromEither[string], in, ek)
			}
			runInputs(t, false, func(_ *pinTracer, in pinRR[int]) pinRR[string] { return RRIOE.MonadChainEitherK(in, ek) }, gen)
			runInputs(t, false, func(_ *pinTracer, in pinRR[int]) pinRR[string] {
				return RRIOE.ChainEitherK[pinR, pinC](ek)(in)
			}, gen)
		})
		t.Run("ChainFirstEitherK/k="+kn, func(t *testing.T) {
			gen := func(_ *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFE.MonadChainFirstEitherK(gMonadChain[int, int], gMonadMap[string, int], gFromEither[string], in, ek)
			}
			runInputs(t, false, func(_ *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChainFirstEitherK(in, ek) }, gen)
			runInputs(t, false, func(_ *pinTracer, in pinRR[int]) pinRR[int] {
				return RRIOE.ChainFirstEitherK[pinR, pinC](ek)(in)
			}, gen)
		})

		t.Run("ChainReaderEitherK/k="+kn, func(t *testing.T) {
			f := func(tr *pinTracer) func(int) readereither.ReaderEither[pinR, pinErr, int] {
				return func(a int) readereither.ReaderEither[pinR, pinErr, int] { return tr.re("k"+strconv.Itoa(a), ea(a)) }
			}
			gen := func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFR.MonadChainReaderK(gMonadChain[int, int], gFromReaderEither[int], in, f(tr))
			}
			runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChainReaderEitherK(in, f(tr)) }, gen)
			runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return RRIOE.ChainReaderEitherK[pinC](f(tr))(in)
			}, gen)
		})
		t.Run("ChainFirstReaderEitherK/k="+kn, func(t *testing.T) {
			f := func(tr *pinTracer) func(int) readereither.ReaderEither[pinR, pinErr, int] {
				return func(a int) readereither.ReaderEither[pinR, pinErr, int] { return tr.re("k"+strconv.Itoa(a), ea(a)) }
			}
			gen := func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFR.MonadChainFirstReaderK(gMonadChainFirst[int, int], gFromReaderEither[int], in, f(tr))
			}
			runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return RRIOE.MonadChainFirstReaderEitherK(in, f(tr))
			}, gen)
			runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return RRIOE.ChainFirstReaderEitherK[pinC](f(tr))(in)
			}, gen)
		})
		t.Run("ChainReaderIOEitherK/k="+kn, func(t *testing.T) {
			f := func(tr *pinTracer) func(int) RIOE.ReaderIOEither[pinR, pinErr, int] {
				return func(a int) RIOE.ReaderIOEither[pinR, pinErr, int] { return tr.rioe("k"+strconv.Itoa(a), ea(a)) }
			}
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.ChainReaderIOEitherK[pinC](f(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFR.ChainReaderK(gChain[int, int], gFromReaderIOEither[int], f(tr))(in)
				})
		})

		t.Run("ChainIOEitherK/k="+kn, func(t *testing.T) {
			f := func(tr *pinTracer) func(int) ioeither.IOEither[pinErr, int] {
				return func(a int) ioeither.IOEither[pinErr, int] { return tr.ioe("k"+strconv.Itoa(a), ea(a)) }
			}
			gen := func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFIOE.MonadChainIOEitherK(gMonadChain[int, int], gFromIOEither[int], in, f(tr))
			}
			runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChainIOEitherK(in, f(tr)) }, gen)
			runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return RRIOE.ChainIOEitherK[pinR, pinC](f(tr))(in)
			}, gen)
		})
		t.Run("ChainFirstIOEitherK/k="+kn, func(t *testing.T) {
			f := func(tr *pinTracer) func(int) ioeither.IOEither[pinErr, int] {
				return func(a int) ioeither.IOEither[pinErr, int] { return tr.ioe("k"+strconv.Itoa(a), ea(a)) }
			}
			gen := func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFIOE.MonadChainFirstIOEitherK(gMonadChain[int, int], gMonadMap[int, int], gFromIOEither[int], in, f(tr))
			}
			runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return RRIOE.MonadChainFirstIOEitherK(in, f(tr))
			}, gen)
			runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return RRIOE.ChainFirstIOEitherK[pinR, pinC](f(tr))(in)
			}, gen)
		})
	}

	rK := func(tr *pinTracer) func(int) reader.Reader[pinR, int] {
		return func(a int) reader.Reader[pinR, int] { return tr.rd("k"+strconv.Itoa(a), a*2) }
	}
	t.Run("ChainReaderK", func(t *testing.T) {
		gen := func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return INTFR.MonadChainReaderK(gMonadChain[int, int], gFromReader[int], in, rK(tr))
		}
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChainReaderK(in, rK(tr)) }, gen)
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return RRIOE.ChainReaderK[pinC, pinErr](rK(tr))(in)
		}, gen)
	})
	t.Run("ChainFirstReaderK", func(t *testing.T) {
		gen := func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return INTFR.MonadChainFirstReaderK(gMonadChainFirst[int, int], gFromReader[int], in, rK(tr))
		}
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChainFirstReaderK(in, rK(tr)) }, gen)
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return RRIOE.ChainFirstReaderK[pinC, pinErr](rK(tr))(in)
		}, gen)
	})

	rioK := func(tr *pinTracer) func(int) readerio.ReaderIO[pinR, int] {
		return func(a int) readerio.ReaderIO[pinR, int] { return tr.rio("k"+strconv.Itoa(a), a*2) }
	}
	t.Run("ChainReaderIOK", func(t *testing.T) {
		gen := func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return INTFR.MonadChainReaderK(gMonadChain[int, int], gFromReaderIO[int], in, rioK(tr))
		}
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChainReaderIOK(in, rioK(tr)) }, gen)
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return RRIOE.ChainReaderIOK[pinC, pinErr](rioK(tr))(in)
		}, gen)
	})
	t.Run("ChainFirstReaderIOK", func(t *testing.T) {
		gen := func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return INTFR.MonadChainFirstReaderK(gMonadChainFirst[int, int], gFromReaderIO[int], in, rioK(tr))
		}
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return RRIOE.MonadChainFirstReaderIOK(in, rioK(tr))
		}, gen)
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return RRIOE.ChainFirstReaderIOK[pinC, pinErr](rioK(tr))(in)
		}, gen)
	})

	for _, some := range []bool{true, false} {
		roK := func(tr *pinTracer) func(int) readeroption.ReaderOption[pinR, int] {
			return func(a int) readeroption.ReaderOption[pinR, int] { return tr.ro("k"+strconv.Itoa(a), some) }
		}
		t.Run("ChainReaderOptionK/some="+strconv.FormatBool(some), func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return RRIOE.ChainReaderOptionK[pinR, pinC, int, int](tr.onNone)(roK(tr))(in)
				},
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFR.ChainReaderK(gChain[int, int], gFromReaderOption[int](tr.onNone), roK(tr))(in)
				})
		})
		t.Run("ChainFirstReaderOptionK/some="+strconv.FormatBool(some), func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return RRIOE.ChainFirstReaderOptionK[pinR, pinC, int, int](tr.onNone)(roK(tr))(in)
				},
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFR.ChainFirstReaderK(gChainFirst[int, int], gFromReaderOption[int](tr.onNone), roK(tr))(in)
				})
		})
		t.Run("ChainOptionK/some="+strconv.FormatBool(some), func(t *testing.T) {
			oK := func(a int) option.Option[int] {
				if some {
					return option.Some(a * 2)
				}
				return option.None[int]()
			}
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return RRIOE.ChainOptionK[pinR, pinC, int, int](tr.onNone)(oK)(in)
				},
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFE.ChainOptionK[int](gMonadChain[int, int], gFromEither[int], tr.onNone)(oK)(in)
				})
		})
	}

	ioK := func(tr *pinTracer) func(int) io.IO[int] {
		return func(a int) io.IO[int] { return tr.io("k"+strconv.Itoa(a), a*2) }
	}
	t.Run("ChainIOK", func(t *testing.T) {
		gen := func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return INTFIO.MonadChainIOK(gMonadChain[int, int], gFromIO[int], in, ioK(tr))
		}
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChainIOK(in, ioK(tr)) }, gen)
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return RRIOE.ChainIOK[pinR, pinC, pinErr](ioK(tr))(in)
		}, gen)
	})
	t.Run("ChainFirstIOK", func(t *testing.T) {
		gen := func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return INTFIO.MonadChainFirstIOK(gMonadChain[int, int], gMonadMap[int, int], gFromIO[int], in, ioK(tr))
		}
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChainFirstIOK(in, ioK(tr)) }, gen)
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return RRIOE.ChainFirstIOK[pinR, pinC, pinErr](ioK(tr))(in)
		}, gen)
	})

	t.Run("TailRec", func(t *testing.T) {
		type tramp = tailrec.Trampoline[int, int]
		step := func(tr *pinTracer) func(int) pinRR[tramp] {
			return func(n int) pinRR[tramp] {
				tr.add("step" + strconv.Itoa(n))
				if n == 2 {
					return gMonadMap(tr.fail("s2"), tailrec.Land[int, int])
				}
				return gMonadMap(tr.step("s"+strconv.Itoa(n), n), func(x int) tramp {
					if n <= 0 {
						return tailrec.Land[int](x)
					}
					return tailrec.Bounce[int](n - 1)
				})
			}
		}
		// TailRec is a loop inside the IO: every step, including the first one,
		// is created and applied to both environments when the IO runs, so the
		// recursion starts from Of(a)
		var rec func(f func(int) pinRR[tramp]) func(int) pinRR[int]
		rec = func(f func(int) pinRR[tramp]) func(int) pinRR[int] {
			return func(a int) pinRR[int] {
				return gMonadChain(gOf(a), func(a int) pinRR[int] {
					return gMonadChain(f(a), func(t tramp) pinRR[int] {
						if t.Landed {
							return gOf(t.Land)
						}
						return rec(f)(t.Bounce)
					})
				})
			}
		}
		for _, n := range []int{1, 4} {
			runBoth(t, false,
				func(tr *pinTracer) pinRR[int] { return RRIOE.TailRec(step(tr))(n) },
				func(tr *pinTracer) pinRR[int] { return rec(step(tr))(n) })
		}
	})
}

func TestFusedLaws_Alt(t *testing.T) {
	for _, sn := range pinInputNames {
		second := func(tr *pinTracer) func() pinRR[int] {
			return func() pinRR[int] {
				tr.add("second")
				if sn == "right" {
					return tr.step("b", 5)
				}
				return tr.fail("b")
			}
		}
		t.Run("MonadAlt/second="+sn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadAlt(in, second(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return readert.MonadAlt(RIOE.MonadAlt[pinC, pinErr, int], in, second(tr))
				})
		})
		t.Run("Alt/second="+sn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.Alt(second(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return readert.Alt(RIOE.MonadAlt[pinC, pinErr, int], second(tr))(in)
				})
		})
	}
}

func TestFusedLaws_Left(t *testing.T) {
	lks := map[string]func(tr *pinTracer) func(pinErr) pinRR[int]{
		"right": func(tr *pinTracer) func(pinErr) pinRR[int] {
			return func(e pinErr) pinRR[int] { return tr.step("l"+e, len(e)) }
		},
		"left": func(tr *pinTracer) func(pinErr) pinRR[int] {
			return func(e pinErr) pinRR[int] { return tr.fail("l" + e) }
		},
	}
	for _, kn := range pinInputNames {
		k := lks[kn]
		t.Run("MonadChainLeft/k="+kn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChainLeft(in, k(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return gMonadChainLeft(in, k(tr)) })
		})
		t.Run("ChainLeft/k="+kn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.ChainLeft(k(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return readert.Chain[pinRR[int]](RIOE.ChainLeft[pinC, pinErr, pinErr, int], k(tr))(in)
				})
		})
		t.Run("MonadChainFirstLeft/k="+kn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.MonadChainFirstLeft(in, k(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return gMonadChainFirstLeft(in, k(tr)) })
		})
		t.Run("ChainFirstLeft/k="+kn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOE.ChainFirstLeft[int](k(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return readert.ChainFirst[pinRR[int]](RIOE.ChainFirstLeft[int, pinC, pinErr, pinErr, int], k(tr))(in)
				})
		})
	}
	ioK := func(tr *pinTracer) func(pinErr) io.IO[int] {
		return func(e pinErr) io.IO[int] { return tr.io("l"+e, len(e)) }
	}
	t.Run("ChainFirstLeftIOK", func(t *testing.T) {
		gen := func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return gMonadChainFirstLeft(in, F.Flow2(ioK(tr), gFromIO[int]))
		}
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return RRIOE.MonadChainFirstLeftIOK(in, ioK(tr))
		}, gen)
		runInputs(t, false, func(tr *pinTracer, in pinRR[int]) pinRR[int] {
			return RRIOE.ChainFirstLeftIOK[int, pinR, pinC](ioK(tr))(in)
		}, gen)
	})
}

func TestFusedLaws_Apply(t *testing.T) {
	fabs := map[string]func(tr *pinTracer) pinRR[func(int) string]{
		"right": func(tr *pinTracer) pinRR[func(int) string] {
			return gMonadMap(tr.step("f", 1), func(x int) func(int) string {
				return func(a int) string { return strconv.Itoa(x) + "/" + strconv.Itoa(a) }
			})
		},
		"left": func(tr *pinTracer) pinRR[func(int) string] {
			return gMonadMap(tr.fail("f"), F.Constant1[int](strconv.Itoa))
		},
	}
	for _, fn := range pinInputNames {
		fab := fabs[fn]
		t.Run("MonadAp/fab="+fn, func(t *testing.T) {
			runInputs(t, true,
				func(tr *pinTracer, in pinRR[int]) pinRR[string] { return RRIOE.MonadAp(fab(tr), in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[string] { return gMonadAp(fab(tr), in) })
		})
		t.Run("MonadApPar/fab="+fn, func(t *testing.T) {
			runInputs(t, true,
				func(tr *pinTracer, in pinRR[int]) pinRR[string] { return RRIOE.MonadApPar(fab(tr), in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[string] {
					return readert.MonadAp[pinRR[int], pinRR[string], pinRR[func(int) string], pinR, int](
						RIOE.MonadApPar[pinC, pinErr, int, string], fab(tr), in)
				})
		})
		t.Run("MonadApSeq/fab="+fn, func(t *testing.T) {
			runInputs(t, false,
				func(tr *pinTracer, in pinRR[int]) pinRR[string] { return RRIOE.MonadApSeq(fab(tr), in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[string] {
					return readert.MonadAp[pinRR[int], pinRR[string], pinRR[func(int) string], pinR, int](
						RIOE.MonadApSeq[pinC, pinErr, int, string], fab(tr), in)
				})
		})
		t.Run("Ap/fab="+fn, func(t *testing.T) {
			runInputs(t, true,
				func(tr *pinTracer, in pinRR[int]) pinRR[string] { return RRIOE.Ap[string](in)(fab(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[string] { return gAp[int, string](in)(fab(tr)) })
		})
	}
}

type pinAcc struct {
	X int
	Y string
}

func pinSetX(x int) func(pinAcc) pinAcc {
	return func(s pinAcc) pinAcc { s.X = x; return s }
}

func pinSetY(y string) func(pinAcc) pinAcc {
	return func(s pinAcc) pinAcc { s.Y = y; return s }
}

func pinToAcc(x int) pinAcc { return pinAcc{X: x} }

func TestFusedLaws_Bind(t *testing.T) {
	starts := map[string]func(tr *pinTracer) pinRR[pinAcc]{
		"right": func(tr *pinTracer) pinRR[pinAcc] { return gMonadMap(tr.step("0", 1), pinToAcc) },
		"left":  func(tr *pinTracer) pinRR[pinAcc] { return gMonadMap(tr.fail("0"), pinToAcc) },
	}
	ks := map[string]func(tr *pinTracer) func(pinAcc) pinRR[int]{
		"right": func(tr *pinTracer) func(pinAcc) pinRR[int] {
			return func(s pinAcc) pinRR[int] { return tr.step("k", s.X+10) }
		},
		"left": func(tr *pinTracer) func(pinAcc) pinRR[int] {
			return func(pinAcc) pinRR[int] { return tr.fail("k") }
		},
	}
	for _, sn := range pinInputNames {
		start := starts[sn]
		for _, kn := range pinInputNames {
			k := ks[kn]
			t.Run("Bind/"+sn+"/k="+kn, func(t *testing.T) {
				runBoth(t, false,
					func(tr *pinTracer) pinRR[pinAcc] { return RRIOE.Bind(pinSetX, k(tr))(start(tr)) },
					func(tr *pinTracer) pinRR[pinAcc] {
						return INTC.Bind(gChain[pinAcc, pinAcc], gMap[int, pinAcc], pinSetX, k(tr))(start(tr))
					})
			})
			t.Run("ApS/"+sn+"/fa="+kn, func(t *testing.T) {
				runBoth(t, true,
					func(tr *pinTracer) pinRR[pinAcc] { return RRIOE.ApS(pinSetX, k(tr)(pinAcc{X: 6}))(start(tr)) },
					func(tr *pinTracer) pinRR[pinAcc] {
						return INTA.ApS(gAp[int, pinAcc], gMap[pinAcc, func(int) pinAcc], pinSetX, k(tr)(pinAcc{X: 6}))(start(tr))
					})
			})
		}
		t.Run("Let/"+sn, func(t *testing.T) {
			f := func(tr *pinTracer) func(pinAcc) string {
				return func(s pinAcc) string {
					tr.add("let")
					return strconv.Itoa(s.X * 3)
				}
			}
			runBoth(t, false,
				func(tr *pinTracer) pinRR[pinAcc] { return RRIOE.Let[pinR, pinC, pinErr](pinSetY, f(tr))(start(tr)) },
				func(tr *pinTracer) pinRR[pinAcc] { return INTF.Let(gMap[pinAcc, pinAcc], pinSetY, f(tr))(start(tr)) })
		})
		t.Run("LetTo/"+sn, func(t *testing.T) {
			runBoth(t, false,
				func(tr *pinTracer) pinRR[pinAcc] { return RRIOE.LetTo[pinR, pinC, pinErr](pinSetY, "y")(start(tr)) },
				func(tr *pinTracer) pinRR[pinAcc] { return INTF.LetTo(gMap[pinAcc, pinAcc], pinSetY, "y")(start(tr)) })
		})
	}
	t.Run("BindTo", func(t *testing.T) {
		runInputs(t, false,
			func(_ *pinTracer, in pinRR[int]) pinRR[pinAcc] { return RRIOE.BindTo[pinR, pinC, pinErr](pinToAcc)(in) },
			func(_ *pinTracer, in pinRR[int]) pinRR[pinAcc] { return INTC.BindTo(gMap[int, pinAcc], pinToAcc)(in) })
	})
}

func TestFusedLaws_Traverse(t *testing.T) {
	// f is traced when it is applied; negative elements fail
	k := func(tr *pinTracer) func(int) pinRR[int] {
		return func(a int) pinRR[int] {
			tr.add("f" + strconv.Itoa(a))
			if a < 0 {
				return tr.fail("e" + strconv.Itoa(a))
			}
			return tr.step("e"+strconv.Itoa(a), a)
		}
	}
	for _, in := range [][]int{nil, {}, {1}, {1, 2, 3, 4, 5}, {1, -2, 3, -4, 5}, {-1, -2}} {
		t.Run("TraverseArray", func(t *testing.T) {
			runBoth(t, true,
				func(tr *pinTracer) pinRR[[]int] { return RRIOE.TraverseArray(k(tr))(in) },
				func(tr *pinTracer) pinRR[[]int] {
					return INTAR.Traverse[[]int](gOf[[]int], gMap[[]int, func(int) []int], gAp[int, []int], k(tr))(in)
				})
		})
	}
	t.Run("empty input yields Right(nil)", func(t *testing.T) {
		for _, in := range [][]int{nil, {}} {
			tr := &pinTracer{}
			assert.Equal(t, either.Right[pinErr]([]int(nil)), RRIOE.TraverseArray(k(tr))(in)("r")("c")())
		}
	})
	t.Run("leftmost Left wins and all elements run", func(t *testing.T) {
		tr := &pinTracer{}
		m := RRIOE.TraverseArray(k(tr))([]int{1, -2, 3, -4})
		assert.Equal(t, []string{"f1", "f-2", "f3", "f-4"}, tr.snapshot(), "f is applied when the traversal is built")
		assert.Equal(t, either.Left[[]int]("err:e-2"), m("r")("c")())
		runs := slices.DeleteFunc(tr.snapshot()[4:], func(s string) bool { return s[0] != 'i' })
		slices.Sort(runs)
		assert.Equal(t, []string{"io:e-2", "io:e-4", "io:e1", "io:e3"}, runs)
	})
}
