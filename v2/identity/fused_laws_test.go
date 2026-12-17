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

package identity_test

// The derived operations of Identity are fused into plain function
// application. These tests pin every fused implementation to the generic
// derivation from the type classes in internal/: same results and the same
// order of calls to the user callbacks.

import (
	"strconv"
	"testing"

	FN "github.com/IBM/fp-go/v2/function"
	identity "github.com/IBM/fp-go/v2/identity"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	"github.com/stretchr/testify/assert"
)

// tracer records the order in which the callbacks run.
type tracer struct{ log []string }

func (t *tracer) k(name string) func(int) string {
	return func(a int) string {
		t.log = append(t.log, name)
		return strconv.Itoa(a)
	}
}

func (t *tracer) setY(y int) func(pinState) pinState {
	t.log = append(t.log, "setter")
	return func(s pinState) pinState { s.Y = y; return s }
}

func (t *tracer) double(s pinState) int {
	t.log = append(t.log, "f")
	return s.X * 2
}

func runBoth[A any](t *testing.T, build func(tr *tracer) A, generic func(tr *tracer) A) {
	t.Helper()
	tf, tg := &tracer{}, &tracer{}
	assert.Equal(t, generic(tg), build(tf))
	assert.Equal(t, tg.log, tf.log)
}

type pinState struct {
	X int
	Y int
}

func TestFusedLaws(t *testing.T) {
	inc := func(a int) int { return a + 1 }
	assert.Equal(t, FN.Bind2nd(identity.MonadAp[int, int], 1)(inc), identity.Ap[int](1)(inc))
	assert.Equal(t, INTF.Flap(identity.Map[func(int) int, int], 1)(inc), identity.Flap[int](1)(inc))
	assert.Equal(t, INTF.MonadFlap(identity.MonadMap[func(int) int, int], inc, 1), identity.MonadFlap(inc, 1))

	runBoth(t,
		func(tr *tracer) int { return identity.ChainFirst(tr.k("k"))(1) },
		func(tr *tracer) int {
			return INTC.ChainFirst(identity.Chain[int, int], identity.Map[string, int], tr.k("k"))(1)
		})
	runBoth(t,
		func(tr *tracer) int { return identity.MonadChainFirst(1, tr.k("k")) },
		func(tr *tracer) int {
			return INTC.MonadChainFirst(identity.MonadChain[int, int], identity.MonadMap[string, int], 1, tr.k("k"))
		})

	start := pinState{X: 3}
	runBoth(t,
		func(tr *tracer) pinState { return identity.Bind(tr.setY, tr.double)(start) },
		func(tr *tracer) pinState {
			return INTC.Bind(identity.Chain[pinState, pinState], identity.Map[int, pinState], tr.setY, tr.double)(start)
		})
	runBoth(t,
		func(tr *tracer) pinState { return identity.Let(tr.setY, tr.double)(start) },
		func(tr *tracer) pinState {
			return INTF.Let(identity.Map[pinState, pinState], tr.setY, tr.double)(start)
		})
	runBoth(t,
		func(tr *tracer) pinState { return identity.LetTo(tr.setY, 5)(start) },
		func(tr *tracer) pinState {
			return INTF.LetTo(identity.Map[pinState, pinState], tr.setY, 5)(start)
		})
	runBoth(t,
		func(tr *tracer) pinState { return identity.ApS(tr.setY, 7)(start) },
		func(tr *tracer) pinState {
			return INTA.ApS(identity.Ap[pinState, int], identity.Map[pinState, func(int) pinState], tr.setY, 7)(start)
		})
	toState := func(x int) pinState { return pinState{X: x} }
	assert.Equal(t, INTC.BindTo(identity.Map[int, pinState], toState)(4), identity.BindTo(toState)(4))
}
