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

package state_test

// The operations of State are fused into single closures for speed. These
// tests pin every fused implementation to the generic StateT derivation in
// internal/statet (and the type classes in internal/) instantiated with the
// identity monad, so that the two cannot drift apart: same final state and
// same value for several initial states.

import (
	"strconv"
	"testing"

	"github.com/IBM/fp-go/v2/identity"
	"github.com/IBM/fp-go/v2/internal/statet"
	"github.com/IBM/fp-go/v2/pair"
	ST "github.com/IBM/fp-go/v2/state"
	"github.com/stretchr/testify/assert"
)

// the state is a trace: every step appends a marker, so the final state
// records the order in which the steps threaded the state
type trace = string

type P[A any] = pair.Pair[trace, A]

var pinStates = []trace{"", "s"}

// step appends marker to the state and returns a.
func step[A any](marker string, a A) ST.State[trace, A] {
	return func(s trace) P[A] {
		return pair.MakePair(s+marker, a)
	}
}

// generic StateT operations instantiated with the identity monad

func gOf[A any](a A) ST.State[trace, A] {
	return statet.Of[ST.State[trace, A]](identity.Of[P[A]], a)
}

func gMonadMap[A, B any](fa ST.State[trace, A], f func(A) B) ST.State[trace, B] {
	return statet.MonadMap[ST.State[trace, A], ST.State[trace, B]](identity.MonadMap[P[A], P[B]], fa, f)
}

func gMap[A, B any](f func(A) B) func(ST.State[trace, A]) ST.State[trace, B] {
	return statet.Map[ST.State[trace, A], ST.State[trace, B]](identity.Map[P[A], P[B]], f)
}

func gMonadChain[A, B any](fa ST.State[trace, A], f func(A) ST.State[trace, B]) ST.State[trace, B] {
	return statet.MonadChain(identity.MonadChain[P[A], P[B]], fa, f)
}

func gChain[A, B any](f func(A) ST.State[trace, B]) func(ST.State[trace, A]) ST.State[trace, B] {
	return statet.Chain[ST.State[trace, A]](identity.Chain[P[A], P[B]], f)
}

func gMonadAp[A, B any](fab ST.State[trace, func(A) B], fa ST.State[trace, A]) ST.State[trace, B] {
	return statet.MonadAp[ST.State[trace, A], ST.State[trace, B]](identity.MonadMap[P[A], P[B]], identity.MonadChain[P[func(A) B], P[B]], fab, fa)
}

func gAp[A, B any](fa ST.State[trace, A]) func(ST.State[trace, func(A) B]) ST.State[trace, B] {
	return statet.Ap[ST.State[trace, A], ST.State[trace, B], ST.State[trace, func(A) B]](identity.Map[P[A], P[B]], identity.Chain[P[func(A) B], P[B]], fa)
}

func runBoth[A any](t *testing.T, fused, generic ST.State[trace, A]) {
	t.Helper()
	for _, s := range pinStates {
		g, f := generic(s), fused(s)
		assert.Equal(t, pair.Head(g), pair.Head(f), "final state from %q", s)
		assert.Equal(t, pair.Tail(g), pair.Tail(f), "value from %q", s)
	}
}

func TestFusedLaws_Functor(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		runBoth(t, ST.Of[trace](3), gOf(3))
	})
	t.Run("MonadMap", func(t *testing.T) {
		runBoth(t, ST.MonadMap(step("a", 2), strconv.Itoa), gMonadMap(step("a", 2), strconv.Itoa))
	})
	t.Run("Map", func(t *testing.T) {
		runBoth(t, ST.Map[trace](strconv.Itoa)(step("a", 2)), gMap(strconv.Itoa)(step("a", 2)))
	})
}

func TestFusedLaws_Chain(t *testing.T) {
	k := func(a int) ST.State[trace, string] { return step("k"+strconv.Itoa(a), strconv.Itoa(a*2)) }
	t.Run("MonadChain", func(t *testing.T) {
		runBoth(t, ST.MonadChain(step("a", 3), k), gMonadChain(step("a", 3), k))
	})
	t.Run("Chain", func(t *testing.T) {
		runBoth(t, ST.Chain[trace](k)(step("a", 3)), gChain(k)(step("a", 3)))
	})
}

func TestFusedLaws_Apply(t *testing.T) {
	fab := step("f", strconv.Itoa)
	fa := step("a", 7)
	t.Run("MonadAp", func(t *testing.T) {
		runBoth(t, ST.MonadAp(fab, fa), gMonadAp(fab, fa))
	})
	t.Run("Ap", func(t *testing.T) {
		runBoth(t, ST.Ap[string](fa)(fab), gAp[int, string](fa)(fab))
	})
}

