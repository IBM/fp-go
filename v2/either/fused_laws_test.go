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

package either_test

// The derived operations of Either are fused into single closures for speed.
// These tests pin every fused implementation to the generic derivation from
// the type classes in internal/, so that the two cannot drift apart.

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTALT "github.com/IBM/fp-go/v2/internal/alt"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	"github.com/stretchr/testify/assert"
)

type pinState struct {
	X int
	Y int
}

var (
	pinErr1 = errors.New("e1")
	pinErr2 = errors.New("e2")
)

func pinSetX(x int) func(pinState) pinState {
	return func(s pinState) pinState { s.X = x; return s }
}

// pinStates are the Right and Left inputs every Do-notation law is checked with.
var pinStates = []E.Either[error, pinState]{
	E.Right[error](pinState{Y: 1}),
	E.Left[pinState](pinErr1),
}

func TestFusedLaws_Bind(t *testing.T) {
	ks := []func(pinState) E.Either[error, int]{
		func(s pinState) E.Either[error, int] { return E.Right[error](s.Y + 5) },
		func(pinState) E.Either[error, int] { return E.Left[int](pinErr2) },
	}
	for _, fa := range pinStates {
		for _, k := range ks {
			assert.Equal(t,
				INTC.Bind(E.Chain[error, pinState, pinState], E.Map[error, int, pinState], pinSetX, k)(fa),
				E.Bind(pinSetX, k)(fa))
		}
		f := func(s pinState) int { return s.Y * 3 }
		assert.Equal(t,
			INTF.Let(E.Map[error, pinState, pinState], pinSetX, f)(fa),
			E.Let[error](pinSetX, f)(fa))
		assert.Equal(t,
			INTF.LetTo(E.Map[error, pinState, pinState], pinSetX, 9)(fa),
			E.LetTo[error](pinSetX, 9)(fa))
		for _, fb := range []E.Either[error, int]{E.Right[error](4), E.Left[int](pinErr2)} {
			assert.Equal(t,
				INTA.ApS(E.Ap[pinState, error, int], E.Map[error, pinState, func(int) pinState], pinSetX, fb)(fa),
				E.ApS(pinSetX, fb)(fa))
		}
	}
	toState := func(x int) pinState { return pinState{X: x} }
	for _, fa := range []E.Either[error, int]{E.Right[error](3), E.Left[int](pinErr1)} {
		assert.Equal(t,
			INTC.BindTo(E.Map[error, int, pinState], toState)(fa),
			E.BindTo[error](toState)(fa))
	}
}

func TestFusedLaws_Bind_SetterCalls(t *testing.T) {
	// the setter is only called when both sides are Right, as in the generic derivation
	calls := 0
	setter := func(x int) func(pinState) pinState {
		calls++
		return pinSetX(x)
	}
	E.Bind(setter, func(pinState) E.Either[error, int] { return E.Left[int](pinErr2) })(E.Right[error](pinState{}))
	E.ApS(setter, E.Left[int](pinErr2))(E.Right[error](pinState{}))
	E.ApS(setter, E.Right[error](1))(E.Left[pinState](pinErr1))
	assert.Equal(t, 0, calls)
	E.LetTo[error](setter, 1)
	assert.Equal(t, 1, calls, "LetTo applies the setter when the operator is built")
}

func TestFusedLaws_Traverse(t *testing.T) {
	f := func(a int) E.Either[error, string] {
		if a < 0 {
			return E.Left[string](errors.New(strconv.Itoa(a)))
		}
		return E.Right[error](strconv.Itoa(a * 2))
	}
	for _, in := range [][]int{nil, {}, {1}, {1, 2, 3, 4, 5}, {1, -2, 3, -4}} {
		generic := INTAR.Traverse[[]int](E.Of[error, []string], E.Map[error, []string, func(string) []string], E.Ap[[]string, error, string], f)(in)
		assert.Equal(t, generic, E.TraverseArray(f)(in))

		eithers := make([]E.Either[error, string], len(in))
		for i, a := range in {
			eithers[i] = f(a)
		}
		if in == nil {
			eithers = nil
		}
		assert.Equal(t, generic, E.SequenceArray(eithers))
		assert.Equal(t, E.TraverseArray(F.Identity[E.Either[error, string]])(eithers), E.SequenceArray(eithers))
	}
}

func TestFusedLaws_AltAll(t *testing.T) {
	inputs := [][]E.Either[error, int]{
		nil,
		{},
		{E.Left[int](pinErr1), E.Left[int](pinErr2)},
		{E.Left[int](pinErr1), E.Right[error](1), E.Right[error](2)},
		{E.Right[error](3)},
	}
	starts := []E.Either[error, int]{E.Left[int](errors.New("start")), E.Right[error](0)}
	for _, start := range starts {
		for _, in := range inputs {
			assert.Equal(t,
				INTALT.AltAllArray(E.Alt[error, int])(start)(in),
				E.AltAllArray(start)(in))
			assert.Equal(t,
				INTALT.AltAllSeq(E.Alt[error, int])(start)(slices.Values(in)),
				E.AltAllSeq(start)(slices.Values(in)))
		}
	}
}

func TestFusedLaws_TryCatchError(t *testing.T) {
	assert.Equal(t, E.TryCatch(1, nil, F.Identity[error]), E.TryCatchError(1, nil))
	assert.Equal(t, E.TryCatch(0, pinErr1, F.Identity[error]), E.TryCatchError(0, pinErr1))
}
