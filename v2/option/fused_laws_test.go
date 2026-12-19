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

package option_test

// The derived operations of Option are fused into single closures for speed.
// These tests pin every fused implementation to the generic derivation from
// the type classes in internal/, so that the two cannot drift apart.

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	INTR "github.com/IBM/fp-go/v2/internal/record"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type pinState struct {
	X int
	Y int
}

func pinSetX(x int) func(pinState) pinState {
	return func(s pinState) pinState { s.X = x; return s }
}

var (
	pinInts   = []O.Option[int]{O.Some(1), O.None[int]()}
	pinStates = []O.Option[pinState]{O.Some(pinState{Y: 1}), O.None[pinState]()}
	pinKs     = []O.Kleisli[int, int]{
		func(a int) O.Option[int] { return O.Some(a * 10) },
		func(int) O.Option[int] { return O.None[int]() },
	}
)

func TestFusedLaws_Chain(t *testing.T) {
	zero := func() int { return -1 }
	that := func() O.Option[int] { return O.Some(-2) }
	for _, fa := range pinInts {
		for _, k := range pinKs {
			generic := O.MonadFold(fa, O.None[int], k)
			assert.Equal(t, generic, O.MonadChain(fa, k))
			assert.Equal(t, generic, O.Chain(k)(fa))
			assert.Equal(t,
				INTC.MonadChainFirst(O.MonadChain[int, int], O.MonadMap[int, int], fa, k),
				O.MonadChainFirst(fa, k))
			assert.Equal(t,
				INTC.ChainFirst(O.Chain[int, int], O.Map[int, int], k)(fa),
				O.ChainFirst(k)(fa))
		}
		assert.Equal(t, O.MonadFold(fa, zero, F.Identity[int]), O.MonadGetOrElse(fa, zero))
		assert.Equal(t, O.MonadFold(fa, zero, F.Identity[int]), O.GetOrElse(zero)(fa))
		zeroS := func() string { return "none" }
		assert.Equal(t, O.MonadFold(fa, zeroS, strconv.Itoa), O.Fold(zeroS, strconv.Itoa)(fa))
		assert.Equal(t, O.MonadFold(fa, that, O.Of[int]), O.MonadAlt(fa, that))
		assert.Equal(t, O.MonadFold(fa, that, O.Of[int]), O.Alt(that)(fa))
		assert.Equal(t, O.MonadFold(fa, that, O.Of[int]), O.ChainNone(that)(fa))
		for _, fb := range pinInts {
			assert.Equal(t, O.MonadChain(fa, F.Constant1[int](fb)), O.ChainTo[int](fb)(fa))
		}
	}
	for _, mma := range []O.Option[O.Option[int]]{O.Some(O.Some(1)), O.Some(O.None[int]()), O.None[O.Option[int]]()} {
		assert.Equal(t, O.MonadChain(mma, F.Identity[O.Option[int]]), O.Flatten(mma))
	}
}

func TestFusedLaws_Apply(t *testing.T) {
	for _, fab := range []O.Option[func(int) int]{O.Some(hotInc), O.None[func(int) int]()} {
		for _, fa := range pinInts {
			assert.Equal(t, O.MonadAp(fab, fa), O.Ap[int](fa)(fab))
			assert.Equal(t, O.MonadChain(fab, func(f func(int) int) O.Option[int] { return O.MonadMap(fa, f) }), O.Ap[int](fa)(fab))
		}
	}
}

func TestFusedLaws_FromPredicate(t *testing.T) {
	pred := func(a int) bool { return a > 0 }
	for _, a := range []int{-1, 0, 1} {
		generic := O.None[int]()
		if pred(a) {
			generic = O.Some(a)
		}
		assert.Equal(t, generic, O.FromPredicate(pred)(a))
	}
}

func TestFusedLaws_Bind(t *testing.T) {
	ks := []func(pinState) O.Option[int]{
		func(s pinState) O.Option[int] { return O.Some(s.Y + 5) },
		func(pinState) O.Option[int] { return O.None[int]() },
	}
	for _, fa := range pinStates {
		for _, k := range ks {
			assert.Equal(t,
				INTC.Bind(O.Chain[pinState, pinState], O.Map[int, pinState], pinSetX, k)(fa),
				O.Bind(pinSetX, k)(fa))
		}
		f := func(s pinState) int { return s.Y * 3 }
		assert.Equal(t,
			INTF.Let(O.Map[pinState, pinState], pinSetX, f)(fa),
			O.Let(pinSetX, f)(fa))
		assert.Equal(t,
			INTF.LetTo(O.Map[pinState, pinState], pinSetX, 9)(fa),
			O.LetTo(pinSetX, 9)(fa))
		for _, fb := range pinInts {
			assert.Equal(t,
				INTA.ApS(O.Ap[pinState, int], O.Map[pinState, func(int) pinState], pinSetX, fb)(fa),
				O.ApS(pinSetX, fb)(fa))
		}
	}
	toState := func(x int) pinState { return pinState{X: x} }
	for _, fa := range pinInts {
		assert.Equal(t,
			INTC.BindTo(O.Map[int, pinState], toState)(fa),
			O.BindTo(toState)(fa))
	}
}

func TestFusedLaws_Traverse(t *testing.T) {
	f := func(a int) O.Option[string] {
		if a < 0 {
			return O.None[string]()
		}
		return O.Some(strconv.Itoa(a * 2))
	}
	for _, in := range [][]int{nil, {}, {1}, {1, 2, 3, 4, 5}, {1, -2, 3}} {
		generic := INTAR.Traverse[[]int](O.Of[[]string], O.Map[[]string, func(string) []string], O.Ap[[]string, string], f)(in)
		assert.Equal(t, generic, O.TraverseArray(f)(in))

		var opts []O.Option[string]
		if in != nil {
			opts = make([]O.Option[string], len(in))
		}
		for i, a := range in {
			opts[i] = f(a)
		}
		assert.Equal(t, generic, O.SequenceArray(opts))
		assert.Equal(t, O.TraverseArray(F.Identity[O.Option[string]])(opts), O.SequenceArray(opts))
	}
}

func TestFusedLaws_TraverseRecord(t *testing.T) {
	f := func(k string, a int) O.Option[string] {
		if a < 0 {
			return O.None[string]()
		}
		return O.Some(k + strconv.Itoa(a*2))
	}
	inputs := []map[string]int{nil, {}, {"a": 1}, {"a": 1, "b": 2, "c": 3}, {"a": 1, "b": -2, "c": 3, "d": -4}}
	for _, in := range inputs {
		// the generic traversal applies f to every entry, also after a None
		var genericCalls, fusedCalls int
		counted := func(calls *int) func(string, int) O.Option[string] {
			return func(k string, a int) O.Option[string] { *calls++; return f(k, a) }
		}
		generic := INTR.TraverseWithIndex[map[string]int](O.Of[map[string]string], O.Map[map[string]string, func(string) map[string]string], O.Ap[map[string]string, string], counted(&genericCalls))(in)
		assert.Equal(t, generic, O.TraverseRecordWithIndex(counted(&fusedCalls))(in))
		assert.Equal(t, genericCalls, fusedCalls)

		noKey := func(a int) O.Option[string] { return f("", a) }
		assert.Equal(t,
			INTR.Traverse[map[string]int](O.Of[map[string]string], O.Map[map[string]string, func(string) map[string]string], O.Ap[map[string]string, string], noKey)(in),
			O.TraverseRecord[string](noKey)(in))
	}
	t.Run("empty input gives a non-nil empty map", func(t *testing.T) {
		assert.Equal(t, O.Some(map[string]int{}), O.TraverseRecord[string](O.Some[int])(nil))
	})
}
