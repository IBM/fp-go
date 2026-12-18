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

package readerreaderioresult_test

// The chaining operations of ReaderReaderIOResult are fused into direct
// closures for speed. These tests pin every fused implementation to the
// generic derivation it replaced (internal/readert and the type classes in
// internal/ instantiated with context/readerioresult), so that the two cannot
// drift apart: same final Result, and the same effects in the same order when
// the computation is built, when the outer environment is applied, when the
// context is applied and when the resulting IO runs. Every case runs with a
// live context, with a context that is cancelled up front and with a context
// that is cancelled while the IO of the input step runs, so that the
// cancellation checks of context/readerioresult are pinned as well.

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"sync"
	"testing"

	CRIOE "github.com/IBM/fp-go/v2/context/readerioresult"
	RRIOR "github.com/IBM/fp-go/v2/context/readerreaderioresult"
	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	INTFE "github.com/IBM/fp-go/v2/internal/fromeither"
	INTFIO "github.com/IBM/fp-go/v2/internal/fromio"
	INTFIOE "github.com/IBM/fp-go/v2/internal/fromioeither"
	INTFR "github.com/IBM/fp-go/v2/internal/fromreader"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/readert"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/ioresult"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readereither"
	"github.com/IBM/fp-go/v2/readerio"
	RRIOE "github.com/IBM/fp-go/v2/readerreaderioeither"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

type (
	pinR = string

	pinRR[A any]  = RRIOR.ReaderReaderIOResult[pinR, A]
	pinRIO[A any] = CRIOE.ReaderIOResult[A]
	pinE[A any]   = either.Either[error, A]
	pinT          = RRIOR.Trampoline[int, int]
	pinFn         = func(int) int

	pinKey struct{}
)

var (
	pinOuters = []pinR{"r", "rr"}

	errPinCause = errors.New("cause")

	// sequential cases run with every context, parallel ones only with the
	// contexts whose state does not depend on the interleaving of the IOs
	pinCtxsSeq = []string{"live", "cancelled", "cancel-in-io"}
	pinCtxsPar = []string{"live", "cancelled"}
)

func pinErr(s string) error { return errors.New(s) }

// pinTracer records when a step is applied to the outer environment ("r:"),
// to the context ("c:", with the context state) and when its IO runs
// ("io:"). It is guarded by a mutex because the parallel operations log from
// several goroutines. For the "cancel-in-io" context it holds the cancel
// function, which the IO of the step named cancelAt calls.
type pinTracer struct {
	mu       sync.Mutex
	log      []string
	cancel   func()
	cancelAt string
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

func (tr *pinTracer) cancelIn(m string) {
	if m == tr.cancelAt && tr.cancel != nil {
		tr.add("cancel")
		tr.cancel()
	}
}

// newCtx creates a fresh context of the given kind
func (tr *pinTracer) newCtx(kind string) context.Context {
	base := context.WithValue(context.Background(), pinKey{}, "vv")
	switch kind {
	case "cancelled":
		ctx, cancel := context.WithCancelCause(base)
		cancel(errPinCause)
		return ctx
	case "cancel-in-io":
		ctx, cancel := context.WithCancelCause(base)
		tr.cancel = func() { cancel(errPinCause) }
		return ctx
	}
	return base
}

func pinCtxName(ctx context.Context) string {
	v, _ := ctx.Value(pinKey{}).(string)
	if ctx.Err() != nil {
		return v + "/done"
	}
	return v
}

func pinCtxLen(ctx context.Context) int {
	v, _ := ctx.Value(pinKey{}).(string)
	return len(v)
}

// stepE logs every phase; a Right value depends on both environments
func (tr *pinTracer) stepE(m string, ea pinE[int]) pinRR[int] {
	return func(r pinR) pinRIO[int] {
		tr.add("r:" + m + "@" + r)
		return func(ctx context.Context) ioresult.IOResult[int] {
			tr.add("c:" + m + "@" + pinCtxName(ctx))
			return func() pinE[int] {
				tr.add("io:" + m)
				tr.cancelIn(m)
				return either.MonadMap(ea, func(a int) int { return a*100 + len(r)*10 + pinCtxLen(ctx) })
			}
		}
	}
}

func (tr *pinTracer) step(m string, a int) pinRR[int] { return tr.stepE(m, either.Right[error](a)) }

func (tr *pinTracer) fail(m string) pinRR[int] {
	return tr.stepE(m, either.Left[int](pinErr("err:"+m)))
}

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

func (tr *pinTracer) ioe(m string, ea pinE[int]) ioeither.IOEither[error, int] {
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

func (tr *pinTracer) re(m string, ea pinE[int]) readereither.ReaderEither[pinR, error, int] {
	return func(r pinR) pinE[int] {
		tr.add("r:" + m + "@" + r)
		return either.MonadMap(ea, func(a int) int { return a + len(r) })
	}
}

func (tr *pinTracer) onNone() error {
	tr.add("onNone")
	return pinErr("none")
}

// the generic derivations replaced by the fused bodies, over context/readerioresult

func gMonadChain[A, B any](fa pinRR[A], f func(A) pinRR[B]) pinRR[B] {
	return readert.MonadChain(CRIOE.MonadChain[A, B], fa, f)
}

func gChain[A, B any](f func(A) pinRR[B]) func(pinRR[A]) pinRR[B] {
	return readert.Chain[pinRR[A]](CRIOE.Chain[A, B], f)
}

func gMonadChainFirst[A, B any](fa pinRR[A], f func(A) pinRR[B]) pinRR[A] {
	return INTC.MonadChainFirst(gMonadChain[A, A], RRIOR.MonadMap[pinR, B, A], fa, f)
}

func gChainFirst[A, B any](f func(A) pinRR[B]) func(pinRR[A]) pinRR[A] {
	return INTC.ChainFirst(gChain[A, A], RRIOR.Map[pinR, B, A], f)
}

func gMonadAp[A, B any](fab pinRR[func(A) B], fa pinRR[A]) pinRR[B] {
	return readert.MonadAp[pinRR[A], pinRR[B], pinRR[func(A) B], pinR, A](CRIOE.MonadAp[B, A], fab, fa)
}

func gMonadApPar[A, B any](fab pinRR[func(A) B], fa pinRR[A]) pinRR[B] {
	return readert.MonadAp[pinRR[A], pinRR[B], pinRR[func(A) B], pinR, A](CRIOE.MonadApPar[B, A], fab, fa)
}

func gAp[A, B any](fa pinRR[A]) func(pinRR[func(A) B]) pinRR[B] {
	return readert.Ap[pinRR[A], pinRR[B], pinRR[func(A) B], pinR, A](CRIOE.Ap[B, A], fa)
}

func gTailRec(f func(int) pinRR[pinT]) func(int) pinRR[int] {
	return RRIOE.TailRec(F.Flow2(f, reader.Map[pinR](CRIOE.WithContext[pinT])))
}

type pinMode int

const (
	pinSeq pinMode = iota
	// pinPar compares the effects only up to the context phase and the
	// results when the IO runs, because the IOs run concurrently
	pinPar
)

// runBoth builds the fused and the generic version against fresh tracers
// and fresh contexts and compares the effects in every phase and the final
// result, for several outer environments and contexts. The IO is run twice
// to check that it can be reused.
func runBoth[A any](t *testing.T, mode pinMode, fused, generic func(tr *pinTracer) pinRR[A]) {
	t.Helper()
	ctxs := pinCtxsSeq
	if mode == pinPar {
		ctxs = pinCtxsPar
	}
	for _, r := range pinOuters {
		for _, kind := range ctxs {
			tf, tg := &pinTracer{cancelAt: "a"}, &pinTracer{cancelAt: "a"}
			mf, mg := fused(tf), generic(tg)
			assert.Equal(t, tg.snapshot(), tf.snapshot(), "effects at build time")
			rf, rg := mf(r), mg(r)
			assert.Equal(t, tg.snapshot(), tf.snapshot(), "effects when the outer environment %q is applied", r)
			iof, iog := rf(tf.newCtx(kind)), rg(tg.newCtx(kind))
			assert.Equal(t, tg.snapshot(), tf.snapshot(), "effects when the %s context is applied", kind)
			for range 2 {
				nf, ng := len(tf.snapshot()), len(tg.snapshot())
				ef, eg := iof(), iog()
				if mode == pinPar && either.IsLeft(ef) && either.IsLeft(eg) {
					// which of two concurrent failures wins depends on timing: the
					// first failure cancels its sibling with its own error
					continue
				}
				assert.Equal(t, eg, ef, "result for %q, %s", r, kind)
				if mode == pinSeq {
					assert.Equal(t, tg.snapshot()[ng:], tf.snapshot()[nf:], "effects when the IO runs for %q, %s", r, kind)
				}
			}
		}
	}
}

var pinInputNames = []string{"right", "left"}

// runInputs runs runBoth for a Right and a Left input
func runInputs[A any](t *testing.T, mode pinMode, fused, generic func(tr *pinTracer, in pinRR[int]) pinRR[A]) {
	t.Helper()
	for _, name := range pinInputNames {
		t.Run(name, func(t *testing.T) {
			runBoth(t, mode,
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
	"right": either.Right[error, int],
	"left":  func(a int) pinE[int] { return either.Left[int](pinErr("k" + strconv.Itoa(a))) },
}

func TestFusedLaws_Chain(t *testing.T) {
	for _, kn := range pinInputNames {
		k := pinKs[kn]
		t.Run("MonadChain/k="+kn, func(t *testing.T) {
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChain(in, k(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return gMonadChain(in, k(tr)) })
		})
		t.Run("Chain/k="+kn, func(t *testing.T) {
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.Chain(k(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return gChain(k(tr))(in) })
		})
		t.Run("MonadChainFirst/k="+kn, func(t *testing.T) {
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainFirst(in, k(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return gMonadChainFirst(in, k(tr)) })
		})
		t.Run("ChainFirst/k="+kn, func(t *testing.T) {
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainFirst(k(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return gChainFirst(k(tr))(in) })
		})
	}
}

func TestFusedLaws_ChainK(t *testing.T) {
	for _, kn := range pinInputNames {
		ea := pinEas[kn]

		ek := func(a int) pinE[string] { return either.MonadMap(ea(a), strconv.Itoa) }
		t.Run("ChainEitherK/k="+kn, func(t *testing.T) {
			gen := func(_ *pinTracer, in pinRR[int]) pinRR[string] {
				return INTFE.MonadChainEitherK(gMonadChain[int, string], RRIOR.FromEither[pinR, string], in, ek)
			}
			runInputs(t, pinSeq, func(_ *pinTracer, in pinRR[int]) pinRR[string] { return RRIOR.MonadChainEitherK(in, ek) }, gen)
			runInputs(t, pinSeq, func(_ *pinTracer, in pinRR[int]) pinRR[string] { return RRIOR.ChainEitherK[pinR](ek)(in) },
				func(_ *pinTracer, in pinRR[int]) pinRR[string] {
					return INTFE.ChainEitherK(gChain[int, string], RRIOR.FromEither[pinR, string], ek)(in)
				})
		})
		t.Run("ChainFirstEitherK/k="+kn, func(t *testing.T) {
			gen := func(_ *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFE.MonadChainFirstEitherK(gMonadChain[int, int], RRIOR.MonadMap[pinR, string, int], RRIOR.FromEither[pinR, string], in, ek)
			}
			runInputs(t, pinSeq, func(_ *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainFirstEitherK(in, ek) }, gen)
			runInputs(t, pinSeq, func(_ *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainFirstEitherK[pinR](ek)(in) },
				func(_ *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFE.ChainFirstEitherK(gChain[int, int], RRIOR.Map[pinR, string, int], RRIOR.FromEither[pinR, string], ek)(in)
				})
		})

		reK := func(tr *pinTracer) func(int) readereither.ReaderEither[pinR, error, int] {
			return func(a int) readereither.ReaderEither[pinR, error, int] { return tr.re("k"+strconv.Itoa(a), ea(a)) }
		}
		t.Run("ChainReaderEitherK/k="+kn, func(t *testing.T) {
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainReaderEitherK(in, reK(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFR.MonadChainReaderK(gMonadChain[int, int], RRIOR.FromReaderEither[pinR, int], in, reK(tr))
				})
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainReaderEitherK(reK(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFR.ChainReaderK(gChain[int, int], RRIOR.FromReaderEither[pinR, int], reK(tr))(in)
				})
		})
		t.Run("ChainFirstReaderEitherK/k="+kn, func(t *testing.T) {
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainFirstReaderEitherK(in, reK(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFR.MonadChainFirstReaderK(gMonadChainFirst[int, int], RRIOR.FromReaderEither[pinR, int], in, reK(tr))
				})
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainFirstReaderEitherK(reK(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFR.ChainFirstReaderK(gChainFirst[int, int], RRIOR.FromReaderEither[pinR, int], reK(tr))(in)
				})
		})

		ioeK := func(tr *pinTracer) func(int) ioeither.IOEither[error, int] {
			return func(a int) ioeither.IOEither[error, int] { return tr.ioe("k"+strconv.Itoa(a), ea(a)) }
		}
		t.Run("ChainIOEitherK/k="+kn, func(t *testing.T) {
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainIOEitherK(in, ioeK(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFIOE.MonadChainIOEitherK(gMonadChain[int, int], RRIOR.FromIOEither[pinR, int], in, ioeK(tr))
				})
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainIOEitherK[pinR](ioeK(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFIOE.ChainIOEitherK(gChain[int, int], RRIOR.FromIOEither[pinR, int], ioeK(tr))(in)
				})
		})
		t.Run("ChainFirstIOEitherK/k="+kn, func(t *testing.T) {
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainFirstIOEitherK(in, ioeK(tr)) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFIOE.MonadChainFirstIOEitherK(gMonadChain[int, int], RRIOR.MonadMap[pinR, int, int], RRIOR.FromIOEither[pinR, int], in, ioeK(tr))
				})
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainFirstIOEitherK[pinR](ioeK(tr))(in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFIOE.ChainFirstIOEitherK(gChain[int, int], RRIOR.Map[pinR, int, int], RRIOR.FromIOEither[pinR, int], ioeK(tr))(in)
				})
		})
	}

	rK := func(tr *pinTracer) func(int) reader.Reader[pinR, int] {
		return func(a int) reader.Reader[pinR, int] { return tr.rd("k"+strconv.Itoa(a), a*2) }
	}
	t.Run("ChainReaderK", func(t *testing.T) {
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainReaderK(in, rK(tr)) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFR.MonadChainReaderK(gMonadChain[int, int], RRIOR.FromReader[pinR, int], in, rK(tr))
			})
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainReaderK(rK(tr))(in) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFR.ChainReaderK(gChain[int, int], RRIOR.FromReader[pinR, int], rK(tr))(in)
			})
	})
	t.Run("ChainFirstReaderK", func(t *testing.T) {
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainFirstReaderK(in, rK(tr)) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFR.MonadChainFirstReaderK(gMonadChainFirst[int, int], RRIOR.FromReader[pinR, int], in, rK(tr))
			})
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainFirstReaderK(rK(tr))(in) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFR.ChainFirstReaderK(gChainFirst[int, int], RRIOR.FromReader[pinR, int], rK(tr))(in)
			})
	})

	rioK := func(tr *pinTracer) func(int) readerio.ReaderIO[pinR, int] {
		return func(a int) readerio.ReaderIO[pinR, int] { return tr.rio("k"+strconv.Itoa(a), a*2) }
	}
	t.Run("ChainReaderIOK", func(t *testing.T) {
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainReaderIOK(in, rioK(tr)) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFR.MonadChainReaderK(gMonadChain[int, int], RRIOR.FromReaderIO[pinR, int], in, rioK(tr))
			})
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainReaderIOK(rioK(tr))(in) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFR.ChainReaderK(gChain[int, int], RRIOR.FromReaderIO[pinR, int], rioK(tr))(in)
			})
	})
	t.Run("ChainFirstReaderIOK", func(t *testing.T) {
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainFirstReaderIOK(in, rioK(tr)) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFR.MonadChainFirstReaderK(gMonadChainFirst[int, int], RRIOR.FromReaderIO[pinR, int], in, rioK(tr))
			})
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainFirstReaderIOK(rioK(tr))(in) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFR.ChainFirstReaderK(gChainFirst[int, int], RRIOR.FromReaderIO[pinR, int], rioK(tr))(in)
			})
	})

	ioK := func(tr *pinTracer) func(int) io.IO[int] {
		return func(a int) io.IO[int] { return tr.io("k"+strconv.Itoa(a), a*2) }
	}
	t.Run("ChainIOK", func(t *testing.T) {
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainIOK(in, ioK(tr)) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFIO.MonadChainIOK(gMonadChain[int, int], RRIOR.FromIO[pinR, int], in, ioK(tr))
			})
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainIOK[pinR](ioK(tr))(in) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFIO.ChainIOK(gChain[int, int], RRIOR.FromIO[pinR, int], ioK(tr))(in)
			})
	})
	t.Run("ChainFirstIOK", func(t *testing.T) {
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadChainFirstIOK(in, ioK(tr)) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFIO.MonadChainFirstIOK(gMonadChain[int, int], RRIOR.MonadMap[pinR, int, int], RRIOR.FromIO[pinR, int], in, ioK(tr))
			})
		runInputs(t, pinSeq,
			func(tr *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.ChainFirstIOK[pinR](ioK(tr))(in) },
			func(tr *pinTracer, in pinRR[int]) pinRR[int] {
				return INTFIO.ChainFirstIOK(gChain[int, int], RRIOR.Map[pinR, int, int], RRIOR.FromIO[pinR, int], ioK(tr))(in)
			})
	})

	for _, some := range []bool{true, false} {
		oK := func(tr *pinTracer) func(int) option.Option[int] {
			return func(a int) option.Option[int] {
				tr.add("opt")
				if some {
					return option.Some(a * 2)
				}
				return option.None[int]()
			}
		}
		t.Run("ChainOptionK/some="+strconv.FormatBool(some), func(t *testing.T) {
			runInputs(t, pinSeq,
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return RRIOR.ChainOptionK[pinR, int, int](tr.onNone)(oK(tr))(in)
				},
				func(tr *pinTracer, in pinRR[int]) pinRR[int] {
					return INTFE.ChainOptionK(gMonadChain[int, int], RRIOR.FromEither[pinR, int], tr.onNone)(oK(tr))(in)
				})
		})
	}
}

func TestFusedLaws_Functor(t *testing.T) {
	add := F.Curry2(func(a, b int) int { return a*1000 + b })
	t.Run("MonadFlap", func(t *testing.T) {
		runInputs(t, pinSeq,
			func(_ *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.MonadFlap(RRIOR.MonadMap(in, add), 7) },
			func(_ *pinTracer, in pinRR[int]) pinRR[int] {
				return INTF.MonadFlap(RRIOR.MonadMap[pinR, pinFn, int], RRIOR.MonadMap(in, add), 7)
			})
	})
	t.Run("Flap", func(t *testing.T) {
		runInputs(t, pinSeq,
			func(_ *pinTracer, in pinRR[int]) pinRR[int] { return RRIOR.Flap[pinR, int](7)(RRIOR.MonadMap(in, add)) },
			func(_ *pinTracer, in pinRR[int]) pinRR[int] {
				return INTF.Flap(RRIOR.Map[pinR, pinFn, int], 7)(RRIOR.MonadMap(in, add))
			})
	})
}

func TestFusedLaws_Apply(t *testing.T) {
	fabs := map[string]func(tr *pinTracer) pinRR[func(int) string]{
		"right": func(tr *pinTracer) pinRR[func(int) string] {
			return RRIOR.MonadMap(tr.step("f", 1), func(x int) func(int) string {
				return func(a int) string { return strconv.Itoa(x) + ":" + strconv.Itoa(a) }
			})
		},
		"left": func(tr *pinTracer) pinRR[func(int) string] {
			return RRIOR.MonadMap(tr.fail("f"), func(int) func(int) string { return strconv.Itoa })
		},
	}
	for _, fn := range pinInputNames {
		fab := fabs[fn]
		t.Run("MonadAp/fab="+fn, func(t *testing.T) {
			runInputs(t, pinPar,
				func(tr *pinTracer, in pinRR[int]) pinRR[string] { return RRIOR.MonadAp(fab(tr), in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[string] { return gMonadAp(fab(tr), in) })
		})
		t.Run("MonadApPar/fab="+fn, func(t *testing.T) {
			runInputs(t, pinPar,
				func(tr *pinTracer, in pinRR[int]) pinRR[string] { return RRIOR.MonadApPar(fab(tr), in) },
				func(tr *pinTracer, in pinRR[int]) pinRR[string] { return gMonadApPar(fab(tr), in) })
		})
		t.Run("Ap/fab="+fn, func(t *testing.T) {
			runInputs(t, pinPar,
				func(tr *pinTracer, in pinRR[int]) pinRR[string] { return RRIOR.Ap[string](in)(fab(tr)) },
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
		"right": func(tr *pinTracer) pinRR[pinAcc] { return RRIOR.MonadMap(tr.step("a", 1), pinToAcc) },
		"left":  func(tr *pinTracer) pinRR[pinAcc] { return RRIOR.MonadMap(tr.fail("a"), pinToAcc) },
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
				runBoth(t, pinSeq,
					func(tr *pinTracer) pinRR[pinAcc] { return RRIOR.Bind(pinSetX, k(tr))(start(tr)) },
					func(tr *pinTracer) pinRR[pinAcc] {
						return INTC.Bind(gChain[pinAcc, pinAcc], RRIOR.Map[pinR, int, pinAcc], pinSetX, k(tr))(start(tr))
					})
			})
			t.Run("ApS/"+sn+"/fa="+kn, func(t *testing.T) {
				runBoth(t, pinPar,
					func(tr *pinTracer) pinRR[pinAcc] { return RRIOR.ApS(pinSetX, k(tr)(pinAcc{X: 6}))(start(tr)) },
					func(tr *pinTracer) pinRR[pinAcc] {
						return INTA.ApS(gAp[int, pinAcc], RRIOR.Map[pinR, pinAcc, func(int) pinAcc], pinSetX, k(tr)(pinAcc{X: 6}))(start(tr))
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
			runBoth(t, pinSeq,
				func(tr *pinTracer) pinRR[pinAcc] { return RRIOR.Let[pinR](pinSetY, f(tr))(start(tr)) },
				func(tr *pinTracer) pinRR[pinAcc] {
					return INTF.Let(RRIOR.Map[pinR, pinAcc, pinAcc], pinSetY, f(tr))(start(tr))
				})
		})
		t.Run("LetTo/"+sn, func(t *testing.T) {
			runBoth(t, pinSeq,
				func(tr *pinTracer) pinRR[pinAcc] { return RRIOR.LetTo[pinR](pinSetY, "y")(start(tr)) },
				func(tr *pinTracer) pinRR[pinAcc] {
					return INTF.LetTo(RRIOR.Map[pinR, pinAcc, pinAcc], pinSetY, "y")(start(tr))
				})
		})
	}
	t.Run("BindTo", func(t *testing.T) {
		runInputs(t, pinSeq,
			func(_ *pinTracer, in pinRR[int]) pinRR[pinAcc] { return RRIOR.BindTo[pinR](pinToAcc)(in) },
			func(_ *pinTracer, in pinRR[int]) pinRR[pinAcc] {
				return INTC.BindTo(RRIOR.Map[pinR, int, pinAcc], pinToAcc)(in)
			})
	})
}

// pinCountdown counts n down to 0 and lands there, failing at failAt; the IO
// of step 2 is named "a" so that the "cancel-in-io" context is cancelled
// while it runs
func pinCountdown(tr *pinTracer, failAt int) func(int) pinRR[pinT] {
	return func(n int) pinRR[pinT] {
		m := "s" + strconv.Itoa(n)
		if n == 2 {
			m = "a"
		}
		return func(r pinR) pinRIO[pinT] {
			tr.add("r:" + m + "@" + r)
			return func(ctx context.Context) ioresult.IOResult[pinT] {
				tr.add("c:" + m + "@" + pinCtxName(ctx))
				return func() pinE[pinT] {
					tr.add("io:" + m)
					tr.cancelIn(m)
					switch n {
					case failAt:
						return either.Left[pinT](pinErr("err:" + m))
					case 0:
						return either.Right[error](tailrec.Land[int](len(r)*10 + pinCtxLen(ctx)))
					}
					return either.Right[error](tailrec.Bounce[int](n - 1))
				}
			}
		}
	}
}

func TestFusedLaws_TailRec(t *testing.T) {
	for _, failAt := range []int{-1, 0, 1, 3} {
		for _, n := range []int{0, 1, 2, 4} {
			t.Run("TailRec/n="+strconv.Itoa(n)+"/failAt="+strconv.Itoa(failAt), func(t *testing.T) {
				runBoth(t, pinSeq,
					func(tr *pinTracer) pinRR[int] { return RRIOR.TailRec(pinCountdown(tr, failAt))(n) },
					func(tr *pinTracer) pinRR[int] { return gTailRec(pinCountdown(tr, failAt))(n) })
			})
		}
	}

	// the cancellation is observed before the step after the cancelling one
	t.Run("cause", func(t *testing.T) {
		tr := &pinTracer{cancelAt: "a"}
		ctx := tr.newCtx("cancel-in-io")
		res := RRIOR.TailRec(pinCountdown(tr, -1))(4)("r")(ctx)()
		assert.Equal(t, either.Left[int](errPinCause), res)
		assert.Equal(t, []string{
			"r:s4@r", "c:s4@vv", "io:s4",
			"r:s3@r", "c:s3@vv", "io:s3",
			"r:a@r", "c:a@vv", "io:a", "cancel",
			"r:s1@r",
		}, tr.snapshot())
	})
}
