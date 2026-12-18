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

package statereaderioresult_test

// Chain, Ap, Bind, ApS and the error-channel operations of
// StateReaderIOResult are fused into single closures for speed. Unlike the
// operations that delegate to statereaderioeither, they keep the cancellation
// checks of context/readerioresult. These tests pin every fused
// implementation to the generic derivation it replaced (internal/statet,
// internal/readert and the type classes in internal/ instantiated with
// context/readerioresult), so that the two cannot drift apart: same final
// state, value and error, and the same effects in the same order when the
// computation is built, when the state is applied, when the context is
// applied and when the resulting IO runs. Every case runs with a live
// context, with contexts that are already cancelled (with and without a
// cause), and with steps that cancel the context while the computation runs.

import (
	"context"
	"errors"
	"strconv"
	"testing"

	RIORES "github.com/IBM/fp-go/v2/context/readerioresult"
	SRIOR "github.com/IBM/fp-go/v2/context/statereaderioresult"
	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	"github.com/IBM/fp-go/v2/internal/readert"
	"github.com/IBM/fp-go/v2/internal/statet"
	"github.com/IBM/fp-go/v2/ioresult"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/reader"
	RIOR "github.com/IBM/fp-go/v2/readerioresult"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

// the state is a trace: every step appends a marker, so the final state
// records the order in which the steps threaded the state
type (
	pinTrace = string

	pinP[A any]   = pair.Pair[pinTrace, A]
	pinSR[A any]  = SRIOR.StateReaderIOResult[pinTrace, A]
	pinRIO[A any] = RIORES.ReaderIOResult[A]
)

var (
	errPinCause = errors.New("pin cause")
	errPinStop  = errors.New("pin stop")

	pinStates = []pinTrace{"", "s"}
)

// pinEnv creates a fresh context per run, so that steps can cancel it
type pinEnv struct {
	name string
	make func() (context.Context, context.CancelCauseFunc)
}

var pinEnvs = []pinEnv{
	{"live", func() (context.Context, context.CancelCauseFunc) {
		return context.WithCancelCause(context.Background())
	}},
	{"canceled", func() (context.Context, context.CancelCauseFunc) {
		ctx, cancel := context.WithCancelCause(context.Background())
		cancel(nil)
		return ctx, cancel
	}},
	{"cause", func() (context.Context, context.CancelCauseFunc) {
		ctx, cancel := context.WithCancelCause(context.Background())
		cancel(errPinCause)
		return ctx, cancel
	}},
}

// where a step cancels the context of its run
const (
	noCancel   = ""
	cancelAtR  = "r"
	cancelAtIO = "io"
)

// pinTracer records when a step is applied to a state ("s:"), to a context
// ("r:", with the context error at that time) and when its IO runs ("io:").
type pinTracer struct {
	log    []string
	cancel context.CancelCauseFunc
}

func (tr *pinTracer) add(s string) { tr.log = append(tr.log, s) }

func ctxErr(ctx context.Context) string {
	if err := ctx.Err(); err != nil {
		return err.Error()
	}
	return "ok"
}

func (tr *pinTracer) stepR(marker string, ra result.Result[int], cancelAt string) pinSR[int] {
	return func(s pinTrace) pinRIO[pinP[int]] {
		tr.add("s:" + marker)
		return func(ctx context.Context) ioresult.IOResult[pinP[int]] {
			tr.add("r:" + marker + "@" + ctxErr(ctx))
			if cancelAt == cancelAtR {
				tr.cancel(errPinStop)
			}
			return func() result.Result[pinP[int]] {
				tr.add("io:" + marker + "@" + ctxErr(ctx))
				if cancelAt == cancelAtIO {
					tr.cancel(errPinStop)
				}
				return result.MonadMap(ra, func(a int) pinP[int] { return pair.MakePair(s+marker, a) })
			}
		}
	}
}

func (tr *pinTracer) step(marker string, a int) pinSR[int] {
	return tr.stepR(marker, result.Of(a), noCancel)
}

func (tr *pinTracer) fail(marker string) pinSR[int] {
	return tr.stepR(marker, result.Left[int](errors.New("err:"+marker)), noCancel)
}

// inputs is a list of named inputs for unary operations: a success, a
// failure, and both of them cancelling the context when their IO runs
func (tr *pinTracer) inputs() map[string]pinSR[int] {
	return map[string]pinSR[int]{
		"right":        tr.step("a", 3),
		"left":         tr.fail("a"),
		"right/cancel": tr.stepR("a", result.Of(3), cancelAtIO),
		"left/cancel":  tr.stepR("a", result.Left[int](errors.New("err:a")), cancelAtIO),
	}
}

// kleislis is a list of named Kleisli arrows: a success, a failure, and a
// success that cancels the context when it is applied to it (between the two
// cancellation checks of a continuation)
func kleislis[A any](tr *pinTracer, f func(A) int) map[string]func(A) pinSR[int] {
	return map[string]func(A) pinSR[int]{
		"right": func(a A) pinSR[int] { return tr.step("k"+strconv.Itoa(f(a)), f(a)*2) },
		"left":  func(a A) pinSR[int] { return tr.fail("k" + strconv.Itoa(f(a))) },
		"cancel": func(a A) pinSR[int] {
			return tr.stepR("k"+strconv.Itoa(f(a)), result.Of(f(a)*2), cancelAtR)
		},
	}
}

var kNames = []string{"right", "left", "cancel"}

// generic derivations: the bodies the fused implementations replaced

func gMonadChain[A, B any](fa pinSR[A], f func(A) pinSR[B]) pinSR[B] {
	return statet.MonadChain(RIORES.MonadChain[pinP[A], pinP[B]], fa, f)
}

func gChain[A, B any](f func(A) pinSR[B]) func(pinSR[A]) pinSR[B] {
	return statet.Chain[pinSR[A]](RIORES.Chain[pinP[A], pinP[B]], f)
}

func gMonadAp[A, B any](fab pinSR[func(A) B], fa pinSR[A]) pinSR[B] {
	return statet.MonadAp[pinSR[A], pinSR[B]](
		RIORES.MonadMap[pinP[A], pinP[B]],
		RIORES.MonadChain[pinP[func(A) B], pinP[B]],
		fab, fa)
}

func gAp[A, B any](fa pinSR[A]) func(pinSR[func(A) B]) pinSR[B] {
	return statet.Ap[pinSR[A], pinSR[B], pinSR[func(A) B]](
		RIORES.Map[pinP[A], pinP[B]],
		RIORES.Chain[pinP[func(A) B], pinP[B]],
		fa)
}

func gWithContextK[A, B any](f func(A) pinSR[B]) func(A) pinSR[B] {
	return F.Flow2(f, reader.Map[pinTrace](RIORES.WithContext[pinP[B]]))
}

func gMonadChainLeft(ma pinSR[int], f func(error) pinSR[int]) pinSR[int] {
	return readert.MonadChain[pinSR[int], pinSR[int]](RIOR.MonadChainLeft[context.Context, pinP[int]], ma, gWithContextK(f))
}

func gChainLeft(f func(error) pinSR[int]) func(pinSR[int]) pinSR[int] {
	return readert.Chain[pinSR[int], pinSR[int]](RIOR.ChainLeft[context.Context, pinP[int]], gWithContextK(f))
}

func gMonadMapLeft(ma pinSR[int], f func(error) error) pinSR[int] {
	return readert.MonadMap[pinSR[int], pinSR[int]](RIORES.MonadMapLeft[pinP[int]], ma, f)
}

func gMapLeft(f func(error) error) func(pinSR[int]) pinSR[int] {
	return readert.Map[pinSR[int], pinSR[int], pinTrace](RIORES.MapLeft[pinP[int]], f)
}

func gMonadChainFirstLeft(ma pinSR[int], f func(error) pinSR[int]) pinSR[int] {
	return readert.MonadChainFirst[pinSR[int], pinSR[int]](RIOR.MonadChainFirstLeft[pinP[int], context.Context, pinP[int]], ma, gWithContextK(f))
}

func gChainFirstLeft(f func(error) pinSR[int]) func(pinSR[int]) pinSR[int] {
	return readert.ChainFirst[pinSR[int], pinSR[int]](RIOR.ChainFirstLeft[pinP[int], context.Context, pinP[int]], gWithContextK(f))
}

// runBoth builds the fused and the generic version against fresh tracers and
// contexts and compares the effects in every phase and the final result.
func runBoth[A any](t *testing.T, fused, generic func(tr *pinTracer) pinSR[A]) {
	t.Helper()
	for _, s := range pinStates {
		for _, env := range pinEnvs {
			ctxF, cancelF := env.make()
			ctxG, cancelG := env.make()
			tf, tg := &pinTracer{cancel: cancelF}, &pinTracer{cancel: cancelG}
			mf, mg := fused(tf), generic(tg)
			assert.Equal(t, tg.log, tf.log, "effects at build time")
			rf, rg := mf(s), mg(s)
			assert.Equal(t, tg.log, tf.log, "effects when the state %q is applied", s)
			iof, iog := rf(ctxF), rg(ctxG)
			assert.Equal(t, tg.log, tf.log, "effects when the %s context is applied", env.name)
			g, f := iog(), iof()
			assert.Equal(t, g, f, "result from %q, %s", s, env.name)
			assert.Equal(t, tg.log, tf.log, "effects when the IO runs from %q, %s", s, env.name)
			cancelF(nil)
			cancelG(nil)
		}
	}
}

// runInputs runs runBoth for every input of pinTracer.inputs
func runInputs[A any](t *testing.T, fused, generic func(tr *pinTracer, in pinSR[int]) pinSR[A]) {
	t.Helper()
	for _, name := range []string{"right", "left", "right/cancel", "left/cancel"} {
		t.Run(name, func(t *testing.T) {
			runBoth(t,
				func(tr *pinTracer) pinSR[A] { return fused(tr, tr.inputs()[name]) },
				func(tr *pinTracer) pinSR[A] { return generic(tr, tr.inputs()[name]) })
		})
	}
}

func pinID(a int) int { return a }

func TestFusedLaws_Chain(t *testing.T) {
	for _, kn := range kNames {
		k := func(tr *pinTracer) func(int) pinSR[int] { return kleislis(tr, pinID)[kn] }
		t.Run("MonadChain/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOR.MonadChain(in, k(tr)) },
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return gMonadChain(in, k(tr)) })
		})
		t.Run("Chain/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOR.Chain(k(tr))(in) },
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return gChain(k(tr))(in) })
		})
		t.Run("Flatten/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOR.Flatten(SRIOR.MonadMap(in, k(tr))) },
				func(tr *pinTracer, in pinSR[int]) pinSR[int] {
					return gMonadChain(SRIOR.MonadMap(in, k(tr)), F.Identity[pinSR[int]])
				})
		})
	}

	for kn, rk := range map[string]func(int) pinRIO[int]{
		"right": RIORES.Of[int],
		"left":  func(a int) pinRIO[int] { return RIORES.Left[int](errors.New("rk" + strconv.Itoa(a))) },
	} {
		t.Run("ChainReaderIOResultK/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(_ *pinTracer, in pinSR[int]) pinSR[int] { return SRIOR.ChainReaderIOResultK[pinTrace](rk)(in) },
				func(_ *pinTracer, in pinSR[int]) pinSR[int] {
					return gChain(SRIOR.FromReaderIOResultK[pinTrace](rk))(in)
				})
		})
	}
}

func TestFusedLaws_Apply(t *testing.T) {
	fabs := map[string]func(tr *pinTracer) pinSR[func(int) string]{
		"right": func(tr *pinTracer) pinSR[func(int) string] {
			return SRIOR.MonadMap(tr.step("f", 0), func(int) func(int) string { return strconv.Itoa })
		},
		"left": func(tr *pinTracer) pinSR[func(int) string] {
			return SRIOR.MonadMap(tr.fail("f"), func(int) func(int) string { return strconv.Itoa })
		},
		"right/cancel": func(tr *pinTracer) pinSR[func(int) string] {
			return SRIOR.MonadMap(tr.stepR("f", result.Of(0), cancelAtIO), func(int) func(int) string { return strconv.Itoa })
		},
	}
	for fn, fab := range fabs {
		t.Run("MonadAp/fab="+fn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[string] { return SRIOR.MonadAp(fab(tr), in) },
				func(tr *pinTracer, in pinSR[int]) pinSR[string] { return gMonadAp(fab(tr), in) })
		})
		t.Run("Ap/fab="+fn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[string] { return SRIOR.Ap[string](in)(fab(tr)) },
				func(tr *pinTracer, in pinSR[int]) pinSR[string] { return gAp[int, string](in)(fab(tr)) })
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

func toAcc(x int) pinAcc { return pinAcc{X: x} }

func accX(s pinAcc) int { return s.X }

func TestFusedLaws_Bind(t *testing.T) {
	for sn, start := range map[string]func(tr *pinTracer) pinSR[pinAcc]{
		"right": func(tr *pinTracer) pinSR[pinAcc] { return SRIOR.MonadMap(tr.step("0", 1), toAcc) },
		"left":  func(tr *pinTracer) pinSR[pinAcc] { return SRIOR.MonadMap(tr.fail("0"), toAcc) },
		"right/cancel": func(tr *pinTracer) pinSR[pinAcc] {
			return SRIOR.MonadMap(tr.stepR("0", result.Of(1), cancelAtIO), toAcc)
		},
	} {
		for _, kn := range kNames {
			k := func(tr *pinTracer) func(pinAcc) pinSR[int] { return kleislis(tr, accX)[kn] }
			t.Run("Bind/"+sn+"/k="+kn, func(t *testing.T) {
				runBoth(t,
					func(tr *pinTracer) pinSR[pinAcc] { return SRIOR.Bind(pinSetX, k(tr))(start(tr)) },
					func(tr *pinTracer) pinSR[pinAcc] {
						return INTC.Bind(gChain[pinAcc, pinAcc], SRIOR.Map[pinTrace, int, pinAcc], pinSetX, k(tr))(start(tr))
					})
			})
			t.Run("ApS/"+sn+"/fa="+kn, func(t *testing.T) {
				runBoth(t,
					func(tr *pinTracer) pinSR[pinAcc] { return SRIOR.ApS(pinSetX, k(tr)(pinAcc{X: 6}))(start(tr)) },
					func(tr *pinTracer) pinSR[pinAcc] {
						return INTA.ApS(gAp[int, pinAcc], SRIOR.Map[pinTrace, pinAcc, func(int) pinAcc], pinSetX, k(tr)(pinAcc{X: 6}))(start(tr))
					})
			})
		}
	}
}

func errLen(e error) int { return len(e.Error()) }

func TestFusedLaws_Left(t *testing.T) {
	for _, kn := range kNames {
		k := func(tr *pinTracer) func(error) pinSR[int] { return kleislis(tr, errLen)[kn] }
		t.Run("MonadChainLeft/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOR.MonadChainLeft(in, k(tr)) },
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return gMonadChainLeft(in, k(tr)) })
		})
		t.Run("ChainLeft/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOR.ChainLeft(k(tr))(in) },
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return gChainLeft(k(tr))(in) })
		})
		t.Run("OrElse/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOR.OrElse(k(tr))(in) },
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return gChainLeft(k(tr))(in) })
		})
		t.Run("MonadChainFirstLeft/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOR.MonadChainFirstLeft(in, k(tr)) },
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return gMonadChainFirstLeft(in, k(tr)) })
		})
		t.Run("ChainFirstLeft/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOR.ChainFirstLeft[int](k(tr))(in) },
				func(tr *pinTracer, in pinSR[int]) pinSR[int] { return gChainFirstLeft(k(tr))(in) })
		})
	}

	wrap := func(e error) error { return errors.Join(errPinStop, e) }
	t.Run("MonadMapLeft", func(t *testing.T) {
		runInputs(t,
			func(_ *pinTracer, in pinSR[int]) pinSR[int] { return SRIOR.MonadMapLeft(in, wrap) },
			func(_ *pinTracer, in pinSR[int]) pinSR[int] { return gMonadMapLeft(in, wrap) })
	})
	t.Run("MapLeft", func(t *testing.T) {
		runInputs(t,
			func(_ *pinTracer, in pinSR[int]) pinSR[int] { return SRIOR.MapLeft[pinTrace, int](wrap)(in) },
			func(_ *pinTracer, in pinSR[int]) pinSR[int] { return gMapLeft(wrap)(in) })
	})
}

// TestFusedLaws_CancellationCause checks the pinned behaviour directly: a
// continuation does not run on a done context and reports its cause.
func TestFusedLaws_CancellationCause(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	tr := &pinTracer{cancel: cancel}
	m := SRIOR.Chain(func(a int) pinSR[int] { return tr.step("k", a) })(tr.stepR("a", result.Of(1), cancelAtIO))
	assert.Equal(t, result.Left[pinP[int]](errPinStop), m("")(ctx)())
	assert.Equal(t, []string{"s:a", "r:a@ok", "io:a@ok", "s:k"}, tr.log)
	assert.True(t, either.IsLeft(SRIOR.Ap[int](SRIOR.Of[pinTrace](1))(SRIOR.Of[pinTrace](pinID))("")(ctx)()))
}
