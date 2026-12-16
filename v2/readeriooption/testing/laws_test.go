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
	"fmt"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	O "github.com/IBM/fp-go/v2/option"
	RIOO "github.com/IBM/fp-go/v2/readeriooption"
	"github.com/stretchr/testify/assert"
)

func TestMonadLaws_Success(t *testing.T) {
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

	laws := AssertLaws(t, eqa, eqb, eqc, ab, bc, "env")

	assert.True(t, laws(true))
	assert.True(t, laws(false))
}

func TestEq_EdgeCases(t *testing.T) {
	eq := Eq(EQ.FromStrictEquals[int](), "env")

	t.Run("None equals None", func(t *testing.T) {
		assert.True(t, eq.Equals(RIOO.None[string, int](), RIOO.None[string, int]()))
	})

	t.Run("Some differs from None", func(t *testing.T) {
		assert.False(t, eq.Equals(RIOO.Of[string](1), RIOO.None[string, int]()))
	})

	t.Run("compares values computed from the environment", func(t *testing.T) {
		size := RIOO.Asks(func(s string) int { return len(s) })
		assert.True(t, eq.Equals(size, RIOO.FromOption[string](O.Some(3))))
		assert.False(t, eq.Equals(size, RIOO.Of[string](4)))
	})
}
