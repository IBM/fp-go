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

// Some operations of the idiomatic Option are fused into single closures.
// These tests pin every fused implementation to the generic derivation it
// replaced, so that the two cannot drift apart: same results and the same
// calls of the callbacks in the same order, for Some and None inputs and
// succeeding and failing callbacks.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	O "github.com/IBM/fp-go/v2/idiomatic/option"
	"github.com/IBM/fp-go/v2/optics/lens"
	P "github.com/IBM/fp-go/v2/predicate"
	"github.com/stretchr/testify/assert"
)

type pinState struct {
	X int
	Y string
}

// pinTracer records the calls of the traced callbacks.
type pinTracer struct {
	log []string
}

func (tr *pinTracer) add(s string) {
	tr.log = append(tr.log, s)
}

func (tr *pinTracer) lens() lens.Lens[pinState, int] {
	return lens.MakeLens(
		func(s pinState) int { tr.add(fmt.Sprintf("get:%d", s.X)); return s.X },
		func(s pinState, x int) pinState { tr.add(fmt.Sprintf("set:%d", x)); s.X = x; return s },
	)
}

func (tr *pinTracer) inc(x int) int {
	tr.add(fmt.Sprintf("inc:%d", x))
	return x + 1
}

func (tr *pinTracer) incPositive(x int) (int, bool) {
	tr.add(fmt.Sprintf("incPositive:%d", x))
	return x + 1, x > 0
}

type pinResult[A any] struct {
	a   A
	ok  bool
	log []string
}

func pinOp[A, B any](mk func(*pinTracer) O.Operator[A, B], a A, ok bool) pinResult[B] {
	tr := &pinTracer{}
	b, bok := mk(tr)(a, ok)
	return pinResult[B]{b, bok, tr.log}
}

func pinBoth[A, B any](t *testing.T, name string, a A, ok bool, fused, generic func(*pinTracer) O.Operator[A, B]) {
	t.Helper()
	assert.Equal(t, pinOp(generic, a, ok), pinOp(fused, a, ok), "%s(%v, %v)", name, a, ok)
}

func TestFusedLaws_FromZero(t *testing.T) {
	for _, a := range []int{0, 1, -1} {
		wa, wok := O.FromPredicate(P.IsZero[int]())(a)
		ga, gok := O.FromZero[int]()(a)
		assert.Equal(t, []any{wa, wok}, []any{ga, gok}, "FromZero(%d)", a)
		wa, wok = O.FromPredicate(P.IsNonZero[int]())(a)
		ga, gok = O.FromNonZero[int]()(a)
		assert.Equal(t, []any{wa, wok}, []any{ga, gok}, "FromNonZero(%d)", a)
	}
	for _, s := range []string{"", "a"} {
		wa, wok := O.FromPredicate(P.IsZero[string]())(s)
		ga, gok := O.FromZero[string]()(s)
		assert.Equal(t, []any{wa, wok}, []any{ga, gok}, "FromZero(%q)", s)
		wa, wok = O.FromPredicate(P.IsNonZero[string]())(s)
		ga, gok = O.FromNonZero[string]()(s)
		assert.Equal(t, []any{wa, wok}, []any{ga, gok}, "FromNonZero(%q)", s)
	}
}

func TestFusedLaws_FromEq(t *testing.T) {
	var log []string
	// a traced, asymmetric equality, so that the argument order is visible
	prefix := eq.FromEquals(func(x, y string) bool {
		log = append(log, x+"|"+y)
		return strings.HasPrefix(y, x)
	})
	for _, x := range []string{"", "a", "ab"} {
		for _, y := range []string{"", "a", "abc", "b"} {
			log = nil
			wa, wok := F.Flow2(P.IsEqual(prefix), O.FromPredicate[string])(x)(y)
			wlog := log
			log = nil
			ga, gok := O.FromEq(prefix)(x)(y)
			assert.Equal(t, []any{wa, wok, wlog}, []any{ga, gok, log}, "FromEq(%q)(%q)", x, y)
		}
	}
}

func TestFusedLaws_Lens(t *testing.T) {
	for _, in := range []struct {
		s  pinState
		ok bool
	}{{pinState{X: 1, Y: "a"}, true}, {pinState{X: -1}, true}, {pinState{X: 2}, false}} {
		pinBoth(t, "BindL", in.s, in.ok,
			func(tr *pinTracer) O.Operator[pinState, pinState] { return O.BindL(tr.lens(), tr.incPositive) },
			func(tr *pinTracer) O.Operator[pinState, pinState] {
				l, f := tr.lens(), tr.incPositive
				return O.Bind(l.Set, func(s pinState) (int, bool) {
					return f(l.Get(s))
				})
			})
		pinBoth(t, "LetL", in.s, in.ok,
			func(tr *pinTracer) O.Operator[pinState, pinState] { return O.LetL(tr.lens(), tr.inc) },
			func(tr *pinTracer) O.Operator[pinState, pinState] {
				l := tr.lens()
				return O.Let(l.Set, F.Flow2(l.Get, tr.inc))
			})
	}
}

// pinTraverseRecord is the body of TraverseRecordWithIndexG before the result
// map was pre-sized.
func pinTraverseRecord[K comparable, A, B any](f func(K, A) (B, bool)) O.Kleisli[map[K]A, map[K]B] {
	return func(ga map[K]A) (map[K]B, bool) {
		gb := make(map[K]B)
		for k, a := range ga {
			b, ok := f(k, a)
			if !ok {
				return gb, false
			}
			gb[k] = b
		}
		return gb, true
	}
}

func TestFusedLaws_TraverseRecord(t *testing.T) {
	k := func(a int) (string, bool) { return fmt.Sprint(a), a >= 0 }
	ik := func(_ string, a int) (string, bool) { return k(a) }
	// only inputs with at most one failing element, the iteration order of a
	// map decides which elements are in the partial result otherwise
	for _, in := range []map[string]int{nil, {}, {"a": 1}, {"a": 1, "b": 2, "c": 3}, {"a": -1}} {
		wb, wok := pinTraverseRecord(ik)(in)
		b, ok := O.TraverseRecord[string](k)(in)
		assert.Equal(t, []any{wb, wok}, []any{b, ok}, "TraverseRecord(%v)", in)
		b, ok = O.TraverseRecordWithIndex(ik)(in)
		assert.Equal(t, []any{wb, wok}, []any{b, ok}, "TraverseRecordWithIndex(%v)", in)
	}
}
