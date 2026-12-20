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

package reader_test

// The operations of Reader are written as direct closures for speed. These
// tests pin every one of them to the generic derivation from reader/generic
// and the type classes in internal/, so that the two cannot drift apart:
// same results and the same order in which the readers are applied.

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	R "github.com/IBM/fp-go/v2/reader"
	G "github.com/IBM/fp-go/v2/reader/generic"
	"github.com/stretchr/testify/assert"
)

// tracer records the order in which traced readers are applied.
type tracer struct{ log []string }

func (t *tracer) rd(name string, a int) R.Reader[int, int] {
	return func(r int) int {
		t.log = append(t.log, name)
		return a + r
	}
}

// runBoth runs the fused and the generic version against fresh tracers for
// several environments and compares results and application order.
func runBoth[A any](t *testing.T, build func(tr *tracer) R.Reader[int, A], generic func(tr *tracer) R.Reader[int, A]) {
	t.Helper()
	for _, env := range []int{0, 1, 7} {
		tf, tg := &tracer{}, &tracer{}
		assert.Equal(t, generic(tg)(env), build(tf)(env))
		assert.Equal(t, tg.log, tf.log)
	}
}

type pinState struct {
	X int
	Y int
}

func pinSetX(x int) func(pinState) pinState {
	return func(s pinState) pinState { s.X = x; return s }
}

func TestFusedLaws_Functor(t *testing.T) {
	t.Run("MonadMap", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) R.Reader[int, string] { return R.MonadMap(tr.rd("fa", 1), strconv.Itoa) },
			func(tr *tracer) R.Reader[int, string] {
				return G.MonadMap[R.Reader[int, int], R.Reader[int, string]](tr.rd("fa", 1), strconv.Itoa)
			})
	})
	t.Run("Map", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) R.Reader[int, string] { return R.Map[int](strconv.Itoa)(tr.rd("fa", 1)) },
			func(tr *tracer) R.Reader[int, string] {
				return G.Map[R.Reader[int, int], R.Reader[int, string]](strconv.Itoa)(tr.rd("fa", 1))
			})
	})
	t.Run("Flap", func(t *testing.T) {
		mul := F.Curry2(func(a, b int) int { return a * b })
		runBoth(t,
			func(tr *tracer) R.Reader[int, int] { return R.Flap[int, int](3)(R.Map[int](mul)(tr.rd("fab", 2))) },
			func(tr *tracer) R.Reader[int, int] {
				return INTF.Flap(R.Map[int, func(int) int, int], 3)(R.Map[int](mul)(tr.rd("fab", 2)))
			})
	})
}

func TestFusedLaws_Chain(t *testing.T) {
	k := func(tr *tracer) R.Kleisli[int, int, string] {
		return func(a int) R.Reader[int, string] { return R.Map[int](strconv.Itoa)(tr.rd("k", a)) }
	}
	t.Run("MonadChain", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) R.Reader[int, string] { return R.MonadChain(tr.rd("fa", 1), k(tr)) },
			func(tr *tracer) R.Reader[int, string] { return G.MonadChain(tr.rd("fa", 1), k(tr)) })
	})
	t.Run("Chain", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) R.Reader[int, string] { return R.Chain(k(tr))(tr.rd("fa", 1)) },
			func(tr *tracer) R.Reader[int, string] {
				return G.Chain[R.Reader[int, int]](k(tr))(tr.rd("fa", 1))
			})
	})
}

func TestFusedLaws_Apply(t *testing.T) {
	add := F.Curry2(func(a, b int) int { return a*10 + b })
	t.Run("MonadAp", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) R.Reader[int, int] {
				return R.MonadAp(R.Map[int](add)(tr.rd("fab", 1)), tr.rd("fa", 2))
			},
			func(tr *tracer) R.Reader[int, int] {
				return G.MonadAp[R.Reader[int, int], R.Reader[int, int]](R.Map[int](add)(tr.rd("fab", 1)), tr.rd("fa", 2))
			})
	})
	t.Run("Ap", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) R.Reader[int, int] {
				return R.Ap[int](tr.rd("fa", 2))(R.Map[int](add)(tr.rd("fab", 1)))
			},
			func(tr *tracer) R.Reader[int, int] {
				return G.Ap[R.Reader[int, int], R.Reader[int, int], R.Reader[int, func(int) int]](tr.rd("fa", 2))(R.Map[int](add)(tr.rd("fab", 1)))
			})
	})
}

func TestFusedLaws_Bind(t *testing.T) {
	k := func(tr *tracer) func(pinState) R.Reader[int, int] {
		return func(s pinState) R.Reader[int, int] { return tr.rd("k", s.Y+5) }
	}
	start := func(tr *tracer) R.Reader[int, pinState] {
		return R.Map[int](func(y int) pinState { return pinState{Y: y} })(tr.rd("fs", 1))
	}
	t.Run("Bind", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) R.Reader[int, pinState] { return R.Bind(pinSetX, k(tr))(start(tr)) },
			func(tr *tracer) R.Reader[int, pinState] {
				return INTC.Bind(R.Chain[int, pinState, pinState], R.Map[int, int, pinState], pinSetX, k(tr))(start(tr))
			})
	})
	t.Run("Let", func(t *testing.T) {
		f := func(s pinState) int { return s.Y * 3 }
		runBoth(t,
			func(tr *tracer) R.Reader[int, pinState] { return R.Let[int](pinSetX, f)(start(tr)) },
			func(tr *tracer) R.Reader[int, pinState] {
				return INTF.Let(R.Map[int, pinState, pinState], pinSetX, f)(start(tr))
			})
	})
	t.Run("LetTo", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) R.Reader[int, pinState] { return R.LetTo[int](pinSetX, 9)(start(tr)) },
			func(tr *tracer) R.Reader[int, pinState] {
				return INTF.LetTo(R.Map[int, pinState, pinState], pinSetX, 9)(start(tr))
			})
	})
	t.Run("BindTo", func(t *testing.T) {
		toState := func(y int) pinState { return pinState{Y: y} }
		runBoth(t,
			func(tr *tracer) R.Reader[int, pinState] { return R.BindTo[int](toState)(tr.rd("fa", 1)) },
			func(tr *tracer) R.Reader[int, pinState] {
				return INTC.BindTo(R.Map[int, int, pinState], toState)(tr.rd("fa", 1))
			})
	})
	t.Run("ApS", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) R.Reader[int, pinState] { return R.ApS(pinSetX, tr.rd("fa", 4))(start(tr)) },
			func(tr *tracer) R.Reader[int, pinState] {
				return INTA.ApS(R.Ap[pinState, int, int], R.Map[int, pinState, func(int) pinState], pinSetX, tr.rd("fa", 4))(start(tr))
			})
	})
}

func TestFusedLaws_Traverse(t *testing.T) {
	for _, in := range [][]int{nil, {}, {1}, {1, 2, 3, 4, 5}} {
		f := func(tr *tracer) R.Kleisli[int, int, string] {
			return func(a int) R.Reader[int, string] { return R.Map[int](strconv.Itoa)(tr.rd(strconv.Itoa(a), a*2)) }
		}
		runBoth(t,
			func(tr *tracer) R.Reader[int, []string] { return R.TraverseArray(f(tr))(in) },
			func(tr *tracer) R.Reader[int, []string] {
				return INTAR.Traverse[[]int](R.Of[int, []string], R.Map[int, []string, func(string) []string], R.Ap[[]string, int, string], f(tr))(in)
			})
		runBoth(t,
			func(tr *tracer) R.Reader[int, []string] { return R.MonadTraverseArray(in, f(tr)) },
			func(tr *tracer) R.Reader[int, []string] {
				return G.MonadTraverseArray[R.Reader[int, string], R.Reader[int, []string]](in, f(tr))
			})
		runBoth(t,
			func(tr *tracer) R.Reader[int, []string] {
				return R.TraverseArrayWithIndex(func(i, a int) R.Reader[int, string] { return f(tr)(a + i) })(in)
			},
			func(tr *tracer) R.Reader[int, []string] {
				return G.TraverseArrayWithIndex[R.Reader[int, string], R.Reader[int, []string], []int](func(i, a int) R.Reader[int, string] { return f(tr)(a + i) })(in)
			})
	}
}

func TestFusedLaws_TraverseBuildTime(t *testing.T) {
	t.Run("f is applied when the traversal is built", func(t *testing.T) {
		calls := 0
		f := func(a int) R.Reader[int, int] { calls++; return R.Of[int](a) }
		m := R.TraverseArray(f)([]int{1, 2, 3})
		assert.Equal(t, 3, calls)
		m(0)
		m(0)
		assert.Equal(t, 3, calls)
	})
	t.Run("SequenceArray snapshots its input", func(t *testing.T) {
		in := []R.Reader[int, int]{R.Of[int](1), R.Of[int](2)}
		m := R.SequenceArray(in)
		in[0] = R.Of[int](9)
		assert.Equal(t, []int{1, 2}, m(0))
	})
	t.Run("each run returns a fresh slice", func(t *testing.T) {
		m := R.SequenceArray([]R.Reader[int, int]{R.Ask[int]()})
		a := m(1)
		b := m(2)
		assert.Equal(t, []int{1}, a)
		assert.Equal(t, []int{2}, b)
	})
}
