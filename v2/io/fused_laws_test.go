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

package io_test

// The derived operations of IO are fused into single closures for speed.
// These tests pin every fused implementation to the generic derivation from
// the type classes in internal/, so that the two cannot drift apart: same
// results and the same order of effects.

import (
	"strconv"
	"testing"
	"time"

	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	io "github.com/IBM/fp-go/v2/io"
	"github.com/stretchr/testify/assert"
)

// tracer records the order in which traced effects run.
type tracer struct{ log []string }

func (t *tracer) io(name string, a int) io.IO[int] {
	return func() int {
		t.log = append(t.log, name)
		return a
	}
}

// runBoth runs the fused and the generic version against fresh tracers and
// compares results and effect order.
func runBoth[A any](t *testing.T, build func(tr *tracer) io.IO[A], generic func(tr *tracer) io.IO[A]) {
	t.Helper()
	tf, tg := &tracer{}, &tracer{}
	assert.Equal(t, generic(tg)(), build(tf)())
	assert.Equal(t, tg.log, tf.log)
}

type pinState struct {
	X int
	Y int
}

func pinSetX(x int) func(pinState) pinState {
	return func(s pinState) pinState { s.X = x; return s }
}

func TestFusedLaws_Chain(t *testing.T) {
	t.Run("ChainFirst", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) io.IO[int] {
				return io.ChainFirst(func(a int) io.IO[string] {
					return io.Map(strconv.Itoa)(tr.io("k", a+1))
				})(tr.io("fa", 1))
			},
			func(tr *tracer) io.IO[int] {
				return INTC.ChainFirst(io.Chain[int, int], io.Map[string, int], func(a int) io.IO[string] {
					return io.Map(strconv.Itoa)(tr.io("k", a+1))
				})(tr.io("fa", 1))
			})
	})
	t.Run("MonadChainFirst", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) io.IO[int] {
				return io.MonadChainFirst(tr.io("fa", 1), func(a int) io.IO[int] { return tr.io("k", a) })
			},
			func(tr *tracer) io.IO[int] {
				return INTC.MonadChainFirst(io.MonadChain[int, int], io.MonadMap[int, int], tr.io("fa", 1), func(a int) io.IO[int] { return tr.io("k", a) })
			})
	})
	t.Run("ChainTo", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) io.IO[int] { return io.ChainTo[int](tr.io("fb", 2))(tr.io("fa", 1)) },
			func(tr *tracer) io.IO[int] { return io.Chain(F.Constant1[int](tr.io("fb", 2)))(tr.io("fa", 1)) })
	})
	t.Run("MapTo", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) io.IO[int] { return io.MapTo[int](7)(tr.io("fa", 1)) },
			func(tr *tracer) io.IO[int] { return io.Map(F.Constant1[int](7))(tr.io("fa", 1)) })
	})
	t.Run("Flap", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) io.IO[int] {
				return io.Flap[int](3)(io.Map(F.Curry2(func(a, b int) int { return a * b }))(tr.io("fab", 2)))
			},
			func(tr *tracer) io.IO[int] {
				return INTF.Flap(io.Map[func(int) int, int], 3)(io.Map(F.Curry2(func(a, b int) int { return a * b }))(tr.io("fab", 2)))
			})
	})
}

func TestFusedLaws_Apply(t *testing.T) {
	add := F.Curry2(func(a, b int) int { return a*10 + b })
	t.Run("ApSeq", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) io.IO[int] { return io.ApSeq[int](tr.io("fa", 2))(io.Map(add)(tr.io("fab", 1))) },
			func(tr *tracer) io.IO[int] {
				return io.Chain(func(f func(int) int) io.IO[int] { return io.Map(f)(tr.io("fa", 2)) })(io.Map(add)(tr.io("fab", 1)))
			})
	})
	// the parallel variants run their effects concurrently, so only the
	// results are compared
	t.Run("ApFirst", func(t *testing.T) {
		assert.Equal(t,
			INTA.ApFirst(io.Ap[int, int], io.Map[int, func(int) int], io.Of(2))(io.Of(1))(),
			io.ApFirst[int](io.Of(2))(io.Of(1))())
	})
	t.Run("ApSecond", func(t *testing.T) {
		assert.Equal(t,
			INTA.ApSecond(io.Ap[int, int], io.Map[int, func(int) int], io.Of(2))(io.Of(1))(),
			io.ApSecond[int](io.Of(2))(io.Of(1))())
	})
	// a sequential implementation would make each side wait for the other
	// until the timeout, so true proves that both effects run concurrently
	t.Run("ApPar runs both effects concurrently", func(t *testing.T) {
		left, right := make(chan F.Void), make(chan F.Void)
		meet := func(mine, other chan F.Void) bool {
			close(mine)
			select {
			case <-other:
				return true
			case <-time.After(5 * time.Second):
				return false
			}
		}
		fab := func() func(bool) bool {
			met := meet(left, right)
			return func(o bool) bool { return met && o }
		}
		fa := func() bool { return meet(right, left) }
		assert.True(t, io.MonadApPar(fab, fa)())
	})
}

func TestFusedLaws_Bind(t *testing.T) {
	k := func(tr *tracer) func(pinState) io.IO[int] {
		return func(s pinState) io.IO[int] { return tr.io("k", s.Y+5) }
	}
	t.Run("Bind", func(t *testing.T) {
		runBoth(t,
			func(tr *tracer) io.IO[pinState] { return io.Bind(pinSetX, k(tr))(io.Of(pinState{Y: 1})) },
			func(tr *tracer) io.IO[pinState] {
				return INTC.Bind(io.Chain[pinState, pinState], io.Map[int, pinState], pinSetX, k(tr))(io.Of(pinState{Y: 1}))
			})
	})
	t.Run("Let", func(t *testing.T) {
		f := func(s pinState) int { return s.Y * 3 }
		assert.Equal(t,
			INTF.Let(io.Map[pinState, pinState], pinSetX, f)(io.Of(pinState{Y: 2}))(),
			io.Let(pinSetX, f)(io.Of(pinState{Y: 2}))())
	})
	t.Run("LetTo", func(t *testing.T) {
		assert.Equal(t,
			INTF.LetTo(io.Map[pinState, pinState], pinSetX, 9)(io.Of(pinState{}))(),
			io.LetTo(pinSetX, 9)(io.Of(pinState{}))())
	})
	t.Run("ApS", func(t *testing.T) {
		assert.Equal(t,
			INTA.ApS(io.Ap[pinState, int], io.Map[pinState, func(int) pinState], pinSetX, io.Of(4))(io.Of(pinState{Y: 1}))(),
			io.ApS(pinSetX, io.Of(4))(io.Of(pinState{Y: 1}))())
	})
}

func TestFusedLaws_Traverse(t *testing.T) {
	f := func(a int) io.IO[string] { return io.Of(strconv.Itoa(a * 2)) }
	for _, in := range [][]int{nil, {}, {1}, {1, 2, 3, 4, 5}} {
		generic := INTAR.Traverse[[]int](io.Of[[]string], io.Map[[]string, func(string) []string], io.Ap[[]string, string], f)(in)()
		assert.Equal(t, generic, io.TraverseArray(f)(in)())
		assert.Equal(t, generic, io.TraverseArraySeq(f)(in)())
		assert.Equal(t, generic, io.TraverseArrayWithIndex(func(_ int, a int) io.IO[string] { return f(a) })(in)())
		assert.Equal(t, generic, io.TraverseArrayWithIndexSeq(func(_ int, a int) io.IO[string] { return f(a) })(in)())
	}
}

func TestFusedLaws_TraverseBuildTime(t *testing.T) {
	t.Run("f is applied when the traversal is built", func(t *testing.T) {
		calls := 0
		f := func(a int) io.IO[int] { calls++; return io.Of(a) }
		m := io.TraverseArray(f)([]int{1, 2, 3})
		assert.Equal(t, 3, calls)
		m()
		m()
		assert.Equal(t, 3, calls)
	})
	t.Run("SequenceArray snapshots its input", func(t *testing.T) {
		in := []io.IO[int]{io.Of(1), io.Of(2)}
		m := io.SequenceArray(in)
		in[0] = io.Of(9)
		assert.Equal(t, []int{1, 2}, m())
	})
}
