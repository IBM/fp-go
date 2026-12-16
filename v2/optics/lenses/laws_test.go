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

package lenses

import (
	"reflect"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	LT "github.com/IBM/fp-go/v2/optics/lens/testing"
	P "github.com/IBM/fp-go/v2/optics/prism"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func deepEq[A any]() EQ.Eq[A] {
	return EQ.FromEquals(func(x, y A) bool { return reflect.DeepEqual(x, y) })
}

var (
	strEq  = EQ.FromStrictEquals[string]()
	strOEq = O.Eq(strEq)

	matches = []P.Match{
		{},
		{Before: "a", Groups: []string{"x", "y"}, After: "b"},
	}
	namedMatches = []P.NamedMatch{
		{},
		{Before: "a", Groups: map[string]string{"k": "v"}, Full: "f", After: "b"},
	}
)

func TestMatchLenses_Laws(t *testing.T) {
	l := MakeMatchLenses()
	eqs := deepEq[P.Match]()
	strLaws := LT.AssertLaws(t, strEq, eqs)
	strOLaws := LT.AssertLaws(t, strOEq, eqs)
	groupsLaws := LT.AssertLaws(t, deepEq[[]string](), eqs)(l.Groups)
	setSet := LT.LensSetSet[P.Match, string](t, eqs)

	for _, s := range matches {
		assert.True(t, strLaws(l.Before)(s, "new"))
		assert.True(t, strLaws(l.After)(s, "new"))
		assert.True(t, groupsLaws(s, []string{"g"}))
		assert.True(t, setSet(l.Before)(s, "1", "2"))
		for _, a := range []O.Option[string]{O.Some("new"), O.None[string]()} {
			assert.True(t, strOLaws(l.BeforeO)(s, a))
			assert.True(t, strOLaws(l.AfterO)(s, a))
		}
	}
}

func TestMatchRefLenses_Laws(t *testing.T) {
	l := MakeMatchRefLenses()
	eqs := deepEq[*P.Match]()
	strLaws := LT.AssertLaws(t, strEq, eqs)
	strOLaws := LT.AssertLaws(t, strOEq, eqs)
	groupsLaws := LT.AssertLaws(t, deepEq[[]string](), eqs)(l.Groups)

	for _, m := range matches {
		s := &m
		assert.True(t, strLaws(l.Before)(s, "new"))
		assert.True(t, strLaws(l.After)(s, "new"))
		assert.True(t, groupsLaws(s, []string{"g"}))
		for _, a := range []O.Option[string]{O.Some("new"), O.None[string]()} {
			assert.True(t, strOLaws(l.BeforeO)(s, a))
			assert.True(t, strOLaws(l.AfterO)(s, a))
		}
	}
}

func TestNamedMatchLenses_Laws(t *testing.T) {
	l := MakeNamedMatchLenses()
	eqs := deepEq[P.NamedMatch]()
	strLaws := LT.AssertLaws(t, strEq, eqs)
	strOLaws := LT.AssertLaws(t, strOEq, eqs)
	groupsLaws := LT.AssertLaws(t, deepEq[map[string]string](), eqs)(l.Groups)

	for _, s := range namedMatches {
		assert.True(t, strLaws(l.Before)(s, "new"))
		assert.True(t, strLaws(l.Full)(s, "new"))
		assert.True(t, strLaws(l.After)(s, "new"))
		assert.True(t, groupsLaws(s, map[string]string{"g": "h"}))
		for _, a := range []O.Option[string]{O.Some("new"), O.None[string]()} {
			assert.True(t, strOLaws(l.BeforeO)(s, a))
			assert.True(t, strOLaws(l.FullO)(s, a))
			assert.True(t, strOLaws(l.AfterO)(s, a))
		}
	}
}

func TestNamedMatchRefLenses_Laws(t *testing.T) {
	l := MakeNamedMatchRefLenses()
	eqs := deepEq[*P.NamedMatch]()
	strLaws := LT.AssertLaws(t, strEq, eqs)
	strOLaws := LT.AssertLaws(t, strOEq, eqs)
	groupsLaws := LT.AssertLaws(t, deepEq[map[string]string](), eqs)(l.Groups)

	for _, m := range namedMatches {
		s := &m
		assert.True(t, strLaws(l.Before)(s, "new"))
		assert.True(t, strLaws(l.Full)(s, "new"))
		assert.True(t, strLaws(l.After)(s, "new"))
		assert.True(t, groupsLaws(s, map[string]string{"g": "h"}))
		for _, a := range []O.Option[string]{O.Some("new"), O.None[string]()} {
			assert.True(t, strOLaws(l.BeforeO)(s, a))
			assert.True(t, strOLaws(l.FullO)(s, a))
			assert.True(t, strOLaws(l.AfterO)(s, a))
		}
	}
}

func TestMatchPrisms_Laws(t *testing.T) {
	p := MakeMatchPrisms()
	t.Run("GetOption(ReverseGet(a)) == Some(a)", func(t *testing.T) {
		assert.Equal(t, O.Some("x"), p.Before.GetOption(p.Before.ReverseGet("x")))
		assert.Equal(t, O.Some("x"), p.After.GetOption(p.After.ReverseGet("x")))
		assert.Equal(t, O.Some([]string{"g"}), p.Groups.GetOption(p.Groups.ReverseGet([]string{"g"})))
	})
	t.Run("GetOption(s) == Some(a) implies ReverseGet(a) == s", func(t *testing.T) {
		s := P.Match{Before: "x"}
		assert.Equal(t, s, O.MonadFold(p.Before.GetOption(s), func() P.Match { t.Fatal("expected Some"); return s }, p.Before.ReverseGet))
	})
}

func TestNamedMatchPrisms_Laws(t *testing.T) {
	p := MakeNamedMatchPrisms()
	for _, pr := range []P.Prism[P.NamedMatch, string]{p.Before, p.Full, p.After} {
		assert.Equal(t, O.Some("x"), pr.GetOption(pr.ReverseGet("x")))
	}
	g := map[string]string{"k": "v"}
	assert.Equal(t, O.Some(g), p.Groups.GetOption(p.Groups.ReverseGet(g)))
}

func TestAtContext_Laws(t *testing.T) {
	type key string
	l := AtContext[string](key("k"))
	// contexts are compared by the value they hold for the key; Set(None) cannot remove
	// a value from a context, so set-get only holds for Some
	eqs := EQ.ContraMap(l.Get)(strOEq)
	laws := LT.AssertLaws(t, strOEq, eqs)(l)
	for _, s := range []O.Option[string]{O.Some("old"), O.None[string]()} {
		assert.True(t, laws(l.Set(s)(t.Context()), O.Some("v")))
	}
}
