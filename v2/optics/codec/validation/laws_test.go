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

package validation

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	N "github.com/IBM/fp-go/v2/number"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

// samples contains successes and failures used by the law tests below
func samples() []Validation[int] {
	return []Validation[int]{
		Success(1),
		Failures[int](mkErrs("a")),
		Success(2),
		Failures[int](mkErrs("b", "c")),
		Success(3),
	}
}

func TestAp_AccumulatesErrors(t *testing.T) {
	t.Run("both failures accumulate function errors first", func(t *testing.T) {
		fab := Failures[func(int) int](mkErrs("f1", "f2"))
		fa := Failures[int](mkErrs("a1"))
		assert.Equal(t, []string{"f1", "f2", "a1"}, messages(t, MonadAp(fab, fa)))
		assert.Equal(t, []string{"f1", "f2", "a1"}, messages(t, Ap[int](fa)(fab)))
		assert.Equal(t, []string{"f1", "f2", "a1"}, messages(t, Applicative[int, int]().Ap(fa)(fab)))
	})

	t.Run("single failure is preserved", func(t *testing.T) {
		assert.Equal(t, []string{"a"}, messages(t, MonadAp(Of(N.Add(1)), Failures[int](mkErrs("a")))))
		assert.Equal(t, []string{"f"}, messages(t, MonadAp(Failures[func(int) int](mkErrs("f")), Of(1))))
	})

	t.Run("ApS accumulates like Ap", func(t *testing.T) {
		setter := F.Curry2(func(x, _ int) int { return x })
		assert.Equal(t, []string{"s", "v"}, messages(t, ApS(setter, Failures[int](mkErrs("v")))(Failures[int](mkErrs("s")))))
	})
}

func TestChain_ShortCircuits(t *testing.T) {
	calls := 0
	f := func(x int) Validation[int] { calls++; return Success(x) }
	assert.Equal(t, []string{"a"}, messages(t, Chain(f)(Failures[int](mkErrs("a")))))
	assert.Equal(t, []string{"a"}, messages(t, MonadChain(Failures[int](mkErrs("a")), f)))
	assert.Equal(t, []string{"a"}, messages(t, Bind(F.Curry2(func(x, _ int) int { return x }), f)(Failures[int](mkErrs("a")))))
	assert.Equal(t, 0, calls)
}

func TestMonad_DerivedLaws(t *testing.T) {
	f := func(x int) Validation[string] { return Success(strconv.Itoa(x)) }
	g := func(x int) Validation[string] { return Failures[string](mkErrs(strconv.Itoa(x))) }

	for _, v := range samples() {
		// Map == Chain . Of
		assert.Equal(t, Map(strconv.Itoa)(v), Chain(F.Flow2(strconv.Itoa, Of[string]))(v))
		// Ap consistent with Chain for a successful function
		assert.Equal(t, Ap[string](v)(Of(strconv.Itoa)), Chain(F.Flow2(strconv.Itoa, Of[string]))(v))
		// left identity, right identity
		assert.Equal(t, f(1), Chain(f)(Of(1)))
		assert.Equal(t, g(1), Chain(g)(Of(1)))
		assert.Equal(t, v, Chain(Of[int])(v))
		// MonadX == X
		assert.Equal(t, Map(strconv.Itoa)(v), MonadMap(v, strconv.Itoa))
		assert.Equal(t, Chain(g)(v), MonadChain(v, g))
	}
}

func TestAlt_Laws(t *testing.T) {
	all := samples()
	for _, a := range all {
		for _, b := range all {
			for _, c := range all {
				// associativity
				assert.Equal(t,
					Alt(F.Constant(c))(Alt(F.Constant(b))(a)),
					Alt(F.Constant(Alt(F.Constant(c))(b)))(a),
				)
			}
			// distributivity of Map over Alt
			assert.Equal(t,
				Map(N.Mul(2))(Alt(F.Constant(b))(a)),
				Alt(F.Constant(Map(N.Mul(2))(b)))(Map(N.Mul(2))(a)),
			)
			// MonadAlt == Alt
			assert.Equal(t, Alt(F.Constant(b))(a), MonadAlt(a, F.Constant(b)))
		}
	}
}

func TestMonoid_Laws(t *testing.T) {
	t.Run("ApplicativeMonoid is a lawful monoid including failures", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, ApplicativeMonoid(N.MonoidSum[int]()))(samples()))
	})

	t.Run("AlternativeMonoid is a lawful monoid on successes", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, AlternativeMonoid(S.Monoid))([]Validation[string]{Success("a"), Success("b"), Success("c")}))
	})

	t.Run("AltMonoid with failing zero is associative and a right identity on successes", func(t *testing.T) {
		m := AltMonoid(func() Validation[int] { return Failures[int](mkErrs("zero")) })
		all := samples()
		for _, a := range all {
			for _, b := range all {
				for _, c := range all {
					assert.Equal(t, m.Concat(m.Concat(a, b), c), m.Concat(a, m.Concat(b, c)))
				}
			}
		}
		assert.Equal(t, Success(1), m.Concat(Success(1), m.Empty()))
		assert.Equal(t, Success(1), m.Concat(m.Empty(), Success(1)))
	})

	t.Run("ErrorsMonoid is a lawful monoid", func(t *testing.T) {
		assert.True(t, MT.AssertLaws(t, ErrorsMonoid())([]Errors{mkErrs("a"), nil, mkErrs("b", "c")}))
	})
}

func TestBind_Manual(t *testing.T) {
	type State struct {
		X int
		Y string
	}
	setX := func(x int) func(State) State { return func(s State) State { s.X = x; return s } }
	setY := func(y string) func(State) State { return func(s State) State { s.Y = y; return s } }
	getY := func(s State) string { return strconv.Itoa(s.X) }

	for _, v := range samples() {
		f := func(s State) Validation[int] { return Map(N.Add(s.X))(v) }

		// Bind == Chain + Map(setter)
		assert.Equal(t,
			Bind(setX, f)(Success(State{X: 1})),
			Chain(func(s State) Validation[State] { return Map(func(x int) State { return setX(x)(s) })(f(s)) })(Success(State{X: 1})),
		)
		// ApS == Ap of Map(setter)
		assert.Equal(t,
			ApS(setX, v)(Success(State{})),
			Ap[State](v)(Map(F.Flip(setX))(Success(State{}))),
		)
		// BindTo == Map(setter)
		assert.Equal(t, BindTo(func(x int) State { return State{X: x} })(v), Map(func(x int) State { return State{X: x} })(v))
	}

	// Let == Map
	assert.Equal(t,
		Let(setY, getY)(Success(State{X: 7})),
		Map(func(s State) State { return setY(getY(s))(s) })(Success(State{X: 7})),
	)
	// LetTo == Map with constant
	assert.Equal(t, Success(State{X: 7, Y: "c"}), LetTo(setY, "c")(Success(State{X: 7})))
	// Do == Of
	assert.Equal(t, Of(State{}), Do(State{}))
}
