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

package decode

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/optics/codec/validation"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

// samples contains successful, failing and input dependent decoders
func samples() []Decode[string, int] {
	return []Decode[string, int]{
		Of[string](1),
		failing[int]("a"),
		func(s string) Validation[int] { return validation.Success(len(s)) },
		Left[string, int](Errors{&validation.ValidationError{Messsage: "b"}, &validation.ValidationError{Messsage: "c"}}),
	}
}

func run[A any](d Decode[string, A]) Validation[A] {
	return d("input")
}

func TestDecode_ApAccumulatesErrors(t *testing.T) {
	assert.Equal(t, []string{"f", "a"}, messages(t, run(MonadAp(failing[func(int) int]("f"), failing[int]("a")))))
	setter := F.Curry2(func(x, _ int) int { return x })
	assert.Equal(t, []string{"s", "v"}, messages(t, run(ApS(setter, failing[int]("v"))(failing[int]("s")))))
}

func TestDecode_MonadDerivedLaws(t *testing.T) {
	f := func(x int) Decode[string, string] { return Of[string](strconv.Itoa(x)) }
	g := func(x int) Decode[string, string] { return failing[string](strconv.Itoa(x)) }

	for _, v := range samples() {
		// Map == Chain . Of
		assert.Equal(t, run(Map[string](strconv.Itoa)(v)), run(Chain(F.Flow2(strconv.Itoa, Of[string, string]))(v)))
		// Ap consistent with Chain for a successful function
		assert.Equal(t, run(Ap[string](v)(Of[string](strconv.Itoa))), run(Chain(F.Flow2(strconv.Itoa, Of[string, string]))(v)))
		// identities
		assert.Equal(t, run(f(1)), run(Chain(f)(Of[string](1))))
		assert.Equal(t, run(g(1)), run(Chain(g)(Of[string](1))))
		assert.Equal(t, run(v), run(Chain(Of[string, int])(v)))
		// associativity
		assert.Equal(t,
			run(Chain(g)(Chain(func(x int) Decode[string, int] { return Of[string](x + 1) })(v))),
			run(Chain(func(x int) Decode[string, string] { return Chain(g)(Of[string](x + 1)) })(v)),
		)
		// MonadX == X
		assert.Equal(t, run(Map[string](strconv.Itoa)(v)), run(MonadMap(v, strconv.Itoa)))
		assert.Equal(t, run(Chain(g)(v)), run(MonadChain(v, g)))
		assert.Equal(t, run(MonadAp(Of[string](strconv.Itoa), v)), run(Ap[string](v)(Of[string](strconv.Itoa))))
	}
}

func TestDecode_AltLaws(t *testing.T) {
	all := samples()
	for _, a := range all {
		for _, b := range all {
			for _, c := range all {
				assert.Equal(t,
					run(Alt(F.Constant(c))(Alt(F.Constant(b))(a))),
					run(Alt(F.Constant(Alt(F.Constant(c))(b)))(a)),
				)
			}
			assert.Equal(t, run(Alt(F.Constant(b))(a)), run(MonadAlt(a, F.Constant(b))))
			assert.Equal(t,
				run(Map[string](N.Mul(2))(Alt(F.Constant(b))(a))),
				run(Alt(F.Constant(Map[string](N.Mul(2))(b)))(Map[string](N.Mul(2))(a))),
			)
		}
	}
}

func TestDecode_MonoidLaws(t *testing.T) {
	t.Run("ApplicativeMonoid", func(t *testing.T) {
		m := ApplicativeMonoid[string](N.MonoidSum[int]())
		all := samples()
		for _, a := range all {
			assert.Equal(t, run(a), run(m.Concat(a, m.Empty())))
			assert.Equal(t, run(a), run(m.Concat(m.Empty(), a)))
			for _, b := range all {
				for _, c := range all {
					assert.Equal(t, run(m.Concat(m.Concat(a, b), c)), run(m.Concat(a, m.Concat(b, c))))
				}
			}
		}
	})

	t.Run("AlternativeMonoid on successes", func(t *testing.T) {
		m := AlternativeMonoid[string](S.Monoid)
		all := []Decode[string, string]{Of[string]("a"), Of[string]("b"), func(s string) Validation[string] { return validation.Success(s) }}
		for _, a := range all {
			assert.Equal(t, run(a), run(m.Concat(a, m.Empty())))
			assert.Equal(t, run(a), run(m.Concat(m.Empty(), a)))
			for _, b := range all {
				for _, c := range all {
					assert.Equal(t, run(m.Concat(m.Concat(a, b), c)), run(m.Concat(a, m.Concat(b, c))))
				}
			}
		}
	})

	t.Run("AltMonoid is associative", func(t *testing.T) {
		m := AltMonoid(F.Constant(failing[int]("zero")))
		all := samples()
		for _, a := range all {
			for _, b := range all {
				for _, c := range all {
					assert.Equal(t, run(m.Concat(m.Concat(a, b), c)), run(m.Concat(a, m.Concat(b, c))))
				}
			}
		}
	})
}

func TestDecode_BindManual(t *testing.T) {
	type State struct {
		X int
		Y string
	}
	setX := func(x int) func(State) State { return func(s State) State { s.X = x; return s } }
	setY := func(y string) func(State) State { return func(s State) State { s.Y = y; return s } }
	getY := func(s State) string { return strconv.Itoa(s.X) }
	start := Of[string](State{X: 1})

	for _, v := range samples() {
		f := func(s State) Decode[string, int] { return Map[string](N.Add(s.X))(v) }
		assert.Equal(t,
			run(Bind(setX, f)(start)),
			run(Chain(func(s State) Decode[string, State] {
				return Map[string](func(x int) State { return setX(x)(s) })(f(s))
			})(start)),
		)
		assert.Equal(t, run(ApS(setX, v)(start)), run(Ap[State](v)(Map[string](F.Flip(setX))(start))))
		assert.Equal(t,
			run(BindTo[string](func(x int) State { return State{X: x} })(v)),
			run(Map[string](func(x int) State { return State{X: x} })(v)),
		)
	}

	assert.Equal(t,
		run(Let[string](setY, getY)(start)),
		run(Map[string](func(s State) State { return setY(getY(s))(s) })(start)),
	)
	assert.Equal(t, validation.Success(State{X: 1, Y: "c"}), run(LetTo[string](setY, "c")(start)))
	assert.Equal(t, run(Of[string](State{})), run(Do[string](State{})))
}
