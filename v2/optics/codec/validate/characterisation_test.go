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

package validate

import (
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/optics/codec/validation"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func failingV[A any](msg string) Validate[string, A] {
	return func(s string) Decode[Context, A] {
		return validation.FailureWithMessage[A](s, msg)
	}
}

func messagesV[A any](t *testing.T, v Validation[A]) []string {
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

func TestApplicativeMonoid_Success(t *testing.T) {
	m := ApplicativeMonoid[string](S.Monoid)
	assert.Equal(t, validation.Success(""), m.Empty()("x")(nil))
	assert.Equal(t, validation.Success("ab"), m.Concat(Of[string]("a"), Of[string]("b"))("x")(nil))
}

func TestApplicativeMonoid_Failure(t *testing.T) {
	m := ApplicativeMonoid[string](N.MonoidSum[int]())
	assert.Equal(t, []string{"a", "b"}, messagesV(t, m.Concat(failingV[int]("a"), failingV[int]("b"))("x")(nil)))
	assert.Equal(t, []string{"b"}, messagesV(t, m.Concat(Of[string](1), failingV[int]("b"))("x")(nil)))
}

func TestValidateAp_EvaluationOrder(t *testing.T) {
	var order []string
	fab := func(s string) Decode[Context, func(int) int] {
		order = append(order, "fab:"+s)
		return decodeOf(N.Add(1))
	}
	fa := func(s string) Decode[Context, int] {
		order = append(order, "fa:"+s)
		return decodeOf(1)
	}

	t.Run("MonadAp evaluates fab before fa", func(t *testing.T) {
		order = nil
		assert.Equal(t, validation.Success(2), MonadAp(fab, fa)("x")(nil))
		assert.Equal(t, []string{"fab:x", "fa:x"}, order)
	})

	t.Run("Ap evaluates fa before fab", func(t *testing.T) {
		order = nil
		assert.Equal(t, validation.Success(2), Ap[int](Validate[string, int](fa))(fab)("x")(nil))
		assert.Equal(t, []string{"fa:x", "fab:x"}, order)
	})
}

func decodeOf[A any](a A) Decode[Context, A] {
	return func(Context) Validation[A] { return validation.Success(a) }
}

func TestValidateChain_ShortCircuit(t *testing.T) {
	calls := 0
	f := func(int) Validate[string, int] { calls++; return Of[string](1) }
	assert.Equal(t, []string{"a"}, messagesV(t, Chain(f)(failingV[int]("a"))("x")(nil)))
	assert.Equal(t, 0, calls)
}

func TestValidateChainLeft_ErrorOrder(t *testing.T) {
	f := func(Errors) Validate[string, int] { return failingV[int]("new") }
	assert.Equal(t, []string{"new", "orig"}, messagesV(t, ChainLeft(f)(failingV[int]("orig"))("x")(nil)))
	assert.Equal(t, []string{"new", "orig"}, messagesV(t, MonadChainLeft(failingV[int]("orig"), f)("x")(nil)))
	assert.Equal(t, []string{"new", "orig"}, messagesV(t, OrElse(f)(failingV[int]("orig"))("x")(nil)))
}

func TestValidateAlt_Laziness(t *testing.T) {
	calls := 0
	second := func() Validate[string, int] { calls++; return Of[string](2) }

	assert.Equal(t, validation.Success(1), Alt(second)(Of[string](1))("x")(nil))
	assert.Equal(t, validation.Success(1), MonadAlt(Of[string](1), second)("x")(nil))
	assert.Equal(t, 0, calls)

	fb := MonadAlt(failingV[int]("a"), second)
	assert.Equal(t, 0, calls)
	assert.Equal(t, validation.Success(2), fb("x")(nil))
	assert.Equal(t, 1, calls)
	assert.Equal(t, []string{"b", "a"}, messagesV(t, Alt(F.Constant(failingV[int]("b")))(failingV[int]("a"))("x")(nil)))
}
