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

package prism

import (
	"encoding/base64"
	"errors"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"testing"
	"time"

	E "github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	PT "github.com/IBM/fp-go/v2/optics/prism/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func deepEq[T any]() eq.Eq[T] {
	return eq.FromEquals(func(x, y T) bool { return reflect.DeepEqual(x, y) })
}

func strictEq[T comparable]() eq.Eq[T] {
	return eq.FromStrictEquals[T]()
}

// TestPrismLaws_Success checks the prism laws for the predefined prisms on canonical inputs.
func TestPrismLaws_Success(t *testing.T) {
	t.Run("FromEncoding", func(t *testing.T) {
		laws := PT.AssertLaws(t, deepEq[[]byte](), strictEq[string]())(FromEncoding(base64.StdEncoding))
		assert.True(t, laws("SGVsbG8=", []byte("Hello")))
		assert.True(t, laws("!!!", []byte{}))
	})

	t.Run("ParseURL", func(t *testing.T) {
		u, _ := url.Parse("https://example.com/a?b=c")
		laws := PT.AssertLaws(t, eq.FromEquals(func(x, y *url.URL) bool { return x.String() == y.String() }), strictEq[string]())(ParseURL())
		assert.True(t, laws("https://example.com/a?b=c", u))
		assert.True(t, laws("ht tp://bad", u))
	})

	t.Run("InstanceOf", func(t *testing.T) {
		laws := PT.AssertLaws(t, strictEq[int](), strictEq[any]())(InstanceOf[int]())
		assert.True(t, laws(42, 1))
		assert.True(t, laws("x", 2))
	})

	t.Run("ParseDate", func(t *testing.T) {
		laws := PT.AssertLaws(t, eq.FromEquals(time.Time.Equal), strictEq[string]())(ParseDate("2006-01-02"))
		assert.True(t, laws("2024-03-15", time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)))
		assert.True(t, laws("nope", time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)))
	})

	t.Run("Deref", func(t *testing.T) {
		laws := PT.AssertLaws(t, strictEq[int](), eq.FromEquals(func(x, y *int) bool { return *x == *y }))(Deref[int]())
		assert.True(t, laws(F.Ref(3), 4))
		assert.True(t, laws(nil, 4))
	})

	t.Run("FromEither and FromResult", func(t *testing.T) {
		laws := PT.AssertLaws(t, strictEq[int](), E.FromStrictEquals[error, int]())(FromEither[error, int]())
		assert.True(t, laws(E.Right[error](1), 2))
		assert.True(t, laws(E.Left[int](errors.New("x")), 2))
		resLaws := PT.AssertLaws(t, strictEq[int](), E.FromStrictEquals[error, int]())(FromResult[int]())
		assert.True(t, resLaws(E.Right[error](1), 2))
	})

	t.Run("FromZero, FromNonZero, NonEmptyString", func(t *testing.T) {
		zero := PT.AssertLaws(t, strictEq[int](), strictEq[int]())(FromZero[int]())
		assert.True(t, zero(0, 0))
		assert.True(t, zero(5, 0))
		nonZero := PT.AssertLaws(t, strictEq[int](), strictEq[int]())(FromNonZero[int]())
		assert.True(t, nonZero(0, 7))
		assert.True(t, nonZero(5, 7))
		nes := PT.AssertLaws(t, strictEq[string](), strictEq[string]())(NonEmptyString())
		assert.True(t, nes("", "a"))
		assert.True(t, nes("b", "a"))
	})

	t.Run("RegexMatcher", func(t *testing.T) {
		p := RegexMatcher(regexp.MustCompile(`(\d+)(x)?`))
		laws := PT.AssertLaws(t, deepEq[Match](), strictEq[string]())(p)
		assert.True(t, laws("a 12 b", Match{Before: "c", Groups: []string{"34", "34", ""}, After: "d"}))
		assert.True(t, laws("no digits", Match{Before: "", Groups: []string{"1", "1", ""}, After: ""}))
	})

	t.Run("RegexNamedMatcher", func(t *testing.T) {
		p := RegexNamedMatcher(regexp.MustCompile(`(?P<n>\d+)`))
		laws := PT.AssertLaws(t, deepEq[NamedMatch](), strictEq[string]())(p)
		assert.True(t, laws("a 12 b", NamedMatch{Before: "c", Groups: map[string]string{"n": "34"}, Full: "34", After: "d"}))
		assert.True(t, laws("none", NamedMatch{Before: "", Groups: map[string]string{"n": "1"}, Full: "1", After: ""}))
	})

	t.Run("numeric and bool parsers", func(t *testing.T) {
		ints := PT.AssertLaws(t, strictEq[int](), strictEq[string]())(ParseInt())
		ints64 := PT.AssertLaws(t, strictEq[int64](), strictEq[string]())(ParseInt64())
		bools := PT.AssertLaws(t, strictEq[bool](), strictEq[string]())(ParseBool())
		f32 := PT.AssertLaws(t, strictEq[float32](), strictEq[string]())(ParseFloat32())
		f64 := PT.AssertLaws(t, strictEq[float64](), strictEq[string]())(ParseFloat64())
		for i := range 5 {
			assert.True(t, ints(strconv.Itoa(i-2), i))
			assert.True(t, ints64(strconv.Itoa(i-2), int64(i)))
			assert.True(t, f32("1.5", float32(i)/4))
			assert.True(t, f64("-2.25", float64(i)/8))
		}
		assert.True(t, bools("true", false))
		assert.True(t, bools("false", true))
		assert.True(t, ints("x", 1))
	})

	t.Run("FromOption", func(t *testing.T) {
		laws := PT.AssertLaws(t, strictEq[int](), O.FromStrictEquals[int]())(FromOption[int]())
		assert.True(t, laws(O.Some(1), 2))
		assert.True(t, laws(O.None[int](), 2))
	})

	t.Run("ParseJSON", func(t *testing.T) {
		type person struct {
			Name string `json:"name"`
		}
		laws := PT.AssertLaws(t, strictEq[person](), deepEq[[]byte]())(ParseJSON[person]())
		assert.True(t, laws([]byte(`{"name":"a"}`), person{Name: "b"}))
		assert.True(t, laws([]byte(`{bad`), person{Name: "b"}))
	})

	t.Run("Head and At", func(t *testing.T) {
		head := PT.AssertLaws(t, strictEq[int](), deepEq[[]int]())(Head[int]())
		assert.True(t, head([]int{1}, 2))
		assert.True(t, head(nil, 2))
		at := PT.AssertLaws(t, strictEq[int](), deepEq[[]int]())(At[int]()(2))
		assert.True(t, at([]int{0, 0, 3}, 2))
		assert.True(t, at([]int{1}, 2))
	})

	t.Run("Id and FromPredicate", func(t *testing.T) {
		id := PT.AssertLaws(t, strictEq[int](), strictEq[int]())(Id[int]())
		pos := PT.AssertLaws(t, strictEq[int](), strictEq[int]())(FromPredicate(N.MoreThan(0)))
		for i := range 5 {
			assert.True(t, id(i, i+1))
			assert.True(t, pos(i-2, i+1))
		}
	})

	t.Run("FromLand and FromBounce", func(t *testing.T) {
		land := FromLand[int, string]()
		bounce := FromBounce[int, string]()
		assert.Equal(t, O.Some("x"), land.GetOption(land.ReverseGet("x")))
		assert.Equal(t, O.Some(3), bounce.GetOption(bounce.ReverseGet(3)))
	})
}

// TestPrismComposeLaws_Success checks associativity and identity of prism composition.
func TestPrismComposeLaws_Success(t *testing.T) {
	laws := PT.AssertComposeLaws[Option[string], string, int, int](t, strictEq[int](), O.FromStrictEquals[string]())(
		FromOption[string](),
		ParseInt(),
		FromNonZero[int](),
	)
	for _, s := range []Option[string]{O.Some("12"), O.Some("0"), O.Some("x"), O.None[string]()} {
		for i := range 3 {
			assert.True(t, laws(s, i))
		}
	}
}

// TestPrismNames_Success pins the names of the predefined prisms.
func TestPrismNames_Success(t *testing.T) {
	re := regexp.MustCompile(`\d+`)
	assert.Equal(t, "PrismFromEncoding", FromEncoding(base64.StdEncoding).String())
	assert.Equal(t, "PrismParseURL", ParseURL().String())
	assert.Equal(t, "PrismInstanceOf[int]", InstanceOf[int]().String())
	assert.Equal(t, "PrismParseDate", ParseDate("2006").String())
	assert.Equal(t, "PrismDeref", Deref[int]().String())
	assert.Equal(t, "PrismFromEither", FromEither[error, int]().String())
	assert.Equal(t, "PrismFromEither", FromResult[int]().String())
	assert.Equal(t, "PrismFromZero", FromZero[int]().String())
	assert.Equal(t, "PrismFromNonZero", FromNonZero[int]().String())
	assert.Equal(t, "PrismFromNonZero", NonEmptyString().String())
	assert.Equal(t, `PrismRegex[\d+]`, RegexMatcher(re).String())
	assert.Equal(t, "GenericPrism", RegexNamedMatcher(re).String())
	assert.Equal(t, "PrismParseInt", ParseInt().String())
	assert.Equal(t, "PrismParseInt64", ParseInt64().String())
	assert.Equal(t, "PrismParseBool", ParseBool().String())
	assert.Equal(t, "ParseFloat32", ParseFloat32().String())
	assert.Equal(t, "PrismParseFloat64", ParseFloat64().String())
	assert.Equal(t, "PrismFromOption", FromOption[int]().String())
	assert.Equal(t, "JSON", ParseJSON[int]().String())
	assert.Equal(t, "Head", Head[int]().String())
	assert.Equal(t, "At", At[int]()(1).String())
	assert.Equal(t, "At", At[int]()(-1).String())
	assert.Equal(t, "PrismIdentity", Id[int]().String())
	assert.Equal(t, "PrismWithPredicate", FromPredicate(N.MoreThan(0)).String())
	assert.Equal(t, "PrismFromLand", FromLand[int, int]().String())
	assert.Equal(t, "PrismFromBounce", FromBounce[int, int]().String())
	assert.Equal(t, "GenericPrism", MakePrism(O.Some[int], F.Identity[int]).String())
	assert.Equal(t, "custom", MakePrismWithName(O.Some[int], F.Identity[int], "custom").String())
	assert.Equal(t, "Error.Op", MakeErrorPrisms().Op.String())
	assert.Equal(t, "URL.Scheme", MakeURLPrisms().Scheme.String())
}

// TestPrismCombinators_Success characterises Id, Some, IMap and AsTraversal.
func TestPrismCombinators_Success(t *testing.T) {
	t.Run("Id", func(t *testing.T) {
		id := Id[string]()
		assert.Equal(t, O.Some("a"), id.GetOption("a"))
		assert.Equal(t, "b", id.ReverseGet("b"))
	})

	t.Run("Some", func(t *testing.T) {
		p := Some(Id[Option[int]]())
		assert.Equal(t, O.Some(3), p.GetOption(O.Some(3)))
		assert.Equal(t, O.None[int](), p.GetOption(O.None[int]()))
		assert.Equal(t, O.Some(4), p.ReverseGet(4))
	})

	t.Run("IMap", func(t *testing.T) {
		p := IMap[string](strconv.Itoa, func(s string) int { n, _ := strconv.Atoi(s); return n })(ParseInt())
		assert.Equal(t, O.Some("42"), p.GetOption("42"))
		assert.Equal(t, O.None[string](), p.GetOption("x"))
		assert.Equal(t, "7", p.ReverseGet("7"))
		assert.Equal(t, "PrismIMap[PrismParseInt]", p.String())
	})

	t.Run("AsTraversal", func(t *testing.T) {
		type traversal func(func(int) Option[int]) func(string) Option[string]
		tr := AsTraversal[traversal](O.Of[string], O.Map[int, string])(ParseInt())
		assert.Equal(t, O.Some("43"), tr(F.Flow2(N.Add(1), O.Of[int]))("42"))
		assert.Equal(t, O.Some("x"), tr(F.Flow2(N.Add(1), O.Of[int]))("x"))
		assert.Equal(t, O.None[string](), tr(F.Constant1[int](O.None[int]()))("42"))
	})
}

// TestPrismConstructors_EdgeCases characterises corner cases of the predefined prisms.
func TestPrismConstructors_EdgeCases(t *testing.T) {
	t.Run("RegexMatcher non participating group", func(t *testing.T) {
		m := RegexMatcher(regexp.MustCompile(`(a)|(b)`)).GetOption("xbz")
		assert.Equal(t, O.Some(Match{Before: "x", Groups: []string{"b", "", "b"}, After: "z"}), m)
	})

	t.Run("RegexNamedMatcher skips unnamed and non participating groups", func(t *testing.T) {
		m := RegexNamedMatcher(regexp.MustCompile(`(?P<a>a)|(?P<b>b)|(c)`)).GetOption("xbz")
		assert.Equal(t, O.Some(NamedMatch{Before: "x", Groups: map[string]string{"b": "b"}, Full: "b", After: "z"}), m)
		assert.Equal(t, O.None[NamedMatch](), RegexNamedMatcher(regexp.MustCompile(`q`)).GetOption("xbz"))
	})

	t.Run("RegexMatcher empty match", func(t *testing.T) {
		m := RegexMatcher(regexp.MustCompile(`x*`)).GetOption("ab")
		assert.Equal(t, O.Some(Match{Before: "", Groups: []string{""}, After: "ab"}), m)
	})

	t.Run("ParseFloat32 overflow and formatting", func(t *testing.T) {
		assert.Equal(t, O.None[float32](), ParseFloat32().GetOption("1e40"))
		assert.Equal(t, O.None[float32](), ParseFloat32().GetOption("abc"))
		assert.Equal(t, "0.1", ParseFloat32().ReverseGet(0.1))
		assert.Equal(t, "0.1", ParseFloat64().ReverseGet(0.1))
	})

	t.Run("ParseInt64 and ParseBool failures", func(t *testing.T) {
		assert.Equal(t, O.None[int64](), ParseInt64().GetOption("9223372036854775808"))
		assert.Equal(t, O.None[bool](), ParseBool().GetOption("maybe"))
		assert.Equal(t, "-5", ParseInt64().ReverseGet(-5))
	})

	t.Run("ParseJSON marshal failure yields empty bytes", func(t *testing.T) {
		assert.Equal(t, []byte(nil), ParseJSON[chan int]().ReverseGet(make(chan int)))
	})

	t.Run("At negative index", func(t *testing.T) {
		p := At[int]()(-1)
		assert.Equal(t, O.None[int](), p.GetOption([]int{1, 2}))
		assert.Nil(t, p.ReverseGet(3))
	})

	t.Run("At reverse get", func(t *testing.T) {
		assert.Equal(t, []int{0, 0, 5}, At[int]()(2).ReverseGet(5))
	})
}

// TestFieldPrisms_Success characterises every field prism of MakeURLPrisms and MakeErrorPrisms.
func TestFieldPrisms_Success(t *testing.T) {
	user := url.User("u")
	u := url.URL{
		Scheme: "s", Opaque: "o", User: user, Host: "h", Path: "p", RawPath: "rp",
		OmitHost: true, ForceQuery: true, RawQuery: "q", Fragment: "f", RawFragment: "rf",
	}
	ps := MakeURLPrisms()

	checkString := func(name string, p Prism[url.URL, string], value string, expected url.URL) {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, O.Some(value), p.GetOption(u))
			assert.Equal(t, O.None[string](), p.GetOption(url.URL{}))
			assert.Equal(t, expected, p.ReverseGet(value))
			assert.Equal(t, "URL."+name, p.String())
		})
	}
	checkString("Scheme", ps.Scheme, "s", url.URL{Scheme: "s"})
	checkString("Opaque", ps.Opaque, "o", url.URL{Opaque: "o"})
	checkString("Host", ps.Host, "h", url.URL{Host: "h"})
	checkString("Path", ps.Path, "p", url.URL{Path: "p"})
	checkString("RawPath", ps.RawPath, "rp", url.URL{RawPath: "rp"})
	checkString("RawQuery", ps.RawQuery, "q", url.URL{RawQuery: "q"})
	checkString("Fragment", ps.Fragment, "f", url.URL{Fragment: "f"})
	checkString("RawFragment", ps.RawFragment, "rf", url.URL{RawFragment: "rf"})

	checkBool := func(name string, p Prism[url.URL, bool], expected url.URL) {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, O.Some(true), p.GetOption(u))
			assert.Equal(t, O.None[bool](), p.GetOption(url.URL{}))
			assert.Equal(t, expected, p.ReverseGet(true))
			assert.Equal(t, "URL."+name, p.String())
		})
	}
	checkBool("OmitHost", ps.OmitHost, url.URL{OmitHost: true})
	checkBool("ForceQuery", ps.ForceQuery, url.URL{ForceQuery: true})

	t.Run("User", func(t *testing.T) {
		assert.Equal(t, O.Some(user), ps.User.GetOption(u))
		assert.Equal(t, O.None[*url.Userinfo](), ps.User.GetOption(url.URL{}))
		assert.Equal(t, url.URL{User: user}, ps.User.ReverseGet(user))
	})

	t.Run("Error", func(t *testing.T) {
		err := errors.New("e")
		es := MakeErrorPrisms()
		ue := url.Error{Op: "op", URL: "u", Err: err}
		assert.Equal(t, O.Some("op"), es.Op.GetOption(ue))
		assert.Equal(t, O.Some("u"), es.URL.GetOption(ue))
		assert.Equal(t, O.Some(err), es.Err.GetOption(ue))
		assert.Equal(t, O.None[string](), es.Op.GetOption(url.Error{}))
		assert.Equal(t, O.None[string](), es.URL.GetOption(url.Error{}))
		assert.Equal(t, O.None[error](), es.Err.GetOption(url.Error{}))
		assert.Equal(t, url.Error{Op: "x"}, es.Op.ReverseGet("x"))
		assert.Equal(t, url.Error{URL: "x"}, es.URL.ReverseGet("x"))
		assert.Equal(t, url.Error{Err: err}, es.Err.ReverseGet(err))
		assert.Equal(t, "Error.URL", es.URL.String())
		assert.Equal(t, "Error.Err", es.Err.String())
	})
}
