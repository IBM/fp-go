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

package stateio_test

// The operations of StateIO are fused into single closures for speed. These
// tests pin every fused implementation to the generic StateT derivation in
// internal/statet (and the type classes in internal/) instantiated with the
// IO monad, so that the two cannot drift apart: same final state, same
// value, and the same effects in the same order, both when the state is
// applied and when the resulting IO runs.

import (
	"strconv"
	"testing"

	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/statet"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/pair"
	SIO "github.com/IBM/fp-go/v2/stateio"
	"github.com/stretchr/testify/assert"
)

// the state is a trace: every step appends a marker, so the final state
// records the order in which the steps threaded the state
type trace = string

type P[A any] = pair.Pair[trace, A]

type SI[A any] = SIO.StateIO[trace, A]

var pinStates = []trace{"", "s"}

// tracer records when a step is applied to a state ("r:") and when its IO
// runs ("io:").
type tracer struct{ log []string }

func (tr *tracer) step(marker string, a int) SI[int] {
	return func(s trace) io.IO[P[int]] {
		tr.log = append(tr.log, "r:"+marker)
		return func() P[int] {
			tr.log = append(tr.log, "io:"+marker)
			return pair.MakePair(s+marker, a)
		}
	}
}

func (tr *tracer) stepF(marker string, f func(int) string) SI[func(int) string] {
	return func(s trace) io.IO[P[func(int) string]] {
		tr.log = append(tr.log, "r:"+marker)
		return func() P[func(int) string] {
			tr.log = append(tr.log, "io:"+marker)
			return pair.MakePair(s+marker, f)
		}
	}
}

func (tr *tracer) io(marker string, a int) io.IO[int] {
	return func() int {
		tr.log = append(tr.log, "io:"+marker)
		return a
	}
}

// generic StateT operations instantiated with the IO monad

func gOf[A any](a A) SI[A] {
	return statet.Of[SI[A]](io.Of[P[A]], a)
}

func gMonadMap[A, B any](fa SI[A], f func(A) B) SI[B] {
	return statet.MonadMap[SI[A], SI[B]](io.MonadMap[P[A], P[B]], fa, f)
}

func gMap[A, B any](f func(A) B) func(SI[A]) SI[B] {
	return statet.Map[SI[A], SI[B]](io.Map[P[A], P[B]], f)
}

func gMonadChain[A, B any](fa SI[A], f func(A) SI[B]) SI[B] {
	return statet.MonadChain(io.MonadChain[P[A], P[B]], fa, f)
}

func gChain[A, B any](f func(A) SI[B]) func(SI[A]) SI[B] {
	return statet.Chain[SI[A]](io.Chain[P[A], P[B]], f)
}

func gMonadAp[A, B any](fab SI[func(A) B], fa SI[A]) SI[B] {
	return statet.MonadAp[SI[A], SI[B]](io.MonadMap[P[A], P[B]], io.MonadChain[P[func(A) B], P[B]], fab, fa)
}

func gAp[A, B any](fa SI[A]) func(SI[func(A) B]) SI[B] {
	return statet.Ap[SI[A], SI[B], SI[func(A) B]](io.Map[P[A], P[B]], io.Chain[P[func(A) B], P[B]], fa)
}

func gFromIO[A any](fa io.IO[A]) SI[A] {
	return statet.FromF[SI[A]](io.MonadMap[A, P[A]], fa)
}

// runBoth builds the fused and the generic version against fresh tracers and
// compares the effects after applying the state, and the result and the
// effects after running the IO.
func runBoth[A any](t *testing.T, fused, generic func(tr *tracer) SI[A]) {
	t.Helper()
	for _, s := range pinStates {
		tf, tg := &tracer{}, &tracer{}
		mf, mg := fused(tf), generic(tg)
		assert.Equal(t, tg.log, tf.log, "effects at build time")
		iof, iog := mf(s), mg(s)
		assert.Equal(t, tg.log, tf.log, "effects when the state %q is applied", s)
		g, f := iog(), iof()
		assert.Equal(t, pair.Head(g), pair.Head(f), "final state from %q", s)
		assert.Equal(t, pair.Tail(g), pair.Tail(f), "value from %q", s)
		assert.Equal(t, tg.log, tf.log, "effects when the IO runs from %q", s)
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

func (tr *tracer) start() SI[pinAcc] {
	return SIO.MonadMap(tr.step("0", 1), func(x int) pinAcc { return pinAcc{X: x} })
}

func TestFusedLaws_Functor(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		runBoth(t,
			func(*tracer) SI[int] { return SIO.Of[trace](3) },
			func(*tracer) SI[int] { return gOf(3) })
	})
	t.Run("FromIO", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) SI[int] { return SIO.FromIO[trace](tr.io("x", 3)) },
			func(tr *tracer) SI[int] { return gFromIO(tr.io("x", 3)) })
	})
	t.Run("MonadMap", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) SI[string] { return SIO.MonadMap(tr.step("a", 2), strconv.Itoa) },
			func(tr *tracer) SI[string] { return gMonadMap(tr.step("a", 2), strconv.Itoa) })
	})
	t.Run("Map", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) SI[string] { return SIO.Map[trace](strconv.Itoa)(tr.step("a", 2)) },
			func(tr *tracer) SI[string] { return gMap(strconv.Itoa)(tr.step("a", 2)) })
	})
}

func TestFusedLaws_Chain(t *testing.T) {
	k := func(tr *tracer) func(int) SI[int] {
		return func(a int) SI[int] { return tr.step("k"+strconv.Itoa(a), a*2) }
	}
	t.Run("MonadChain", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) SI[int] { return SIO.MonadChain(tr.step("a", 3), k(tr)) },
			func(tr *tracer) SI[int] { return gMonadChain(tr.step("a", 3), k(tr)) })
	})
	t.Run("Chain", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) SI[int] { return SIO.Chain(k(tr))(tr.step("a", 3)) },
			func(tr *tracer) SI[int] { return gChain(k(tr))(tr.step("a", 3)) })
	})
	t.Run("Flatten", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) SI[int] { return SIO.Flatten(SIO.MonadMap(tr.step("a", 3), k(tr))) },
			func(tr *tracer) SI[int] {
				return gMonadChain(gMonadMap(tr.step("a", 3), k(tr)), func(m SI[int]) SI[int] { return m })
			})
	})
}

func TestFusedLaws_Apply(t *testing.T) {
	t.Run("MonadAp", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) SI[string] { return SIO.MonadAp(tr.stepF("f", strconv.Itoa), tr.step("a", 7)) },
			func(tr *tracer) SI[string] { return gMonadAp(tr.stepF("f", strconv.Itoa), tr.step("a", 7)) })
	})
	t.Run("Ap", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) SI[string] { return SIO.Ap[string](tr.step("a", 7))(tr.stepF("f", strconv.Itoa)) },
			func(tr *tracer) SI[string] { return gAp[int, string](tr.step("a", 7))(tr.stepF("f", strconv.Itoa)) })
	})
}

func TestFusedLaws_Bind(t *testing.T) {
	k := func(tr *tracer) func(pinAcc) SI[int] {
		return func(s pinAcc) SI[int] { return tr.step("k", s.X+10) }
	}
	t.Run("Do", func(t *testing.T) {
		runBoth(t,
			func(*tracer) SI[pinAcc] { return SIO.Do[trace](pinAcc{X: 4}) },
			func(*tracer) SI[pinAcc] { return gOf(pinAcc{X: 4}) })
	})
	t.Run("Bind", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) SI[pinAcc] { return SIO.Bind(pinSetX, k(tr))(tr.start()) },
			func(tr *tracer) SI[pinAcc] {
				return INTC.Bind(gChain[pinAcc, pinAcc], gMap[int, pinAcc], pinSetX, k(tr))(tr.start())
			})
	})
	t.Run("Let", func(t *testing.T) {
		f := func(s pinAcc) string { return strconv.Itoa(s.X * 3) }
		runBoth(t,
			func(tr *tracer) SI[pinAcc] { return SIO.Let[trace](pinSetY, f)(tr.start()) },
			func(tr *tracer) SI[pinAcc] { return INTF.Let(gMap[pinAcc, pinAcc], pinSetY, f)(tr.start()) })
	})
	t.Run("LetTo", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) SI[pinAcc] { return SIO.LetTo[trace](pinSetY, "y")(tr.start()) },
			func(tr *tracer) SI[pinAcc] { return INTF.LetTo(gMap[pinAcc, pinAcc], pinSetY, "y")(tr.start()) })
	})
	t.Run("BindTo", func(t *testing.T) {
		setter := func(x int) pinAcc { return pinAcc{X: x} }
		runBoth(t,
			func(tr *tracer) SI[pinAcc] { return SIO.BindTo[trace](setter)(tr.step("a", 9)) },
			func(tr *tracer) SI[pinAcc] { return INTC.BindTo(gMap[int, pinAcc], setter)(tr.step("a", 9)) })
	})
	t.Run("ApS", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) SI[pinAcc] { return SIO.ApS(pinSetX, tr.step("b", 6))(tr.start()) },
			func(tr *tracer) SI[pinAcc] {
				return INTA.ApS(gAp[int, pinAcc], gMap[pinAcc, func(int) pinAcc], pinSetX, tr.step("b", 6))(tr.start())
			})
	})
}
