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

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	ET "github.com/IBM/fp-go/v2/internal/eithert"
	"github.com/IBM/fp-go/v2/internal/readert"
	"github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerio"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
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

// generic derivations: eithert instantiated with readerio

func gOf[A any](a A) pinRIOE[A] {
	return ET.Right(readerio.Of[pinEnv, pinE[A]], a)
}

func gLeft[A any](e pinErr) pinRIOE[A] {
	return ET.Left(readerio.Of[pinEnv, pinE[A]], e)
}

func gFromIOEither[A any](ma IOE.IOEither[pinErr, A]) pinRIOE[A] {
	return reader.Of[pinEnv](ma)
}

func gFromIO[A any](ma io.IO[A]) pinRIOE[A] {
	return gFromIOEither(IOE.RightIO[pinErr](ma))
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
}

// traced Kleisli arrows into the other kinds, all fail (or return None) for
// inputs > 100

func (tr *pinTracer) liok(name string) func(pinErr) io.IO[int] {
	return func(e pinErr) io.IO[int] {
		tr.add("call:" + name + ":" + e)
		return tr.io(name, len(e))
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
}

func TestFusedLaws_Bracket(t *testing.T) {
}

func TestFusedLaws_WithResource(t *testing.T) {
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
