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
	"errors"
	"net/url"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/optics/lens"
	LT "github.com/IBM/fp-go/v2/optics/lens/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

var (
	boolEq = EQ.FromStrictEquals[bool]()
	errEq  = EQ.FromStrictEquals[error]()

	urls = []url.URL{
		{},
		{Scheme: "https", User: url.UserPassword("u", "p"), Host: "example.com:8080", Path: "/a b", RawPath: "/a%20b", RawQuery: "x=1", Fragment: "f", RawFragment: "f", ForceQuery: true},
		{Scheme: "mailto", Opaque: "a@b.c", OmitHost: true},
	}

	sentinel  = errors.New("boom")
	urlErrors = []url.Error{
		{},
		{Op: "Get", URL: "https://example.com", Err: sentinel},
	}
)

// assertStringLenses checks the lens laws for a plain and an option lens on all sources.
func assertStringLenses[S any](t *testing.T, eqs EQ.Eq[S], sources []S, l L.Lens[S, string], lo L.Lens[S, O.Option[string]]) {
	t.Helper()
	laws := LT.AssertLaws(t, strEq, eqs)(l)
	lawsO := LT.AssertLaws(t, strOEq, eqs)(lo)
	for _, s := range sources {
		assert.True(t, laws(s, "new"))
		assert.True(t, laws(s, ""))
		for _, a := range []O.Option[string]{O.Some("new"), O.None[string]()} {
			assert.True(t, lawsO(s, a))
		}
	}
}

func TestMakeURLLenses_Laws(t *testing.T) {
	l := MakeURLLenses()
	eqs := deepEq[url.URL]()
	assertStringLenses(t, eqs, urls, l.Scheme, l.SchemeO)
	assertStringLenses(t, eqs, urls, l.Opaque, l.OpaqueO)
	assertStringLenses(t, eqs, urls, l.Host, l.HostO)
	assertStringLenses(t, eqs, urls, l.Path, l.PathO)
	assertStringLenses(t, eqs, urls, l.RawPath, l.RawPathO)
	assertStringLenses(t, eqs, urls, l.RawQuery, l.RawQueryO)
	assertStringLenses(t, eqs, urls, l.Fragment, l.FragmentO)
	assertStringLenses(t, eqs, urls, l.RawFragment, l.RawFragmentO)

	boolLaws := LT.AssertLaws(t, boolEq, eqs)
	boolOLaws := LT.AssertLaws(t, O.Eq(boolEq), eqs)
	userLaws := LT.AssertLaws(t, deepEq[*url.Userinfo](), eqs)(l.User)
	userOLaws := LT.AssertLaws(t, O.Eq(deepEq[*url.Userinfo]()), eqs)(l.UserO)
	for _, s := range urls {
		for _, b := range []bool{true, false} {
			assert.True(t, boolLaws(l.OmitHost)(s, b))
			assert.True(t, boolLaws(l.ForceQuery)(s, b))
		}
		for _, b := range []O.Option[bool]{O.Some(true), O.None[bool]()} {
			assert.True(t, boolOLaws(l.OmitHostO)(s, b))
			assert.True(t, boolOLaws(l.ForceQueryO)(s, b))
		}
		assert.True(t, userLaws(s, url.User("x")))
		assert.True(t, userOLaws(s, O.Some(url.User("x"))))
		assert.True(t, userOLaws(s, O.None[*url.Userinfo]()))
	}
}

func TestMakeURLRefLenses_Laws(t *testing.T) {
	l := MakeURLRefLenses()
	eqs := deepEq[*url.URL]()
	refs := make([]*url.URL, len(urls))
	for i := range urls {
		u := urls[i]
		refs[i] = &u
	}
	assertStringLenses(t, eqs, refs, l.Scheme, l.SchemeO)
	assertStringLenses(t, eqs, refs, l.Opaque, l.OpaqueO)
	assertStringLenses(t, eqs, refs, l.Host, l.HostO)
	assertStringLenses(t, eqs, refs, l.Path, l.PathO)
	assertStringLenses(t, eqs, refs, l.RawPath, l.RawPathO)
	assertStringLenses(t, eqs, refs, l.RawQuery, l.RawQueryO)
	assertStringLenses(t, eqs, refs, l.Fragment, l.FragmentO)
	assertStringLenses(t, eqs, refs, l.RawFragment, l.RawFragmentO)

	boolLaws := LT.AssertLaws(t, boolEq, eqs)
	boolOLaws := LT.AssertLaws(t, O.Eq(boolEq), eqs)
	userLaws := LT.AssertLaws(t, deepEq[*url.Userinfo](), eqs)(l.User)
	userOLaws := LT.AssertLaws(t, O.Eq(deepEq[*url.Userinfo]()), eqs)(l.UserO)
	for _, s := range refs {
		for _, b := range []bool{true, false} {
			assert.True(t, boolLaws(l.OmitHost)(s, b))
			assert.True(t, boolLaws(l.ForceQuery)(s, b))
		}
		for _, b := range []O.Option[bool]{O.Some(true), O.None[bool]()} {
			assert.True(t, boolOLaws(l.OmitHostO)(s, b))
			assert.True(t, boolOLaws(l.ForceQueryO)(s, b))
		}
		assert.True(t, userLaws(s, url.User("x")))
		assert.True(t, userOLaws(s, O.Some(url.User("x"))))
		assert.True(t, userOLaws(s, O.None[*url.Userinfo]()))
	}

	t.Run("setters do not mutate the source", func(t *testing.T) {
		u := &url.URL{Scheme: "http", Host: "a"}
		updated := l.Scheme.Set("https")(u)
		assert.Equal(t, "http", u.Scheme)
		assert.Equal(t, "https", updated.Scheme)
	})
}

func TestMakeErrorLenses_Laws(t *testing.T) {
	l := MakeErrorLenses()
	eqs := deepEq[url.Error]()
	assertStringLenses(t, eqs, urlErrors, l.Op, l.OpO)
	assertStringLenses(t, eqs, urlErrors, l.URL, l.URLO)

	errLaws := LT.AssertLaws(t, errEq, eqs)(l.Err)
	errOLaws := LT.AssertLaws(t, O.Eq(errEq), eqs)(l.ErrO)
	for _, s := range urlErrors {
		assert.True(t, errLaws(s, sentinel))
		assert.True(t, errLaws(s, nil))
		assert.True(t, errOLaws(s, O.Some(sentinel)))
		assert.True(t, errOLaws(s, O.None[error]()))
	}
}

func TestMakeErrorRefLenses_Laws(t *testing.T) {
	l := MakeErrorRefLenses()
	eqs := deepEq[*url.Error]()
	refs := make([]*url.Error, len(urlErrors))
	for i := range urlErrors {
		e := urlErrors[i]
		refs[i] = &e
	}
	assertStringLenses(t, eqs, refs, l.Op, l.OpO)
	assertStringLenses(t, eqs, refs, l.URL, l.URLO)

	errLaws := LT.AssertLaws(t, errEq, eqs)(l.Err)
	errOLaws := LT.AssertLaws(t, O.Eq(errEq), eqs)(l.ErrO)
	for _, s := range refs {
		assert.True(t, errLaws(s, sentinel))
		assert.True(t, errOLaws(s, O.Some(sentinel)))
		assert.True(t, errOLaws(s, O.None[error]()))
	}

	t.Run("setting the current value returns the same pointer", func(t *testing.T) {
		e := &url.Error{Op: "Get"}
		assert.Same(t, e, l.Op.Set("Get")(e))
	})
}

func TestMakeUserinfoRefLenses_Success(t *testing.T) {
	l := MakeUserinfoRefLenses()

	t.Run("username keeps the password", func(t *testing.T) {
		u := l.Username.Set("bob")(url.UserPassword("alice", "secret"))
		assert.Equal(t, "bob", u.Username())
		pwd, ok := u.Password()
		assert.True(t, ok)
		assert.Equal(t, "secret", pwd)
	})

	t.Run("username without password stays without password", func(t *testing.T) {
		u := l.Username.Set("bob")(url.User("alice"))
		_, ok := u.Password()
		assert.False(t, ok)
	})

	t.Run("password", func(t *testing.T) {
		assert.Equal(t, "", l.Password.Get(url.User("alice")))
		u := l.Password.Set("pw")(url.User("alice"))
		assert.Equal(t, "pw", l.Password.Get(u))
		assert.Equal(t, "alice", u.Username())
	})

	t.Run("optional password distinguishes absent and empty", func(t *testing.T) {
		assert.Equal(t, O.None[string](), l.PasswordO.Get(url.User("alice")))
		assert.Equal(t, O.Some(""), l.PasswordO.Get(url.UserPassword("alice", "")))
		removed := l.PasswordO.Set(O.None[string]())(url.UserPassword("alice", "pw"))
		_, ok := removed.Password()
		assert.False(t, ok)
		assert.Equal(t, "alice", removed.Username())
	})

	t.Run("optional username maps empty to None", func(t *testing.T) {
		assert.Equal(t, O.None[string](), l.UsernameO.Get(url.User("")))
		assert.Equal(t, O.Some("alice"), l.UsernameO.Get(url.User("alice")))
	})
}

func TestMakeUserinfoRefLenses_Laws(t *testing.T) {
	l := MakeUserinfoRefLenses()
	eqs := deepEq[*url.Userinfo]()
	sources := []*url.Userinfo{url.User("alice"), url.UserPassword("alice", "pw")}
	usernameLaws := LT.AssertLaws(t, strEq, eqs)(l.Username)
	passwordLaws := LT.AssertLaws(t, strEq, eqs)(l.Password)
	passwordOLaws := LT.AssertLaws(t, strOEq, eqs)(l.PasswordO)
	for _, s := range sources {
		assert.True(t, usernameLaws(s, "bob"))
		assert.True(t, passwordLaws(s, "x"))
		for _, a := range []O.Option[string]{O.Some("x"), O.Some(""), O.None[string]()} {
			assert.True(t, passwordOLaws(s, a))
		}
	}
}
