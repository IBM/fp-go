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

package readerioeither_test

// The operations of ReaderIOEither are fused into single closures for speed.
// These tests pin every fused implementation to the generic derivation it
// replaced (the transformers and type classes in internal/, instantiated with
// readerio), so that the two cannot drift apart: same results and the same
// effects in the same phase (building the computation, applying the
// environment, running the IO), for Right and Left inputs, succeeding and
// failing Kleisli arrows and several environments.

import (
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	BR "github.com/IBM/fp-go/v2/internal/bracket"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	ET "github.com/IBM/fp-go/v2/internal/eithert"
	FE "github.com/IBM/fp-go/v2/internal/fromeither"
	FI "github.com/IBM/fp-go/v2/internal/fromio"
	FIOE "github.com/IBM/fp-go/v2/internal/fromioeither"
	FR "github.com/IBM/fp-go/v2/internal/fromreader"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/readert"
	"github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readereither"
	"github.com/IBM/fp-go/v2/readerio"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
	"github.com/IBM/fp-go/v2/readeroption"
	"github.com/stretchr/testify/assert"
)

type (
	pinEnv         = string
	pinErr         = string
	pinE[A any]    = E.Either[pinErr, A]
	pinRIOE[A any] = RIOE.ReaderIOEither[pinEnv, pinErr, A]
	pinRIO[A any]  = readerio.ReaderIO[pinEnv, A]
)

var (
	pinEnvs   = []pinEnv{"r1", "r22"}
	pinInputs = []pinE[int]{E.Right[pinErr](1), E.Right[pinErr](101), E.Left[int]("e")}
)

// pinTracer records when a traced step is applied to the environment
// ("r:name@env") and when its IO runs ("io:name"). It is safe for concurrent
// use, the parallel operations run their IOs on several goroutines.
type pinTracer struct {
	mu  sync.Mutex
	log []string
}

func (tr *pinTracer) add(s string) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.log = append(tr.log, s)
}

func (tr *pinTracer) snapshot() []string {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return slices.Clone(tr.log)
}

// rioe is a traced ReaderIOEither; a Right value is shifted by the length of
// the environment, so that the environment is visible in the result.
func (tr *pinTracer) rioe(name string, ea pinE[int]) pinRIOE[int] {
	return func(r pinEnv) IOE.IOEither[pinErr, int] {
		tr.add("r:" + name + "@" + r)
		return func() pinE[int] {
			tr.add("io:" + name)
			return E.Map[pinErr](func(a int) int { return a + len(r) })(ea)
		}
	}
}

func (tr *pinTracer) io(name string, a int) io.IO[int] {
	return func() int {
		tr.add("io:" + name)
		return a
	}
}

func (tr *pinTracer) ioStr(name string, s string) io.IO[string] {
	return func() string {
		tr.add("io:" + name)
		return s
	}
}

func (tr *pinTracer) ioe(name string, ea pinE[int]) IOE.IOEither[pinErr, int] {
	return func() pinE[int] {
		tr.add("io:" + name)
		return ea
	}
}

func (tr *pinTracer) rio(name string, a int) pinRIO[int] {
	return func(r pinEnv) io.IO[int] {
		tr.add("r:" + name + "@" + r)
		return tr.io(name, a+len(r))
	}
}

func (tr *pinTracer) rioStr(name string) pinRIO[string] {
	return func(r pinEnv) io.IO[string] {
		tr.add("r:" + name + "@" + r)
		return tr.ioStr(name, name+"@"+r)
	}
}

func (tr *pinTracer) rd(name string) reader.Reader[pinEnv, int] {
	return func(r pinEnv) int {
		tr.add("r:" + name + "@" + r)
		return len(r)
	}
}

func (tr *pinTracer) rdStr(name string) reader.Reader[pinEnv, string] {
	return func(r pinEnv) string {
		tr.add("r:" + name + "@" + r)
		return name + "@" + r
	}
}

func (tr *pinTracer) re(name string, ea pinE[int]) readereither.ReaderEither[pinEnv, pinErr, int] {
	return func(r pinEnv) pinE[int] {
		tr.add("r:" + name + "@" + r)
		return ea
	}
}

// k is a traced Kleisli arrow, it records when it is called and fails for
// inputs > 100.
func (tr *pinTracer) k(name string) func(int) pinRIOE[int] {
	return func(a int) pinRIOE[int] {
		tr.add("call:" + name + ":" + strconv.Itoa(a))
		if a > 100 {
			return tr.rioe(name, E.Left[int](name+":"+strconv.Itoa(a)))
		}
		return tr.rioe(name, E.Right[pinErr](a*2))
	}
}

// lk is a traced Kleisli arrow on the error channel that recovers from "e"
// and fails with a new error otherwise.
func (tr *pinTracer) lk(name string) func(pinErr) pinRIOE[int] {
	return func(e pinErr) pinRIOE[int] {
		tr.add("call:" + name + ":" + e)
		if e == "e" {
			return tr.rioe(name, E.Right[pinErr](50))
		}
		return tr.rioe(name, E.Left[int](e+"?"))
	}
}

func (tr *pinTracer) onNone() pinErr {
	tr.add("onNone")
	return "none"
}

// runBoth builds the fused and the generic version against fresh tracers and
// compares the effects in every phase and the final result, for every
// environment.
func runBoth[T any](t *testing.T, fused, generic func(tr *pinTracer) func(pinEnv) func() T) {
	t.Helper()
	runPhases(t, fused, generic, false)
}

// runBothPar is runBoth for parallel operations: the effects of the IOs run
// concurrently, so their order is not compared, only the set of effects.
func runBothPar[T any](t *testing.T, fused, generic func(tr *pinTracer) func(pinEnv) func() T) {
	t.Helper()
	runPhases(t, fused, generic, true)
}

func runPhases[T any](t *testing.T, fused, generic func(tr *pinTracer) func(pinEnv) func() T, par bool) {
	t.Helper()
	for _, r := range pinEnvs {
		tf, tg := &pinTracer{}, &pinTracer{}
		mf, mg := fused(tf), generic(tg)
		assert.Equal(t, tg.snapshot(), tf.snapshot(), "effects at build time")
		iof, iog := mf(r), mg(r)
		assert.Equal(t, tg.snapshot(), tf.snapshot(), "effects when the environment %q is applied", r)
		n := len(tf.snapshot())
		g, f := iog(), iof()
		assert.Equal(t, g, f, "result in %q", r)
		lf, lg := tf.snapshot(), tg.snapshot()
		if par && len(lf) >= n && len(lg) >= n {
			slices.Sort(lf[n:])
			slices.Sort(lg[n:])
		}
		assert.Equal(t, lg, lf, "effects when the IO runs in %q", r)
	}
}

// forInputs runs a law for every input of pinInputs.
func forInputs(t *testing.T, name string, law func(t *testing.T, in pinE[int])) {
	t.Run(name, func(t *testing.T) {
		for _, in := range pinInputs {
			law(t, in)
		}
	})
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

// generic derivations: eithert instantiated with readerio

func gOf[A any](a A) pinRIOE[A] {
	return ET.Right(readerio.Of[pinEnv, pinE[A]], a)
}

func gLeft[A any](e pinErr) pinRIOE[A] {
	return ET.Left(readerio.Of[pinEnv, pinE[A]], e)
}

func gFromEither[A any](ea pinE[A]) pinRIOE[A] {
	return readerio.Of[pinEnv](ea)
}

func gFromIOEither[A any](ma IOE.IOEither[pinErr, A]) pinRIOE[A] {
	return reader.Of[pinEnv](ma)
}

func gFromIO[A any](ma io.IO[A]) pinRIOE[A] {
	return gFromIOEither(IOE.RightIO[pinErr](ma))
}

func gFromReader[A any](ma reader.Reader[pinEnv, A]) pinRIOE[A] {
	return F.Flow2(ma, IOE.Right[pinErr, A])
}

func gFromReaderIO[A any](ma pinRIO[A]) pinRIOE[A] {
	return ET.RightF(readerio.MonadMap[pinEnv, A, pinE[A]], ma)
}

func gFromReaderEither[A any](ma readereither.ReaderEither[pinEnv, pinErr, A]) pinRIOE[A] {
	return F.Flow2(ma, IOE.FromEither[pinErr, A])
}

func gMonadMap[A, B any](fa pinRIOE[A], f func(A) B) pinRIOE[B] {
	return ET.MonadMap(readerio.MonadMap[pinEnv, pinE[A], pinE[B]], fa, f)
}

func gMap[A, B any](f func(A) B) func(pinRIOE[A]) pinRIOE[B] {
	return ET.Map(readerio.Map[pinEnv, pinE[A], pinE[B]], f)
}

func gMonadChain[A, B any](fa pinRIOE[A], f func(A) pinRIOE[B]) pinRIOE[B] {
	return ET.MonadChain(readerio.MonadChain[pinEnv, pinE[A], pinE[B]], readerio.Of[pinEnv, pinE[B]], fa, f)
}

func gChain[A, B any](f func(A) pinRIOE[B]) func(pinRIOE[A]) pinRIOE[B] {
	return ET.Chain(readerio.Chain[pinEnv, pinE[A], pinE[B]], readerio.Of[pinEnv, pinE[B]], f)
}

func gMonadChainFirst[A, B any](fa pinRIOE[A], f func(A) pinRIOE[B]) pinRIOE[A] {
	return INTC.MonadChainFirst(gMonadChain[A, A], gMonadMap[B, A], fa, f)
}

func gChainFirst[A, B any](f func(A) pinRIOE[B]) func(pinRIOE[A]) pinRIOE[A] {
	return INTC.ChainFirst(gChain[A, A], gMap[B, A], f)
}

func gMonadApSeq[A, B any](fab pinRIOE[func(A) B], fa pinRIOE[A]) pinRIOE[B] {
	return ET.MonadAp(
		readerio.MonadApSeq[pinE[B], pinEnv, pinE[A]],
		readerio.MonadMap[pinEnv, pinE[func(A) B], func(pinE[A]) pinE[B]],
		fab, fa)
}

func gMonadAp[A, B any](fab pinRIOE[func(A) B], fa pinRIOE[A]) pinRIOE[B] {
	return ET.MonadAp(
		readerio.MonadAp[pinE[B], pinEnv, pinE[A]],
		readerio.MonadMap[pinEnv, pinE[func(A) B], func(pinE[A]) pinE[B]],
		fab, fa)
}

// gAp is the baseline Ap: function.Bind2nd(MonadAp, fa)
func gAp[A, B any](fa pinRIOE[A]) func(pinRIOE[func(A) B]) pinRIOE[B] {
	return func(fab pinRIOE[func(A) B]) pinRIOE[B] { return gMonadAp(fab, fa) }
}

func TestFusedLaws_Constructors(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		runBoth(t,
			func(*pinTracer) pinRIOE[int] { return RIOE.Of[pinEnv, pinErr](3) },
			func(*pinTracer) pinRIOE[int] { return gOf(3) })
		runBoth(t,
			func(*pinTracer) pinRIOE[int] { return RIOE.Right[pinEnv, pinErr](3) },
			func(*pinTracer) pinRIOE[int] { return gOf(3) })
		runBoth(t,
			func(*pinTracer) pinRIOE[pinAcc] { return RIOE.Do[pinEnv, pinErr](pinAcc{X: 4}) },
			func(*pinTracer) pinRIOE[pinAcc] { return gOf(pinAcc{X: 4}) })
	})
	t.Run("Left", func(t *testing.T) {
		runBoth(t,
			func(*pinTracer) pinRIOE[int] { return RIOE.Left[pinEnv, int](pinErr("e")) },
			func(*pinTracer) pinRIOE[int] { return gLeft[int]("e") })
		runBoth(t,
			func(*pinTracer) pinRIOE[int] { return RIOE.ThrowError[pinEnv, int](pinErr("e")) },
			func(*pinTracer) pinRIOE[int] { return gLeft[int]("e") })
	})
	forInputs(t, "FromEither", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(*pinTracer) pinRIOE[int] { return RIOE.FromEither[pinEnv](in) },
			func(*pinTracer) pinRIOE[int] { return gFromEither(in) })
	})
	forInputs(t, "FromIOEither", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.FromIOEither[pinEnv](tr.ioe("x", in)) },
			func(tr *pinTracer) pinRIOE[int] { return gFromIOEither(tr.ioe("x", in)) })
	})
	forInputs(t, "FromReaderEither", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.FromReaderEither(tr.re("x", in)) },
			func(tr *pinTracer) pinRIOE[int] { return gFromReaderEither(tr.re("x", in)) })
	})
	t.Run("FromIO", func(t *testing.T) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.FromIO[pinEnv, pinErr](tr.io("x", 3)) },
			func(tr *pinTracer) pinRIOE[int] { return gFromIO(tr.io("x", 3)) })
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.RightIO[pinEnv, pinErr](tr.io("x", 3)) },
			func(tr *pinTracer) pinRIOE[int] { return gFromIO(tr.io("x", 3)) })
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.FromLazy[pinEnv, pinErr](tr.io("x", 3)) },
			func(tr *pinTracer) pinRIOE[int] { return gFromIO(tr.io("x", 3)) })
	})
	t.Run("LeftIO", func(t *testing.T) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.LeftIO[pinEnv, int](tr.ioStr("x", "e")) },
			func(tr *pinTracer) pinRIOE[int] { return gFromIOEither(IOE.LeftIO[int](tr.ioStr("x", "e"))) })
	})
	t.Run("FromReader", func(t *testing.T) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.FromReader[pinErr](tr.rd("x")) },
			func(tr *pinTracer) pinRIOE[int] { return gFromReader(tr.rd("x")) })
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.RightReader[pinErr](tr.rd("x")) },
			func(tr *pinTracer) pinRIOE[int] { return gFromReader(tr.rd("x")) })
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.Asks[pinErr](tr.rd("x")) },
			func(tr *pinTracer) pinRIOE[int] { return FR.Asks(gFromReader[int])(tr.rd("x")) })
	})
	t.Run("LeftReader", func(t *testing.T) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.LeftReader[int](tr.rdStr("x")) },
			func(tr *pinTracer) pinRIOE[int] { return F.Flow2(tr.rdStr("x"), IOE.Left[int, pinErr]) })
	})
	t.Run("Ask", func(t *testing.T) {
		runBoth(t,
			func(*pinTracer) pinRIOE[pinEnv] { return RIOE.Ask[pinEnv, pinErr]() },
			func(*pinTracer) pinRIOE[pinEnv] { return FR.Ask(gFromReader[pinEnv])() })
	})
	t.Run("FromReaderIO", func(t *testing.T) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.FromReaderIO[pinErr](tr.rio("x", 3)) },
			func(tr *pinTracer) pinRIOE[int] { return gFromReaderIO(tr.rio("x", 3)) })
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.RightReaderIO[pinErr](tr.rio("x", 3)) },
			func(tr *pinTracer) pinRIOE[int] { return gFromReaderIO(tr.rio("x", 3)) })
	})
	t.Run("LeftReaderIO", func(t *testing.T) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.LeftReaderIO[int](tr.rioStr("x")) },
			func(tr *pinTracer) pinRIOE[int] {
				return ET.LeftF(readerio.MonadMap[pinEnv, pinErr, pinE[int]], tr.rioStr("x"))
			})
	})
	for _, o := range []O.Option[int]{O.Some(1), O.None[int]()} {
		t.Run("FromOption", func(t *testing.T) {
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] { return RIOE.FromOption[pinEnv, int](tr.onNone)(o) },
				func(tr *pinTracer) pinRIOE[int] { return FE.FromOption(readerio.Of[pinEnv, pinE[int]], tr.onNone)(o) })
		})
	}
}

func TestFusedLaws_Functor(t *testing.T) {
	forInputs(t, "MonadMap", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[string] { return RIOE.MonadMap(tr.rioe("fa", in), strconv.Itoa) },
			func(tr *pinTracer) pinRIOE[string] { return gMonadMap(tr.rioe("fa", in), strconv.Itoa) })
	})
	forInputs(t, "Map", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[string] { return RIOE.Map[pinEnv, pinErr](strconv.Itoa)(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIOE[string] { return gMap(strconv.Itoa)(tr.rioe("fa", in)) })
	})
	forInputs(t, "MapTo", func(t *testing.T, in pinE[int]) {
		gen := func(tr *pinTracer) pinRIOE[int] { return gMonadMap(tr.rioe("fa", in), F.Constant1[int](7)) }
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadMapTo(tr.rioe("fa", in), 7) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MapTo[pinEnv, pinErr, int](7)(tr.rioe("fa", in)) }, gen)
	})
	excl := func(e pinErr) pinErr { return e + "!" }
	forInputs(t, "MapLeft", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadMapLeft(tr.rioe("fa", in), excl) },
			func(tr *pinTracer) pinRIOE[int] {
				return ET.MonadMapLeft(readerio.MonadMap[pinEnv, pinE[int], pinE[int]], tr.rioe("fa", in), excl)
			})
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.MapLeft[pinEnv, int](excl)(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIOE[int] {
				return ET.MapLeft(readerio.Map[pinEnv, pinE[int], pinE[int]], excl)(tr.rioe("fa", in))
			})
	})
	forInputs(t, "BiMap", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[string] { return RIOE.MonadBiMap(tr.rioe("fa", in), excl, strconv.Itoa) },
			func(tr *pinTracer) pinRIOE[string] {
				return ET.MonadBiMap(readerio.MonadMap[pinEnv, pinE[int], pinE[string]], tr.rioe("fa", in), excl, strconv.Itoa)
			})
		runBoth(t,
			func(tr *pinTracer) pinRIOE[string] { return RIOE.BiMap[pinEnv](excl, strconv.Itoa)(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIOE[string] {
				return ET.BiMap(readerio.Map[pinEnv, pinE[int], pinE[string]], excl, strconv.Itoa)(tr.rioe("fa", in))
			})
	})
	forInputs(t, "Flap", func(t *testing.T, in pinE[int]) {
		fab := func(tr *pinTracer) pinRIOE[func(int) int] {
			return RIOE.MonadMap(tr.rioe("fab", in), F.Curry2(func(a, b int) int { return a*10 + b }))
		}
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadFlap(fab(tr), 3) },
			func(tr *pinTracer) pinRIOE[int] { return INTF.MonadFlap(gMonadMap[func(int) int, int], fab(tr), 3) })
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.Flap[pinEnv, pinErr, int](3)(fab(tr)) },
			func(tr *pinTracer) pinRIOE[int] { return INTF.Flap(gMap[func(int) int, int], 3)(fab(tr)) })
	})
	forInputs(t, "Swap", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) RIOE.ReaderIOEither[pinEnv, int, pinErr] { return RIOE.Swap(tr.rioe("fa", in)) },
			func(tr *pinTracer) RIOE.ReaderIOEither[pinEnv, int, pinErr] {
				return reader.MonadMap(tr.rioe("fa", in), IOE.Swap[pinErr, int])
			})
	})
	forInputs(t, "Delay", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.Delay[pinEnv, pinErr, int](0)(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIOE[int] { return F.Flow2(tr.rioe("fa", in), io.Delay[pinE[int]](0)) })
	})
	forInputs(t, "After", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] {
				return RIOE.After[pinEnv, pinErr, int](time.Time{})(tr.rioe("fa", in))
			},
			func(tr *pinTracer) pinRIOE[int] { return F.Flow2(tr.rioe("fa", in), io.After[pinE[int]](time.Time{})) })
	})
}

// traced Kleisli arrows into the other kinds, all fail (or return None) for
// inputs > 100

func (tr *pinTracer) ek(name string) func(int) pinE[int] {
	return func(a int) pinE[int] {
		tr.add("call:" + name + ":" + strconv.Itoa(a))
		if a > 100 {
			return E.Left[int](name + ":" + strconv.Itoa(a))
		}
		return E.Right[pinErr](a + 1)
	}
}

func (tr *pinTracer) ok(name string) func(int) O.Option[int] {
	return func(a int) O.Option[int] {
		tr.add("call:" + name + ":" + strconv.Itoa(a))
		if a > 100 {
			return O.None[int]()
		}
		return O.Some(a + 2)
	}
}

func (tr *pinTracer) iok(name string) func(int) io.IO[int] {
	return func(a int) io.IO[int] {
		tr.add("call:" + name + ":" + strconv.Itoa(a))
		return tr.io(name, a+3)
	}
}

func (tr *pinTracer) ioek(name string) func(int) IOE.IOEither[pinErr, int] {
	return func(a int) IOE.IOEither[pinErr, int] {
		tr.add("call:" + name + ":" + strconv.Itoa(a))
		if a > 100 {
			return tr.ioe(name, E.Left[int](name+":"+strconv.Itoa(a)))
		}
		return tr.ioe(name, E.Right[pinErr](a+4))
	}
}

func (tr *pinTracer) rk(name string) func(int) reader.Reader[pinEnv, int] {
	return func(a int) reader.Reader[pinEnv, int] {
		tr.add("call:" + name + ":" + strconv.Itoa(a))
		return tr.rd(name)
	}
}

func (tr *pinTracer) riok(name string) func(int) pinRIO[int] {
	return func(a int) pinRIO[int] {
		tr.add("call:" + name + ":" + strconv.Itoa(a))
		return tr.rio(name, a)
	}
}

func (tr *pinTracer) rek(name string) func(int) readereither.ReaderEither[pinEnv, pinErr, int] {
	return func(a int) readereither.ReaderEither[pinEnv, pinErr, int] {
		tr.add("call:" + name + ":" + strconv.Itoa(a))
		if a > 100 {
			return tr.re(name, E.Left[int](name+":"+strconv.Itoa(a)))
		}
		return tr.re(name, E.Right[pinErr](a+5))
	}
}

func (tr *pinTracer) rok(name string) func(int) readeroption.ReaderOption[pinEnv, int] {
	return func(a int) readeroption.ReaderOption[pinEnv, int] {
		tr.add("call:" + name + ":" + strconv.Itoa(a))
		return func(r pinEnv) O.Option[int] {
			tr.add("r:" + name + "@" + r)
			if a > 100 {
				return O.None[int]()
			}
			return O.Some(a + len(r))
		}
	}
}

func (tr *pinTracer) liok(name string) func(pinErr) io.IO[int] {
	return func(e pinErr) io.IO[int] {
		tr.add("call:" + name + ":" + e)
		return tr.io(name, len(e))
	}
}

// fromReaderOption is the baseline FromReaderOption
func fromReaderOption(onNone func() pinErr) func(readeroption.ReaderOption[pinEnv, int]) pinRIOE[int] {
	return func(ro readeroption.ReaderOption[pinEnv, int]) pinRIOE[int] {
		return F.Flow2(ro, IOE.FromOption[int](onNone))
	}
}

func TestFusedLaws_Chain(t *testing.T) {
	forInputs(t, "Chain", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChain(tr.rioe("fa", in), tr.k("k")) },
			func(tr *pinTracer) pinRIOE[int] { return gMonadChain(tr.rioe("fa", in), tr.k("k")) })
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.Chain(tr.k("k"))(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIOE[int] { return gChain(tr.k("k"))(tr.rioe("fa", in)) })
	})
	forInputs(t, "ChainFirst", func(t *testing.T, in pinE[int]) {
		gen := func(tr *pinTracer) pinRIOE[int] { return gMonadChainFirst(tr.rioe("fa", in), tr.k("k")) }
		genC := func(tr *pinTracer) pinRIOE[int] { return gChainFirst(tr.k("k"))(tr.rioe("fa", in)) }
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainFirst(tr.rioe("fa", in), tr.k("k")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadTap(tr.rioe("fa", in), tr.k("k")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.ChainFirst(tr.k("k"))(tr.rioe("fa", in)) }, genC)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.Tap(tr.k("k"))(tr.rioe("fa", in)) }, genC)
	})
	forInputs(t, "Flatten", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.Flatten(RIOE.MonadMap(tr.rioe("fa", in), tr.k("k"))) },
			func(tr *pinTracer) pinRIOE[int] {
				return gMonadChain(RIOE.MonadMap(tr.rioe("fa", in), tr.k("k")), F.Identity[pinRIOE[int]])
			})
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.FlattenIO(RIOE.MonadMap(tr.rioe("fa", in), tr.iok("k"))) },
			func(tr *pinTracer) pinRIOE[int] {
				return FI.MonadChainIOK(gMonadChain[io.IO[int], int], gFromIO[int],
					RIOE.MonadMap(tr.rioe("fa", in), tr.iok("k")), F.Identity[io.IO[int]])
			})
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] {
				return RIOE.FlattenIOEither(RIOE.MonadMap(tr.rioe("fa", in), tr.ioek("k")))
			},
			func(tr *pinTracer) pinRIOE[int] {
				return FIOE.MonadChainIOEitherK(gMonadChain[IOE.IOEither[pinErr, int], int], gFromIOEither[int],
					RIOE.MonadMap(tr.rioe("fa", in), tr.ioek("k")), F.Identity[IOE.IOEither[pinErr, int]])
			})
	})
	for _, v := range []int{1, 101} {
		forInputs(t, "ChainEitherK", func(t *testing.T, in pinE[int]) {
			in = E.Map[pinErr](func(a int) int { return a + v - 1 })(in)
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainEitherK(tr.rioe("fa", in), tr.ek("k")) },
				func(tr *pinTracer) pinRIOE[int] {
					return FE.MonadChainEitherK(gMonadChain[int, int], gFromEither[int], tr.rioe("fa", in), tr.ek("k"))
				})
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] { return RIOE.ChainEitherK[pinEnv](tr.ek("k"))(tr.rioe("fa", in)) },
				func(tr *pinTracer) pinRIOE[int] {
					return FE.ChainEitherK(gChain[int, int], gFromEither[int], tr.ek("k"))(tr.rioe("fa", in))
				})
		})
	}
	forInputs(t, "ChainFirstEitherK", func(t *testing.T, in pinE[int]) {
		gen := func(tr *pinTracer) pinRIOE[int] {
			return FE.MonadChainFirstEitherK(gMonadChain[int, int], gMonadMap[int, int], gFromEither[int], tr.rioe("fa", in), tr.ek("k"))
		}
		genC := func(tr *pinTracer) pinRIOE[int] {
			return FE.ChainFirstEitherK(gChain[int, int], gMap[int, int], gFromEither[int], tr.ek("k"))(tr.rioe("fa", in))
		}
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainFirstEitherK(tr.rioe("fa", in), tr.ek("k")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadTapEitherK(tr.rioe("fa", in), tr.ek("k")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.ChainFirstEitherK[pinEnv](tr.ek("k"))(tr.rioe("fa", in)) }, genC)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.TapEitherK[pinEnv](tr.ek("k"))(tr.rioe("fa", in)) }, genC)
	})
	forInputs(t, "ChainOptionK", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] {
				return RIOE.ChainOptionK[pinEnv, int, int](tr.onNone)(tr.ok("k"))(tr.rioe("fa", in))
			},
			func(tr *pinTracer) pinRIOE[int] {
				return FE.ChainOptionK(gMonadChain[int, int], gFromEither[int], tr.onNone)(tr.ok("k"))(tr.rioe("fa", in))
			})
	})
	forInputs(t, "ChainIOK", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainIOK(tr.rioe("fa", in), tr.iok("k")) },
			func(tr *pinTracer) pinRIOE[int] {
				return FI.MonadChainIOK(gMonadChain[int, int], gFromIO[int], tr.rioe("fa", in), tr.iok("k"))
			})
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.ChainIOK[pinEnv, pinErr](tr.iok("k"))(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIOE[int] {
				return FI.ChainIOK(gChain[int, int], gFromIO[int], tr.iok("k"))(tr.rioe("fa", in))
			})
	})
	forInputs(t, "ChainFirstIOK", func(t *testing.T, in pinE[int]) {
		gen := func(tr *pinTracer) pinRIOE[int] {
			return FI.MonadChainFirstIOK(gMonadChain[int, int], gMonadMap[int, int], gFromIO[int], tr.rioe("fa", in), tr.iok("k"))
		}
		genC := func(tr *pinTracer) pinRIOE[int] {
			return FI.ChainFirstIOK(gChain[int, int], gMap[int, int], gFromIO[int], tr.iok("k"))(tr.rioe("fa", in))
		}
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainFirstIOK(tr.rioe("fa", in), tr.iok("k")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadTapIOK(tr.rioe("fa", in), tr.iok("k")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] {
			return RIOE.ChainFirstIOK[pinEnv, pinErr](tr.iok("k"))(tr.rioe("fa", in))
		}, genC)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.TapIOK[pinEnv, pinErr](tr.iok("k"))(tr.rioe("fa", in)) }, genC)
	})
	for _, v := range []int{1, 101} {
		forInputs(t, "ChainIOEitherK", func(t *testing.T, in pinE[int]) {
			in = E.Map[pinErr](func(a int) int { return a + v - 1 })(in)
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainIOEitherK(tr.rioe("fa", in), tr.ioek("k")) },
				func(tr *pinTracer) pinRIOE[int] {
					return FIOE.MonadChainIOEitherK(gMonadChain[int, int], gFromIOEither[int], tr.rioe("fa", in), tr.ioek("k"))
				})
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] { return RIOE.ChainIOEitherK[pinEnv](tr.ioek("k"))(tr.rioe("fa", in)) },
				func(tr *pinTracer) pinRIOE[int] {
					return FIOE.ChainIOEitherK(gChain[int, int], gFromIOEither[int], tr.ioek("k"))(tr.rioe("fa", in))
				})
		})
	}
	forInputs(t, "ChainFirstIOEitherK", func(t *testing.T, in pinE[int]) {
		gen := func(tr *pinTracer) pinRIOE[int] {
			return FIOE.MonadChainFirstIOEitherK(gMonadChain[int, int], gMonadMap[int, int], gFromIOEither[int], tr.rioe("fa", in), tr.ioek("k"))
		}
		genC := func(tr *pinTracer) pinRIOE[int] {
			return FIOE.ChainFirstIOEitherK(gChain[int, int], gMap[int, int], gFromIOEither[int], tr.ioek("k"))(tr.rioe("fa", in))
		}
		runBoth(t, func(tr *pinTracer) pinRIOE[int] {
			return RIOE.MonadChainFirstIOEitherK(tr.rioe("fa", in), tr.ioek("k"))
		}, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadTapIOEitherK(tr.rioe("fa", in), tr.ioek("k")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] {
			return RIOE.ChainFirstIOEitherK[pinEnv](tr.ioek("k"))(tr.rioe("fa", in))
		}, genC)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.TapIOEitherK[pinEnv](tr.ioek("k"))(tr.rioe("fa", in)) }, genC)
	})
	forInputs(t, "ChainReaderK", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainReaderK(tr.rioe("fa", in), tr.rk("k")) },
			func(tr *pinTracer) pinRIOE[int] {
				return FR.MonadChainReaderK(gMonadChain[int, int], gFromReader[int], tr.rioe("fa", in), tr.rk("k"))
			})
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.ChainReaderK[pinErr](tr.rk("k"))(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIOE[int] {
				return FR.ChainReaderK(gChain[int, int], gFromReader[int], tr.rk("k"))(tr.rioe("fa", in))
			})
		gen := func(tr *pinTracer) pinRIOE[int] {
			return FR.MonadChainFirstReaderK(gMonadChainFirst[int, int], gFromReader[int], tr.rioe("fa", in), tr.rk("k"))
		}
		genC := func(tr *pinTracer) pinRIOE[int] {
			return FR.ChainFirstReaderK(gChainFirst[int, int], gFromReader[int], tr.rk("k"))(tr.rioe("fa", in))
		}
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainFirstReaderK(tr.rioe("fa", in), tr.rk("k")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadTapReaderK(tr.rioe("fa", in), tr.rk("k")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.ChainFirstReaderK[pinErr](tr.rk("k"))(tr.rioe("fa", in)) }, genC)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.TapReaderK[pinErr](tr.rk("k"))(tr.rioe("fa", in)) }, genC)
	})
	forInputs(t, "ChainReaderIOK", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainReaderIOK(tr.rioe("fa", in), tr.riok("k")) },
			func(tr *pinTracer) pinRIOE[int] {
				return FR.MonadChainReaderK(gMonadChain[int, int], gFromReaderIO[int], tr.rioe("fa", in), tr.riok("k"))
			})
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.ChainReaderIOK[pinErr](tr.riok("k"))(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIOE[int] {
				return FR.ChainReaderK(gChain[int, int], gFromReaderIO[int], tr.riok("k"))(tr.rioe("fa", in))
			})
		gen := func(tr *pinTracer) pinRIOE[int] {
			return FR.MonadChainFirstReaderK(gMonadChainFirst[int, int], gFromReaderIO[int], tr.rioe("fa", in), tr.riok("k"))
		}
		genC := func(tr *pinTracer) pinRIOE[int] {
			return FR.ChainFirstReaderK(gChainFirst[int, int], gFromReaderIO[int], tr.riok("k"))(tr.rioe("fa", in))
		}
		runBoth(t, func(tr *pinTracer) pinRIOE[int] {
			return RIOE.MonadChainFirstReaderIOK(tr.rioe("fa", in), tr.riok("k"))
		}, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadTapReaderIOK(tr.rioe("fa", in), tr.riok("k")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] {
			return RIOE.ChainFirstReaderIOK[pinErr](tr.riok("k"))(tr.rioe("fa", in))
		}, genC)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.TapReaderIOK[pinErr](tr.riok("k"))(tr.rioe("fa", in)) }, genC)
	})
	for _, v := range []int{1, 101} {
		forInputs(t, "ChainReaderEitherK", func(t *testing.T, in pinE[int]) {
			in = E.Map[pinErr](func(a int) int { return a + v - 1 })(in)
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainReaderEitherK(tr.rioe("fa", in), tr.rek("k")) },
				func(tr *pinTracer) pinRIOE[int] {
					return FR.MonadChainReaderK(gMonadChain[int, int], gFromReaderEither[int], tr.rioe("fa", in), tr.rek("k"))
				})
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] {
					return RIOE.ChainReaderEitherK[pinErr](tr.rek("k"))(tr.rioe("fa", in))
				},
				func(tr *pinTracer) pinRIOE[int] {
					return FR.ChainReaderK(gChain[int, int], gFromReaderEither[int], tr.rek("k"))(tr.rioe("fa", in))
				})
			gen := func(tr *pinTracer) pinRIOE[int] {
				return FR.MonadChainFirstReaderK(gMonadChainFirst[int, int], gFromReaderEither[int], tr.rioe("fa", in), tr.rek("k"))
			}
			genC := func(tr *pinTracer) pinRIOE[int] {
				return FR.ChainFirstReaderK(gChainFirst[int, int], gFromReaderEither[int], tr.rek("k"))(tr.rioe("fa", in))
			}
			runBoth(t, func(tr *pinTracer) pinRIOE[int] {
				return RIOE.MonadChainFirstReaderEitherK(tr.rioe("fa", in), tr.rek("k"))
			}, gen)
			runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadTapReaderEitherK(tr.rioe("fa", in), tr.rek("k")) }, gen)
			runBoth(t, func(tr *pinTracer) pinRIOE[int] {
				return RIOE.ChainFirstReaderEitherK[pinErr](tr.rek("k"))(tr.rioe("fa", in))
			}, genC)
			runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.TapReaderEitherK[pinErr](tr.rek("k"))(tr.rioe("fa", in)) }, genC)
		})
	}
	for _, v := range []int{1, 101} {
		forInputs(t, "ChainReaderOptionK", func(t *testing.T, in pinE[int]) {
			in = E.Map[pinErr](func(a int) int { return a + v - 1 })(in)
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] {
					return RIOE.ChainReaderOptionK[pinEnv, int, int](tr.onNone)(tr.rok("k"))(tr.rioe("fa", in))
				},
				func(tr *pinTracer) pinRIOE[int] {
					return FR.ChainReaderK(gChain[int, int], fromReaderOption(tr.onNone), tr.rok("k"))(tr.rioe("fa", in))
				})
			genC := func(tr *pinTracer) pinRIOE[int] {
				return FR.ChainFirstReaderK(gChainFirst[int, int], fromReaderOption(tr.onNone), tr.rok("k"))(tr.rioe("fa", in))
			}
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] {
					return RIOE.ChainFirstReaderOptionK[pinEnv, int, int](tr.onNone)(tr.rok("k"))(tr.rioe("fa", in))
				}, genC)
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] {
					return RIOE.TapReaderOptionK[pinEnv, int, int](tr.onNone)(tr.rok("k"))(tr.rioe("fa", in))
				}, genC)
		})
	}
}

func TestFusedLaws_Left(t *testing.T) {
	inputs := append(slices.Clone(pinInputs), E.Left[int]("x"))
	forAll := func(t *testing.T, name string, law func(t *testing.T, in pinE[int])) {
		t.Run(name, func(t *testing.T) {
			for _, in := range inputs {
				law(t, in)
			}
		})
	}
	forAll(t, "ChainLeft", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainLeft(tr.rioe("fa", in), tr.lk("lk")) },
			func(tr *pinTracer) pinRIOE[int] {
				return readert.MonadChain[pinRIOE[int], pinRIOE[int]](IOE.MonadChainLeft[pinErr, pinErr, int], tr.rioe("fa", in), tr.lk("lk"))
			})
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.ChainLeft(tr.lk("lk"))(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIOE[int] {
				return readert.Chain[pinRIOE[int], pinRIOE[int]](IOE.ChainLeft[pinErr, pinErr, int], tr.lk("lk"))(tr.rioe("fa", in))
			})
	})
	forAll(t, "OrElse", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.OrElse(tr.lk("lk"))(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIOE[int] {
				return ET.MatchE(readerio.MonadChain[pinEnv, pinE[int], pinE[int]], tr.lk("lk"), gOf[int])(tr.rioe("fa", in))
			})
	})
	forAll(t, "ChainFirstLeft", func(t *testing.T, in pinE[int]) {
		gen := func(tr *pinTracer) pinRIOE[int] {
			return ET.MonadChainFirstLeft(
				readerio.MonadChain[pinEnv, pinE[int], pinE[int]],
				readerio.MonadMap[pinEnv, pinE[int], pinE[int]],
				readerio.Of[pinEnv, pinE[int]],
				tr.rioe("fa", in), tr.lk("lk"))
		}
		genC := func(tr *pinTracer) pinRIOE[int] {
			return ET.ChainFirstLeft(
				readerio.Chain[pinEnv, pinE[int], pinE[int]],
				readerio.Map[pinEnv, pinE[int], pinE[int]],
				readerio.Of[pinEnv, pinE[int]],
				tr.lk("lk"))(tr.rioe("fa", in))
		}
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadChainFirstLeft(tr.rioe("fa", in), tr.lk("lk")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadTapLeft(tr.rioe("fa", in), tr.lk("lk")) }, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.ChainFirstLeft[int](tr.lk("lk"))(tr.rioe("fa", in)) }, genC)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.TapLeft[int](tr.lk("lk"))(tr.rioe("fa", in)) }, genC)
	})
	forAll(t, "ChainFirstLeftIOK", func(t *testing.T, in pinE[int]) {
		gen := func(tr *pinTracer) pinRIOE[int] {
			return ET.ChainFirstLeft(
				readerio.Chain[pinEnv, pinE[int], pinE[int]],
				readerio.Map[pinEnv, pinE[int], pinE[int]],
				readerio.Of[pinEnv, pinE[int]],
				F.Flow2(tr.liok("lk"), gFromIO[int]))(tr.rioe("fa", in))
		}
		runBoth(t, func(tr *pinTracer) pinRIOE[int] {
			return RIOE.ChainFirstLeftIOK[int, pinEnv](tr.liok("lk"))(tr.rioe("fa", in))
		}, gen)
		runBoth(t, func(tr *pinTracer) pinRIOE[int] {
			return RIOE.TapLeftIOK[int, pinEnv](tr.liok("lk"))(tr.rioe("fa", in))
		}, gen)
	})
	forAll(t, "Fold", func(t *testing.T, in pinE[int]) {
		onLeft := func(tr *pinTracer) func(pinErr) pinRIO[string] {
			return func(e pinErr) pinRIO[string] {
				tr.add("call:onLeft:" + e)
				return tr.rioStr("l" + e)
			}
		}
		onRight := func(tr *pinTracer) func(int) pinRIO[string] {
			return func(a int) pinRIO[string] {
				tr.add("call:onRight:" + strconv.Itoa(a))
				return tr.rioStr("r" + strconv.Itoa(a))
			}
		}
		runBoth(t,
			func(tr *pinTracer) pinRIO[string] { return RIOE.MonadFold(tr.rioe("fa", in), onLeft(tr), onRight(tr)) },
			func(tr *pinTracer) pinRIO[string] {
				return ET.FoldE(readerio.MonadChain[pinEnv, pinE[int], string], tr.rioe("fa", in), onLeft(tr), onRight(tr))
			})
		runBoth(t,
			func(tr *pinTracer) pinRIO[string] { return RIOE.Fold(onLeft(tr), onRight(tr))(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIO[string] {
				return ET.MatchE(readerio.MonadChain[pinEnv, pinE[int], string], onLeft(tr), onRight(tr))(tr.rioe("fa", in))
			})
	})
	forAll(t, "GetOrElse", func(t *testing.T, in pinE[int]) {
		onLeft := func(tr *pinTracer) func(pinErr) pinRIO[int] {
			return func(e pinErr) pinRIO[int] {
				tr.add("call:onLeft:" + e)
				return tr.rio("l"+e, 9)
			}
		}
		runBoth(t,
			func(tr *pinTracer) pinRIO[int] { return RIOE.GetOrElse(onLeft(tr))(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIO[int] {
				return ET.GetOrElse(readerio.MonadChain[pinEnv, pinE[int], int], readerio.Of[pinEnv, int], onLeft(tr))(tr.rioe("fa", in))
			})
	})
	forAll(t, "OrLeft", func(t *testing.T, in pinE[int]) {
		onLeft := func(tr *pinTracer) func(pinErr) pinRIO[pinErr] {
			return func(e pinErr) pinRIO[pinErr] {
				tr.add("call:onLeft:" + e)
				return tr.rioStr("l" + e)
			}
		}
		runBoth(t,
			func(tr *pinTracer) pinRIOE[int] { return RIOE.OrLeft[int](onLeft(tr))(tr.rioe("fa", in)) },
			func(tr *pinTracer) pinRIOE[int] {
				return ET.OrLeft(
					readerio.MonadChain[pinEnv, pinE[int], pinE[int]],
					readerio.MonadMap[pinEnv, pinErr, pinE[int]],
					readerio.Of[pinEnv, pinE[int]],
					onLeft(tr))(tr.rioe("fa", in))
			})
	})
	for _, snd := range pinInputs {
		forAll(t, "Alt", func(t *testing.T, in pinE[int]) {
			second := func(tr *pinTracer) func() pinRIOE[int] {
				return func() pinRIOE[int] {
					tr.add("call:second")
					return tr.rioe("snd", snd)
				}
			}
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadAlt(tr.rioe("fa", in), second(tr)) },
				func(tr *pinTracer) pinRIOE[int] {
					return ET.MonadAlt(readerio.Of[pinEnv, pinE[int]], readerio.MonadChain[pinEnv, pinE[int], pinE[int]], tr.rioe("fa", in), second(tr))
				})
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] { return RIOE.Alt(second(tr))(tr.rioe("fa", in)) },
				func(tr *pinTracer) pinRIOE[int] {
					return ET.Alt(readerio.Of[pinEnv, pinE[int]], readerio.Chain[pinEnv, pinE[int], pinE[int]], second(tr))(tr.rioe("fa", in))
				})
		})
	}
}

func add10(a, b int) int { return a*10 + b }

func TestFusedLaws_Apply(t *testing.T) {
	fab := func(tr *pinTracer, in pinE[int]) pinRIOE[func(int) int] {
		return RIOE.MonadMap(tr.rioe("fab", in), F.Curry2(add10))
	}
	t.Run("MonadApSeq", func(t *testing.T) {
		for _, p0 := range pinInputs {
			for _, p1 := range pinInputs {
				runBoth(t,
					func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadApSeq(fab(tr, p0), tr.rioe("fa", p1)) },
					func(tr *pinTracer) pinRIOE[int] { return gMonadApSeq(fab(tr, p0), tr.rioe("fa", p1)) })
			}
		}
	})
	t.Run("MonadAp", func(t *testing.T) {
		for _, p0 := range pinInputs {
			for _, p1 := range pinInputs {
				gen := func(tr *pinTracer) pinRIOE[int] { return gMonadAp(fab(tr, p0), tr.rioe("fa", p1)) }
				runBothPar(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadAp(fab(tr, p0), tr.rioe("fa", p1)) }, gen)
				runBothPar(t, func(tr *pinTracer) pinRIOE[int] { return RIOE.MonadApPar(fab(tr, p0), tr.rioe("fa", p1)) }, gen)
			}
		}
	})
	t.Run("Ap", func(t *testing.T) {
		for _, p0 := range pinInputs {
			for _, p1 := range pinInputs {
				runBothPar(t,
					func(tr *pinTracer) pinRIOE[int] { return RIOE.Ap[int](tr.rioe("fa", p1))(fab(tr, p0)) },
					func(tr *pinTracer) pinRIOE[int] { return gAp[int, int](tr.rioe("fa", p1))(fab(tr, p0)) })
			}
		}
	})
}

func TestFusedLaws_Bind(t *testing.T) {
	start := func(tr *pinTracer, in pinE[int]) pinRIOE[pinAcc] {
		return RIOE.MonadMap(tr.rioe("s", in), pinToAcc)
	}
	bk := func(tr *pinTracer) func(pinAcc) pinRIOE[int] {
		return func(s pinAcc) pinRIOE[int] { return tr.k("k")(s.X) }
	}
	forInputs(t, "Bind", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[pinAcc] { return RIOE.Bind(pinSetX, bk(tr))(start(tr, in)) },
			func(tr *pinTracer) pinRIOE[pinAcc] {
				return INTC.Bind(gChain[pinAcc, pinAcc], gMap[int, pinAcc], pinSetX, bk(tr))(start(tr, in))
			})
	})
	forInputs(t, "Let", func(t *testing.T, in pinE[int]) {
		lf := func(tr *pinTracer) func(pinAcc) string {
			return func(s pinAcc) string {
				tr.add("call:let:" + strconv.Itoa(s.X))
				return strconv.Itoa(s.X)
			}
		}
		runBoth(t,
			func(tr *pinTracer) pinRIOE[pinAcc] { return RIOE.Let[pinEnv, pinErr](pinSetY, lf(tr))(start(tr, in)) },
			func(tr *pinTracer) pinRIOE[pinAcc] {
				return INTF.Let(gMap[pinAcc, pinAcc], pinSetY, lf(tr))(start(tr, in))
			})
	})
	forInputs(t, "LetTo", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[pinAcc] { return RIOE.LetTo[pinEnv, pinErr](pinSetY, "y")(start(tr, in)) },
			func(tr *pinTracer) pinRIOE[pinAcc] {
				return INTF.LetTo(gMap[pinAcc, pinAcc], pinSetY, "y")(start(tr, in))
			})
	})
	forInputs(t, "BindTo", func(t *testing.T, in pinE[int]) {
		runBoth(t,
			func(tr *pinTracer) pinRIOE[pinAcc] { return RIOE.BindTo[pinEnv, pinErr](pinToAcc)(tr.rioe("s", in)) },
			func(tr *pinTracer) pinRIOE[pinAcc] { return INTC.BindTo(gMap[int, pinAcc], pinToAcc)(tr.rioe("s", in)) })
	})
	t.Run("ApS", func(t *testing.T) {
		for _, p0 := range pinInputs {
			for _, p1 := range pinInputs {
				runBothPar(t,
					func(tr *pinTracer) pinRIOE[pinAcc] { return RIOE.ApS(pinSetX, tr.rioe("fa", p1))(start(tr, p0)) },
					func(tr *pinTracer) pinRIOE[pinAcc] {
						return INTA.ApS(gAp[int, pinAcc], gMap[pinAcc, func(int) pinAcc], pinSetX, tr.rioe("fa", p1))(start(tr, p0))
					})
			}
		}
	})
}

func TestFusedLaws_Bracket(t *testing.T) {
	release := func(tr *pinTracer, fail bool) func(int, pinE[int]) pinRIOE[int] {
		return func(a int, eb pinE[int]) pinRIOE[int] {
			tr.add("call:release:" + strconv.Itoa(a) + ":" + strconv.FormatBool(E.IsLeft(eb)))
			if fail {
				return tr.rioe("rel", E.Left[int]("rel"))
			}
			return tr.rioe("rel", E.Right[pinErr](0))
		}
	}
	for _, fail := range []bool{false, true} {
		forInputs(t, "Bracket", func(t *testing.T, in pinE[int]) {
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] {
					return RIOE.Bracket(tr.rioe("acq", in), tr.k("use"), release(tr, fail))
				},
				func(tr *pinTracer) pinRIOE[int] {
					return BR.MonadBracket[pinRIOE[int], pinRIOE[int], pinRIOE[int], pinE[int], int, int, int](
						readerio.Of[pinEnv, pinE[int]],
						gMonadChain[int, int],
						readerio.MonadChain[pinEnv, pinE[int], pinE[int]],
						gMonadChain[int, int],
						tr.rioe("acq", in), tr.k("use"), release(tr, fail))
				})
		})
	}
}

func TestFusedLaws_WithResource(t *testing.T) {
	onRelease := func(tr *pinTracer, fail bool) func(int) pinRIOE[int] {
		return func(a int) pinRIOE[int] {
			tr.add("call:release:" + strconv.Itoa(a))
			if fail {
				return tr.rioe("rel", E.Left[int]("rel"))
			}
			return tr.rioe("rel", E.Right[pinErr](0))
		}
	}
	// the baseline WithResource dispatched to ioeither.WithResource
	baseline := func(onCreate pinRIOE[int], onRelease func(int) pinRIOE[int]) func(func(int) pinRIOE[int]) pinRIOE[int] {
		return func(f func(int) pinRIOE[int]) pinRIOE[int] {
			return func(l pinEnv) IOE.IOEither[pinErr, int] {
				return IOE.WithResource[int](
					onCreate(l),
					func(r int) IOE.IOEither[pinErr, int] { return onRelease(r)(l) },
				)(func(r int) IOE.IOEither[pinErr, int] { return f(r)(l) })
			}
		}
	}
	for _, fail := range []bool{false, true} {
		forInputs(t, "WithResource", func(t *testing.T, in pinE[int]) {
			runBoth(t,
				func(tr *pinTracer) pinRIOE[int] {
					return RIOE.WithResource[int](tr.rioe("acq", in), onRelease(tr, fail))(tr.k("use"))
				},
				func(tr *pinTracer) pinRIOE[int] {
					return baseline(tr.rioe("acq", in), onRelease(tr, fail))(tr.k("use"))
				})
		})
	}
}

func TestFusedLaws_Traverse(t *testing.T) {
	inputs := [][]int{nil, {}, {1}, {1, 2, 3}, {1, 101, 3, 103, 5}}
	elems := func(tr *pinTracer, as []int) []pinRIOE[int] {
		if as == nil {
			return nil
		}
		ms := make([]pinRIOE[int], len(as))
		for i, a := range as {
			name := "m" + strconv.Itoa(i)
			if a > 100 {
				ms[i] = tr.rioe(name, E.Left[int](name))
			} else {
				ms[i] = tr.rioe(name, E.Right[pinErr](a))
			}
		}
		return ms
	}
	ik := func(tr *pinTracer) func(int, int) pinRIOE[int] {
		return func(i, a int) pinRIOE[int] { return tr.k("k" + strconv.Itoa(i))(a + i) }
	}
	for _, as := range inputs {
		t.Run("TraverseArray", func(t *testing.T) {
			runBothPar(t,
				func(tr *pinTracer) pinRIOE[[]int] { return RIOE.TraverseArray(tr.k("k"))(as) },
				func(tr *pinTracer) pinRIOE[[]int] {
					return INTAR.Traverse[[]int, []int](gOf[[]int], gMap[[]int, func(int) []int], gAp[int, []int], tr.k("k"))(as)
				})
		})
		t.Run("TraverseArrayWithIndex", func(t *testing.T) {
			runBothPar(t,
				func(tr *pinTracer) pinRIOE[[]int] { return RIOE.TraverseArrayWithIndex(ik(tr))(as) },
				func(tr *pinTracer) pinRIOE[[]int] {
					return INTAR.TraverseWithIndex[[]int, []int](gOf[[]int], gMap[[]int, func(int) []int], gAp[int, []int], ik(tr))(as)
				})
		})
		t.Run("SequenceArray", func(t *testing.T) {
			runBothPar(t,
				func(tr *pinTracer) pinRIOE[[]int] { return RIOE.SequenceArray(elems(tr, as)) },
				func(tr *pinTracer) pinRIOE[[]int] {
					return INTAR.Traverse[[]pinRIOE[int], []int](gOf[[]int], gMap[[]int, func(int) []int], gAp[int, []int], F.Identity[pinRIOE[int]])(elems(tr, as))
				})
		})
	}
	t.Run("Empty", func(t *testing.T) {
		tr := &pinTracer{}
		assert.Equal(t, E.Right[pinErr]([]int(nil)), RIOE.TraverseArray(tr.k("k"))([]int{})("r1")())
		assert.Equal(t, E.Right[pinErr]([]int(nil)), RIOE.SequenceArray([]pinRIOE[int]{})("r1")())
	})
	t.Run("SequenceArraySnapshot", func(t *testing.T) {
		ms := []pinRIOE[int]{RIOE.Of[pinEnv, pinErr](1), RIOE.Of[pinEnv, pinErr](2)}
		seq := RIOE.SequenceArray(ms)
		ms[0] = RIOE.Of[pinEnv, pinErr](9)
		assert.Equal(t, E.Right[pinErr]([]int{1, 2}), seq("r1")())
	})
}
