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

package lazy_test

// Lazy delegates to the fused implementations of package io. These tests pin
// the operations to the generic derivation from the type classes in
// internal/ and pin which io variant is used: Ap is sequential (ApSeq),
// TraverseArray is the parallel io.TraverseArray.

import (
	"strconv"
	"testing"

	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/io"
	lazy "github.com/IBM/fp-go/v2/lazy"
	"github.com/stretchr/testify/assert"
)

// tracer records the order in which traced computations run.
type tracer struct{ log []string }

func (t *tracer) lz(name string, a int) lazy.Lazy[int] {
	return func() int {
		t.log = append(t.log, name)
		return a
	}
}

func runBoth[A any](t *testing.T, build func(tr *tracer) lazy.Lazy[A], generic func(tr *tracer) lazy.Lazy[A]) {
	t.Helper()
	tf, tg := &tracer{}, &tracer{}
	assert.Equal(t, generic(tg)(), build(tf)())
	assert.Equal(t, tg.log, tf.log)
}

type pinState struct {
	X int
	Y int
}

func pinSetY(y int) func(pinState) pinState {
	return func(s pinState) pinState { s.Y = y; return s }
}

func TestFusedLaws(t *testing.T) {
	inc := func(a int) int { return a + 1 }
	fab := func(tr *tracer) lazy.Lazy[func(int) int] {
		return lazy.Map(func(int) func(int) int { return inc })(tr.lz("fab", 0))
	}
	// sequential: fab runs before fa, always in this order
	runBoth(t,
		func(tr *tracer) lazy.Lazy[int] { return lazy.Ap[int](tr.lz("fa", 1))(fab(tr)) },
		func(tr *tracer) lazy.Lazy[int] { return io.ApSeq[int](tr.lz("fa", 1))(fab(tr)) })
	runBoth(t,
		func(tr *tracer) lazy.Lazy[int] { return lazy.MonadAp(fab(tr), tr.lz("fa", 1)) },
		func(tr *tracer) lazy.Lazy[int] { return io.MonadApSeq(fab(tr), tr.lz("fa", 1)) })
	tr := &tracer{}
	lazy.Ap[int](tr.lz("fa", 1))(fab(tr))()
	assert.Equal(t, []string{"fab", "fa"}, tr.log)

	k := func(tr *tracer) lazy.Kleisli[int, string] {
		return func(a int) lazy.Lazy[string] { return lazy.Map(strconv.Itoa)(tr.lz("k", a+1)) }
	}
	runBoth(t,
		func(tr *tracer) lazy.Lazy[int] { return lazy.ChainFirst(k(tr))(tr.lz("fa", 1)) },
		func(tr *tracer) lazy.Lazy[int] {
			return INTC.ChainFirst(lazy.Chain[int, int], lazy.Map[string, int], k(tr))(tr.lz("fa", 1))
		})
	start := func(tr *tracer) lazy.Lazy[pinState] {
		return lazy.Map(func(x int) pinState { return pinState{X: x} })(tr.lz("start", 1))
	}
	runBoth(t,
		func(tr *tracer) lazy.Lazy[pinState] {
			return lazy.Bind(pinSetY, func(s pinState) lazy.Lazy[int] { return tr.lz("k", s.X+10) })(start(tr))
		},
		func(tr *tracer) lazy.Lazy[pinState] {
			return INTC.Bind(lazy.Chain[pinState, pinState], lazy.Map[int, pinState], pinSetY, func(s pinState) lazy.Lazy[int] { return tr.lz("k", s.X+10) })(start(tr))
		})
	double := func(s pinState) int { return s.X * 2 }
	runBoth(t,
		func(tr *tracer) lazy.Lazy[pinState] { return lazy.Let(pinSetY, double)(start(tr)) },
		func(tr *tracer) lazy.Lazy[pinState] {
			return INTF.Let(lazy.Map[pinState, pinState], pinSetY, double)(start(tr))
		})
	// ApS delegates to io.ApS, which runs both sides in parallel: compare values only
	assert.Equal(t,
		INTA.ApS(io.Ap[pinState, int], lazy.Map[pinState, func(int) pinState], pinSetY, lazy.Of(7))(lazy.Of(pinState{X: 1}))(),
		lazy.ApS(pinSetY, lazy.Of(7))(lazy.Of(pinState{X: 1}))())
}

func TestFusedLaws_Traverse(t *testing.T) {
	f := func(a int) lazy.Lazy[string] { return lazy.Of(strconv.Itoa(a * 2)) }
	for _, in := range [][]int{nil, {}, {1}, {1, 2, 3, 4, 5}} {
		generic := INTAR.Traverse[[]int](lazy.Of[[]string], lazy.Map[[]string, func(string) []string], lazy.Ap[[]string, string], f)(in)()
		assert.Equal(t, generic, lazy.TraverseArray(f)(in)())
		assert.Equal(t, generic, lazy.MonadTraverseArray(in, f)())
		assert.Equal(t, generic, lazy.TraverseArrayWithIndex(func(_ int, a int) lazy.Lazy[string] { return f(a) })(in)())
		assert.Equal(t, io.TraverseArray(f)(in)(), lazy.TraverseArray(f)(in)())
	}
}
