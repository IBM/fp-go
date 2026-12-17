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
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/optics/codec/validation"
	"github.com/stretchr/testify/assert"
)

func failing[A any](msg string) Decode[string, A] {
	return Left[string, A](Errors{&validation.ValidationError{Messsage: msg}})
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

func TestAp_EvaluationOrder(t *testing.T) {
	var order []string
	fab := func(s string) Validation[func(int) int] {
		order = append(order, "fab:"+s)
		return validation.Success(N.Add(1))
	}
	fa := func(s string) Validation[int] {
		order = append(order, "fa:"+s)
		return validation.Success(1)
	}

	t.Run("MonadAp evaluates fab before fa", func(t *testing.T) {
		order = nil
		assert.Equal(t, validation.Success(2), MonadAp(fab, fa)("x"))
		assert.Equal(t, []string{"fab:x", "fa:x"}, order)
	})

	t.Run("Ap evaluates fa before fab", func(t *testing.T) {
		order = nil
		assert.Equal(t, validation.Success(2), Ap[int](Decode[string, int](fa))(fab)("x"))
		assert.Equal(t, []string{"fa:x", "fab:x"}, order)
	})

	t.Run("no evaluation at construction", func(t *testing.T) {
		order = nil
		_ = MonadAp(fab, fa)
		_ = Ap[int](Decode[string, int](fa))(fab)
		assert.Empty(t, order)
	})
}

func TestAp_Failure(t *testing.T) {
	assert.Equal(t, []string{"f", "a"}, messages(t, MonadAp(failing[func(int) int]("f"), failing[int]("a"))("x")))
	assert.Equal(t, []string{"f", "a"}, messages(t, Ap[int](failing[int]("a"))(failing[func(int) int]("f"))("x")))
}

func TestChain_ShortCircuit(t *testing.T) {
	calls := 0
	f := func(int) Decode[string, int] { calls++; return Of[string](1) }
	assert.Equal(t, []string{"a"}, messages(t, Chain(f)(failing[int]("a"))("x")))
	assert.Equal(t, []string{"a"}, messages(t, MonadChain(failing[int]("a"), f)("x")))
	assert.Equal(t, 0, calls)
}

func TestChainLeft_ErrorOrder(t *testing.T) {
	f := func(Errors) Decode[string, int] { return failing[int]("new") }
	assert.Equal(t, []string{"new", "orig"}, messages(t, ChainLeft(f)(failing[int]("orig"))("x")))
	assert.Equal(t, []string{"new", "orig"}, messages(t, MonadChainLeft(failing[int]("orig"), f)("x")))
}

func TestAlt_Laziness(t *testing.T) {
	calls := 0
	second := func() Decode[string, int] { calls++; return Of[string](2) }

	alt := Alt(second)(Of[string](1))
	malt := MonadAlt(Of[string](1), second)
	assert.Equal(t, 0, calls)
	assert.Equal(t, validation.Success(1), alt("x"))
	assert.Equal(t, validation.Success(1), malt("x"))
	assert.Equal(t, 0, calls)

	fb := Alt(second)(failing[int]("a"))
	assert.Equal(t, 0, calls)
	assert.Equal(t, validation.Success(2), fb("x"))
	assert.Equal(t, validation.Success(2), fb("x"))
	assert.Equal(t, 2, calls)
}
