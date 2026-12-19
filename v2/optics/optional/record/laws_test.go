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

package record

import (
	"fmt"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	OT "github.com/IBM/fp-go/v2/optics/optional/testing"
	O "github.com/IBM/fp-go/v2/option"
	RR "github.com/IBM/fp-go/v2/record"
	"github.com/stretchr/testify/assert"
)

func TestAtKey_Laws(t *testing.T) {
	eqm := RR.Eq[string](EQ.FromStrictEquals[int]())
	laws := OT.AssertLaws(t, EQ.FromStrictEquals[int](), eqm)(AtKey[string, int]("a"))
	for _, m := range []map[string]int{nil, {}, {"a": 1}, {"b": 2}, {"a": 1, "b": 2}} {
		assert.True(t, laws(m, 10, 20))
	}
}

func TestAtKey_EdgeCases(t *testing.T) {
	t.Run("Set on absent key inserts the value", func(t *testing.T) {
		m := map[string]int{"b": 2}
		assert.Equal(t, map[string]int{"a": 1, "b": 2}, AtKey[string, int]("a").Set(1)(m))
		assert.Equal(t, map[string]int{"b": 2}, m)
	})
	t.Run("Set on nil map creates a map", func(t *testing.T) {
		assert.Equal(t, map[string]int{"a": 1}, AtKey[string, int]("a").Set(1)(nil))
	})
	t.Run("Set does not mutate the source", func(t *testing.T) {
		m := map[string]int{"a": 1}
		assert.Equal(t, map[string]int{"a": 2}, AtKey[string, int]("a").Set(2)(m))
		assert.Equal(t, map[string]int{"a": 1}, m)
	})
	t.Run("GetOption on nil map", func(t *testing.T) {
		assert.Equal(t, O.None[int](), AtKey[string, int]("a").GetOption(nil))
	})
	t.Run("name", func(t *testing.T) {
		assert.Equal(t, "GenericOptional", fmt.Sprint(AtKey[string, int]("a")))
	})
}
