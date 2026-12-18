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

package statereaderioeither_test

// The operations of StateReaderIOEither are fused into single closures for
// speed. These tests pin every fused implementation to the generic StateT
// derivation in internal/statet (and the type classes in internal/)
// instantiated with readerioeither, so that the two cannot drift apart: same
// final state, value and Left, and the same effects in the same order when
// the computation is built, when the state is applied, when the environment
// is applied and when the resulting IO runs.

import (
	"strconv"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/statet"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/pair"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
	SRIOE "github.com/IBM/fp-go/v2/statereaderioeither"
	"github.com/stretchr/testify/assert"
)

// the state is a trace: every step appends a marker, so the final state
// records the order in which the steps threaded the state
type (
	pinTrace = string
	pinEnv   = string
	pinErr   = string

	pinP[A any]   = pair.Pair[pinTrace, A]
	pinSR[A any]  = SRIOE.StateReaderIOEither[pinTrace, pinEnv, pinErr, A]
	pinRIO[A any] = RIOE.ReaderIOEither[pinEnv, pinErr, A]
)

var (
	pinStates = []pinTrace{"", "s"}
	pinEnvs   = []pinEnv{"r1", "r2"}
)

// pinTracer records when a step is applied to a state ("s:"), to an
// environment ("r:") and when its IO runs ("io:").
type pinTracer struct{ log []string }

func (tr *pinTracer) add(s string) { tr.log = append(tr.log, s) }

func (tr *pinTracer) stepE(marker string, ea either.Either[pinErr, int]) pinSR[int] {
	return func(s pinTrace) pinRIO[pinP[int]] {
		tr.add("s:" + marker)
		return func(r pinEnv) ioeither.IOEither[pinErr, pinP[int]] {
			tr.add("r:" + marker + "@" + r)
			return func() either.Either[pinErr, pinP[int]] {
				tr.add("io:" + marker)
				return either.Map[pinErr](func(a int) pinP[int] { return pair.MakePair(s+marker, a) })(ea)
			}
		}
	}
}

func (tr *pinTracer) step(marker string, a int) pinSR[int] {
	return tr.stepE(marker, either.Right[pinErr](a))
}

func (tr *pinTracer) fail(marker string) pinSR[int] {
	return tr.stepE(marker, either.Left[int]("err:"+marker))
}

func (tr *pinTracer) stepF(marker string, f func(int) string) pinSR[func(int) string] {
	return SRIOE.MonadMap(tr.step(marker, 0), func(int) func(int) string { return f })
}

func (tr *pinTracer) failF(marker string) pinSR[func(int) string] {
	return SRIOE.MonadMap(tr.fail(marker), func(int) func(int) string { return strconv.Itoa })
}

// inputs is a list of named Right and Left inputs for unary operations
func (tr *pinTracer) inputs() map[string]pinSR[int] {
	return map[string]pinSR[int]{"right": tr.step("a", 3), "left": tr.fail("a")}
}

// generic StateT operations instantiated with readerioeither

func gOf[A any](a A) pinSR[A] {
	return statet.Of[pinSR[A]](RIOE.Of[pinEnv, pinErr, pinP[A]], a)
}

func gMonadMap[A, B any](fa pinSR[A], f func(A) B) pinSR[B] {
	return statet.MonadMap[pinSR[A], pinSR[B]](RIOE.MonadMap[pinEnv, pinErr, pinP[A], pinP[B]], fa, f)
}

func gMap[A, B any](f func(A) B) func(pinSR[A]) pinSR[B] {
	return statet.Map[pinSR[A], pinSR[B]](RIOE.Map[pinEnv, pinErr, pinP[A], pinP[B]], f)
}

func gMonadChain[A, B any](fa pinSR[A], f func(A) pinSR[B]) pinSR[B] {
	return statet.MonadChain(RIOE.MonadChain[pinEnv, pinErr, pinP[A], pinP[B]], fa, f)
}

func gChain[A, B any](f func(A) pinSR[B]) func(pinSR[A]) pinSR[B] {
	return statet.Chain[pinSR[A]](RIOE.Chain[pinEnv, pinErr, pinP[A], pinP[B]], f)
}

func gMonadAp[A, B any](fab pinSR[func(A) B], fa pinSR[A]) pinSR[B] {
	return statet.MonadAp[pinSR[A], pinSR[B]](
		RIOE.MonadMap[pinEnv, pinErr, pinP[A], pinP[B]],
		RIOE.MonadChain[pinEnv, pinErr, pinP[func(A) B], pinP[B]],
		fab, fa)
}

func gAp[A, B any](fa pinSR[A]) func(pinSR[func(A) B]) pinSR[B] {
	return statet.Ap[pinSR[A], pinSR[B], pinSR[func(A) B]](
		RIOE.Map[pinEnv, pinErr, pinP[A], pinP[B]],
		RIOE.Chain[pinEnv, pinErr, pinP[func(A) B], pinP[B]],
		fa)
}

func gFromF[A any](fa pinRIO[A]) pinSR[A] {
	return statet.FromF[pinSR[A]](RIOE.MonadMap[pinEnv, pinErr, A, pinP[A]], fa)
}

// runBoth builds the fused and the generic version against fresh tracers and
// compares the effects in every phase and the final result.
func runBoth[A any](t *testing.T, fused, generic func(tr *pinTracer) pinSR[A]) {
	t.Helper()
	for _, s := range pinStates {
		for _, r := range pinEnvs {
			tf, tg := &pinTracer{}, &pinTracer{}
			mf, mg := fused(tf), generic(tg)
			assert.Equal(t, tg.log, tf.log, "effects at build time")
			rf, rg := mf(s), mg(s)
			assert.Equal(t, tg.log, tf.log, "effects when the state %q is applied", s)
			iof, iog := rf(r), rg(r)
			assert.Equal(t, tg.log, tf.log, "effects when the environment %q is applied", r)
			g, f := iog(), iof()
			assert.Equal(t, g, f, "result from %q, %q", s, r)
			assert.Equal(t, tg.log, tf.log, "effects when the IO runs from %q, %q", s, r)
		}
	}
}

// runInputs runs runBoth for a Right and a Left input
func runInputs[A any](t *testing.T, fused, generic func(tr *pinTracer, in pinSR[int]) pinSR[A]) {
	t.Helper()
	for _, name := range []string{"right", "left"} {
		t.Run(name, func(t *testing.T) {
			runBoth(t,
				func(tr *pinTracer) pinSR[A] { return fused(tr, tr.inputs()[name]) },
				func(tr *pinTracer) pinSR[A] { return generic(tr, tr.inputs()[name]) })
		})
	}
}

func TestFusedLaws_Constructors(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		runBoth(t,
			func(*pinTracer) pinSR[int] { return SRIOE.Of[pinTrace, pinEnv, pinErr](3) },
			func(*pinTracer) pinSR[int] { return gOf(3) })
	})
	t.Run("Right", func(t *testing.T) {
		runBoth(t,
			func(*pinTracer) pinSR[int] { return SRIOE.Right[pinTrace, pinEnv, pinErr](3) },
			func(*pinTracer) pinSR[int] { return gOf(3) })
	})
	t.Run("Left", func(t *testing.T) {
		runBoth(t,
			func(*pinTracer) pinSR[int] { return SRIOE.Left[pinTrace, pinEnv, int](pinErr("e")) },
			func(*pinTracer) pinSR[int] { return gFromF(RIOE.Left[pinEnv, int](pinErr("e"))) })
	})
}

func TestFusedLaws_Functor(t *testing.T) {
	t.Run("MonadMap", func(t *testing.T) {
		runInputs(t,
			func(_ *pinTracer, in pinSR[int]) pinSR[string] { return SRIOE.MonadMap(in, strconv.Itoa) },
			func(_ *pinTracer, in pinSR[int]) pinSR[string] { return gMonadMap(in, strconv.Itoa) })
	})
	t.Run("Map", func(t *testing.T) {
		runInputs(t,
			func(_ *pinTracer, in pinSR[int]) pinSR[string] {
				return SRIOE.Map[pinTrace, pinEnv, pinErr](strconv.Itoa)(in)
			},
			func(_ *pinTracer, in pinSR[int]) pinSR[string] { return gMap(strconv.Itoa)(in) })
	})
}

func TestFusedLaws_Chain(t *testing.T) {
	ks := map[string]func(tr *pinTracer) func(int) pinSR[int]{
		"right": func(tr *pinTracer) func(int) pinSR[int] {
			return func(a int) pinSR[int] { return tr.step("k"+strconv.Itoa(a), a*2) }
		},
		"left": func(tr *pinTracer) func(int) pinSR[int] {
			return func(a int) pinSR[int] { return tr.fail("k" + strconv.Itoa(a)) }
		},
	}
	for kn, k := range ks {
		t.Run("MonadChain/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOE.MonadChain(in, k(tr)) },
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return gMonadChain(in, k(tr)) })
		})
		t.Run("Chain/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOE.Chain(k(tr))(in) },
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return gChain(k(tr))(in) })
		})
		t.Run("Flatten/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOE.Flatten(SRIOE.MonadMap(in, k(tr))) },
				func(tr *pinTracer, in pinSR[int]) pinSR[int] {
					return gMonadChain(gMonadMap(in, k(tr)), F.Identity[pinSR[int]])
				})
		})
	}

	t.Run("FilterOrElse", func(t *testing.T) {
		pred := func(a int) bool { return a > 2 }
		onFalse := func(a int) pinErr { return "small" + strconv.Itoa(a) }
		for _, a := range []int{1, 3} {
			runBoth(t,
				func(tr *pinTracer) pinSR[int] {
					return SRIOE.FilterOrElse[pinTrace, pinEnv](pred, onFalse)(tr.step("a", a))
				},
				func(tr *pinTracer) pinSR[int] {
					return gMonadChain(tr.step("a", a), func(x int) pinSR[int] {
						return gFromF(RIOE.FromEither[pinEnv](either.FromPredicate(pred, onFalse)(x)))
					})
				})
		}
	})

}

func TestFusedLaws_Apply(t *testing.T) {
	fabs := map[string]func(tr *pinTracer) pinSR[func(int) string]{
		"right": func(tr *pinTracer) pinSR[func(int) string] { return tr.stepF("f", strconv.Itoa) },
		"left":  func(tr *pinTracer) pinSR[func(int) string] { return tr.failF("f") },
	}
	for fn, fab := range fabs {
		t.Run("MonadAp/fab="+fn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[string] { return SRIOE.MonadAp(fab(tr), in) },
				func(tr *pinTracer, in pinSR[int]) pinSR[string] { return gMonadAp(fab(tr), in) })
		})
		t.Run("Ap/fab="+fn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[string] { return SRIOE.Ap[string](in)(fab(tr)) },
				func(tr *pinTracer, in pinSR[int]) pinSR[string] { return gAp[int, string](in)(fab(tr)) })
		})
	}
}
