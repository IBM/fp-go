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

package testing

import (
	"errors"
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/effect"
	EQ "github.com/IBM/fp-go/v2/eq"
	N "github.com/IBM/fp-go/v2/number"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func TestAssertLaws_Success(t *testing.T) {
	t.Run("monad laws hold with sample dependencies", func(t *testing.T) {
		laws := AssertLaws(t,
			EQ.FromStrictEquals[int](),
			EQ.FromStrictEquals[string](),
			EQ.FromStrictEquals[int](),
			strconv.Itoa,
			S.Size,
			"deps",
			t.Context(),
		)

		for i := range 5 {
			assert.True(t, laws(i*7-3))
		}
	})
}

func TestEq_EdgeCases(t *testing.T) {
	t.Run("Eq distinguishes success and failure", func(t *testing.T) {
		eq := Eq(EQ.FromStrictEquals[int](), "env", t.Context())
		err := errors.New("boom")
		assert.True(t, eq.Equals(E.Of[string](1), E.Of[string](1)))
		assert.False(t, eq.Equals(E.Of[string](1), E.Of[string](2)))
		assert.False(t, eq.Equals(E.Of[string](1), E.Fail[string, int](err)))
		assert.True(t, eq.Equals(E.Fail[string, int](err), E.Fail[string, int](err)))
	})

	t.Run("Eq runs the effects with the given dependencies", func(t *testing.T) {
		eq := Eq(EQ.FromStrictEquals[int](), 10, t.Context())
		assert.True(t, eq.Equals(E.Asks(N.Mul(2)), E.Of[int](20)))
		assert.False(t, eq.Equals(E.Asks(N.Mul(2)), E.Of[int](10)))
	})
}
