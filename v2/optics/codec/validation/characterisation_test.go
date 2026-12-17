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
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func mkErrs(msgs ...string) Errors {
	errs := make(Errors, len(msgs))
	for i, m := range msgs {
		errs[i] = &ValidationError{Messsage: m}
	}
	return errs
}

func messages[A any](t *testing.T, v Validation[A]) []string {
	return F.Pipe1(v, either.Fold(
		func(errs Errors) []string {
			msgs := make([]string, len(errs))
			for i, e := range errs {
				msgs[i] = e.Messsage
			}
			return msgs
		},
		func(a A) []string { t.Fatalf("expected failure, got %v", a); return nil },
	))
}

func TestAlt_Success(t *testing.T) {
	t.Run("first success wins and second is not evaluated", func(t *testing.T) {
		calls := 0
		second := func() Validation[int] { calls++; return Success(2) }
		assert.Equal(t, Success(1), Alt(second)(Success(1)))
		assert.Equal(t, Success(1), MonadAlt(Success(1), second))
		assert.Equal(t, 0, calls)
	})

	t.Run("first failure falls back to second", func(t *testing.T) {
		calls := 0
		second := func() Validation[int] { calls++; return Success(2) }
		assert.Equal(t, Success(2), Alt(second)(Failures[int](mkErrs("a"))))
		assert.Equal(t, Success(2), MonadAlt(Failures[int](mkErrs("a")), second))
		assert.Equal(t, 2, calls)
	})
}

func TestAlt_Failure(t *testing.T) {
	t.Run("both failures accumulate with second errors first", func(t *testing.T) {
		second := func() Validation[int] { return Failures[int](mkErrs("c")) }
		assert.Equal(t, []string{"c", "a", "b"}, messages(t, Alt(second)(Failures[int](mkErrs("a", "b")))))
		assert.Equal(t, []string{"c", "a", "b"}, messages(t, MonadAlt(Failures[int](mkErrs("a", "b")), second)))
	})
}

func TestChainLeft_EdgeCases(t *testing.T) {
	t.Run("error order is new errors followed by original errors", func(t *testing.T) {
		f := func(Errors) Validation[int] { return Failures[int](mkErrs("new")) }
		assert.Equal(t, []string{"new", "orig"}, messages(t, ChainLeft(f)(Failures[int](mkErrs("orig")))))
		assert.Equal(t, []string{"new", "orig"}, messages(t, MonadChainLeft(Failures[int](mkErrs("orig")), f)))
		assert.Equal(t, []string{"new", "orig"}, messages(t, OrElse(f)(Failures[int](mkErrs("orig")))))
	})

	t.Run("handler receives the original errors", func(t *testing.T) {
		orig := mkErrs("x")
		var got Errors
		f := func(e Errors) Validation[int] { got = e; return Success(1) }
		assert.Equal(t, Success(1), ChainLeft(f)(Failures[int](orig)))
		assert.Equal(t, orig, got)
	})
}

func TestAlternativeMonoid_Success(t *testing.T) {
	m := AlternativeMonoid(S.Monoid)

	t.Run("empty is success of inner empty", func(t *testing.T) {
		assert.Equal(t, Success(""), m.Empty())
	})

	t.Run("both success concatenates", func(t *testing.T) {
		assert.Equal(t, Success("ab"), m.Concat(Success("a"), Success("b")))
	})

	t.Run("first failure falls back", func(t *testing.T) {
		assert.Equal(t, Success("b"), m.Concat(Failures[string](mkErrs("x")), Success("b")))
	})

	t.Run("second failure falls back to first", func(t *testing.T) {
		assert.Equal(t, Success("a"), m.Concat(Success("a"), Failures[string](mkErrs("y"))))
	})
}

func TestAlternativeMonoid_Failure(t *testing.T) {
	m := AlternativeMonoid(N.MonoidSum[int]())
	assert.Equal(t, []string{"y", "x", "x", "y"}, messages(t, m.Concat(Failures[int](mkErrs("x")), Failures[int](mkErrs("y")))))
}

func TestAltMonoid_Success(t *testing.T) {
	m := AltMonoid(func() Validation[int] { return Success(0) })
	assert.Equal(t, Success(0), m.Empty())
	assert.Equal(t, Success(1), m.Concat(Success(1), Success(2)))
	assert.Equal(t, Success(2), m.Concat(Failures[int](mkErrs("x")), Success(2)))
}

func TestAltMonoid_Failure(t *testing.T) {
	m := AltMonoid(func() Validation[int] { return Failures[int](mkErrs("zero")) })
	assert.Equal(t, []string{"y", "x"}, messages(t, m.Concat(Failures[int](mkErrs("x")), Failures[int](mkErrs("y")))))
}

func TestApplicativeMonoid_EdgeCases(t *testing.T) {
	m := ApplicativeMonoid(N.MonoidSum[int]())
	assert.Equal(t, Success(0), m.Empty())
	assert.Equal(t, Success(3), m.Concat(Success(1), Success(2)))
	assert.Equal(t, []string{"x", "y"}, messages(t, m.Concat(Failures[int](mkErrs("x")), Failures[int](mkErrs("y")))))
}

func TestFailureWith_EdgeCases(t *testing.T) {
	ctx := Context{{Key: "k", Type: "int"}}

	t.Run("FailureWithMessage builds a single error without cause", func(t *testing.T) {
		assert.Equal(t,
			Failures[int](Errors{&ValidationError{Value: "v", Context: ctx, Messsage: "m"}}),
			FailureWithMessage[int]("v", "m")(ctx),
		)
	})

	t.Run("FailureWithError builds a single error with cause", func(t *testing.T) {
		cause := errors.New("boom")
		assert.Equal(t,
			Failures[int](Errors{&ValidationError{Value: "v", Context: ctx, Messsage: "m", Cause: cause}}),
			FailureWithError[int]("v", "m")(cause)(ctx),
		)
	})
}

func TestValidationErrors_Characterisation(t *testing.T) {
	cause := errors.New("root")

	t.Run("Unwrap returns the cause", func(t *testing.T) {
		ve := &validationErrors{errors: mkErrs("a"), cause: cause}
		assert.Equal(t, cause, ve.Unwrap())
		assert.True(t, errors.Is(ve, cause))
		assert.Nil(t, MakeValidationErrors(mkErrs("a")).(*validationErrors).Unwrap())
	})

	t.Run("String", func(t *testing.T) {
		assert.Equal(t, "ValidationErrors: no errors", (&validationErrors{}).String())
		assert.Equal(t,
			"ValidationErrors (2):\n  [0] ValidationError: a\n  [1] ValidationError: b\n",
			(&validationErrors{errors: mkErrs("a", "b")}).String(),
		)
		assert.Equal(t,
			"ValidationErrors (1):\n  [0] ValidationError: a\n  caused by: root\n",
			(&validationErrors{errors: mkErrs("a"), cause: cause}).String(),
		)
	})

	t.Run("Error", func(t *testing.T) {
		assert.Equal(t, "ValidationErrors: no errors", MakeValidationErrors(nil).Error())
		assert.Equal(t, "ValidationErrors: 1 error", MakeValidationErrors(mkErrs("a")).Error())
		assert.Equal(t, "ValidationErrors: 2 errors", MakeValidationErrors(mkErrs("a", "b")).Error())
	})

	t.Run("Format", func(t *testing.T) {
		empty := &validationErrors{}
		one := &validationErrors{errors: mkErrs("a")}
		two := &validationErrors{errors: Errors{
			&ValidationError{Messsage: "a", Context: Context{{Key: "x"}, {Type: "T"}}},
			&ValidationError{Messsage: "b"},
		}, cause: cause}

		for _, verb := range []string{"%s", "%v", "%+v", "%q", "%d"} {
			assert.Equal(t, "ValidationErrors: no errors", fmt.Sprintf(verb, empty), verb)
		}
		assert.Equal(t, "ValidationErrors: 1 error", fmt.Sprintf("%s", one))
		assert.Equal(t, "ValidationErrors: 1 error", fmt.Sprintf("%v", one))
		assert.Equal(t, "ValidationErrors: 2 errors", fmt.Sprintf("%s", two))
		assert.Equal(t, "ValidationErrors: 2 errors", fmt.Sprintf("%v", two))
		assert.Equal(t, "", fmt.Sprintf("%q", two))
		assert.Equal(t, "", fmt.Sprintf("%d", one))
		assert.Equal(t,
			"ValidationErrors (2):\n  [0] at x.T: a\n  value: <nil>\n  [1] b\n  value: <nil>\n  root cause: root\n",
			fmt.Sprintf("%+v", two),
		)
		assert.Equal(t,
			"ValidationErrors (1):\n  [0] a\n  value: <nil>\n",
			fmt.Sprintf("%+v", one),
		)
	})

	t.Run("LogValue", func(t *testing.T) {
		v := (&validationErrors{errors: mkErrs("a"), cause: cause}).LogValue()
		assert.Equal(t, slog.KindGroup, v.Kind())
		assert.Len(t, v.Group(), 3)
		assert.Len(t, (&validationErrors{}).LogValue().Group(), 1)
	})
}

func TestValidationError_PathCharacterisation(t *testing.T) {
	err := &ValidationError{
		Value:    1,
		Messsage: "m",
		Context:  Context{{Key: "a"}, {Type: "B"}, {Key: "c", Type: "C"}},
	}
	assert.Equal(t, "at a.B.c: m", fmt.Sprintf("%v", err))
	attrs := err.LogValue().Group()
	assert.Len(t, attrs, 3)
	assert.Equal(t, "path", attrs[2].Key)
	assert.Equal(t, "a.B.c", attrs[2].Value.String())

	noPath := (&ValidationError{Messsage: "m"}).LogValue().Group()
	assert.Len(t, noPath, 2)
}
