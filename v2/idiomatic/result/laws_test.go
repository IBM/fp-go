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

package result

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/stretchr/testify/assert"
)

type tuple[A any] struct {
	v   A
	err error
}

var (
	errLaw  = errors.New("law")
	lawInts = []tuple[int]{{1, nil}, {-1, nil}, {0, errLaw}}

	lawF = func(n int) (int, error) {
		if n < 0 {
			return Left[int](errLaw)
		}
		return Of(n * 2)
	}
	lawG = func(n int) (string, error) {
		if n > 100 {
			return Left[string](errA)
		}
		return Of(strconv.Itoa(n))
	}
)

func TestFunctorLaws(t *testing.T) {
	eqi := FromStrictEquals[int]()
	eqs := FromStrictEquals[string]()
	for _, x := range lawInts {
		// identity
		assert.True(t, eqi(Map(F.Identity[int])(x.v, x.err))(x.v, x.err))
		// composition
		assert.True(t, eqs(Map(F.Flow2(N.Add(1), strconv.Itoa))(x.v, x.err))(Flow2(Map(N.Add(1)), Map(strconv.Itoa))(x.v, x.err)))
	}
}

func TestMonadLaws_EdgeCases(t *testing.T) {
	eqi := FromStrictEquals[int]()
	eqs := FromStrictEquals[string]()
	for _, a := range []int{1, -1, 200} {
		// left identity
		assert.True(t, eqi(Chain(lawF)(Of(a)))(lawF(a)))
	}
	for _, x := range lawInts {
		// right identity
		assert.True(t, eqi(Chain(Of[int])(x.v, x.err))(x.v, x.err))
		// associativity
		assert.True(t, eqs(Chain(lawG)(Chain(lawF)(x.v, x.err)))(Chain(func(n int) (string, error) { return Chain(lawG)(lawF(n)) })(x.v, x.err)))
		// Map == Chain . Of
		assert.True(t, eqs(Map(strconv.Itoa)(x.v, x.err))(Chain(func(n int) (string, error) { return Right(strconv.Itoa(n)) })(x.v, x.err)))
		// ChainFirst keeps the original value
		assert.True(t, eqi(ChainFirst(lawG)(x.v, x.err))(Chain(func(n int) (int, error) { return MapTo[string](n)(lawG(n)) })(x.v, x.err)))
	}
}

func TestApplicativeLaws(t *testing.T) {
	eqs := FromStrictEquals[string]()
	fabs := []tuple[func(int) string]{{strconv.Itoa, nil}, {nil, errB}}
	for _, x := range lawInts {
		for _, fab := range fabs {
			// Ap consistent with Chain
			assert.True(t, eqs(Ap[string](x.v, x.err)(fab.v, fab.err))(Chain(func(f func(int) string) (string, error) { return Map(f)(x.v, x.err) })(fab.v, fab.err)))
			// ApV coincides with Ap unless both sides fail
			if x.err == nil || fab.err == nil {
				assert.True(t, eqs(ApV[string, int](nil)(x.v, x.err)(fab.v, fab.err))(Ap[string](x.v, x.err)(fab.v, fab.err)))
			}
		}
		// identity
		eqi := FromStrictEquals[int]()
		assert.True(t, eqi(Ap[int](x.v, x.err)(Of(F.Identity[int])))(x.v, x.err))
	}
	// homomorphism and interchange
	assert.True(t, eqs(Ap[string](Of(1))(Of(strconv.Itoa)))(Of(strconv.Itoa(1))))
	for _, fab := range fabs {
		assert.True(t, eqs(Ap[string](Of(1))(fab.v, fab.err))(Ap[string](fab.v, fab.err)(Of(func(f func(int) string) string { return f(1) }))))
		assert.True(t, eqs(Flap[string](1)(fab.v, fab.err))(Ap[string](Of(1))(fab.v, fab.err)))
	}
}

func TestAltLaws(t *testing.T) {
	eqi := FromStrictEquals[int]()
	alts := []func() (int, error){
		func() (int, error) { return Of(2) },
		func() (int, error) { return Left[int](errB) },
	}
	for _, x := range lawInts {
		for _, b := range alts {
			for _, c := range alts {
				// associativity
				assert.True(t, eqi(Alt(c)(Alt(b)(x.v, x.err)))(Alt(func() (int, error) { return Alt(c)(b()) })(x.v, x.err)))
			}
			// Alt == OrElse ignoring the error
			assert.True(t, eqi(Alt(b)(x.v, x.err))(OrElse(func(error) (int, error) { return b() })(x.v, x.err)))
		}
	}
}

func TestDerivedOps_Integration(t *testing.T) {
	eqi := FromStrictEquals[int]()
	setter := func(t int) func(int) int { return N.Add(t) }
	for _, x := range lawInts {
		// Bind == manual
		assert.True(t, eqi(Bind(setter, lawF)(x.v, x.err))(Chain(func(s int) (int, error) { return Map(func(t int) int { return setter(t)(s) })(lawF(s)) })(x.v, x.err)))
		// Let == manual
		assert.True(t, eqi(Let(setter, N.Add(1))(x.v, x.err))(Map(func(s int) int { return setter(s + 1)(s) })(x.v, x.err)))
		// LetTo == Let with a constant
		assert.True(t, eqi(LetTo(setter, 3)(x.v, x.err))(Let(setter, F.Constant1[int](3))(x.v, x.err)))
		// BindTo == Map
		assert.True(t, eqi(BindTo(N.Add(1))(x.v, x.err))(Map(N.Add(1))(x.v, x.err)))
		// MapLeft and BiMap
		assert.True(t, eqi(BiMap(F.Constant1[error](errB), N.Add(1))(x.v, x.err))(Flow2(MapLeft[int](F.Constant1[error](errB)), Map(N.Add(1)))(x.v, x.err)))
		// FilterOrElse == Chain . FromPredicate
		assert.True(t, eqi(FilterOrElse(N.MoreThan(0), F.Constant1[int](errB))(x.v, x.err))(Chain(FromPredicate(N.MoreThan(0), F.Constant1[int](errB)))(x.v, x.err)))
		// Fold branches
		assert.Equal(t, x.err != nil, Fold(F.Constant1[error](true), F.Constant1[int](false))(x.v, x.err))
		assert.Equal(t, IsLeft(x.v, x.err), !IsRight(x.v, x.err))
		// ToOption / FromOption round trip
		assert.True(t, eqi(FromOption[int](F.Constant(errLaw))(ToOption(x.v, x.err)))(x.v, x.err))
	}
}

func TestTraversableLaws(t *testing.T) {
	eqa := Eq(EQ.FromEquals(slices.Equal[[]int]))
	for _, as := range [][]int{{1, 2, 3}, {4}} {
		// traverse with Of == Of
		assert.True(t, eqa(TraverseArray(Of[int])(as))(Of(as)))
		assert.True(t, eqa(TraverseArrayWithIndex(func(_ int, a int) (int, error) { return Of(a) })(as))(Of(as)))
	}
	for _, m := range []map[string]int{{"a": 1, "b": 2}, {}} {
		v, err := TraverseRecord[string](Of[int])(m)
		assert.NoError(t, err)
		assert.Equal(t, m, v)
	}
}
