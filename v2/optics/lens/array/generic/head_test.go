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

package generic

import (
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	"github.com/IBM/fp-go/v2/eq"
	LT "github.com/IBM/fp-go/v2/optics/lens/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type ints = []int

func TestAtHead_Success(t *testing.T) {
	head := AtHead[ints]()

	t.Run("get", func(t *testing.T) {
		assert.Equal(t, O.Some(1), head.Get(ints{1, 2}))
		assert.Equal(t, O.None[int](), head.Get(ints{}))
		assert.Equal(t, O.None[int](), head.Get(nil))
	})

	t.Run("set replaces the head without mutating the input", func(t *testing.T) {
		orig := ints{1, 2, 3}
		assert.Equal(t, ints{9, 2, 3}, head.Set(O.Some(9))(orig))
		assert.Equal(t, ints{1, 2, 3}, orig)
	})

	t.Run("name", func(t *testing.T) {
		assert.Equal(t, "Head", head.String())
	})
}

func TestAtHead_EdgeCases(t *testing.T) {
	head := AtHead[ints]()

	t.Run("set Some on empty creates a singleton", func(t *testing.T) {
		assert.Equal(t, ints{7}, head.Set(O.Some(7))(nil))
		assert.Equal(t, ints{7}, head.Set(O.Some(7))(ints{}))
	})

	t.Run("set None empties the array", func(t *testing.T) {
		assert.Nil(t, head.Set(O.None[int]())(ints{1, 2}))
		assert.Nil(t, head.Set(O.None[int]())(nil))
	})

	t.Run("laws", func(t *testing.T) {
		intEq := eq.FromStrictEquals[int]()
		arrEq := eq.FromEquals(func(l, r ints) bool { return A.Eq(intEq).Equals(l, r) })
		laws := LT.AssertLaws(t, O.Eq(intEq), arrEq)(head)
		for i := range 3 {
			assert.True(t, laws(ints{1, 2}, O.Of(i)))
			assert.True(t, laws(ints{}, O.Of(i)))
		}
		assert.True(t, laws(ints{1, 2}, O.None[int]()))
		assert.True(t, LT.LensSetSet[ints, O.Option[int]](t, arrEq)(head)(ints{1, 2}, O.Of(3), O.None[int]()))
	})
}
