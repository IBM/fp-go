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

package option

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/lazy"
	"github.com/stretchr/testify/assert"
)

// optionsInt are the sample Options used by the law tests.
var optionsInt = []tup[int]{mk(Some(1)), mk(Some(2)), mk(None[int]())}

// TestAltLaws_Success verifies associativity of Alt and None as its identity.
func TestAltLaws_Success(t *testing.T) {
	eq := FromStrictEquals[int]()
	alt := func(y tup[int]) Operator[int, int] {
		return Alt(func() (int, bool) { return y.V, y.Ok })
	}
	for _, x := range optionsInt {
		// left and right identity
		assert.True(t, eq(Alt(None[int])(x.V, x.Ok))(x.V, x.Ok))
		assert.True(t, eq(alt(x)(None[int]()))(x.V, x.Ok))
		for _, y := range optionsInt {
			for _, z := range optionsInt {
				l1, l1ok := alt(z)(alt(y)(x.V, x.Ok))
				r1, r1ok := alt(mk(alt(z)(y.V, y.Ok)))(x.V, x.Ok)
				assert.True(t, eq(l1, l1ok)(r1, r1ok))
			}
		}
	}
}

// TestDerivedLaws_Success verifies the derived operators against their definitions.
func TestDerivedLaws_Success(t *testing.T) {
	eq := FromStrictEquals[int]()
	eqs := FromStrictEquals[string]()
	k := func(a int) (string, bool) { return strconv.Itoa(a), a > 1 }
	set := func(s string) func(int) string { return func(i int) string { return s + strconv.Itoa(i) } }

	for _, x := range optionsInt {
		// ChainFirst keeps the original value and propagates failure of f
		cf, cfok := ChainFirst(k)(x.V, x.Ok)
		_, kok := Chain(k)(x.V, x.Ok)
		assert.Equal(t, kok, cfok)
		assert.True(t, !cfok || cf == x.V)

		// Bind == Chain with a manual setter, Let == Map with a manual setter
		assert.True(t, eqs(Bind(set, k)(x.V, x.Ok))(Chain(func(s int) (string, bool) {
			return Map(func(a string) string { return set(a)(s) })(k(s))
		})(x.V, x.Ok)))
		assert.True(t, eqs(Let(set, strconv.Itoa)(x.V, x.Ok))(Map(func(s int) string { return set(strconv.Itoa(s))(s) })(x.V, x.Ok)))
		assert.True(t, eqs(LetTo(set, "c")(x.V, x.Ok))(Map(set("c"))(x.V, x.Ok)))

		// ApS == Ap with a Map
		assert.True(t, eqs(ApS(set)(Some("p"))(x.V, x.Ok))(Ap[string](x.V, x.Ok)(Map(set)(Some("p")))))

		// Flap == Ap with a fixed value
		assert.True(t, eq(Flap[int](x.V)(Some(utils.Double)))(Ap[int](x.V, true)(Some(utils.Double))))

		// GetOrElse and Reduce are Folds
		assert.Equal(t, Fold(lazy.Of(-1), F.Identity[int])(x.V, x.Ok), GetOrElse(lazy.Of(-1))(x.V, x.Ok))
		assert.Equal(t, Fold(lazy.Of(10), F.Bind1st(utils.Sum, 10))(x.V, x.Ok), Reduce(utils.Sum, 10)(x.V, x.Ok))
	}
}

// TestFoldLaws_Success verifies that Fold of Some and None hits the right branch.
func TestFoldLaws_Success(t *testing.T) {
	fold := Fold(lazy.Of("none"), strconv.Itoa)
	assert.Equal(t, "42", fold(Of(42)))
	assert.Equal(t, "none", fold(None[int]()))
}

// TestTraverseLaws_Success verifies that traversing with Of yields Of.
func TestTraverseLaws_Success(t *testing.T) {
	as := []int{1, 2, 3}
	assert.Equal(t, mk(Of(as)), mk(TraverseArray(Of[int])(as)))
	assert.Equal(t, mk(Of(as)), mk(TraverseArrayWithIndex(func(_ int, a int) (int, bool) { return Of(a) })(as)))
	m := map[string]int{"a": 1, "b": 2}
	assert.Equal(t, mk(Of(m)), mk(TraverseRecord[string](Of[int])(m)))
	assert.Equal(t, mk(Of(m)), mk(TraverseRecordWithIndex(func(_ string, a int) (int, bool) { return Of(a) })(m)))
}
