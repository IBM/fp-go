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
	"fmt"
	"testing"

	RRIOR "github.com/IBM/fp-go/v2/context/readerreaderioresult"
	EQ "github.com/IBM/fp-go/v2/eq"
	"github.com/stretchr/testify/assert"
)

func TestMonadLaws_Success(t *testing.T) {
	t.Run("monad laws hold with a sample environment", func(t *testing.T) {
		eqa := EQ.FromStrictEquals[bool]()
		eqb := EQ.FromStrictEquals[int]()
		eqc := EQ.FromStrictEquals[string]()

		ab := func(a bool) int {
			if a {
				return 1
			}
			return 0
		}

		bc := func(b int) string {
			return fmt.Sprintf("value %d", b)
		}

		laws := AssertLaws(t, eqa, eqb, eqc, ab, bc, 42, t.Context())

		assert.True(t, laws(true))
		assert.True(t, laws(false))
	})
}

func TestEq_EdgeCases(t *testing.T) {
	t.Run("Eq distinguishes success and failure", func(t *testing.T) {
		eq := Eq(EQ.FromStrictEquals[int](), "env", t.Context())
		err := errors.New("boom")
		assert.True(t, eq.Equals(RRIOR.Of[string](1), RRIOR.Of[string](1)))
		assert.False(t, eq.Equals(RRIOR.Of[string](1), RRIOR.Of[string](2)))
		assert.False(t, eq.Equals(RRIOR.Of[string](1), RRIOR.Left[string, int](err)))
		assert.True(t, eq.Equals(RRIOR.Left[string, int](err), RRIOR.Left[string, int](err)))
	})
}
