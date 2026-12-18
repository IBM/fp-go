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

package readeroption_test

// The operations of ReaderOption are written as direct closures for speed.
// These tests pin every one of them to the generic derivation from
// internal/readert, internal/optiont and the type classes in internal/,
// instantiated with Reader and Option, so that the two cannot drift apart:
// same results and the same order in which the readers are applied, for Some
// and None inputs.

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	"github.com/IBM/fp-go/v2/internal/optiont"
	"github.com/IBM/fp-go/v2/internal/readert"
	O "github.com/IBM/fp-go/v2/option"
	R "github.com/IBM/fp-go/v2/reader"
	RO "github.com/IBM/fp-go/v2/readeroption"
	G "github.com/IBM/fp-go/v2/readeroption/generic"
	"github.com/stretchr/testify/assert"
)

// tracer records the order in which traced readers are applied.
type tracer struct{ log []string }

// ro is a traced ReaderOption that yields None when a is negative.
func (t *tracer) ro(name string, a int) RO.ReaderOption[int, int] {
	return func(r int) O.Option[int] {
		t.log = append(t.log, name)
		if a < 0 {
			return O.None[int]()
		}
		return O.Some(a + r)
	}
}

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

// inputs are a Some and a None value for the traced readers
var inputs = []int{1, -1}

type pinState struct {
	X int
	Y int
}

func pinSetX(x int) func(pinState) pinState {
	return func(s pinState) pinState { s.X = x; return s }
}

func TestFusedLaws_Pointed(t *testing.T) {
	for _, env := range []int{0, 3} {
		assert.Equal(t, readert.MonadOf[RO.ReaderOption[int, int]](O.Of[int], 5)(env), RO.Of[int](5)(env))
		assert.Equal(t, optiont.Of(R.Of[int, O.Option[int]], 5)(env), RO.Some[int](5)(env))
		assert.Equal(t, optiont.None(R.Of[int, O.Option[int]])(env), RO.None[int, int]()(env))
		assert.Equal(t, optiont.SomeF(R.MonadMap[int, int, O.Option[int]], R.Ask[int]())(env), RO.SomeReader(R.Ask[int]())(env))
		assert.Equal(t, optiont.SomeF(R.MonadMap[int, int, O.Option[int]], R.Ask[int]())(env), RO.FromReader(R.Ask[int]())(env))
	}
}

func TestFusedLaws_Functor(t *testing.T) {
	for _, in := range inputs {
		t.Run("MonadMap", func(t *testing.T) {
			runBoth(t,
				func(tr *tracer) R.Reader[int, O.Option[string]] { return RO.MonadMap(tr.ro("fa", in), strconv.Itoa) },
				func(tr *tracer) R.Reader[int, O.Option[string]] {
					return readert.MonadMap[RO.ReaderOption[int, int], RO.ReaderOption[int, string]](O.MonadMap[int, string], tr.ro("fa", in), strconv.Itoa)
				})
		})
		t.Run("Map", func(t *testing.T) {
			runBoth(t,
				func(tr *tracer) R.Reader[int, O.Option[string]] { return RO.Map[int](strconv.Itoa)(tr.ro("fa", in)) },
				func(tr *tracer) R.Reader[int, O.Option[string]] {
					return readert.Map[RO.ReaderOption[int, int], RO.ReaderOption[int, string]](O.Map[int, string], strconv.Itoa)(tr.ro("fa", in))
				})
		})
	}
}

func TestFusedLaws_Chain(t *testing.T) {
	for _, in := range inputs {
		for _, kin := range inputs {
			k := func(tr *tracer) RO.Kleisli[int, int, string] {
				return func(a int) RO.ReaderOption[int, string] {
					return RO.Map[int](strconv.Itoa)(tr.ro("k", kin*a))
				}
			}
			t.Run("MonadChain", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, O.Option[string]] { return RO.MonadChain(tr.ro("fa", in), k(tr)) },
					func(tr *tracer) R.Reader[int, O.Option[string]] {
						return readert.MonadChain(O.MonadChain[int, string], tr.ro("fa", in), k(tr))
					})
			})
			t.Run("Chain", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, O.Option[string]] { return RO.Chain(k(tr))(tr.ro("fa", in)) },
					func(tr *tracer) R.Reader[int, O.Option[string]] {
						return readert.Chain[RO.ReaderOption[int, int]](O.Chain[int, string], k(tr))(tr.ro("fa", in))
					})
			})
		}
	}
}

func TestFusedLaws_Apply(t *testing.T) {
	add := F.Curry2(func(a, b int) int { return a*10 + b })
	for _, fin := range inputs {
		for _, in := range inputs {
			t.Run("MonadAp", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, O.Option[int]] {
						return RO.MonadAp(RO.Map[int](add)(tr.ro("fab", fin)), tr.ro("fa", in))
					},
					func(tr *tracer) R.Reader[int, O.Option[int]] {
						return readert.MonadAp[RO.ReaderOption[int, int], RO.ReaderOption[int, int], RO.ReaderOption[int, func(int) int], int, int](O.MonadAp[int, int], RO.Map[int](add)(tr.ro("fab", fin)), tr.ro("fa", in))
					})
			})
			t.Run("Ap", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, O.Option[int]] {
						return RO.Ap[int](tr.ro("fa", in))(RO.Map[int](add)(tr.ro("fab", fin)))
					},
					func(tr *tracer) R.Reader[int, O.Option[int]] {
						return readert.Ap[RO.ReaderOption[int, int], RO.ReaderOption[int, int], RO.ReaderOption[int, func(int) int], int, int](O.Ap[int, int], tr.ro("fa", in))(RO.Map[int](add)(tr.ro("fab", fin)))
					})
			})
		}
	}
}

func TestFusedLaws_Traverse(t *testing.T) {
	// a negative element yields None: every element reader is still applied,
	// in order, exactly like the Ap fold
	for _, in := range [][]int{nil, {}, {1}, {1, 2, 3, 4, 5}, {1, -2, 3}, {-1, 2, -3}} {
		f := func(tr *tracer) RO.Kleisli[int, int, string] {
			return func(a int) RO.ReaderOption[int, string] {
				return RO.Map[int](strconv.Itoa)(tr.ro(strconv.Itoa(a), a*2))
			}
		}
		runBoth(t,
			func(tr *tracer) R.Reader[int, O.Option[[]string]] { return RO.TraverseArray(f(tr))(in) },
			func(tr *tracer) R.Reader[int, O.Option[[]string]] {
				return INTAR.Traverse[[]int](
					G.Of[RO.ReaderOption[int, []string]],
					G.Map[RO.ReaderOption[int, []string], RO.ReaderOption[int, func(string) []string]],
					G.Ap[RO.ReaderOption[int, string], RO.ReaderOption[int, []string], RO.ReaderOption[int, func(string) []string]],
					f(tr))(in)
			})
		runBoth(t,
			func(tr *tracer) R.Reader[int, O.Option[[]string]] {
				return RO.TraverseArrayWithIndex(func(i, a int) RO.ReaderOption[int, string] { return f(tr)(a + i) })(in)
			},
			func(tr *tracer) R.Reader[int, O.Option[[]string]] {
				return G.TraverseArrayWithIndex[RO.ReaderOption[int, string], RO.ReaderOption[int, []string], []int](func(i, a int) RO.ReaderOption[int, string] { return f(tr)(a + i) })(in)
			})
		runBoth(t,
			func(tr *tracer) R.Reader[int, O.Option[[]string]] {
				return RO.SequenceArray(INTAR.MonadMap[[]int, []RO.ReaderOption[int, string]](in, f(tr)))
			},
			func(tr *tracer) R.Reader[int, O.Option[[]string]] {
				return G.SequenceArray[RO.ReaderOption[int, string], RO.ReaderOption[int, []string]](INTAR.MonadMap[[]int, []RO.ReaderOption[int, string]](in, f(tr)))
			})
	}
}

func TestFusedLaws_TraverseBuildTime(t *testing.T) {
	t.Run("f is applied when the traversal is built", func(t *testing.T) {
		calls := 0
		f := func(a int) RO.ReaderOption[int, int] { calls++; return RO.Of[int](a) }
		m := RO.TraverseArray(f)([]int{1, 2, 3})
		assert.Equal(t, 3, calls)
		m(0)
		m(0)
		assert.Equal(t, 3, calls)
	})
	t.Run("SequenceArray snapshots its input", func(t *testing.T) {
		in := []RO.ReaderOption[int, int]{RO.Of[int](1), RO.Of[int](2)}
		m := RO.SequenceArray(in)
		in[0] = RO.Of[int](9)
		assert.Equal(t, O.Some([]int{1, 2}), m(0))
	})
	t.Run("empty input yields Some(nil)", func(t *testing.T) {
		v, ok := O.Unwrap(RO.TraverseArray(RO.Of[int, int])(nil)(0))
		assert.True(t, ok)
		assert.Nil(t, v)
	})
}
