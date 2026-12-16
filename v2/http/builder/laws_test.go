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

package builder

import (
	"net/http"
	"net/url"
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	C "github.com/IBM/fp-go/v2/http/content"
	FD "github.com/IBM/fp-go/v2/http/form"
	HD "github.com/IBM/fp-go/v2/http/headers"
	LT "github.com/IBM/fp-go/v2/optics/lens/testing"
	O "github.com/IBM/fp-go/v2/option"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

// lawBuilders are sample builders used to compare endomorphisms extensionally.
var lawBuilders = A.From(
	Default,
	F.Pipe2(Default, WithURL("https://example.org/a?x=1"), WithHeader(HD.Accept)(C.JSON)),
	F.Pipe3(Default, WithPost, WithJSON(map[string]int{"a": 1}), WithQueryArg("q")("v")),
)

// lawEndos are sample builder endomorphisms touching every property of a builder.
var lawEndos = A.From(
	WithURL("https://example.org/b"),
	WithPut,
	WithHeader(HD.Accept)(C.XML),
	WithoutHeader(HD.Accept),
	WithBearer("token"),
	WithQueryArg("q")("w"),
	WithoutQueryArg("q"),
	WithBytes([]byte("bytes")),
	WithoutBody,
	WithFormData(F.Pipe1(FD.Default, FD.WithValue("f")("1"))),
	Monoid.Empty(),
)

// sameBuilder compares two builders by their observable properties.
func sameBuilder(t *testing.T, expected, actual *Builder) bool {
	return assert.Equal(t, expected.GetHash(), actual.GetHash()) &&
		assert.Equal(t, expected.GetTargetURL(), actual.GetTargetURL()) &&
		assert.Equal(t, expected.GetHeaders(), actual.GetHeaders())
}

// TestMonoid_Laws checks associativity and identity of the builder endomorphism monoid.
func TestMonoid_Laws(t *testing.T) {
	empty := Monoid.Empty()
	for _, b := range lawBuilders {
		for _, f := range lawEndos {
			assert.True(t, sameBuilder(t, f(b), Monoid.Concat(empty, f)(b)), "left identity")
			assert.True(t, sameBuilder(t, f(b), Monoid.Concat(f, empty)(b)), "right identity")
			for _, g := range lawEndos {
				for _, h := range lawEndos {
					assert.True(t, sameBuilder(t,
						Monoid.Concat(Monoid.Concat(f, g), h)(b),
						Monoid.Concat(f, Monoid.Concat(g, h))(b),
					), "associativity")
				}
			}
		}
	}
}

// TestMonoid_Integration checks that concatenation applies the right operand first, like F.Flow2(g, f).
func TestMonoid_Integration(t *testing.T) {
	for _, b := range lawBuilders {
		for _, f := range lawEndos {
			for _, g := range lawEndos {
				assert.True(t, sameBuilder(t, F.Flow2(g, f)(b), Monoid.Concat(f, g)(b)))
			}
		}
	}
}

// TestEndomorphisms_Immutable checks that no builder endomorphism modifies its input.
func TestEndomorphisms_Immutable(t *testing.T) {
	for _, b := range lawBuilders {
		hash := b.GetHash()
		headers := b.GetHeaders().Clone()
		for _, f := range lawEndos {
			_ = f(b)
			assert.Equal(t, hash, b.GetHash())
			assert.Equal(t, headers, b.GetHeaders())
		}
	}
}

// TestLenses_Laws checks get-set, set-get and set-set for the lenses on builder properties.
func TestLenses_Laws(t *testing.T) {
	builderEq := EQ.FromEquals(func(x, y *Builder) bool {
		return x.GetHash() == y.GetHash() && x.GetURL() == y.GetURL()
	})
	strLaws := LT.AssertLaws(t, EQ.FromEquals(S.Eq), builderEq)
	optLaws := LT.AssertLaws(t, O.Eq(EQ.FromEquals(S.Eq)), builderEq)
	queryLaws := LT.AssertLaws(t, EQ.FromEquals(func(x, y url.Values) bool { return x.Encode() == y.Encode() }), builderEq)

	for _, b := range lawBuilders {
		for _, u := range []string{"", "https://example.org/c"} {
			assert.True(t, strLaws(URL)(b, u))
			assert.True(t, strLaws(Url)(b, u))
		}
		for _, m := range []string{http.MethodGet, http.MethodPatch} {
			assert.True(t, strLaws(Method)(b, m))
		}
		for _, q := range []url.Values{{}, {"k": {"1", "2"}}} {
			assert.True(t, queryLaws(Query)(b, q))
		}
		for _, v := range []Option[string]{O.None[string](), O.Some("v")} {
			assert.True(t, optLaws(QueryArg("arg"))(b, v))
			assert.True(t, optLaws(Header(HD.XRequestID))(b, v))
		}
	}
}

// TestDeprecatedAliases_Integration checks that deprecated spellings behave like their replacements.
func TestDeprecatedAliases_Integration(t *testing.T) {
	for _, b := range lawBuilders {
		u := "https://example.org/d?y=2"
		assert.True(t, sameBuilder(t, WithURL(u)(b), WithUrl(u)(b)))
		assert.True(t, sameBuilder(t, URL.Set(u)(b), Url.Set(u)(b)))
		assert.Equal(t, b.GetURL(), b.GetUrl())
		assert.Equal(t, b.GetTargetURL(), b.GetTargetUrl())
		assert.True(t, sameBuilder(t, WithJSON(42)(b), WithJson(42)(b)))
	}
}

// TestHeader_EdgeCases checks that headers are accessed case-insensitively.
func TestHeader_EdgeCases(t *testing.T) {
	b := F.Pipe1(Default, WithHeader("x-custom")("v"))

	assert.Equal(t, O.Some("v"), b.GetHeader("X-Custom"))
	assert.Equal(t, O.Some("v"), Header("X-CUSTOM").Get(b))
	assert.Equal(t, []string{"v"}, b.GetHeaderValues("X-Custom"))
	assert.Equal(t, O.None[string](), F.Pipe1(b, WithoutHeader("X-Custom")).GetHeader("x-custom"))
	assert.Equal(t, O.Some("w"), F.Pipe1(b, WithHeader("X-CUSTOM")("w")).GetHeader("x-custom"))
}
