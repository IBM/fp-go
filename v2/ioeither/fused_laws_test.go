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
	"strconv"
	"sync/atomic"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	BR "github.com/IBM/fp-go/v2/internal/bracket"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	ET "github.com/IBM/fp-go/v2/internal/eithert"
	FE "github.com/IBM/fp-go/v2/internal/fromeither"
	FI "github.com/IBM/fp-go/v2/internal/fromio"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	INTR "github.com/IBM/fp-go/v2/internal/record"
	"github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	O "github.com/IBM/fp-go/v2/option"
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

func (t *tracer) io(name string, a int) io.IO[int] {
	return func() int {
		t.log = append(t.log, name)
		return a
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

type pinState struct {
	X int
	Y int
}

func pinSetX(x int) func(pinState) pinState {
	return func(s pinState) pinState { s.X = x; return s }
}

func TestFusedLaws_Constructors(t *testing.T) {
	assert.Equal(t, ET.Left(io.MonadOf[pinE], "e")(), IOE.Left[int]("e")())
	assert.Equal(t, ET.Right(io.MonadOf[pinE], 1)(), IOE.Right[string](1)())
	assert.Equal(t, ET.Right(io.MonadOf[pinE], 1)(), IOE.Of[string](1)())
	assert.Equal(t, ET.Right(io.MonadOf[pinE], 1)(), IOE.MonadOf[string](1)())
	assert.Equal(t, ET.Right(io.MonadOf[pinE], 1)(), IOE.Do[string](1)())
	runBoth(t,
		func(tr *tracer) func() pinE { return IOE.LeftIO[int](io.Map(strconv.Itoa)(tr.io("ml", 3))) },
		func(tr *tracer) func() pinE {
			return ET.LeftF(io.MonadMap[string, pinE], io.Map(strconv.Itoa)(tr.io("ml", 3)))
		})
	runBoth(t,
		func(tr *tracer) func() pinE { return IOE.RightIO[string](tr.io("mr", 3)) },
		func(tr *tracer) func() pinE { return ET.RightF(io.MonadMap[int, pinE], tr.io("mr", 3)) })
	runBoth(t,
		func(tr *tracer) func() pinE { return IOE.FromIO[string](tr.io("mr", 3)) },
		func(tr *tracer) func() pinE { return ET.RightF(io.MonadMap[int, pinE], tr.io("mr", 3)) })
	onNone := func() string { return "none" }
	for _, o := range []O.Option[int]{O.Some(1), O.None[int]()} {
		assert.Equal(t, FE.FromOption(IOE.FromEither[string, int], onNone)(o)(), IOE.FromOption[int](onNone)(o)())
	}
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
	forInputs(t, "MapTo", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.MapTo[string, int](7)(tr.ioe("fa", in)) },
			func(tr *tracer) func() pinE { return IOE.MonadMap(tr.ioe("fa", in), F.Constant1[int](7)) })
	})
	forInputs(t, "MapLeft", func(t *testing.T, in pinE) {
		f := func(e string) string { return e + "!" }
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.MapLeft[int](f)(tr.ioe("fa", in)) },
			func(tr *tracer) func() pinE {
				return ET.MonadMapLeft(io.MonadMap[pinE, pinE], tr.ioe("fa", in), f)
			})
	})
	forInputs(t, "BiMap", func(t *testing.T, in pinE) {
		f := func(e string) string { return e + "!" }
		runBoth(t,
			func(tr *tracer) func() E.Either[string, string] {
				return IOE.BiMap(f, strconv.Itoa)(tr.ioe("fa", in))
			},
			func(tr *tracer) func() E.Either[string, string] {
				return ET.MonadBiMap(io.MonadMap[pinE, E.Either[string, string]], tr.ioe("fa", in), f, strconv.Itoa)
			})
	})
	forInputs(t, "Flap", func(t *testing.T, in pinE) {
		fab := IOE.Map[string](F.Curry2(func(a, b int) int { return a*10 + b }))
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.Flap[string, int](3)(fab(tr.ioe("fab", in))) },
			func(tr *tracer) func() pinE {
				return INTF.MonadFlap(IOE.MonadMap[string, func(int) int, int], fab(tr.ioe("fab", in)), 3)
			})
	})
	forInputs(t, "Swap", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() E.Either[int, string] { return IOE.Swap(tr.ioe("fa", in)) },
			func(tr *tracer) func() E.Either[int, string] {
				return IOE.MonadFold(tr.ioe("fa", in), IOE.Right[int, string], IOE.Left[string, int])
			})
	})
	forInputs(t, "ToIOOption", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() O.Option[int] { return IOE.ToIOOption(tr.ioe("fa", in)) },
			func(tr *tracer) func() O.Option[int] {
				return io.MonadMap(tr.ioe("fa", in), E.ToOption[string, int])
			})
	})
	forInputs(t, "GetOrElseOf", func(t *testing.T, in pinE) {
		onLeft := func(e string) int { return len(e) }
		runBoth(t,
			func(tr *tracer) func() int { return IOE.GetOrElseOf(onLeft)(tr.ioe("fa", in)) },
			func(tr *tracer) func() int {
				return ET.GetOrElseOf(io.MonadChain[pinE, int], io.MonadOf[int], onLeft)(tr.ioe("fa", in))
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
	forInputs(t, "ChainFirst", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.ChainFirst(tr.k("k"))(tr.ioe("fa", in)) },
			func(tr *tracer) func() pinE {
				return INTC.MonadChainFirst(IOE.MonadChain[string, int, int], IOE.MonadMap[string, int, int], tr.ioe("fa", in), tr.k("k"))
			})
	})
	forInputs(t, "ChainTo", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE {
				return IOE.ChainTo[int](tr.ioe("fb", E.Right[string](9)))(tr.ioe("fa", in))
			},
			func(tr *tracer) func() pinE {
				return IOE.MonadChain(tr.ioe("fa", in), F.Constant1[int](tr.ioe("fb", E.Right[string](9))))
			})
	})
	forInputs(t, "Flatten", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.Flatten(IOE.Map[string](tr.k("k"))(tr.ioe("fa", in))) },
			func(tr *tracer) func() pinE {
				return IOE.MonadChain(IOE.Map[string](tr.k("k"))(tr.ioe("fa", in)), F.Identity[pinIOE[int]])
			})
	})
	ek := func(a int) pinE {
		if a > 100 {
			return E.Left[int]("big")
		}
		return E.Right[string](a * 2)
	}
	forInputs(t, "ChainEitherK", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.ChainEitherK(ek)(tr.ioe("fa", in)) },
			func(tr *tracer) func() pinE {
				return FE.MonadChainEitherK(IOE.MonadChain[string, int, int], IOE.FromEither[string, int], tr.ioe("fa", in), ek)
			})
	})
	forInputs(t, "ChainFirstEitherK", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.ChainFirstEitherK(ek)(tr.ioe("fa", in)) },
			func(tr *tracer) func() pinE {
				return FE.MonadChainFirstEitherK(IOE.MonadChain[string, int, int], IOE.MonadMap[string, int, int], IOE.FromEither[string, int], tr.ioe("fa", in), ek)
			})
	})
	ok := func(tr *tracer) func(int) io.IO[int] {
		return func(a int) io.IO[int] { return tr.io("iok", a*3) }
	}
	forInputs(t, "ChainIOK", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.ChainIOK[string](ok(tr))(tr.ioe("fa", in)) },
			func(tr *tracer) func() pinE {
				return FI.MonadChainIOK(IOE.MonadChain[string, int, int], IOE.FromIO[string, int], tr.ioe("fa", in), ok(tr))
			})
	})
	forInputs(t, "ChainFirstIOK", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.ChainFirstIOK[string](ok(tr))(tr.ioe("fa", in)) },
			func(tr *tracer) func() pinE {
				return FI.MonadChainFirstIOK(IOE.MonadChain[string, int, int], IOE.MonadMap[string, int, int], IOE.FromIO[string, int], tr.ioe("fa", in), ok(tr))
			})
	})
	onNone := func() string { return "none" }
	optk := func(a int) O.Option[int] {
		if a > 100 {
			return O.None[int]()
		}
		return O.Some(a * 2)
	}
	forInputs(t, "ChainOptionK", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.ChainOptionK[int, int](onNone)(optk)(tr.ioe("fa", in)) },
			func(tr *tracer) func() pinE {
				return FE.ChainOptionK(IOE.MonadChain[string, int, int], IOE.FromEither[string, int], onNone)(optk)(tr.ioe("fa", in))
			})
	})
	lk := func(tr *tracer) func(string) pinIOE[int] {
		return func(e string) pinIOE[int] { return tr.ioe("lk", E.Left[int](e+"?")) }
	}
	forInputs(t, "ChainFirstLeft", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() pinE { return IOE.ChainFirstLeft[int](lk(tr))(tr.ioe("fa", in)) },
			func(tr *tracer) func() pinE {
				return ET.MonadChainFirstLeft(io.MonadChain[pinE, pinE], io.MonadMap[pinE, pinE], io.MonadOf[pinE], tr.ioe("fa", in), lk(tr))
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
	t.Run("ApFirst", func(t *testing.T) {
		for _, p := range pairs {
			assert.Equal(t,
				INTA.MonadApFirst(IOE.MonadAp[int, string, int], IOE.MonadMap[string, int, func(int) int], IOE.FromEither(p[0]), IOE.FromEither(p[1]))(),
				IOE.ApFirst[int](IOE.FromEither(p[1]))(IOE.FromEither(p[0]))())
		}
	})
	t.Run("ApSecond", func(t *testing.T) {
		for _, p := range pairs {
			assert.Equal(t,
				INTA.MonadApSecond(IOE.MonadAp[int, string, int], IOE.MonadMap[string, int, func(int) int], IOE.FromEither(p[0]), IOE.FromEither(p[1]))(),
				IOE.ApSecond[int](IOE.FromEither(p[1]))(IOE.FromEither(p[0]))())
		}
	})
	t.Run("ApS", func(t *testing.T) {
		for _, p := range pairs {
			s := IOE.MonadMap(IOE.FromEither(p[0]), func(y int) pinState { return pinState{Y: y} })
			assert.Equal(t,
				INTA.ApS(IOE.Ap[pinState, string, int], IOE.Map[string, pinState, func(int) pinState], pinSetX, IOE.FromEither(p[1]))(s)(),
				IOE.ApS(pinSetX, IOE.FromEither(p[1]))(s)())
		}
	})
}

func TestFusedLaws_Bind(t *testing.T) {
	k := func(tr *tracer) func(pinState) pinIOE[int] {
		return func(s pinState) pinIOE[int] { return tr.k("k")(s.Y) }
	}
	states := func(tr *tracer, in pinE) pinIOE[pinState] {
		return IOE.Map[string](func(y int) pinState { return pinState{Y: y} })(tr.ioe("fa", in))
	}
	forInputs(t, "Bind", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() E.Either[string, pinState] { return IOE.Bind(pinSetX, k(tr))(states(tr, in)) },
			func(tr *tracer) func() E.Either[string, pinState] {
				return INTC.Bind(IOE.Chain[string, pinState, pinState], IOE.Map[string, int, pinState], pinSetX, k(tr))(states(tr, in))
			})
	})
	forInputs(t, "Let", func(t *testing.T, in pinE) {
		f := func(s pinState) int { return s.Y * 3 }
		runBoth(t,
			func(tr *tracer) func() E.Either[string, pinState] { return IOE.Let[string](pinSetX, f)(states(tr, in)) },
			func(tr *tracer) func() E.Either[string, pinState] {
				return INTF.Let(IOE.Map[string, pinState, pinState], pinSetX, f)(states(tr, in))
			})
	})
	forInputs(t, "LetTo", func(t *testing.T, in pinE) {
		runBoth(t,
			func(tr *tracer) func() E.Either[string, pinState] {
				return IOE.LetTo[string](pinSetX, 9)(states(tr, in))
			},
			func(tr *tracer) func() E.Either[string, pinState] {
				return INTF.LetTo(IOE.Map[string, pinState, pinState], pinSetX, 9)(states(tr, in))
			})
	})
	forInputs(t, "BindTo", func(t *testing.T, in pinE) {
		setY := func(y int) pinState { return pinState{Y: y} }
		runBoth(t,
			func(tr *tracer) func() E.Either[string, pinState] { return IOE.BindTo[string](setY)(tr.ioe("fa", in)) },
			func(tr *tracer) func() E.Either[string, pinState] {
				return INTC.BindTo(IOE.Map[string, int, pinState], setY)(tr.ioe("fa", in))
			})
	})
}

func TestFusedLaws_Bracket(t *testing.T) {
	rel := func(tr *tracer, fail bool) func(int, pinE) pinIOE[int] {
		return func(a int, res pinE) pinIOE[int] {
			if fail {
				return tr.ioe("release", E.Left[int]("release"))
			}
			return tr.ioe("release", E.Right[string](a))
		}
	}
	for _, acq := range pinInputs {
		for _, fail := range []bool{false, true} {
			runBoth(t,
				func(tr *tracer) func() pinE {
					return IOE.Bracket(tr.ioe("acquire", acq), tr.k("use"), rel(tr, fail))
				},
				func(tr *tracer) func() pinE {
					return BR.MonadBracket[pinIOE[int], pinIOE[int], pinIOE[int], pinE, int, int](
						io.Of[pinE], IOE.MonadChain[string, int, int], io.MonadChain[pinE, pinE], IOE.MonadChain[string, int, int],
						tr.ioe("acquire", acq), tr.k("use"), rel(tr, fail))
				})
		}
	}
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

func TestFusedLaws_Memoize(t *testing.T) {
	counter := func(calls *atomic.Int32) pinIOE[int] {
		return func() pinE { return E.Right[string](int(calls.Add(1))) }
	}
	var cf, cg atomic.Int32
	fused, generic := IOE.Memoize(counter(&cf)), io.Memoize(counter(&cg))
	assert.Equal(t, int32(0), cf.Load(), "Memoize is lazy")
	assert.Equal(t, generic(), fused())
	assert.Equal(t, generic(), fused())
	assert.Equal(t, int32(1), cf.Load())
	assert.Equal(t, int32(1), cg.Load())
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
