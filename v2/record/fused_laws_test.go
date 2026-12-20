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

package record_test

// The record operations are written as fused single-pass loops for speed.
// These tests pin every fused implementation to its generic derivation
// (internal/record Reduce for Fold and FilterMap, sorted entries for the
// ordered variants), so that the two cannot drift apart: same content and the
// same nil vs empty results.

import (
	"sort"
	"strconv"
	"testing"

	INTR "github.com/IBM/fp-go/v2/internal/record"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/ord"
	R "github.com/IBM/fp-go/v2/record"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func pinRecord(n int) map[string]int {
	r := make(map[string]int, n)
	for i := range n {
		r[strconv.Itoa(i)] = i
	}
	return r
}

var pinInputs = []map[string]int{nil, {}, pinRecord(1), pinRecord(7), pinRecord(100)}

func pinHalf(a int) O.Option[int] {
	if a%2 == 0 {
		return O.Some(a / 2)
	}
	return O.None[int]()
}

func TestFusedLaws_FilterMap(t *testing.T) {
	for _, in := range pinInputs {
		want := INTR.ReduceWithIndex(in, func(k string, dst map[string]int, v int) map[string]int {
			if b, ok := O.Unwrap(pinHalf(v)); ok {
				dst[k] = b
			}
			return dst
		}, make(map[string]int))
		got := R.FilterMap[string](pinHalf)(in)
		assert.Equal(t, want, got)
		assert.NotNil(t, got, "FilterMap always returns a non-nil record")
		gotI := R.FilterMapWithIndex(func(_ string, v int) O.Option[int] { return pinHalf(v) })(in)
		assert.Equal(t, want, gotI)
		assert.NotNil(t, gotI)
	}
}

func TestFusedLaws_Fold(t *testing.T) {
	for _, in := range pinInputs {
		m := N.MonoidSum[int]()
		assert.Equal(t, INTR.Reduce(in, m.Concat, m.Empty()), R.Fold[string](m)(in))
	}
	t.Run("order independent monoid on strings", func(t *testing.T) {
		in := map[string]string{"a": "x"}
		assert.Equal(t, INTR.Reduce(in, S.Monoid.Concat, S.Monoid.Empty()), R.Fold[string](S.Monoid)(in))
	})
}

func TestFusedLaws_Ord(t *testing.T) {
	o := ord.FromStrictCompare[string]()
	for _, in := range pinInputs {
		// reference: the keys sorted independently of the library
		keys := R.Keys(in)
		sort.Strings(keys)
		var values []int
		for _, k := range keys {
			values = append(values, in[k])
		}
		gotKeys := R.KeysOrd[int](o)(in)
		assert.Equal(t, keys, gotKeys)
		assert.Equal(t, keys == nil, gotKeys == nil)
		assert.Equal(t, values, R.ValuesOrd[int](o)(in))

		// the ordered reduction visits the values in key order
		concat := func(acc string, v int) string { return acc + "," + strconv.Itoa(v) }
		want := ""
		for _, v := range values {
			want = concat(want, v)
		}
		assert.Equal(t, want, R.ReduceOrd[int, string](o)(concat, "")(in))
		assert.Equal(t, want, R.ReduceOrdWithIndex[int, string](o)(func(_ string, acc string, v int) string { return concat(acc, v) }, "")(in))
	}
	t.Run("entries are sorted by key", func(t *testing.T) {
		in := map[string]int{"b": 2, "c": 3, "a": 1}
		assert.Equal(t, []string{"a", "b", "c"}, R.KeysOrd[int](o)(in))
		assert.Equal(t, []int{1, 2, 3}, R.ValuesOrd[int](o)(in))
	})
}
