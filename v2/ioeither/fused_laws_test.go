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

package ioeither_test

// The operations of IOEither are fused into single closures for speed. These
// tests pin every fused implementation to the generic derivation from the
// transformers and type classes in internal/, instantiated with io, so that
// the two cannot drift apart: same results and, where the effects run
// sequentially, the same order of effects, for Right and Left inputs.

import (
	"fmt"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	ET "github.com/IBM/fp-go/v2/internal/eithert"
	INTR "github.com/IBM/fp-go/v2/internal/record"
	"github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	TR "github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

type (
	pinE          = E.Either[string, int]
	pinIOE[A any] = IOE.IOEither[string, A]
)

// tracer records the order in which traced effects run.
type tracer struct{ log []string }

func (t *tracer) ioe(name string, e pinE) pinIOE[int] {
	return func() pinE {
		t.log = append(t.log, name)
		return e
	}
}

// k is a traced Kleisli arrow that fails for odd inputs > 100.
func (t *tracer) k(name string) func(int) pinIOE[int] {
	return func(a int) pinIOE[int] {
		if a > 100 && a%2 == 1 {
			return t.ioe(name, E.Left[int](fmt.Sprintf("%s:%d", name, a)))
		}
		return t.ioe(name, E.Right[string](a+1))
	}
}

// pinInputs are the Right and Left inputs every law is checked against.
var pinInputs = []pinE{E.Right[string](1), E.Right[string](101), E.Left[int]("e")}

// runBoth runs the fused and the generic version against fresh tracers and
// compares results and effect order.
func runBoth[A any](t *testing.T, fused, generic func(tr *tracer) func() A) {
	t.Helper()
	tf, tg := &tracer{}, &tracer{}
	assert.Equal(t, generic(tg)(), fused(tf)())
	assert.Equal(t, tg.log, tf.log)
}

// forInputs runs a law for every input of pinInputs.
func forInputs(t *testing.T, name string, law func(t *testing.T, in pinE)) {
	t.Run(name, func(t *testing.T) {
		for _, in := range pinInputs {
			law(t, in)
		}
	})
}

func TestFusedLaws_Constructors(t *testing.T) {
	assert.Equal(t, ET.Left(io.MonadOf[pinE], "e")(), IOE.Left[int]("e")())
	assert.Equal(t, ET.Right(io.MonadOf[pinE], 1)(), IOE.Right[string](1)())
	assert.Equal(t, ET.Right(io.MonadOf[pinE], 1)(), IOE.Of[string](1)())
	assert.Equal(t, ET.Right(io.MonadOf[pinE], 1)(), IOE.MonadOf[string](1)())
	assert.Equal(t, ET.Right(io.MonadOf[pinE], 1)(), IOE.Do[string](1)())
}

func TestFusedLaws_Functor(t *testing.T) {
	inc := func(a int) int { return a + 1 }
	forInputs(t, "Map", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.Map[string](inc)(tr.ioe("fa", in)) },
			func(tr *tracer) func() pinE {
				return ET.MonadMap(io.MonadMap[pinE, pinE], tr.ioe("fa", in), inc)
			})
	})
}

func TestFusedLaws_Chain(t *testing.T) {
	forInputs(t, "Chain", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.Chain(tr.k("k"))(tr.ioe("fa", in)) },
			func(tr *tracer) func() pinE {
				return ET.MonadChain(io.MonadChain[pinE, pinE], io.Of[pinE], tr.ioe("fa", in), tr.k("k"))
			})
	})
}

func TestFusedLaws_Apply(t *testing.T) {
	add := F.Curry2(func(a, b int) int { return a*10 + b })
	pairs := [][2]pinE{}
	for _, a := range pinInputs {
		for _, b := range pinInputs {
			pairs = append(pairs, [2]pinE{a, b})
		}
	}
	t.Run("ApSeq", func(t *testing.T) {
		for _, p := range pairs {
			runBoth(t,
				func(tr *tracer) func() pinE {
					return IOE.ApSeq[int](tr.ioe("fa", p[1]))(IOE.Map[string](add)(tr.ioe("fab", p[0])))
				},
				func(tr *tracer) func() pinE {
					return ET.MonadAp(io.MonadApSeq[pinE, pinE], io.MonadMap[E.Either[string, func(int) int], func(pinE) pinE],
						IOE.Map[string](add)(tr.ioe("fab", p[0])), tr.ioe("fa", p[1]))
				})
		}
	})
	// the parallel variants run their effects concurrently, so only the
	// results are compared
	t.Run("ApPar", func(t *testing.T) {
		for _, p := range pairs {
			generic := ET.MonadAp(io.MonadApPar[pinE, pinE], io.MonadMap[E.Either[string, func(int) int], func(pinE) pinE],
				IOE.MonadMap(IOE.FromEither(p[0]), add), IOE.FromEither(p[1]))()
			assert.Equal(t, generic, IOE.Ap[int](IOE.FromEither(p[1]))(IOE.MonadMap(IOE.FromEither(p[0]), add))())
			assert.Equal(t, generic, IOE.ApPar[int](IOE.FromEither(p[1]))(IOE.MonadMap(IOE.FromEither(p[0]), add))())
			assert.Equal(t, generic, IOE.MonadApSeq(IOE.MonadMap(IOE.FromEither(p[0]), add), IOE.FromEither(p[1]))())
		}
	})
}

func TestFusedLaws_WithResource(t *testing.T) {
	onRelease := func(tr *tracer, fail bool) func(int) pinIOE[int] {
		return func(a int) pinIOE[int] {
			if fail {
				return tr.ioe("release", E.Left[int]("release"))
			}
			return tr.ioe("release", E.Right[string](a))
		}
	}
	// the previous implementation: Bracket with a release that replaces a
	// release error by the error of a failed operation
	generic := func(onCreate pinIOE[int], onRelease func(int) pinIOE[int]) func(func(int) pinIOE[int]) pinIOE[int] {
		release := func(r int, res pinE) pinIOE[int] {
			rel := onRelease(r)
			if E.IsRight(res) {
				return rel
			}
			_, e := E.Unwrap(res)
			return IOE.MonadMapLeft(rel, func(string) string { return e })
		}
		return F.Bind13of3(IOE.Bracket[string, int, int, int])(onCreate, release)
	}
	for _, acq := range pinInputs {
		for _, fail := range []bool{false, true} {
			runBoth(t,
				func(tr *tracer) func() pinE {
					return IOE.WithResource[int](tr.ioe("create", acq), onRelease(tr, fail))(tr.k("use"))
				},
				func(tr *tracer) func() pinE {
					return generic(tr.ioe("create", acq), onRelease(tr, fail))(tr.k("use"))
				})
		}
	}
}

func TestFusedLaws_TailRec(t *testing.T) {
	k := func(n int) pinIOE[TR.Trampoline[int, int]] {
		if n == 3 {
			return IOE.Left[TR.Trampoline[int, int]]("three")
		}
		if n <= 0 {
			return IOE.Of[string](TR.Land[int](n))
		}
		return IOE.Of[string](TR.Bounce[int](n - 1))
	}
	assert.Equal(t, E.Right[string](0), IOE.TailRec(k)(2)())
	assert.Equal(t, E.Left[int]("three"), IOE.TailRec(k)(10)())
}

func TestFusedLaws_Traverse(t *testing.T) {
	inputs := [][]int{nil, {}, {1}, {1, 2, 3, 4, 5}, {1, 101, 3, 103, 5}}
	for _, in := range inputs {
		runBoth(t,
			func(tr *tracer) func() E.Either[string, []int] { return IOE.TraverseArraySeq(tr.k("k"))(in) },
			func(tr *tracer) func() E.Either[string, []int] {
				return INTAR.Traverse[[]int](IOE.Of[string, []int], IOE.Map[string, []int, func(int) []int], IOE.ApSeq[[]int, string, int], tr.k("k"))(in)
			})
		runBoth(t,
			func(tr *tracer) func() E.Either[string, []int] {
				return IOE.TraverseArrayWithIndexSeq(func(i, a int) pinIOE[int] { return tr.k("k")(a + i) })(in)
			},
			func(tr *tracer) func() E.Either[string, []int] {
				return INTAR.TraverseWithIndex[[]int](IOE.Of[string, []int], IOE.Map[string, []int, func(int) []int], IOE.ApSeq[[]int, string, int],
					func(i, a int) pinIOE[int] { return tr.k("k")(a + i) })(in)
			})
		f := func(a int) pinIOE[int] { return (&tracer{}).k("k")(a) }
		generic := INTAR.Traverse[[]int](IOE.Of[string, []int], IOE.Map[string, []int, func(int) []int], IOE.Ap[[]int, string, int], f)(in)()
		assert.Equal(t, generic, IOE.TraverseArray(f)(in)())
		assert.Equal(t, generic, IOE.TraverseArrayPar(f)(in)())
		assert.Equal(t, generic, IOE.TraverseArrayWithIndex(func(_ int, a int) pinIOE[int] { return f(a) })(in)())
		assert.Equal(t, generic, IOE.TraverseArrayWithIndexPar(func(_ int, a int) pinIOE[int] { return f(a) })(in)())
		fs := make([]pinIOE[int], len(in))
		for i, a := range in {
			fs[i] = f(a)
		}
		assert.Equal(t, generic, IOE.SequenceArray(fs)())
		assert.Equal(t, generic, IOE.SequenceArrayPar(fs)())
		assert.Equal(t, generic, IOE.SequenceArraySeq(fs)())
	}
}

func TestFusedLaws_TraverseRecord(t *testing.T) {
	inputs := []map[string]int{nil, {}, {"a": 1}, {"a": 1, "b": 2, "c": 3}, {"a": 101, "b": 2, "c": 3}}
	f := func(a int) pinIOE[int] { return (&tracer{}).k("k")(a) }
	fk := func(k string, a int) pinIOE[int] { return f(a + len(k)) }
	for _, in := range inputs {
		gen := INTR.Traverse[map[string]int](IOE.Of[string, map[string]int], IOE.Map[string, map[string]int, func(int) map[string]int], IOE.Ap[map[string]int, string, int], f)(in)()
		assert.Equal(t, gen, IOE.TraverseRecord[string](f)(in)())
		assert.Equal(t, gen, IOE.TraverseRecordPar[string](f)(in)())
		assert.Equal(t, gen, IOE.TraverseRecordSeq[string](f)(in)())
		genk := INTR.TraverseWithIndex[map[string]int](IOE.Of[string, map[string]int], IOE.Map[string, map[string]int, func(int) map[string]int], IOE.Ap[map[string]int, string, int], fk)(in)()
		assert.Equal(t, genk, IOE.TraverseRecordWithIndex(fk)(in)())
		assert.Equal(t, genk, IOE.TraverseRecordWithIndexPar(fk)(in)())
		assert.Equal(t, genk, IOE.TraverseRecordWithIndexSeq(fk)(in)())
		fs := make(map[string]pinIOE[int], len(in))
		for k, a := range in {
			fs[k] = f(a)
		}
		assert.Equal(t, gen, IOE.SequenceRecord(fs)())
		assert.Equal(t, gen, IOE.SequenceRecordPar(fs)())
		assert.Equal(t, gen, IOE.SequenceRecordSeq(fs)())
	}
}

func TestFusedLaws_TraverseBuildTime(t *testing.T) {
	t.Run("f is applied when the traversal is built", func(t *testing.T) {
		calls := 0
		f := func(a int) pinIOE[int] { calls++; return IOE.Of[string](a) }
		m := IOE.TraverseArray(f)([]int{1, 2, 3})
		r := IOE.TraverseRecordSeq[string](f)(map[string]int{"a": 1})
		assert.Equal(t, 4, calls)
		m()
		m()
		r()
		assert.Equal(t, 4, calls)
	})
	t.Run("SequenceArray snapshots its input", func(t *testing.T) {
		in := []pinIOE[int]{IOE.Of[string](1), IOE.Of[string](2)}
		m := IOE.SequenceArray(in)
		s := IOE.SequenceArraySeq(in)
		in[0] = IOE.Of[string](9)
		assert.Equal(t, E.Right[string]([]int{1, 2}), m())
		assert.Equal(t, E.Right[string]([]int{1, 2}), s())
	})
	t.Run("SequenceRecord snapshots its input", func(t *testing.T) {
		in := map[string]pinIOE[int]{"a": IOE.Of[string](1)}
		m := IOE.SequenceRecord(in)
		in["a"] = IOE.Of[string](9)
		assert.Equal(t, E.Right[string](map[string]int{"a": 1}), m())
	})
}
