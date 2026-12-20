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
	"github.com/IBM/fp-go/v2/iterator/iter"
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

	laws := AssertLaws(t, eqa, eqb, eqc, ab, bc)

	assert.True(t, laws(true))
	assert.True(t, laws(false))
}

func TestEq_Success(t *testing.T) {
	e := Eq(EQ.FromStrictEquals[int]())

	t.Run("equal sequences", func(t *testing.T) {
		assert.True(t, e.Equals(iter.From(1, 2, 3), iter.From(1, 2, 3)))
	})

	t.Run("empty sequences", func(t *testing.T) {
		assert.True(t, e.Equals(iter.Empty[int](), iter.From[int]()))
	})
}

func TestEq_Failure(t *testing.T) {
	e := Eq(EQ.FromStrictEquals[int]())

	t.Run("different elements", func(t *testing.T) {
		assert.False(t, e.Equals(iter.From(1, 2, 3), iter.From(1, 2, 4)))
	})

	t.Run("different lengths", func(t *testing.T) {
		assert.False(t, e.Equals(iter.From(1, 2), iter.From(1, 2, 3)))
	})
}
