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

package codec

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/optics/codec/validation"
	"github.com/IBM/fp-go/v2/optics/iso"
	"github.com/IBM/fp-go/v2/optics/prism"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/pair"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

type (
	lawUserID int
	lawKey    string
	lawPerson struct {
		Name string
		Age  int
	}
)

func (k lawKey) String() string { return string(k) }

var lawContext = Context{{Key: "root", Type: "law"}}

// assertRoundTrip checks the invariant decode(encode(a)) == Success(a).
func assertRoundTrip[A, O, I any](t *testing.T, c Type[A, O, I], toInput func(O) I, samples ...A) {
	t.Helper()
	for _, a := range samples {
		assert.Equal(t, validation.Success(a), c.Decode(toInput(c.Encode(a))), "round trip of %v through %s", a, c)
	}
}

// assertReverseRoundTrip checks the invariant encode(decode(i)) == i for canonical inputs.
func assertReverseRoundTrip[A, I any](t *testing.T, c Type[A, I, I], inputs ...I) {
	t.Helper()
	for _, i := range inputs {
		assert.Equal(t, validation.Success(i), either.Map[validation.Errors](c.Encode)(c.Decode(i)), "reverse round trip of %v through %s", i, c)
	}
}

// assertSameValidate checks that two codecs validate all inputs identically (including errors).
func assertSameValidate[A, O1, O2, I any](t *testing.T, l Type[A, O1, I], r Type[A, O2, I], inputs ...I) {
	t.Helper()
	for _, i := range inputs {
		assert.Equal(t, l.Validate(i)(lawContext), r.Validate(i)(lawContext), "validate %v", i)
	}
}

// assertSameSuccess checks that two codecs decode all inputs to the same optional value.
func assertSameSuccess[A, O1, O2, I any](t *testing.T, l Type[A, O1, I], r Type[A, O2, I], inputs ...I) {
	t.Helper()
	for _, i := range inputs {
		assert.Equal(t, either.ToOption(l.Decode(i)), either.ToOption(r.Decode(i)), "decode %v", i)
	}
}

func lawPositive() Prism[int, int] {
	return prism.MakePrismWithName(option.FromPredicate(N.MoreThan(0)), F.Identity[int], "Positive")
}

func lawEven() Prism[int, int] {
	return prism.MakePrismWithName(option.FromPredicate(func(n int) bool { return n%2 == 0 }), F.Identity[int], "Even")
}

func lawUserIDIso() Iso[int, lawUserID] {
	return iso.MakeIso(func(i int) lawUserID { return lawUserID(i) }, func(u lawUserID) int { return int(u) })
}

func lawErrors[A any](t *testing.T, v Validation[A]) validation.Errors {
	t.Helper()
	return F.Pipe1(v, either.Fold(
		F.Identity[validation.Errors],
		func(a A) validation.Errors { t.Fatalf("expected failure but got %v", a); return nil },
	))
}

func TestRoundTrip_Success(t *testing.T) {
	t.Run("simple types", func(t *testing.T) {
		assertRoundTrip(t, String(), F.ToAny[string], "", "hello")
		assertRoundTrip(t, Int(), F.ToAny[int], math.MinInt, -1, 0, 42)
		assertRoundTrip(t, Bool(), F.ToAny[bool], true, false)
		assertRoundTrip(t, MakeSimpleType[float64](), F.ToAny[float64], 1.5, -0.25)
		assertRoundTrip(t, Id[string](), F.Identity[string], "", "x")
		assertRoundTrip(t, Nil[int](), F.ToAny[*int], nil)
	})

	t.Run("string based codecs", func(t *testing.T) {
		assertRoundTrip(t, IntFromString(), F.Identity[string], -7, 0, 123)
		assertRoundTrip(t, Int64FromString(), F.Identity[string], math.MinInt64, 0, math.MaxInt64)
		assertRoundTrip(t, BoolFromString(), F.Identity[string], true, false)
		assertRoundTrip(t, Date(time.RFC3339), F.Identity[string], time.Date(2024, 3, 15, 10, 30, 0, 0, time.UTC))
		assertRoundTrip(t, NonEmptyString(), F.Identity[string], "a", " ")
		assertRoundTrip(t, FromNonZero[int](), F.Identity[int], -3, 5)
		u, err := url.Parse("https://example.com/a?b=c#d")
		assert.NoError(t, err)
		assertRoundTrip(t, URL(), F.Identity[string], u)
	})

	t.Run("containers", func(t *testing.T) {
		assertRoundTrip(t, Array(Int()), F.ToAny[[]int], []int(nil), []int{1, 2, 3})
		assertRoundTrip(t, TranscodeArray(IntFromString()), F.Identity[[]string], []int{1, -2, 3})
		assertRoundTrip(t, TranscodeEither(IntFromString(), BoolFromString()), F.Identity[either.Either[string, string]],
			either.Left[bool](5), either.Right[int](true))
		assertRoundTrip(t, AltW[int](BoolFromString())(IntFromString()), F.Identity[string],
			either.Left[int](true), either.Right[bool](3))
		assertRoundTrip(t, AtKey[int](lawKey("k")), F.Identity[map[lawKey]int], 0, 42)
	})

	t.Run("optics based codecs", func(t *testing.T) {
		assertRoundTrip(t, FromIso(lawUserIDIso()), F.Identity[int], lawUserID(0), lawUserID(7))
		assertRoundTrip(t, FromRefinement(lawPositive()), F.Identity[int], 1, 99)
		assertRoundTrip(t, FromPrism(lawPositive()), F.Identity[int], 1, 99)
		assertRoundTrip(t, F.Pipe1(IntFromString(), PipeIso[string, string](lawUserIDIso())), F.Identity[string], lawUserID(-4))
		assertRoundTrip(t, F.Pipe1(IntFromString(), PipeRefinement[string, string](lawPositive())), F.Identity[string], 8)
		assertRoundTrip(t, F.Pipe1(IntFromString(), PipePrism[string, string](lawPositive())), F.Identity[string], 8)
		assertRoundTrip(t, BindTo(S.Monoid, prism.MakePrism(option.Some[int], F.Identity[int]), IntFromString()), F.Identity[string], 12)
	})

	t.Run("alternatives keep the value", func(t *testing.T) {
		withFallback := F.Pipe1(
			F.Pipe1(IntFromString(), PipeRefinement[string, string](lawPositive())),
			Alt(lazy.Of(IntFromString())),
		)
		assertRoundTrip(t, withFallback, F.Identity[string], -5, 0, 5)
	})
}

func TestRoundTrip_EdgeCases(t *testing.T) {
	t.Run("Empty ignores the value and decodes to its default", func(t *testing.T) {
		c := Empty[string](lazy.Of(pair.MakePair("out", 42)))
		for _, a := range []int{0, 1, 42} {
			assert.Equal(t, "out", c.Encode(a))
			assert.Equal(t, validation.Success(42), c.Decode(c.Encode(a)))
		}
	})

	t.Run("encode after decode reproduces canonical inputs", func(t *testing.T) {
		assertReverseRoundTrip(t, IntFromString(), "-1", "0", "42")
		assertReverseRoundTrip(t, BoolFromString(), "true", "false")
		assertReverseRoundTrip(t, Date("2006-01-02"), "2024-03-15")
		assertReverseRoundTrip(t, Regex(regexp.MustCompile(`[0-9]+`)), "abc123def")
		assertReverseRoundTrip(t, RegexNamed(regexp.MustCompile(`(?P<n>[0-9]+)`)), "abc123def")
		assertReverseRoundTrip(t, FromIso(iso.MakeIso(strconv.Itoa, func(s string) int { n, _ := strconv.Atoi(s); return n })), 1, 2)
	})
}

func TestTypeToPrism_Laws(t *testing.T) {
	p := TypeToPrism(IntFromString())

	t.Run("preview after review is Some", func(t *testing.T) {
		for _, a := range []int{-3, 0, 17} {
			assert.Equal(t, option.Some(a), p.GetOption(p.ReverseGet(a)))
		}
	})

	t.Run("review after successful preview restores the source", func(t *testing.T) {
		for _, s := range []string{"-3", "0", "17"} {
			assert.Equal(t, option.Some(s), F.Pipe1(p.GetOption(s), option.Map(p.ReverseGet)))
		}
	})

	t.Run("failed decoding previews None", func(t *testing.T) {
		assert.Equal(t, option.None[int](), p.GetOption("x"))
	})
}

func TestPipe_Laws(t *testing.T) {
	inputs := []string{"5", "-5", "0", "x"}

	t.Run("left identity", func(t *testing.T) {
		c := F.Pipe1(Id[string](), Pipe[string, string](IntFromString()))
		assertSameSuccess(t, c, IntFromString(), inputs...)
		assert.Equal(t, IntFromString().Encode(5), c.Encode(5))
	})

	t.Run("right identity", func(t *testing.T) {
		c := F.Pipe1(IntFromString(), Pipe[string, string](Id[int]()))
		assertSameSuccess(t, c, IntFromString(), inputs...)
		assert.Equal(t, IntFromString().Encode(5), c.Encode(5))
	})

	t.Run("associativity", func(t *testing.T) {
		a := IntFromString()
		b := FromRefinement(lawPositive())
		c := FromIso(lawUserIDIso())

		left := F.Pipe2(a, Pipe[string, string](b), Pipe[string, string](c))
		right := F.Pipe1(a, Pipe[string, string](F.Pipe1(b, Pipe[int, int](c))))

		assertSameValidate(t, left, right, inputs...)
		assert.Equal(t, left.Encode(lawUserID(5)), right.Encode(lawUserID(5)))
	})

	t.Run("a failing first stage short-circuits the second", func(t *testing.T) {
		calls := 0
		second := MakeType("Spy", Is[int](), func(n int) Decode[Context, int] {
			calls++
			return Id[int]().Validate(n)
		}, F.Identity[int])
		c := F.Pipe1(IntFromString(), Pipe[string, string](second))

		assert.True(t, either.IsLeft(c.Decode("x")))
		assert.Equal(t, 0, calls)
		assert.Equal(t, validation.Success(3), c.Decode("3"))
		assert.Equal(t, 1, calls)
	})
}

func TestAlt_Laws(t *testing.T) {
	positive := F.Pipe1(IntFromString(), PipeRefinement[string, string](lawPositive()))
	even := F.Pipe1(IntFromString(), PipeRefinement[string, string](lawEven()))
	inputs := []string{"3", "-2", "-3", "x"}

	t.Run("associativity", func(t *testing.T) {
		left := MonadAlt(MonadAlt(positive, lazy.Of(even)), lazy.Of(IntFromString()))
		right := MonadAlt(positive, lazy.Of(MonadAlt(even, lazy.Of(IntFromString()))))
		assertSameValidate(t, left, right, inputs...)
	})

	t.Run("monoid associativity and identity", func(t *testing.T) {
		zero := F.Pipe1(IntFromString(), PipeRefinement[string, string](prism.MakePrism(F.Constant1[int](option.None[int]()), F.Identity[int])))
		m := AltMonoid(lazy.Of(zero))

		assertSameValidate(t,
			m.Concat(m.Concat(positive, even), IntFromString()),
			m.Concat(positive, m.Concat(even, IntFromString())),
			inputs...)
		assertSameSuccess(t, m.Concat(m.Empty(), positive), positive, inputs...)
		assertSameSuccess(t, m.Concat(positive, m.Empty()), positive, inputs...)
	})

	t.Run("failures of both branches are accumulated, fallback errors first", func(t *testing.T) {
		errs := lawErrors(t, MonadAlt(positive, lazy.Of(even)).Validate("-3")(lawContext))
		assert.Equal(t, append(
			lawErrors(t, even.Validate("-3")(lawContext)),
			lawErrors(t, positive.Validate("-3")(lawContext))...,
		), errs)
	})

	t.Run("second branch is not evaluated when the first succeeds", func(t *testing.T) {
		evaluated := false
		c := MonadAlt(positive, func() Type[int, string, string] { evaluated = true; return even })
		assert.Equal(t, validation.Success(3), c.Decode("3"))
		assert.False(t, evaluated)
	})
}

func TestArray_Failure(t *testing.T) {
	t.Run("accumulates all item errors with index context", func(t *testing.T) {
		errs := lawErrors(t, Array(Int()).Validate([]any{1, "a", 2, "b"})(lawContext))
		assert.Len(t, errs, 2)
		assert.Equal(t, "a", errs[0].Value)
		assert.Equal(t, "b", errs[1].Value)
		assert.Equal(t, Context{{Key: "root", Type: "law"}, {Key: "1", Type: "int", Actual: "a"}}, errs[0].Context)
		assert.Equal(t, Context{{Key: "root", Type: "law"}, {Key: "3", Type: "int", Actual: "b"}}, errs[1].Context)
	})

	t.Run("transcoded arrays accumulate errors and preserve causes", func(t *testing.T) {
		errs := lawErrors(t, TranscodeArray(IntFromString()).Validate([]string{"x", "1", "y"})(lawContext))
		assert.Len(t, errs, 2)
		assert.Equal(t, Context{{Key: "root", Type: "law"}, {Key: "0", Type: "IntFromString", Actual: "x"}}, errs[0].Context)
		assert.Equal(t, Context{{Key: "root", Type: "law"}, {Key: "2", Type: "IntFromString", Actual: "y"}}, errs[1].Context)
		assert.ErrorIs(t, errs[0].Cause, strconv.ErrSyntax)
	})

	t.Run("nil input is invalid", func(t *testing.T) {
		errs := lawErrors(t, Array(Int()).Validate(nil)(lawContext))
		assert.Len(t, errs, 1)
		assert.Equal(t, "invalid value", errs[0].Messsage)
		assert.Equal(t, lawContext, errs[0].Context)
	})

	t.Run("non iterable input is rejected", func(t *testing.T) {
		errs := lawErrors(t, Array(Int()).Validate(42)(lawContext))
		assert.Len(t, errs, 1)
		assert.Equal(t, "type int is not iterable", errs[0].Messsage)
	})

	t.Run("Is rejects invalid items", func(t *testing.T) {
		assert.True(t, either.IsLeft(Array(Int()).Is([]any{"x"})))
	})
}

func TestArray_EdgeCases(t *testing.T) {
	t.Run("empty generic slice decodes to nil slice", func(t *testing.T) {
		assert.Equal(t, validation.Success([]int(nil)), Array(Int()).Decode([]any{}))
		assert.Equal(t, validation.Success([]int(nil)), TranscodeArray(IntFromString()).Decode([]string{}))
	})

	t.Run("strings are iterated byte by byte", func(t *testing.T) {
		assert.Equal(t, validation.Success([]uint8{'a', 'b'}), Array(MakeSimpleType[uint8]()).Decode("ab"))
	})

	t.Run("arrays are iterated", func(t *testing.T) {
		assert.Equal(t, validation.Success([]int{1, 2}), Array(Int()).Decode([2]int{1, 2}))
	})

	t.Run("Is accepts generic slices", func(t *testing.T) {
		assert.Equal(t, either.Right[error]([]int{1, 2}), Array(Int()).Is([]any{1, 2}))
	})
}

func TestIsFromValidate_Failure(t *testing.T) {
	t.Run("rejects inputs of the wrong type", func(t *testing.T) {
		err := F.Pipe1(TranscodeArray(IntFromString()).Is(42), either.Fold(
			F.Identity[error],
			func(a []int) error { t.Fatalf("expected failure but got %v", a); return nil },
		))
		assert.EqualError(t, err, "invalid input type")
		assert.True(t, either.IsLeft(TranscodeEither(IntFromString(), BoolFromString()).Is("x")))
	})

	t.Run("rejects inputs that fail validation", func(t *testing.T) {
		assert.True(t, either.IsLeft(TranscodeArray(IntFromString()).Is([]string{"x"})))
	})

	t.Run("accepts valid inputs", func(t *testing.T) {
		assert.Equal(t, either.Right[error]([]int{1}), TranscodeArray(IntFromString()).Is([]string{"1"}))
		assert.Equal(t, either.Right[error](either.Right[int](true)),
			TranscodeEither(IntFromString(), BoolFromString()).Is(either.Right[string]("true")))
	})
}

func TestNil_EdgeCases(t *testing.T) {
	t.Run("typed nil values are accepted", func(t *testing.T) {
		c := Nil[int]()
		assert.Equal(t, validation.Success[*int](nil), c.Decode((*int)(nil)))
		assert.Equal(t, validation.Success[*int](nil), c.Decode(map[string]int(nil)))
		assert.Equal(t, validation.Success[*int](nil), c.Decode([]int(nil)))
	})

	t.Run("non nil values are rejected", func(t *testing.T) {
		n := 1
		c := Nil[int]()
		assert.True(t, either.IsLeft(c.Decode(&n)))
		assert.True(t, either.IsLeft(c.Decode(1)))
		errs := lawErrors(t, c.Validate("x")(lawContext))
		assert.Equal(t, "nil", errs[0].Messsage)
		assert.EqualError(t, errs[0].Cause, "expecting nil")
	})
}

func TestFromRefinement_Failure(t *testing.T) {
	t.Run("failure carries value, context and refinement name", func(t *testing.T) {
		p := lawPositive()
		assert.Equal(t,
			validation.FailureWithMessage[int](-1, fmt.Sprintf("type cannot be refined: %s", p))(lawContext),
			FromRefinement(p).Validate(-1)(lawContext),
		)
	})

	t.Run("Is falls back to the refined type", func(t *testing.T) {
		c := FromRefinement(lawPositive())
		assert.Equal(t, either.Right[error](3), c.Is(3))
		assert.Equal(t, either.Right[error](-3), c.Is(-3))
		assert.True(t, either.IsLeft(c.Is("x")))
	})
}

func TestTranscodeEither_Failure(t *testing.T) {
	t.Run("validates each branch with its own codec", func(t *testing.T) {
		c := TranscodeEither(IntFromString(), BoolFromString())
		assert.Equal(t, lawErrors(t, BoolFromString().Validate("x")(lawContext)),
			lawErrors(t, c.Validate(either.Right[string]("x"))(lawContext)))
		assert.Equal(t, lawErrors(t, IntFromString().Validate("x")(lawContext)),
			lawErrors(t, c.Validate(either.Left[string]("x"))(lawContext)))
	})
}

func TestMatchers_Integration(t *testing.T) {
	flag := MakeType("Flag", Is[bool](), func(s string) Decode[Context, bool] {
		return Id[bool]().Validate(s != "")
	}, func(b bool) string {
		if b {
			return "+"
		}
		return ""
	})

	t.Run("Optional encodes predicate before the value", func(t *testing.T) {
		c := F.Pipe1(flag, Optional(S.Monoid, IntFromString()))
		assert.Equal(t, "7+", c.Encode(option.Some(7)))
		assert.Equal(t, "", c.Encode(option.None[int]()))
		assert.Equal(t, validation.Success(option.None[int]()), c.Decode(""))
		assert.Equal(t, validation.Success(option.Some(7)), c.Decode("7"))
		assert.True(t, either.IsLeft(c.Decode("x")))
	})

	t.Run("EitherOf dispatches on the predicate", func(t *testing.T) {
		empty := Empty[string](lazy.Of(pair.MakePair("", "none")))
		c := F.Pipe1(flag, EitherOf(S.Monoid, empty, IntFromString()))
		assert.Equal(t, "7+", c.Encode(either.Right[string](7)))
		assert.Equal(t, "", c.Encode(either.Left[int]("anything")))
		assert.Equal(t, validation.Success(either.Left[int]("none")), c.Decode(""))
		assert.Equal(t, validation.Success(either.Right[string](7)), c.Decode("7"))
		assert.True(t, either.IsLeft(c.Decode("x")))
	})
}

func TestApS_Integration(t *testing.T) {
	nameLens := common.MakeLens(
		func(p lawPerson) string { return p.Name },
		func(p lawPerson, n string) lawPerson { p.Name = n; return p },
	)
	ageOpt := common.MakeOptional(
		func(p lawPerson) Option[int] { return option.FromPredicate(N.MoreThan(0))(p.Age) },
		func(p lawPerson, a int) lawPerson { p.Age = a; return p },
	)

	c := F.Pipe2(
		Do[string](lazy.Of(pair.MakePair("<", lawPerson{}))),
		ApSL(S.Monoid, nameLens, Id[string]()),
		ApSO(S.Monoid, ageOpt, IntFromString()),
	)

	t.Run("encodes base, then lens field, then optional field when present", func(t *testing.T) {
		assert.Equal(t, "<bob3", c.Encode(lawPerson{Name: "bob", Age: 3}))
		assert.Equal(t, "<bob", c.Encode(lawPerson{Name: "bob"}))
	})

	t.Run("decodes all fields from the same input", func(t *testing.T) {
		assert.Equal(t, validation.Success(lawPerson{Name: "4", Age: 4}), c.Decode("4"))
	})

	t.Run("accumulates field failures", func(t *testing.T) {
		failing := F.Pipe2(
			Do[string](lazy.Of(pair.MakePair("", lawPerson{}))),
			ApSL(S.Monoid, nameLens, NonEmptyString()),
			ApSO(S.Monoid, ageOpt, IntFromString()),
		)
		assert.Len(t, lawErrors(t, failing.Decode("")), 2)
	})
}
