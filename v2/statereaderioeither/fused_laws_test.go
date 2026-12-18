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
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/statet"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readereither"
	"github.com/IBM/fp-go/v2/readerio"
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

func (tr *pinTracer) io(marker string, a int) io.IO[int] {
	return func() int {
		tr.add("io:" + marker)
		return a
	}
}

func (tr *pinTracer) ioe(marker string, ea either.Either[pinErr, int]) ioeither.IOEither[pinErr, int] {
	return func() either.Either[pinErr, int] {
		tr.add("io:" + marker)
		return ea
	}
}

func (tr *pinTracer) rioe(marker string, ea either.Either[pinErr, int]) pinRIO[int] {
	return func(r pinEnv) ioeither.IOEither[pinErr, int] {
		tr.add("r:" + marker + "@" + r)
		return tr.ioe(marker, either.Map[pinErr](func(a int) int { return a + len(r) })(ea))
	}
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

func gFromState[A any](sa func(pinTrace) pinP[A]) pinSR[A] {
	return statet.FromState[pinSR[A]](RIOE.Of[pinEnv, pinErr, pinP[A]], sa)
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

func toAcc(x int) pinAcc { return pinAcc{X: x} }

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
	for name, ea := range map[string]either.Either[pinErr, int]{"right": either.Right[pinErr](3), "left": either.Left[int]("e")} {
		t.Run("FromEither/"+name, func(t *testing.T) {
			runBoth(t,
				func(*pinTracer) pinSR[int] { return SRIOE.FromEither[pinTrace, pinEnv](ea) },
				func(*pinTracer) pinSR[int] { return gFromF(RIOE.FromEither[pinEnv](ea)) })
		})
		t.Run("FromIOEither/"+name, func(t *testing.T) {
			runBoth(t,
				func(tr *pinTracer) pinSR[int] { return SRIOE.FromIOEither[pinTrace, pinEnv](tr.ioe("x", ea)) },
				func(tr *pinTracer) pinSR[int] { return gFromF(RIOE.FromIOEither[pinEnv](tr.ioe("x", ea))) })
		})
		t.Run("FromReaderIOEither/"+name, func(t *testing.T) {
			runBoth(t,
				func(tr *pinTracer) pinSR[int] { return SRIOE.FromReaderIOEither[pinTrace](tr.rioe("x", ea)) },
				func(tr *pinTracer) pinSR[int] { return gFromF(tr.rioe("x", ea)) })
		})
		t.Run("FromReaderEither/"+name, func(t *testing.T) {
			re := func(tr *pinTracer) readereither.ReaderEither[pinEnv, pinErr, int] {
				return func(r pinEnv) either.Either[pinErr, int] {
					tr.add("r:x@" + r)
					return ea
				}
			}
			runBoth(t,
				func(tr *pinTracer) pinSR[int] { return SRIOE.FromReaderEither[pinTrace](re(tr)) },
				func(tr *pinTracer) pinSR[int] { return gFromF(RIOE.FromReaderEither(re(tr))) })
		})
	}
	t.Run("FromIO", func(t *testing.T) {
		runBoth(t,
			func(tr *pinTracer) pinSR[int] { return SRIOE.FromIO[pinTrace, pinEnv, pinErr](tr.io("x", 3)) },
			func(tr *pinTracer) pinSR[int] { return gFromF(RIOE.FromIO[pinEnv, pinErr](tr.io("x", 3))) })
	})
	rd := func(tr *pinTracer) reader.Reader[pinEnv, int] {
		return func(r pinEnv) int {
			tr.add("r:x@" + r)
			return len(r)
		}
	}
	t.Run("FromReader", func(t *testing.T) {
		runBoth(t,
			func(tr *pinTracer) pinSR[int] { return SRIOE.FromReader[pinTrace, pinErr](rd(tr)) },
			func(tr *pinTracer) pinSR[int] { return gFromF(RIOE.FromReader[pinErr](rd(tr))) })
	})
	t.Run("FromReaderIO", func(t *testing.T) {
		rio := func(tr *pinTracer) readerio.ReaderIO[pinEnv, int] {
			return func(r pinEnv) io.IO[int] {
				tr.add("r:x@" + r)
				return tr.io("x", len(r))
			}
		}
		runBoth(t,
			func(tr *pinTracer) pinSR[int] { return SRIOE.FromReaderIO[pinTrace, pinErr](rio(tr)) },
			func(tr *pinTracer) pinSR[int] { return gFromF(RIOE.FromReaderIO[pinErr](rio(tr))) })
	})
	t.Run("FromState", func(t *testing.T) {
		sa := func(tr *pinTracer) func(pinTrace) pinP[int] {
			return func(s pinTrace) pinP[int] {
				tr.add("s:x")
				return pair.MakePair(s+"x", len(s))
			}
		}
		runBoth(t,
			func(tr *pinTracer) pinSR[int] { return SRIOE.FromState[pinEnv, pinErr](sa(tr)) },
			func(tr *pinTracer) pinSR[int] { return gFromState(sa(tr)) })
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
	t.Run("Local", func(t *testing.T) {
		f := func(tr *pinTracer) func(pinEnv) pinEnv {
			return func(r pinEnv) pinEnv {
				tr.add("local@" + r)
				return r + "!"
			}
		}
		runInputs(t,
			func(tr *pinTracer, in pinSR[int]) pinSR[int] {
				return SRIOE.Local[pinTrace, pinErr, int, int](f(tr))(in)
			},
			func(tr *pinTracer, in pinSR[int]) pinSR[int] {
				return reader.Map[pinTrace](RIOE.Local[pinErr, pinP[int]](f(tr)))(in)
			})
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

	eks := map[string]func(int) either.Either[pinErr, string]{
		"right": func(a int) either.Either[pinErr, string] { return either.Right[pinErr](strconv.Itoa(a)) },
		"left":  func(a int) either.Either[pinErr, string] { return either.Left[string]("ek" + strconv.Itoa(a)) },
	}
	for kn, ek := range eks {
		gen := func(_ *pinTracer, in pinSR[int]) pinSR[string] {
			return gMonadChain(in, func(a int) pinSR[string] { return gFromF(RIOE.FromEither[pinEnv](ek(a))) })
		}
		t.Run("MonadChainEitherK/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(_ *pinTracer, in pinSR[int]) pinSR[string] { return SRIOE.MonadChainEitherK(in, ek) },
				gen)
		})
		t.Run("ChainEitherK/k="+kn, func(t *testing.T) {
			runInputs(t,
				func(_ *pinTracer, in pinSR[int]) pinSR[string] {
					return SRIOE.ChainEitherK[pinTrace, pinEnv](ek)(in)
				},
				gen)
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

	t.Run("ChainIOK", func(t *testing.T) {
		f := func(tr *pinTracer) func(int) io.IO[int] {
			return func(a int) io.IO[int] { return tr.io("k"+strconv.Itoa(a), a*2) }
		}
		gen := func(tr *pinTracer, in pinSR[int]) pinSR[int] {
			return gMonadChain(in, func(a int) pinSR[int] { return gFromF(RIOE.FromIO[pinEnv, pinErr](f(tr)(a))) })
		}
		runInputs(t, func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOE.MonadChainIOK(in, f(tr)) }, gen)
		runInputs(t, func(tr *pinTracer, in pinSR[int]) pinSR[int] {
			return SRIOE.ChainIOK[pinTrace, pinEnv, pinErr](f(tr))(in)
		}, gen)
	})

	for kn, ea := range map[string]func(int) either.Either[pinErr, int]{
		"right": either.Right[pinErr, int],
		"left":  func(a int) either.Either[pinErr, int] { return either.Left[int]("k" + strconv.Itoa(a)) },
	} {
		t.Run("ChainIOEitherK/k="+kn, func(t *testing.T) {
			f := func(tr *pinTracer) func(int) ioeither.IOEither[pinErr, int] {
				return func(a int) ioeither.IOEither[pinErr, int] { return tr.ioe("k"+strconv.Itoa(a), ea(a)) }
			}
			gen := func(tr *pinTracer, in pinSR[int]) pinSR[int] {
				return gMonadChain(in, func(a int) pinSR[int] { return gFromF(RIOE.FromIOEither[pinEnv](f(tr)(a))) })
			}
			runInputs(t, func(tr *pinTracer, in pinSR[int]) pinSR[int] { return SRIOE.MonadChainIOEitherK(in, f(tr)) }, gen)
			runInputs(t, func(tr *pinTracer, in pinSR[int]) pinSR[int] {
				return SRIOE.ChainIOEitherK[pinTrace, pinEnv](f(tr))(in)
			}, gen)
		})
		t.Run("ChainReaderIOEitherK/k="+kn, func(t *testing.T) {
			f := func(tr *pinTracer) func(int) pinRIO[int] {
				return func(a int) pinRIO[int] { return tr.rioe("k"+strconv.Itoa(a), ea(a)) }
			}
			gen := func(tr *pinTracer, in pinSR[int]) pinSR[int] {
				return gMonadChain(in, func(a int) pinSR[int] { return gFromF(f(tr)(a)) })
			}
			runInputs(t, func(tr *pinTracer, in pinSR[int]) pinSR[int] {
				return SRIOE.MonadChainReaderIOEitherK(in, f(tr))
			}, gen)
			runInputs(t, func(tr *pinTracer, in pinSR[int]) pinSR[int] {
				return SRIOE.ChainReaderIOEitherK[pinTrace](f(tr))(in)
			}, gen)
		})
	}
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

func TestFusedLaws_Bind(t *testing.T) {
	starts := map[string]func(tr *pinTracer) pinSR[pinAcc]{
		"right": func(tr *pinTracer) pinSR[pinAcc] { return SRIOE.MonadMap(tr.step("0", 1), toAcc) },
		"left":  func(tr *pinTracer) pinSR[pinAcc] { return SRIOE.MonadMap(tr.fail("0"), toAcc) },
	}
	ks := map[string]func(tr *pinTracer) func(pinAcc) pinSR[int]{
		"right": func(tr *pinTracer) func(pinAcc) pinSR[int] {
			return func(s pinAcc) pinSR[int] { return tr.step("k", s.X+10) }
		},
		"left": func(tr *pinTracer) func(pinAcc) pinSR[int] {
			return func(pinAcc) pinSR[int] { return tr.fail("k") }
		},
	}
	t.Run("Do", func(t *testing.T) {
		runBoth(t,
			func(*pinTracer) pinSR[pinAcc] { return SRIOE.Do[pinTrace, pinEnv, pinErr](pinAcc{X: 4}) },
			func(*pinTracer) pinSR[pinAcc] { return gOf(pinAcc{X: 4}) })
	})
	for sn, start := range starts {
		for kn, k := range ks {
			t.Run("Bind/"+sn+"/k="+kn, func(t *testing.T) {
				runBoth(t,
					func(tr *pinTracer) pinSR[pinAcc] { return SRIOE.Bind(pinSetX, k(tr))(start(tr)) },
					func(tr *pinTracer) pinSR[pinAcc] {
						return INTC.Bind(gChain[pinAcc, pinAcc], gMap[int, pinAcc], pinSetX, k(tr))(start(tr))
					})
			})
			t.Run("ApS/"+sn+"/fa="+kn, func(t *testing.T) {
				runBoth(t,
					func(tr *pinTracer) pinSR[pinAcc] { return SRIOE.ApS(pinSetX, k(tr)(pinAcc{X: 6}))(start(tr)) },
					func(tr *pinTracer) pinSR[pinAcc] {
						return INTA.ApS(gAp[int, pinAcc], gMap[pinAcc, func(int) pinAcc], pinSetX, k(tr)(pinAcc{X: 6}))(start(tr))
					})
			})
		}
		t.Run("Let/"+sn, func(t *testing.T) {
			f := func(s pinAcc) string { return strconv.Itoa(s.X * 3) }
			runBoth(t,
				func(tr *pinTracer) pinSR[pinAcc] { return SRIOE.Let[pinTrace, pinEnv, pinErr](pinSetY, f)(start(tr)) },
				func(tr *pinTracer) pinSR[pinAcc] { return INTF.Let(gMap[pinAcc, pinAcc], pinSetY, f)(start(tr)) })
		})
		t.Run("LetTo/"+sn, func(t *testing.T) {
			runBoth(t,
				func(tr *pinTracer) pinSR[pinAcc] {
					return SRIOE.LetTo[pinTrace, pinEnv, pinErr](pinSetY, "y")(start(tr))
				},
				func(tr *pinTracer) pinSR[pinAcc] { return INTF.LetTo(gMap[pinAcc, pinAcc], pinSetY, "y")(start(tr)) })
		})
	}
	t.Run("BindTo", func(t *testing.T) {
		runInputs(t,
			func(_ *pinTracer, in pinSR[int]) pinSR[pinAcc] {
				return SRIOE.BindTo[pinTrace, pinEnv, pinErr](toAcc)(in)
			},
			func(_ *pinTracer, in pinSR[int]) pinSR[pinAcc] { return INTC.BindTo(gMap[int, pinAcc], toAcc)(in) })
	})
}
