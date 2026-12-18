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

// Tests for the fused bodies of this package. They are exercised through the
// record package as well, these tests pin them here directly.

import (
	"strconv"
	"testing"

	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	ORD "github.com/IBM/fp-go/v2/ord"
	"github.com/stretchr/testify/assert"
)

type srec = map[string]int

func evenToStr(n int) O.Option[string] {
	if n%2 == 0 {
		return O.Some(strconv.Itoa(n))
	}
	return O.None[string]()
}

func TestOrdFused(t *testing.T) {
	o := ORD.FromStrictCompare[string]()
	t.Run("KeysOrd", func(t *testing.T) {
		assert.Equal(t, []string{"a", "b", "c"}, KeysOrd[srec, []string](o)(srec{"c": 3, "a": 1, "b": 2}))
		assert.Empty(t, KeysOrd[srec, []string](o)(nil))
	})
	t.Run("ReduceOrd visits values in key order", func(t *testing.T) {
		concat := func(acc string, v int) string { return acc + strconv.Itoa(v) }
		assert.Equal(t, "123", ReduceOrd[srec, string, int, string](o)(concat, "")(srec{"c": 3, "a": 1, "b": 2}))
		assert.Equal(t, "", ReduceOrd[srec, string, int, string](o)(concat, "")(nil))
	})
}

func TestFilterMapFused(t *testing.T) {
	t.Run("FilterMap", func(t *testing.T) {
		assert.Equal(t, map[string]string{"b": "2"}, FilterMap[srec, map[string]string](evenToStr)(srec{"a": 1, "b": 2}))
		assert.Empty(t, FilterMap[srec, map[string]string](evenToStr)(srec{"a": 1}))
		assert.Empty(t, FilterMap[srec, map[string]string](evenToStr)(nil))
	})
	t.Run("FilterMapWithIndex", func(t *testing.T) {
		f := func(k string, v int) O.Option[string] {
			if k != "a" {
				return O.Some(k + strconv.Itoa(v))
			}
			return O.None[string]()
		}
		assert.Equal(t, map[string]string{"b": "b2"}, FilterMapWithIndex[srec, map[string]string](f)(srec{"a": 1, "b": 2}))
		assert.Empty(t, FilterMapWithIndex[srec, map[string]string](f)(nil))
	})
}

func TestFoldFused(t *testing.T) {
	m := N.MonoidSum[int]()
	assert.Equal(t, 6, Fold[srec](m)(srec{"a": 1, "b": 2, "c": 3}))
	assert.Equal(t, 0, Fold[srec](m)(nil))
}
