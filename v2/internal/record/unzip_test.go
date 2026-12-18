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
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnzipMap_Success(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	t.Run("UnzipMap keeps keys and values aligned", func(t *testing.T) {
		ks, bs := UnzipMap(m, strconv.Itoa)
		assert.Len(t, ks, 3)
		for i, k := range ks {
			assert.Equal(t, strconv.Itoa(m[k]), bs[i])
		}
	})
	t.Run("UnzipMapWithIndex passes the key", func(t *testing.T) {
		ks, bs := UnzipMapWithIndex(m, func(k string, a int) string { return k + strconv.Itoa(a) })
		for i, k := range ks {
			assert.Equal(t, k+strconv.Itoa(m[k]), bs[i])
		}
	})
	t.Run("FromArrays inverts the unzip", func(t *testing.T) {
		ks, bs := UnzipMap(m, func(a int) int { return a })
		assert.Equal(t, m, FromArrays(ks, bs))
	})
}

func TestUnzipMap_EdgeCases(t *testing.T) {
	t.Run("empty and nil maps yield nil slices", func(t *testing.T) {
		calls := 0
		f := func(a int) int { calls++; return a }
		ks, bs := UnzipMap(map[string]int{}, f)
		assert.Nil(t, ks)
		assert.Nil(t, bs)
		ks, bs = UnzipMapWithIndex(map[string]int(nil), func(_ string, a int) int { return f(a) })
		assert.Nil(t, ks)
		assert.Nil(t, bs)
		assert.Equal(t, 0, calls)
	})
	t.Run("FromArrays of no keys is empty and non-nil", func(t *testing.T) {
		out := FromArrays[string, int](nil, nil)
		assert.NotNil(t, out)
		assert.Empty(t, out)
	})
}
